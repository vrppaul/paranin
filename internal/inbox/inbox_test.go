package inbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
	"unicode/utf16"
)

// The bot the tests deliver through, and the chat it writes to; the path Telegram is asked at, the token in it; how
// Telegram answers a part it refuses; and the letters' file, in a folder of its own
const (
	testToken     = "123456:secret-token"
	testChat      = "42"
	sendingPath   = "/bot123456:secret-token/sendMessage"
	refusalAnswer = `{"ok":false,"error_code":400,"description":"Bad Request: chat not found"}`
	lettersFile   = "letters/messages.jsonl"
)

// The clients the tests write from: two of IPv4, and two IPv6 addresses of one /64 and one of another
const (
	firstClient      = "192.0.2.1"
	secondClient     = "192.0.2.2"
	firstIPv6        = "2001:db8:1:1::1"
	sameBlockIPv6    = "2001:db8:1:1:ffff::2"
	anotherBlockIPv6 = "2001:db8:1:2::1"
)

// The mode of a file its owner alone reads and writes
const ownerAlone os.FileMode = 0o600

// sentPart is what Telegram was asked to send: where, and the form it was sent.
type sentPart struct {
	path string
	form url.Values
}

// telegramStub stands for Telegram: it hands the test each part it was asked to send, and answers with the status
// the test sets. It runs outside a test's bubble, since a socket listened at in one would hold the bubble's clock.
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

// answeringTelegram is a stub that sends every part.
//
//wrapper:a table of cases names the Telegram it reaches by a function of the test alone
func answeringTelegram(test *testing.T) telegramStub {
	return telegramOf(test, http.StatusOK, "")
}

// refusingTelegram is a stub that refuses every part.
//
//wrapper:a table of cases names the Telegram it reaches by a function of the test alone
func refusingTelegram(test *testing.T) telegramStub {
	return telegramOf(test, http.StatusBadRequest, refusalAnswer)
}

// closedTelegram is a stub that answers nothing, its server closed.
func closedTelegram(test *testing.T) telegramStub {
	stub := answeringTelegram(test)
	stub.server.Close()
	return stub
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

// inboxOf is an inbox that keeps its letters in a folder of the test's and delivers them to a stub, and the path of
// its file.
func inboxOf(test *testing.T, stub telegramStub) (*Inbox, string) {
	path := filepath.Join(test.TempDir(), lettersFile)
	return New(path, stub.settings()), path
}

func letterOf(test *testing.T, fields Fields) Letter {
	letter, problems := Read(fields, contactOf(test))
	if len(problems) > 0 {
		test.Fatalf("Read(%+v) has problems %+v, want none", fields, problems)
	}
	return letter
}

// lineOf is a letter's line as the file keeps it.
func lineOf(test *testing.T, kept keptLetter) []byte {
	line, err := json.Marshal(kept)
	if err != nil {
		test.Fatalf("write %+v as JSON: %v", kept, err)
	}
	return append(line, lineEnd)
}

// A letter taken is kept as a line of its own, as it was written but trimmed, its lines a line feed's each and its
// stray bytes no character, in a file only its owner reads.
func TestALetterIsKeptAsALineTheOwnerAloneReads(test *testing.T) {
	cases := []struct {
		name   string
		fields Fields
		want   keptLetter
	}{
		{
			name: "a role with a salary, spaces round each field",
			fields: Fields{
				Source: SourceTerminal, Mail: " jane@example.test\n", Name: " Jane Hirer ", About: " a role ", Salary: " 3000 ",
				Currency: " EUR ", Message: "\n We have a role for you. \n",
			},
			want: keptLetter{
				Source: "terminal", Mail: fixtureMail, Name: fixtureName, About: roleChoice,
				Salary: &keptSalary{Low: 3000, High: 5000, Currency: fixtureMoney, Period: fixturePeriod}, Message: fixtureMessage,
			},
		},
		{
			name:   "a role past the soft maximum",
			fields: Fields{Source: SourceWeb, Mail: fixtureMail, Name: "", About: roleChoice, Salary: openBracket, Currency: fixtureMoney, Message: fixtureMessage},
			want: keptLetter{
				Source: "web", Mail: fixtureMail, Name: "", About: roleChoice,
				Salary: &keptSalary{Low: 9000, High: 0, Currency: fixtureMoney, Period: fixturePeriod}, Message: fixtureMessage,
			},
		},
		{
			name:   "a project, a currency sent with no salary",
			fields: Fields{Source: SourceWeb, Mail: fixtureMail, Name: fixtureName, About: projectChoice, Salary: "", Currency: fixtureMoney, Message: fixtureMessage},
			want:   keptLetter{Source: "web", Mail: fixtureMail, Name: fixtureName, About: projectChoice, Salary: nil, Message: fixtureMessage},
		},
		{
			name:   "a name and a message with bytes of no character",
			fields: Fields{Source: SourceWeb, Mail: fixtureMail, Name: "Jane\xffHirer", About: "", Salary: "", Currency: "", Message: "Hello\xc3"},
			want:   keptLetter{Source: "web", Mail: fixtureMail, Name: "Jane�Hirer", About: "", Salary: nil, Message: "Hello�"},
		},
		{
			name:   "a message of a browser's lines",
			fields: Fields{Source: SourceWeb, Mail: fixtureMail, Name: "", About: "", Salary: "", Currency: "", Message: "Hello,\r\nwe have a role."},
			want:   keptLetter{Source: "web", Mail: fixtureMail, Name: "", About: "", Salary: nil, Message: "Hello,\nwe have a role."},
		},
		{
			name:   "a message pasted with tabs",
			fields: Fields{Source: SourceWeb, Mail: fixtureMail, Name: "", About: "", Salary: "", Currency: "", Message: "Role:\tengineer\nPlace:\tremote"},
			want:   keptLetter{Source: "web", Mail: fixtureMail, Name: "", About: "", Salary: nil, Message: "Role:\tengineer\nPlace:\tremote"},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			stub := answeringTelegram(test)
			synctest.Test(test, func(test *testing.T) {
				inbox, path := inboxOf(test, stub)
				testCase.want.At = time.Now()
				if err := inbox.Take(context.Background(), letterOf(test, testCase.fields), netip.MustParseAddr(firstClient)); err != nil {
					test.Fatalf("Take(%+v) = %v, want nil", testCase.fields, err)
				}
				kept, readErr := os.ReadFile(path)
				status, statErr := os.Stat(path)
				if want := lineOf(test, testCase.want); !bytes.Equal(kept, want) || errors.Join(readErr, statErr) != nil || status.Mode().Perm() != ownerAlone {
					test.Errorf("the file holds %q, %v, its mode %v; want %q, its mode %v", kept, errors.Join(readErr, statErr), status.Mode().Perm(), want, ownerAlone)
				}
			})
		})
	}
}

