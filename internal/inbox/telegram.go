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

// How long an answer to each part is waited for: Telegram answers at once, and the reader waits for the last part
const answerTimeout = 10 * time.Second

// The most of an answer read: Telegram answers a part sent with the message it made, and one refused with a line
// saying why, each well within it. An answer read to its end lets the client send the next part on its connection.
const longestAnswer = 16 << 10

// How the owner reads a letter in Telegram: a line for each field it has, then its message after a blank line
const (
	sourceLabel  = "From: "
	mailLabel    = "Mail: "
	nameLabel    = "Name: "
	aboutLabel   = "About: "
	salaryLabel  = "Salary: "
	closedSalary = "%d–%d %s a %s"
	openSalary   = "%d+ %s a %s"
)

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

// refusal is what Telegram says of a part it did not send.
type refusal struct {
	Description string `json:"description"`
}

// sourceWords say where a letter was written, as the owner reads it.
func sourceWords() map[Source]string {
	return map[Source]string{SourceWeb: "the web page", SourceTerminal: "the terminal, over ssh"}
}

// text is a letter as the owner reads it in Telegram.
func (letter Letter) text() string {
	lines := []string{sourceLabel + sourceWords()[letter.source], mailLabel + letter.mail}
	if letter.name != "" {
		lines = append(lines, nameLabel+letter.name)
	}
	if letter.about != "" {
		lines = append(lines, aboutLabel+letter.about)
	}
	if letter.salary != nil {
		lines = append(lines, salaryLabel+letter.salary.text())
	}
	return strings.Join(lines, lineBreak) + lineBreak + lineBreak + letter.message
}

// text is a salary as the owner reads it: its bracket's ends, or its low end and a plus where it is open, its currency
// and its period.
func (salary *askedSalary) text() string {
	bracket := salary.bracket
	if bracket.IsOpen() {
		return fmt.Sprintf(openSalary, bracket.Low, salary.currency, salary.period)
	}
	return fmt.Sprintf(closedSalary, bracket.Low, bracket.High, salary.currency, salary.period)
}

// deliver sends a text to the chat, in as many parts as Telegram needs, in order; an error at the first part not
// sent.
func (telegram Telegram) deliver(ctx context.Context, text string) error {
	for _, part := range partsOf(text) {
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
	return fmt.Errorf("telegram refused a part with %d: %q", status, refused.Description)
}

// withoutAddress is an error of a request with the address it went to cut out, since the address holds the token.
func withoutAddress(err error) error {
	if addressed, isAddressed := errors.AsType[*url.Error](err); isAddressed {
		return addressed.Err
	}
	return err
}
