package web

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/events"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/visitors"
)

// The address a test's reader connects from, the host's own over loopback, and a browser's User-Agent
const (
	readerAddress   = "198.51.100.23"
	readerRemote    = readerAddress + ":40123"
	loopbackRemote  = "127.0.0.1:40123"
	browserAgent    = "Mozilla/5.0 (X11; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0"
	browserAcceptOf = "text/html"
)

// keptEvents keeps every event a server records, in order, and what each letter's form said of its writing; it says
// of every letter that it came too soon, or of none.
type keptEvents struct {
	mutex          sync.Mutex
	kept           []events.Event
	writings       []events.Writing
	lettersTooSoon bool
}

// newKeptEvents keeps no event yet, and says of no letter that it came too soon.
func newKeptEvents() *keptEvents {
	return &keptEvents{mutex: sync.Mutex{}, kept: nil, writings: nil, lettersTooSoon: false}
}

func (recorded *keptEvents) LetterTooSoon(_ context.Context, _ events.Event, said events.Writing) bool {
	recorded.mutex.Lock()
	defer recorded.mutex.Unlock()
	recorded.writings = append(recorded.writings, said)
	return recorded.lettersTooSoon
}

// writingsSaid are what each letter's form said of its writing, as the server handed them on.
func (recorded *keptEvents) writingsSaid() []events.Writing {
	recorded.mutex.Lock()
	defer recorded.mutex.Unlock()
	return append([]events.Writing(nil), recorded.writings...)
}

func (recorded *keptEvents) Record(event events.Event) {
	recorded.mutex.Lock()
	defer recorded.mutex.Unlock()
	recorded.kept = append(recorded.kept, event)
}

// all are the events kept so far.
func (recorded *keptEvents) all() []events.Event {
	recorded.mutex.Lock()
	defer recorded.mutex.Unlock()
	return append([]events.Event(nil), recorded.kept...)
}

// testVisitors are the visitors of an empty folder, of no IP data, logging nowhere.
func testVisitors(test *testing.T) *visitors.Visitors {
	test.Helper()
	made, err := visitors.New(visitors.Folders{IPData: test.TempDir(), Salt: ""}, slog.New(slog.DiscardHandler))
	if err != nil {
		test.Fatalf("make the visitors: %v", err)
	}
	return made
}

// recordingServer is a server of the fixture content handing its letters to an inbox, whose events a test reads.
func recordingServer(test *testing.T, letters *fakeInbox) (*Server, *keptEvents) {
	recorded := newKeptEvents()
	server, _ := servedWith(test, fixtures.ContentFolder(test), false, Settings{
		IndexNowKey: "", Letters: letters, TrustProxy: false, Logger: slog.New(slog.DiscardHandler), Recorder: recorded,
		Visitors: testVisitors(test),
	})
	return server, recorded
}

// readerRequest is a request a test's reader sends: a GET of a path, with headers, from a remote address.
type readerRequest struct {
	path    string
	headers map[string]string
	remote  string
}

// read is the server's answer to a reader's request.
func read(server http.Handler, asked readerRequest) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, asked.path, nil)
	request.RemoteAddr = asked.remote
	for name, value := range asked.headers {
		request.Header.Set(name, value)
	}
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	return response
}

// recorded is an event as a test reads it: the page and its kind, the format and the detail.
type recorded struct {
	page     string
	pageKind events.PageKind
	format   events.Format
	detail   events.Detail
}

// recordedOf are events as a test reads them.
func recordedOf(kept []events.Event) []recorded {
	read := []recorded{}
	for _, event := range kept {
		read = append(read, recorded{page: event.Page, pageKind: event.PageKind, format: event.Format, detail: event.Detail})
	}
	return read
}

// The kinds of page a test's events are on, as the content's model names them
const (
	resumeKind  = events.PageKind(document.PageResume)
	blogKind    = events.PageKind(document.PageBlog)
	postKind    = events.PageKind(document.PagePost)
	contactKind = events.PageKind(document.PageContact)
	cvKind      = events.PageKind(document.PageCV)
	indexKind   = events.PageKind(document.PageIndex)
	noPageKind  = events.PageKind(document.PageNone)
)

