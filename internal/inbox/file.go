package inbox

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/vrppaul/paranin/internal/alert"
	"github.com/vrppaul/paranin/internal/atomicfile"
	"github.com/vrppaul/paranin/internal/letter"
)

// The most bytes the letters' journal holds, its marks counted, so a flood never fills the disk. A letter of the
// longest takes some 31 kB, each character of its message one JSON escapes in six bytes, as it does <, so the journal
// holds two thousand of those and many times more of real mail. A letter that would pass it has room made by dropping
// the oldest letters an adapter has delivered and none waits for, as the owner decided; where those free too little,
// it is told as not kept, and no letter still to deliver, or one no adapter ever delivered, is dropped.
//
// A mark is never refused for size, since a delivery left unmarked is made again at each start. The journal passes its
// bound by the marks of the letters it holds at most, a line of some 70 bytes for each adapter a letter waits for:
// about 0.3 MB, half a percent, for two adapters at the bound of the longest letters, some tens of megabytes of the
// shortest, never the disk; and only until a compaction folds the marks into their letters, whose lines then take
// barely more bytes than they did.
const fileBound = 64 << 20

// lettersHeld is the most letters the journal holds, so its index in memory stays small: at some 228 bytes a letter,
// some 3.7 MB of index, and seven and a half times the longest letters the byte bound takes, far more than real mail
// brings. A letter past it has room made as one past the byte bound has.
const lettersHeld = 16 << 10

// How many bytes, and letters, a compaction to make room leaves the journal at most: nine tenths of its bounds, so a
// full journal is written anew once for many letters, never for each.
const (
	compactedBound   = fileBound / 10 * 9
	compactedLetters = lettersHeld / 10 * 9
)

// unbounded is a bound that holds nothing back: a mark's append's, and a daily prune's.
const unbounded = math.MaxInt64

// journalBounds are how many bytes, and letters, a compaction leaves the journal at most.
type journalBounds struct {
	bytes   int64
	letters int
}

// roomBounds are the bounds a compaction to make room leaves the journal within.
func roomBounds() journalBounds {
	return journalBounds{bytes: compactedBound, letters: compactedLetters}
}

// noBounds are the bounds of a daily prune, which drops letters for their age alone.
func noBounds() journalBounds {
	return journalBounds{bytes: unbounded, letters: math.MaxInt}
}

// markLineStart is how every line markLineOf writes begins, its one key naming its kind: a line cut short that begins
// so held a mark.
const markLineStart = `{"delivered":`

// Who may read the letters, the owner alone, and the folder they are kept in
const (
	fileMode   fs.FileMode = 0o600
	folderMode fs.FileMode = 0o700
)

// How long a letter is kept, in years
const keptYears = 1

// What ends each line of the journal
const lineEnd = '\n'

// What the owner is told, by its key, of a start that finds lines of the journal that do not decode
const (
	undecodedKey     = "letters-journal-undecoded"
	undecodedSummary = "The letters' journal holds broken lines: a letter cut short there never reaches you."
	undecodedAction  = "The errors beside it name each line's letter where they can; read a letter cut short in the journal."
)

// What the owner is told, by its key, of a letter to deliver whose line was not read
const (
	unreadKey     = "letter-unread"
	unreadSummary = "A letter to you could not be read to deliver: it reaches you only after a restart."
	unreadAction  = "The error beside it says why the journal was not read."
)

// errFull is the fault of a letter the journal has no room left for.
var errFull = errors.New("the letters' journal holds as many bytes as it may")

// errNoKind is the fault of a line that records neither kind of the journal's records, or both.
var errNoKind = errors.New("the line records neither a letter nor a delivery, or both")

// journalRecord is what a line of the letters' journal records: a letter kept, or its delivery by an adapter. Each kind
// is told by the key it alone holds, so a reader tells a line's kind without guessing: a letter by "letter", a
// delivery by "delivered".
//
//sumtype:decl
type journalRecord interface {
	recordedInJournal()
}

