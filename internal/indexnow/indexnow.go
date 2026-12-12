// Package indexnow tells search engines that read IndexNow (Bing, Yandex, Seznam, Naver) which addresses of a site to
// read again (indexnow.org): it holds a key to IndexNow's form, and the addresses of its site that changed, one set of
// them, which an outbox sends, retrying until IndexNow takes or refuses them. Which addresses changed is its caller's
// to say; whoever holds the site's releases says it, in process or through the keep (docs/ARCHITECTURE.md, ADR-0006).
package indexnow

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/vrppaul/paranin/internal/alert"
	"github.com/vrppaul/paranin/internal/outbox"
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

// How many addresses the pinger holds to send, IndexNow's most in one submission (indexnow.org, "Submitting a set of
// URLs"), and how long one may be, the length past which browsers and servers commonly refuse one; so what it holds
// is bounded at some 20 MB, whatever it is handed.
const (
	mostAddresses  = 10_000
	longestAddress = 2048
)

// ErrNotOfSite is the fault of an address handed that is not one of the pinger's site, on its host and no longer than
// an address may be: IndexNow refuses a whole submission that names one on another host, and a key is the site's own.
var ErrNotOfSite = errors.New("an address handed is not one of the site's")

// ErrFull is the fault of addresses handed past the most the pinger holds while IndexNow does not take what it holds.
var ErrFull = errors.New("the pinger holds the most addresses it may")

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

// Settings configure a pinger. Key identifies the site, and Site is the site as it is served now, whose host every
// address must be on and which serves the key's file; Endpoint is where submissions go, sent by Client.
type Settings struct {
	Key      string
	Site     func() routes.Site
	Endpoint string
	Client   *http.Client
}

// submission is the JSON body IndexNow takes (indexnow.org, "Submitting a set of URLs"): the host, the key, the
// address of the key file and the addresses to read again.
type submission struct {
	Host        string   `json:"host"`
	Key         string   `json:"key"`
	KeyLocation string   `json:"keyLocation"`
	URLList     []string `json:"urlList"`
}

// Pinger tells IndexNow of the addresses it is handed. It holds one set of them, each once, which its outbox sends,
// what is handed meanwhile joining it, until IndexNow takes or refuses what was sent; one refused is logged once and
// dropped.
type Pinger struct {
	changes *changes
	outbox  *outbox.Outbox[submission]
}

// NewPinger returns a pinger of the settings' key, site and endpoint, which logs each submission's attempts through the
// logger and tells the owner where IndexNow refuses them or they fail for long.
func NewPinger(logger *slog.Logger, teller alert.Teller, settings Settings) *Pinger {
	held := newChanges(settings.Key, settings.Site)
	return &Pinger{changes: held, outbox: outbox.New(held, logger, teller, sender{settings: settings})}
}

// Submit has the addresses sent to IndexNow with the ones the pinger holds: ErrNotOfSite where one is not the site's,
// and ErrFull where they would pass the most it holds, each taking none of them.
func (pinger *Pinger) Submit(_ context.Context, addresses []string) error {
	if err := pinger.changes.add(addresses); err != nil {
		return err
	}
	pinger.outbox.Queue(changesID)
	return nil
}

// Run sends what the pinger holds until the context ends.
//
//wrapper:the pinger's sending is its outbox's run, which no caller holds
func (pinger *Pinger) Run(ctx context.Context) {
	pinger.outbox.Run(ctx)
}