// What came of a letter that fell short: delivered where the file could not keep it, kept where Telegram did not take
// it, and neither only where both failed; no error names the token.
func TestALetterKeptOrDeliveredIsSent(test *testing.T) {
	cases := []struct {
		name      string
		prepare   func(test *testing.T, path string)
		reach     func(test *testing.T) telegramStub
		want      FailureKind
		wantFull  bool
		wantLines int
		wantParts int
	}{
		{name: "a file at its bound", prepare: fillFile, reach: answeringTelegram, want: Unkept, wantFull: true, wantLines: 0, wantParts: 1},
		{name: "a folder that is a file", prepare: blockFolder, reach: answeringTelegram, want: Unkept, wantFull: false, wantLines: 0, wantParts: 1},
		{name: "a refusal", prepare: leaveFolder, reach: refusingTelegram, want: Undelivered, wantFull: false, wantLines: 1, wantParts: 1},
		{name: "no answer", prepare: leaveFolder, reach: closedTelegram, want: Undelivered, wantFull: false, wantLines: 1, wantParts: 0},
		{name: "a folder that is a file and a refusal", prepare: blockFolder, reach: refusingTelegram, want: Unsent, wantFull: false, wantLines: 0, wantParts: 1},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			stub := testCase.reach(test)
			inbox, path := inboxOf(test, stub)
			testCase.prepare(test, path)
			err := inbox.Take(context.Background(), letterOf(test, fieldsOfARole()), netip.MustParseAddr(firstClient))
			failure, isFailure := errors.AsType[*Failure](err)
			// a file that cannot be read holds no line
			kept, _ := os.ReadFile(path)
			lines, parts := bytes.Count(kept, []byte{lineEnd}), len(stub.takenParts())
			if !isFailure || failure.Kind != testCase.want || errors.Is(err, errFull) != testCase.wantFull || strings.Contains(err.Error(), testToken) ||
				lines != testCase.wantLines || parts != testCase.wantParts {
				test.Errorf("Take = %v, keeping %d lines, delivering %d parts; want a failure %d, full: %t, keeping %d, delivering %d",
					err, lines, parts, testCase.want, testCase.wantFull, testCase.wantLines, testCase.wantParts)
			}
		})
	}
}

// fillFile makes the letters' file as long as its bound, its bytes holes the disk keeps nothing for.
func fillFile(test *testing.T, path string) {
	if err := os.MkdirAll(filepath.Dir(path), folderMode); err != nil {
		test.Fatalf("make the letters' folder: %v", err)
	}
	if err := os.WriteFile(path, nil, fileMode); err != nil {
		test.Fatalf("make the letters' file: %v", err)
	}
	if err := os.Truncate(path, fileBound); err != nil {
		test.Fatalf("fill the letters' file: %v", err)
	}
}