// keptLetter is a letter as the journal keeps it, one JSON line each: its id, when it came, what it says, the names of
// the adapters that had still to deliver it when the line was written, and of those that had delivered it, which a
// compaction writes from their marks. A line written before deliveries were named names none, and is never taken for
// delivered.
type keptLetter struct {
	ID          string        `json:"id"`
	At          time.Time     `json:"at"`
	Letter      letter.Letter `json:"letter"`
	Pending     []string      `json:"pending"`
	DeliveredBy []string      `json:"delivered_by,omitempty"`
}

func (keptLetter) recordedInJournal() {}

// deliveryMark records that an adapter has delivered the letter of an id.
type deliveryMark struct {
	ID      string `json:"id"`
	Adapter string `json:"adapter"`
}

func (deliveryMark) recordedInJournal() {}

// markedLine is a delivery mark as its line of the journal holds it, under the key that names its kind.
type markedLine struct {
	Delivered deliveryMark `json:"delivered"`
}

// lineKind is the part of a line of the journal that tells its kind: a letter's line holds "letter", a mark's
// "delivered".
type lineKind struct {
	Letter    json.RawMessage `json:"letter"`
	Delivered json.RawMessage `json:"delivered"`
}

// store owns what is pending: the letters' journal, the durable record only the inbox writes, and the index of it in
// memory, built once from the journal at the start and changed as the journal is. A letter kept and a delivery marked
// are each a line appended; a compaction alone writes the journal anew, the daily prune's or that of a full journal.
// Its mutex is held for each change, so a letter kept, a mark and a compaction never meet.
type store struct {
	path    string
	logger  *slog.Logger
	teller  happenings
	writing sync.Mutex
	index   journalIndex
}

func newStore(path string, logger *slog.Logger, teller happenings) *store {
	return &store{path: path, logger: logger, teller: teller, writing: sync.Mutex{}, index: newJournalIndex()}
}

// keep appends a letter to the journal as one line, making the journal and its folder where there are none; where the
// journal holds as many bytes or letters as it may and a compaction would free enough, after one makes room. An error
// where it is not kept, errFull where the journal has no room for it. Where a sync fails after the line is written, the
// reader is told the letter is not sent while the line may stay and be delivered at the next start, the safe side of
// the two.
func (store *store) keep(ctx context.Context, kept keptLetter) error {
	line, err := lineOf(kept)
	if err != nil {
		return err
	}
	store.writing.Lock()
	defer store.writing.Unlock()
	// a journal that holds as many letters as it may is as full as one that holds as many bytes
	var offset int64
	err = errFull
	if len(store.index.letters) < lettersHeld {
		offset, err = store.appendLine(line, fileBound)
	}
	if errors.Is(err, errFull) && store.compactionMakesRoom() {
		if err := store.compactLocked(ctx, time.Time{}, roomBounds()); err != nil {
			return err
		}
		offset, err = store.appendLine(line, fileBound)
	}
	if err != nil {
		return err
	}
	store.index.add(kept, offset, len(line))
	return nil
}

// compactionMakesRoom is whether a compaction for room would take the journal down to its compacted bounds, as its
// index says: a full journal whose letters wait for their adapters refuses a letter without being read. The caller
// holds the lock.
func (store *store) compactionMakesRoom() bool {
	status, err := os.Stat(store.path)
	return err == nil && store.index.makesRoom(status.Size(), roomBounds())
}

// Delivered appends a mark that an adapter has delivered the letter of an id, and takes the adapter out of what the
// letter waits for; nothing is written where the letter does not wait for the adapter, as where a prune has dropped
// it. A mark is one short line, however much the journal holds, and is never refused for size.
func (store *store) Delivered(_ context.Context, id, adapter string) error {
	store.writing.Lock()
	defer store.writing.Unlock()
	if !store.index.waitsFor(id, adapter) {
		return nil
	}
	mark := deliveryMark{ID: id, Adapter: adapter}
	line := markLineOf(mark)
	if _, err := store.appendLine(line, unbounded); err != nil {
		return err
	}
	store.index.mark(mark, len(line))
	return nil
}

// withoutAdapter is the names of the adapters a letter waits for, without one.
func withoutAdapter(pending []string, adapter string) []string {
	return slices.DeleteFunc(slices.Clone(pending), func(name string) bool { return name == adapter })
}

