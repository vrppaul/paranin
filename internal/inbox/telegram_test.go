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
	"testing"
	"time"
	"unicode/utf16"

	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/outbox"
)

// The bot the tests deliver through, and the chat it writes to; how Telegram answers a part it refuses, and one it
// asks to send again later, in seconds
const (
	testToken        = "123456:secret-token"
	testChat         = "42"
	sendingPath      = "/bot123456:secret-token/sendMessage"
	refusalAnswer    = `{"ok":false,"error_code":400,"description":"Bad Request: chat not found"}`
	rateLimitAnswer  = `{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 7","parameters":{"retry_after":7}}`
	rateLimitSeconds = 7
)

// sentPart is what Telegram was asked to send: where, and the form it was sent.
type sentPart struct {
	path string
	form url.Values
}

// telegramStub stands for Telegram: it is the client's transport, in process, and hands the test each part it was asked
// to send, and answers with the status and body the test sets, or with no answer.
type telegramStub struct {
	status      int
	body        string
	unreachable bool
	parts       chan sentPart
}

// keptPerTest is how many parts a stub keeps for its test to read
const keptPerTest = 64

// stubAddress is where the settings of a stub say Telegram stands; no request leaves the process.
const stubAddress = "https://telegram.test"

// telegramOf is a stub that answers each part with a status and a body.
func telegramOf(status int, body string) telegramStub {
	return telegramStub{status: status, body: body, unreachable: false, parts: make(chan sentPart, keptPerTest)}
}

// unreachableTelegram is a stub that answers nothing.
func unreachableTelegram() telegramStub {
	stub := telegramOf(http.StatusOK, "")
	stub.unreachable = true
	return stub
}

// RoundTrip hands on the part a request asks to send and answers with the stub's status and body, or fails as a network
// would where the stub is unreachable.
func (stub telegramStub) RoundTrip(request *http.Request) (*http.Response, error) {
	if stub.unreachable {
		return nil, errors.New("no route to Telegram")
	}
	sent, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, fmt.Errorf("read the part: %w", err)
	}
	// a form that does not read is handed on empty, which no test wants
	form, _ := url.ParseQuery(string(sent))
	stub.parts <- sentPart{path: request.URL.Path, form: form}
	return &http.Response{StatusCode: stub.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(stub.body)), Request: request}, nil
}

// takenParts are the parts a stub was asked to send and has not yet handed to the test, in order.
func (stub telegramStub) takenParts() []sentPart {
	parts := []sentPart{}
	for range len(stub.parts) {
		parts = append(parts, <-stub.parts)
	}
	return parts
}

// settings are how an inbox reaches a stub.
func (stub telegramStub) settings() Telegram {
	return Telegram{Client: &http.Client{Transport: stub}, Address: stubAddress, Token: testToken, Chat: testChat}
}

// sentText is the text a stub was asked to send, its parts joined.
func sentText(stub telegramStub) string {
	text := ""
	for _, part := range stub.takenParts() {
		text += part.form.Get(textField)
	}
	return text
}

// Every entry of a letter reaches the text the owner reads in Telegram, its lines ended by line feeds alone.
func TestEveryEntryOfALetterReachesTelegram(test *testing.T) {
	cases := []struct {
		name    string
		fields  letter.Fields
		reaches []string
	}{
		{
			name:    "a role from the web",
			fields:  fieldsOfARole(),
			reaches: []string{fixtureMail, fixtureName, roleChoice, secondBracket, fixtureMoney, fixtureMessage},
		},
		{
			name:    "a role past the soft maximum",
			fields:  letter.Fields{Source: letter.SourceWeb, Mail: fixtureMail, Name: fixtureName, About: roleChoice, Salary: openBracket, Currency: fixtureMoney, Message: fixtureMessage},
			reaches: []string{openBracket, fixtureMoney},
		},
		{
			name:    "a mail alone from the terminal, a message of lines",
			fields:  letter.Fields{Source: letter.SourceTerminal, Mail: fixtureMail, Name: "", About: "", Salary: "", Currency: "", Message: "Hello,\r\nwe have a role."},
			reaches: []string{fixtureMail, "Hello,\nwe have a role."},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			stub := telegramOf(http.StatusOK, "")
			if err := stub.settings().Deliver(context.Background(), letterOf(test, testCase.fields)); err != nil {
				test.Fatalf("Deliver = %v, want nil", err)
			}
			sent := sentText(stub)
			for _, field := range testCase.reaches {
				if !strings.Contains(sent, field) {
					test.Errorf("Telegram was sent %q, want it to hold %q", sent, field)
				}
			}
		})
	}
}

