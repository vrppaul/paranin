package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"

	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/hosting/web"
	"github.com/vrppaul/paranin/internal/inbox"
	"github.com/vrppaul/paranin/internal/release"
)

// A reload, asked by SIGHUP or by a change in the folders, takes good content and refuses content with faults,
// keeping what the site served; a stop then ends the site cleanly. The log tells a reload taken, with what its content
// warns of, from one refused, by its level.
func TestTheSiteAnswersItsSignals(test *testing.T) {
	cases := []struct {
		name        string
		replacement string
		ask         func(tested siteUnderTest)
		wantName    string
		wantLog     []slog.Level
	}{
		{
			name: "a reload of good content", replacement: "name: Mira Other", ask: askBySignal, wantName: "Mira Other",
			wantLog: []slog.Level{slog.LevelWarn, slog.LevelInfo, slog.LevelWarn, slog.LevelInfo},
		},
		{
			name: "a reload of faulty content", replacement: `name: ""`, ask: askBySignal, wantName: "Mira Example",
			wantLog: []slog.Level{slog.LevelWarn, slog.LevelError, slog.LevelInfo},
		},
		{
			name: "a change in the folders", replacement: "name: Mira Other", ask: askByChange, wantName: "Mira Other",
			wantLog: []slog.Level{slog.LevelWarn, slog.LevelInfo, slog.LevelWarn, slog.LevelInfo},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			// In a bubble, a site that never takes what the test asks leaves every goroutine waiting, which synctest
			// reports, where outside one the test would hang
			synctest.Test(test, func(test *testing.T) {
				folder := fixtures.Copy(test, fixtures.ContentFolder(test))
				tested := testSite(test, folder)
				fixtures.ReplaceIn(test, folder, "profile.yaml", "name: Mira Example", testCase.replacement)
				code, seen := answerUntilStopped(tested, testCase.ask)
				name := tested.running.store.Current().Snapshot.Content.Profile.Person.Name
				if code != succeeded || name != testCase.wantName || !slices.Equal(seen, testCase.wantLog) {
					test.Errorf("exit %d with the name %q, logging %+v; want exit %d with %q, logging %+v",
						code, name, seen, succeeded, testCase.wantName, testCase.wantLog)
				}
			})
		})
	}
}

// How many records a test of the site's log keeps, more than a start, a reload and a stop write
const recordsKept = 16

// answerUntilStopped starts a site answering, asks it what a case asks, stops it, and hands back its exit code and the
// levels of the records it logged.
func answerUntilStopped(tested siteUnderTest, ask func(tested siteUnderTest)) (int, []slog.Level) {
	records := make(chan slog.Record, recordsKept)
	tested.running.logger = slog.New(fixtures.RecordedLog{Records: records})
	stopping, stop := context.WithCancel(context.Background())
	exits := make(chan int, 1)
	go func() { exits <- tested.running.answer(stopping) }()
	ask(tested)
	stop()
	code := <-exits
	close(records)
	seen := []slog.Level{}
	for record := range records {
		seen = append(seen, record.Level)
	}
	return code, seen
}

// askBySignal asks a site to load its release again by SIGHUP.
func askBySignal(tested siteUnderTest) {
	tested.running.reloads <- syscall.SIGHUP
}

// askByChange tells a site its folders changed and held still, as its watch does.
func askByChange(tested siteUnderTest) {
	tested.changes <- struct{}{}
}

// A server that fails ends the site, and the program says so in its exit.
func TestASiteWhoseServerFailsExitsFailed(test *testing.T) {
	running := testSite(test, fixtures.ContentFolder(test)).running
	running.failures <- errors.New("the port went away")
	if code := running.answer(context.Background()); code != failed {
		test.Errorf("exit %d, want %d", code, failed)
	}
}

