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

	"github.com/vrppaul/paranin/internal/fixtures"
)

// The adapter names and the item id the tests use.
const (
	firstAdapter  = "first"
	secondAdapter = "second"
	someItem      = "item"
	otherItem     = "other item"
)

// askedWait is the wait an adapter asks for; pastTheCeiling is how long a test waits to show that nothing more is
// attempted, longer than the longest wait.
const (
	askedWait      = 5 * time.Minute
	pastTheCeiling = 2 * WaitCeiling
)

// expectedWaits are the waits between attempts at an item an adapter keeps failing: they double to the ceiling and
// stay there.
func expectedWaits() []time.Duration {
	return []time.Duration{
		FirstWait, 2 * FirstWait, 4 * FirstWait, 8 * FirstWait, 16 * FirstWait, 32 * FirstWait, 64 * FirstWait, WaitCeiling,
		WaitCeiling, WaitCeiling,
	}
}

// memoryStore is a Store that keeps in memory what waits for each adapter.
type memoryStore struct {
	mutex sync.Mutex
	// waiting maps an item id to the adapters it still waits for.
	waiting map[string][]string
	// refused holds the ids the outbox reported as refused for good.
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

func (store *memoryStore) Find(_ context.Context, id, adapter string) (string, bool) {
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

// Refused records the id and leaves the item pending, as a file store would.
func (store *memoryStore) Refused(_ context.Context, id, _ string) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	store.refused = append(store.refused, id)
}

// put has an item wait for the adapters, as a store that took it would.
func (store *memoryStore) put(id string, adapters ...string) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	store.waiting[id] = adapters
}

// drop forgets an item, as a store that lost it would.
func (store *memoryStore) drop(id string) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	delete(store.waiting, id)
}

// waitingFor returns the adapters an item still waits for.
func (store *memoryStore) waitingFor(id string) []string {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	return slices.Clone(store.waiting[id])
}

// recordingAdapter answers each attempt as the test says and records when each was made.
type recordingAdapter struct {
	adapterName string
	// answer returns the outcome of the numbered attempt, counted from 1.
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

// attemptTimes returns the times of the attempts so far.
func (adapter *recordingAdapter) attemptTimes() []time.Time {
	adapter.mutex.Lock()
	defer adapter.mutex.Unlock()
	return slices.Clone(adapter.attempts)
}

// succeeds is the answer of an adapter that accepts everything.
func succeeds(int) error {
	return nil
}

// startRun runs the outbox until the context ends, and returns a channel closed when it has stopped.
func startRun(ctx context.Context, outbox *Outbox[string]) <-chan struct{} {
	ended := make(chan struct{})
	go runThenSignal(ctx, outbox, ended)
	return ended
}

// runThenSignal runs the outbox until the context ends, then closes the channel.
func runThenSignal(ctx context.Context, outbox *Outbox[string], ended chan<- struct{}) {
	outbox.Run(ctx)
	close(ended)
}

// Each adapter delivers the items the store holds pending for it, and no other adapter does.
func TestAStartDeliversWhatTheStoreHoldsPendingForEachAdapter(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		first, second := adapterOf(firstAdapter, succeeds), adapterOf(secondAdapter, succeeds)
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(store, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), first, second))
		synctest.Wait()
		stop()
		<-ended
		if got, want := len(first.attemptTimes())+len(second.attemptTimes()), 1; got != want || len(store.waitingFor(someItem)) != 0 {
			test.Errorf("the adapters attempted %d times leaving %q waiting, want once and nothing", got, store.waitingFor(someItem))
		}
	})
}

// An item queued while the outbox runs goes to each adapter it waits for, and to no other.
func TestAQueuedItemGoesToTheAdaptersTheStoreHoldsPending(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter, "unknown"}})
		first, second := adapterOf(firstAdapter, succeeds), adapterOf(secondAdapter, succeeds)
		outbox := New(store, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), first, second)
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

