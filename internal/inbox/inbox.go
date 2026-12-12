// Package inbox takes the letters a hirer writes to the owner, on the web page or in the terminal, and sees each
// delivered: it holds each client and each allocation of clients to a rate and each wording to a cap, keeps each
// letter a year, while its journal has room, in a journal of the owner's alone, with the adapters that have still to
// deliver it and the marks of those that have, and has the outbox deliver it, trying again until it is; a refusal no
// retry mends is logged and left for the next start. A letter lost or late is told the owner as an alert.
// What a letter holds and how it is checked is the letter package's. The reader is told a letter is sent once it is
// kept, and never how its delivery goes.
package inbox

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/vrppaul/paranin/internal/alert"
	"github.com/vrppaul/paranin/internal/clients"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/outbox"
)

// What the inbox's log lines call each value they carry
const (
	keyAdapter = "adapter"
	keyID      = "id"
	keySource  = "source"
	keySize    = "size"
	keyError   = "error"
	keyCount   = "count"
)

// What the log says of a letter the file did not keep, whether it could not be encoded or not written
const notKeptLog = "a letter was not kept"

// What the owner is told of a letter not kept, by its key, which its writer is told was not sent
const (
	notKeptKey     = "letter-not-kept"
	notKeptSummary = "A letter written to you was lost: its writer was told it was not sent."
	notKeptAction  = "The error beside it says why: the letters' journal full of letters still to deliver, or its disk."
)

// What the log says at Error the first time in its window the ceiling on everyone refuses a letter, which real mail
// never meets
const ceilingErrorLog = "the ceiling on letters from everyone refused a letter: a flood, or a site naming any client"

// What the owner is told, by its key, the first time in its window the ceiling on everyone refuses a letter
const (
	ceilingKey     = "letters-ceiling"
	ceilingSummary = "Letters to you are refused: more came from everyone in an hour than real mail ever brings."
	ceilingAction  = "Look at the warnings of letters refused lately, and at the proxy the site trusts to name each client."
)

// happenings tells the owner of a happening, once.
type happenings interface {
	Once(ctx context.Context, told alert.Alert)
}

// How often Run drops the letters past their year
const pruneInterval = 24 * time.Hour

// Inbox takes letters into one file and has its adapters deliver them. A process holds one for its file, since the
// inbox alone knows when it writes there.
type Inbox struct {
	store *store
	// taking holds one take at a time, so the rates and the file agree on each letter taken
	taking sync.Mutex
	recent recentLetters
	logger *slog.Logger
	teller happenings
	outbox *outbox.Outbox[letter.Letter]
	// names are the adapters' names in the order they were handed, which a letter kept waits for
	names []string
}

// New is an inbox that keeps its letters in the file at a path, made where there is none, has each adapter deliver
// them, and tells the owner of a letter lost or late, its outbox of a delivery refused or failing for long. It
// delivers nothing until Run.
func New(path string, logger *slog.Logger, teller outbox.Teller, adapters ...outbox.Adapter[letter.Letter]) *Inbox {
	letters := newStore(path, logger, teller)
	delivery := outbox.New(letters, logger, teller, adapters...)
	return &Inbox{
		store: letters, taking: sync.Mutex{}, recent: recentLetters{kept: nil, ceilingAlerted: time.Time{}}, logger: logger,
		teller: teller, outbox: delivery, names: delivery.Names(),
	}
}

// Adapters are the names of the adapters the inbox delivers by, in the order they were handed.
func (inbox *Inbox) Adapters() []string {
	return slices.Clone(inbox.names)
}

// Receive reads a letter a client wrote against the offer and takes it: refused where it has problems, else sent or
// not sent as the inbox takes it.
func (inbox *Inbox) Receive(ctx context.Context, fields letter.Fields, offer letter.Offer, client netip.Addr) letter.Outcome {
	written, refusal, refused := letter.Read(fields, offer)
	if refused {
		return refusal
	}
	return inbox.take(ctx, written, client)
}

