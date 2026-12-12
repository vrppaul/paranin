// Package outbox delivers items out of the process, one worker per adapter, and retries what fails, telling the owner
// of a delivery refused for good and of deliveries failing for long. It keeps no file and opens no connection: the
// caller's store holds what is pending, and its adapters make the attempts.
package outbox

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/vrppaul/paranin/internal/alert"
)

// The keys of the log lines' values.
const (
	keyAdapter  = "adapter"
	keyID       = "id"
	keyAttempt  = "attempt"
	keyNextWait = "next_wait"
	keyError    = "error"
)

// Adapter is one way to deliver a payload. The outbox retries a failed attempt; an adapter never does.
type Adapter[Payload any] interface {
	// Name is the key the store keeps the adapter's pending items by; it never changes.
	Name() string
	// Deliver makes one attempt, bounded by the context, and returns nil when the payload is delivered.
	Deliver(ctx context.Context, payload Payload) error
}

// Store is the caller's record of which items wait for which adapter. The outbox keeps only the ids it is to attempt.
type Store[Payload any] interface {
	// Pending returns the ids of the items the adapter has still to deliver.
	Pending(adapter string) []string
	// Find returns the payload before each attempt, and false when the item is gone or the adapter has delivered it.
	Find(ctx context.Context, id, adapter string) (Payload, bool)
	// Delivered records that the adapter has delivered the item.
	Delivered(ctx context.Context, id, adapter string) error
	// Refused records that the adapter refused the item for good; the store keeps it pending for the next start, or
	// forgets it.
	Refused(ctx context.Context, id, adapter string)
}

// Teller tells the owner of an adapter's delivery refused for good, once, and of its deliveries failing for long, a
// problem fired while it lasts and resolved at its end.
type Teller interface {
	Once(ctx context.Context, told alert.Alert)
	Fire(ctx context.Context, problem alert.Alert)
	Resolve(ctx context.Context, key string)
}

// Outbox has each adapter deliver what its store holds pending.
type Outbox[Payload any] struct {
	store   Store[Payload]
	workers []*worker[Payload]
}

// New returns an outbox of the adapters over the store, which tells the owner of an adapter's deliveries refused or
// failing for long. It delivers nothing until Run.
func New[Payload any](store Store[Payload], logger *slog.Logger, teller Teller, adapters ...Adapter[Payload]) *Outbox[Payload] {
	outbox := &Outbox[Payload]{store: store, workers: make([]*worker[Payload], 0, len(adapters))}
	for _, adapter := range adapters {
		outbox.workers = append(outbox.workers, newWorker(adapter, store, logger, teller))
	}
	return outbox
}

// Names returns the adapters' names in the order they were given.
func (outbox *Outbox[Payload]) Names() []string {
	names := make([]string, 0, len(outbox.workers))
	for _, worker := range outbox.workers {
		names = append(names, worker.adapter.Name())
	}
	return names
}

// Queue queues an item for every adapter. An adapter the item does not wait for skips it, and an id already queued is
// not queued twice: a retry waiting keeps its wait and its count of attempts.
func (outbox *Outbox[Payload]) Queue(id string) {
	for _, worker := range outbox.workers {
		worker.queue.add(waiting{id: id, attempt: 0, due: time.Time{}, firstFailed: time.Time{}})
	}
}

// Run delivers what the store holds pending, then what is queued, until the context ends. What is left stays pending in
// the store.
func (outbox *Outbox[Payload]) Run(ctx context.Context) {
	var running sync.WaitGroup
	for _, worker := range outbox.workers {
		for _, id := range outbox.store.Pending(worker.adapter.Name()) {
			worker.queue.add(waiting{id: id, attempt: 0, due: time.Time{}, firstFailed: time.Time{}})
		}
		running.Go(func() { worker.run(ctx) })
	}
	running.Wait()
}