// A stop shuts every server down, and a server that does not stop cleanly makes the exit say so.
func TestAStopShutsEveryServerDown(test *testing.T) {
	cases := []struct {
		name  string
		fault error
		want  int
	}{
		{name: "every server stops cleanly", fault: nil, want: succeeded},
		{name: "a server does not stop cleanly", fault: errors.New("a session would not end"), want: failed},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			running := testSite(test, fixtures.ContentFolder(test)).running
			first, second := &stoppingServer{fault: nil, stopped: false}, &stoppingServer{fault: testCase.fault, stopped: false}
			running.servers = []server{first, second}
			stopping, stop := context.WithCancel(context.Background())
			stop()
			if code := running.answer(stopping); code != testCase.want || !first.stopped || !second.stopped {
				test.Errorf("exit %d, the servers stopped %t and %t; want exit %d and both stopped", code, first.stopped,
					second.stopped, testCase.want)
			}
		})
	}
}

// How long a test's Accept header is: the longest header line nginx takes, and one over the bound and its slack
const (
	longestLineAcceptLength = 8 << 10
	oversizedAcceptLength   = 32 << 10
)

// A request whose head is over the bound is refused before any handler reads it; one nginx would pass is answered.
func TestTheServerRefusesAHeadOverItsBound(test *testing.T) {
	cases := []struct {
		name         string
		acceptLength int
		want         int
	}{
		{name: "the longest header line nginx takes", acceptLength: longestLineAcceptLength, want: http.StatusNoContent},
		{name: "a head over the bound", acceptLength: oversizedAcceptLength, want: http.StatusRequestHeaderFieldsTooLarge},
	}
	answering := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusNoContent) })
	// The bound is held where net/http reads the connection, so the test reads it over a socket
	listening := httptest.NewUnstartedServer(nil)
	listening.Config = newServer(answering, slog.New(slog.DiscardHandler))
	listening.Start()
	defer listening.Close()
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			request, err := http.NewRequestWithContext(test.Context(), http.MethodGet, listening.URL, nil)
			if err != nil {
				test.Fatalf("NewRequestWithContext(%q) = %v, want no error", listening.URL, err)
			}
			request.Header.Set("Accept", strings.Repeat("a", testCase.acceptLength))
			response, err := listening.Client().Do(request)
			if err != nil {
				test.Fatalf("GET with an Accept of %d bytes = %v, want an answer", testCase.acceptLength, err)
			}
			defer response.Body.Close()
			if response.StatusCode != testCase.want {
				test.Errorf("GET with an Accept of %d bytes = %d, want %d", testCase.acceptLength, response.StatusCode, testCase.want)
			}
		})
	}
}

// The fields of a letter that reads, as the page posts them, and the mail it holds, which the file keeps
const (
	postedLetter = "mail=mira%40example.test&message=Hello%2C+Pavel."
	postedMail   = "mira@example.test"
)