// What a reader reads is recorded where it counts: a page read by the address it is known by and its kind, in the
// format sent; the CV and the index by their path and kind; a feed or a card by its path and status; an address of no
// page by its status alone; a file a page loads, never.
func TestWhatAReaderReadsIsRecorded(test *testing.T) {
	notPrefetched := events.PageView{Prefetch: false}
	servedFile := events.Request{Status: http.StatusOK, Answer: events.AnswerFile, Prefetch: false}
	cases := []struct {
		name    string
		path    string
		headers map[string]string
		want    []recorded
	}{
		{name: "a page in a browser", path: "/", headers: map[string]string{acceptHeader: browserAcceptOf}, want: []recorded{{page: "/", pageKind: resumeKind, format: events.FormatHTML, detail: notPrefetched}}},
		{name: "a page asked in markdown", path: "/blog", headers: map[string]string{acceptHeader: "text/markdown"}, want: []recorded{{page: "/blog", pageKind: blogKind, format: events.FormatMarkdown, detail: notPrefetched}}},
		{name: "a page read by curl", path: "/blog", headers: map[string]string{userAgentHeader: curlAgent}, want: []recorded{{page: "/blog", pageKind: blogKind, format: events.FormatManual, detail: notPrefetched}}},
		{name: "a page's markdown at its own path", path: "/index.md", headers: nil, want: []recorded{{page: "/", pageKind: resumeKind, format: events.FormatMarkdown, detail: notPrefetched}}},
		{name: "a post", path: "/blog/reading-slowly", headers: map[string]string{acceptHeader: browserAcceptOf}, want: []recorded{{page: "/blog/reading-slowly", pageKind: postKind, format: events.FormatHTML, detail: notPrefetched}}},
		{name: "the contact page", path: "/contact", headers: map[string]string{acceptHeader: browserAcceptOf}, want: []recorded{{page: "/contact", pageKind: contactKind, format: events.FormatHTML, detail: notPrefetched}}},
		{name: "the CV", path: printedCVPath, headers: nil, want: []recorded{{page: printedCVPath, pageKind: cvKind, format: events.FormatNone, detail: servedFile}}},
		{name: "the index", path: "/llms.txt", headers: nil, want: []recorded{{page: "/llms.txt", pageKind: indexKind, format: events.FormatNone, detail: servedFile}}},
		{name: "the blog's feed", path: "/blog.atom", headers: nil, want: []recorded{{page: "/blog.atom", pageKind: noPageKind, format: events.FormatNone, detail: servedFile}}},
		{name: "a card", path: cardPath, headers: nil, want: []recorded{{page: cardPath, pageKind: noPageKind, format: events.FormatNone, detail: servedFile}}},
		{name: "an address of no page", path: "/wp-login.php", headers: nil, want: []recorded{{page: "", pageKind: noPageKind, format: events.FormatNone, detail: events.Request{Status: http.StatusNotFound, Answer: events.AnswerMissing, Prefetch: false}}}},
		{name: "the page's stylesheet", path: stylesheetPath, headers: nil, want: []recorded{}},
		{name: "a post's picture", path: picturePath, headers: nil, want: []recorded{}},
		{name: "a page fetched ahead", path: "/", headers: map[string]string{acceptHeader: browserAcceptOf, purposeHeader: "prefetch;prerender"}, want: []recorded{{page: "/", pageKind: resumeKind, format: events.FormatHTML, detail: events.PageView{Prefetch: true}}}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			server, kept := recordingServer(test, &fakeInbox{refusal: nil, taken: nil})
			// in a bubble, whose clock stands while the answer is written, so the answer takes no time
			synctest.Test(test, func(test *testing.T) {
				read(server, readerRequest{path: testCase.path, headers: testCase.headers, remote: readerRemote})
				if got := recordedOf(kept.all()); !slices.Equal(got, testCase.want) {
					test.Errorf("GET %s recorded %+v; want %+v", testCase.path, got, testCase.want)
				}
			})
		})
	}
}

