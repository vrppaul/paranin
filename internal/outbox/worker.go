package outbox

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/vrppaul/paranin/internal/alert"
)

// How long an adapter's attempts fail before the owner is told: longer than a brief outage of the service behind it,
// which the retries ride out unseen
const failingThreshold = 10 * time.Minute

// The keys the owner is told an adapter's deliveries by, each followed by the adapter's name: one refused for good,
// and all of them failing for long
const (
	refusedKeyPrefix = "delivery-refused:"
	failingKeyPrefix = "deliveries-failing:"
)

// What the owner is told of an adapter's deliveries, each written with the adapter's name
const (
	refusedSummaryFormat = "The adapter %s refused a delivery for good."
	refusedAction        = "The error line beside it gives the adapter's answer."
	failingSummaryFormat = "Deliveries by the adapter %s keep failing."
	failingAction        = "The warnings of its failed attempts give the adapter's errors."
)

// worker delivers what waits for one adapter. Its own goroutine alone attempts, so what it keeps of the attempts needs
// no lock.
type worker[Payload any] struct {
	adapter Adapter[Payload]
	queue   *queue
	store   Store[Payload]
	logger  *slog.Logger
	teller  alert.Teller
	// refused and failing are what the owner is told of the adapter's deliveries, worked out once for its name
	refused alert.Alert
	failing alert.Alert
	// failingSince is the first failed attempt since the last that ended an item, delivered or refused; zero while none
	// has failed since
	failingSince time.Time
}

// newWorker is a worker of an adapter over the store, which has delivered nothing yet.
func newWorker[Payload any](adapter Adapter[Payload], store Store[Payload], logger *slog.Logger, teller alert.Teller) *worker[Payload] {
	name := adapter.Name()
	return &worker[Payload]{
		adapter: adapter, queue: newQueue(), store: store, logger: logger, teller: teller,
		refused:      alert.Alert{Key: refusedKeyPrefix + name, Summary: fmt.Sprintf(refusedSummaryFormat, name), Action: refusedAction},
		failing:      alert.Alert{Key: failingKeyPrefix + name, Summary: fmt.Sprintf(failingSummaryFormat, name), Action: failingAction},
		failingSince: time.Time{},
	}
}

// run delivers until the context ends. What it leaves stays pending in the store for the next start.
func (worker *worker[Payload]) run(ctx context.Context) {
	for {
		item := worker.queue.next(ctx)
		if item == nil {
			return
		}
		worker.attempt(ctx, *item)
	}
}

// attempt makes one attempt at an item, unless the store does not hold it pending for this adapter.
func (worker *worker[Payload]) attempt(ctx context.Context, item waiting) {
	item.attempt++
	payload, isPending := worker.store.Find(ctx, item.id, worker.adapter.Name())
	if !isPending {
		return
	}
	err := worker.adapter.Deliver(ctx, payload)
	switch {
	case err == nil:
		worker.markDelivered(ctx, item)
		worker.endFailing(ctx)
	case ctx.Err() != nil:
		// The outbox is stopping: the item stays pending.
	default:
		worker.failed(ctx, item, err)
	}
}

// failed logs a failed attempt and queues the item again, unless the adapter refused it for good, which the owner is
// told; a refusal is the adapter's answer, so it ends a stretch of failing attempts as a delivery does.
func (worker *worker[Payload]) failed(ctx context.Context, item waiting, err error) {
	if _, isRefusal := errors.AsType[*Refusal](err); isRefusal {
		worker.logger.ErrorContext(ctx, "an adapter refused a delivery for good",
			slog.String(keyAdapter, worker.adapter.Name()), slog.String(keyID, item.id), slog.Any(keyError, err))
		worker.teller.Once(ctx, worker.refused)
		worker.store.Refused(ctx, item.id, worker.adapter.Name())
		worker.endFailing(ctx)
		return
	}
	worker.retryLater(ctx, item, err)
	worker.keepFailing(ctx)
}

// keepFailing marks a failed attempt, and tells the owner once the attempts have failed for longer than the threshold.
func (worker *worker[Payload]) keepFailing(ctx context.Context) {
	if worker.failingSince.IsZero() {
		worker.failingSince = time.Now()
	}
	if time.Since(worker.failingSince) > failingThreshold {
		worker.teller.Fire(ctx, worker.failing)
	}
}

// endFailing ends a stretch of failing attempts, where there is one, and tells the owner it has ended.
func (worker *worker[Payload]) endFailing(ctx context.Context) {
	if worker.failingSince.IsZero() {
		return
	}
	worker.failingSince = time.Time{}
	worker.teller.Resolve(ctx, worker.failing.Key)
}

// markDelivered records the delivery in the store.
//
// Delivery is at least once: a crash between the attempt and this record sends the item again at the next start.
func (worker *worker[Payload]) markDelivered(ctx context.Context, item waiting) {
	if err := worker.store.Delivered(ctx, item.id, worker.adapter.Name()); err != nil {
		worker.logger.ErrorContext(ctx, "a delivery was made but not marked so",
			slog.String(keyAdapter, worker.adapter.Name()), slog.String(keyID, item.id), slog.Any(keyError, err))
		return
	}
	worker.logger.InfoContext(ctx, "a delivery was made",
		slog.String(keyAdapter, worker.adapter.Name()), slog.String(keyID, item.id), slog.Int(keyAttempt, item.attempt))
}

// retryLater queues the item again after the wait its error calls for.
func (worker *worker[Payload]) retryLater(ctx context.Context, item waiting, err error) {
	wait := waitAfter(item.attempt, err)
	item.due = time.Now().Add(wait)
	worker.queue.add(item)
	worker.logger.WarnContext(ctx, "an attempt to deliver failed",
		slog.String(keyAdapter, worker.adapter.Name()), slog.String(keyID, item.id), slog.Int(keyAttempt, item.attempt),
		slog.Duration(keyNextWait, wait), slog.Any(keyError, err))
}