// An adapter stuck in an attempt delays no other adapter's delivery of the same item.
func TestOneAdaptersStuckAttemptDelaysNoOther(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter, secondAdapter}})
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(store, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), blockedAdapter{}, adapterOf(secondAdapter, succeeds)))
		synctest.Wait()
		stillWaiting := store.waitingFor(someItem)
		stop()
		<-ended
		if !slices.Equal(stillWaiting, []string{firstAdapter}) {
			test.Errorf("while the first adapter was stuck the item waited for %q, want only %q", stillWaiting, firstAdapter)
		}
	})
}

// A failed item is tried again after a wait that doubles to a ceiling, however long the adapter stays down.
func TestAFailedAttemptWaitsLongerEachTimeUpToACeiling(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		failing := adapterOf(firstAdapter, func(attempt int) error { return fmt.Errorf("fails attempt %d", attempt) })
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(store, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), failing))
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

// attemptLasts is how long a slow adapter takes over each attempt.
const attemptLasts = time.Second

// failsSlowly is the answer of an adapter that takes a while over each attempt, then fails it.
func failsSlowly(attempt int) error {
	time.Sleep(attemptLasts)
	return fmt.Errorf("fails attempt %d", attempt)
}

// An item queued again while an attempt at it is under way, an attempt that then fails, is tried again only after the
// wait the failure calls for, and the wait after the next failure doubles: queueing it never cuts a retry's wait short
// nor counts its attempts from the start again.
func TestAnItemQueuedDuringAFailingAttemptWaitsItsBackoff(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		failing := adapterOf(firstAdapter, failsSlowly)
		outbox := New(store, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), failing)
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, outbox)
		time.Sleep(attemptLasts / 2)
		outbox.Queue(someItem)
		// and again while the retry waits
		time.Sleep(FirstWait / 2)
		outbox.Queue(someItem)
		time.Sleep(3*FirstWait + 2*attemptLasts)
		stop()
		<-ended
		gaps := []time.Duration{}
		attempts := failing.attemptTimes()
		for place := 1; place < len(attempts); place++ {
			gaps = append(gaps, attempts[place].Sub(attempts[place-1]))
		}
		if want := []time.Duration{attemptLasts + FirstWait, attemptLasts + 2*FirstWait}; !slices.Equal(gaps, want) {
			test.Errorf("the gaps between attempts were %v, want %v: each attempt's length and the wait after it", gaps, want)
		}
	})
}

// An adapter that asks for a wait gets it, in place of the doubling wait.
func TestAnAdapterSaysHowLongToWait(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		asking := adapterOf(firstAdapter, askingOnce)
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(store, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), asking))
		time.Sleep(askedWait)
		stop()
		<-ended
		if attempts := asking.attemptTimes(); len(attempts) != 2 || attempts[1].Sub(attempts[0]) != askedWait {
			test.Errorf("the attempts were at %v, want two, %v apart", attempts, askedWait)
		}
	})
}

// askingOnce is the answer of an adapter that asks for five minutes, then accepts the item.
func askingOnce(attempt int) error {
	if attempt > 1 {
		return nil
	}
	return &RetryAfter{After: askedWait, Err: errors.New("the adapter is busy")}
}

// An item refused for good is attempted once, the store is told, and the owner told once by the adapter's key.
func TestARefusedItemIsAttemptedOnceAndTheStoreTold(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		refusing := adapterOf(firstAdapter, refuses)
		teller := fixtures.NewRecordedTeller()
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(store, slog.New(slog.DiscardHandler), teller, refusing))
		time.Sleep(pastTheCeiling)
		stop()
		<-ended
		told := []fixtures.Telling{{Way: fixtures.ToldOnce, Key: refusedKey}}
		if attempts := len(refusing.attemptTimes()); attempts != 1 || !slices.Equal(store.refused, []string{someItem}) ||
			!slices.Equal(teller.Tellings(), told) {
			test.Errorf("a refused item was attempted %d times, the store told of %q and the owner %+v; want once, %q and %+v",
				attempts, store.refused, teller.Tellings(), someItem, told)
		}
	})
}

// refuses is the answer of an adapter that refuses every item for good.
func refuses(int) error {
	return &Refusal{Err: errors.New("the adapter is set up wrong")}
}

