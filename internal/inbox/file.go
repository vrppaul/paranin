package inbox

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/vrppaul/paranin/internal/atomicfile"
	"github.com/vrppaul/paranin/internal/letter"
)

// The most bytes the letters' journal holds before it refuses a letter, its marks counted. A letter of the longest
// takes some 31 kB, each character of its message one JSON escapes in six bytes, as it does <, so the journal holds two
// thousand of those and many times more of real mail; a flood at the rate for everyone fills it in some seven hours,
// and never the disk, and a letter past it is told as not kept.
//
// A mark is never refused for size, since a delivery left unmarked is made again at each start. The journal passes its
// bound by the marks of the letters it holds at most, a line of some 70 bytes for each adapter a letter waits for:
// about 0.3 MB, half a percent, for two adapters at the bound of the longest letters, some tens of megabytes of the
// shortest, never the disk; and only until the daily prune folds the marks into their letters, whose lines then take
// no more bytes than they did.
const fileBound = 64 << 20

// unbounded is the bound of a mark's append: none.
const unbounded = math.MaxInt64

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

// keptLetter is a letter as the journal keeps it, one JSON line each: its id, when it came, what it says, and the names
// of the adapters that had still to deliver it when the line was written.
type keptLetter struct {
	ID      string        `json:"id"`
	At      time.Time     `json:"at"`
	Letter  letter.Letter `json:"letter"`
	Pending []string      `json:"pending"`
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

// store owns what is pending: the letters' journal, the durable record only the inbox writes, and in memory the letters
// an adapter has still to deliver, replayed once from the journal at the start and changed by keep, mark and prune. A
// letter kept and a delivery marked are each a line appended; the daily prune alone writes the journal anew. Its mutex
// is held for each change, so a letter kept, a mark and a prune never meet.
type store struct {
	path    string
	logger  *slog.Logger
	writing sync.Mutex
	// waiting are the letters with an adapter still to deliver them, by id, as their marks leave them
	waiting map[string]keptLetter
}

func newStore(path string, logger *slog.Logger) *store {
	return &store{path: path, logger: logger, writing: sync.Mutex{}, waiting: map[string]keptLetter{}}
}

// keep appends a letter to the journal as one line, making the journal and its folder where there are none; an error
// where it is not kept, errFull where the journal has no room for it. Where a sync fails after the line is written,
// the reader is told the letter is not sent while the line may stay and be delivered at the next start, the safe side
// of the two.
func (store *store) keep(kept keptLetter) error {
	line, err := lineOf(kept)
	if err != nil {
		return err
	}
	store.writing.Lock()
	defer store.writing.Unlock()
	if err := store.appendLine(line, fileBound); err != nil {
		return err
	}
	if len(kept.Pending) > 0 {
		store.waiting[kept.ID] = kept
	}
	return nil
}

// Delivered appends a mark that an adapter has delivered the letter of an id, and takes the adapter out of what the
// letter waits for; nothing is written where the letter does not wait for the adapter, as where a prune has dropped
// it. A mark is one short line, however much the journal holds, and is never refused for size.
func (store *store) Delivered(_ context.Context, id, adapter string) error {
	store.writing.Lock()
	defer store.writing.Unlock()
	kept, isWaiting := store.waiting[id]
	if !isWaiting || !slices.Contains(kept.Pending, adapter) {
		return nil
	}
	if err := store.appendLine(markLineOf(deliveryMark{ID: id, Adapter: adapter}), unbounded); err != nil {
		return err
	}
	kept.Pending = withoutAdapter(kept.Pending, adapter)
	if len(kept.Pending) == 0 {
		delete(store.waiting, id)
		return nil
	}
	store.waiting[id] = kept
	return nil
}

// withoutAdapter is the names of the adapters a letter waits for, without one.
func withoutAdapter(pending []string, adapter string) []string {
	return slices.DeleteFunc(slices.Clone(pending), func(name string) bool { return name == adapter })
}

// appendLine appends a line to the journal, making it and its folder where there are none, where the journal stays
// within a bound with the line in. The line is on the disk once it returns. The caller holds the lock.
func (store *store) appendLine(line []byte, bound int64) error {
	if err := os.MkdirAll(filepath.Dir(store.path), folderMode); err != nil {
		return fmt.Errorf("make the letters' folder: %w", err)
	}
	// read as well as appended to, so its last byte says whether its last line ends
	file, err := os.OpenFile(store.path, os.O_RDWR|os.O_APPEND|os.O_CREATE, fileMode)
	if err != nil {
		return fmt.Errorf("open the letters' journal: %w", err)
	}
	wasEmpty, appendErr := appendWithin(file, line, bound)
	if appendErr == nil {
		// the reader is told a letter is sent once this returns, so the line is on the disk by then
		appendErr = syncFile(file)
	}
	// a close may write the line appended, so a line is kept only once the file closes
	if err := file.Close(); err != nil {
		return errors.Join(appendErr, fmt.Errorf("close the letters' journal: %w", err))
	}
	if appendErr != nil || !wasEmpty {
		return appendErr
	}
	// A journal empty before this line may be one this open made, whose entry the folder keeps on the disk only once
	// synced; a journal that held a line stood in the folder before, so an append to it leaves the folder as it was.
	return syncFolder(filepath.Dir(store.path))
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
// its own where a crash cut the last one short; it reports whether the file was empty before.
func appendWithin(file *os.File, line []byte, bound int64) (bool, error) {
	status, err := file.Stat()
	if err != nil {
		return false, fmt.Errorf("read the letters' journal's size: %w", err)
	}
	size := status.Size()
	isEnded, err := endsInLine(file, size)
	if err != nil {
		return false, err
	}
	if !isEnded {
		line = slices.Concat([]byte{lineEnd}, line)
	}
	if size+int64(len(line)) > bound {
		return false, errFull
	}
	if _, err := file.Write(line); err != nil {
		return false, fmt.Errorf("append to the letters' journal: %w", err)
	}
	return size == 0, nil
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

// read is what the journal holds, none where there is no journal; the caller holds the lock.
func (store *store) read() ([]byte, error) {
	journal, err := os.ReadFile(store.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the letters' journal: %w", err)
	}
	return journal, nil
}

// replayedLine is a line of the journal as its replay leaves it: a letter, with the marks of its deliveries taken out
// of what it waits for, or, with no letter, a line that does not decode, kept as it reads. A letter no mark changed
// keeps its line.
type replayedLine struct {
	line     []byte
	kept     *keptLetter
	isMarked bool
}

// replay reads the journal's lines in order, each mark taken out of what its letter waits for and gone from the lines;
// a mark of no letter the journal holds is gone too. Each line that does not decode is logged and kept.
func (store *store) replay(ctx context.Context, journal []byte) []replayedLine {
	replayed := []replayedLine{}
	placeOf := map[string]int{}
	for line := range bytes.Lines(journal) {
		record, isDecoded := store.decode(ctx, line)
		if !isDecoded {
			replayed = append(replayed, replayedLine{line: line, kept: nil, isMarked: false})
			continue
		}
		switch recorded := record.(type) {
		case keptLetter:
			placeOf[recorded.ID] = len(replayed)
			replayed = append(replayed, replayedLine{line: line, kept: &recorded, isMarked: false})
		case deliveryMark:
			if place, isHeld := placeOf[recorded.ID]; isHeld {
				replayed[place].kept.Pending = withoutAdapter(replayed[place].kept.Pending, recorded.Adapter)
				replayed[place].isMarked = true
			}
		}
	}
	return replayed
}

// load replays the letters' journal once, at the start, into the store's memory, and gives back the letters an adapter
// has still to deliver, in the journal's order. Each line that does not decode is logged, and all of them counted.
func (store *store) load(ctx context.Context) ([]keptLetter, error) {
	store.writing.Lock()
	defer store.writing.Unlock()
	if err := store.clearLeftover(); err != nil {
		return nil, err
	}
	journal, err := store.read()
	if err != nil {
		return nil, err
	}
	pending := []keptLetter{}
	undecoded := 0
	for _, replayed := range store.replay(ctx, journal) {
		switch {
		case replayed.kept == nil:
			undecoded++
		case len(replayed.kept.Pending) > 0:
			pending = append(pending, *replayed.kept)
		}
	}
	store.holdWaiting(pending)
	if undecoded > 0 {
		store.logger.ErrorContext(ctx, "lines of the letters' journal do not decode", slog.Int(keyCount, undecoded))
	}
	return pending, nil
}

// holdWaiting makes letters an adapter has still to deliver the store's memory of what is pending. The caller holds the
// lock.
func (store *store) holdWaiting(pending []keptLetter) {
	store.waiting = map[string]keptLetter{}
	for _, kept := range pending {
		store.waiting[kept.ID] = kept
	}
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

// Pending are the ids of the letters an adapter has still to deliver, the oldest first, as the store's memory holds
// them once load has replayed the journal.
func (store *store) Pending(adapter string) []string {
	store.writing.Lock()
	defer store.writing.Unlock()
	waiting := []keptLetter{}
	for _, kept := range store.waiting {
		if slices.Contains(kept.Pending, adapter) {
			waiting = append(waiting, kept)
		}
	}
	slices.SortFunc(waiting, func(first, second keptLetter) int {
		return cmp.Or(first.At.Compare(second.At), strings.Compare(first.ID, second.ID))
	})
	ids := make([]string, 0, len(waiting))
	for _, kept := range waiting {
		ids = append(ids, kept.ID)
	}
	return ids
}

// Find is the letter of an id that an adapter has still to deliver: the store's memory owns what is pending, and a
// worker asks it before each attempt. A letter that is gone, delivered, or none waits for no adapter.
func (store *store) Find(id, adapter string) (letter.Letter, bool) {
	store.writing.Lock()
	defer store.writing.Unlock()
	kept := store.waiting[id]
	return kept.Letter, slices.Contains(kept.Pending, adapter)
}

// Refused leaves a letter an adapter refused for good pending in the journal, for the next start, when a mended
// adapter delivers it.
func (store *store) Refused(context.Context, string, string) {}

// compact writes the journal anew with the letters that came at a moment or after, each with the adapters its marks
// leave it waiting for, and no mark: the one rewrite of the journal, which frees what the marks and the letters dropped
// took. A line that reads as nothing stays, since it may be a letter a crash cut short, which the owner reads, unless
// it began as a mark. Nothing is written where no line changed; the letters dropped leave the store's memory.
func (store *store) compact(ctx context.Context, since time.Time) error {
	store.writing.Lock()
	defer store.writing.Unlock()
	journal, err := store.read()
	if err != nil {
		return err
	}
	compacted := []byte{}
	for _, replayed := range store.replay(ctx, journal) {
		line, err := compactedLine(replayed, since)
		if err != nil {
			return err
		}
		compacted = append(compacted, line...)
	}
	if !bytes.Equal(compacted, journal) {
		if err := store.writeAnew(compacted); err != nil {
			return err
		}
	}
	store.dropBefore(since)
	return nil
}

// compactedLine is a replayed line as the compacted journal holds it: none for a letter that came before a moment, nor
// for a mark a crash cut short, which holds nothing for the owner to read; a marked letter written anew with what it
// waits for; and any other line as it read, a letter cut short among them.
func compactedLine(replayed replayedLine, since time.Time) ([]byte, error) {
	switch {
	case replayed.kept != nil && replayed.kept.At.Before(since):
		return nil, nil
	case replayed.kept == nil && strings.HasPrefix(string(replayed.line), markLineStart):
		return nil, nil
	case replayed.isMarked:
		return lineOf(*replayed.kept)
	}
	return replayed.line, nil
}

// dropBefore takes the letters that came before a moment out of the store's memory. The caller holds the lock.
func (store *store) dropBefore(since time.Time) {
	staying := []keptLetter{}
	for _, kept := range store.waiting {
		if !kept.At.Before(since) {
			staying = append(staying, kept)
		}
	}
	store.holdWaiting(staying)
}

// writeAnew writes the letters' journal anew whole, so a crash leaves it as it was or as written.
func (store *store) writeAnew(compacted []byte) error {
	folder, err := os.OpenRoot(filepath.Dir(store.path))
	if err != nil {
		return fmt.Errorf("open the letters' folder to write the journal in: %w", err)
	}
	replaceErr := atomicfile.Replace(folder, filepath.Base(store.path), compacted, fileMode)
	return errors.Join(replaceErr, folder.Close())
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
