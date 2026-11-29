package inbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/letter"
)

// The fixture profile's choices: a letter about a role, which a salary is asked for; the low ends of its salary's
// second bracket and its open one, and its currency
const (
	roleChoice     = "a role"
	secondBracket  = "3000"
	openBracket    = "9000"
	fixtureMoney   = "EUR"
	fixtureMail    = "jane@example.test"
	fixtureName    = "Jane Hirer"
	fixtureMessage = "We have a role for you."
)

// The adapters the tests run an inbox with, the letters' file in a folder of its own, and the client they write from
const (
	firstAdapter  = "first"
	secondAdapter = "second"
	lettersFile   = "letters/messages.jsonl"
	firstClient   = "192.0.2.1"
	secondClient  = "192.0.2.2"
)

// The clients the rates are tested with: two IPv6 addresses of one /64 and one of another
const (
	firstIPv6        = "2001:db8:1:1::1"
	sameBlockIPv6    = "2001:db8:1:1:ffff::2"
	anotherBlockIPv6 = "2001:db8:1:2::1"
)

// How long an adapter asks to wait, and how long the tests let a refused letter go unattempted
const (
	askedWait      = 5 * time.Minute
	pastTheKeeping = 367 * 24 * time.Hour
)

// The mode of a file its owner alone reads and writes
const ownerAlone os.FileMode = 0o600

// The waits the tests expect between the attempts at a letter an adapter keeps refusing: they double from the first
// to the ceiling, an hour, and stay there
func expectedWaits() []time.Duration {
	return []time.Duration{
		30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute, 16 * time.Minute,
		32 * time.Minute, time.Hour, time.Hour, time.Hour,
	}
}

// recordingAdapter is an adapter that answers each attempt as the test says and keeps when each was made.
type recordingAdapter struct {
	adapterName string
	// answer is the outcome of the attempt of a number, from one
	answer func(attempt int) error
	mutex  sync.Mutex
	// attempts are the moments of the attempts made, and deliveries how many of them were taken
	attempts   []time.Time
	deliveries int
}

func adapterOf(name string, answer func(attempt int) error) *recordingAdapter {
	return &recordingAdapter{adapterName: name, answer: answer, mutex: sync.Mutex{}, attempts: nil, deliveries: 0}
}

func (adapter *recordingAdapter) Name() string {
	return adapter.adapterName
}

func (adapter *recordingAdapter) Deliver(context.Context, letter.Letter) error {
	adapter.mutex.Lock()
	defer adapter.mutex.Unlock()
	adapter.attempts = append(adapter.attempts, time.Now())
	err := adapter.answer(len(adapter.attempts))
	if err == nil {
		adapter.deliveries++
	}
	return err
}

// succeeds is the answer of an adapter that takes every letter.
func succeeds(int) error {
	return nil
}

// attemptTimes are the moments of the attempts made so far.
func (adapter *recordingAdapter) attemptTimes() []time.Time {
	adapter.mutex.Lock()
	defer adapter.mutex.Unlock()
	return slices.Clone(adapter.attempts)
}

// contactOf is the contact the fixture profile offers.
func contactOf(test *testing.T) content.Contact {
	snapshot, err := content.Load(os.DirFS(fixtures.ContentFolder(test)))
	if err != nil {
		test.Fatalf("load the fixture content: %v", err)
	}
	return snapshot.Profile.Contact
}

// fieldsOfARole are the fields of a letter about a role that reads, its salary in the second bracket.
func fieldsOfARole() letter.Fields {
	return letter.Fields{
		Source: letter.SourceWeb, Mail: fixtureMail, Name: fixtureName, About: roleChoice, Salary: secondBracket,
		Currency: fixtureMoney, Message: fixtureMessage,
	}
}

func letterOf(test *testing.T, fields letter.Fields) letter.Letter {
	read, problems := letter.Read(fields, contactOf(test))
	if len(problems) > 0 {
		test.Fatalf("Read(%+v) has problems %+v, want none", fields, problems)
	}
	return read
}