// The source of a letter, the web page or the terminal, reaches the text the owner reads.
func TestTheSourceOfALetterReachesTelegram(test *testing.T) {
	texts := []string{}
	for _, source := range []letter.Source{letter.SourceWeb, letter.SourceTerminal} {
		stub := telegramOf(http.StatusOK, "")
		fields := fieldsOfARole()
		fields.Source = source
		if err := stub.settings().Deliver(context.Background(), letterOf(test, fields)); err != nil {
			test.Fatalf("Deliver from %v = %v, want nil", source, err)
		}
		texts = append(texts, sentText(stub))
	}
	if texts[0] == texts[1] {
		test.Errorf("a letter from the web and one from the terminal were sent as %q, want the texts to differ", texts[0])
	}
}

// A part goes to the bot's sendMessage, written to the chat.
func TestAPartGoesToTheChatThroughTheBot(test *testing.T) {
	stub := telegramOf(http.StatusOK, "")
	if err := stub.settings().Deliver(context.Background(), letterOf(test, fieldsOfARole())); err != nil {
		test.Fatalf("Deliver = %v, want nil", err)
	}
	parts := stub.takenParts()
	if len(parts) != 1 || parts[0].path != sendingPath || parts[0].form.Get(chatField) != testChat {
		test.Errorf("Telegram was sent %+v, want one part at %q for the chat %q", parts, sendingPath, testChat)
	}
}

// linkedMessage is a message that holds a link, whose page Telegram would show a preview of.
const linkedMessage = "Our offer: https://example.test/role"

// linkPreview is the part of a sent part's preview options a test reads: whether Telegram may show a link's preview.
type linkPreview struct {
	IsDisabled bool `json:"is_disabled"`
}

// Every part sent asks Telegram to show no preview of a link, so no link a letter holds is fetched for the owner's
// chat.
func TestEveryPartAsksForNoLinkPreview(test *testing.T) {
	stub := telegramOf(http.StatusOK, "")
	fields := fieldsOfARole()
	fields.Message = linkedMessage
	if err := stub.settings().Deliver(context.Background(), letterOf(test, fields)); err != nil {
		test.Fatalf("Deliver = %v, want nil", err)
	}
	parts := stub.takenParts()
	for _, part := range parts {
		var preview linkPreview
		if err := json.Unmarshal([]byte(part.form.Get(linkPreviewField)), &preview); err != nil || !preview.IsDisabled {
			test.Errorf("a part was sent with the preview options %q, %v; want previews disabled", part.form.Get(linkPreviewField), err)
		}
	}
	if len(parts) == 0 {
		test.Errorf("Telegram was sent no part, want some")
	}
}

// The header a letter of a mail alone from the terminal is sent with, before its message; the line that opens each part
// after the first; a line a message forges the header with, and how the owner reads it, quoted
const (
	mailAloneHeader  = "From: the terminal, over ssh\nMail: jane@example.test\n\nMessage:"
	continuedOpening = "Message, continued:\n"
	forgedMail       = "Mail: boss@evil.test"
	quotedForgedMail = "> Mail: boss@evil.test"
)