// A move is recorded by its kind and the page of the site's own it concerns, as reading that page records it: a
// known address by the page it sends to, never the query asked with; a browser by plain http sent to https by the
// same, at a known address, and otherwise by what the site serves at the path. A path the site does not serve is the
// asker's own text, and recorded by no page.
func TestAMoveIsRecordedByItsKindAndItsPage(test *testing.T) {
	kept := newKeptEvents()
	server, _ := servedWith(test, fixtures.ContentFolder(test), false, Settings{
		IndexNowKey: "", Letters: &fakeInbox{refusal: nil, taken: nil}, TrustProxy: true, Logger: slog.New(slog.DiscardHandler),
		Recorder: kept, Visitors: testVisitors(test),
	})
	toHTTPS := events.Request{Status: http.StatusMovedPermanently, Answer: events.AnswerMoved, Move: events.MoveHTTPS, Prefetch: false}
	sentOnForGood := events.Request{Status: http.StatusMovedPermanently, Answer: events.AnswerMoved, Move: events.MoveAddress, Prefetch: false}
	sentOnForAWhile := events.Request{Status: http.StatusFound, Answer: events.AnswerMoved, Move: events.MoveAddress, Prefetch: false}
	cases := []struct {
		name   string
		scheme string
		path   string
		want   recorded
	}{
		{name: "a page by plain http", scheme: plainScheme, path: "/blog?series=all", want: recorded{page: "/blog", pageKind: blogKind, format: events.FormatNone, detail: toHTTPS}},
		{name: "a file by plain http", scheme: plainScheme, path: "/blog.atom", want: recorded{page: "/blog.atom", pageKind: noPageKind, format: events.FormatNone, detail: toHTTPS}},
		{name: "a path not served by plain http", scheme: plainScheme, path: probedPath, want: recorded{page: "", pageKind: noPageKind, format: events.FormatNone, detail: toHTTPS}},
		{name: "a filtered list by plain http", scheme: plainScheme, path: "/blog?tag=reading", want: recorded{page: "/blog?tag=reading", pageKind: blogKind, format: events.FormatNone, detail: toHTTPS}},
		{name: "a filter of nothing by plain http", scheme: plainScheme, path: "/blog?tag=" + readerAddress, want: recorded{page: "", pageKind: noPageKind, format: events.FormatNone, detail: toHTTPS}},
		{name: "a page's markdown by plain http", scheme: plainScheme, path: "/blog/reading-slowly.md", want: recorded{page: "/blog/reading-slowly", pageKind: postKind, format: events.FormatNone, detail: toHTTPS}},
		{name: "the CV by plain http", scheme: plainScheme, path: printedCVPath, want: recorded{page: printedCVPath, pageKind: cvKind, format: events.FormatNone, detail: toHTTPS}},
		{name: "an older version by plain http", scheme: plainScheme, path: "/blog/reading-slowly/2026-11-10", want: recorded{page: "/blog/reading-slowly/2026-11-10", pageKind: postKind, format: events.FormatNone, detail: toHTTPS}},
		{name: "a post's number by plain http", scheme: plainScheme, path: "/blog/1", want: recorded{page: "/blog/reading-slowly", pageKind: postKind, format: events.FormatNone, detail: toHTTPS}},
		{name: "a path a slash ends by plain http", scheme: plainScheme, path: "/blog/reading-slowly/", want: recorded{page: "/blog/reading-slowly", pageKind: postKind, format: events.FormatNone, detail: toHTTPS}},
		{name: "a post's number", scheme: secureScheme, path: "/blog/1", want: recorded{page: "/blog/reading-slowly", pageKind: postKind, format: events.FormatNone, detail: sentOnForGood}},
		{name: "a post's current day in markdown", scheme: secureScheme, path: "/blog/reading-slowly/2026-11-12.md", want: recorded{page: "/blog/reading-slowly", pageKind: postKind, format: events.FormatNone, detail: sentOnForAWhile}},
		{name: "a translation's folder", scheme: secureScheme, path: "/ru", want: recorded{page: "/ru/blog", pageKind: blogKind, format: events.FormatNone, detail: sentOnForGood}},
		{name: "a path a slash ends", scheme: secureScheme, path: "/blog/?series=all", want: recorded{page: "/blog", pageKind: blogKind, format: events.FormatNone, detail: sentOnForGood}},
		{name: "a file's path a slash ends", scheme: secureScheme, path: "/blog.atom/", want: recorded{page: "/blog.atom", pageKind: noPageKind, format: events.FormatNone, detail: sentOnForGood}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			before := len(kept.all())
			// in a bubble, whose clock stands while the answer is written, so the answer takes no time
			synctest.Test(test, func(test *testing.T) {
				read(server, readerRequest{
					path: testCase.path, headers: map[string]string{acceptHeader: browserAcceptOf, forwardedProtoHeader: testCase.scheme}, remote: readerRemote,
				})
			})
			if got := recordedOf(kept.all()[before:]); !slices.Equal(got, []recorded{testCase.want}) {
				test.Errorf("GET %s by %s recorded %+v; want %+v", testCase.path, testCase.scheme, got, testCase.want)
			}
		})
	}
}

