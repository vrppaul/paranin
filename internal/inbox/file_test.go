package inbox

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vrppaul/paranin/internal/fixtures"
)

// The ids of the letters a test of the journal keeps
const (
	firstLetter  = "FIRSTLETTER"
	secondLetter = "SECONDLETTER"
	thirdLetter  = "THIRDLETTER"
	oldLetter    = "OLDLETTER"
)

// A journal of letters alone, as one was written before marks were appended to it: a letter waiting for two adapters,
// and one delivered by both, whose line names no adapter
const letterOnlyJournal = `{"id":"OLDLETTERFIRST","at":"2026-11-30T10:00:00Z","letter":{"source":"web","mail":"jane@example.test","name":"Jane","message":"Hello"},"pending":["first","second"]}
{"id":"OLDLETTERSECOND","at":"2026-11-30T10:00:00Z","letter":{"source":"web","mail":"jane@example.test","name":"Jane","message":"Hello"},"pending":[]}
`

// The ids of the letters of the journal written before marks
const (
	oldWaitingLetter   = "OLDLETTERFIRST"
	oldDeliveredLetter = "OLDLETTERSECOND"
)

// tornLetter is a letter a crash cut short, its line unended.
const tornLetter = `{"id":"SECONDLETTER","at":"2026-12`

// tornMarkOf is a mark of the letter of an id as a crash leaves it, cut one byte past the key that names its kind.
func tornMarkOf(id string) []byte {
	return markLineOf(deliveryMark{ID: id, Adapter: firstAdapter})[:len(markLineStart)+1]
}

// keptAt is a letter of an id that came at a moment, waiting for the adapters named.
func keptAt(test *testing.T, id string, at time.Time, adapters ...string) keptLetter {
	return keptLetter{ID: id, At: at, Letter: letterOf(test, fieldsOfARole()), Pending: adapters}
}

// keepAll keeps each letter in a store, failing the test where one is not kept.
func keepAll(test *testing.T, kept *store, letters ...keptLetter) {
	for _, each := range letters {
		if err := kept.keep(each); err != nil {
			test.Fatalf("keep %s = %v, want it kept", each.ID, err)
		}
	}
}

// markAll marks each delivery in a store, failing the test where one is not marked.
func markAll(test *testing.T, kept *store, marks ...deliveryMark) {
	for _, mark := range marks {
		if err := kept.Delivered(context.Background(), mark.ID, mark.Adapter); err != nil {
			test.Fatalf("Delivered(%s, %s) = %v, want it marked", mark.ID, mark.Adapter, err)
		}
	}
}

// readJournal is what the journal at a path holds.
func readJournal(test *testing.T, path string) []byte {
	journal, err := os.ReadFile(path)
	if err != nil {
		test.Fatalf("read the letters' journal: %v", err)
	}
	return journal
}

// A delivery marked is one line appended to the journal, which leaves every line before it as it was: a mark costs the
// same on a full journal as on an empty one.
func TestAMarkAppendsOneLineAndRewritesNothing(test *testing.T) {
	path := lettersPath(test)
	kept := newStore(path, slog.New(slog.DiscardHandler))
	keepAll(test, kept, keptAt(test, firstLetter, time.Now(), firstAdapter, secondAdapter))
	before := readJournal(test, path)
	markAll(test, kept, deliveryMark{ID: firstLetter, Adapter: firstAdapter})
	after := readJournal(test, path)
	if !bytes.HasPrefix(after, before) || bytes.Count(after[len(before):], []byte{lineEnd}) != 1 {
		test.Errorf("a mark turned the journal %q into %q, want one line appended after it", before, after)
	}
}