// lettersPath is where a test's inbox keeps its letters.
func lettersPath(test *testing.T) string {
	return filepath.Join(test.TempDir(), lettersFile)
}

// keptLettersOf are the letters the file at a path holds, in order.
func keptLettersOf(test *testing.T, path string) []keptLetter {
	file, err := os.ReadFile(path)
	if err != nil {
		test.Fatalf("read the letters' file: %v", err)
	}
	kept := []keptLetter{}
	for line := range bytes.Lines(file) {
		var letter keptLetter
		if err := json.Unmarshal(line, &letter); err != nil {
			test.Fatalf("read the line %q as a letter: %v", line, err)
		}
		kept = append(kept, letter)
	}
	return kept
}

// startRun runs an inbox until the context ends, and hands back the channel its end is told on.
func startRun(ctx context.Context, inbox *Inbox) <-chan error {
	ended := make(chan error, 1)
	go func() { ended <- inbox.Run(ctx) }()
	return ended
}

// A letter taken is kept as a line of its own with its id, its moment, its fields and the adapters it waits for, in a
// file only its owner reads; each adapter delivers it on its own, and its name leaves the line.
func TestALetterIsKeptThenDeliveredByEveryAdapter(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		first, second := adapterOf(firstAdapter, succeeds), adapterOf(secondAdapter, succeeds)
		inbox := New(lettersPath(test), slog.New(slog.DiscardHandler), first, second)
		taken := letterOf(test, fieldsOfARole())
		if err := inbox.Take(context.Background(), taken, netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take = %v, want nil", err)
		}
		kept := keptLettersOf(test, inbox.store.path)
		status, err := os.Stat(inbox.store.path)
		if err != nil || status.Mode().Perm() != ownerAlone {
			test.Errorf("the letters' file has the mode %v, %v; want %v", status, err, ownerAlone)
		}
		if len(kept) != 1 {
			test.Fatalf("the file holds %+v, want one letter", kept)
		}
		line := kept[0]
		if line.ID == "" || !line.At.Equal(time.Now()) ||
			!reflect.DeepEqual(line.Letter, taken) || !slices.Equal(line.Pending, []string{firstAdapter, secondAdapter}) {
			test.Errorf("the file holds %+v, want an id, now, %+v, pending for both adapters", line, taken)
		}
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, inbox)
		synctest.Wait()
		stop()
		<-ended
		if first.deliveries != 1 || second.deliveries != 1 {
			test.Errorf("the adapters delivered %d and %d times, want once each", first.deliveries, second.deliveries)
		}
		if after := keptLettersOf(test, inbox.store.path); len(after) != 1 || len(after[0].Pending) != 0 {
			test.Errorf("after delivery the file holds %+v, want one letter with nothing pending", after)
		}
	})
}

// A letter a start finds pending is sent by the adapter it names, and by no other: a letter kept while an adapter
// did not run is never sent by it later.
func TestAStartSendsWhatIsPendingToTheAdapterThatIsNamed(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := lettersPath(test)
		quiet := slog.New(slog.DiscardHandler)
		before := New(path, quiet, adapterOf(firstAdapter, succeeds))
		if err := before.Take(context.Background(), letterOf(test, fieldsOfARole()), netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take = %v, want nil", err)
		}
		first, second := adapterOf(firstAdapter, succeeds), adapterOf(secondAdapter, succeeds)
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(path, quiet, first, second))
		synctest.Wait()
		stop()
		if err := <-ended; err != nil {
			test.Errorf("Run = %v, want nil", err)
		}
		if first.deliveries != 1 || second.deliveries != 0 {
			test.Errorf("the adapters delivered %d and %d times, want once and never", first.deliveries, second.deliveries)
		}
		if after := keptLettersOf(test, path); len(after) != 1 || len(after[0].Pending) != 0 {
			test.Errorf("after the start the file holds %+v, want one letter with nothing pending", after)
		}
	})
}