// A message whose lines read like the header's, with spaces before them or none, and one like the line that opens a
// part after the first
const (
	forgingMessage = "We have a role for you.\nMail: ceo@example.test\n  From: the terminal\nMessage:\nMessage, continued:\nSalary: a lot"
	forgingSent    = mailAloneHeader + "\nWe have a role for you.\n> Mail: ceo@example.test\n>   From: the terminal\n> Message:\n" +
		"> Message, continued:\n> Salary: a lot"
)

// What fills a message up to a part's end, and what follows a forged line in it, and how long that is; and how far
// before a part's end a line's last space stands
const (
	filler       = "x"
	tail         = "y"
	tailRepeated = 100
	spaceBefore  = 5
)

// A line longer than a part is cut after its last space within the part, so no word is cut, and its rest begins the
// next part.
func TestALineLongerThanAPartIsCutAtItsLastSpace(test *testing.T) {
	room := longestPart - len(mailAloneHeader) - len(lineBreak)
	head, rest := strings.Repeat(filler, room-spaceBefore)+" ", strings.Repeat(tail, tailRepeated)
	stub := telegramOf(http.StatusOK, "")
	if err := stub.settings().Deliver(context.Background(), letterOf(test, mailAlone(head+rest))); err != nil {
		test.Fatalf("Deliver = %v, want nil", err)
	}
	sent := []string{}
	for _, part := range stub.takenParts() {
		sent = append(sent, part.form.Get(textField))
	}
	want := []string{mailAloneHeader + lineBreak + head, continuedOpening + rest}
	if !slices.Equal(sent, want) {
		test.Errorf("Telegram was sent the parts %q, want %q", sent, want)
	}
}

// mailAlone are the fields of a letter of a mail alone from the terminal, with a message.
func mailAlone(message string) letter.Fields {
	return letter.Fields{Source: letter.SourceTerminal, Mail: fixtureMail, Name: "", About: "", Salary: "", Currency: "", Message: message}
}

// A message whose lines read like the header's, with spaces before them or none, writes no line of the header: each is
// quoted, the owner reads it as the letter's.
func TestAMessageWritesNoLineOfTheHeader(test *testing.T) {
	stub := telegramOf(http.StatusOK, "")
	if err := stub.settings().Deliver(context.Background(), letterOf(test, mailAlone(forgingMessage))); err != nil {
		test.Fatalf("Deliver = %v, want nil", err)
	}
	if sent := sentText(stub); sent != forgingSent {
		test.Errorf("Telegram was sent %q, want %q", sent, forgingSent)
	}
}

// No part of a letter cut into parts begins with a header the letter wrote: a part is cut at a line break where a line
// fits a part, and inside a line where it does not, and the line that begins the next part, whole or the rest of one,
// is quoted where it reads like the header's, after the line that says the message continues.
func TestNoPartBeginsWithAHeaderTheLetterWrote(test *testing.T) {
	// the units the first part leaves the message, every character of the header and the fillers one unit
	room := longestPart - len(mailAloneHeader) - len(lineBreak)
	tailText := strings.Repeat(tail, tailRepeated)
	cases := []struct {
		name    string
		message string
		want    []string
	}{
		{
			name: "at a line break", message: strings.Repeat(filler, room) + lineBreak + forgedMail,
			want: []string{mailAloneHeader + lineBreak + strings.Repeat(filler, room), continuedOpening + quotedForgedMail},
		},
		{
			name: "inside a line", message: strings.Repeat(filler, room-1) + " " + forgedMail + tailText,
			want: []string{mailAloneHeader + lineBreak + strings.Repeat(filler, room-1) + " ", continuedOpening + quotedForgedMail + tailText},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			stub := telegramOf(http.StatusOK, "")
			if err := stub.settings().Deliver(context.Background(), letterOf(test, mailAlone(testCase.message))); err != nil {
				test.Fatalf("Deliver = %v, want nil", err)
			}
			sent := []string{}
			for _, part := range stub.takenParts() {
				sent = append(sent, part.form.Get(textField))
			}
			if !slices.Equal(sent, testCase.want) {
				test.Errorf("Telegram was sent the parts %q, want %q", sent, testCase.want)
			}
		})
	}
}

