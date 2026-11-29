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
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/vrppaul/paranin/internal/letter"
)

// The most bytes the letters' file may hold. A letter of the longest takes some 31 kB, each character of its message
// one JSON escapes in six bytes, as it does <, so the file holds two thousand of those and many times more of real
// mail; a flood at the rate for everyone fills it in some seven hours, and never the disk, and a letter past it is
// told as not kept.
const fileBound = 64 << 20

// Who may read the letters, the owner alone, and the folder they are kept in
const (
	fileMode   fs.FileMode = 0o600
	folderMode fs.FileMode = 0o700
)

// How long a letter is kept, in years
const keptYears = 1

// What ends each letter's line in the file, and what follows the file's name in the name of the file a rewrite writes
// anew beside it, its star a random number
const (
	lineEnd            = '\n'
	replacementPattern = ".*"
)

// errFull is the fault of a letter the file has no room left for.
var errFull = errors.New("the letters' file holds as many bytes as it may")

// keptLetter is a letter as the file keeps it, one JSON line each: its id, when it came, what it says, and the names
// of the adapters that have still to deliver it.
type keptLetter struct {
	ID      string        `json:"id"`
	At      time.Time     `json:"at"`
	Letter  letter.Letter `json:"letter"`
	Pending []string      `json:"pending"`
}

// store owns what is pending: the letters' file, the durable record only the inbox writes, and in memory the letters
// an adapter has still to deliver, loaded once at the start and changed by keep, mark and prune. Its mutex is held for
// each change, so a letter kept, a mark and a prune never meet.
type store struct {
	path    string
	logger  *slog.Logger
	writing sync.Mutex
	// waiting are the letters with an adapter still to deliver them, by id
	waiting map[string]keptLetter
}

func newStore(path string, logger *slog.Logger) *store {
	return &store{path: path, logger: logger, writing: sync.Mutex{}, waiting: map[string]keptLetter{}}
}

// lineRule is what a rewrite does to each letter of the file and of memory.
type lineRule interface {
	apply(kept keptLetter) (keptLetter, outcome)
}

// keep appends a letter to the file as one line, making the file and its folder where there are none; an error where
// it is not kept, errFull where the file has no room for it. Where a sync fails after the line is written, the reader
// is told the letter is not sent while the line may stay and be delivered at the next start, the safe side of the two.
func (store *store) keep(kept keptLetter) error {
	line, err := lineOf(kept)
	if err != nil {
		return err
	}
	store.writing.Lock()
	defer store.writing.Unlock()
	if err := os.MkdirAll(filepath.Dir(store.path), folderMode); err != nil {
		return fmt.Errorf("make the letters' folder: %w", err)
	}
	// read as well as appended to, so its last byte says whether its last line ends
	file, err := os.OpenFile(store.path, os.O_RDWR|os.O_APPEND|os.O_CREATE, fileMode)
	if err != nil {
		return fmt.Errorf("open the letters' file: %w", err)
	}
	appendErr := appendWithin(file, line)
	if appendErr == nil {
		// the reader is told a letter is sent once this returns, so the line is on the disk by then
		appendErr = syncFile(file)
	}
	// a close may write the line appended, so a line is kept only once the file closes
	if err := file.Close(); err != nil {
		return errors.Join(appendErr, fmt.Errorf("close the letters' file: %w", err))
	}
	if appendErr != nil {
		return appendErr
	}
	if err := syncFolder(filepath.Dir(store.path)); err != nil {
		return err
	}
	if len(kept.Pending) > 0 {
		store.waiting[kept.ID] = kept
	}
	return nil
}

