// Package inbox takes the letters a hirer writes to the owner, on the web page or in the terminal, and sees each
// delivered: it holds each client and everyone to a rate, keeps each letter a year in a file of the owner's alone with
// the adapters that have still to deliver it, and has the outbox deliver it, trying again until it is; a refusal no
// retry mends is logged and left for the next start. What a letter holds and how it is checked is the letter package's.
// The reader is told a letter is sent once it is kept, and never how its delivery goes.
package inbox

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"net/netip"
	"slices"
	"sync"
	"time"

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

// How often Run drops the letters past their year
const pruneInterval = 24 * time.Hour

// Inbox takes letters into one file and has its adapters deliver them. A process holds one for its file, since the
// inbox alone knows when it writes there.
type Inbox struct {
	store *store
	// taking holds one Take at a time, so the rates and the file agree on each letter taken
	taking sync.Mutex
	recent recentLetters
	logger *slog.Logger
	outbox *outbox.Outbox[letter.Letter]
	// names are the adapters' names in the order they were handed, which a letter kept waits for
	names []string
}

// New is an inbox that keeps its letters in the file at a path, made where there is none, and has each adapter
// deliver them. It delivers nothing until Run.
func New(path string, logger *slog.Logger, adapters ...outbox.Adapter[letter.Letter]) *Inbox {
	letters := newStore(path, logger)
	delivery := outbox.New(letters, logger, adapters...)
	return &Inbox{store: letters, taking: sync.Mutex{}, recent: recentLetters{kept: nil}, logger: logger, outbox: delivery, names: delivery.Names()}
}

// Adapters are the names of the adapters the inbox delivers by, in the order they were handed.
func (inbox *Inbox) Adapters() []string {
	return slices.Clone(inbox.names)
}

// FailureKind is how Take fell short of a letter kept: a host turns each into what the reader is told. A letter kept
// is sent, whatever comes of its delivery.
type FailureKind int

const (
	// TooMany is a letter past the rate of its client or of everyone's, not kept
	TooMany FailureKind = iota
	// NotKept is a letter the file did not keep, full or not written
	NotKept
)

// Failure is why Take did not keep a letter, and the fault under it where there is one.
type Failure struct {
	Kind FailureKind
	Err  error
}

// failureWords say what each kind of failure is, for a log.
func failureWords() map[FailureKind]string {
	return map[FailureKind]string{
		TooMany: "too many letters lately",
		NotKept: "the letter was not kept",
	}
}

func (failure *Failure) Error() string {
	if failure.Err == nil {
		return failureWords()[failure.Kind]
	}
	return failureWords()[failure.Kind] + ": " + failure.Err.Error()
}

func (failure *Failure) Unwrap() error {
	return failure.Err
}

// Take keeps a letter Read made from a client, once the client is within its rate: nil where it is kept, a *Failure
// otherwise. A letter the client had kept within the window is answered as kept, not kept again; only a letter kept
// counts to the rate. The client is the address the host trusts; an IPv6 one counts by its /64.
func (inbox *Inbox) Take(ctx context.Context, incoming letter.Letter, address netip.Addr) error {
	encoded, err := json.Marshal(incoming)
	if err != nil {
		inbox.logger.ErrorContext(ctx, notKeptLog, slog.Any(keyError, err))
		return &Failure{Kind: NotKept, Err: err}
	}
	client := clientOf(address)
	inbox.taking.Lock()
	defer inbox.taking.Unlock()
	now := time.Now()
	inbox.recent.forget(now)
	if inbox.recent.isResent(client, string(encoded)) {
		inbox.logger.InfoContext(ctx, "a letter sent again was answered as kept", slog.Int(keySize, sizeOf(incoming)))
		return nil
	}
	if inbox.recent.isFull(client) {
		inbox.logger.WarnContext(ctx, "a letter was refused: too many lately")
		return &Failure{Kind: TooMany, Err: nil}
	}
	kept := keptLetter{ID: rand.Text(), At: now, Letter: incoming, Pending: slices.Clone(inbox.names)}
	if err := inbox.keepAndQueue(kept); err != nil {
		inbox.logger.ErrorContext(ctx, notKeptLog, slog.String(keyID, kept.ID), slog.Any(keyError, err))
		return &Failure{Kind: NotKept, Err: err}
	}
	inbox.recent.add(client, string(encoded), now)
	inbox.logger.InfoContext(ctx, "a letter was kept",
		slog.String(keyID, kept.ID), slog.String(keySource, string(incoming.Source())), slog.Int(keySize, sizeOf(incoming)))
	return nil
}

// sizeOf is how many bytes the text of a letter holds.
func sizeOf(written letter.Letter) int {
	return len(written.Mail()) + len(written.Name()) + len(written.About()) + len(written.Message())
}

// keepAndQueue keeps a letter in the file and queues it for each adapter it waits for.
func (inbox *Inbox) keepAndQueue(kept keptLetter) error {
	if err := inbox.store.keep(kept); err != nil {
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

// prune drops from the file each letter that came longer than a year ago, delivered or not. A fault is logged and the
// delivery goes on: the next day's prune tries again.
func (inbox *Inbox) prune(ctx context.Context) {
	if err := inbox.store.rewrite(ctx, pruning{since: time.Now().AddDate(-keptYears, 0, 0)}); err != nil {
		inbox.logger.ErrorContext(ctx, "the old letters were not dropped", slog.Any(keyError, err))
	}
}
