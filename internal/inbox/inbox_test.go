package inbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vrppaul/paranin/internal/atomicfile"
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/outbox"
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

// The allocations the rates are tested with, each a format of its clients by a number from one, and a client of each
// beyond the numbers a test writes from: an IPv4 /24, an IPv6 /48, and an allocation of its own for each number
const (
	oneIPv4Allocation    = "203.0.113.%d"
	lastOfIPv4Allocation = "203.0.113.200"
	oneIPv6Allocation    = "2001:db8:5:%x::1"
	lastOfIPv6Allocation = "2001:db8:5:ff::1"
	ownAllocations       = "198.18.%d.1"
	// as many clients as the ceiling takes and more, each of an allocation of its own, an IPv6 /48
	manyAllocations = "2001:db8:%x::1"
)

// How long a test lets a running inbox go on until a letter is past its year and a day's prune has dropped it, and
// how long one waits on an adapter past its longest wait
const (
	pastTheKeeping     = 368 * 24 * time.Hour
	pastTheLongestWait = 2 * outbox.WaitCeiling
)

// A day, the interval of the prune a test holds the inbox to, and how far it keeps from the moment a prune is due, so
// the moment of a letter and the tick of the clock never tie
const (
	aDay      = 24 * time.Hour
	tieMargin = time.Hour
)

// The mode of a file its owner alone reads and writes
const ownerAlone os.FileMode = 0o600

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

// offerOf is what the fixture profile's contact offers.
func offerOf(test *testing.T) letter.Offer {
	snapshot, err := content.Load(os.DirFS(fixtures.ContentFolder(test)))
	if err != nil {
		test.Fatalf("load the fixture content: %v", err)
	}
	return letter.OfferOf(snapshot.Profile.Contact)
}

// fieldsOfARole are the fields of a letter about a role that reads, its salary in the second bracket.
func fieldsOfARole() letter.Fields {
	return letter.Fields{
		Source: letter.SourceWeb, Mail: fixtureMail, Name: fixtureName, About: roleChoice, Salary: secondBracket,
		Currency: fixtureMoney, Message: fixtureMessage,
	}
}

func letterOf(test *testing.T, fields letter.Fields) letter.Letter {
	read, refusal, refused := letter.Read(fields, offerOf(test))
	if refused {
		test.Fatalf("Read(%+v) refuses it for %+v, want it read", fields, refusal)
	}
	return read
}

// fieldsNumbered are the fields of a letter that reads, set apart from the letters of other numbers by its message.
func fieldsNumbered(number int) letter.Fields {
	fields := fieldsOfARole()
	fields.Message = fmt.Sprintf("%s (%d)", fixtureMessage, number)
	return fields
}

// isSent is whether a letter came out sent.
func isSent(outcome letter.Outcome) bool {
	_, sent := outcome.(letter.Sent)
	return sent
}

// lettersPath is where a test's inbox keeps its letters.
func lettersPath(test *testing.T) string {
	return filepath.Join(test.TempDir(), lettersFile)
}

// writtenJournal is what the journal at a path holds as written, line by line: the lines of its letters and those of
// its marks, each in order.
type writtenJournal struct {
	letters []keptLetter
	marks   []deliveryMark
}

// journalOf reads the journal at a path line by line, each by its kind; a line of neither kind fails the test.
func journalOf(test *testing.T, path string) writtenJournal {
	journal, err := os.ReadFile(path)
	if err != nil {
		test.Fatalf("read the letters' journal: %v", err)
	}
	reader := newStore(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
	written := writtenJournal{letters: []keptLetter{}, marks: []deliveryMark{}}
	for line := range bytes.Lines(journal) {
		record, isDecoded := reader.decode(context.Background(), line)
		if !isDecoded {
			test.Fatalf("the line %q of the journal records nothing", line)
		}
		switch recorded := record.(type) {
		case keptLetter:
			written.letters = append(written.letters, recorded)
		case deliveryMark:
			written.marks = append(written.marks, recorded)
		}
	}
	return written
}

// startRun runs an inbox until the context ends, and hands back the channel its end is told on.
func startRun(ctx context.Context, inbox *Inbox) <-chan error {
	ended := make(chan error, 1)
	go func() { ended <- inbox.Run(ctx) }()
	return ended
}

// A letter taken is kept as a line of its own with its id, its moment, its fields and the adapters it waits for, in a
// file only its owner reads.
func TestALetterTakenIsKeptInAFileOnlyItsOwnerReads(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := lettersPath(test)
		inbox := New(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), adapterOf(firstAdapter, succeeds), adapterOf(secondAdapter, succeeds))
		taken := letterOf(test, fieldsOfARole())
		if got := inbox.Receive(context.Background(), fieldsOfARole(), offerOf(test), netip.MustParseAddr(firstClient)); !isSent(got) {
			test.Fatalf("Receive = %+v, want it sent", got)
		}
		kept := journalOf(test, path).letters
		status, err := os.Stat(path)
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
	})
}

