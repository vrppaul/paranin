package keepapi

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/inbox"
	"github.com/vrppaul/paranin/internal/indexnow"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/routes"
)

// The client the tests' letters come from
const testClient = "192.0.2.7"

// A letter of the fixture's form that reads: about nothing chosen, from a mail, with a message
const (
	fixtureMail    = "jane@example.test"
	fixtureMessage = "We have a role for you."
	badMail        = "nobody"
)

// The key a test's pinger is known by, an address of the fixture site a test hands on as changed, and one of another
const (
	changedKey    = "fixture-key-3f9a"
	changedPage   = "https://example.test/blog/added"
	elsewherePage = "https://elsewhere.test/blog/added"
)

// offerOf is what the fixture profile's contact offers.
func offerOf(test *testing.T) letter.Offer {
	snapshot, err := content.Load(os.DirFS(fixtures.ContentFolder(test)))
	if err != nil {
		test.Fatalf("load the fixture content: %v", err)
	}
	return letter.OfferOf(snapshot.Profile.Contact)
}

// fieldsOf are the fields of a letter from the web of a mail and the fixture's message.
func fieldsOf(mail string) letter.Fields {
	return letter.Fields{Source: letter.SourceWeb, Mail: mail, Name: "", About: "", Salary: "", Currency: "", Message: fixtureMessage}
}

// serving serves a handler on a socket of the test's own until the test ends, and returns a client of it.
func serving(test *testing.T, handler http.Handler) *Client {
	path := fixtures.SocketIn(test)
	listener, err := net.Listen(unixNetwork, path)
	if err != nil {
		test.Fatalf("listen on %q: %v", path, err)
	}
	server := &http.Server{Handler: handler} //nolint:gosec // a test's server on a socket of its own
	go func() { _ = server.Serve(listener) }()
	test.Cleanup(func() { _ = server.Close() })
	return NewClient(UnixTransport(path), UnixBase, slog.New(slog.DiscardHandler))
}

// takenLetter is what a stub keep was handed of a letter.
type takenLetter struct {
	fields letter.Fields
	offer  letter.Offer
	client netip.Addr
}

// stubLetters answers every letter with one outcome and records what it was handed.
type stubLetters struct {
	outcome letter.Outcome
	mutex   sync.Mutex
	taken   []takenLetter
}

func (stub *stubLetters) Receive(_ context.Context, fields letter.Fields, offer letter.Offer, client netip.Addr) letter.Outcome {
	stub.mutex.Lock()
	defer stub.mutex.Unlock()
	stub.taken = append(stub.taken, takenLetter{fields: fields, offer: offer, client: client})
	return stub.outcome
}

// stubChanges records each set of changed addresses it is handed, and answers each with one fault, or none.
type stubChanges struct {
	fault  error
	mutex  sync.Mutex
	handed [][]string
}

func (stub *stubChanges) Submit(_ context.Context, addresses []string) error {
	stub.mutex.Lock()
	defer stub.mutex.Unlock()
	stub.handed = append(stub.handed, addresses)
	return stub.fault
}

// A letter crosses the socket whole: the keep is handed the fields, the offer and the client as the site had them, and
// the site is answered the outcome of every kind as the keep had it.
func TestALetterAndItsOutcomeCrossTheSocket(test *testing.T) {
	offer := offerOf(test)
	written, _, _ := letter.Read(fieldsOf(fixtureMail), offer)
	cases := []struct {
		name    string
		outcome letter.Outcome
	}{
		{name: "sent", outcome: letter.Sent{Letter: written}},
		{name: "refused for its problems", outcome: letter.Refused{First: letter.MailMalformed, Others: letter.Problems{letter.MessageTooLong}}},
		{name: "too many lately", outcome: letter.NotSent{Reason: letter.TooMany}},
		{name: "not kept", outcome: letter.NotSent{Reason: letter.NotKept}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			letters := &stubLetters{outcome: testCase.outcome, mutex: sync.Mutex{}, taken: nil}
			client := serving(test, Handler(letters, nil, slog.New(slog.DiscardHandler)))
			from := netip.MustParseAddr(testClient)
			got := client.Receive(context.Background(), fieldsOf(fixtureMail), offer, from)
			want := []takenLetter{{fields: fieldsOf(fixtureMail), offer: offer, client: from}}
			if !reflect.DeepEqual(got, testCase.outcome) || !reflect.DeepEqual(letters.taken, want) {
				test.Errorf("Receive = %+v, the keep handed %+v; want %+v, and %+v", got, letters.taken, testCase.outcome, want)
			}
		})
	}
}