// A letter an adapter refuses stays pending and is tried again after a wait that doubles to a ceiling; the reader is
// told it is sent whatever the adapter answers.
func TestAFailedAttemptWaitsLongerEachTimeUpToACeiling(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		refusing := adapterOf(firstAdapter, func(attempt int) error { return fmt.Errorf("refuses attempt %d", attempt) })
		inbox := New(lettersPath(test), slog.New(slog.DiscardHandler), refusing)
		if err := inbox.Take(context.Background(), letterOf(test, fieldsOfARole()), netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take = %v, want nil", err)
		}
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, inbox)
		waits := expectedWaits()
		time.Sleep(time.Duration(len(waits)) * time.Hour)
		stop()
		<-ended
		gaps := []time.Duration{}
		attempts := refusing.attemptTimes()
		for place := 1; place < len(attempts) && place <= len(waits); place++ {
			gaps = append(gaps, attempts[place].Sub(attempts[place-1]))
		}
		if !slices.Equal(gaps, waits) {
			test.Errorf("the waits between attempts were %v, want %v", gaps, waits)
		}
		if after := keptLettersOf(test, inbox.store.path); len(after) != 1 || !slices.Equal(after[0].Pending, []string{firstAdapter}) {
			test.Errorf("after the refusals the file holds %+v, want the letter pending for %q", after, firstAdapter)
		}
	})
}

// An adapter that says how long to wait is waited for that long, in place of the wait that doubles.
func TestAnAdapterSaysHowLongToWait(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		asking := adapterOf(firstAdapter, askingOnce)
		inbox := New(lettersPath(test), slog.New(slog.DiscardHandler), asking)
		if err := inbox.Take(context.Background(), letterOf(test, fieldsOfARole()), netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take = %v, want nil", err)
		}
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, inbox)
		time.Sleep(askedWait)
		stop()
		<-ended
		if attempts := asking.attemptTimes(); len(attempts) != 2 || attempts[1].Sub(attempts[0]) != askedWait {
			test.Errorf("the attempts were at %v, want two, %v apart", attempts, askedWait)
		}
	})
}

// askingOnce is the answer of an adapter that asks to be tried again in five minutes, and takes the letter then.
func askingOnce(attempt int) error {
	if attempt > 1 {
		return nil
	}
	return &RetryAfter{After: askedWait, Err: errors.New("the adapter is busy")}
}

// errorCounter is a log handler that counts the records of the level Error and above, and keeps nothing else.
type errorCounter struct {
	count *atomic.Int32
}

func (errorCounter) Enabled(context.Context, slog.Level) bool {
	return true
}

func (counter errorCounter) Handle(_ context.Context, record slog.Record) error {
	if record.Level >= slog.LevelError {
		counter.count.Add(1)
	}
	return nil
}

func (counter errorCounter) WithAttrs([]slog.Attr) slog.Handler {
	return counter
}

func (counter errorCounter) WithGroup(string) slog.Handler {
	return counter
}

// A line of the file that does not decode is logged as an error and never passed over in silence, and the letters
// round it are delivered.
func TestALineThatDoesNotDecodeIsLoggedAndTheOthersDeliver(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := lettersPath(test)
		before := New(path, slog.New(slog.DiscardHandler), adapterOf(firstAdapter, succeeds))
		taken := letterOf(test, fieldsOfARole())
		if err := before.Take(context.Background(), taken, netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take = %v, want nil", err)
		}
		appendTo(test, path, []byte("a line a crash cut short"))
		if err := before.Take(context.Background(), taken, netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take = %v, want nil", err)
		}
		adapter, logged := adapterOf(firstAdapter, succeeds), errorCounter{count: &atomic.Int32{}}
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(path, slog.New(logged), adapter))
		synctest.Wait()
		stop()
		<-ended
		if adapter.deliveries != 2 || logged.count.Load() == 0 {
			test.Errorf("the start delivered %d letters and logged %d errors; want two and some", adapter.deliveries, logged.count.Load())
		}
	})
}

