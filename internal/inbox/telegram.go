package inbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/outbox"
	"github.com/vrppaul/paranin/internal/outbox/overhttp"
)

// BotAPI is the address of Telegram's Bot API, which the composition root hands a Telegram.
const BotAPI = "https://api.telegram.org"

// How a part of a letter is sent (core.telegram.org/bots/api#sendmessage): the path a bot's token follows and the
// method's, and the form's fields. The text goes as plain text, with no parse_mode, so nothing a reader writes is
// read as markup, and with no link's preview, so Telegram fetches no address a letter holds for the owner's chat.
const (
	botPath          = "/bot"
	methodPath       = "/sendMessage"
	chatField        = "chat_id"
	textField        = "text"
	linkPreviewField = "link_preview_options"
	noLinkPreview    = `{"is_disabled":true}`
	contentType      = "Content-Type"
	formType         = "application/x-www-form-urlencoded"
)

// The longest text Telegram sends as one message, in the UTF-16 code units it counts characters in
const longestPart = 4096

// How long an answer to each part is waited for: Telegram answers at once, so a longer wait is a fault
const answerTimeout = 10 * time.Second

// The most of an answer read: Telegram answers a part sent with the message it made, and one refused with a line
// saying why, each well within it. An answer read to its end lets the client send the next part on its connection.
const longestAnswer = 16 << 10

// How the owner reads a letter in Telegram: a line for each field it has, its label, a space and its value; then, after
// a blank line, a line that says the letter's own words begin, and its message; a salary by its bracket's ends, or by
// its low end and a plus where it is open, then its currency and period
const (
	lineBreak    = "\n"
	labelGap     = " "
	sourceLabel  = "From:"
	mailLabel    = "Mail:"
	nameLabel    = "Name:"
	aboutLabel   = "About:"
	salaryLabel  = "Salary:"
	messageLabel = "Message:"
	closedSalary = "%d–%d %s a %s"
	openSalary   = "%d+ %s a %s"
)

// continuedLabel opens each part of a letter after the first, a line of its own that says the message goes on there.
const continuedLabel = "Message, continued:"

// quoteMark is set before a line of a message that reads like a line the code writes, wherever the line begins, so a
// letter writes no line of its header: the owner reads it as the letter's own.
const quoteMark = "> "

// lineBreakUnits is how many UTF-16 units a line break takes in a part: a line feed is one.
const lineBreakUnits = 1

// What Telegram calls the adapter, in a letter's pending list and in the log
const telegramName = "telegram"

// What a token is written out as, wherever a host writes a Telegram out
const maskedToken = "[token]"

// Telegram is where the letters are delivered: a bot's token and the chat it writes to, the Bot API's address, BotAPI
// but in tests, and the client it is reached by.
type Telegram struct {
	Client  *http.Client
	Address string
	Token   Token
	Chat    string
}

// Token is a bot's token, which no log, error or encoding writes out: it stands in the address of each request
// alone, and no address reaches an error.
type Token string

func (Token) String() string {
	return maskedToken
}

func (Token) GoString() string {
	return maskedToken
}

func (Token) MarshalText() ([]byte, error) {
	return []byte(maskedToken), nil
}

// refusal is what Telegram says of a part it did not send, and when it asks to try again.
type refusal struct {
	Description string `json:"description"`
	Parameters  struct {
		RetryAfter int `json:"retry_after"`
	} `json:"parameters"`
}

// Name is what the inbox keeps Telegram by.
func (Telegram) Name() string {
	return telegramName
}

// sourceWords say where a letter was written, as the owner reads it.
func sourceWords() map[letter.Source]string {
	return map[letter.Source]string{letter.SourceWeb: "the web page", letter.SourceTerminal: "the terminal, over ssh"}
}

// headerOf is the lines the code writes of a letter before its message: where it came from, a line for each field it
// holds, a blank line, and the line that says the message begins.
func headerOf(written letter.Letter) []string {
	lines := []string{labelled(sourceLabel, sourceWords()[written.Source()])}
	for _, field := range letter.All() {
		if line := fieldLine(written, field); line != "" {
			lines = append(lines, line)
		}
	}
	return append(lines, "", messageLabel)
}