// appendLine appends a line to the journal, making it and its folder where there are none, where the journal stays
// within a bound with the line in, and gives back where the line starts. The line is on the disk once it returns. The
// caller holds the lock.
func (store *store) appendLine(line []byte, bound int64) (int64, error) {
	if err := os.MkdirAll(filepath.Dir(store.path), folderMode); err != nil {
		return 0, fmt.Errorf("make the letters' folder: %w", err)
	}
	// read as well as appended to, so its last byte says whether its last line ends
	file, err := os.OpenFile(store.path, os.O_RDWR|os.O_APPEND|os.O_CREATE, fileMode)
	if err != nil {
		return 0, fmt.Errorf("open the letters' journal: %w", err)
	}
	offset, appendErr := appendWithin(file, line, bound)
	if appendErr == nil {
		// the reader is told a letter is sent once this returns, so the line is on the disk by then
		appendErr = syncFile(file)
	}
	// a close may write the line appended, so a line is kept only once the file closes
	if err := file.Close(); err != nil {
		return 0, errors.Join(appendErr, fmt.Errorf("close the letters' journal: %w", err))
	}
	if appendErr != nil || offset > 0 {
		return offset, appendErr
	}
	// A journal empty before this line may be one this open made, whose entry the folder keeps on the disk only once
	// synced; a journal that held a line stood in the folder before, so an append to it leaves the folder as it was.
	return offset, syncFolder(filepath.Dir(store.path))
}

// syncFile makes a file's bytes durable.
func syncFile(file *os.File) error {
	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync the letters' journal: %w", err)
	}
	return nil
}

// syncFolder makes a folder's entries durable: a file made in it, or renamed over another.
func syncFolder(path string) error {
	folder, err := os.Open(filepath.Clean(path))
	if err != nil {
		return fmt.Errorf("open the letters' folder: %w", err)
	}
	syncErr := folder.Sync()
	if err := errors.Join(syncErr, folder.Close()); err != nil {
		return fmt.Errorf("sync the letters' folder: %w", err)
	}
	return nil
}

// lineOf is a letter as the journal keeps it: one line of JSON.
func lineOf(kept keptLetter) ([]byte, error) {
	line, err := json.Marshal(kept)
	if err != nil {
		return nil, fmt.Errorf("write the letter as JSON: %w", err)
	}
	return append(line, lineEnd), nil
}

// markLineOf is a delivery mark as the journal keeps it: one line of JSON. A mark holds two strings, which always
// encode, so no fault can come of it.
func markLineOf(mark deliveryMark) []byte {
	line, _ := json.Marshal(markedLine{Delivered: mark})
	return append(line, lineEnd)
}

// appendWithin appends a line to a file opened to append to, where the file stays within a bound with it, on a line of
// its own where a crash cut the last one short; it gives back where the line starts, 0 in a file empty before.
func appendWithin(file *os.File, line []byte, bound int64) (int64, error) {
	status, err := file.Stat()
	if err != nil {
		return 0, fmt.Errorf("read the letters' journal's size: %w", err)
	}
	offset := status.Size()
	isEnded, err := endsInLine(file, offset)
	if err != nil {
		return 0, err
	}
	written := line
	if !isEnded {
		written = slices.Concat([]byte{lineEnd}, line)
		offset++
	}
	if status.Size()+int64(len(written)) > bound {
		return 0, errFull
	}
	if _, err := file.Write(written); err != nil {
		return 0, fmt.Errorf("append to the letters' journal: %w", err)
	}
	return offset, nil
}

// endsInLine is whether a file of a size is empty or ends its last line.
func endsInLine(file *os.File, size int64) (bool, error) {
	if size == 0 {
		return true, nil
	}
	last := make([]byte, 1)
	if _, err := file.ReadAt(last, size-1); err != nil {
		return false, fmt.Errorf("read the letters' journal's last byte: %w", err)
	}
	return last[0] == lineEnd, nil
}

// openJournal opens the letters' journal to read, none where there is none; the caller holds the lock and closes it.
func (store *store) openJournal() (*os.File, error) {
	file, err := os.Open(store.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open the letters' journal to read: %w", err)
	}
	return file, nil
}