// A letter posted to the site is kept in the file at the path the environment names, with no Telegram set.
func TestServeKeepsAPostedLetterAtTheEnvironmentsPath(test *testing.T) {
	path := filepath.Join(test.TempDir(), "letters", "messages.jsonl")
	test.Setenv(messagesPathVariable, path)
	test.Setenv(telegramTokenFileVariable, "")
	test.Setenv(telegramChatVariable, "")
	logger := slog.New(slog.DiscardHandler)
	letters, err := inboxOf(logger)
	if err != nil {
		test.Fatalf("inboxOf() = %v, want no error", err)
	}
	store := release.NewStore(fixtureRelease(test, fixtures.ContentFolder(test)), false)
	server := web.New(store, web.Settings{IndexNowKey: "", Letters: letters, TrustProxy: false, Logger: logger})
	if err := store.Open(); err != nil {
		test.Fatalf("Open(fixtures) = %v, want no error", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/contact", strings.NewReader(postedLetter))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	kept, err := os.ReadFile(path)
	if response.Code != http.StatusOK || err != nil || !strings.Contains(string(kept), postedMail) {
		test.Errorf("a letter posted = %d, the file at %q holding %q (%v); want %d and the letter of %q", response.Code, path,
			kept, err, http.StatusOK, postedMail)
	}
}

// A bot's token and a chat a test names Telegram by, and the name of the file a test keeps the token in
const (
	telegramToken = "123:secret"
	telegramChat  = "42"
	tokenFileName = "telegram_token"
	// byteOrderMark is the code point an editor may write before a file's text
	byteOrderMark = 0xFEFF
)

// The bot's token is the text of the file the environment names, the spaces and line ends round it cut; a file that
// holds no token of Telegram's form refuses the site's start.
func TestTheBotsTokenIsReadFromItsFile(test *testing.T) {
	cases := []struct {
		name      string
		text      string
		want      inbox.Token
		isRefused bool
	}{
		{name: "a token and its line end", text: telegramToken + "\n", want: telegramToken, isRefused: false},
		{name: "a token and a line end of two characters", text: telegramToken + "\r\n", want: telegramToken, isRefused: false},
		{name: "a token and a space after it", text: telegramToken + " ", want: telegramToken, isRefused: false},
		{name: "a token alone", text: telegramToken, want: telegramToken, isRefused: false},
		{name: "a token after a byte order mark", text: string(rune(byteOrderMark)) + telegramToken, want: "", isRefused: true},
		{name: "a token with a space inside", text: "123:sec ret", want: "", isRefused: true},
		{name: "a token with no colon", text: "123secret", want: "", isRefused: true},
		{name: "a line end alone", text: "\n", want: "", isRefused: true},
		{name: "nothing", text: "", want: "", isRefused: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			path := filepath.Join(test.TempDir(), tokenFileName)
			if err := os.WriteFile(path, []byte(testCase.text), 0o600); err != nil {
				test.Fatalf("write %q: %v", path, err)
			}
			if token, err := tokenFrom(path); token != testCase.want || (err != nil) != testCase.isRefused {
				test.Errorf("tokenFrom of %q = %q, %v; want %q, refused: %t", testCase.text, string(token), err,
					string(testCase.want), testCase.isRefused)
			}
		})
	}
}

// A token file that cannot be read refuses the site's start.
func TestAnUnreadableTokenFileRefusesTheStart(test *testing.T) {
	missing := filepath.Join(test.TempDir(), tokenFileName)
	if _, err := tokenFrom(missing); err == nil {
		test.Errorf("tokenFrom of a missing file = no error, want a refusal")
	}
}

// The inbox delivers the letters by Telegram where the environment names its bot's token file and its chat both, and
// by nothing where it names neither.
func TestTheInboxDeliversByTelegramWhereBothAreSet(test *testing.T) {
	cases := []struct {
		name  string
		token string
		chat  string
		want  []string
	}{
		{name: "both", token: telegramToken, chat: telegramChat, want: []string{inbox.Telegram{}.Name()}},
		{name: "neither", token: "", chat: "", want: []string{}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			setInbox(test, testCase.token, testCase.chat)
			letters, err := inboxOf(slog.New(slog.DiscardHandler))
			if err != nil {
				test.Fatalf("inboxOf() = %v, want no error", err)
			}
			if adapters := letters.Adapters(); !slices.Equal(adapters, testCase.want) {
				test.Errorf("the inbox delivers by %q, want %q", adapters, testCase.want)
			}
		})
	}
}

// The site refuses to start where the environment names Telegram's bot's token file or its chat alone.
func TestTelegramHalfSetIsRefused(test *testing.T) {
	cases := []struct {
		name  string
		token string
		chat  string
	}{
		{name: "the token alone", token: telegramToken, chat: ""},
		{name: "the chat alone", token: "", chat: telegramChat},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			setInbox(test, testCase.token, testCase.chat)
			if _, err := inboxOf(slog.New(slog.DiscardHandler)); err == nil {
				test.Errorf("inboxOf() with the token %q and the chat %q = no error, want a refusal", testCase.token, testCase.chat)
			}
		})
	}
}

