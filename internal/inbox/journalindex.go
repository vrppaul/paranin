package inbox

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/vrppaul/paranin/internal/letter"
)

// journalIndex is the store's memory of its journal: every letter's line, by the letter's id, the bytes the marks'
// lines take, and the letters a compaction for room may drop, with the bytes their lines take, summed as the letters
// change. Load builds it from the journal, a letter kept and a delivery marked change it as they append their line, and
// a compaction builds it again from what it wrote, so it is the journal as a load reads it. What is pending, and what a
// compaction would free, are read off it.
type journalIndex struct {
	letters          map[string]indexedLetter
	markBytes        int64
	droppableBytes   int64
	droppableLetters int
}

// indexedLetter is what the index holds of a letter's line: when the letter came, the bytes its line takes, the
// adapters its marks leave it waiting for, whether an adapter has delivered it, and, while one waits for it, the
// letter, which a worker reads before each attempt.
type indexedLetter struct {
	at          time.Time
	lineBytes   int64
	pending     []string
	isDelivered bool
	letter      letter.Letter
}

// isDroppable is whether a compaction for room may drop the letter: no adapter waits for it, and one has delivered it.
func (held indexedLetter) isDroppable() bool {
	return len(held.pending) == 0 && held.isDelivered
}

// newJournalIndex is the index of an empty journal.
func newJournalIndex() journalIndex {
	return journalIndex{letters: map[string]indexedLetter{}, markBytes: 0, droppableBytes: 0, droppableLetters: 0}
}

// indexOfReplay is the index of a journal as its replay reads it.
func indexOfReplay(replayed replayedJournal) journalIndex {
	index := newJournalIndex()
	index.markBytes = replayed.markBytes
	for _, each := range replayed.lines {
		if each.kept != nil {
			index.add(*each.kept, len(each.line))
		}
	}
	return index
}

// add holds a letter's line, of a size, in the index.
func (index *journalIndex) add(kept keptLetter, lineBytes int) {
	var held letter.Letter
	if len(kept.Pending) > 0 {
		held = kept.Letter
	}
	added := indexedLetter{
		at: kept.At, lineBytes: int64(lineBytes), pending: kept.Pending, isDelivered: len(kept.DeliveredBy) > 0, letter: held,
	}
	index.letters[kept.ID] = added
	index.countDroppable(added)
}

// countDroppable counts a letter among those a compaction for room may drop, where it may.
func (index *journalIndex) countDroppable(held indexedLetter) {
	if held.isDroppable() {
		index.droppableBytes += held.lineBytes
		index.droppableLetters++
	}
}

// waitsFor is whether the letter of an id waits for an adapter.
func (index *journalIndex) waitsFor(id, adapter string) bool {
	return slices.Contains(index.letters[id].pending, adapter)
}

// mark takes a delivery, whose line takes a size, out of what its letter waits for, which it waited for; a letter no
// adapter waits for leaves the index's memory of its text, and may be dropped.
func (index *journalIndex) mark(mark deliveryMark, lineBytes int) {
	marked := index.letters[mark.ID]
	marked.pending = withoutAdapter(marked.pending, mark.Adapter)
	marked.isDelivered = true
	if len(marked.pending) == 0 {
		marked.letter = letter.Letter{}
	}
	index.letters[mark.ID] = marked
	index.countDroppable(marked)
	index.markBytes += int64(lineBytes)
}

// pendingFor is the ids of the letters an adapter has still to deliver, the oldest first.
func (index *journalIndex) pendingFor(adapter string) []string {
	ids := []string{}
	for id, held := range index.letters {
		if slices.Contains(held.pending, adapter) {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(first, second string) int {
		return cmp.Or(index.letters[first].at.Compare(index.letters[second].at), strings.Compare(first, second))
	})
	return ids
}

// find is the letter of an id, and whether it waits for an adapter.
func (index *journalIndex) find(id, adapter string) (letter.Letter, bool) {
	held := index.letters[id]
	return held.letter, slices.Contains(held.pending, adapter)
}

// makesRoom is whether a compaction for room takes a journal of a size down to its bounds: it frees the marks' lines
// and drops the letters it may. The marks' bytes are counted whole, though a mark folded into a letter that stays adds
// its adapter's name, some 25 bytes, to the letter's line: at most a mark for each adapter of each of lettersHeld
// letters, under 1 MB, where the compacted bound leaves a tenth of the byte bound, 6.4 MB, for the next letter.
func (index *journalIndex) makesRoom(journalBytes int64, bounds journalBounds) bool {
	return index.markBytes+index.droppableBytes >= journalBytes-bounds.bytes &&
		index.droppableLetters >= len(index.letters)-bounds.letters
}