// scannedKind is the kind of a line of the journal, as a scan tells it.
type scannedKind int

// The kinds of a line: a letter's, a mark's, one a crash cut short that began as a mark's, and any other that does not
// decode, a letter cut short among them
const (
	letterLine scannedKind = iota
	markLine
	cutMarkLine
	unreadLine
)

// scannedLine is a line of the journal as a scan leaves it, its text left on the disk: where it starts, the bytes it
// takes, its kind, and the id of the letter it holds.
type scannedLine struct {
	offset int64
	length int
	kind   scannedKind
	id     string
}

// scannedLetter is a letter as a scan leaves it once every mark is read: what its line holds but its words, which stay
// on the disk, with the marks of its deliveries taken out of what it waits for and named among those that delivered
// it; and whether a mark changed it, so a compaction writes its line anew.
type scannedLetter struct {
	kept     keptLetter
	isMarked bool
}

// scannedJournal is the journal as one pass over its lines reads it, holding no more of it than the index does: its
// lines' places and kinds, its letters by id, and the bytes the marks' lines take.
type scannedJournal struct {
	lines     []scannedLine
	letters   map[string]*scannedLetter
	markBytes int64
}

// scan reads the journal's lines in order, a line at a time: each letter held as scannedLetter holds it, each mark
// taken out of what its letter waits for, a mark of no letter read before it doing nothing. Each line that does not
// decode is logged.
func (store *store) scan(ctx context.Context, journal *os.File) (scannedJournal, error) {
	scanned := scannedJournal{lines: []scannedLine{}, letters: map[string]*scannedLetter{}, markBytes: 0}
	reader := bufio.NewReader(journal)
	var offset int64
	for {
		line, err := reader.ReadBytes(lineEnd)
		if len(line) > 0 {
			store.scanLine(ctx, &scanned, line, offset)
			offset += int64(len(line))
		}
		if errors.Is(err, io.EOF) {
			return scanned, nil
		}
		if err != nil {
			return scanned, fmt.Errorf("read the letters' journal: %w", err)
		}
	}
}

// scanLine takes one line of the journal, which starts at an offset, into what a scan has read.
func (store *store) scanLine(ctx context.Context, scanned *scannedJournal, line []byte, offset int64) {
	placed := scannedLine{offset: offset, length: len(line), kind: unreadLine, id: ""}
	record, isDecoded := store.decode(ctx, line)
	switch recorded := record.(type) {
	case keptLetter:
		placed.kind, placed.id = letterLine, recorded.ID
		recorded.Letter = letter.Letter{}
		scanned.letters[recorded.ID] = &scannedLetter{kept: recorded, isMarked: false}
	case deliveryMark:
		placed.kind = markLine
		scanned.markBytes += int64(len(line))
		if held, isHeld := scanned.letters[recorded.ID]; isHeld {
			markScanned(held, recorded)
		}
	default:
		if !isDecoded && strings.HasPrefix(string(line), markLineStart) {
			placed.kind = cutMarkLine
		}
	}
	scanned.lines = append(scanned.lines, placed)
}

// markScanned takes a delivery out of what a scanned letter waits for, and names its adapter among those that
// delivered it.
func markScanned(held *scannedLetter, mark deliveryMark) {
	held.kept.Pending = withoutAdapter(held.kept.Pending, mark.Adapter)
	held.kept.DeliveredBy = append(slices.Clone(held.kept.DeliveredBy), mark.Adapter)
	held.isMarked = true
}

// readLineAt is a scanned line's text, read from the journal where the scan found it.
func readLineAt(journal *os.File, line scannedLine) ([]byte, error) {
	text := make([]byte, line.length)
	if _, err := journal.ReadAt(text, line.offset); err != nil {
		return nil, fmt.Errorf("read a line of the letters' journal: %w", err)
	}
	return text, nil
}

