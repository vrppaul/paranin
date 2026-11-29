package outbox

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// worker delivers what waits for one adapter: it takes each id from its queue, makes an attempt, and either marks the
// item delivered in the store or queues it again after a wait.
type worker[Payload any] struct {
	adapter Adapter[Payload]
	queue   *queue
	store   Store[Payload]
	logger  *slog.Logger
}

// run delivers until the context ends. An attempt in hand is bounded by the context, and an item it leaves, like each
// still queued, stays pending in the store for the next start.
func (worker *worker[Payload]) run(ctx context.Context) {
	for {
		item := worker.queue.next(ctx)
		if item == nil {
			return
		}
		worker.attempt(ctx, *item)
	}
}

// attempt makes one attempt at an item, unless the store does not wait for this adapter to deliver it.
func (worker *worker[Payload]) attempt(ctx context.Context, item waiting) {
	item.attempt++
	payload, isPending := worker.store.Find(item.id, worker.adapter.Name())
	if !isPending {
		return
	}
	err := worker.adapter.Deliver(ctx, payload)
	switch {
	case err == nil:
		worker.markDelivered(ctx, item)
	case ctx.Err() != nil:
		// the outbox stops: the item stays pending
	default:
		worker.failed(ctx, item, err)
	}
}

// failed says why an attempt failed, and queues the item again unless the adapter refuses it for good.
func (worker *worker[Payload]) failed(ctx context.Context, item waiting, err error) {
	if _, isRefusal := errors.AsType[*Refusal](err); isRefusal {
		worker.logger.ErrorContext(ctx, "an adapter refused a delivery for good",
			slog.String(keyAdapter, worker.adapter.Name()), slog.String(keyID, item.id), slog.Any(keyError, err))
		worker.store.Refused(ctx, item.id, worker.adapter.Name())
		return
	}
	worker.retryLater(ctx, item, err)
}

// markDelivered takes the adapter out of what waits for the item in the store.
//
// Delivery is at least once: a crash between an attempt that took the item and this mark sends it again after the
// start.
func (worker *worker[Payload]) markDelivered(ctx context.Context, item waiting) {
	if err := worker.store.Delivered(ctx, item.id, worker.adapter.Name()); err != nil {
		worker.logger.ErrorContext(ctx, "a delivery was made but not marked so",
			slog.String(keyAdapter, worker.adapter.Name()), slog.String(keyID, item.id), slog.Any(keyError, err))
		return
	}
	worker.logger.InfoContext(ctx, "a delivery was made",
		slog.String(keyAdapter, worker.adapter.Name()), slog.String(keyID, item.id), slog.Int(keyAttempt, item.attempt))
}

// retryLater queues an item again after the wait its failed attempt calls for.
func (worker *worker[Payload]) retryLater(ctx context.Context, item waiting, err error) {
	wait := waitAfter(item.attempt, err)
	item.due = time.Now().Add(wait)
	worker.queue.add(item)
	worker.logger.WarnContext(ctx, "an attempt to deliver failed",
		slog.String(keyAdapter, worker.adapter.Name()), slog.String(keyID, item.id), slog.Int(keyAttempt, item.attempt),
		slog.Duration(keyNextWait, wait), slog.Any(keyError, err))
}