// A letter pruned while its adapter keeps refusing it is never attempted again.
func TestAPrunedLetterIsNeverAttemptedAgain(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		refusing := adapterOf(firstAdapter, func(attempt int) error { return fmt.Errorf("refuses attempt %d", attempt) })
		inbox := New(lettersPath(test), slog.New(slog.DiscardHandler), refusing)
		if err := inbox.Take(context.Background(), letterOf(test, fieldsOfARole()), netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take = %v, want nil", err)
		}
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, inbox)
		time.Sleep(pastTheKeeping)
		if err := inbox.Prune(context.Background()); err != nil {
			test.Fatalf("Prune = %v, want nil", err)
		}
		attemptsBefore := len(refusing.attemptTimes())
		time.Sleep(2 * waitCeiling)
		stop()
		<-ended
		if attemptsAfter := len(refusing.attemptTimes()); attemptsAfter != attemptsBefore {
			test.Errorf("a pruned letter was attempted %d more times, want none", attemptsAfter-attemptsBefore)
		}
	})
}

// A refusal no retry changes is attempted once, and the letter stays pending for the next start, which delivers it
// once the fault is mended.
func TestARefusedLetterIsTriedAgainAtTheNextStart(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := lettersPath(test)
		quiet := slog.New(slog.DiscardHandler)
		refusing := adapterOf(firstAdapter, func(int) error { return &Refusal{Err: errors.New("the adapter is set up wrong")} })
		inbox := New(path, quiet, refusing)
		if err := inbox.Take(context.Background(), letterOf(test, fieldsOfARole()), netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take = %v, want nil", err)
		}
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, inbox)
		time.Sleep(pastTheKeeping)
		stop()
		<-ended
		if attempts := len(refusing.attemptTimes()); attempts != 1 {
			test.Errorf("a refused letter was attempted %d times, want once", attempts)
		}
		if kept := keptLettersOf(test, path); len(kept) != 1 || !slices.Equal(kept[0].Pending, []string{firstAdapter}) {
			test.Fatalf("after the refusal the file holds %+v, want the letter pending for %q", kept, firstAdapter)
		}
		mended := adapterOf(firstAdapter, succeeds)
		ctx, stop = context.WithCancel(context.Background())
		ended = startRun(ctx, New(path, quiet, mended))
		synctest.Wait()
		stop()
		<-ended
		if kept := keptLettersOf(test, path); mended.deliveries != 1 || len(kept) != 1 || len(kept[0].Pending) != 0 {
			test.Errorf("the next start delivered %d times, leaving %+v; want once and nothing pending", mended.deliveries, kept)
		}
	})
}

// An attempt in hand when the inbox stops is bounded by its context and the letter stays pending.
func TestALetterStaysPendingWhenTheInboxStops(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		inbox := New(lettersPath(test), slog.New(slog.DiscardHandler), blockedAdapter{})
		if err := inbox.Take(context.Background(), letterOf(test, fieldsOfARole()), netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take = %v, want nil", err)
		}
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, inbox)
		synctest.Wait()
		stop()
		<-ended
		if after := keptLettersOf(test, inbox.store.path); len(after) != 1 || !slices.Equal(after[0].Pending, []string{firstAdapter}) {
			test.Errorf("after the stop the file holds %+v, want the letter pending for %q", after, firstAdapter)
		}
	})
}

// blockedAdapter is an adapter whose attempt lasts until its context ends.
type blockedAdapter struct{}

func (blockedAdapter) Name() string {
	return firstAdapter
}

func (blockedAdapter) Deliver(ctx context.Context, _ letter.Letter) error {
	<-ctx.Done()
	return ctx.Err()
}