// A page read is recorded as at an address of its own, and an older version of a post, a view of the post, as not.
func TestAPostsOlderVersionIsRecordedAsNoAddressOfItsOwn(test *testing.T) {
	cases := []struct {
		name string
		path string
		want bool
	}{
		{name: "a post", path: "/blog/reading-slowly", want: true},
		{name: "an older version of the post", path: "/blog/reading-slowly/2026-11-10", want: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			server, kept := recordingServer(test, &fakeInbox{refusal: nil, taken: nil})
			read(server, readerRequest{path: testCase.path, headers: map[string]string{acceptHeader: browserAcceptOf}, remote: readerRemote})
			recordedEvents := kept.all()
			if len(recordedEvents) != 1 || recordedEvents[0].OwnAddress != testCase.want {
				test.Errorf("GET %s recorded %+v; want one event whose address is its own: %t", testCase.path, recordedEvents, testCase.want)
			}
		})
	}
}

// How long a test's writer takes to write each piece of an answer
const writeTime = 3 * time.Millisecond

// slowWriter is a writer of an answer that takes writeTime for each write, its status's among them, and counts them.
type slowWriter struct {
	*httptest.ResponseRecorder
	writes int
}

func (writer *slowWriter) WriteHeader(status int) {
	writer.writes++
	time.Sleep(writeTime)
	writer.ResponseRecorder.WriteHeader(status)
}

func (writer *slowWriter) Write(body []byte) (int, error) {
	writer.writes++
	time.Sleep(writeTime)
	return writer.ResponseRecorder.Write(body)
}

// Every answer recorded, a page, a file, a move, a 404 or a head, is recorded with the time from the
// handler taking the request to the answer written.
func TestAnAnswerIsRecordedWithTheTimeTaken(test *testing.T) {
	cases := []struct {
		name     string
		method   string
		path     string
		headers  map[string]string
		detailOf func(took events.AnswerTime) events.Detail
	}{
		{
			name: "a page", method: http.MethodGet, path: "/", headers: map[string]string{acceptHeader: browserAcceptOf},
			detailOf: func(took events.AnswerTime) events.Detail { return events.PageView{Prefetch: false, Took: took} },
		},
		{
			name: "a file", method: http.MethodGet, path: "/blog.atom", headers: nil,
			detailOf: func(took events.AnswerTime) events.Detail {
				return events.Request{Status: http.StatusOK, Answer: events.AnswerFile, Prefetch: false, Took: took}
			},
		},
		{
			name: "a move", method: http.MethodGet, path: "/blog/", headers: nil,
			detailOf: func(took events.AnswerTime) events.Detail {
				return events.Request{Status: http.StatusMovedPermanently, Answer: events.AnswerMoved, Move: events.MoveAddress, Prefetch: false, Took: took}
			},
		},
		{
			name: "a 404", method: http.MethodGet, path: "/wp-login.php", headers: nil,
			detailOf: func(took events.AnswerTime) events.Detail {
				return events.Request{Status: http.StatusNotFound, Answer: events.AnswerMissing, Prefetch: false, Took: took}
			},
		},
		{
			name: "a page's head", method: http.MethodHead, path: "/", headers: map[string]string{acceptHeader: browserAcceptOf},
			detailOf: func(took events.AnswerTime) events.Detail {
				return events.Request{Status: http.StatusOK, Answer: events.AnswerHead, Prefetch: false, Took: took}
			},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			// made outside the bubble, so the goroutines its drawing starts are not the bubble's
			server, kept := recordingServer(test, &fakeInbox{refusal: nil, taken: nil})
			synctest.Test(test, func(test *testing.T) {
				request := httptest.NewRequest(testCase.method, testCase.path, nil)
				request.RemoteAddr = readerRemote
				for name, value := range testCase.headers {
					request.Header.Set(name, value)
				}
				writer := &slowWriter{ResponseRecorder: httptest.NewRecorder(), writes: 0}
				server.ServeHTTP(writer, request)
				got, want := kept.all(), testCase.detailOf(events.AnswerTime(time.Duration(writer.writes)*writeTime))
				if len(got) != 1 || writer.writes == 0 || got[0].Detail != want {
					test.Errorf("%s %s in %d writes recorded %+v; want one event, %+v", testCase.method, testCase.path, writer.writes, recordedOf(got), want)
				}
			})
		})
	}
}