// A letter kept is delivered by each adapter on its own, which then appends a mark of it after the letter's line.
func TestAKeptLetterIsDeliveredByEveryAdapter(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		first, second := adapterOf(firstAdapter, succeeds), adapterOf(secondAdapter, succeeds)
		path := lettersPath(test)
		inbox := New(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), first, second)
		if got := inbox.Receive(context.Background(), fieldsOfARole(), offerOf(test), netip.MustParseAddr(firstClient)); !isSent(got) {
			test.Fatalf("Receive = %+v, want it sent", got)
		}
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, inbox)
		synctest.Wait()
		stop()
		<-ended
		if first.deliveries != 1 || second.deliveries != 1 {
			test.Errorf("the adapters delivered %d and %d times, want once each", first.deliveries, second.deliveries)
		}
		written := journalOf(test, path)
		if len(written.letters) != 1 {
			test.Fatalf("after delivery the journal holds %+v, want one letter", written)
		}
		id := written.letters[0].ID
		if len(written.marks) != 2 || !slices.Contains(written.marks, deliveryMark{ID: id, Adapter: firstAdapter}) ||
			!slices.Contains(written.marks, deliveryMark{ID: id, Adapter: secondAdapter}) {
			test.Errorf("after delivery the journal holds %+v, want the letter and a mark of it by each adapter", written)
		}
	})
}

// A letter refused as too many lately leaves no line in the file.
func TestALetterRefusedAsTooManyLeavesNoLine(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := lettersPath(test)
		inbox := New(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
		client := netip.MustParseAddr(firstClient)
		for number := range clientLetters {
			if got := inbox.Receive(context.Background(), fieldsNumbered(number), offerOf(test), client); !isSent(got) {
				test.Fatalf("Receive of the letter %d = %+v, want it sent", number, got)
			}
		}
		got := inbox.Receive(context.Background(), fieldsNumbered(clientLetters), offerOf(test), client)
		tooMany := letter.NotSent{Reason: letter.TooMany}
		if kept := journalOf(test, path).letters; got != letter.Outcome(tooMany) || len(kept) != clientLetters {
			test.Errorf("Receive over the rate = %+v, the file holding %d letters; want %+v and %d letters", got, len(kept), tooMany, clientLetters)
		}
	})
}

// A run is an error where the letters' file cannot be read, and delivers nothing.
func TestARunFailsWhereTheLettersFileIsUnreadable(test *testing.T) {
	path := lettersPath(test)
	if err := os.MkdirAll(path, folderMode); err != nil {
		test.Fatalf("put a folder in the letters' file's place: %v", err)
	}
	adapter := adapterOf(firstAdapter, succeeds)
	inbox := New(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), adapter)
	if err := inbox.Run(context.Background()); !errors.Is(err, syscall.EISDIR) || adapter.deliveries != 0 {
		test.Errorf("Run over an unreadable file = %v after %d deliveries, want the fault %v and none", err, adapter.deliveries, syscall.EISDIR)
	}
}

