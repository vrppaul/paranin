package main

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/events"
	"github.com/vrppaul/paranin/internal/fixtures"
	keephost "github.com/vrppaul/paranin/internal/hosting/keep"
	"github.com/vrppaul/paranin/internal/hosting/web"
	"github.com/vrppaul/paranin/internal/inbox"
	"github.com/vrppaul/paranin/internal/keepapi"
	"github.com/vrppaul/paranin/internal/release"
	"github.com/vrppaul/paranin/internal/routes"
	"github.com/vrppaul/paranin/internal/visitors"
)

// A socket's path the environment names, and the name of the file the keep keeps letters in
const (
	socketName  = "keep.sock"
	lettersName = "messages.jsonl"
)

// The IndexNow key a test's keep is known by
const testIndexNowKey = "fixture-key-3f9a"

// A letter as the page posts it whose mail is none, the media type the page's script asks its answer in, and what the
// answer then says of the mail
const (
	postedWithBadMail = "mail=nobody&message=Hello%2C+Pavel."
	scriptAccepts     = "application/json"
	badMailSeen       = `{"field":"mail","kind":"malformed"}`
)

// keepServing runs a keep whose inbox keeps its letters at a path, on a socket of the test's own, until the test ends,
// and returns the socket's path.
func keepServing(test *testing.T, lettersPath string) string {
	socket := fixtures.SocketIn(test)
	listener, err := keephost.Listen(keephost.Settings{SocketPath: socket, GroupID: keephost.NoGroup})
	if err != nil {
		test.Fatalf("Listen(%q) = %v, want no error", socket, err)
	}
	logger := slog.New(slog.DiscardHandler)
	served := keephost.New(keepapi.Handler(inbox.New(lettersPath, logger, fixtures.NewRecordedTeller()), nil, logger), logger)
	go func() { _ = served.Serve(listener) }()
	test.Cleanup(func() { _ = served.Shutdown(context.Background()) })
	return socket
}

// siteKeepingAt is the web of the fixture site whose letters go where the environment names, which a test has named.
func siteKeepingAt(test *testing.T) http.Handler {
	logger := slog.New(slog.DiscardHandler)
	store := release.NewStore(fixtureRelease(test, fixtures.ContentFolder(test)), false, fixtures.NewRecordedTeller())
	keep, err := keepingOf(logger, fixtures.NewRecordedTeller(), "", store)
	if err != nil {
		test.Fatalf("keepingOf() = %v, want no error", err)
	}
	readers, err := visitors.New(visitors.Folders{IPData: test.TempDir(), Salt: ""}, logger)
	if err != nil {
		test.Fatalf("visitors.New() = %v, want no error", err)
	}
	site := web.New(store, web.Settings{
		IndexNowKey: "", Letters: keep.letters, TrustProxy: false, Logger: logger,
		Recorder: events.NewRecorder(events.NewLines(io.Discard), logger, routes.CrawlerPath(routes.CrawlerRules)), Visitors: readers,
	})
	if err := store.Open(); err != nil {
		test.Fatalf("Open(fixtures) = %v, want no error", err)
	}
	return site
}

// postLetter posts a letter's fields to a site's contact page, its answer asked in a media type.
func postLetter(site http.Handler, posted, accept string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/contact", strings.NewReader(posted))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Accept", accept)
	response := httptest.NewRecorder()
	site.ServeHTTP(response, request)
	return response
}

// groupNameOf is the name of the test's own group.
func groupNameOf(test *testing.T) string {
	group, err := user.LookupGroupId(strconv.Itoa(os.Getgid()))
	if err != nil {
		test.Fatalf("look up the test's group: %v", err)
	}
	return group.Name
}

// clearKeepsOwn leaves the test's environment none of the keep's own variables.
func clearKeepsOwn(test *testing.T) {
	for _, variable := range keepsOwnVariables() {
		test.Setenv(variable, "")
	}
}

// A site whose environment names the keep's socket hands each letter to the keep, which reads it: one that reads is
// kept in the keep's file and none of the site's, and one with problems is answered with them.
func TestTheSiteHandsEachLetterToTheKeepAtItsSocket(test *testing.T) {
	keptAt := filepath.Join(test.TempDir(), lettersName)
	test.Setenv(keepSocketVariable, keepServing(test, keptAt))
	clearKeepsOwn(test)
	site := siteKeepingAt(test)
	sent, refused := postLetter(site, postedLetter, scriptAccepts), postLetter(site, postedWithBadMail, scriptAccepts)
	kept, err := os.ReadFile(keptAt)
	_, siteErr := os.Stat(defaultMessagesPath)
	if sent.Code != http.StatusOK || err != nil || !strings.Contains(string(kept), postedMail) || !errors.Is(siteErr, fs.ErrNotExist) {
		test.Errorf("a letter posted = %d, the keep's file holding %q (%v), the site's %v; want %d, the letter of %q, and no file",
			sent.Code, kept, err, siteErr, http.StatusOK, postedMail)
	}
	if refused.Code != http.StatusUnprocessableEntity || !strings.Contains(refused.Body.String(), badMailSeen) {
		test.Errorf("a letter with a bad mail = %d %q, want %d and %s", refused.Code, refused.Body.String(),
			http.StatusUnprocessableEntity, badMailSeen)
	}
}