// A letter the keep does not answer for, as where it does not run, is told to the reader as not kept, and the site
// goes on.
func TestALetterIsNotKeptWhereTheKeepDoesNotAnswer(test *testing.T) {
	client := NewClient(UnixTransport(fixtures.SocketIn(test)), UnixBase, slog.New(slog.DiscardHandler))
	got := client.Receive(context.Background(), fieldsOf(fixtureMail), offerOf(test), netip.MustParseAddr(testClient))
	if want := letter.Outcome(letter.NotSent{Reason: letter.NotKept}); got != want || client.Health(context.Background()) == nil {
		test.Errorf("Receive with no keep = %+v, and its health no fault; want %+v and a fault", got, want)
	}
}

// losingFirstAnswer is a handler that serves its first request and loses the answer, as a keep that took a letter and
// stopped, or a link cut, does; it serves every later one whole.
type losingFirstAnswer struct {
	handler http.Handler
	mutex   sync.Mutex
	served  int
}

func (losing *losingFirstAnswer) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	losing.mutex.Lock()
	losing.served++
	isFirst := losing.served == 1
	losing.mutex.Unlock()
	if !isFirst {
		losing.handler.ServeHTTP(writer, request)
		return
	}
	losing.handler.ServeHTTP(discardingWriter{header: http.Header{}}, request)
	// the answer is lost with the connection
	panic(http.ErrAbortHandler)
}

// discardingWriter is an answer no one reads.
type discardingWriter struct {
	header http.Header
}

func (writer discardingWriter) Header() http.Header { return writer.header }

func (discardingWriter) Write(written []byte) (int, error) { return len(written), nil }

func (discardingWriter) WriteHeader(int) {}

