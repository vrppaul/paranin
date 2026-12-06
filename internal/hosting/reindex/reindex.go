// Package reindex has search engines that read IndexNow read again the pages of the public site as soon as their text
// changes, a post coming out or a role added, where a sitemap waits for their next visit (docs/SEO.md, Crawling). It
// watches what a search engine may index of each release and hands a submitter what changed since it last looked: the
// IndexNow pinger in process, or the client of the part that does all outbound work.
package reindex

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"log/slog"
	"net/url"
	"slices"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/release"
	"github.com/vrppaul/paranin/internal/routes"
)

// The keys of what the log says
const errorKey = "error"

// Submitter takes the addresses of the site a search engine should read again, to have IndexNow told of them; it names
// the site's host and key file itself, from what it is configured with.
type Submitter interface {
	Submit(ctx context.Context, addresses []string) error
}

// Notifier hands a submitter each address a search engine should read again as the site changes.
type Notifier struct {
	indexed   *release.Drawing[indexed]
	swaps     <-chan struct{}
	submitter Submitter
	logger    *slog.Logger
}

// New returns a notifier of the site the store serves for the public, which hands what changes to the submitter. It
// registers its drawing on the store, which must not be open yet, and logs a change the submitter did not take through
// the logger.
func New(store *release.Store, logger *slog.Logger, submitter Submitter) *Notifier {
	return &Notifier{indexed: release.Register(store, indexedOf), swaps: store.Swaps(), submitter: submitter, logger: logger}
}

// Run hands the submitter what changed until the context ends. A start hands nothing. Each time the store swaps in
// another release (a reload, or a post dated later coming out), it hands every address added, changed or gone since
// the last look, if there is any.
func (notifier *Notifier) Run(ctx context.Context) {
	known := notifier.indexed.Current()
	for {
		select {
		case <-ctx.Done():
			return
		case <-notifier.swaps:
		}
		latest := notifier.indexed.Current()
		if changed := latest.changedSince(known); len(changed) > 0 {
			notifier.submit(ctx, changed)
		}
		known = latest
	}
}

// submit hands the submitter the changed addresses of the site; ones it does not take are logged and left, as a crawler
// finds the pages through the sitemap all the same.
func (notifier *Notifier) submit(ctx context.Context, changed []string) {
	if err := notifier.submitter.Submit(ctx, changed); err != nil {
		notifier.logger.WarnContext(ctx, "the changed addresses were not handed on to IndexNow", slog.Any(errorKey, err))
	}
}

// fingerprint is a page's document, as every face draws it, hashed: two pages of one fingerprint read the same.
type fingerprint [sha256.Size]byte

// indexed is what a search engine may index of a release: each page's whole address with its fingerprint, and the
// site's addresses.
type indexed struct {
	fingerprints map[string]fingerprint
	addresses    routes.Site
}

// indexedOf returns what a search engine may index of a release's composition, each page by its fingerprint.
func indexedOf(composition *release.Composition) indexed {
	site := composition.Site
	fingerprints := map[string]fingerprint{}
	for _, page := range site.IndexedPages() {
		fingerprints[site.Addresses.Address(page.Page, routes.FormatChosen)] = fingerprintOf(page.Document)
	}
	return indexed{fingerprints: fingerprints, addresses: site.Addresses}
}

// fingerprintOf is a page's fingerprint: its document as JSON writes it, field by field in the order its types name
// them, which a post's new version, a role added or a neighbour's title changes, its description among them. A change
// to the code that draws a page changes none: the site starts with it, and a start hands nothing.
func fingerprintOf(page document.Document) fingerprint {
	// strings, numbers, times and slices of them, which JSON always writes (TestEveryDocumentServedIsWritten)
	written, _ := json.Marshal(page)
	return sha256.Sum256(written)
}

// changedSince returns the sorted addresses added, with a changed fingerprint, or gone from the site's host. One on a
// host the site left is skipped: IndexNow refuses a whole submission that names an address on another host than its
// own.
func (latest indexed) changedSince(known indexed) []string {
	changed := []string{}
	for address, written := range latest.fingerprints {
		if knownPrint, isKnown := known.fingerprints[address]; !isKnown || knownPrint != written {
			changed = append(changed, address)
		}
	}
	host := latest.addresses.Host()
	for address := range known.fingerprints {
		if _, stays := latest.fingerprints[address]; !stays && isOnHost(address, host) {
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