// A letter the file cannot keep is told as not kept, with the fault under it, and no adapter is handed it.
func TestALetterNotKeptIsToldAndSentByNoAdapter(test *testing.T) {
	cases := []struct {
		name     string
		prepare  func(test *testing.T, path string)
		wantFull bool
	}{
		{name: "a file at its bound", prepare: fillFile, wantFull: true},
		{name: "a folder that is a file", prepare: blockFolder, wantFull: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				path := lettersPath(test)
				testCase.prepare(test, path)
				adapter := adapterOf(firstAdapter, succeeds)
				inbox := New(path, slog.New(slog.DiscardHandler), adapter)
				err := inbox.Take(context.Background(), letterOf(test, fieldsOfARole()), netip.MustParseAddr(firstClient))
				ctx, stop := context.WithCancel(context.Background())
				ended := startRun(ctx, inbox)
				synctest.Wait()
				stop()
				<-ended
				failure, isFailure := errors.AsType[*Failure](err)
				if !isFailure || failure.Kind != NotKept || errors.Is(err, errFull) != testCase.wantFull || len(adapter.attemptTimes()) != 0 {
					test.Errorf("Take = %v after %d attempts; want a failure %d, full: %t, and no attempt", err, len(adapter.attemptTimes()), NotKept, testCase.wantFull)
				}
			})
		})
	}
}

// fillFile makes the letters' file as long as its bound, its bytes holes the disk keeps nothing for.
func fillFile(test *testing.T, path string) {
	if err := os.MkdirAll(filepath.Dir(path), folderMode); err != nil {
		test.Fatalf("make the letters' folder: %v", err)
	}
	if err := os.WriteFile(path, nil, fileMode); err != nil {
		test.Fatalf("make the letters' file: %v", err)
	}
	if err := os.Truncate(path, fileBound); err != nil {
		test.Fatalf("fill the letters' file: %v", err)
	}
}

// blockFolder puts a file where the letters' folder goes.
func blockFolder(test *testing.T, path string) {
	if err := os.WriteFile(filepath.Dir(path), nil, fileMode); err != nil {
		test.Fatalf("put a file in the letters' folder's place: %v", err)
	}
}

// A prune drops each letter that came more than a year before, delivered or not, and keeps the rest and a line a
// crash cut short, which the next letter is kept after on a line of its own.
func TestAPruneDropsTheLettersOfMoreThanAYear(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := lettersPath(test)
		inbox := New(path, slog.New(slog.DiscardHandler))
		taken, start := letterOf(test, fieldsOfARole()), time.Now()
		if err := inbox.Take(context.Background(), taken, netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take of the older letter = %v, want nil", err)
		}
		time.Sleep(2 * 24 * time.Hour)
		newer := time.Now()
		if err := inbox.Take(context.Background(), taken, netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take of the newer letter = %v, want nil", err)
		}
		cutShort := []byte(`{"at":"2000-01-01T10:00:00Z","mail":"ja`)
		appendTo(test, path, cutShort)
		newest := time.Now()
		if err := inbox.Take(context.Background(), taken, netip.MustParseAddr(firstClient)); err != nil {
			test.Fatalf("Take of the newest letter = %v, want nil", err)
		}
		time.Sleep(time.Until(start.AddDate(1, 0, 1)))
		if err := inbox.Prune(context.Background()); err != nil {
			test.Fatalf("Prune = %v, want nil", err)
		}
		file, err := os.ReadFile(path)
		lines := bytes.Split(bytes.TrimSuffix(file, []byte{lineEnd}), []byte{lineEnd})
		if err != nil || len(lines) != 3 || !bytes.Equal(lines[1], cutShort) {
			test.Fatalf("after a prune the file holds %q, %v; want the two letters kept and the line cut short between them", file, err)
		}
		moments := []time.Time{momentOf(test, lines[0]), momentOf(test, lines[2])}
		if !moments[0].Equal(newer) || !moments[1].Equal(newest) {
			test.Errorf("the letters kept came at %v, want %v", moments, []time.Time{newer, newest})
		}
	})
}