// blockFolder puts a file where the letters' folder goes.
func blockFolder(test *testing.T, path string) {
	if err := os.WriteFile(filepath.Dir(path), nil, fileMode); err != nil {
		test.Fatalf("put a file in the letters' folder's place: %v", err)
	}
}

// leaveFolder leaves the letters' folder for the inbox to make.
func leaveFolder(*testing.T, string) {}

// A prune drops each letter that came more than a year before, and keeps the rest and a line a crash cut short,
// which the next letter is kept after on a line of its own.
func TestAPruneDropsTheLettersOfMoreThanAYear(test *testing.T) {
	stub := answeringTelegram(test)
	synctest.Test(test, func(test *testing.T) {
		inbox, path := inboxOf(test, stub)
		letter, start := letterOf(test, fieldsOfARole()), time.Now()
		if err := inbox.Take(context.Background(), letter, netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take of the older letter = %v, want nil", err)
		}
		time.Sleep(2 * 24 * time.Hour)
		newer := time.Now()
		if err := inbox.Take(context.Background(), letter, netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take of the newer letter = %v, want nil", err)
		}
		cutShort := []byte(`{"at":"2000-01-01T10:00:00Z","mail":"ja`)
		appendTo(test, path, cutShort)
		newest := time.Now()
		if err := inbox.Take(context.Background(), letter, netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take of the newest letter = %v, want nil", err)
		}
		time.Sleep(time.Until(start.AddDate(1, 0, 1)))
		if err := inbox.Prune(); err != nil {
			test.Fatalf("Prune = %v, want nil", err)
		}
		want := slices.Concat(lineOf(test, keptAs(letter, newer)), cutShort, []byte{lineEnd}, lineOf(test, keptAs(letter, newest)))
		if kept, err := os.ReadFile(path); err != nil || !bytes.Equal(kept, want) {
			test.Errorf("after a prune the file holds %q, %v; want %q", kept, err, want)
		}
	})
}

func appendTo(test *testing.T, path string, line []byte) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, fileMode)
	if err != nil {
		test.Fatalf("open the letters' file: %v", err)
	}
	if _, err := file.Write(line); err != nil {
		test.Fatalf("append to the letters' file: %v", err)
	}
	if err := file.Close(); err != nil {
		test.Fatalf("close the letters' file: %v", err)
	}
}

// A client writes five letters in ten minutes and everyone fifty; an IPv6 client is its /64; a client may write
// again once its letters are ten minutes old.
func TestTheRatesHoldEachClientAndEveryone(test *testing.T) {
	cases := []struct {
		name    string
		earlier []string
		wait    time.Duration
		last    string
		want    bool
	}{
		{name: "a client's fifth", earlier: slices.Repeat([]string{firstClient}, 4), wait: 0, last: firstClient, want: true},
		{name: "a client's sixth", earlier: slices.Repeat([]string{firstClient}, 5), wait: 0, last: firstClient, want: false},
		{name: "another client's first", earlier: slices.Repeat([]string{firstClient}, 5), wait: 0, last: secondClient, want: true},
		{name: "a client's sixth, ten minutes on", earlier: slices.Repeat([]string{firstClient}, 5), wait: 10 * time.Minute, last: firstClient, want: true},
		{name: "a client's sixth, nearly ten minutes on", earlier: slices.Repeat([]string{firstClient}, 5), wait: 10*time.Minute - time.Second, last: firstClient, want: false},
		{name: "a sixth from the same /64", earlier: slices.Repeat([]string{firstIPv6}, 5), wait: 0, last: sameBlockIPv6, want: false},
		{name: "a first from another /64", earlier: slices.Repeat([]string{firstIPv6}, 5), wait: 0, last: anotherBlockIPv6, want: true},
		{name: "a sixth from an IPv4 address written as IPv6", earlier: slices.Repeat([]string{firstClient}, 5), wait: 0, last: "::ffff:" + firstClient, want: false},
		{name: "everyone's fiftieth", earlier: manyClients(49), wait: 0, last: secondClient, want: true},
		{name: "everyone's fifty-first", earlier: manyClients(50), wait: 0, last: secondClient, want: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			stub := answeringTelegram(test)
			synctest.Test(test, func(test *testing.T) {
				inbox, _ := inboxOf(test, stub)
				letter := letterOf(test, fieldsOfARole())
				for _, client := range testCase.earlier {
					if err := inbox.Take(context.Background(), letter, netip.MustParseAddr(client)); err != nil {
						test.Fatalf("Take from %s = %v, want nil", client, err)
					}
				}
				time.Sleep(testCase.wait)
				err := inbox.Take(context.Background(), letter, netip.MustParseAddr(testCase.last))
				failure, isFailure := errors.AsType[*Failure](err)
				if taken, refused := err == nil, isFailure && failure.Kind == TooMany; taken != testCase.want || refused == testCase.want {
					test.Errorf("Take from %s after %v = %v; want it taken: %t", testCase.last, testCase.earlier, err, testCase.want)
				}
			})
		})
	}
}

