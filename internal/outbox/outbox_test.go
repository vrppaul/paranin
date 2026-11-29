package outbox

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// The adapters a test runs an outbox with, and the item it hands them
const (
	firstAdapter  = "first"
	secondAdapter = "second"
	someItem      = "item"
)

// How long an adapter asks to wait, and how long a test lets an item go unattempted: past the longest wait
const (
	askedWait      = 5 * time.Minute
	pastTheCeiling = 2 * WaitCeiling
)

// The waits the tests expect between the attempts at an item an adapter keeps failing: they double from the first to
// the ceiling, and stay there
func expectedWaits() []time.Duration {
	return []time.Duration{
		FirstWait, 2 * FirstWait, 4 * FirstWait, 8 * FirstWait, 16 * FirstWait, 32 * FirstWait, 64 * FirstWait, WaitCeiling,
		WaitCeiling, WaitCeiling,
	}
}

// memoryStore is a store of items that keeps what waits for each adapter in memory.
type memoryStore struct {
	mutex sync.Mutex
	// waiting are the adapters each item, by id, still waits for
	waiting map[string][]string
	// refused are the ids the outbox told the store were refused for good
	refused []string
}

func storeOf(waits map[string][]string) *memoryStore {
	return &memoryStore{mutex: sync.Mutex{}, waiting: waits, refused: nil}
}

func (store *memoryStore) Pending(adapter string) []string {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	ids := []string{}
	for id, adapters := range store.waiting {
		if slices.Contains(adapters, adapter) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

func (store *memoryStore) Find(id, adapter string) (string, bool) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	return id, slices.Contains(store.waiting[id], adapter)
}

func (store *memoryStore) Delivered(_ context.Context, id, adapter string) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	store.waiting[id] = slices.DeleteFunc(store.waiting[id], func(name string) bool { return name == adapter })
	return nil
}

// Refused keeps the id the outbox says an adapter refused for good, leaving the item pending as a file would.
func (store *memoryStore) Refused(_ context.Context, id, _ string) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	store.refused = append(store.refused, id)
}

// drop forgets an item, as a store that has lost it does.
func (store *memoryStore) drop(id string) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	delete(store.waiting, id)
}

// waitingFor are the adapters an item still waits for.
func (store *memoryStore) waitingFor(id string) []string {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	return slices.Clone(store.waiting[id])
}

// recordingAdapter is an adapter that answers each attempt as the test says and keeps when each was made.
type recordingAdapter struct {
	adapterName string
	// answer is the outcome of the attempt of a number, from one
	answer   func(attempt int) error
	mutex    sync.Mutex
	attempts []time.Time
}

func adapterOf(name string, answer func(attempt int) error) *recordingAdapter {
	return &recordingAdapter{adapterName: name, answer: answer, mutex: sync.Mutex{}, attempts: nil}
}

func (adapter *recordingAdapter) Name() string {
	return adapter.adapterName
}

func (adapter *recordingAdapter) Deliver(context.Context, string) error {
	adapter.mutex.Lock()
	defer adapter.mutex.Unlock()
	adapter.attempts = append(adapter.attempts, time.Now())
	return adapter.answer(len(adapter.attempts))
}

// attemptTimes are the moments of the attempts made so far.
func (adapter *recordingAdapter) attemptTimes() []time.Time {
	adapter.mutex.Lock()
	defer adapter.mutex.Unlock()
	return slices.Clone(adapter.attempts)
}

// succeeds is the answer of an adapter that takes everything.
func succeeds(int) error {
	return nil
}

// startRun runs an outbox until the context ends, and hands back the channel its end is told on.
func startRun(ctx context.Context, outbox *Outbox[string]) <-chan struct{} {
	ended := make(chan struct{})
	go runThenSignal(ctx, outbox, ended)
	return ended
}

// runThenSignal runs an outbox until the context ends, then closes a channel.
func runThenSignal(ctx context.Context, outbox *Outbox[string], ended chan<- struct{}) {
	outbox.Run(ctx)
	close(ended)
}

// Each adapter delivers the items the store holds pending for it, as a start finds them, and by no other: the item's
// name leaves what waits for it.
func TestAStartDeliversWhatTheStoreHoldsPendingForEachAdapter(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		first, second := adapterOf(firstAdapter, succeeds), adapterOf(secondAdapter, succeeds)
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(store, slog.New(slog.DiscardHandler), first, second))
		synctest.Wait()
		stop()
		<-ended
		if got, want := len(first.attemptTimes())+len(second.attemptTimes()), 1; got != want || len(store.waitingFor(someItem)) != 0 {
			test.Errorf("the adapters attempted %d times leaving %q waiting, want once and nothing", got, store.waitingFor(someItem))
		}
	})
}