// momentOf is when the letter of a line came.
func momentOf(test *testing.T, line []byte) time.Time {
	var kept keptLetter
	if err := json.Unmarshal(line, &kept); err != nil {
		test.Fatalf("read the line %q as a letter: %v", line, err)
	}
	return kept.At
}

func appendTo(test *testing.T, path string, line []byte) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, fileMode)
	if err != nil {
		test.Fatalf("open the letters' file: %v", err)
	}
	if _, err := file.Write(line); err != nil {
		test.Fatalf("append to the letters' file: %v", err)
	}
	if err := file.Close(); err != nil {
		test.Fatalf("close the letters' file: %v", err)
	}
}

// A client writes five letters in ten minutes and everyone fifty; an IPv6 client is its /64; a client may write
// again once its letters are ten minutes old. A letter past a rate is told as too many, and none is kept for it.
func TestTheRatesHoldEachClientAndEveryone(test *testing.T) {
	cases := []struct {
		name    string
		earlier []string
		wait    time.Duration
		last    string
		want    bool
	}{
		{name: "a client's fifth", earlier: slices.Repeat([]string{firstClient}, 4), wait: 0, last: firstClient, want: true},
		{name: "a client's sixth", earlier: slices.Repeat([]string{firstClient}, 5), wait: 0, last: firstClient, want: false},
		{name: "another client's first", earlier: slices.Repeat([]string{firstClient}, 5), wait: 0, last: secondClient, want: true},
		{name: "a client's sixth, ten minutes on", earlier: slices.Repeat([]string{firstClient}, 5), wait: 10 * time.Minute, last: firstClient, want: true},
		{name: "a client's sixth, nearly ten minutes on", earlier: slices.Repeat([]string{firstClient}, 5), wait: 10*time.Minute - time.Second, last: firstClient, want: false},
		{name: "a sixth from the same /64", earlier: slices.Repeat([]string{firstIPv6}, 5), wait: 0, last: sameBlockIPv6, want: false},
		{name: "a first from another /64", earlier: slices.Repeat([]string{firstIPv6}, 5), wait: 0, last: anotherBlockIPv6, want: true},
		{name: "a sixth from an IPv4 address written as IPv6", earlier: slices.Repeat([]string{firstClient}, 5), wait: 0, last: "::ffff:" + firstClient, want: false},
		{name: "everyone's fiftieth", earlier: manyClients(49), wait: 0, last: secondClient, want: true},
		{name: "everyone's fifty-first", earlier: manyClients(50), wait: 0, last: secondClient, want: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				inbox := New(lettersPath(test), slog.New(slog.DiscardHandler))
				taken := letterOf(test, fieldsOfARole())
				for _, client := range testCase.earlier {
					if err := inbox.Take(context.Background(), taken, netip.MustParseAddr(client)); err != nil {
						test.Fatalf("Take from %s = %v, want nil", client, err)
					}
				}
				time.Sleep(testCase.wait)
				err := inbox.Take(context.Background(), taken, netip.MustParseAddr(testCase.last))
				failure, isFailure := errors.AsType[*Failure](err)
				if isTaken := err == nil; isTaken != testCase.want || (!isTaken && (!isFailure || failure.Kind != TooMany)) {
					test.Errorf("Take from %s after %v = %v; want it taken: %t", testCase.last, testCase.earlier, err, testCase.want)
				}
			})
		})
	}
}

// manyClients are as many addresses, no two alike and none of the tests' named clients.
func manyClients(count int) []string {
	clients := []string{}
	for host := range count {
		clients = append(clients, netip.AddrFrom4([4]byte{198, 51, 100, byte(host + 1)}).String())
	}
	return clients
}