// A site whose keep does not answer answers a letter as not kept, and serves on.
func TestTheSiteAnswersALetterNotKeptWhereTheKeepIsDown(test *testing.T) {
	test.Setenv(keepSocketVariable, fixtures.SocketIn(test))
	clearKeepsOwn(test)
	site := siteKeepingAt(test)
	if response := postLetter(site, postedLetter, scriptAccepts); response.Code != http.StatusServiceUnavailable {
		test.Errorf("a letter posted with no keep = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}

// A site that names the keep's socket refuses to start where its environment names a variable of the keep's own as
// well, so no deploy leaves the bot's token or the letters' file where the site reads them.
func TestASiteReachingTheKeepRefusesTheKeepsOwnVariables(test *testing.T) {
	for _, variable := range keepsOwnVariables() {
		test.Run(variable, func(test *testing.T) {
			test.Setenv(keepSocketVariable, fixtures.SocketIn(test))
			clearKeepsOwn(test)
			test.Setenv(variable, socketName)
			store := release.NewStore(fixtureRelease(test, fixtures.ContentFolder(test)), false, fixtures.NewRecordedTeller())
			if _, err := keepingOf(slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), "", store); !errors.Is(err, errKeepsOwn) {
				test.Errorf("keepingOf() with %s set = %v, want %v", variable, err, errKeepsOwn)
			}
		})
	}
}

// The keep tells IndexNow of the site at the address its environment names, an origin of http or https; with a key
// and no such address it refuses to start, and with no key it has no pinger.
func TestTheKeepsPingerIsOfTheSiteAddressNamed(test *testing.T) {
	cases := []struct {
		name    string
		key     string
		address string
		pinger  bool
		fault   error
	}{
		{name: "no key", key: "", address: "", pinger: false, fault: nil},
		{name: "an origin", key: testIndexNowKey, address: "https://example.test", pinger: true, fault: nil},
		{name: "an origin and a slash", key: testIndexNowKey, address: "http://example.test/", pinger: true, fault: nil},
		{name: "no address", key: testIndexNowKey, address: "", pinger: false, fault: errNoSiteAddress},
		{name: "a host alone", key: testIndexNowKey, address: "example.test", pinger: false, fault: errNoSiteAddress},
		{name: "a path", key: testIndexNowKey, address: "https://example.test/blog", pinger: false, fault: errNoSiteAddress},
		{name: "another scheme", key: testIndexNowKey, address: "ftp://example.test", pinger: false, fault: errNoSiteAddress},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			test.Setenv(indexNowKeyVariable, testCase.key)
			test.Setenv(siteAddressVariable, testCase.address)
			pinger, err := keepPingerOf(slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
			if (pinger != nil) != testCase.pinger || !errors.Is(err, testCase.fault) || (testCase.fault == nil) != (err == nil) {
				test.Errorf("keepPingerOf() = %v, %v; want a pinger %t and %v", pinger, err, testCase.pinger, testCase.fault)
			}
		})
	}
}

// The keep's socket is named by the environment, or the keep does not start; its group by its name or its number, or
// by nothing to leave it the keep's own, and a group there is none of refuses the start.
func TestTheKeepsSocketAndGroupComeFromTheEnvironment(test *testing.T) {
	groupNumber := strconv.Itoa(os.Getgid())
	cases := []struct {
		name   string
		socket string
		group  string
		want   keephost.Settings
		fails  bool
	}{
		{name: "no socket", socket: "", group: "", want: keephost.Settings{SocketPath: "", GroupID: keephost.NoGroup}, fails: true},
		{name: "no group", socket: socketName, group: "", want: keephost.Settings{SocketPath: socketName, GroupID: keephost.NoGroup}, fails: false},
		{name: "a group's number", socket: socketName, group: groupNumber, want: keephost.Settings{SocketPath: socketName, GroupID: os.Getgid()}, fails: false},
		{name: "a group's name", socket: socketName, group: groupNameOf(test), want: keephost.Settings{SocketPath: socketName, GroupID: os.Getgid()}, fails: false},
		{name: "no such group", socket: socketName, group: "no-such-group", want: keephost.Settings{SocketPath: "", GroupID: keephost.NoGroup}, fails: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			test.Setenv(keepSocketVariable, testCase.socket)
			test.Setenv(keepSocketGroupVariable, testCase.group)
			got, err := keepSettingsOf()
			if got != testCase.want || (err != nil) != testCase.fails {
				test.Errorf("keepSettingsOf() = %+v, %v; want %+v, failing %t", got, err, testCase.want, testCase.fails)
			}
		})
	}
}