// A page asked again and not changed is recorded by the status written, 304.
func TestAPageAskedAgainIsRecordedByTheStatusWritten(test *testing.T) {
	server, kept := recordingServer(test, &fakeInbox{refusal: nil, taken: nil})
	// in a bubble, whose clock stands while the answer is written, so the answer takes no time
	synctest.Test(test, func(test *testing.T) {
		validator := read(server, readerRequest{path: "/blog.atom", headers: nil, remote: readerRemote}).Header().Get(validatorHeader)
		read(server, readerRequest{path: "/blog.atom", headers: map[string]string{"If-None-Match": validator}, remote: readerRemote})
		got := kept.all()
		want := events.Request{Status: http.StatusNotModified, Answer: events.AnswerFile, Prefetch: false, Took: 0}
		if len(got) != 2 || got[1].Detail != want {
			test.Errorf("a feed asked again recorded %+v; want its second as %+v", recordedOf(got), want)
		}
	})
}

// A page asked for its head alone is read by nobody: it is recorded as a request, never a page read.
func TestAPagesHeadIsNoPageRead(test *testing.T) {
	server, kept := recordingServer(test, &fakeInbox{refusal: nil, taken: nil})
	// in a bubble, whose clock stands while the answer is written, so the answer takes no time
	synctest.Test(test, func(test *testing.T) {
		request := httptest.NewRequest(http.MethodHead, "/", nil)
		request.RemoteAddr = readerRemote
		request.Header.Set(acceptHeader, browserAcceptOf)
		server.ServeHTTP(httptest.NewRecorder(), request)
		want := []recorded{{page: "/", pageKind: resumeKind, format: events.FormatHTML, detail: events.Request{Status: http.StatusOK, Answer: events.AnswerHead, Prefetch: false, Took: 0}}}
		if got := recordedOf(kept.all()); !slices.Equal(got, want) {
			test.Errorf("HEAD / recorded %+v; want %+v", got, want)
		}
	})
}

// The host's own check over loopback is not recorded.
func TestTheHostsCheckOverLoopbackIsNotRecorded(test *testing.T) {
	server, kept := recordingServer(test, &fakeInbox{refusal: nil, taken: nil})
	read(server, readerRequest{path: "/", headers: nil, remote: loopbackRemote})
	if got := kept.all(); len(got) != 0 {
		test.Errorf("a check over loopback recorded %+v; want nothing", recordedOf(got))
	}
}

// A reader whose browser asks not to be counted, by Global Privacy Control or Do Not Track, is recorded with no name
// for the day; any other is named.
func TestAReaderWhoRefusesCountingIsRecordedUnnamed(test *testing.T) {
	cases := []struct {
		name    string
		headers map[string]string
		named   bool
	}{
		{name: "Global Privacy Control", headers: map[string]string{privacyControlHeader: notCounted}, named: false},
		{name: "Do Not Track", headers: map[string]string{doNotTrackHeader: notCounted}, named: false},
		{name: "neither", headers: nil, named: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			server, kept := recordingServer(test, &fakeInbox{refusal: nil, taken: nil})
			read(server, readerRequest{path: "/", headers: testCase.headers, remote: readerRemote})
			if got := kept.all(); len(got) != 1 || (got[0].Visitor.ID != "") != testCase.named {
				test.Errorf("GET / with %v recorded %+v; want one event, named: %t", testCase.headers, got, testCase.named)
			}
		})
	}
}

