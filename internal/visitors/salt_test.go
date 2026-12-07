package visitors

import (
	"log/slog"
	"os"
	"path/filepath"
	"slices"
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

// The mode of a file its owner alone may read and write
const ownersAlone os.FileMode = 0o600

// The day's file is its owner's alone, so no other user of the host reads the salt.
func TestTheDaysSaltIsItsOwnersAlone(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		folder := test.TempDir()
		fixtureVisitors(test, Folders{IPData: test.TempDir(), Salt: folder}, slog.New(slog.DiscardHandler)).Of(arrivalOf(placedAddress, browserAgent))
		kept, err := os.Stat(filepath.Join(folder, time.Now().UTC().Format(time.DateOnly)))
		if err != nil || kept.Mode().Perm() != ownersAlone {
			test.Errorf("the day's salt is kept as %v, %v; want a file of mode %v", kept, err, ownersAlone)
		}
	})
}

// A moment of the day before the salt's, as a request read the clock just before midnight and was named just after,
// is named under the salt of the day it has, and the folder keeps that day's salt.
func TestAMomentBeforeTheSaltsDayKeepsTheDaysSalt(test *testing.T) {
	folder := test.TempDir()
	visitors := fixtureVisitors(test, Folders{IPData: test.TempDir(), Salt: folder}, slog.New(slog.DiscardHandler))
	midnight := time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC)
	const raceLead = time.Millisecond
	reader := arrivalOf(placedAddress, browserAgent)
	afterMidnight := visitors.nameOf(reader, midnight.Add(raceLead))
	beforeMidnight := visitors.nameOf(reader, midnight.Add(-raceLead))
	restarted := fixtureVisitors(test, Folders{IPData: test.TempDir(), Salt: folder}, slog.New(slog.DiscardHandler)).nameOf(reader, midnight.Add(raceLead))
	if beforeMidnight != afterMidnight || restarted != afterMidnight {
		test.Errorf("a reader is named %q after midnight, %q by a moment before it, and %q after a restart; want all three alike", afterMidnight, beforeMidnight, restarted)
	}
}

// The days a test's folder holds salts of: the day before a reader comes, that day, and the day after
const (
	dayBefore  = "2026-12-06"
	readersDay = "2026-12-07"
	dayAfter   = "2026-12-08"
)

// A day's first reader removes the salts of the days before it, written or still being written, and leaves its day's
// salts and a later day's, which another site, its clock a moment ahead, took first.
func TestADaysFirstReaderRemovesTheDaysBefore(test *testing.T) {
	folder := test.TempDir()
	written := []string{dayBefore, dayBefore + temporarySeparator + "left", readersDay + temporarySeparator + "writing", dayAfter}
	for _, name := range written {
		if err := os.WriteFile(filepath.Join(folder, name), make([]byte, saltBytes), ownersAlone); err != nil {
			test.Fatalf("write the salt %q: %v", name, err)
		}
	}
	day, err := time.Parse(time.DateOnly, readersDay)
	if err != nil {
		test.Fatalf("read the reader's day: %v", err)
	}
	fixtureVisitors(test, Folders{IPData: test.TempDir(), Salt: folder}, slog.New(slog.DiscardHandler)).nameOf(arrivalOf(placedAddress, browserAgent), day)
	entries, err := os.ReadDir(folder)
	if err != nil {
		test.Fatalf("read the salt's folder: %v", err)
	}
	kept := []string{}
	for _, entry := range entries {
		kept = append(kept, entry.Name())
	}
	want := []string{readersDay, readersDay + temporarySeparator + "writing", dayAfter}
	if !slices.Equal(kept, want) {
		test.Errorf("over the salts %q, the day's first reader leaves %q; want %q", written, kept, want)
	}
}

// A day's file that holds no whole salt, the folder being the host's, leaves the salt in memory for the day, logged:
// two visitors over it name a reader apart, never under a key anyone could work out.
func TestADaysFileOfNoWholeSaltLeavesTheSaltInMemory(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		folder := test.TempDir()
		if err := os.WriteFile(filepath.Join(folder, time.Now().UTC().Format(time.DateOnly)), nil, ownersAlone); err != nil {
			test.Fatalf("write an empty salt: %v", err)
		}
		logged := &atomic.Int64{}
		before := fixtureVisitors(test, Folders{IPData: test.TempDir(), Salt: folder}, slog.New(countingHandler{count: logged}))
		logged.Store(0)
		first := before.Of(arrivalOf(placedAddress, browserAgent)).ID
		after := fixtureVisitors(test, Folders{IPData: test.TempDir(), Salt: folder}, slog.New(slog.DiscardHandler)).Of(arrivalOf(placedAddress, browserAgent)).ID
		if first == "" || first == after || logged.Load() != 1 {
			test.Errorf("over an empty salt, two visitors name a reader %q and %q, the first logging %d lines; want two names apart, one line", first, after, logged.Load())
		}
	})
}

// The mode of a folder its owner may read and enter, and write nothing in
const readOnlyFolder = 0o500

// A folder the salt cannot be kept in, one it cannot write or one missing, leaves the salt in memory for the day: the
// reader is named alike through the day and anew the next, and the fault is logged once a day, however many readers
// come.
func TestAFailingFolderLeavesTheSaltInMemory(test *testing.T) {
	cases := []struct {
		name     string
		folderOf func(test *testing.T) string
	}{
		{name: "a folder it cannot write", folderOf: readOnly},
		{name: "a folder missing", folderOf: func(test *testing.T) string { return filepath.Join(test.TempDir(), "missing") }},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				logged := &atomic.Int64{}
				visitors := fixtureVisitors(test, Folders{IPData: test.TempDir(), Salt: testCase.folderOf(test)}, slog.New(countingHandler{count: logged}))
				logged.Store(0)
				first := visitors.Of(arrivalOf(placedAddress, browserAgent)).ID
				second := visitors.Of(arrivalOf(placedAddress, browserAgent)).ID
				loggedThatDay := logged.Load()
				time.Sleep(saltDay)
				next := visitors.Of(arrivalOf(placedAddress, browserAgent)).ID
				if first == "" || first != second || next == first || loggedThatDay != 1 || logged.Load() != 2 {
					test.Errorf("over %s, a reader is named %q, %q, then %q the next day, logging %d lines that day and %d in all; want the first two alike, the third apart, a line a day",
						testCase.name, first, second, next, loggedThatDay, logged.Load())
				}
			})
		})
	}
}

// readOnly is a folder its owner may read and write nothing in.
func readOnly(test *testing.T) string {
	folder := test.TempDir()
	if err := os.Chmod(folder, readOnlyFolder); err != nil {
		test.Fatalf("make the salt's folder read-only: %v", err)
	}
	return folder
}