// A letter a start finds pending is sent by the adapter it names, and by no other: a letter kept while an adapter
// did not run is never sent by it later.
func TestAStartSendsWhatIsPendingToTheAdapterThatIsNamed(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := lettersPath(test)
		quiet := slog.New(slog.DiscardHandler)
		before := New(path, quiet, fixtures.NewRecordedTeller(), adapterOf(firstAdapter, succeeds))
		if got := before.Receive(context.Background(), fieldsOfARole(), offerOf(test), netip.MustParseAddr(firstClient)); !isSent(got) {
			test.Fatalf("Receive = %+v, want it sent", got)
		}
		first, second := adapterOf(firstAdapter, succeeds), adapterOf(secondAdapter, succeeds)
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(path, quiet, fixtures.NewRecordedTeller(), first, second))
		synctest.Wait()
		stop()
		if err := <-ended; err != nil {
			test.Errorf("Run = %v, want nil", err)
		}
		if first.deliveries != 1 || second.deliveries != 0 {
			test.Errorf("the adapters delivered %d and %d times, want once and never", first.deliveries, second.deliveries)
		}
		written := journalOf(test, path)
		if len(written.letters) != 1 || !slices.Equal(written.marks, []deliveryMark{{ID: written.letters[0].ID, Adapter: firstAdapter}}) {
			test.Errorf("after the start the journal holds %+v, want one letter and its mark by %q", written, firstAdapter)
		}
	})
}

// A line of the file that does not decode is logged as an error and told the owner, never passed over in silence, and
// the letters round it are delivered.
func TestALineThatDoesNotDecodeIsLoggedAndTheOthersDeliver(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := lettersPath(test)
		before := New(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), adapterOf(firstAdapter, succeeds))
		if got := before.Receive(context.Background(), fieldsNumbered(0), offerOf(test), netip.MustParseAddr(firstClient)); !isSent(got) {
			test.Fatalf("Receive = %+v, want it sent", got)
		}
		appendTo(test, path, []byte("a line a crash cut short"))
		if got := before.Receive(context.Background(), fieldsNumbered(1), offerOf(test), netip.MustParseAddr(firstClient)); !isSent(got) {
			test.Fatalf("Receive = %+v, want it sent", got)
		}
		adapter, logged := adapterOf(firstAdapter, succeeds), fixtures.ErrorCounter{Count: &atomic.Int32{}}
		teller := fixtures.NewRecordedTeller()
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, New(path, slog.New(logged), teller, adapter))
		synctest.Wait()
		stop()
		<-ended
		told := []fixtures.Telling{{Way: fixtures.ToldOnce, Key: "letters-journal-undecoded"}}
		if adapter.deliveries != 2 || logged.Count.Load() == 0 || !slices.Equal(teller.Tellings(), told) {
			test.Errorf("the start delivered %d letters, logged %d errors and told the owner %+v; want two, some and %+v",
				adapter.deliveries, logged.Count.Load(), teller.Tellings(), told)
		}
	})
}

// A write of the file that stopped before its rename leaves a file beside the letters' file, which a start removes, the
// letters' file standing whole.
func TestAStartRemovesWhatAStoppedWriteLeftBesideTheLettersFile(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := lettersPath(test)
		before := New(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), adapterOf(firstAdapter, succeeds))
		if got := before.Receive(context.Background(), fieldsNumbered(0), offerOf(test), netip.MustParseAddr(firstClient)); !isSent(got) {
			test.Fatalf("Receive = %+v, want it sent", got)
		}
		leftover := atomicfile.Leftover(path)
		fixtures.WriteIn(test, filepath.Dir(path), filepath.Base(leftover), "half of a rewrite")
		ctx, stop := context.WithCancel(context.Background())
		// no adapter runs, so no delivery rewrites the file and takes the leftover's place
		ended := startRun(ctx, New(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller()))
		synctest.Wait()
		stop()
		<-ended
		_, err := os.Stat(leftover)
		if !errors.Is(err, fs.ErrNotExist) || len(journalOf(test, path).letters) != 1 {
			test.Errorf("after a start: stat of the leftover = %v, %d letters kept; want it gone and one letter", err, len(journalOf(test, path).letters))
		}
	})
}

// A letter dropped for its age while its adapter keeps refusing it is never attempted again.
func TestADroppedLetterIsNeverAttemptedAgain(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		refusing := adapterOf(firstAdapter, func(attempt int) error { return fmt.Errorf("refuses attempt %d", attempt) })
		inbox := New(lettersPath(test), slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), refusing)
		if got := inbox.Receive(context.Background(), fieldsOfARole(), offerOf(test), netip.MustParseAddr(firstClient)); !isSent(got) {
			test.Fatalf("Receive = %+v, want it sent", got)
		}
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, inbox)
		time.Sleep(pastTheKeeping)
		attemptsBefore := len(refusing.attemptTimes())
		time.Sleep(pastTheLongestWait)
		stop()
		<-ended
		if attemptsAfter := len(refusing.attemptTimes()); attemptsAfter != attemptsBefore {
			test.Errorf("a dropped letter was attempted %d more times, want none", attemptsAfter-attemptsBefore)
		}
	})
}

