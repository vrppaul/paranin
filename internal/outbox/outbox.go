// Package outbox delivers what leaves the process: for each adapter a worker takes the ids of what waits for it from a
// queue by due time, makes an attempt, and either marks the item delivered in the caller's store or queues it again
// after a wait that grows to a ceiling, or the wait the attempt itself asks for; an attempt refused for good is logged
// once and left. It keeps no file and reaches no network: what is pending, and how an attempt is made, are the
// caller's, as a letter's file and Telegram are the inbox's.
package outbox

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// What the log lines call each value they carry
const (
	keyAdapter  = "adapter"
	keyID       = "id"
	keyAttempt  = "attempt"
	keyNextWait = "next_wait"
	keyError    = "error"
)

// Adapter is one way to deliver a payload: a name the store keeps what is pending by, and one attempt to deliver. The
// outbox retries a failed attempt; an adapter never does.
type Adapter[Payload any] interface {
	// Name is what the store's pending names the adapter by; it never changes
	Name() string
	// Deliver makes one attempt, bounded by the context, and is nil where the payload is delivered
	Deliver(ctx context.Context, payload Payload) error
}

// Store is what the caller owns: which items wait for an adapter, each item by its id. The outbox keeps only the ids
// it is to attempt.
type Store[Payload any] interface {
	// Pending are the ids of the items an adapter has still to deliver, as a start finds them
	Pending(adapter string) []string
	// Find is the payload of an item an adapter has still to deliver, asked before each attempt; false where the item
	// is gone, delivered or none
	Find(id, adapter string) (Payload, bool)
	// Delivered takes an adapter out of what waits for an item
	Delivered(ctx context.Context, id, adapter string) error
	// Refused says that an adapter refused an item for good, which the store settles: keeps it pending for the next
	// start, or forgets it
	Refused(ctx context.Context, id, adapter string)
}

// Outbox has each adapter deliver what its store holds pending, one worker per adapter, in the order they were handed.
type Outbox[Payload any] struct {
	store   Store[Payload]
	workers []*worker[Payload]
}

// New is an outbox of adapters over a store. It delivers nothing until Run.
func New[Payload any](store Store[Payload], logger *slog.Logger, adapters ...Adapter[Payload]) *Outbox[Payload] {
	outbox := &Outbox[Payload]{store: store, workers: make([]*worker[Payload], 0, len(adapters))}
	for _, adapter := range adapters {
		outbox.workers = append(outbox.workers, &worker[Payload]{adapter: adapter, queue: newQueue(), store: store, logger: logger})
	}
	return outbox
}

// Names are the adapters' names in the order they were handed, which what is kept for delivery waits for.
func (outbox *Outbox[Payload]) Names() []string {
	names := make([]string, 0, len(outbox.workers))
	for _, worker := range outbox.workers {
		names = append(names, worker.adapter.Name())
	}
	return names
}

// Queue queues an item for every adapter. An adapter the item does not wait for passes it by when its turn comes, and a
// queue takes an item once while it waits there, whoever hands it.
func (outbox *Outbox[Payload]) Queue(id string) {
	for _, worker := range outbox.workers {
		worker.queue.add(waiting{id: id, attempt: 0, due: time.Time{}})
	}
}

// Run delivers until the context ends: first what the store holds pending for each adapter, then what is queued. An
// attempt in hand when the context ends is bounded by it, and what is left stays pending in the store.
func (outbox *Outbox[Payload]) Run(ctx context.Context) {
	var running sync.WaitGroup
	for _, worker := range outbox.workers {
		for _, id := range outbox.store.Pending(worker.adapter.Name()) {
			worker.queue.add(waiting{id: id, attempt: 0, due: time.Time{}})
		}
		running.Go(func() { worker.run(ctx) })
	}
	running.Wait()
}