// load scans the letters' journal once, at the start, into the store's index, and gives back the letters an adapter
// has still to deliver, in the journal's order. Each line that does not decode is logged, all of them counted, and
// the owner told.
func (store *store) load(ctx context.Context) ([]keptLetter, error) {
	store.writing.Lock()
	defer store.writing.Unlock()
	if err := store.clearLeftover(); err != nil {
		return nil, err
	}
	journal, err := store.openJournal()
	if err != nil || journal == nil {
		return []keptLetter{}, err
	}
	scanned, scanErr := store.scan(ctx, journal)
	if err := errors.Join(scanErr, journal.Close()); err != nil {
		return nil, err
	}
	pending := []keptLetter{}
	undecoded := 0
	for _, line := range scanned.lines {
		switch {
		case line.kind == cutMarkLine || line.kind == unreadLine:
			undecoded++
		case line.kind == letterLine && len(scanned.letters[line.id].kept.Pending) > 0:
			pending = append(pending, scanned.letters[line.id].kept)
		}
	}
	store.index = indexOfScan(scanned)
	if undecoded > 0 {
		store.logger.ErrorContext(ctx, "lines of the letters' journal do not decode", slog.Int(keyCount, undecoded))
		store.teller.Once(ctx, alert.Alert{Key: undecodedKey, Summary: undecodedSummary, Action: undecodedAction, Fault: nil})
	}
	return pending, nil
}

// decode reads a line of the journal as what it records, by the key that names its kind. A line that does not decode,
// or holds both kinds or neither, is logged at Error with the id it names where it names one, never passed over in
// silence.
func (store *store) decode(ctx context.Context, line []byte) (journalRecord, bool) {
	var kind lineKind
	err := json.Unmarshal(line, &kind)
	switch {
	case err != nil:
		// a line that is no JSON is logged with its fault below
	case kind.Letter != nil && kind.Delivered == nil:
		var kept keptLetter
		if err = json.Unmarshal(line, &kept); err == nil {
			return kept, true
		}
	case kind.Delivered != nil && kind.Letter == nil:
		var marked markedLine
		if err = json.Unmarshal(line, &marked); err == nil {
			return marked.Delivered, true
		}
	default:
		err = errNoKind
	}
	store.logUndecoded(ctx, line, err)
	return nil, false
}

// keptIdentity is the one part of a letter's line that tells which letter it is.
type keptIdentity struct {
	ID string `json:"id"`
}

// logUndecoded logs a line of the journal that does not decode, with its letter's id where it names one.
func (store *store) logUndecoded(ctx context.Context, line []byte, err error) {
	var identity keptIdentity
	// a line too broken to name its letter has no id to log
	_ = json.Unmarshal(line, &identity)
	store.logger.ErrorContext(ctx, "a line of the letters' journal does not decode",
		slog.String(keyID, identity.ID), slog.Any(keyError, err))
}

// Pending are the ids of the letters an adapter has still to deliver, the oldest first, as the store's index holds
// them once load has replayed the journal.
func (store *store) Pending(adapter string) []string {
	store.writing.Lock()
	defer store.writing.Unlock()
	return store.index.pendingFor(adapter)
}

// Find is the letter of an id that an adapter has still to deliver: the store's index owns what is pending, and a
// worker asks it before each attempt, which reads the letter's line from the journal where the index says it lies. A
// letter that is gone, delivered, or none waits for no adapter; one whose line cannot be read is logged, and found at
// the next start, and told the owner.
func (store *store) Find(ctx context.Context, id, adapter string) (letter.Letter, bool) {
	store.writing.Lock()
	defer store.writing.Unlock()
	held, isWaiting := store.index.waitingLine(id, adapter)
	if !isWaiting {
		return letter.Letter{}, false
	}
	found, err := store.readLetter(held)
	if err != nil {
		store.logger.ErrorContext(ctx, "a letter to deliver was not read from the journal", slog.String(keyID, id), slog.Any(keyError, err))
		store.teller.Once(ctx, alert.Alert{Key: unreadKey, Summary: unreadSummary, Action: unreadAction, Fault: err})
		return letter.Letter{}, false
	}
	return found, true
}

