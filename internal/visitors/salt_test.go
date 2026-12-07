package visitors

import (
	"log/slog"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// A restart keeps the day's salt where a folder keeps it: two visitors made over one folder on one day name a reader
// alike.
func TestARestartKeepsTheDaysNameOfAReader(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		folder := test.TempDir()
		before := fixtureVisitors(test, Folders{IPData: test.TempDir(), Salt: folder}, slog.New(slog.DiscardHandler)).Of(arrivalOf(placedAddress, browserAgent)).ID
		after := fixtureVisitors(test, Folders{IPData: test.TempDir(), Salt: folder}, slog.New(slog.DiscardHandler)).Of(arrivalOf(placedAddress, browserAgent)).ID
		if before == "" || before != after {
			test.Errorf("a restart names the reader %q, where %q named them before it; want them alike", after, before)
		}
	})
}

// The next day names a reader anew, and the folder holds that day's salt alone, the day before's removed.
func TestTheNextDayNamesAReaderAnewAndKeepsItsSaltAlone(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		folder := test.TempDir()
		visitors := fixtureVisitors(test, Folders{IPData: test.TempDir(), Salt: folder}, slog.New(slog.DiscardHandler))
		first := visitors.Of(arrivalOf(placedAddress, browserAgent)).ID
		time.Sleep(saltDay)
		next := fixtureVisitors(test, Folders{IPData: test.TempDir(), Salt: folder}, slog.New(slog.DiscardHandler)).Of(arrivalOf(placedAddress, browserAgent)).ID
		entries, err := os.ReadDir(folder)
		if err != nil {
			test.Fatalf("read the salt's folder: %v", err)
		}
		today := time.Now().UTC().Format(time.DateOnly)
		if next == first || len(entries) != 1 || entries[0].Name() != today {
			test.Errorf("the next day names the reader %q, the day before %q, and the folder holds %v; want them apart, and %q alone", next, first, entries, today)
		}
	})
}

// With no folder the salt lives in memory alone, so a restart names a reader anew.
func TestWithNoFolderARestartNamesAReaderAnew(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		before := quietVisitors(test, test.TempDir()).Of(arrivalOf(placedAddress, browserAgent)).ID
		after := quietVisitors(test, test.TempDir()).Of(arrivalOf(placedAddress, browserAgent)).ID
		if before == "" || after == "" || before == after {
			test.Errorf("with no folder, a restart names the reader %q, where %q named them before it; want two names apart", after, before)
		}
	})
}

// A day's file that holds no whole salt leaves the salt in memory for the day, so two visitors over it name a reader
// apart, never under a salt anyone could guess.
func TestADaysFileOfNoWholeSaltLeavesTheSaltInMemory(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		folder := test.TempDir()
		cut := []byte("a salt cut short")
		if err := os.WriteFile(filepath.Join(folder, time.Now().UTC().Format(time.DateOnly)), cut, saltFileMode); err != nil {
			test.Fatalf("write a cut salt: %v", err)
		}
		before := fixtureVisitors(test, Folders{IPData: test.TempDir(), Salt: folder}, slog.New(slog.DiscardHandler)).Of(arrivalOf(placedAddress, browserAgent)).ID
		after := fixtureVisitors(test, Folders{IPData: test.TempDir(), Salt: folder}, slog.New(slog.DiscardHandler)).Of(arrivalOf(placedAddress, browserAgent)).ID
		if before == "" || before == after {
			test.Errorf("over a cut salt, two visitors name a reader %q and %q; want two names apart", before, after)
		}
	})
}

// The mode of a folder its owner may read and enter, and write nothing in
const readOnlyFolder = 0o500

// A folder the salt cannot be kept in leaves it in memory for the day: the reader is named, alike through the day and
// anew the next, and the fault is logged once a day, however many readers come.
func TestAReadOnlyFolderLeavesTheSaltInMemory(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		folder := test.TempDir()
		if err := os.Chmod(folder, readOnlyFolder); err != nil {
			test.Fatalf("make the salt's folder read-only: %v", err)
		}
		logged := &atomic.Int64{}
		visitors := fixtureVisitors(test, Folders{IPData: test.TempDir(), Salt: folder}, slog.New(countingHandler{count: logged}))
		logged.Store(0)
		first := visitors.Of(arrivalOf(placedAddress, browserAgent)).ID
		second := visitors.Of(arrivalOf(placedAddress, browserAgent)).ID
		loggedThatDay := logged.Load()
		time.Sleep(saltDay)
		next := visitors.Of(arrivalOf(placedAddress, browserAgent)).ID
		if first == "" || first != second || next == first || loggedThatDay != 1 || logged.Load() != 2 {
			test.Errorf("over a folder it cannot write, a reader is named %q, %q, then %q the next day, logging %d lines that day and %d in all; want the first two alike, the third apart, a line a day",
				first, second, next, loggedThatDay, logged.Load())
		}
	})
}