// manyClients are as many addresses, no two alike and none of the tests' named clients.
func manyClients(count int) []string {
	clients := []string{}
	for host := range count {
		clients = append(clients, netip.AddrFrom4([4]byte{198, 51, 100, byte(host + 1)}).String())
	}
	return clients
}

// Every field of a letter reaches the text the owner reads: where it came from, its mail, its name, what it is about,
// its salary's bracket and currency, and its message, sent as plain text with its lines ended by line feeds alone.
func TestEveryFieldOfALetterReachesTheOwnersText(test *testing.T) {
	cases := []struct {
		name    string
		fields  Fields
		reaches []string
	}{
		{
			name:    "a role from the web",
			fields:  fieldsOfARole(),
			reaches: []string{fixtureMail, fixtureName, roleChoice, secondBracket, fixtureMoney, fixtureMessage},
		},
		{
			name:    "a role past the soft maximum",
			fields:  Fields{Source: SourceWeb, Mail: fixtureMail, Name: fixtureName, About: roleChoice, Salary: openBracket, Currency: fixtureMoney, Message: fixtureMessage},
			reaches: []string{openBracket, fixtureMoney},
		},
		{
			name:    "a mail alone from the terminal, a message of lines",
			fields:  Fields{Source: SourceTerminal, Mail: fixtureMail, Name: "", About: "", Salary: "", Currency: "", Message: "Hello,\r\nwe have a role."},
			reaches: []string{fixtureMail, "Hello,\nwe have a role."},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			stub := answeringTelegram(test)
			inbox, _ := inboxOf(test, stub)
			if err := inbox.Take(context.Background(), letterOf(test, testCase.fields), netip.MustParseAddr(firstClient)); err != nil {
				test.Fatalf("Take = %v, want nil", err)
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
func TestTheSourceOfALetterReachesTheOwnersText(test *testing.T) {
	texts := []string{}
	for _, source := range []Source{SourceWeb, SourceTerminal} {
		stub := answeringTelegram(test)
		inbox, _ := inboxOf(test, stub)
		fields := fieldsOfARole()
		fields.Source = source
		if err := inbox.Take(context.Background(), letterOf(test, fields), netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take from %v = %v, want nil", source, err)
		}
		texts = append(texts, sentText(stub))
	}
	if texts[0] == texts[1] {
		test.Errorf("a letter from the web and one from the terminal were sent as %q, want the texts to differ", texts[0])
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

// A letter longer than Telegram sends at once reaches it in parts, in order, each as long as Telegram takes, which
// it counts in UTF-16.
func TestALongLetterReachesTelegramInParts(test *testing.T) {
	stub := answeringTelegram(test)
	inbox, _ := inboxOf(test, stub)
	fields := fieldsOfARole()
	// a clef is two units of UTF-16, so the message is three parts' worth of them
	fields.Message = strings.Repeat("𝄞", 5000)
	letter := letterOf(test, fields)
	if err := inbox.Take(context.Background(), letter, netip.MustParseAddr(firstClient)); err != nil {
		test.Fatalf("Take = %v, want nil", err)
	}
	sent, longest := "", 0
	parts := stub.takenParts()
	for _, part := range parts {
		text := part.form.Get(textField)
		sent += text
		longest = max(longest, len(utf16.Encode([]rune(text))))
	}
	if sent != letter.text() || len(parts) != 3 || longest > 4096 {
		test.Errorf("Telegram was sent %d parts, the longest of %d units, the letter whole: %t; want three of 4096 at most, the letter whole",
			len(parts), longest, sent == letter.text())
	}
}

// Wherever a host writes out how it reaches Telegram, in a log by any verb, or its token as JSON, the token is masked.
func TestTheTokenIsNeverWrittenOut(test *testing.T) {
	telegram := answeringTelegram(test).settings()
	encoded, err := json.Marshal(telegram.Token)
	written := fmt.Sprintf("%v %+v %#v %s", telegram, telegram, telegram, telegram.Token) + string(encoded)
	if err != nil || strings.Contains(written, testToken) {
		test.Errorf("a Telegram is written out as %q, %v; want its token masked", written, err)
	}
}