// A refusal no retry changes is attempted once, and the letter stays pending for the next start, which delivers it
// once the fault is mended.
func TestARefusedLetterIsTriedAgainAtTheNextStart(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := lettersPath(test)
		quiet := slog.New(slog.DiscardHandler)
		refusing := adapterOf(firstAdapter, func(int) error { return &outbox.Refusal{Err: errors.New("the adapter is set up wrong")} })
		inbox := New(path, quiet, fixtures.NewRecordedTeller(), refusing)
		if got := inbox.Receive(context.Background(), fieldsOfARole(), offerOf(test), netip.MustParseAddr(firstClient)); !isSent(got) {
			test.Fatalf("Receive = %+v, want it sent", got)
		}
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, inbox)
		time.Sleep(pastTheLongestWait)
		stop()
		<-ended
		if attempts := len(refusing.attemptTimes()); attempts != 1 {
			test.Errorf("a refused letter was attempted %d times, want once", attempts)
		}
		refused := journalOf(test, path)
		if len(refused.letters) != 1 || !slices.Equal(refused.letters[0].Pending, []string{firstAdapter}) || len(refused.marks) != 0 {
			test.Fatalf("after the refusal the journal holds %+v, want the letter pending for %q and no mark", refused, firstAdapter)
		}
		mended := adapterOf(firstAdapter, succeeds)
		ctx, stop = context.WithCancel(context.Background())
		ended = startRun(ctx, New(path, quiet, fixtures.NewRecordedTeller(), mended))
		synctest.Wait()
		stop()
		<-ended
		written := journalOf(test, path)
		wantMarks := []deliveryMark{{ID: refused.letters[0].ID, Adapter: firstAdapter}}
		if mended.deliveries != 1 || len(written.letters) != 1 || !slices.Equal(written.marks, wantMarks) {
			test.Errorf("the next start delivered %d times, leaving %+v; want once and its mark", mended.deliveries, written)
		}
	})
}

// A letter received comes out as what came of it: one that reads sent, as read; one with problems refused, by them, and
// kept nowhere.
func TestALetterReceivedComesOutSentAsReadOrRefusedByItsProblems(test *testing.T) {
	badMail := fieldsOfARole()
	badMail.Mail = "nobody"
	cases := []struct {
		name   string
		fields letter.Fields
		want   letter.Outcome
	}{
		{name: "a letter that reads", fields: fieldsOfARole(), want: letter.Sent{Letter: letterOf(test, fieldsOfARole())}},
		{name: "a letter with problems", fields: badMail, want: letter.Refused{First: letter.MailMalformed, Others: letter.Problems{}}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				path := lettersPath(test)
				inbox := New(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
				got := inbox.Receive(context.Background(), testCase.fields, offerOf(test), netip.MustParseAddr(firstClient))
				if !reflect.DeepEqual(got, testCase.want) {
					test.Errorf("Receive(%+v) = %+v, want %+v", testCase.fields, got, testCase.want)
				}
			})
		})
	}
}

// A letter the file cannot keep comes out not taken, as not kept, and no adapter is handed it.
func TestALetterNotKeptIsToldAndSentByNoAdapter(test *testing.T) {
	cases := []struct {
		name    string
		prepare func(test *testing.T, path string)
	}{
		{name: "a file at its bound", prepare: func(test *testing.T, path string) { fillFileTo(test, path, fileBound) }},
		{name: "a folder that is a file", prepare: blockFolder},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				path := lettersPath(test)
				testCase.prepare(test, path)
				adapter, teller := adapterOf(firstAdapter, succeeds), fixtures.NewRecordedTeller()
				inbox := New(path, slog.New(slog.DiscardHandler), teller, adapter)
				got := inbox.Receive(context.Background(), fieldsOfARole(), offerOf(test), netip.MustParseAddr(firstClient))
				// the journal filled with holes reads as a line that does not decode, which the run tells of too
				toldOfTheLetter := teller.Tellings()
				ctx, stop := context.WithCancel(context.Background())
				ended := startRun(ctx, inbox)
				synctest.Wait()
				stop()
				<-ended
				notKept := letter.NotSent{Reason: letter.NotKept}
				told := []fixtures.Telling{{Way: fixtures.ToldOnce, Key: "letter-not-kept"}}
				if got != letter.Outcome(notKept) || len(adapter.attemptTimes()) != 0 || !slices.Equal(toldOfTheLetter, told) {
					test.Errorf("Receive = %+v after %d attempts, the owner told %+v; want %+v, no attempt and %+v",
						got, len(adapter.attemptTimes()), toldOfTheLetter, notKept, told)
				}
			})
		})
	}
}