// An item queued while the outbox runs is delivered by each adapter it waits for, and by no other.
func TestAQueuedItemGoesToTheAdaptersTheStoreHoldsPending(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter, "unknown"}})
		first, second := adapterOf(firstAdapter, succeeds), adapterOf(secondAdapter, succeeds)
		outbox := New(store, slog.New(slog.DiscardHandler), first, second)
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, outbox)
		outbox.Queue(someItem)
		synctest.Wait()
		stop()
		<-ended
		if got := len(first.attemptTimes()); got != 1 || len(second.attemptTimes()) != 0 || !slices.Equal(store.waitingFor(someItem), []string{"unknown"}) {
			test.Errorf("the adapters attempted %d and %d times leaving %q, want once, never and the unknown adapter",
				got, len(second.attemptTimes()), store.waitingFor(someItem))
		}
	})
}

// An item an adapter fails is tried again after a wait that doubles to a ceiling, and stays pending; nothing is lost
// while the outbox runs, however long the adapter stays down.
func TestAFailedAttemptWaitsLongerEachTimeUpToACeiling(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		failing := adapterOf(firstAdapter, func(attempt int) error { return fmt.Errorf("fails attempt %d", attempt) })
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(store, slog.New(slog.DiscardHandler), failing))
		waits := expectedWaits()
		time.Sleep(time.Duration(len(waits)) * WaitCeiling)
		stop()
		<-ended
		gaps := []time.Duration{}
		attempts := failing.attemptTimes()
		for place := 1; place < len(attempts) && place <= len(waits); place++ {
			gaps = append(gaps, attempts[place].Sub(attempts[place-1]))
		}
		if !slices.Equal(gaps, waits) || !slices.Equal(store.waitingFor(someItem), []string{firstAdapter}) {
			test.Errorf("the waits between attempts were %v leaving %q, want %v and the item pending", gaps, store.waitingFor(someItem), waits)
		}
	})
}

// An adapter that says how long to wait is waited for that long, in place of the wait that doubles.
func TestAnAdapterSaysHowLongToWait(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		asking := adapterOf(firstAdapter, askingOnce)
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(store, slog.New(slog.DiscardHandler), asking))
		time.Sleep(askedWait)
		stop()
		<-ended
		if attempts := asking.attemptTimes(); len(attempts) != 2 || attempts[1].Sub(attempts[0]) != askedWait {
			test.Errorf("the attempts were at %v, want two, %v apart", attempts, askedWait)
		}
	})
}

// askingOnce is the answer of an adapter that asks to be tried again in five minutes, and takes the item then.
func askingOnce(attempt int) error {
	if attempt > 1 {
		return nil
	}
	return &RetryAfter{After: askedWait, Err: errors.New("the adapter is busy")}
}

// A refusal no retry changes is attempted once, and the store is told of it, which settles the item's fate.
func TestARefusedItemIsAttemptedOnceAndTheStoreTold(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		refusing := adapterOf(firstAdapter, func(int) error { return &Refusal{Err: errors.New("the adapter is set up wrong")} })
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(store, slog.New(slog.DiscardHandler), refusing))
		time.Sleep(pastTheCeiling)
		stop()
		<-ended
		if attempts := len(refusing.attemptTimes()); attempts != 1 || !slices.Equal(store.refused, []string{someItem}) {
			test.Errorf("a refused item was attempted %d times and the store told of %q, want once and of %q", attempts, store.refused, someItem)
		}
	})
}

// An item the store has dropped while its adapter keeps failing it is never attempted again.
func TestADroppedItemIsNeverAttemptedAgain(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		failing := adapterOf(firstAdapter, func(attempt int) error { return fmt.Errorf("fails attempt %d", attempt) })
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(store, slog.New(slog.DiscardHandler), failing))
		time.Sleep(time.Minute)
		store.drop(someItem)
		attemptsBefore := len(failing.attemptTimes())
		time.Sleep(pastTheCeiling)
		stop()
		<-ended
		if attemptsAfter := len(failing.attemptTimes()); attemptsAfter-attemptsBefore > 1 {
			test.Errorf("a dropped item was attempted %d more times, want at most the attempt in hand", attemptsAfter-attemptsBefore)
		}
	})
}

// An attempt in hand when the outbox stops is bounded by its context, and the item stays pending.
func TestAnItemStaysPendingWhenTheOutboxStops(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		blocked := blockedAdapter{}
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(store, slog.New(slog.DiscardHandler), blocked))
		synctest.Wait()
		stop()
		<-ended
		if !slices.Equal(store.waitingFor(someItem), []string{firstAdapter}) {
			test.Errorf("after the stop %q waits, want the item pending for %q", store.waitingFor(someItem), firstAdapter)
		}
	})
}

// blockedAdapter is an adapter whose attempt lasts until its context ends.
type blockedAdapter struct{}

func (blockedAdapter) Name() string {
	return firstAdapter
}

func (blockedAdapter) Deliver(ctx context.Context, _ string) error {
	<-ctx.Done()
	return ctx.Err()
}