// syncFile makes a file's bytes durable.
func syncFile(file *os.File) error {
	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync the letters' file: %w", err)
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

// lineOf is a letter as the file keeps it: one line of JSON.
func lineOf(kept keptLetter) ([]byte, error) {
	line, err := json.Marshal(kept)
	if err != nil {
		return nil, fmt.Errorf("write the letter as JSON: %w", err)
	}
	return append(line, lineEnd), nil
}

// appendWithin appends a line to a file opened to append to, where the file has room for it, on a line of its own
// where a crash cut the last one short.
func appendWithin(file *os.File, line []byte) error {
	status, err := file.Stat()
	if err != nil {
		return fmt.Errorf("read the letters' file's size: %w", err)
	}
	size := status.Size()
	isEnded, err := endsInLine(file, size)
	if err != nil {
		return err
	}
	if !isEnded {
		line = slices.Concat([]byte{lineEnd}, line)
	}
	if size+int64(len(line)) > fileBound {
		return errFull
	}
	if _, err := file.Write(line); err != nil {
		return fmt.Errorf("append to the letters' file: %w", err)
	}
	return nil
}

// endsInLine is whether a file of a size is empty or ends its last line.
func endsInLine(file *os.File, size int64) (bool, error) {
	if size == 0 {
		return true, nil
	}
	last := make([]byte, 1)
	if _, err := file.ReadAt(last, size-1); err != nil {
		return false, fmt.Errorf("read the letters' file's last byte: %w", err)
	}
	return last[0] == lineEnd, nil
}

// read is what the file holds, none where there is no file; the caller holds the lock.
func (store *store) read() ([]byte, error) {
	file, err := os.ReadFile(store.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the letters' file: %w", err)
	}
	return file, nil
}

// load reads the letters' file once, at the start, into the store's memory, and gives back the letters an adapter has
// still to deliver, in the file's order. Each line that does not decode is logged, and all of them counted.
func (store *store) load(ctx context.Context) ([]keptLetter, error) {
	store.writing.Lock()
	defer store.writing.Unlock()
	file, err := store.read()
	if err != nil {
		return nil, err
	}
	pending := []keptLetter{}
	undecoded := 0
	for line := range bytes.Lines(file) {
		kept, isDecoded := store.decode(ctx, line)
		switch {
		case !isDecoded:
			undecoded++
		case len(kept.Pending) > 0:
			store.waiting[kept.ID] = kept
			pending = append(pending, kept)
		}
	}
	if undecoded > 0 {
		store.logger.ErrorContext(ctx, "lines of the letters' file do not decode", slog.Int(keyCount, undecoded))
	}
	return pending, nil
}

// keptIdentity is the one part of a line of the file that tells which letter it is.
type keptIdentity struct {
	ID string `json:"id"`
}

// decode reads a line of the file as a letter. A line that does not decode is logged at Error with its id where it
// has one, never passed over in silence.
func (store *store) decode(ctx context.Context, line []byte) (keptLetter, bool) {
	var kept keptLetter
	err := json.Unmarshal(line, &kept)
	if err == nil {
		return kept, true
	}
	var identity keptIdentity
	// a line too broken to name its letter has no id to log
	_ = json.Unmarshal(line, &identity)
	store.logger.ErrorContext(ctx, "a line of the letters' file does not decode",
		slog.String(keyID, identity.ID), slog.Any(keyError, err))
	return kept, false
}

// Pending are the ids of the letters an adapter has still to deliver, the oldest first, as the store's memory holds
// them once load has read the file.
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

// Refused leaves a letter an adapter refused for good pending in the file, for the next start, when a mended adapter
// delivers it.
func (store *store) Refused(context.Context, string, string) {}

// Delivered takes an adapter's name out of the pending of the letter of an id; nothing changes where the file has
// no such letter, as where a prune has dropped it. A mark rewrites the whole file, which its bound keeps small.
func (store *store) Delivered(ctx context.Context, id, adapter string) error {
	return store.rewrite(ctx, marking{id: id, adapter: adapter})
}

// outcome is what a rule does to a letter.
type outcome int

const (
	// stays leaves the letter as it is
	stays outcome = iota
	// changes replaces the letter with the one the rule gives back
	changes
	// drops removes the letter
	drops
)

// pruning drops each letter that came before a moment. A line that reads as no letter stays, since it may be one a
// crash cut short, and the owner reads it.
type pruning struct {
	since time.Time
}

func (rule pruning) apply(kept keptLetter) (keptLetter, outcome) {
	if kept.At.Before(rule.since) {
		return kept, drops
	}
	return kept, stays
}

// marking takes an adapter's name out of the pending of the letter of an id.
type marking struct {
	id      string
	adapter string
}

func (rule marking) apply(kept keptLetter) (keptLetter, outcome) {
	if kept.ID != rule.id || !slices.Contains(kept.Pending, rule.adapter) {
		return kept, stays
	}
	kept.Pending = slices.DeleteFunc(slices.Clone(kept.Pending), func(name string) bool { return name == rule.adapter })
	return kept, changes
}

// rewrite applies a rule to each letter of the file and writes the file anew where a line changed, then applies it to
// the letters in memory; nothing is written where no line changed.
func (store *store) rewrite(ctx context.Context, rule lineRule) error {
	store.writing.Lock()
	defer store.writing.Unlock()
	kept, err := store.read()
	if err != nil {
		return err
	}
	staying := []byte{}
	for line := range bytes.Lines(kept) {
		ruled, err := store.ruled(ctx, rule, line)
		if err != nil {
			return err
		}
		staying = append(staying, ruled...)
	}
	if !bytes.Equal(staying, kept) {
		if err := store.replace(staying); err != nil {
			return err
		}
	}
	store.settle(rule)
	return nil
}

// ruled is a line of the file as a rule leaves it; a line that does not decode stays.
func (store *store) ruled(ctx context.Context, rule lineRule, line []byte) ([]byte, error) {
	kept, isDecoded := store.decode(ctx, line)
	if !isDecoded {
		return line, nil
	}
	ruled, result := rule.apply(kept)
	switch result {
	case stays:
		return line, nil
	case changes:
		return lineOf(ruled)
	case drops:
		return nil, nil
	}
	return line, nil
}

// settle applies a rule to the letters in memory, which a letter with nothing pending leaves.
func (store *store) settle(rule lineRule) {
	for id, kept := range store.waiting {
		ruled, result := rule.apply(kept)
		switch result {
		case stays:
		case changes:
			if len(ruled.Pending) == 0 {
				delete(store.waiting, id)
			} else {
				store.waiting[id] = ruled
			}
		case drops:
			delete(store.waiting, id)
		}
	}
}

// replace writes the letters' file anew whole, through a file beside it renamed over it, so a crash leaves the one or
// the other.
func (store *store) replace(staying []byte) error {
	// os.CreateTemp makes the file the owner's alone, as fileMode is
	replacement, err := os.CreateTemp(filepath.Dir(store.path), filepath.Base(store.path)+replacementPattern)
	if err != nil {
		return fmt.Errorf("make the letters' file anew: %w", err)
	}
	_, writeErr := replacement.Write(staying)
	if writeErr == nil {
		writeErr = syncFile(replacement)
	}
	if err := errors.Join(writeErr, replacement.Close()); err != nil {
		return errors.Join(fmt.Errorf("write the letters' file anew: %w", err), os.Remove(replacement.Name()))
	}
	if err := os.Rename(replacement.Name(), store.path); err != nil {
		return errors.Join(fmt.Errorf("put the letters' file anew in place: %w", err), os.Remove(replacement.Name()))
	}
	return syncFolder(filepath.Dir(store.path))
}