// Where a reader came from is recorded as another site's host alone, or as the page of this site it names; and the
// campaign their link names, by its utm_ parameters.
func TestWhereAReaderCameFromIsRecorded(test *testing.T) {
	cases := []struct {
		name     string
		path     string
		referer  string
		referrer events.Referrer
		campaign events.Campaign
	}{
		{name: "another site", path: "/", referer: "https://news.example.org/item?id=5", referrer: events.Referrer{Host: "news.example.org", Page: ""}, campaign: events.Campaign{Source: "", Medium: "", Name: ""}},
		{name: "a page of this site", path: "/", referer: "http://example.com/blog", referrer: events.Referrer{Host: "", Page: "/blog"}, campaign: events.Campaign{Source: "", Medium: "", Name: ""}},
		{name: "a campaign", path: "/?utm_source=newsletter&utm_medium=mail&utm_campaign=winter", referer: "", referrer: events.Referrer{Host: "", Page: ""}, campaign: events.Campaign{Source: "newsletter", Medium: "mail", Name: "winter"}},
		{name: "a host by its address", path: "/", referer: "http://" + readerAddress + "/notes", referrer: events.Referrer{Host: "", Page: ""}, campaign: events.Campaign{Source: "", Medium: "", Name: ""}},
		{name: "a campaign named by an address", path: "/?utm_source=newsletter&utm_campaign=" + readerAddress, referer: "", referrer: events.Referrer{Host: "", Page: ""}, campaign: events.Campaign{Source: "newsletter", Medium: "", Name: ""}},
		{name: "a campaign of no campaign's form", path: "/?utm_source=mail%40me.org&utm_medium=Two+Words", referer: "", referrer: events.Referrer{Host: "", Page: ""}, campaign: events.Campaign{Source: "", Medium: "", Name: ""}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			server, kept := recordingServer(test, &fakeInbox{refusal: nil, taken: nil})
			read(server, readerRequest{path: testCase.path, headers: map[string]string{refererHeader: testCase.referer}, remote: readerRemote})
			if got := kept.all(); len(got) != 1 || got[0].Referrer != testCase.referrer || got[0].Campaign != testCase.campaign {
				test.Errorf("GET %s from %q recorded %+v; want one event from %+v, of %+v", testCase.path, testCase.referer, got, testCase.referrer, testCase.campaign)
			}
		})
	}
}

// A letter is judged by what its form says of its writing, as the page's script writes it: how long its page was open,
// in whole milliseconds, and whether it came back filled. A form that says nothing of either, or a time no page was
// open, a word, a negative number or more milliseconds than any page is open, says no time; a restored field that
// says anything but the script's word says the form did not come back filled.
func TestALetterIsJudgedByWhatItsFormSaysOfItsWriting(test *testing.T) {
	const restoredTab = 2*time.Hour + 345*time.Millisecond
	cases := []struct {
		name     string
		open     []string
		restored []string
		want     events.Writing
	}{
		{name: "a tab open two hours", open: []string{strconv.FormatInt(restoredTab.Milliseconds(), 10)}, restored: nil, want: events.Writing{Open: restoredTab, Restored: false}},
		{name: "a form come back filled", open: []string{"900"}, restored: []string{letter.FormRestoredSaid}, want: events.Writing{Open: 900 * time.Millisecond, Restored: true}},
		{name: "nothing, as a form posted with no script", open: nil, restored: nil, want: events.Writing{Open: 0, Restored: false}},
		{name: "a word for the time", open: []string{"soon"}, restored: nil, want: events.Writing{Open: 0, Restored: false}},
		{name: "a negative time", open: []string{"-2400"}, restored: nil, want: events.Writing{Open: 0, Restored: false}},
		{name: "a time longer than any page is open", open: []string{"99999999999999999999"}, restored: nil, want: events.Writing{Open: 0, Restored: false}},
		{name: "a word other than the script's for a form come back filled", open: nil, restored: []string{"yes"}, want: events.Writing{Open: 0, Restored: false}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			server, kept := recordingServer(test, &fakeInbox{refusal: nil, taken: nil})
			fields := goodFields()
			fields[letter.FormOpenName], fields[letter.FormRestoredName] = testCase.open, testCase.restored
			post(server, letterRequest{fields: fields, contentType: "", accept: "", referer: "", forwarded: nil, fetchSite: ""})
			if got := kept.writingsSaid(); !slices.Equal(got, []events.Writing{testCase.want}) {
				test.Errorf("a letter whose form said %q open and %q restored was judged as %+v; want %+v", testCase.open, testCase.restored, got, testCase.want)
			}
		})
	}
}

