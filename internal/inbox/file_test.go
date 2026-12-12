package inbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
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
		if err := kept.keep(context.Background(), each); err != nil {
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
	kept := newStore(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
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
	writer := newStore(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
	now := time.Now()
	keepAll(test, writer,
		keptAt(test, firstLetter, now, firstAdapter, secondAdapter),
		keptAt(test, secondLetter, now.Add(time.Second), firstAdapter, secondAdapter),
		keptAt(test, thirdLetter, now.Add(2*time.Second), firstAdapter, secondAdapter))
	markAll(test, writer,
		deliveryMark{ID: firstLetter, Adapter: firstAdapter},
		deliveryMark{ID: secondLetter, Adapter: firstAdapter},
		deliveryMark{ID: secondLetter, Adapter: secondAdapter})
	reader := newStore(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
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
	keepAll(test, newStore(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller()), keptAt(test, firstLetter, time.Now(), firstAdapter))
	appendTo(test, path, tornMarkOf(firstLetter))
	logged := fixtures.ErrorCounter{Count: &atomic.Int32{}}
	reader := newStore(path, slog.New(logged), fixtures.NewRecordedTeller())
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
	kept := newStore(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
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
	if err := kept.compact(context.Background(), since, noBounds()); err != nil {
		test.Fatalf("compact = %v, want the journal written anew", err)
	}
	after := readJournal(test, path)
	written := journalOf(test, path)
	ids := []string{}
	for _, each := range written.letters {
		ids = append(ids, each.ID)
	}
	deliveredByFirst := []string{firstAdapter}
	if !slices.Equal(ids, []string{firstLetter, secondLetter}) || len(written.marks) != 0 || len(after) >= len(before) ||
		!slices.Equal(written.letters[0].Pending, []string{secondAdapter}) || len(written.letters[1].Pending) != 0 ||
		!slices.Equal(written.letters[0].DeliveredBy, deliveredByFirst) || !slices.Equal(written.letters[1].DeliveredBy, deliveredByFirst) {
		test.Errorf("the prune turned the journal %q into %q; want the two letters of the year alone, one waiting for %q, "+
			"each delivered by %q", before, after, secondAdapter, firstAdapter)
	}
	if pending := kept.Pending(firstAdapter); len(pending) != 0 {
		test.Errorf("after the prune %q wait for %q, want none", pending, firstAdapter)
	}
}

// A prune drops a mark a crash cut short, which holds nothing for the owner to read, and keeps a letter a crash cut
// short, which the owner reads.
func TestAPruneDropsATornMarkAndKeepsATornLetter(test *testing.T) {
	path := lettersPath(test)
	kept := newStore(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
	keepAll(test, kept, keptAt(test, firstLetter, time.Now(), firstAdapter))
	letterLine := readJournal(test, path)
	appendTo(test, path, slices.Concat(tornMarkOf(firstLetter), []byte{lineEnd}, []byte(tornLetter), []byte{lineEnd}))
	if err := kept.compact(context.Background(), time.Now().AddDate(-keptYears, 0, 0), noBounds()); err != nil {
		test.Fatalf("compact = %v, want the journal written anew", err)
	}
	want := slices.Concat(letterLine, []byte(tornLetter), []byte{lineEnd})
	if after := readJournal(test, path); !bytes.Equal(after, want) {
		test.Errorf("the prune left the journal %q, want %q", after, want)
	}
}

// keptSaying is a letter of an id waiting for the first adapter, its message its own words, so a letter read back is
// told from another.
func keptSaying(test *testing.T, id, message string) keptLetter {
	fields := fieldsOfARole()
	fields.Message = message
	return keptLetter{ID: id, At: time.Now(), Letter: letterOf(test, fields), Pending: []string{firstAdapter}, DeliveredBy: nil}
}

// findsAsKept fails the test where a store does not find a letter as it was kept, for the first adapter.
func findsAsKept(test *testing.T, kept *store, letter keptLetter, when string) {
	test.Helper()
	if found, isFound := kept.Find(context.Background(), letter.ID, firstAdapter); !isFound || !reflect.DeepEqual(found, letter.Letter) {
		test.Errorf("%s, Find(%s) = %+v, %t; want %+v", when, letter.ID, found, isFound, letter.Letter)
	}
}

// A worker finds the letter it delivers as it was kept, read from the journal where its line lies: after a line a crash
// cut short, which the next line is set apart from; after a compaction moves its line; and after a fresh load.
func TestAWorkerFindsTheLetterAsKeptWhereverItsLineLies(test *testing.T) {
	path := lettersPath(test)
	if err := os.MkdirAll(filepath.Dir(path), folderMode); err != nil {
		test.Fatalf("make the letters' folder: %v", err)
	}
	if err := os.WriteFile(path, []byte(tornLetter), fileMode); err != nil {
		test.Fatalf("write a torn letter: %v", err)
	}
	kept := loaded(test, path)
	first, second := keptSaying(test, firstLetter, "The first letter's words."), keptSaying(test, secondLetter, "The second's.")
	keepAll(test, kept, first)
	findsAsKept(test, kept, first, "after a torn line")
	if fresh := loaded(test, path); !sameIndex(kept.index, fresh.index) {
		test.Errorf("after a torn line the store's index is %+v, a load builds %+v", kept.index, fresh.index)
	}
	keepAll(test, kept, second)
	markAll(test, kept, deliveryMark{ID: first.ID, Adapter: firstAdapter})
	if err := kept.compact(context.Background(), time.Now().AddDate(-keptYears, 0, 0), noBounds()); err != nil {
		test.Fatalf("compact = %v, want the journal written anew", err)
	}
	findsAsKept(test, kept, second, "after a compaction")
	findsAsKept(test, loaded(test, path), second, "after a load")
	if _, isFound := kept.Find(context.Background(), first.ID, firstAdapter); isFound {
		test.Errorf("Find(%s) of a letter delivered found it, want none", first.ID)
	}
}

// A letter whose line cannot be read as its delivery comes is found as none, so it waits for the next start, and the
// owner is told.
func TestALetterUnreadAsItsDeliveryComesIsToldTheOwner(test *testing.T) {
	path := lettersPath(test)
	teller := fixtures.NewRecordedTeller()
	kept := newStore(path, slog.New(slog.DiscardHandler), teller)
	if _, err := kept.load(context.Background()); err != nil {
		test.Fatalf("load = %v, want an empty journal", err)
	}
	keepAll(test, kept, keptAt(test, firstLetter, time.Now(), firstAdapter))
	if err := os.Truncate(path, 0); err != nil {
		test.Fatalf("empty the letters' journal: %v", err)
	}
	_, isFound := kept.Find(context.Background(), firstLetter, firstAdapter)
	told := []fixtures.Telling{{Way: fixtures.ToldOnce, Key: "letter-unread"}}
	if isFound || !slices.Equal(teller.Tellings(), told) {
		test.Errorf("Find of a letter whose line is gone found it %t and told the owner %+v; want not found and %+v",
			isFound, teller.Tellings(), told)
	}
}

// A journal written before marks were appended to it loads as it stands, each letter waiting for what its line names,
// and is neither rewritten by the load nor by a mark, which is appended after it.
func TestAJournalOfLettersAloneLoadsUnchanged(test *testing.T) {
	folder := test.TempDir()
	path := filepath.Join(folder, lettersFile)
	fixtures.WriteIn(test, folder, lettersFile, letterOnlyJournal)
	reader := newStore(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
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
	kept := newStore(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
	keepAll(test, kept, held...)
	if err := kept.keep(context.Background(), keptAt(test, oldLetter, now, firstAdapter)); !errors.Is(err, errFull) {
		test.Fatalf("keep past the bound = %v, want %v", err, errFull)
	}
	for _, each := range held {
		markAll(test, kept, deliveryMark{ID: each.ID, Adapter: firstAdapter}, deliveryMark{ID: each.ID, Adapter: secondAdapter})
	}
	if pending := slices.Concat(kept.Pending(firstAdapter), kept.Pending(secondAdapter)); len(pending) != 0 {
		test.Errorf("after every mark %q are pending, want none", pending)
	}
}

// How a test writes a letter's line straight into a journal: its id, what it still waits for as JSON, who delivered
// it, and a message of as many bytes as asked, which no Read would take, so a few lines fill the journal; the ids of a
// journal of many letters; how many fill it, each a twentieth of its bound; and the id of the letter kept on the full
// journal
const (
	writtenLetterFormat = `{"id":%q,"at":"2026-12-05T10:00:00Z","letter":{"source":"web","mail":"jane@example.test","message":%q},"pending":%s%s}` + "\n"
	waitingForFirst     = `["first"]`
	waitingForNone      = `[]`
	deliveredByFirst    = `,"delivered_by":["first"]`
	deliveredByNone     = ""
	manyLettersFormat   = "LETTER%02d"
	lettersToFill       = 20
	letterOfAFull       = "FULLJOURNALLETTER"
)

// writtenLetterLine is a letter's line as a test writes it straight into a journal, its message of a size.
func writtenLetterLine(id, pending, deliveredBy string, messageBytes int) string {
	return fmt.Sprintf(writtenLetterFormat, id, strings.Repeat(filler, messageBytes), pending, deliveredBy)
}

// loaded is a store of the journal at a path, the journal loaded.
func loaded(test *testing.T, path string) *store {
	kept := newStore(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
	if _, err := kept.load(context.Background()); err != nil {
		test.Fatalf("load = %v, want the journal replayed", err)
	}
	return kept
}

// A letter kept on a full journal has room made for it: the oldest letters an adapter has delivered and none waits for
// go, as many as leave the journal under its compacted bound, so one compaction makes room for many letters; a letter
// still to deliver stays, however old.
func TestAFullJournalDropsItsOldestDeliveredLetters(test *testing.T) {
	folder := test.TempDir()
	path := filepath.Join(folder, lettersFile)
	journal := writtenLetterLine(firstLetter, waitingForFirst, deliveredByNone, 0)
	ids := []string{firstLetter}
	for number := range lettersToFill {
		id := fmt.Sprintf(manyLettersFormat, number)
		journal += writtenLetterLine(id, waitingForNone, deliveredByFirst, fileBound/lettersToFill)
		ids = append(ids, id)
	}
	fixtures.WriteIn(test, folder, lettersFile, journal)
	kept := loaded(test, path)
	keepAll(test, kept, keptAt(test, letterOfAFull, time.Now(), firstAdapter))
	written := journalOf(test, path)
	keptIDs := []string{}
	for _, each := range written.letters {
		keptIDs = append(keptIDs, each.ID)
	}
	// a twentieth of the bound each, three of the oldest delivered take the journal under nine tenths of it
	want := slices.Concat(ids[:1], ids[4:], []string{letterOfAFull})
	if size := int64(len(readJournal(test, path))); !slices.Equal(keptIDs, want) || size > compactedBound+fileBound/lettersToFill {
		test.Errorf("the full journal kept %q in %d bytes; want %q within %d", keptIDs, size, want, compactedBound)
	}
}

// A full journal of letters still to deliver refuses a letter without being written anew while what has been delivered
// would free too little, its marks appended and kept as they stand; once enough has been delivered, one compaction
// drops what was, folds the marks, and makes room, every letter still to deliver kept.
func TestAFullJournalCompactsOnceEnoughIsDelivered(test *testing.T) {
	folder := test.TempDir()
	path := filepath.Join(folder, lettersFile)
	journal, ids := "", []string{}
	for number := range lettersToFill {
		id := fmt.Sprintf(manyLettersFormat, number)
		journal += writtenLetterLine(id, waitingForFirst, deliveredByNone, fileBound/lettersToFill)
		ids = append(ids, id)
	}
	fixtures.WriteIn(test, folder, lettersFile, journal)
	kept := loaded(test, path)
	firstMark := deliveryMark{ID: ids[0], Adapter: firstAdapter}
	firstErr := kept.keep(context.Background(), keptAt(test, firstLetter, time.Now(), firstAdapter))
	markAll(test, kept, firstMark)
	secondErr := kept.keep(context.Background(), keptAt(test, secondLetter, time.Now(), firstAdapter))
	afterTooLittle := readJournal(test, path)
	// three of a twentieth of the bound each free more than the tenth a compaction for room asks
	markAll(test, kept, deliveryMark{ID: ids[1], Adapter: firstAdapter}, deliveryMark{ID: ids[2], Adapter: firstAdapter})
	thirdErr := kept.keep(context.Background(), keptAt(test, letterOfAFull, time.Now(), firstAdapter))
	if !errors.Is(firstErr, errFull) || !errors.Is(secondErr, errFull) || string(afterTooLittle) != journal+string(markLineOf(firstMark)) {
		test.Fatalf("keep on a full journal = %v, then after too little was delivered %v, the journal changed past its mark: %t; "+
			"want %v twice and the journal as it stood", firstErr, secondErr, string(afterTooLittle) != journal+string(markLineOf(firstMark)), errFull)
	}
	written := journalOf(test, path)
	keptIDs := []string{}
	for _, each := range written.letters {
		keptIDs = append(keptIDs, each.ID)
	}
	mustStay := append(slices.Clone(ids[3:]), letterOfAFull)
	if thirdErr != nil || len(written.marks) != 0 || slices.ContainsFunc(mustStay, func(id string) bool { return !slices.Contains(keptIDs, id) }) {
		test.Errorf("keep once enough was delivered = %v, the journal holding %q and %d marks; want it kept after every "+
			"letter still to deliver, %q, and no mark", thirdErr, keptIDs, len(written.marks), ids[3:])
	}
}

// A full journal of letters still to deliver drops none of them, and refuses the letter it has no room for.
func TestAFullJournalOfLettersToDeliverRefusesALetter(test *testing.T) {
	folder := test.TempDir()
	path := filepath.Join(folder, lettersFile)
	journal := writtenLetterLine(firstLetter, waitingForFirst, deliveredByNone, fileBound/2) +
		writtenLetterLine(secondLetter, waitingForFirst, deliveredByNone, fileBound/2)
	fixtures.WriteIn(test, folder, lettersFile, journal)
	kept := loaded(test, path)
	err := kept.keep(context.Background(), keptAt(test, letterOfAFull, time.Now(), firstAdapter))
	if after := readJournal(test, path); !errors.Is(err, errFull) || string(after) != journal {
		test.Errorf("keep on a journal full of letters to deliver = %v, the journal changed: %t; want %v and it unchanged",
			err, string(after) != journal, errFull)
	}
}

// A letter kept while no adapter ran waits for none, and none delivered it: a full journal never takes it for
// delivered. Where a delivered letter makes room, the older letter no adapter delivered stays as the delivered one
// goes; where none does, the letter there is no room for is refused.
func TestAFullJournalDropsNoLetterNoAdapterDelivered(test *testing.T) {
	cases := []struct {
		name        string
		second      string
		wantRefused bool
		wantIDs     []string
	}{
		{
			name: "beside a delivered letter", second: deliveredByFirst, wantRefused: false,
			wantIDs: []string{firstLetter, letterOfAFull},
		},
		{
			name: "beside another none delivered", second: deliveredByNone, wantRefused: true,
			wantIDs: []string{firstLetter, secondLetter},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := test.TempDir()
			path := filepath.Join(folder, lettersFile)
			journal := writtenLetterLine(firstLetter, waitingForNone, deliveredByNone, fileBound/2) +
				writtenLetterLine(secondLetter, waitingForNone, testCase.second, fileBound/2)
			fixtures.WriteIn(test, folder, lettersFile, journal)
			kept := loaded(test, path)
			err := kept.keep(context.Background(), keptAt(test, letterOfAFull, time.Now()))
			keptIDs := []string{}
			for _, each := range journalOf(test, path).letters {
				keptIDs = append(keptIDs, each.ID)
			}
			if errors.Is(err, errFull) != testCase.wantRefused || !slices.Equal(keptIDs, testCase.wantIDs) {
				test.Errorf("keep on a full journal = %v, which holds %q; want refused: %t, and %q", err, keptIDs,
					testCase.wantRefused, testCase.wantIDs)
			}
		})
	}
}

// countedLetterFormat is the id of a letter of a journal that holds as many letters as it may, by its place.
const countedLetterFormat = "COUNTED%05d"

// A journal that holds as many letters as it may, however few bytes, is full: a letter kept on it has room made by
// dropping its oldest delivered letters down to nine tenths of the count, the rest kept in order; where every letter
// still waits for an adapter, the letter is refused and the journal stays as it stood.
func TestAJournalOfTheMostLettersIsFull(test *testing.T) {
	cases := []struct {
		name        string
		pending     string
		deliveredBy string
		wantRefused bool
		wantFirst   int
	}{
		{name: "of delivered letters", pending: waitingForNone, deliveredBy: deliveredByFirst, wantRefused: false, wantFirst: lettersHeld - compactedLetters},
		{name: "of letters to deliver", pending: waitingForFirst, deliveredBy: deliveredByNone, wantRefused: true, wantFirst: 0},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := test.TempDir()
			path := filepath.Join(folder, lettersFile)
			var journal strings.Builder
			for place := range lettersHeld {
				journal.WriteString(writtenLetterLine(fmt.Sprintf(countedLetterFormat, place), testCase.pending, testCase.deliveredBy, 0))
			}
			fixtures.WriteIn(test, folder, lettersFile, journal.String())
			kept := loaded(test, path)
			err := kept.keep(context.Background(), keptAt(test, letterOfAFull, time.Now(), firstAdapter))
			letters := journalOf(test, path).letters
			if errors.Is(err, errFull) != testCase.wantRefused || letters[0].ID != fmt.Sprintf(countedLetterFormat, testCase.wantFirst) {
				test.Errorf("keep on a journal of %d letters = %v, it then holding %d, the first %s; want refused: %t, the "+
					"first of the place %d", lettersHeld, err, len(letters), letters[0].ID, testCase.wantRefused, testCase.wantFirst)
			}
		})
	}
}
