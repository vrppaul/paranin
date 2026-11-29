package inbox

import (
	"context"
	"slices"
	"sync"
	"time"
)

// waiting is a letter an adapter has to deliver, by its id alone, since the file owns the letter and what waits for
// it: how many attempts have been made, and when the next may be, which is any moment past for a letter not yet tried.
type waiting struct {
	id      string
	attempt int
	due     time.Time
}

// queue holds the ids of the letters one adapter has still to deliver, the one due first at the head. One worker takes
// from it; any goroutine adds.
type queue struct {
	mutex   sync.Mutex
	waiting []waiting
	// wake tells the worker that a letter came while it waited; one token is enough, since it looks at them all
	wake chan struct{}
}

func newQueue() *queue {
	return &queue{mutex: sync.Mutex{}, waiting: nil, wake: make(chan struct{}, 1)}
}

// add queues a letter after those due as early, unless one of its id is queued already.
func (queue *queue) add(item waiting) {
	queue.mutex.Lock()
	defer queue.mutex.Unlock()
	if slices.ContainsFunc(queue.waiting, func(queued waiting) bool { return queued.id == item.id }) {
		return
	}
	place, _ := slices.BinarySearchFunc(queue.waiting, item, dueBeforeOrWith)
	queue.waiting = slices.Insert(queue.waiting, place, item)
	select {
	case queue.wake <- struct{}{}:
	default:
	}
}

// dueBeforeOrWith orders a queued letter before a letter added where it is due no later, so letters due together
// keep the order they came in.
func dueBeforeOrWith(queued, added waiting) int {
	if queued.due.After(added.due) {
		return 1
	}
	return -1
}

// next is the letter due first, taken out of the queue once it is due; nil where the context ends first.
func (queue *queue) next(ctx context.Context) *waiting {
	for {
		if item := queue.takeDue(time.Now()); item != nil {
			return item
		}
		if !queue.sleep(ctx) {
			return nil
		}
	}
}

// takeDue takes out the head, where it is due by a moment.
func (queue *queue) takeDue(now time.Time) *waiting {
	queue.mutex.Lock()
	defer queue.mutex.Unlock()
	if len(queue.waiting) == 0 || queue.waiting[0].due.After(now) {
		return nil
	}
	head := queue.waiting[0]
	queue.waiting = slices.Delete(queue.waiting, 0, 1)
	return &head
}

// sleep waits until the head is due, a letter comes or the context ends; false where it ended.
func (queue *queue) sleep(ctx context.Context) bool {
	var expiry <-chan time.Time
	if wait, isAny := queue.untilHead(); isAny {
		timer := time.NewTimer(wait)
		defer timer.Stop()
		expiry = timer.C
	}
	select {
	case <-ctx.Done():
		return false
	case <-queue.wake:
	case <-expiry:
	}
	return true
}

// untilHead is how long until the head is due, where there is one.
func (queue *queue) untilHead() (time.Duration, bool) {
	queue.mutex.Lock()
	defer queue.mutex.Unlock()
	if len(queue.waiting) == 0 {
		return 0, false
	}
	return time.Until(queue.waiting[0].due), true
}