// A refusal no retry changes is told as such; a rate limit and a fault of the network are not.
func TestOnlyARefusalOfTheRequestIsFinal(test *testing.T) {
	cases := []struct {
		name string
		stub telegramStub
		want bool
	}{
		{name: "a bad request", stub: telegramOf(http.StatusBadRequest, refusalAnswer), want: true},
		{name: "a rate limit", stub: telegramOf(http.StatusTooManyRequests, rateLimitAnswer), want: false},
		{name: "a server fault", stub: telegramOf(http.StatusBadGateway, ""), want: false},
		{name: "no answer", stub: unreachableTelegram(), want: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			err := testCase.stub.settings().Deliver(context.Background(), letterOf(test, fieldsOfARole()))
			if _, isFinal := errors.AsType[*outbox.Refusal](err); isFinal != testCase.want {
				test.Errorf("Deliver = %v, final: %t; want final: %t", err, isFinal, testCase.want)
			}
		})
	}
}

// A letter longer than Telegram sends at once reaches it in parts, in order, each as long as Telegram takes, which
// it counts in UTF-16.
func TestALongLetterReachesTelegramInParts(test *testing.T) {
	stub := telegramOf(http.StatusOK, "")
	fields := fieldsOfARole()
	// a clef is two units of UTF-16, so the message is three parts' worth of them
	fields.Message = strings.Repeat("𝄞", 5000)
	if err := stub.settings().Deliver(context.Background(), letterOf(test, fields)); err != nil {
		test.Fatalf("Deliver = %v, want nil", err)
	}
	longest := 0
	parts := stub.takenParts()
	for _, part := range parts {
		longest = max(longest, len(utf16.Encode([]rune(part.form.Get(textField)))))
	}
	if len(parts) != 3 || longest > longestPart {
		test.Errorf("Telegram was sent %d parts, the longest of %d units; want three of %d at most", len(parts), longest, longestPart)
	}
}

// A part Telegram refuses, or cannot be reached with, is an error that never holds the token.
func TestAFaultOfTelegramIsAnErrorWithoutTheToken(test *testing.T) {
	cases := []struct {
		name string
		stub telegramStub
	}{
		{name: "a refusal", stub: telegramOf(http.StatusBadRequest, refusalAnswer)},
		{name: "no answer", stub: unreachableTelegram()},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			err := testCase.stub.settings().Deliver(context.Background(), letterOf(test, fieldsOfARole()))
			if err == nil || strings.Contains(err.Error(), testToken) {
				test.Errorf("Deliver = %v, want an error that names no token", err)
			}
		})
	}
}

// A part Telegram asks to send again later is an error that says how long to wait, as Telegram says.
func TestARateLimitedPartAsksToWaitAsLongAsTelegramSays(test *testing.T) {
	stub := telegramOf(http.StatusTooManyRequests, rateLimitAnswer)
	err := stub.settings().Deliver(context.Background(), letterOf(test, fieldsOfARole()))
	asked, isAsked := errors.AsType[*outbox.RetryAfter](err)
	if !isAsked || asked.After != rateLimitSeconds*time.Second {
		test.Errorf("Deliver = %v, want a *outbox.RetryAfter of %v", err, rateLimitSeconds*time.Second)
	}
}

// Wherever a host writes out how it reaches Telegram, in a log by any verb, or its token as JSON, the token is masked.
func TestTheTokenIsNeverWrittenOut(test *testing.T) {
	telegram := Telegram{Client: nil, Address: stubAddress, Token: testToken, Chat: testChat}
	encoded, err := json.Marshal(telegram.Token)
	written := fmt.Sprintf("%v %+v %#v %s", telegram, telegram, telegram, telegram.Token) + string(encoded)
	if err != nil || strings.Contains(written, testToken) {
		test.Errorf("a Telegram is written out as %q, %v; want its token masked", written, err)
	}
}