// withheldFor is the record of a letter posted to the contact page and withheld as a bot's, for a reason.
func withheldFor(reason events.Withholding) []recorded {
	return []recorded{{page: contactPath, pageKind: contactKind, format: events.FormatNone, detail: events.LetterWithheld{Reason: reason}}}
}

// A letter the inbox takes is recorded as sent; one judged a bot's as withheld, by why, whether it reads or not; one
// the inbox refuses is not.
func TestALetterTheInboxTakesOrABotsIsRecorded(test *testing.T) {
	cases := []struct {
		name    string
		fields  url.Values
		tooSoon bool
		want    []recorded
	}{
		{name: "a letter taken", fields: goodFields(), tooSoon: false, want: []recorded{{page: contactPath, pageKind: contactKind, format: events.FormatNone, detail: events.LetterSent{}}}},
		{name: "a letter with problems", fields: url.Values{letter.FieldMail.Name(): {badMail}}, tooSoon: false, want: []recorded{}},
		{name: "a letter in the trap", fields: trapped(goodFields()), tooSoon: false, want: withheldFor(events.WithheldTrap)},
		{name: "a letter too soon", fields: goodFields(), tooSoon: true, want: withheldFor(events.WithheldTooSoon)},
		{name: "a letter too soon with problems", fields: url.Values{letter.FieldMail.Name(): {badMail}}, tooSoon: true, want: withheldFor(events.WithheldTooSoon)},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			server, kept := recordingServer(test, &fakeInbox{refusal: nil, taken: nil})
			kept.lettersTooSoon = testCase.tooSoon
			post(server, letterRequest{fields: testCase.fields, contentType: "", accept: "", referer: "", forwarded: nil, fetchSite: ""})
			if got := recordedOf(kept.all()); !slices.Equal(got, testCase.want) {
				test.Errorf("a letter posted recorded %+v; want %+v", got, testCase.want)
			}
		})
	}
}

// Text a client sends that the record must never hold: an address in an agent's name, a probe's path, a mail in a
// campaign
const (
	addressInAgent = "MyTool-" + readerAddress + "/1.0"
	probedPath     = "/secret-probe-" + readerAddress
	mailInCampaign = "mail@me.org"
)

// No line of the record holds the address a reader came from, nor any text they sent: a letter's words, an address
// in their agent's name or their Referer, the path of a page not served, a mail as a campaign.
func TestNoLineHoldsAnAddressOrTextAReaderSent(test *testing.T) {
	server, kept := recordingServer(test, &fakeInbox{refusal: nil, taken: nil})
	read(server, readerRequest{path: "/blog", headers: map[string]string{userAgentHeader: browserAgent}, remote: readerRemote})
	read(server, readerRequest{path: probedPath, headers: map[string]string{userAgentHeader: addressInAgent}, remote: readerRemote})
	read(server, readerRequest{
		path: "/?utm_source=" + url.QueryEscape(mailInCampaign), headers: map[string]string{refererHeader: "http://" + readerAddress + "/"}, remote: readerRemote,
	})
	request := httptest.NewRequest(http.MethodPost, contactPath, strings.NewReader(goodFields().Encode()))
	request.RemoteAddr = readerRemote
	request.Header.Set(contentType, formType)
	server.ServeHTTP(httptest.NewRecorder(), request)
	var written bytes.Buffer
	if err := events.NewLines(&written).Write(kept.all()); err != nil {
		test.Fatalf("write the events: %v", err)
	}
	lines := written.String()
	for _, secret := range []string{readerAddress, goodMail, goodMessage, "MyTool", "secret-probe", mailInCampaign} {
		if strings.Contains(lines, secret) {
			test.Errorf("the record holds %q:\n%s", secret, lines)
		}
	}
	if strings.Count(lines, "\n") != 4 {
		test.Errorf("the record holds %d lines; want 4, two pages, a request and a letter", strings.Count(lines, "\n"))
	}
}
