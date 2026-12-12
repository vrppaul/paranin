package outbox

import (
	"context"
	"slices"
	"sync"
	"time"
)

// waiting is an item to deliver, known by its id; the store owns the item. due is the earliest time of the next
// attempt, any past time for an item not yet tried; firstFailed is when its first attempt failed, zero for an item
// that has not failed.
type waiting struct {
	id          string
	attempt     int
	due         time.Time
	firstFailed time.Time
}

// queue holds the items one adapter has to deliver, the one due first at the head. One worker takes from it; any
// goroutine adds. An id is queued once: queued again, it keeps the later due time and the higher attempt of the two.
// An id queued while the worker attempts it waits here, as the worker takes nothing else until the attempt ends, and
// the retry a failure then queues joins it; so a retry keeps its wait whatever is queued in between.
type queue struct {
	mutex   sync.Mutex
	waiting []waiting
	// wake tells the worker an item came while it waited; one token is enough, as it then looks at every item.
	wake chan struct{}
}

func newQueue() *queue {
	return &queue{mutex: sync.Mutex{}, waiting: nil, wake: make(chan struct{}, 1)}
}

// add queues an item after those due as early; an id queued already keeps the later due time and the higher attempt
// of the two.
func (queue *queue) add(item waiting) {
	queue.mutex.Lock()
	defer queue.mutex.Unlock()
	if place := slices.IndexFunc(queue.waiting, func(queued waiting) bool { return queued.id == item.id }); place >= 0 {
		item = laterOf(queue.waiting[place], item)
		queue.waiting = slices.Delete(queue.waiting, place, place+1)
	}
	place, _ := slices.BinarySearchFunc(queue.waiting, item, dueBeforeOrWith)
	queue.waiting = slices.Insert(queue.waiting, place, item)
	select {
	case queue.wake <- struct{}{}:
	default:
	}
}

// laterOf is one item queued twice: the later of its due times, the higher of its attempts, and its first failure.
func laterOf(queued, added waiting) waiting {
	if added.due.After(queued.due) {
		queued.due = added.due
	}
	queued.attempt = max(queued.attempt, added.attempt)
	queued.firstFailed = earlierFailure(queued.firstFailed, added.firstFailed)
	return queued
}

// earlierFailure is the earlier of two failures, either zero where the item has not failed.
func earlierFailure(first, second time.Time) time.Time {
	if first.IsZero() || (!second.IsZero() && second.Before(first)) {
		return second
	}
	return first
}

// firstFailure is the earliest first failure among the items queued, zero where none has failed.
func (queue *queue) firstFailure() time.Time {
	queue.mutex.Lock()
	defer queue.mutex.Unlock()
	earliest := time.Time{}
	for _, item := range queue.waiting {
		earliest = earlierFailure(earliest, item.firstFailed)
	}
	return earliest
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