// fillFileTo makes the letters' journal as long as a size, its bytes holes the disk keeps nothing for but the last,
// which ends its line.
func fillFileTo(test *testing.T, path string, size int64) {
	if err := os.MkdirAll(filepath.Dir(path), folderMode); err != nil {
		test.Fatalf("make the letters' folder: %v", err)
	}
	if err := os.WriteFile(path, nil, fileMode); err != nil {
		test.Fatalf("make the letters' journal: %v", err)
	}
	if err := os.Truncate(path, size-1); err != nil {
		test.Fatalf("fill the letters' journal: %v", err)
	}
	appendTo(test, path, []byte{lineEnd})
}

// blockFolder puts a file where the letters' folder goes.
func blockFolder(test *testing.T, path string) {
	if err := os.WriteFile(filepath.Dir(path), nil, fileMode); err != nil {
		test.Fatalf("put a file in the letters' folder's place: %v", err)
	}
}

// A start drops each letter that came more than a year before, delivered or not, and keeps the rest and a line a
// crash cut short, which the next letter is kept after on a line of its own.
func TestAStartDropsTheLettersOfMoreThanAYear(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := lettersPath(test)
		inbox := New(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
		start := time.Now()
		if got := inbox.Receive(context.Background(), fieldsNumbered(0), offerOf(test), netip.MustParseAddr(firstClient)); !isSent(got) {
			test.Fatalf("Receive of the older letter = %+v, want it sent", got)
		}
		time.Sleep(2 * 24 * time.Hour)
		newer := time.Now()
		if got := inbox.Receive(context.Background(), fieldsNumbered(1), offerOf(test), netip.MustParseAddr(firstClient)); !isSent(got) {
			test.Fatalf("Receive of the newer letter = %+v, want it sent", got)
		}
		cutShort := []byte(`{"at":"2000-01-01T10:00:00Z","mail":"ja`)
		appendTo(test, path, cutShort)
		newest := time.Now()
		if got := inbox.Receive(context.Background(), fieldsNumbered(2), offerOf(test), netip.MustParseAddr(firstClient)); !isSent(got) {
			test.Fatalf("Receive of the newest letter = %+v, want it sent", got)
		}
		time.Sleep(time.Until(start.AddDate(1, 0, 1)))
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, inbox)
		synctest.Wait()
		stop()
		<-ended
		file, err := os.ReadFile(path)
		lines := bytes.Split(bytes.TrimSuffix(file, []byte{lineEnd}), []byte{lineEnd})
		if err != nil || len(lines) != 3 || !bytes.Equal(lines[1], cutShort) {
			test.Fatalf("after the start the file holds %q, %v; want the two letters kept and the line cut short between them", file, err)
		}
		moments := []time.Time{momentOf(test, lines[0]), momentOf(test, lines[2])}
		if !moments[0].Equal(newer) || !moments[1].Equal(newest) {
			test.Errorf("the letters kept came at %v, want %v", moments, []time.Time{newer, newest})
		}
	})
}