// A start replays the journal's letters and marks into what is pending: each adapter waits for the letters no mark of
// its own has taken it out of, as the store that wrote them did.
func TestAReplayLeavesPendingWhatTheMarksLeft(test *testing.T) {
	path := lettersPath(test)
	writer := newStore(path, slog.New(slog.DiscardHandler))
	now := time.Now()
	keepAll(test, writer,
		keptAt(test, firstLetter, now, firstAdapter, secondAdapter),
		keptAt(test, secondLetter, now.Add(time.Second), firstAdapter, secondAdapter),
		keptAt(test, thirdLetter, now.Add(2*time.Second), firstAdapter, secondAdapter))
	markAll(test, writer,
		deliveryMark{ID: firstLetter, Adapter: firstAdapter},
		deliveryMark{ID: secondLetter, Adapter: firstAdapter},
		deliveryMark{ID: secondLetter, Adapter: secondAdapter})
	reader := newStore(path, slog.New(slog.DiscardHandler))
	if _, err := reader.load(context.Background()); err != nil {
		test.Fatalf("load = %v, want the journal replayed", err)
	}
	wantFirst, wantSecond := []string{thirdLetter}, []string{firstLetter, thirdLetter}
	if !slices.Equal(reader.Pending(firstAdapter), wantFirst) || !slices.Equal(reader.Pending(secondAdapter), wantSecond) ||
		!slices.Equal(writer.Pending(firstAdapter), wantFirst) || !slices.Equal(writer.Pending(secondAdapter), wantSecond) {
		test.Errorf("the replay leaves pending %q and %q, the writer %q and %q; want %q and %q", reader.Pending(firstAdapter),
			reader.Pending(secondAdapter), writer.Pending(firstAdapter), writer.Pending(secondAdapter), wantFirst, wantSecond)
	}
}

// A mark a crash cut short marks nothing: its letter stays pending for the next start to deliver again, and the line
// is logged as an error, never passed over in silence.
func TestATornMarkLeavesItsLetterPendingAndIsLogged(test *testing.T) {
	path := lettersPath(test)
	keepAll(test, newStore(path, slog.New(slog.DiscardHandler)), keptAt(test, firstLetter, time.Now(), firstAdapter))
	appendTo(test, path, tornMarkOf(firstLetter))
	logged := fixtures.ErrorCounter{Count: &atomic.Int32{}}
	reader := newStore(path, slog.New(logged))
	if _, err := reader.load(context.Background()); err != nil {
		test.Fatalf("load = %v, want the journal replayed", err)
	}
	if pending := reader.Pending(firstAdapter); !slices.Equal(pending, []string{firstLetter}) || logged.Count.Load() == 0 {
		test.Errorf("after a torn mark %q are pending and %d errors logged; want %q and some", pending, logged.Count.Load(),
			[]string{firstLetter})
	}
}

// A prune writes the journal anew with exactly the letters of the last year, each waiting for what its marks left and
// with no mark line, so it frees what the marks and the old letters took; the old letters leave what is pending.
func TestAPruneKeepsTheLettersOfTheYearAndFoldsTheMarks(test *testing.T) {
	path := lettersPath(test)
	kept := newStore(path, slog.New(slog.DiscardHandler))
	now := time.Now()
	since := now.AddDate(-keptYears, 0, 0)
	keepAll(test, kept,
		keptAt(test, oldLetter, since.Add(-time.Hour), firstAdapter),
		keptAt(test, firstLetter, now, firstAdapter, secondAdapter),
		keptAt(test, secondLetter, now.Add(time.Second), firstAdapter))
	markAll(test, kept,
		deliveryMark{ID: firstLetter, Adapter: firstAdapter},
		deliveryMark{ID: secondLetter, Adapter: firstAdapter})
	before := readJournal(test, path)
	if err := kept.compact(context.Background(), since); err != nil {
		test.Fatalf("compact = %v, want the journal written anew", err)
	}
	after := readJournal(test, path)
	written := journalOf(test, path)
	ids := []string{}
	for _, each := range written.letters {
		ids = append(ids, each.ID)
	}
	if !slices.Equal(ids, []string{firstLetter, secondLetter}) || len(written.marks) != 0 || len(after) >= len(before) ||
		!slices.Equal(written.letters[0].Pending, []string{secondAdapter}) || len(written.letters[1].Pending) != 0 {
		test.Errorf("the prune turned the journal %q into %q; want the two letters of the year alone, one waiting for %q",
			before, after, secondAdapter)
	}
	if pending := kept.Pending(firstAdapter); len(pending) != 0 {
		test.Errorf("after the prune %q wait for %q, want none", pending, firstAdapter)
	}
}

