package inbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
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

// telegramStub stands for Telegram: it hands the test each part it was asked to send, and answers with the status
// the test sets.
type telegramStub struct {
	server *httptest.Server
	parts  chan sentPart
}

// keptPerTest is how many parts a stub keeps for its test to read
const keptPerTest = 64

// telegramOf is a stub that answers each part with a status and a body, closed when the test ends.
func telegramOf(test *testing.T, status int, body string) telegramStub {
	parts := make(chan sentPart, keptPerTest)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		takePart(writer, request, parts, status, body)
	}))
	test.Cleanup(server.Close)
	return telegramStub{server: server, parts: parts}
}

// takePart reads a part off a request, hands it on, and answers with a status and a body.
func takePart(writer http.ResponseWriter, request *http.Request, parts chan<- sentPart, status int, body string) {
	// a form that does not read is handed on empty, which no test wants
	_ = request.ParseForm()
	parts <- sentPart{path: request.URL.Path, form: request.PostForm}
	writer.WriteHeader(status)
	_, _ = io.WriteString(writer, body)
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
	return Telegram{
		Client: &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}, Address: stub.server.URL, Token: testToken,
		Chat: testChat,
	}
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
			stub := telegramOf(test, http.StatusOK, "")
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
		stub := telegramOf(test, http.StatusOK, "")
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
	stub := telegramOf(test, http.StatusOK, "")
	if err := stub.settings().Deliver(context.Background(), letterOf(test, fieldsOfARole())); err != nil {
		test.Fatalf("Deliver = %v, want nil", err)
	}
	parts := stub.takenParts()
	if len(parts) != 1 || parts[0].path != sendingPath || parts[0].form.Get(chatField) != testChat {
		test.Errorf("Telegram was sent %+v, want one part at %q for the chat %q", parts, sendingPath, testChat)
	}
}

// A refusal no retry changes is told as such; a rate limit and a fault of the network are not.
func TestOnlyARefusalOfTheRequestIsFinal(test *testing.T) {
	cases := []struct {
		name  string
		reach func(test *testing.T) telegramStub
		want  bool
	}{
		{name: "a bad request", reach: func(test *testing.T) telegramStub { return telegramOf(test, http.StatusBadRequest, refusalAnswer) }, want: true},
		{name: "a rate limit", reach: func(test *testing.T) telegramStub {
			return telegramOf(test, http.StatusTooManyRequests, rateLimitAnswer)
		}, want: false},
		{name: "a server fault", reach: func(test *testing.T) telegramStub { return telegramOf(test, http.StatusBadGateway, "") }, want: false},
		{name: "no answer", reach: closedTelegram, want: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			err := testCase.reach(test).settings().Deliver(context.Background(), letterOf(test, fieldsOfARole()))
			if _, isFinal := errors.AsType[*outbox.Refusal](err); isFinal != testCase.want {
				test.Errorf("Deliver = %v, final: %t; want final: %t", err, isFinal, testCase.want)
			}
		})
	}
}

// A letter longer than Telegram sends at once reaches it in parts, in order, each as long as Telegram takes, which
// it counts in UTF-16.
func TestALongLetterReachesTelegramInParts(test *testing.T) {
	stub := telegramOf(test, http.StatusOK, "")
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
		name  string
		reach func(test *testing.T) telegramStub
	}{
		{name: "a refusal", reach: func(test *testing.T) telegramStub { return telegramOf(test, http.StatusBadRequest, refusalAnswer) }},
		{name: "no answer", reach: closedTelegram},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			err := testCase.reach(test).settings().Deliver(context.Background(), letterOf(test, fieldsOfARole()))
			if err == nil || strings.Contains(err.Error(), testToken) {
				test.Errorf("Deliver = %v, want an error that names no token", err)
			}
		})
	}
}

// closedTelegram is a stub that answers nothing, its server closed.
func closedTelegram(test *testing.T) telegramStub {
	stub := telegramOf(test, http.StatusOK, "")
	stub.server.Close()
	return stub
}

// A part Telegram asks to send again later is an error that says how long to wait, as Telegram says.
func TestARateLimitedPartAsksToWaitAsLongAsTelegramSays(test *testing.T) {
	stub := telegramOf(test, http.StatusTooManyRequests, rateLimitAnswer)
	err := stub.settings().Deliver(context.Background(), letterOf(test, fieldsOfARole()))
	asked, isAsked := errors.AsType[*outbox.RetryAfter](err)
	if !isAsked || asked.After != rateLimitSeconds*time.Second {
		test.Errorf("Deliver = %v, want a *outbox.RetryAfter of %v", err, rateLimitSeconds*time.Second)
	}
}

// Wherever a host writes out how it reaches Telegram, in a log by any verb, or its token as JSON, the token is masked.
func TestTheTokenIsNeverWrittenOut(test *testing.T) {
	telegram := telegramOf(test, http.StatusOK, "").settings()
	encoded, err := json.Marshal(telegram.Token)
	written := fmt.Sprintf("%v %+v %#v %s", telegram, telegram, telegram, telegram.Token) + string(encoded)
	if err != nil || strings.Contains(written, testToken) {
		test.Errorf("a Telegram is written out as %q, %v; want its token masked", written, err)
	}
}