// A letter sent again by its client within the rate window is told as kept and is kept once, and delivered once: a
// refresh, a double click or a key pressed twice sends it so. Another client's, or one after the window, is another
// letter.
func TestAResentLetterIsKeptAndDeliveredOnce(test *testing.T) {
	cases := []struct {
		name       string
		resentFrom string
		wait       time.Duration
		wantKept   int
	}{
		{name: "the same client at once", resentFrom: firstClient, wait: 0, wantKept: 1},
		{name: "the same client nearly a window on", resentFrom: firstClient, wait: rateWindow - time.Second, wantKept: 1},
		{name: "the same client a window on", resentFrom: firstClient, wait: rateWindow, wantKept: 2},
		{name: "another client", resentFrom: secondClient, wait: 0, wantKept: 2},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				adapter := adapterOf(firstAdapter, succeeds)
				path := lettersPath(test)
				inbox := New(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller(), adapter)
				taken := fieldsNumbered(0)
				if got := inbox.Receive(context.Background(), taken, offerOf(test), netip.MustParseAddr(firstClient)); !isSent(got) {
					test.Fatalf("Receive = %+v, want it sent", got)
				}
				time.Sleep(testCase.wait)
				if got := inbox.Receive(context.Background(), taken, offerOf(test), netip.MustParseAddr(testCase.resentFrom)); !isSent(got) {
					test.Fatalf("Receive of the letter again = %+v, want it sent", got)
				}
				ctx, stop := context.WithCancel(context.Background())
				ended := startRun(ctx, inbox)
				synctest.Wait()
				stop()
				<-ended
				if kept := journalOf(test, path).letters; len(kept) != testCase.wantKept || adapter.deliveries != testCase.wantKept {
					test.Errorf("the file holds %d letters and %d were delivered; want %d of each", len(kept), adapter.deliveries, testCase.wantKept)
				}
			})
		})
	}
}

// A letter sent again costs its client no rate, so as many other letters as the rate allows are still taken.
func TestAResentLetterCostsNoRate(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		inbox := New(lettersPath(test), slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
		client := netip.MustParseAddr(firstClient)
		for range clientLetters + 1 {
			if got := inbox.Receive(context.Background(), fieldsNumbered(0), offerOf(test), client); !isSent(got) {
				test.Fatalf("Receive of the letter again = %+v, want it sent", got)
			}
		}
		for number := 1; number < clientLetters; number++ {
			if got := inbox.Receive(context.Background(), fieldsNumbered(number), offerOf(test), client); !isSent(got) {
				test.Fatalf("Receive of the letter %d after the resent one = %+v, want it sent", number, got)
			}
		}
	})
}

// A client at its rate that sends its last letter again is told it is kept, not told it writes too much.
func TestAResentLetterIsToldKeptAtTheRate(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		inbox := New(lettersPath(test), slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
		client := netip.MustParseAddr(firstClient)
		for number := range clientLetters {
			if got := inbox.Receive(context.Background(), fieldsNumbered(number), offerOf(test), client); !isSent(got) {
				test.Fatalf("Receive of the letter %d = %+v, want it sent", number, got)
			}
		}
		if got := inbox.Receive(context.Background(), fieldsNumbered(clientLetters-1), offerOf(test), client); !isSent(got) {
			test.Errorf("Receive of the last letter again at the rate = %+v, want it sent", got)
		}
	})
}

// A letter sent several times at once is kept once: the check and the keeping are one step.
func TestALetterSentAtOnceSeveralTimesIsKeptOnce(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := lettersPath(test)
		inbox := New(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
		taken := fieldsNumbered(0)
		var sending sync.WaitGroup
		for range clientLetters {
			sending.Go(func() { expectTaken(test, inbox, taken, netip.MustParseAddr(firstClient)) })
		}
		sending.Wait()
		if kept := journalOf(test, path).letters; len(kept) != 1 {
			test.Errorf("the file holds %d letters, want one", len(kept))
		}
	})
}

// expectTaken fails the test, without ending it, where a letter is not taken.
func expectTaken(test *testing.T, inbox *Inbox, taken letter.Fields, client netip.Addr) {
	if got := inbox.Receive(context.Background(), taken, offerOf(test), client); !isSent(got) {
		test.Errorf("Receive = %+v, want it sent", got)
	}
}

// A running inbox drops a letter once it is more than a year old, at the first day's prune past that.
func TestARunDropsALetterAYearOldAfterADay(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := lettersPath(test)
		inbox := New(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
		start := time.Now()
		ctx, stop := context.WithCancel(context.Background())
		ended := startRun(ctx, inbox)
		if got := inbox.Receive(context.Background(), fieldsNumbered(0), offerOf(test), netip.MustParseAddr(firstClient)); !isSent(got) {
			test.Fatalf("Receive = %+v, want it sent", got)
		}
		time.Sleep(time.Until(start.AddDate(1, 0, 0).Add(-tieMargin)))
		if kept := journalOf(test, path).letters; len(kept) != 1 {
			test.Fatalf("before the year is out the file holds %+v, want the letter", kept)
		}
		time.Sleep(time.Until(start.AddDate(1, 0, 0).Add(aDay + tieMargin)))
		stop()
		<-ended
		if kept := journalOf(test, path).letters; len(kept) != 0 {
			test.Errorf("a day past the year the file holds %+v, want no letter", kept)
		}
	})
}