// fieldLine is the line of a letter's field as the owner reads it, none where the letter holds none.
func fieldLine(written letter.Letter, field letter.Field) string {
	switch field {
	case letter.FieldMail:
		return labelled(mailLabel, written.Mail())
	case letter.FieldName:
		return labelled(nameLabel, written.Name())
	case letter.FieldAbout:
		return labelled(aboutLabel, written.About())
	case letter.FieldSalary:
		return salaryLine(written)
	case letter.FieldCurrency:
		// the salary's line holds it
		return ""
	case letter.FieldMessage:
		// the parts hold it after the header
		return ""
	}
	return ""
}

// headerLabels are the labels the lines the code writes begin with, which a line of a message that reads like one is
// quoted for.
func headerLabels() []string {
	return []string{sourceLabel, mailLabel, nameLabel, aboutLabel, salaryLabel, messageLabel, continuedLabel}
}

// labelled is a line of a label and its value, none where the value is empty.
func labelled(label, value string) string {
	if value == "" {
		return ""
	}
	return label + labelGap + value
}

// salaryLine is the line of the salary a letter asks for, none where it asks for none.
func salaryLine(written letter.Letter) string {
	salary, hasSalary := written.Salary()
	switch {
	case !hasSalary:
		return ""
	case salary.IsOpen():
		return labelled(salaryLabel, fmt.Sprintf(openSalary, salary.Low, salary.Currency, salary.Period))
	default:
		return labelled(salaryLabel, fmt.Sprintf(closedSalary, salary.Low, salary.High, salary.Currency, salary.Period))
	}
}

// Deliver sends a letter to the chat as one attempt, in as many parts as Telegram needs, in order; an error at the
// first part not sent, so a retry sends the parts before it again.
func (telegram Telegram) Deliver(ctx context.Context, written letter.Letter) error {
	for _, part := range partsOf(headerOf(written), written.Message()) {
		if err := telegram.send(ctx, part); err != nil {
			return err
		}
	}
	return nil
}

// partCut is a letter as it is cut into the parts Telegram sends whole: the parts cut, and the lines of the part being
// filled with the UTF-16 units they take, their line breaks among them.
type partCut struct {
	parts []string
	lines []string
	units int
	// labels are those of the header, which a line of the message that begins a line of a part is quoted for
	labels []string
}

// partsOf cuts a letter's header and message into the parts Telegram sends whole. A part holds as many whole lines as
// fit; a line longer than a part fills what is left of one, and its rest begins the next as a line of its own. Each
// part after the first opens with the line that says the message continues, and a line of the message that reads like
// one of the header is quoted wherever it begins, so no line of any part reads as a header the letter wrote. The
// header itself, of one-line fields, fits the first part.
func partsOf(header []string, message string) []string {
	cut := partCut{parts: []string{}, lines: slices.Clone(header), units: unitsOf(strings.Join(header, lineBreak)), labels: headerLabels()}
	for line := range strings.SplitSeq(message, lineBreak) {
		cut.addLine(line)
	}
	return append(cut.parts, strings.Join(cut.lines, lineBreak))
}

// addLine adds a line of the message: to the part being filled where it fits, else whole to a new part where it fits
// one, else as much of it as the part being filled takes, its rest a line of its own.
func (cut *partCut) addLine(line string) {
	rest := line
	for {
		quoted := quotedLine(rest, cut.labels)
		switch {
		case cut.fits(quoted):
			cut.add(quoted)
			return
		case unitsOf(continuedLabel)+lineBreakUnits+unitsOf(quoted) <= longestPart:
			cut.next()
			cut.add(quoted)
			return
		}
		head, tail := cutAt(quoted, longestPart-cut.units-lineBreakUnits)
		if head != "" {
			cut.add(head)
			rest = tail
		}
		cut.next()
	}
}

