package indexnow

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/outbox"
	"github.com/vrppaul/paranin/internal/routes"
)

// A key is IndexNow's only where it has 8 to 128 characters, each a letter or a digit of ASCII or a hyphen.
func TestAKeyIsHeldToIndexNowsForm(test *testing.T) {
	cases := []struct {
		name      string
		key       string
		isRefused bool
	}{
		{name: "letters, digits and hyphens", key: "a1B2-c3D4", isRefused: false},
		{name: "the shortest", key: strings.Repeat("a", 8), isRefused: false},
		{name: "the longest", key: strings.Repeat("a", 128), isRefused: false},
		{name: "too short", key: strings.Repeat("a", 7), isRefused: true},
		{name: "too long", key: strings.Repeat("a", 129), isRefused: true},
		{name: "an underscore", key: "abcd_efgh", isRefused: true},
		{name: "a dot", key: "abcd.efgh", isRefused: true},
		{name: "a slash", key: "abcd/efgh", isRefused: true},
		{name: "a letter outside ASCII", key: "abcdéfgh", isRefused: true},
		{name: "none", key: "", isRefused: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if err := CheckKey(testCase.key); (err != nil) != testCase.isRefused {
				test.Errorf("CheckKey(%q) = %v, want it refused: %t", testCase.key, err, testCase.isRefused)
			}
		})
	}
}

// The site the tests submit for: its key, the address of its key file, its host, two addresses on it, and one on
// another host
const (
	testKey      = "fixture-key-3f9a"
	testKeyFile  = "https://example.test/fixture-key-3f9a.txt"
	fixtureHost  = "example.test"
	firstPage    = "https://example.test/blog/first"
	secondPage   = "https://example.test/blog/second"
	thirdPage    = "https://example.test/blog/third"
	elsewhere    = "https://elsewhere.test/blog/first"
	pagesAddress = "https://example.test/page/"
)

// keptPerTest is how many submissions a test keeps, more than any test makes.
const keptPerTest = 16

// firstRetryWithin is how long a test waits for the first retry: the outbox's first wait and a second more.
const firstRetryWithin = outbox.FirstWait + time.Second

// endpoint stands for IndexNow: it hands the test each submission it takes and answers with the status the test sets.
// It is the client's transport, in process.
type endpoint struct {
	submissions chan submission
	status      *atomic.Int64
}

// endpointOf returns an endpoint that answers 200 until the test says otherwise.
func endpointOf() endpoint {
	status := &atomic.Int64{}
	status.Store(http.StatusOK)
	return endpoint{submissions: make(chan submission, keptPerTest), status: status}
}

// RoundTrip records the request's submission and answers with the set status.
func (taken endpoint) RoundTrip(request *http.Request) (*http.Response, error) {
	var sent submission
	// A body that does not decode is recorded empty, which no test wants.
	_ = json.NewDecoder(request.Body).Decode(&sent)
	taken.submissions <- sent
	status := int(taken.status.Load())
	return &http.Response{StatusCode: status, Status: http.StatusText(status), Header: http.Header{}, Body: http.NoBody, Request: request}, nil
}

// takenSubmissions returns the submissions taken and not yet handed to the test, in order.
func (taken endpoint) takenSubmissions() []submission {
	var submissions []submission
	for range len(taken.submissions) {
		submissions = append(submissions, <-taken.submissions)
	}
	return submissions
}

// submissionOf returns the submission the tests' site makes of the changed addresses.
func submissionOf(addresses ...string) submission {
	return submission{Host: fixtureHost, Key: testKey, KeyLocation: testKeyFile, URLList: addresses}
}

// pinging runs a pinger for the fixture site, which tells the endpoint and logs through the handler, until the test
// ends; it is made in a synctest bubble, so its waits pass on the bubble's clock.
func pinging(test *testing.T, toldAt endpoint, logged slog.Handler) *Pinger {
	site := fixtures.Site(fixtures.LoadedContent(test))
	pinger := NewPinger(slog.New(logged), fixtures.NewRecordedTeller(), Settings{
		Key: testKey, Site: func() routes.Site { return site }, Endpoint: "https://indexnow.test/indexnow",
		Client: &http.Client{Transport: toldAt},
	})
	running, stop := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go runPinger(running, pinger, stopped)
	test.Cleanup(func() { stopPinger(stop, stopped) })
	return pinger
}

// runPinger runs the pinger until its context ends, then closes stopped.
func runPinger(ctx context.Context, pinger *Pinger, stopped chan<- struct{}) {
	pinger.Run(ctx)
	close(stopped)
}

// stopPinger ends the pinger's run and waits for it to return.
func stopPinger(stop context.CancelFunc, stopped <-chan struct{}) {
	stop()
	<-stopped
}

// submitted hands the pinger addresses, failing the test where it does not take them.
func submitted(test *testing.T, pinger *Pinger, addresses ...string) {
	if err := pinger.Submit(context.Background(), addresses); err != nil {
		test.Fatalf("Submit(%q) = %v, want nil", addresses, err)
	}
}

