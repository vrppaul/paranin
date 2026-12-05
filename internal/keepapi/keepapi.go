// Package keepapi is the private API between the public site and the keep, the part that holds the letters and the
// tokens and does all outbound work (docs/ARCHITECTURE.md, ADR-0006): HTTP/1.1 with JSON over a unix socket, as
// Docker's own API is, its paths versioned. The keep is the one authority on letters: it reads each, holds it to the
// rates, keeps and delivers it, and the site hands it what a reader wrote and answers what came of it. The site's
// client and the keep's handler share this one definition, so the two never drift.
package keepapi

import (
	"context"
	"net/netip"

	"github.com/vrppaul/paranin/internal/letter"
)

// The API's paths, each of its first version: a letter to take, the addresses a search engine should read again, and
// whether the keep answers
const (
	LettersPath          = "/v1/letters"
	ChangedAddressesPath = "/v1/changed-addresses"
	HealthPath           = "/v1/health"
)

// The most of a request's body the keep reads, and of an answer's the site reads. A letter's fields come to some 62 KB
// at most as a browser posts them, and JSON writes each byte of a character it escapes in up to six, as it does <; the
// offer is a few hundred bytes; the letter sent back with its outcome is as long as the one taken. The changed
// addresses are a few hundred of the site's pages at most, some hundred bytes each.
const (
	longestLetterBody  = 512 << 10
	longestChangesBody = 1 << 20
)

// The media type every body of the API is written in, and the header that names it
const (
	jsonType          = "application/json"
	contentTypeHeader = "Content-Type"
)

// ConnectionsAtOnce is how many connections the keep serves at once, and the most the site's client opens to it, so
// the client waits for one of its own rather than the keep holding a connection past its count unserved. The site
// keeps a few open for its readers' letters and changed addresses, far fewer than this.
const ConnectionsAtOnce = 32

// LetterRequest is a letter as the site hands it to the keep: the fields the reader wrote, the offer the form showed
// them, and the client they wrote from, as the site trusts it.
type LetterRequest struct {
	Fields letter.Fields `json:"fields"`
	Offer  letter.Offer  `json:"offer"`
	Client netip.Addr    `json:"client"`
}

// LetterTaker reads a letter against the offer and takes it from the client it came from, saying what came of it: the
// keep's inbox.
type LetterTaker interface {
	Receive(ctx context.Context, fields letter.Fields, offer letter.Offer, client netip.Addr) letter.Outcome
}

// ChangedAddresses are the addresses of the site a search engine should read again, as the site hands them to the
// keep: the addresses alone, as the keep names the site's host and key file from its own configuration.
type ChangedAddresses struct {
	Addresses []string `json:"addresses"`
}

// ChangesSubmitter takes the addresses a search engine should read again, to have IndexNow told of them: the keep's
// IndexNow pinger, which refuses an address not of its site with indexnow.ErrNotOfSite, and more than it holds with
// indexnow.ErrFull.
type ChangesSubmitter interface {
	Submit(ctx context.Context, addresses []string) error
}