// fits is whether a line fits the part being filled, on a line of its own.
func (cut *partCut) fits(line string) bool {
	return cut.units+lineBreakUnits+unitsOf(line) <= longestPart
}

// add puts a line in the part being filled, on a line of its own.
func (cut *partCut) add(line string) {
	cut.lines = append(cut.lines, line)
	cut.units += lineBreakUnits + unitsOf(line)
}

// next closes the part being filled and opens the next with the line that says the message continues.
func (cut *partCut) next() {
	cut.parts = append(cut.parts, strings.Join(cut.lines, lineBreak))
	cut.lines = []string{continuedLabel}
	cut.units = unitsOf(continuedLabel)
}

// quotedLine is a line of a message as a part holds it: quoted where it reads like a line of the header, as it is
// otherwise.
func quotedLine(line string, labels []string) string {
	if readsAsHeader(line, labels) {
		return quoteMark + line
	}
	return line
}

// readsAsHeader is whether a line begins, after any spaces, with one of the header's labels.
func readsAsHeader(line string, labels []string) bool {
	begun := strings.TrimLeftFunc(line, unicode.IsSpace)
	return slices.ContainsFunc(labels, func(label string) bool { return strings.HasPrefix(begun, label) })
}

// cutAt cuts a line within a room of UTF-16 units: after the last space that fits it where there is one, so no word is
// cut, else where the units pass the room. It gives back the head that fits, and the rest.
func cutAt(line string, room int) (string, string) {
	units, afterSpace := 0, 0
	for place, character := range line {
		units += utf16.RuneLen(character)
		switch {
		case units > room && afterSpace > 0:
			return line[:afterSpace], line[afterSpace:]
		case units > room:
			return line[:place], line[place:]
		case unicode.IsSpace(character):
			afterSpace = place + utf8.RuneLen(character)
		}
	}
	return line, ""
}

// unitsOf is how many UTF-16 units a text takes, as Telegram counts its length.
func unitsOf(text string) int {
	units := 0
	for _, character := range text {
		units += utf16.RuneLen(character)
	}
	return units
}

// send sends one part to the chat, waiting for no longer than an answer takes.
func (telegram Telegram) send(ctx context.Context, part string) error {
	answering, cancel := context.WithTimeout(ctx, answerTimeout)
	defer cancel()
	form := url.Values{chatField: {telegram.Chat}, textField: {part}, linkPreviewField: {noLinkPreview}}
	endpoint := telegram.Address + botPath + string(telegram.Token) + methodPath
	request, err := http.NewRequestWithContext(answering, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("make a request to Telegram: %w", withoutAddress(err))
	}
	request.Header.Set(contentType, formType)
	response, err := telegram.Client.Do(request)
	if err != nil {
		return fmt.Errorf("send a part to Telegram: %w", withoutAddress(err))
	}
	// an answer cut short says no more than its status, and a close that fails loses nothing of what was read
	answer, _ := io.ReadAll(io.LimitReader(response.Body, longestAnswer))
	_ = response.Body.Close()
	return refusalOf(response.StatusCode, answer)
}

// refusalOf is the error of Telegram's answer to a part, its status and its body, saying why it did not send it; nil
// where it did.
func refusalOf(status int, answer []byte) error {
	if status == http.StatusOK {
		return nil
	}
	var refused refusal
	// an answer that does not read leaves the refusal its status alone
	_ = json.Unmarshal(answer, &refused)
	refusedErr := fmt.Errorf("telegram refused a part with %d: %q", status, refused.Description)
	if status == http.StatusTooManyRequests && refused.Parameters.RetryAfter > 0 {
		return &outbox.RetryAfter{After: time.Duration(refused.Parameters.RetryAfter) * time.Second, Err: refusedErr}
	}
	if overhttp.Refuses(status) {
		return &outbox.Refusal{Err: refusedErr}
	}
	return refusedErr
}

// withoutAddress is an error of a request with the address it went to cut out, since the address holds the token.
func withoutAddress(err error) error {
	if addressed, isAddressed := errors.AsType[*url.Error](err); isAddressed {
		return addressed.Err
	}
	return err
}