// The keys the first adapter's deliveries are told by: refused for good, and failing for long
const (
	refusedKey = "delivery-refused:" + firstAdapter
	failingKey = "deliveries-failing:" + firstAdapter
)

// How many attempts at an item fail within the threshold of failing for long: by the waits that double from 30
// seconds, the fifth comes 7 and a half minutes after the first, the sixth 15 and a half, past it
const failedWithinTheThreshold = 5

// failsPastTheThreshold is the answer of an adapter whose attempts fail past the threshold of failing for long, then
// deliver.
func failsPastTheThreshold(attempt int) error {
	if attempt > failedWithinTheThreshold+1 {
		return nil
	}
	return fmt.Errorf("fails attempt %d", attempt)
}

// failsWithinTheThreshold is the answer of an adapter whose attempts fail no longer than the threshold of failing for
// long, then deliver.
func failsWithinTheThreshold(attempt int) error {
	if attempt > failedWithinTheThreshold {
		return nil
	}
	return fmt.Errorf("fails attempt %d", attempt)
}

// failsPastTheThresholdThenRefuses is the answer of an adapter whose attempts fail past the threshold of failing for
// long, then refuse the item for good.
func failsPastTheThresholdThenRefuses(attempt int) error {
	if attempt > failedWithinTheThreshold+1 {
		return refuses(attempt)
	}
	return fmt.Errorf("fails attempt %d", attempt)
}

// An adapter's deliveries failing for longer than the threshold fire a problem by the adapter's key, and the attempt
// that leaves no failed item queued, a delivery or a refusal, resolves it; failing for less tells nothing.
func TestDeliveriesFailingForLongFireUntilNoItemFails(test *testing.T) {
	cases := []struct {
		name   string
		answer func(attempt int) error
		told   []fixtures.Telling
	}{
		{
			name: "failing past the threshold, then delivered", answer: failsPastTheThreshold,
			told: []fixtures.Telling{{Way: fixtures.Fired, Key: failingKey}, {Way: fixtures.Resolved, Key: failingKey}},
		},
		{
			name: "failing within the threshold, then delivered", answer: failsWithinTheThreshold, told: nil,
		},
		{
			name: "failing past the threshold, then refused", answer: failsPastTheThresholdThenRefuses,
			told: []fixtures.Telling{
				{Way: fixtures.Fired, Key: failingKey}, {Way: fixtures.ToldOnce, Key: refusedKey}, {Way: fixtures.Resolved, Key: failingKey},
			},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				store := storeOf(map[string][]string{someItem: {firstAdapter}})
				teller := fixtures.NewRecordedTeller()
				ctx, stop := context.WithCancel(context.Background())
				ended := startRun(ctx, New(store, slog.New(slog.DiscardHandler), teller, adapterOf(firstAdapter, testCase.answer)))
				time.Sleep(pastTheCeiling)
				stop()
				<-ended
				if got := teller.Tellings(); !slices.Equal(got, testCase.told) {
					test.Errorf("the owner was told %+v, want %+v", got, testCase.told)
				}
			})
		})
	}
}

// How long a test waits for the attempt past the threshold of failing for long, at 15 and a half minutes, and then for
// the next, at 31 and a half; and how long it lets a new item fail, within the threshold
const (
	pastTheFiringAttempt = 16 * time.Minute
	pastTheNextAttempt   = 16 * time.Minute
	withinTheThreshold   = 5 * time.Minute
)

// An item failing for long that the store drops ends the failing, resolved at the attempt that finds it gone, and a
// later item failing once is a failing of its own, which tells nothing yet.
func TestADroppedItemEndsItsFailing(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		teller := fixtures.NewRecordedTeller()
		failing := adapterOf(firstAdapter, func(attempt int) error { return fmt.Errorf("fails attempt %d", attempt) })
		outbox := New(store, slog.New(slog.DiscardHandler), teller, failing)
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, outbox)
		time.Sleep(pastTheFiringAttempt)
		store.drop(someItem)
		time.Sleep(pastTheNextAttempt)
		store.put(otherItem, firstAdapter)
		outbox.Queue(otherItem)
		time.Sleep(withinTheThreshold)
		stop()
		<-ended
		told := []fixtures.Telling{{Way: fixtures.Fired, Key: failingKey}, {Way: fixtures.Resolved, Key: failingKey}}
		if got := teller.Tellings(); !slices.Equal(got, told) {
			test.Errorf("the owner was told %+v, want %+v", got, told)
		}
	})
}

