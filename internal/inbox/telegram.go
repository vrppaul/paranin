package inbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/outbox"
	"github.com/vrppaul/paranin/internal/outbox/overhttp"
)

// BotAPI is the address of Telegram's Bot API, which the composition root hands a Telegram.
const BotAPI = "https://api.telegram.org"

// How a part of a letter is sent (core.telegram.org/bots/api#sendmessage): the path a bot's token follows and the
// method's, and the form's fields. The text goes as plain text, with no parse_mode, so nothing a reader writes is
// read as markup.
const (
	botPath     = "/bot"
	methodPath  = "/sendMessage"
	chatField   = "chat_id"
	textField   = "text"
	contentType = "Content-Type"
	formType    = "application/x-www-form-urlencoded"
)

// The longest text Telegram sends as one message, in the UTF-16 code units it counts characters in
const longestPart = 4096

// How long an answer to each part is waited for: Telegram answers at once, so a longer wait is a fault
const answerTimeout = 10 * time.Second

// The most of an answer read: Telegram answers a part sent with the message it made, and one refused with a line
// saying why, each well within it. An answer read to its end lets the client send the next part on its connection.
const longestAnswer = 16 << 10

// How the owner reads a letter in Telegram: a line for each field it has, then its message after a blank line; a
// salary by its bracket's ends, or by its low end and a plus where it is open, then its currency and period
const (
	lineBreak    = "\n"
	sourceLabel  = "From: "
	mailLabel    = "Mail: "
	nameLabel    = "Name: "
	aboutLabel   = "About: "
	salaryLabel  = "Salary: "
	closedSalary = "%d–%d %s a %s"
	openSalary   = "%d+ %s a %s"
)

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

// textOf is a letter as the owner reads it in Telegram: where it came from, then a line for each field it holds.
func textOf(written letter.Letter) string {
	lines := []string{sourceLabel + sourceWords()[written.Source()]}
	for _, field := range letter.All() {
		if line := fieldLine(written, field); line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, lineBreak)
}

// fieldLine is the line of a letter's field as the owner reads it, none where the letter holds none.
func fieldLine(written letter.Letter, field letter.Field) string {
	switch field {
	case letter.FieldMail:
		return mailLabel + written.Mail()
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
		return lineBreak + written.Message()
	}
	return ""
}

// labelled is a line of a label and its value, none where the value is empty.
func labelled(label, value string) string {
	if value == "" {
		return ""
	}
	return label + value
}

// salaryLine is the line of the salary a letter asks for, none where it asks for none.
func salaryLine(written letter.Letter) string {
	salary, hasSalary := written.Salary()
	switch {
	case !hasSalary:
		return ""
	case salary.IsOpen():
		return salaryLabel + fmt.Sprintf(openSalary, salary.Low, salary.Currency, salary.Period)
	default:
		return salaryLabel + fmt.Sprintf(closedSalary, salary.Low, salary.High, salary.Currency, salary.Period)
	}
}

// Deliver sends a letter to the chat as one attempt, in as many parts as Telegram needs, in order; an error at the
// first part not sent, so a retry sends the parts before it again.
func (telegram Telegram) Deliver(ctx context.Context, written letter.Letter) error {
	for _, part := range partsOf(textOf(written)) {
		if err := telegram.send(ctx, part); err != nil {
			return err
		}
	}
	return nil
}

// partsOf cuts a text into parts Telegram sends whole, each as long as it may be, the last what is left.
func partsOf(text string) []string {
	parts := []string{}
	start, units := 0, 0
	for place, character := range text {
		width := utf16.RuneLen(character)
		if units+width > longestPart {
			parts = append(parts, text[start:place])
			start, units = place, 0
		}
		units += width
	}
	return append(parts, text[start:])
}

// send sends one part to the chat, waiting for no longer than an answer takes.
func (telegram Telegram) send(ctx context.Context, part string) error {
	answering, cancel := context.WithTimeout(ctx, answerTimeout)
	defer cancel()
	form := url.Values{chatField: {telegram.Chat}, textField: {part}}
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