// A prune drops a mark a crash cut short, which holds nothing for the owner to read, and keeps a letter a crash cut
// short, which the owner reads.
func TestAPruneDropsATornMarkAndKeepsATornLetter(test *testing.T) {
	path := lettersPath(test)
	kept := newStore(path, slog.New(slog.DiscardHandler))
	keepAll(test, kept, keptAt(test, firstLetter, time.Now(), firstAdapter))
	letterLine := readJournal(test, path)
	appendTo(test, path, slices.Concat(tornMarkOf(firstLetter), []byte{lineEnd}, []byte(tornLetter), []byte{lineEnd}))
	if err := kept.compact(context.Background(), time.Now().AddDate(-keptYears, 0, 0)); err != nil {
		test.Fatalf("compact = %v, want the journal written anew", err)
	}
	want := slices.Concat(letterLine, []byte(tornLetter), []byte{lineEnd})
	if after := readJournal(test, path); !bytes.Equal(after, want) {
		test.Errorf("the prune left the journal %q, want %q", after, want)
	}
}

// A journal written before marks were appended to it loads as it stands, each letter waiting for what its line names,
// and is neither rewritten by the load nor by a mark, which is appended after it.
func TestAJournalOfLettersAloneLoadsUnchanged(test *testing.T) {
	folder := test.TempDir()
	path := filepath.Join(folder, lettersFile)
	fixtures.WriteIn(test, folder, lettersFile, letterOnlyJournal)
	reader := newStore(path, slog.New(slog.DiscardHandler))
	if _, err := reader.load(context.Background()); err != nil {
		test.Fatalf("load = %v, want the journal replayed", err)
	}
	want := []string{oldWaitingLetter}
	if !slices.Equal(reader.Pending(firstAdapter), want) || !slices.Equal(reader.Pending(secondAdapter), want) {
		test.Fatalf("the old journal leaves pending %q and %q, want %q for each", reader.Pending(firstAdapter),
			reader.Pending(secondAdapter), want)
	}
	if loaded := readJournal(test, path); string(loaded) != letterOnlyJournal {
		test.Fatalf("the load turned the journal into %q, want it as it stood", loaded)
	}
	mark := deliveryMark{ID: oldWaitingLetter, Adapter: firstAdapter}
	markAll(test, reader, mark)
	if marked, wantMarked := readJournal(test, path), letterOnlyJournal+string(markLineOf(mark)); string(marked) != wantMarked {
		test.Errorf("after a mark the journal holds %q, want %q", marked, wantMarked)
	}
}

// A journal at its bound still takes every mark of the letters it holds, though it refuses another letter.
func TestAFullJournalStillTakesEveryMarkOfItsLetters(test *testing.T) {
	path := lettersPath(test)
	now := time.Now()
	held := []keptLetter{
		keptAt(test, firstLetter, now, firstAdapter, secondAdapter),
		keptAt(test, secondLetter, now, firstAdapter, secondAdapter),
		keptAt(test, thirdLetter, now, firstAdapter, secondAdapter),
	}
	lettersSize := 0
	for _, each := range held {
		line, err := lineOf(each)
		if err != nil {
			test.Fatalf("lineOf(%s) = %v", each.ID, err)
		}
		lettersSize += len(line)
	}
	fillFileTo(test, path, fileBound-int64(lettersSize))
	kept := newStore(path, slog.New(slog.DiscardHandler))
	keepAll(test, kept, held...)
	if err := kept.keep(keptAt(test, oldLetter, now, firstAdapter)); !errors.Is(err, errFull) {
		test.Fatalf("keep past the bound = %v, want %v", err, errFull)
	}
	for _, each := range held {
		markAll(test, kept, deliveryMark{ID: each.ID, Adapter: firstAdapter}, deliveryMark{ID: each.ID, Adapter: secondAdapter})
	}
	if pending := slices.Concat(kept.Pending(firstAdapter), kept.Pending(secondAdapter)); len(pending) != 0 {
		test.Errorf("after every mark %q are pending, want none", pending)
	}
}