// A failing goes on while any item that failed is queued: another item delivered meanwhile ends nothing, and the
// failing item delivered at last ends it.
func TestAFailingLastsWhileAFailedItemIsQueued(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		teller, adapter := fixtures.NewRecordedTeller(), failingAdapterOf(someItem)
		outbox := New(store, slog.New(slog.DiscardHandler), teller, adapter)
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, outbox)
		time.Sleep(pastTheFiringAttempt)
		store.put(otherItem, firstAdapter)
		outbox.Queue(otherItem)
		synctest.Wait()
		whileFailing := teller.Tellings()
		adapter.mend()
		time.Sleep(pastTheNextAttempt)
		stop()
		<-ended
		fired := []fixtures.Telling{{Way: fixtures.Fired, Key: failingKey}}
		told := []fixtures.Telling{{Way: fixtures.Fired, Key: failingKey}, {Way: fixtures.Resolved, Key: failingKey}}
		if !slices.Equal(whileFailing, fired) || !slices.Equal(teller.Tellings(), told) || len(store.waitingFor(otherItem)) != 0 {
			test.Errorf("with another item delivered the owner was told %+v, at last %+v; want %+v, then %+v",
				whileFailing, teller.Tellings(), fired, told)
		}
	})
}

// How long a test lets an item fail before it queues the item again, between its fifth attempt and its sixth
const queuedAgainAfter = 8 * time.Minute

// An item queued again while it fails keeps its first failure, so the owner is told at the first attempt past the
// threshold counted from it.
func TestAnItemQueuedAgainKeepsItsFirstFailure(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		teller := fixtures.NewRecordedTeller()
		failing := adapterOf(firstAdapter, func(attempt int) error { return fmt.Errorf("fails attempt %d", attempt) })
		outbox := New(store, slog.New(slog.DiscardHandler), teller, failing)
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, outbox)
		time.Sleep(queuedAgainAfter)
		outbox.Queue(someItem)
		time.Sleep(pastTheFiringAttempt - queuedAgainAfter)
		stop()
		<-ended
		if told := []fixtures.Telling{{Way: fixtures.Fired, Key: failingKey}}; !slices.Equal(teller.Tellings(), told) {
			test.Errorf("the owner was told %+v, want %+v", teller.Tellings(), told)
		}
	})
}

// failingAdapter is the first adapter, which fails each attempt at one item until it is mended and delivers every
// other.
type failingAdapter struct {
	failingItem string
	mutex       sync.Mutex
	isMended    bool
}

func failingAdapterOf(failingItem string) *failingAdapter {
	return &failingAdapter{failingItem: failingItem, mutex: sync.Mutex{}, isMended: false}
}

func (*failingAdapter) Name() string {
	return firstAdapter
}

func (adapter *failingAdapter) Deliver(_ context.Context, payload string) error {
	adapter.mutex.Lock()
	defer adapter.mutex.Unlock()
	if payload == adapter.failingItem && !adapter.isMended {
		return fmt.Errorf("fails the item %q", payload)
	}
	return nil
}

// mend has the adapter deliver the item it failed.
func (adapter *failingAdapter) mend() {
	adapter.mutex.Lock()
	defer adapter.mutex.Unlock()
	adapter.isMended = true
}

// An item the store has dropped is never attempted again.
func TestADroppedItemIsNeverAttemptedAgain(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		failing := adapterOf(firstAdapter, func(attempt int) error { return fmt.Errorf("fails attempt %d", attempt) })
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(store, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), failing))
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

// An attempt under way when the outbox stops is cut off by its context, and the item stays pending.
func TestAnItemStaysPendingWhenTheOutboxStops(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store := storeOf(map[string][]string{someItem: {firstAdapter}})
		blocked := blockedAdapter{}
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(store, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), blocked))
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
