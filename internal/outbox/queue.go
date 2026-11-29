package outbox

import (
	"context"
	"slices"
	"sync"
	"time"
)

// waiting is an item to deliver, known by its id; the store owns the item. due is the earliest time of the next
// attempt, any past time for an item not yet tried.
type waiting struct {
	id      string
	attempt int
	due     time.Time
}

// queue holds the items one adapter has to deliver, the one due first at the head. One worker takes from it; any
// goroutine adds.
type queue struct {
	mutex   sync.Mutex
	waiting []waiting
	// wake tells the worker an item came while it waited; one token is enough, as it then looks at every item.
	wake chan struct{}
}

func newQueue() *queue {
	return &queue{mutex: sync.Mutex{}, waiting: nil, wake: make(chan struct{}, 1)}
}

// add queues an item after those due as early, unless its id is queued already.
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

// dueBeforeOrWith keeps items due together in the order they came.
func dueBeforeOrWith(queued, added waiting) int {
	if queued.due.After(added.due) {
		return 1
	}
	return -1
}

// next waits for the item due first, removes it and returns it; nil when the context ends first.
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

// takeDue removes and returns the head if it is due by now.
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

// sleep waits until the head is due, an item comes or the context ends; it returns false at the end.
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

// untilHead is the time until the head is due; false when the queue is empty.
func (queue *queue) untilHead() (time.Duration, bool) {
	queue.mutex.Lock()
	defer queue.mutex.Unlock()
	if len(queue.waiting) == 0 {
		return 0, false
	}
	return time.Until(queue.waiting[0].due), true
}
