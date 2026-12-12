package inbox

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/vrppaul/paranin/internal/fixtures"
)

// How many random steps the index is tested through, and the seeds of their randomness, fixed so a failure comes back
// as it came; the ids of the letters the steps keep, by the step that kept them; and the moment the first came at
const (
	indexSteps        = 300
	indexSeed         = 20261205
	indexStream       = 1
	indexLetterFormat = "STEP%03d"
)

// indexStart is the moment the first letter of the steps came at, each step's a minute after the last's.
//
//wrapper:a fixed moment, which no constant can hold
func indexStart() time.Time {
	return time.Date(2026, time.December, 5, 10, 0, 0, 0, time.UTC)
}

// journalStep is a step the index is tested through: a random change of the journal at the step's number.
type journalStep func(test *testing.T, kept *store, random *rand.Rand, step int)

// journalSteps are the changes a journal goes through, as often as each is listed: a letter kept and a delivery marked,
// more often than a prune and a compaction for room, so the journal grows between them.
func journalSteps() []journalStep {
	return []journalStep{keepAtRandom, keepAtRandom, keepAtRandom, markAtRandom, markAtRandom, markAtRandom, pruneAtRandom, compactAtRandom}
}

// adapterChoices are the adapters a letter kept at random waits for: none, either, or both.
func adapterChoices() [][]string {
	return [][]string{{}, {firstAdapter}, {secondAdapter}, {firstAdapter, secondAdapter}}
}

// The index the store keeps as it keeps letters, marks deliveries and compacts is the one a load of its journal builds:
// after each of many random steps, a fresh store's load of the journal holds the same index.
func TestTheIndexIsWhatALoadOfTheJournalBuilds(test *testing.T) {
	random := rand.New(rand.NewPCG(indexSeed, indexStream))
	path := lettersPath(test)
	kept := newStore(path, slog.New(slog.DiscardHandler), fixtures.NewRecordedTeller())
	steps := journalSteps()
	for step := range indexSteps {
		steps[random.IntN(len(steps))](test, kept, random, step)
		if fresh := loaded(test, path); !sameIndex(kept.index, fresh.index) {
			test.Fatalf("after the step %d the store's index is %+v, a load builds %+v", step, kept.index, fresh.index)
		}
	}
}

// keepAtRandom keeps a letter of the step, waiting for adapters chosen at random.
func keepAtRandom(test *testing.T, kept *store, random *rand.Rand, step int) {
	choices := adapterChoices()
	at := indexStart().Add(time.Duration(step) * time.Minute)
	keepAll(test, kept, keptAt(test, fmt.Sprintf(indexLetterFormat, step), at, choices[random.IntN(len(choices))]...))
}

// markAtRandom marks a delivery, by an adapter chosen at random, of a letter chosen at random among those it has still
// to deliver; none where it has none.
func markAtRandom(test *testing.T, kept *store, random *rand.Rand, _ int) {
	adapters := []string{firstAdapter, secondAdapter}
	adapter := adapters[random.IntN(len(adapters))]
	waiting := kept.Pending(adapter)
	if len(waiting) == 0 {
		return
	}
	markAll(test, kept, deliveryMark{ID: waiting[random.IntN(len(waiting))], Adapter: adapter})
}

// pruneAtRandom prunes the letters that came before a moment of an earlier step, chosen at random.
func pruneAtRandom(test *testing.T, kept *store, random *rand.Rand, step int) {
	since := indexStart().Add(time.Duration(random.IntN(step+1)) * time.Minute)
	if err := kept.compact(context.Background(), since, noBounds()); err != nil {
		test.Fatalf("compact since %v = %v, want the journal pruned", since, err)
	}
}

// compactAtRandom compacts the journal for room down to bounds of bytes and letters chosen at random within what it
// holds.
func compactAtRandom(test *testing.T, kept *store, random *rand.Rand, _ int) {
	// a journal not yet made holds nothing
	journal, _ := os.ReadFile(kept.path)
	bounds := journalBounds{bytes: random.Int64N(int64(len(journal)) + 1), letters: random.IntN(len(kept.index.letters) + 1)}
	if err := kept.compact(context.Background(), time.Time{}, bounds); err != nil {
		test.Fatalf("compact within %+v = %v, want the journal compacted", bounds, err)
	}
}

// sameIndex is whether two indexes hold the same letters, alike in every part, the same bytes of marks, and the same
// sums of the letters a compaction for room may drop.
func sameIndex(first, second journalIndex) bool {
	if first.markBytes != second.markBytes || first.droppableBytes != second.droppableBytes ||
		first.droppableLetters != second.droppableLetters || len(first.letters) != len(second.letters) {
		return false
	}
	for id, held := range first.letters {
		other, isHeld := second.letters[id]
		if !isHeld || !sameIndexedLetter(held, other) {
			return false
		}
	}
	return true
}

// sameIndexedLetter is whether two letters of indexes are alike in every part.
func sameIndexedLetter(first, second indexedLetter) bool {
	return first.at.Equal(second.at) && first.offset == second.offset && first.lineBytes == second.lineBytes &&
		slices.Equal(first.pending, second.pending) && first.isDelivered == second.isDelivered
}