// The pinger sends what it is handed to IndexNow, each address once, on the site's host with the address of its key
// file; what IndexNow took is not sent again with what is handed next.
func TestThePingerSendsEachAddressOnce(test *testing.T) {
	toldAt := endpointOf()
	synctest.Test(test, func(test *testing.T) {
		pinger := pinging(test, toldAt, slog.DiscardHandler)
		submitted(test, pinger, firstPage, secondPage, firstPage)
		synctest.Wait()
		submitted(test, pinger, thirdPage)
		synctest.Wait()
		want := []submission{submissionOf(firstPage, secondPage), submissionOf(thirdPage)}
		if got := toldAt.takenSubmissions(); !reflect.DeepEqual(got, want) {
			test.Errorf("IndexNow was told %+v, want %+v", got, want)
		}
	})
}

// What IndexNow fails to take with a server error is sent again after a wait, with what was handed meanwhile.
func TestWhatFailedIsSentAgainWithWhatCameSince(test *testing.T) {
	toldAt := endpointOf()
	synctest.Test(test, func(test *testing.T) {
		pinger := pinging(test, toldAt, slog.DiscardHandler)
		toldAt.status.Store(http.StatusServiceUnavailable)
		submitted(test, pinger, firstPage)
		synctest.Wait()
		toldAt.status.Store(http.StatusOK)
		submitted(test, pinger, secondPage)
		time.Sleep(firstRetryWithin)
		synctest.Wait()
		want := []submission{submissionOf(firstPage), submissionOf(firstPage, secondPage)}
		if got := toldAt.takenSubmissions(); !reflect.DeepEqual(got, want) {
			test.Errorf("IndexNow was told %+v, want %+v", got, want)
		}
	})
}

// What IndexNow refuses for good, as it does an unknown key, is logged once and sent no more; what is handed next is
// sent alone.
func TestWhatIsRefusedIsLoggedOnceAndDropped(test *testing.T) {
	toldAt := endpointOf()
	synctest.Test(test, func(test *testing.T) {
		logged := fixtures.ErrorCounter{Count: &atomic.Int32{}}
		pinger := pinging(test, toldAt, logged)
		toldAt.status.Store(http.StatusForbidden)
		submitted(test, pinger, firstPage)
		synctest.Wait()
		toldAt.status.Store(http.StatusOK)
		submitted(test, pinger, secondPage)
		synctest.Wait()
		want := []submission{submissionOf(firstPage), submissionOf(secondPage)}
		if got := toldAt.takenSubmissions(); !reflect.DeepEqual(got, want) || logged.Count.Load() != 1 {
			test.Errorf("IndexNow was told %+v, logging %d errors; want %+v, logging one", got, logged.Count.Load(), want)
		}
	})
}

// Addresses handed with one not of the site, on another host or longer than an address may be, are refused whole and
// none is sent, as IndexNow would refuse them all and the key is the site's own.
func TestAnAddressNotOfTheSiteIsRefused(test *testing.T) {
	cases := []struct {
		name    string
		address string
	}{
		{name: "on another host", address: elsewhere},
		{name: "longer than an address may be", address: pagesAddress + strings.Repeat("a", longestAddress)},
		{name: "no web address", address: "mailto:jane@example.test"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			toldAt := endpointOf()
			synctest.Test(test, func(test *testing.T) {
				err := pinging(test, toldAt, slog.DiscardHandler).Submit(context.Background(), []string{firstPage, testCase.address})
				synctest.Wait()
				if got := toldAt.takenSubmissions(); !errors.Is(err, ErrNotOfSite) || len(got) != 0 {
					test.Errorf("Submit = %v, IndexNow told %+v; want %v and nothing", err, got, ErrNotOfSite)
				}
			})
		})
	}
}

// The pinger holds IndexNow's most addresses in one submission while IndexNow takes none: past them it refuses what is
// handed, unless it holds each already.
func TestThePingerHoldsNoMoreThanIndexNowTakesAtOnce(test *testing.T) {
	toldAt := endpointOf()
	synctest.Test(test, func(test *testing.T) {
		pinger := pinging(test, toldAt, slog.DiscardHandler)
		toldAt.status.Store(http.StatusServiceUnavailable)
		allButOne := make([]string, 0, mostAddresses-1)
		for page := range mostAddresses - 1 {
			allButOne = append(allButOne, pagesAddress+strconv.Itoa(page))
		}
		submitted(test, pinger, allButOne...)
		submitted(test, pinger, firstPage)
		submitted(test, pinger, allButOne[0], firstPage)
		synctest.Wait()
		if err := pinger.Submit(context.Background(), []string{secondPage}); !errors.Is(err, ErrFull) {
			test.Errorf("Submit past the most held = %v, want %v", err, ErrFull)
		}
	})
}
