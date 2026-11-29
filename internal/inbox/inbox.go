// Package inbox takes the letters a hirer writes to the owner, on the web page or in the terminal, and sees each
// delivered: it holds each client and everyone to a rate, keeps each letter a year in a file of the owner's alone with
// the adapters that have still to deliver it, and runs one worker per adapter, which tries again, after a longer wait
// each time, until the letter is delivered; a refusal no retry mends is logged and left for the next start. What a
// letter holds and how it is checked is the letter package's. The reader is told a letter is sent once it is kept, and
// never how its delivery goes.
package inbox

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"maps"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/vrppaul/paranin/internal/letter"
)

// What the inbox's log lines call each value they carry
const (
	keyAdapter  = "adapter"
	keyID       = "id"
	keySource   = "source"
	keySize     = "size"
	keyAttempt  = "attempt"
	keyNextWait = "next_wait"
	keyError    = "error"
	keyCount    = "count"
)

// Inbox takes letters into one file and has its adapters deliver them. A process holds one for its file, since the
// inbox alone knows when it writes there.
type Inbox struct {
	store  *store
	rates  *rates
	logger *slog.Logger
	// names are the adapters' names in the order they were handed, which a letter kept waits for
	names   []string
	workers map[string]*worker
	// handing is held while a letter is kept and queued, and while the start queues what the file holds, so a letter
	// reaches a queue once
	handing sync.Mutex
}

// New is an inbox that keeps its letters in the file at a path, made where there is none, and has each adapter
// deliver them. It delivers nothing until Run.
func New(path string, logger *slog.Logger, adapters ...Adapter) *Inbox {
	inbox := &Inbox{
		store: newStore(path, logger), rates: newRates(), logger: logger, names: make([]string, 0, len(adapters)),
		workers: map[string]*worker{}, handing: sync.Mutex{},
	}
	for _, adapter := range adapters {
		inbox.names = append(inbox.names, adapter.Name())
		inbox.workers[adapter.Name()] = &worker{adapter: adapter, queue: newQueue(), store: inbox.store, logger: logger}
	}
	return inbox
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

// Take takes a letter Read made from a client: it holds the client to its rate and keeps the letter with the adapters
// that run, which Run then has deliver it. It is nil where the letter is kept and a *Failure otherwise. The client is
// the address the host trusts as the writer's; an IPv6 one is counted by its /64. The context bounds the log alone.
func (inbox *Inbox) Take(ctx context.Context, incoming letter.Letter, client netip.Addr) error {
	if !inbox.rates.admit(client) {
		inbox.logger.WarnContext(ctx, "a letter was refused: too many lately")
		return &Failure{Kind: TooMany, Err: nil}
	}
	kept := keptLetter{ID: rand.Text(), At: time.Now(), Letter: incoming, Pending: slices.Clone(inbox.names)}
	if err := inbox.keepAndQueue(kept); err != nil {
		inbox.logger.ErrorContext(ctx, "a letter was not kept", slog.String(keyID, kept.ID), slog.Any(keyError, err))
		return &Failure{Kind: NotKept, Err: err}
	}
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
	inbox.handing.Lock()
	defer inbox.handing.Unlock()
	if err := inbox.store.keep(kept); err != nil {
		return err
	}
	inbox.queue(kept)
	return nil
}

// queue queues a letter kept for each adapter that runs and that it waits for. A queue takes a letter once, whoever
// hands it.
func (inbox *Inbox) queue(kept keptLetter) {
	for _, name := range kept.Pending {
		if worker, isRunning := inbox.workers[name]; isRunning {
			worker.queue.add(waiting{id: kept.ID, attempt: 0, due: time.Time{}})
		}
	}
}

// Run delivers the letters until the context ends: first the file's, each by the adapters it still waits for, then
// each letter taken. A letter that waits for an adapter that does not run stays in the file. An attempt in hand when
// the context ends is bounded by it, and the letters left stay pending. It is an error where the file cannot be read.
func (inbox *Inbox) Run(ctx context.Context) error {
	if err := inbox.queuePending(ctx); err != nil {
		return err
	}
	var running sync.WaitGroup
	for _, worker := range inbox.workers {
		running.Go(func() { worker.run(ctx) })
	}
	running.Wait()
	return nil
}

// queuePending queues each letter of the file for the adapters it waits for, and says once how many wait for an
// adapter that does not run.
func (inbox *Inbox) queuePending(ctx context.Context) error {
	inbox.handing.Lock()
	defer inbox.handing.Unlock()
	pending, err := inbox.store.load(ctx)
	if err != nil {
		return fmt.Errorf("find the letters still to deliver: %w", err)
	}
	unrun := map[string]int{}
	for _, kept := range pending {
		inbox.queue(kept)
		for _, name := range kept.Pending {
			if _, isRunning := inbox.workers[name]; !isRunning {
				unrun[name]++
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(unrun)) {
		inbox.logger.WarnContext(ctx, "letters wait for an adapter that does not run",
			slog.String(keyAdapter, name), slog.Int(keyCount, unrun[name]))
	}
	return nil
}

// Prune drops from the file each letter that came longer than a year ago, delivered or not: the host calls it as it
// starts and once a day.
func (inbox *Inbox) Prune(ctx context.Context) error {
	return inbox.store.rewrite(ctx, pruning{since: time.Now().AddDate(-keptYears, 0, 0)})
}