// take keeps a letter Read made from a client, once the client is within its rates and its wording within its cap:
// sent where it is kept, not sent otherwise, the fault under it logged. A letter the client had kept within the window
// is answered as sent, not kept again; only a letter kept counts to the rates. The client and its allocation are those
// of the address the host trusts, as the clients package names them.
func (inbox *Inbox) take(ctx context.Context, incoming letter.Letter, address netip.Addr) letter.Outcome {
	encoded, err := json.Marshal(incoming)
	if err != nil {
		return inbox.notKept(ctx, err)
	}
	inbox.taking.Lock()
	defer inbox.taking.Unlock()
	now := time.Now()
	recent := recentLetter{
		client: clients.BlockOf(address), allocation: clients.AllocationOf(address), letterPrint: sha256.Sum256(encoded),
		wordingPrint: sha256.Sum256([]byte(wordingOf(incoming.Message()))), keptAt: now,
	}
	inbox.recent.forget(now)
	if inbox.recent.isResent(recent) {
		inbox.logger.InfoContext(ctx, "a letter sent again was answered as kept", slog.Int(keySize, sizeOf(incoming)))
		return letter.Sent{Letter: incoming}
	}
	if passed := inbox.recent.passedLimit(recent); passed != noLimit {
		inbox.logRefusal(ctx, passed, now)
		return letter.NotSent{Reason: letter.TooMany}
	}
	kept := keptLetter{ID: rand.Text(), At: now, Letter: incoming, Pending: slices.Clone(inbox.names), DeliveredBy: nil}
	if err := inbox.keepAndQueue(ctx, kept); err != nil {
		return inbox.notKept(ctx, err, slog.String(keyID, kept.ID))
	}
	inbox.recent.add(recent)
	inbox.logger.InfoContext(ctx, "a letter was kept",
		slog.String(keyID, kept.ID), slog.String(keySource, string(incoming.Source())), slog.Int(keySize, sizeOf(incoming)))
	return letter.Sent{Letter: incoming}
}

// notKept logs a letter the file did not keep, by the fault and what else names it, tells the owner, and is what its
// writer is told.
func (inbox *Inbox) notKept(ctx context.Context, err error, naming ...slog.Attr) letter.Outcome {
	inbox.logger.LogAttrs(ctx, slog.LevelError, notKeptLog, append(naming, slog.Any(keyError, err))...)
	inbox.teller.Once(ctx, alert.Alert{Key: notKeptKey, Summary: notKeptSummary, Action: notKeptAction, Fault: err})
	return letter.NotSent{Reason: letter.NotKept}
}

// logRefusal logs a letter refused at a moment for passing a rule: a warning for each, and, the first time in its
// window the ceiling on everyone refuses, an error, told the owner too.
func (inbox *Inbox) logRefusal(ctx context.Context, passed limit, now time.Time) {
	if passed == everyoneLimit && inbox.recent.isCeilingAlertDue(now) {
		inbox.logger.ErrorContext(ctx, ceilingErrorLog)
		inbox.teller.Once(ctx, alert.Alert{Key: ceilingKey, Summary: ceilingSummary, Action: ceilingAction, Fault: nil})
		return
	}
	inbox.logger.WarnContext(ctx, "a letter was refused: too many lately")
}

// sizeOf is how many bytes the text of a letter holds.
func sizeOf(written letter.Letter) int {
	return len(written.Mail()) + len(written.Name()) + len(written.About()) + len(written.Message())
}

// keepAndQueue keeps a letter in the file and queues it for each adapter it waits for.
func (inbox *Inbox) keepAndQueue(ctx context.Context, kept keptLetter) error {
	if err := inbox.store.keep(ctx, kept); err != nil {
		return err
	}
	inbox.outbox.Queue(kept.ID)
	return nil
}

// Run delivers the letters until the context ends: first the file's, each by the adapters it still waits for, then
// each letter taken. It drops each letter past its year at the start and then each day. A letter that waits for an
// adapter that does not run stays in the file. An attempt in hand when the context ends is bounded by it, and the
// letters left stay pending. It is an error where the file cannot be read.
func (inbox *Inbox) Run(ctx context.Context) error {
	inbox.prune(ctx)
	pending, err := inbox.store.load(ctx)
	if err != nil {
		return fmt.Errorf("find the letters still to deliver: %w", err)
	}
	inbox.warnOfUnrun(ctx, pending)
	var dailyPrune sync.WaitGroup
	dailyPrune.Go(func() { inbox.pruneEachDay(ctx) })
	inbox.outbox.Run(ctx)
	dailyPrune.Wait()
	return nil
}

// warnOfUnrun says once how many of the letters still to deliver wait for an adapter that does not run.
func (inbox *Inbox) warnOfUnrun(ctx context.Context, pending []keptLetter) {
	unrun := map[string]int{}
	for _, kept := range pending {
		for _, name := range kept.Pending {
			if !slices.Contains(inbox.names, name) {
				unrun[name]++
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(unrun)) {
		inbox.logger.WarnContext(ctx, "letters wait for an adapter that does not run",
			slog.String(keyAdapter, name), slog.Int(keyCount, unrun[name]))
	}
}

// pruneEachDay prunes once a day until the context ends.
func (inbox *Inbox) pruneEachDay(ctx context.Context) {
	ticker := time.NewTicker(pruneInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			inbox.prune(ctx)
		}
	}
}

// prune drops from the journal each letter that came longer than a year ago, delivered or not, and folds the marks of
// the rest into their letters. A fault is logged and the delivery goes on: the next day's prune tries again.
func (inbox *Inbox) prune(ctx context.Context) {
	if err := inbox.store.compact(ctx, time.Now().AddDate(-keptYears, 0, 0), noBounds()); err != nil {
		inbox.logger.ErrorContext(ctx, "the old letters were not dropped", slog.Any(keyError, err))
	}
}