// readLetter reads a letter from the journal where the index says its line lies.
func (store *store) readLetter(held indexedLetter) (letter.Letter, error) {
	journal, err := store.openJournal()
	if err != nil || journal == nil {
		return letter.Letter{}, errors.Join(err, fs.ErrNotExist)
	}
	text, readErr := readLineAt(journal, scannedLine{offset: held.offset, length: int(held.lineBytes), kind: letterLine, id: ""})
	if err := errors.Join(readErr, journal.Close()); err != nil {
		return letter.Letter{}, err
	}
	var kept keptLetter
	if err := json.Unmarshal(text, &kept); err != nil {
		return letter.Letter{}, fmt.Errorf("read a letter of the letters' journal: %w", err)
	}
	return kept.Letter, nil
}

// Refused leaves a letter an adapter refused for good pending in the journal, for the next start, when a mended
// adapter delivers it.
func (store *store) Refused(context.Context, string, string) {}

// compact compacts the journal, dropping the letters that came before a moment, and past them, where it would still
// pass its bounds, its oldest letters an adapter delivered and none waits for: the daily prune, with none.
func (store *store) compact(ctx context.Context, since time.Time, bounds journalBounds) error {
	store.writing.Lock()
	defer store.writing.Unlock()
	return store.compactLocked(ctx, since, bounds)
}

// compactedEntry is a line of the journal as its compaction keeps it: where the scan found it, the letter it holds
// where it holds one, and the bytes it takes in the compacted journal, a marked letter's as written anew.
type compactedEntry struct {
	line   scannedLine
	held   *scannedLetter
	length int
}

// isDroppable is whether a compaction for room may drop the entry: its letter waits for no adapter and one has
// delivered it.
func (entry compactedEntry) isDroppable() bool {
	return entry.held != nil && len(entry.held.kept.Pending) == 0 && len(entry.held.kept.DeliveredBy) > 0
}

// compactLocked writes the journal anew with the letters that came at a moment or after, each with the adapters its
// marks leave it waiting for and those that delivered it, and no mark: the one rewrite of the journal, which frees what
// the marks and the letters dropped took. Where the journal would still pass its bounds, its oldest droppable letters
// go too, until it is within them; no letter still to deliver, or never delivered, goes. A line that reads as nothing
// stays, since it may be a letter a crash cut short, which the owner reads, unless it began as a mark. Nothing is
// written where no line changed. It reads and writes the journal a line at a time, so it holds no more of it than the
// index does. The index is built again from what the journal holds. The caller holds the lock.
func (store *store) compactLocked(ctx context.Context, since time.Time, bounds journalBounds) error {
	journal, err := store.openJournal()
	if err != nil || journal == nil {
		store.index = newJournalIndex()
		return err
	}
	compactErr := store.compactJournal(ctx, journal, since, bounds)
	return errors.Join(compactErr, journal.Close())
}

// compactJournal compacts the journal open to read, as compactLocked says.
func (store *store) compactJournal(ctx context.Context, journal *os.File, since time.Time, bounds journalBounds) error {
	scanned, err := store.scan(ctx, journal)
	if err != nil {
		return err
	}
	entries, err := compactedEntries(journal, scanned, since)
	if err != nil {
		return err
	}
	staying, dropped := withinBounds(entries, bounds)
	isChanged := len(staying) != len(scanned.lines) ||
		slices.ContainsFunc(staying, func(entry compactedEntry) bool { return entry.held != nil && entry.held.isMarked })
	if isChanged {
		if err := store.writeAnew(journal, staying); err != nil {
			return err
		}
	}
	if dropped > 0 {
		store.logger.WarnContext(ctx, "the letters' journal was full: its oldest delivered letters were dropped", slog.Int(keyCount, dropped))
	}
	store.index = indexOfCompacted(staying)
	return nil
}

