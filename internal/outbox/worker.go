package outbox

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/vrppaul/paranin/internal/alert"
)

// How long an adapter's deliveries fail before the owner is told: longer than a brief outage of the service behind
// it, which the retries ride out unseen. The owner is told at the first failed attempt past it, which the waits that
// double from FirstWait bring some 15 and a half minutes after the first failure.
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
	teller  Teller
	// refused and failing are what the owner is told of the adapter's deliveries, worked out once for its name
	refused alert.Alert
	failing alert.Alert
	// isFailingTold is whether the owner was told the deliveries are failing, so he is told when they stop
	isFailingTold bool
}

// newWorker is a worker of an adapter over the store, which has delivered nothing yet.
func newWorker[Payload any](adapter Adapter[Payload], store Store[Payload], logger *slog.Logger, teller Teller) *worker[Payload] {
	name := adapter.Name()
	return &worker[Payload]{
		adapter: adapter, queue: newQueue(), store: store, logger: logger, teller: teller,
		refused: alert.Alert{
			Key: refusedKeyPrefix + name, Summary: fmt.Sprintf(refusedSummaryFormat, name), Action: refusedAction, Fault: nil,
		},
		failing: alert.Alert{
			Key: failingKeyPrefix + name, Summary: fmt.Sprintf(failingSummaryFormat, name), Action: failingAction, Fault: nil,
		},
		isFailingTold: false,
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
		if ctx.Err() != nil {
			// The outbox is stopping: an item cut off stays pending, and no failing has ended.
			return
		}
		worker.endFailingWhereNoneFails(ctx)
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
	case ctx.Err() != nil:
		// The outbox is stopping: the item stays pending.
	default:
		worker.failed(ctx, item, err)
	}
}

// failed logs a failed attempt and queues the item again, unless the adapter refused it for good, which the owner is
// told.
func (worker *worker[Payload]) failed(ctx context.Context, item waiting, err error) {
	if _, isRefusal := errors.AsType[*Refusal](err); isRefusal {
		worker.logger.ErrorContext(ctx, "an adapter refused a delivery for good",
			slog.String(keyAdapter, worker.adapter.Name()), slog.String(keyID, item.id), slog.Any(keyError, err))
		refused := worker.refused
		refused.Fault = err
		worker.teller.Once(ctx, refused)
		worker.store.Refused(ctx, item.id, worker.adapter.Name())
		return
	}
	worker.retryLater(ctx, item, err)
	worker.noteFailure(ctx, err)
}

// noteFailure tells the owner, with the fault of the attempt that failed, where the earliest failure among the items
// queued is past the threshold.
func (worker *worker[Payload]) noteFailure(ctx context.Context, err error) {
	if time.Since(worker.queue.firstFailure()) <= failingThreshold {
		return
	}
	failing := worker.failing
	failing.Fault = err
	worker.teller.Fire(ctx, failing)
	worker.isFailingTold = true
}

// endFailingWhereNoneFails tells the owner the deliveries' failing has ended where he was told of it and no item that
// failed is queued any more, however the last one left: delivered, refused, or dropped by the store.
func (worker *worker[Payload]) endFailingWhereNoneFails(ctx context.Context) {
	if !worker.isFailingTold || !worker.queue.firstFailure().IsZero() {
		return
	}
	worker.isFailingTold = false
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

// retryLater queues the item again after the wait its error calls for, keeping when it first failed.
func (worker *worker[Payload]) retryLater(ctx context.Context, item waiting, err error) {
	now := time.Now()
	wait := waitAfter(item.attempt, err)
	item.due = now.Add(wait)
	item.firstFailed = earlierFailure(item.firstFailed, now)
	worker.queue.add(item)
	worker.logger.WarnContext(ctx, "an attempt to deliver failed",
		slog.String(keyAdapter, worker.adapter.Name()), slog.String(keyID, item.id), slog.Int(keyAttempt, item.attempt),
		slog.Duration(keyNextWait, wait), slog.Any(keyError, err))
}