// A letter the file does not keep costs its client no rate: once the file keeps letters again, as many as the rate
// allows are taken.
func TestALetterNotKeptCostsNoRate(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := lettersPath(test)
		blockFolder(test, path)
		inbox := New(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
		client := netip.MustParseAddr(firstClient)
		for number := range clientLetters + 1 {
			notKept := letter.NotSent{Reason: letter.NotKept}
			if got := inbox.Receive(context.Background(), fieldsNumbered(number), offerOf(test), client); got != letter.Outcome(notKept) {
				test.Fatalf("Receive of the letter %d = %+v, want %+v", number, got, notKept)
			}
		}
		if err := os.Remove(filepath.Dir(path)); err != nil {
			test.Fatalf("clear the letters' folder's place: %v", err)
		}
		for number := range clientLetters {
			if got := inbox.Receive(context.Background(), fieldsNumbered(number), offerOf(test), client); !isSent(got) {
				test.Fatalf("Receive of the letter %d once the file keeps = %+v, want it sent", number, got)
			}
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

// A client writes five letters in ten minutes and the clients of one allocation fifteen together, and many
// allocations more, as everyone's ceiling stands far above them; an IPv6 client is its /64; a client may write again
// once its letters are ten minutes old. A letter past a rate is told as too many, and none is kept for it.
func TestTheRatesHoldEachClientAndEachAllocation(test *testing.T) {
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
		{name: "an IPv4 allocation's fifteenth", earlier: clientsOf(oneIPv4Allocation, 14), wait: 0, last: lastOfIPv4Allocation, want: true},
		{name: "an IPv4 allocation's sixteenth", earlier: clientsOf(oneIPv4Allocation, 15), wait: 0, last: lastOfIPv4Allocation, want: false},
		{name: "an IPv6 allocation's sixteenth", earlier: clientsOf(oneIPv6Allocation, 15), wait: 0, last: lastOfIPv6Allocation, want: false},
		{name: "a first from another allocation", earlier: clientsOf(oneIPv6Allocation, 15), wait: 0, last: secondClient, want: true},
		{name: "a fifty-first from as many allocations", earlier: clientsOf(ownAllocations, 50), wait: 0, last: secondClient, want: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				inbox := New(lettersPath(test), slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
				for number, client := range testCase.earlier {
					if got := inbox.Receive(context.Background(), fieldsNumbered(number), offerOf(test), netip.MustParseAddr(client)); !isSent(got) {
						test.Fatalf("Receive from %s = %+v, want it sent", client, got)
					}
				}
				time.Sleep(testCase.wait)
				got := inbox.Receive(context.Background(), fieldsNumbered(len(testCase.earlier)), offerOf(test), netip.MustParseAddr(testCase.last))
				if isSent(got) != testCase.want || (!testCase.want && got != letter.Outcome(letter.NotSent{Reason: letter.TooMany})) {
					test.Errorf("Receive from %s after %v = %+v; want it sent: %t, else too many", testCase.last, testCase.earlier, got, testCase.want)
				}
			})
		})
	}
}

// The messages the cap on one wording is tested with: one wording, the same in other case and spaces, the same with
// other punctuation, and another
const (
	oneWording            = "We have a role for you."
	sameWordingOtherwise  = "  WE have a\n role   for YOU.  "
	samePunctuatedAnother = "We have a role for you!"
	otherWording          = "We have another role."
)

// The code points a test hides in a message: a space no one sees, and a Cyrillic а, which looks like a Latin a
const (
	zeroWidthSpace = 0x200B
	cyrillicA      = 0x0430
)