// compactedEntries are the scanned lines a compaction keeps: none for a mark, nor for a letter that came before a
// moment, nor for a mark a crash cut short, which holds nothing for the owner to read; every letter, and any other
// line as it read, a letter cut short among them.
func compactedEntries(journal *os.File, scanned scannedJournal, since time.Time) ([]compactedEntry, error) {
	entries := []compactedEntry{}
	for _, line := range scanned.lines {
		entry, isKept := keptEntryOf(scanned, line, since)
		if !isKept {
			continue
		}
		if entry.held != nil && entry.held.isMarked {
			written, err := compactedText(journal, entry)
			if err != nil {
				return nil, err
			}
			entry.length = len(written)
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

// keptEntryOf is a scanned line as a compaction keeps it, at the length it read, and whether it keeps it.
func keptEntryOf(scanned scannedJournal, line scannedLine, since time.Time) (compactedEntry, bool) {
	entry := compactedEntry{line: line, held: nil, length: line.length}
	switch line.kind {
	case markLine, cutMarkLine:
		return entry, false
	case letterLine:
		entry.held = scanned.letters[line.id]
		return entry, !entry.held.kept.At.Before(since)
	case unreadLine:
	}
	return entry, true
}

// compactedText is an entry's line as the compacted journal holds it: a marked letter's written anew with what it
// waits for and who delivered it, any other as it read.
func compactedText(journal *os.File, entry compactedEntry) ([]byte, error) {
	text, err := readLineAt(journal, entry.line)
	if err != nil || entry.held == nil || !entry.held.isMarked {
		return text, err
	}
	var rewritten keptLetter
	if err := json.Unmarshal(text, &rewritten); err != nil {
		return nil, fmt.Errorf("read a letter of the letters' journal again: %w", err)
	}
	rewritten.Pending, rewritten.DeliveredBy = entry.held.kept.Pending, entry.held.kept.DeliveredBy
	return lineOf(rewritten)
}

// withinBounds is the compacted journal's entries, the oldest droppable dropped until it is within bounds of bytes and
// letters, and how many it dropped.
func withinBounds(entries []compactedEntry, bounds journalBounds) ([]compactedEntry, int) {
	var size int64
	letters := 0
	for _, entry := range entries {
		size += int64(entry.length)
		if entry.held != nil {
			letters++
		}
	}
	staying, dropped := []compactedEntry{}, 0
	for _, entry := range entries {
		if (size > bounds.bytes || letters > bounds.letters) && entry.isDroppable() {
			size -= int64(entry.length)
			letters--
			dropped++
			continue
		}
		staying = append(staying, entry)
	}
	return staying, dropped
}

// indexOfCompacted is the index of a journal a compaction wrote: its letters' lines as written, and no mark.
func indexOfCompacted(staying []compactedEntry) journalIndex {
	index := newJournalIndex()
	var offset int64
	for _, entry := range staying {
		if entry.held != nil {
			index.add(entry.held.kept, offset, entry.length)
		}
		offset += int64(entry.length)
	}
	return index
}

// writeAnew writes the letters' journal anew whole from the entries that stay, a line at a time, read from the
// journal open to read, so a crash leaves it as it was or as written.
func (store *store) writeAnew(journal *os.File, staying []compactedEntry) error {
	folder, err := os.OpenRoot(filepath.Dir(store.path))
	if err != nil {
		return fmt.Errorf("open the letters' folder to write the journal in: %w", err)
	}
	written, err := atomicfile.Create(folder, filepath.Base(store.path), fileMode)
	if err != nil {
		return errors.Join(err, folder.Close())
	}
	writeErr := writeEntries(written, journal, staying)
	if writeErr != nil {
		writeErr = errors.Join(writeErr, written.Abort())
	} else {
		writeErr = written.Commit()
	}
	return errors.Join(writeErr, folder.Close())
}

// writeEntries writes each entry's compacted line in turn.
func writeEntries(written *atomicfile.Writer, journal *os.File, staying []compactedEntry) error {
	for _, entry := range staying {
		text, err := compactedText(journal, entry)
		if err != nil {
			return err
		}
		if _, err := written.Write(text); err != nil {
			return fmt.Errorf("write the letters' journal anew: %w", err)
		}
	}
	return nil
}

// clearLeftover removes the file a write of the letters' journal left beside it by stopping before its rename: the
// journal is whole, and a leftover held a compaction that never took its place, which the next prune makes again.
func (store *store) clearLeftover() error {
	err := os.Remove(atomicfile.Leftover(store.path))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove what a stopped write left beside the letters' journal: %w", err)
	}
	return nil
}
