// Package indexnow tells search engines that read IndexNow (Bing, Yandex, Seznam, Naver) which pages to read again as
// soon as a post comes out or changes, where a sitemap waits for their next visit (docs/SEO.md, Crawling;
// indexnow.org). It watches what a search engine may index of the public site and sends what changed since it last
// looked.
package indexnow

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/vrppaul/paranin/internal/outbox"
	"github.com/vrppaul/paranin/internal/release"
	"github.com/vrppaul/paranin/internal/routes"
)

// The form of a key IndexNow takes: 8 to 128 characters, each an ASCII letter, a digit or a hyphen.
const (
	shortestKey   = 8
	longestKey    = 128
	keyCharacters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-"
)

// A submission is sent as JSON. IndexNow answers at once; ten seconds outlast a slow link and keep a dead endpoint from
// holding up the next change for long.
const (
	contentTypeHeader = "Content-Type"
	submissionType    = "application/json; charset=utf-8"
	answerTimeout     = 10 * time.Second
)

// CheckKey returns an error saying why a key is not of IndexNow's form.
func CheckKey(key string) error {
	for _, character := range key {
		if !strings.ContainsRune(keyCharacters, character) {
			return fmt.Errorf("an IndexNow key holds letters and digits of ASCII and hyphens alone, and this one holds %q", character)
		}
	}
	// Every character is ASCII, one byte each.
	if length := len(key); length < shortestKey || length > longestKey {
		return fmt.Errorf("an IndexNow key is %d to %d characters long, and this one is %d", shortestKey, longestKey, length)
	}
	return nil
}

// Settings configure a notifier. Key identifies the site, and the site serves its file at the root; Endpoint is where
// submissions go, sent by Client.
type Settings struct {
	Key      string
	Endpoint string
	Client   *http.Client
}

// Notifier tells IndexNow each address a search engine should read again as the site changes. Its outbox retries a
// submission until IndexNow takes it or refuses it for good.
type Notifier struct {
	indexed     *release.Drawing[indexed]
	swaps       <-chan struct{}
	key         string
	submissions *submissions
	outbox      *outbox.Outbox[submission]
}

// New returns a notifier of the site the store serves for the public. It registers its drawing on the store, which must
// not be open yet, and logs each submission's attempts through the logger.
func New(store *release.Store, logger *slog.Logger, settings Settings) *Notifier {
	held := newSubmissions()
	return &Notifier{
		indexed: release.Register(store, indexedOf), swaps: store.Swaps(), key: settings.Key, submissions: held,
		outbox: outbox.New(held, logger, sender{settings: settings}),
	}
}

// Run tells IndexNow what changed until the context ends. A start tells nothing. Each time the store swaps in another
// release (a reload, or a post dated later coming out), it queues one submission of every address added, changed or
// gone since the last look, if there is any. The outbox retries a submission with growing waits; one refused for good
// is logged once and dropped, and the next change sends its own.
func (notifier *Notifier) Run(ctx context.Context) {
	var running sync.WaitGroup
	running.Go(func() { notifier.outbox.Run(ctx) })
	defer running.Wait()
	known := notifier.indexed.Current()
	for {
		select {
		case <-ctx.Done():
			return
		case <-notifier.swaps:
		}
		latest := notifier.indexed.Current()
		if changed := latest.changedSince(known); len(changed) > 0 {
			notifier.queue(latest.addresses, changed)
		}
		known = latest
	}
}

// indexed is what a search engine may index of a release: each page's whole address with the day its text last changed
// (the zero time if unknown), as the sitemap names them, and the site's addresses.
type indexed struct {
	days      map[string]time.Time
	addresses routes.Site
}

// indexedOf returns what a search engine may index of a release's composition.
func indexedOf(composition *release.Composition) indexed {
	site := composition.Site
	days := map[string]time.Time{}
	for _, page := range site.IndexedPages() {
		days[site.Addresses.Address(page.Page, routes.FormatChosen)] = page.Changed
	}
	return indexed{days: days, addresses: site.Addresses}
}

// changedSince returns the sorted addresses added, with a changed day, or gone from the site's host. One on a host the
// site left is skipped: IndexNow refuses a whole submission that names an address on another host than its own.
func (latest indexed) changedSince(known indexed) []string {
	changed := []string{}
	for address, day := range latest.days {
		if knownDay, isKnown := known.days[address]; !isKnown || !knownDay.Equal(day) {
			changed = append(changed, address)
		}
	}
	host := latest.addresses.Host()
	for address := range known.days {
		if _, stays := latest.days[address]; !stays && isOnHost(address, host) {
			changed = append(changed, address)
		}
	}
	slices.Sort(changed)
	return changed
}

// isOnHost reports whether the address is on the host.
func isOnHost(address, host string) bool {
	parsed, err := url.Parse(address)
	return err == nil && parsed.Host == host
}

// submission is the JSON body IndexNow takes (indexnow.org, "Submitting a set of URLs"): the host, the key, the
// address of the key file and the addresses to read again.
type submission struct {
	Host        string   `json:"host"`
	Key         string   `json:"key"`
	KeyLocation string   `json:"keyLocation"`
	URLList     []string `json:"urlList"`
}

// queue has the changed addresses sent to IndexNow.
func (notifier *Notifier) queue(addresses routes.Site, changed []string) {
	sent := submission{Host: addresses.Host(), Key: notifier.key, KeyLocation: addresses.KeyAddress(notifier.key), URLList: changed}
	notifier.outbox.Queue(notifier.submissions.keep(sent, notifier.outbox.Names()))
}