// Letters of one wording, their letters and digits alone, are taken three in an hour from all clients together: the
// fourth from any other client is told as too many, whatever its case, spaces, punctuation or characters no one sees,
// a letter of other words is taken, and an hour on the wording is taken again. A letter that looks alike, a Cyrillic
// а for a Latin a, is another wording, as the cap is built to stop a pasted flood alone.
func TestTheCapHoldsLettersOfOneWording(test *testing.T) {
	cases := []struct {
		name string
		wait time.Duration
		last string
		want bool
	}{
		{name: "a fourth of one wording", wait: 0, last: oneWording, want: false},
		{name: "a fourth of one wording in other case and spaces", wait: 0, last: sameWordingOtherwise, want: false},
		{name: "a fourth of one wording with other punctuation", wait: 0, last: samePunctuatedAnother, want: false},
		{name: "a fourth of one wording with a space no one sees", wait: 0, last: oneWording + string(rune(zeroWidthSpace)), want: false},
		{name: "a letter that looks alike", wait: 0, last: strings.Replace(oneWording, "a", string(rune(cyrillicA)), 1), want: true},
		{name: "a letter of other words", wait: 0, last: otherWording, want: true},
		{name: "a fourth of one wording an hour on", wait: identicalWindow, last: oneWording, want: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				inbox := New(lettersPath(test), slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
				senders := clientsOf(ownAllocations, identicalLetters+1)
				fields := fieldsOfARole()
				fields.Message = oneWording
				for _, sender := range senders[:identicalLetters] {
					if got := inbox.Receive(context.Background(), fields, offerOf(test), netip.MustParseAddr(sender)); !isSent(got) {
						test.Fatalf("Receive from %s = %+v, want it sent", sender, got)
					}
				}
				time.Sleep(testCase.wait)
				fields.Message = testCase.last
				got := inbox.Receive(context.Background(), fields, offerOf(test), netip.MustParseAddr(senders[identicalLetters]))
				if isSent(got) != testCase.want || (!testCase.want && got != letter.Outcome(letter.NotSent{Reason: letter.TooMany})) {
					test.Errorf("Receive of %q after %d of %q = %+v; want it sent: %t, else too many", testCase.last,
						identicalLetters, oneWording, got, testCase.want)
				}
			})
		})
	}
}

// Letters from everyone together are taken three hundred an hour, each client and allocation within its own rates, as
// a site broken into names any client it likes: the next, a minute short of the hour, is told as too many and alerts
// once, at Error and to the owner, a second refused alerts no more, and once the hour is out a letter is taken again.
func TestTheCeilingHoldsLettersFromEveryone(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		logged, teller := fixtures.ErrorCounter{Count: &atomic.Int32{}}, fixtures.NewRecordedTeller()
		inbox := New(lettersPath(test), slog.New(logged), teller)
		senders := clientsOf(manyAllocations, everyoneLetters+2)
		for number, sender := range senders[:everyoneLetters] {
			if got := inbox.Receive(context.Background(), fieldsNumbered(number), offerOf(test), netip.MustParseAddr(sender)); !isSent(got) {
				test.Fatalf("Receive of the letter %d from %s = %+v, want it sent", number, sender, got)
			}
		}
		time.Sleep(ceilingWindow - time.Minute)
		refused := []letter.Outcome{}
		for number := everyoneLetters; number < len(senders); number++ {
			refused = append(refused, inbox.Receive(context.Background(), fieldsNumbered(number), offerOf(test), netip.MustParseAddr(senders[number])))
		}
		alerts := logged.Count.Load()
		time.Sleep(time.Minute)
		later := inbox.Receive(context.Background(), fieldsNumbered(len(senders)), offerOf(test), netip.MustParseAddr(senders[0]))
		tooMany := letter.Outcome(letter.NotSent{Reason: letter.TooMany})
		told := []fixtures.Telling{{Way: fixtures.ToldOnce, Key: "letters-ceiling"}}
		if !slices.Equal(refused, []letter.Outcome{tooMany, tooMany}) || alerts != 1 || !slices.Equal(teller.Tellings(), told) || !isSent(later) {
			test.Errorf("past the ceiling = %+v with %d alerts and the owner told %+v, an hour on %+v; "+
				"want too many twice, one alert, %+v, then sent", refused, alerts, teller.Tellings(), later, told)
		}
	})
}

// clientsOf are as many addresses as a format writes for the numbers from one, no two of one client.
func clientsOf(addressFormat string, count int) []string {
	clients := []string{}
	for number := range count {
		clients = append(clients, fmt.Sprintf(addressFormat, number+1))
	}
	return clients
}
