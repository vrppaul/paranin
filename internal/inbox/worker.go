package inbox

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"
)

// worker delivers the letters of one adapter: it takes each from its queue, makes an attempt, and either marks the
// letter delivered in the file or queues it again after a wait.
type worker struct {
	adapter Adapter
	queue   *queue
	store   *store
	logger  *slog.Logger
}

// run delivers until the context ends. An attempt in hand is bounded by the context, and a letter it leaves, like each
// still queued, stays pending in the file for the next start.
func (worker *worker) run(ctx context.Context) {
	for {
		item := worker.queue.next(ctx)
		if item == nil {
			return
		}
		worker.attempt(ctx, *item)
	}
}

// attempt makes one attempt at a letter, unless the store has dropped it or does not wait for this adapter to deliver
// it, as where a prune dropped it.
func (worker *worker) attempt(ctx context.Context, item waiting) {
	item.attempt++
	kept := worker.store.find(item.id)
	if !slices.Contains(kept.Pending, worker.adapter.Name()) {
		return
	}
	err := worker.adapter.Deliver(ctx, kept.Letter)
	switch {
	case err == nil:
		worker.markDelivered(ctx, item)
	case ctx.Err() != nil:
		// the inbox stops: the letter stays pending
	default:
		worker.failed(ctx, item, err)
	}
}

// failed says why an attempt failed, and queues the letter again unless the adapter refuses it for good.
func (worker *worker) failed(ctx context.Context, item waiting, err error) {
	if _, isRefusal := errors.AsType[*Refusal](err); isRefusal {
		worker.logger.ErrorContext(ctx, "an adapter refused a letter for good; it stays pending until the next start",
			slog.String(keyAdapter, worker.adapter.Name()), slog.String(keyID, item.id), slog.Any(keyError, err))
		return
	}
	worker.retryLater(ctx, item, err)
}

// markDelivered takes the adapter's name out of the letter's pending in the file.
//
// Delivery is at least once: a crash between an attempt that took the letter and this mark sends it again after the
// start.
func (worker *worker) markDelivered(ctx context.Context, item waiting) {
	if err := worker.store.markDelivered(ctx, item.id, worker.adapter.Name()); err != nil {
		worker.logger.ErrorContext(ctx, "a letter was delivered but not marked so",
			slog.String(keyAdapter, worker.adapter.Name()), slog.String(keyID, item.id), slog.Any(keyError, err))
		return
	}
	worker.logger.InfoContext(ctx, "a letter was delivered",
		slog.String(keyAdapter, worker.adapter.Name()), slog.String(keyID, item.id), slog.Int(keyAttempt, item.attempt))
}

// retryLater queues a letter again after the wait its failed attempt calls for.
func (worker *worker) retryLater(ctx context.Context, item waiting, err error) {
	wait := waitAfter(item.attempt, err)
	item.due = time.Now().Add(wait)
	worker.queue.add(item)
	worker.logger.WarnContext(ctx, "an attempt to deliver a letter failed",
		slog.String(keyAdapter, worker.adapter.Name()), slog.String(keyID, item.id), slog.Int(keyAttempt, item.attempt),
		slog.Duration(keyNextWait, wait), slog.Any(keyError, err))
}