// The web trusts the proxy in front of it where the environment says so by its one word, and not where it says
// nothing; any other word refuses the site's start.
func TestTheProxyIsTrustedByOneWordAlone(test *testing.T) {
	cases := []struct {
		name      string
		value     string
		trusted   bool
		isRefused bool
	}{
		{name: "nothing said", value: "", trusted: false, isRefused: false},
		{name: "its word", value: proxyTrusted, trusted: true, isRefused: false},
		{name: "another word", value: "yes", trusted: false, isRefused: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			test.Setenv(trustProxyVariable, testCase.value)
			if trusted, err := proxyTrustedOf(); trusted != testCase.trusted || (err != nil) != testCase.isRefused {
				test.Errorf("proxyTrustedOf() with %q = %t, %v; want %t, refused: %t", testCase.value, trusted, err, testCase.trusted, testCase.isRefused)
			}
		})
	}
}

// The SSH server's host key is the one the environment names, and a key it names that is not there refuses the site's
// start, so no new key greets the readers; where it names none, the default.
func TestAHostKeyNamedMustExist(test *testing.T) {
	present, missing := filepath.Join(test.TempDir(), "host_key"), filepath.Join(test.TempDir(), "host_key")
	if err := os.WriteFile(present, nil, 0o600); err != nil {
		test.Fatalf("write %q: %v", present, err)
	}
	cases := []struct {
		name      string
		value     string
		want      string
		isRefused bool
	}{
		{name: "none named", value: "", want: defaultHostKey, isRefused: false},
		{name: "one named and there", value: present, want: present, isRefused: false},
		{name: "one named and missing", value: missing, want: "", isRefused: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			test.Setenv(hostKeyVariable, testCase.value)
			if path, err := hostKeyOf(); path != testCase.want || (err != nil) != testCase.isRefused {
				test.Errorf("hostKeyOf() with %q = %q, %v; want %q, refused: %t", testCase.value, path, err, testCase.want, testCase.isRefused)
			}
		})
	}
}

// setInbox sets the environment an inbox is made from: a file of the test's own, and Telegram's two variables, the
// first naming a file that holds the token where there is one, and none where there is none.
func setInbox(test *testing.T, token, chat string) {
	test.Setenv(messagesPathVariable, filepath.Join(test.TempDir(), "messages.jsonl"))
	test.Setenv(telegramTokenFileVariable, "")
	if token != "" {
		path := filepath.Join(test.TempDir(), tokenFileName)
		if err := os.WriteFile(path, []byte(token), 0o600); err != nil {
			test.Fatalf("write %q: %v", path, err)
		}
		test.Setenv(telegramTokenFileVariable, path)
	}
	test.Setenv(telegramChatVariable, chat)
}

// stoppingServer is a server that records its shutdown and answers it with a fault, or none.
type stoppingServer struct {
	fault   error
	stopped bool
}

func (stopping *stoppingServer) Shutdown(context.Context) error {
	stopping.stopped = true
	return stopping.fault
}

// siteUnderTest is the serving a test runs, beside the way a test tells it its folders changed.
type siteUnderTest struct {
	running serving
	changes chan<- struct{}
}

// testSite is a site on a folder of content and the build's and the cards' fixtures that listens nowhere, its reloads
// and changes unbuffered so a test knows when one is taken.
func testSite(test *testing.T, folder string) siteUnderTest {
	store := release.NewStore(fixtureRelease(test, folder), false)
	if err := store.Open(); err != nil {
		test.Fatalf("Open(fixtures) = %v, want no error", err)
	}
	logger := slog.New(slog.DiscardHandler)
	changes := make(chan struct{})
	running := serving{
		logger:      logger,
		store:       store,
		servers:     []server{newServer(http.NotFoundHandler(), logger)},
		reloads:     make(chan os.Signal),
		changes:     changes,
		failures:    make(chan error, 1),
		stopSignals: keepSignals,
	}
	return siteUnderTest{running: running, changes: changes}
}

// keepSignals gives no signal back: a test sends none.
func keepSignals() {}