// A letter the keep kept, whose answer was lost on the way, is told to the reader as not kept; sent again, the keep
// answers it as sent and keeps it once.
func TestALetterSentAgainAfterALostAnswerIsKeptOnce(test *testing.T) {
	path := filepath.Join(test.TempDir(), "messages.jsonl")
	letters := inbox.New(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
	client := serving(test, &losingFirstAnswer{handler: Handler(letters, nil, slog.New(slog.DiscardHandler)), mutex: sync.Mutex{}, served: 0})
	offer, from := offerOf(test), netip.MustParseAddr(testClient)
	first := client.Receive(context.Background(), fieldsOf(fixtureMail), offer, from)
	again := client.Receive(context.Background(), fieldsOf(fixtureMail), offer, from)
	journal, err := os.ReadFile(path)
	_, isSent := again.(letter.Sent)
	if first != letter.Outcome(letter.NotSent{Reason: letter.NotKept}) || !isSent || err != nil || bytes.Count(journal, []byte("\n")) != 1 {
		test.Errorf("a letter whose answer was lost = %+v, sent again %+v, the journal holding %q, %v; want not kept, then "+
			"sent, and one letter", first, again, journal, err)
	}
}

// A letter with problems is refused by the keep for them, as the keep alone reads a letter, and the site is answered
// each problem.
func TestALetterWithProblemsIsRefusedByTheKeep(test *testing.T) {
	letters := inbox.New(filepath.Join(test.TempDir(), "messages.jsonl"), slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
	client := serving(test, Handler(letters, nil, slog.New(slog.DiscardHandler)))
	got := client.Receive(context.Background(), fieldsOf(badMail), offerOf(test), netip.MustParseAddr(testClient))
	if want := letter.Outcome(letter.Refused{First: letter.MailMalformed, Others: letter.Problems{}}); !reflect.DeepEqual(got, want) {
		test.Errorf("Receive of a letter with problems = %+v, want %+v", got, want)
	}
}

// statusOf posts a body to a path of the keep the client reaches, and is the status it answers.
func statusOf(test *testing.T, client *Client, path, body string) int {
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, UnixBase+path, strings.NewReader(body))
	if err != nil {
		test.Fatalf("make the request: %v", err)
	}
	response, err := client.http.Do(request)
	if err != nil {
		test.Fatalf("POST %s = %v", path, err)
	}
	_ = response.Body.Close()
	return response.StatusCode
}

// The addresses the site hands on as changed reach the keep's pinger alone, as handed; a keep with no pinger takes
// none, and the site is told so.
func TestChangedAddressesReachTheKeepsPinger(test *testing.T) {
	changes := &stubChanges{fault: nil, mutex: sync.Mutex{}, handed: nil}
	withPinger := serving(test, Handler(&stubLetters{outcome: nil, mutex: sync.Mutex{}, taken: nil}, changes, slog.New(slog.DiscardHandler)))
	withoutPinger := serving(test, Handler(&stubLetters{outcome: nil, mutex: sync.Mutex{}, taken: nil}, nil, slog.New(slog.DiscardHandler)))
	err := withPinger.Submit(context.Background(), []string{changedPage})
	refused := withoutPinger.Submit(context.Background(), []string{changedPage})
	if err != nil || !reflect.DeepEqual(changes.handed, [][]string{{changedPage}}) || !errors.Is(refused, errAnswered) {
		test.Errorf("Submit = %v, the pinger handed %q, and with no pinger %v; want nil, %q, and %v", err, changes.handed,
			refused, changedPage, errAnswered)
	}
}

// Addresses the keep's pinger refuses are answered by why: an address not of the site with 400, as no retry mends it,
// and more than the pinger holds with 503, as it holds less once IndexNow takes them.
func TestChangedAddressesRefusedAreAnsweredByWhy(test *testing.T) {
	site := fixtures.Site(fixtures.LoadedContent(test))
	pinger := indexnow.NewPinger(slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), indexnow.Settings{
		Key: changedKey, Site: func() routes.Site { return site }, Endpoint: "", Client: nil,
	})
	full := &stubChanges{fault: indexnow.ErrFull, mutex: sync.Mutex{}, handed: nil}
	offSite := statusOf(test, serving(test, Handler(&stubLetters{outcome: nil, mutex: sync.Mutex{}, taken: nil}, pinger, slog.New(slog.DiscardHandler))),
		ChangedAddressesPath, `{"addresses":["`+elsewherePage+`"]}`)
	tooMany := statusOf(test, serving(test, Handler(&stubLetters{outcome: nil, mutex: sync.Mutex{}, taken: nil}, full, slog.New(slog.DiscardHandler))),
		ChangedAddressesPath, `{"addresses":["`+changedPage+`"]}`)
	if offSite != http.StatusBadRequest || tooMany != http.StatusServiceUnavailable {
		test.Errorf("an address of another site = %d, past the most held = %d; want %d and %d", offSite, tooMany,
			http.StatusBadRequest, http.StatusServiceUnavailable)
	}
}

// A request's body past its bound, naming a field the API does not take, or with more after its one value, is answered
// 400 and reaches no part of the keep.
func TestABodyPastItsBoundOrOfAnotherFormIsRefused(test *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{name: "past its bound", body: `{"fields":{"message":"` + strings.Repeat("x", longestLetterBody) + `"}}`},
		{name: "of another form", body: `{"letter":{}}`},
		{name: "with a second value", body: `{"fields":{}} {"fields":{}}`},
		{name: "with words after its value", body: `{"fields":{}} more`},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			letters := &stubLetters{outcome: nil, mutex: sync.Mutex{}, taken: nil}
			client := serving(test, Handler(letters, nil, slog.New(slog.DiscardHandler)))
			if status := statusOf(test, client, LettersPath, testCase.body); status != http.StatusBadRequest || len(letters.taken) != 0 {
				test.Errorf("a body %s = %d, the keep handed %d letters; want %d and none", testCase.name, status, len(letters.taken),
					http.StatusBadRequest)
			}
		})
	}
}
