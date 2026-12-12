package release

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// The names the fixture profile's author takes: its own, the one a reload brings, and an empty one the content's check
// refuses
const (
	ownName   = "Mira Example"
	otherName = "Mira Other"
	nameless  = `name: ""`
)

// The slug of the fixture content's draft
const fixtureDraftSlug = "notes-on-tools"

// The runs of a drawing that panic: none, the second alone, and the second to the fifth, past which a store that tried
// a refused post's coming out again and again would swap a release in
const (
	panicsNever           int64 = 0
	panicsOnTheSecond     int64 = 2
	panicsThroughTheFifth int64 = 5
)

// A post dated an hour after a synctest bubble's clock starts: its file, its text, its slug and the path it is served
// at, and how long after the bubble's start it comes out
const (
	comingPostFile = "posts/coming/post.en.md"
	comingPostText = "---\nid: 3\ntitle: Coming\ndescription: About what comes.\nstatus: published\npublished: 2000-01-01T01:00+00:00\n---\nIts text.\n"
	comingSlug     = "coming"
	comingPostPath = "/blog/coming"
	comingIn       = time.Hour
)

// How many readers race a swap, and how many times each reads the release served
const (
	racingReaders = 8
	readsEach     = 64
)

// A release is drawn once, as it is loaded and before it is served: reading what a drawing drew, however often, draws
// nothing, and the first read after a reload finds the new release drawn already.
func TestAReleaseIsDrawnOnceWhenLoaded(test *testing.T) {
	folders := fixtureCopies(test)
	store := NewStore(folders, false, fixtures.NewRecordedTeller())
	counted := &countedDrawing{runs: atomic.Int64{}, panicsThrough: panicsNever}
	drawn := Register(store, counted.draw)
	if err := store.Open(); err != nil {
		test.Fatalf("Open(fixtures) = %v, want no error", err)
	}
	opened := counted.runs.Load()
	fixtures.ReplaceIn(test, folders.Content, profileFile, authorName, "name: "+otherName)
	if err := store.Reload(context.Background()); err != nil {
		test.Fatalf("Reload = %v, want no error", err)
	}
	reloaded := counted.runs.Load()
	for range readsEach {
		drawn.Current()
	}
	if got := drawn.Current().name; opened != 1 || reloaded != 2 || counted.runs.Load() != 2 || got != otherName {
		test.Errorf("drawn %d times as it opened, %d after a reload and %d after %d reads, reading %q; want once, twice and twice, %q",
			opened, reloaded, counted.runs.Load(), readsEach, got, otherName)
	}
}

// A reload that fails at any step, the load of a part or a drawing that panics, keeps the last good release whole, its
// snapshot and every drawing of it, so a page and the files it names are never swapped apart.
func TestTheStoreKeepsTheLastGoodRelease(test *testing.T) {
	cases := []struct {
		name          string
		change        func(test *testing.T, folders Folders)
		panicsThrough int64
	}{
		{name: "a faulty build", change: otherNameOnAFaultyBuild, panicsThrough: panicsNever},
		{name: "a drawing that panics", change: otherNameWritten, panicsThrough: panicsOnTheSecond},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folders := fixtureCopies(test)
			store := NewStore(folders, false, fixtures.NewRecordedTeller())
			drawn := Register(store, (&countedDrawing{runs: atomic.Int64{}, panicsThrough: testCase.panicsThrough}).draw)
			if err := store.Open(); err != nil {
				test.Fatalf("Open(fixtures) = %v, want no error", err)
			}
			testCase.change(test, folders)
			err := store.Reload(context.Background())
			served, drew := store.Current().Snapshot.Content.Profile.Person.Name, drawn.Current().name
			if err == nil || served != ownName || drew != ownName {
				test.Errorf("Reload = %v, serving %q drawn as %q; want a fault, serving %q drawn as it was", err, served, drew, ownName)
			}
		})
	}
}

// otherNameOnAFaultyBuild gives the author another name and leaves a manifest that does not read.
func otherNameOnAFaultyBuild(test *testing.T, folders Folders) {
	fixtures.ReplaceIn(test, folders.Content, profileFile, authorName, "name: "+otherName)
	faultyBuild(test, folders)
}

// otherNameWritten gives the author another name.
//
//wrapper:a case of the table names the change it writes
func otherNameWritten(test *testing.T, folders Folders) {
	fixtures.ReplaceIn(test, folders.Content, profileFile, authorName, "name: "+otherName)
}

// A reload refused tells the owner the site serves an older release, and the next reload that loads ends it.
func TestARefusedReleaseIsToldUntilAReloadLoads(test *testing.T) {
	folders := fixtureCopies(test)
	teller := fixtures.NewRecordedTeller()
	store := NewStore(folders, false, teller)
	if err := store.Open(); err != nil {
		test.Fatalf("Open(fixtures) = %v, want no error", err)
	}
	fixtures.ReplaceIn(test, folders.Content, profileFile, authorName, nameless)
	refused := store.Reload(context.Background())
	fixtures.ReplaceIn(test, folders.Content, profileFile, nameless, authorName)
	loaded := store.Reload(context.Background())
	told := []fixtures.Telling{{Way: fixtures.Fired, Key: "release-refused"}, {Way: fixtures.Resolved, Key: "release-refused"}}
	if refused == nil || loaded != nil || !slices.Equal(teller.Tellings(), told) {
		test.Errorf("a faulty reload = %v, a mended one = %v, telling %+v; want a fault, none, %+v", refused, loaded,
			teller.Tellings(), told)
	}
}

// A release refused by a coming out ends at a later coming out taken or a reload, and one refused by a reload ends at a
// reload alone, as a coming out still serves the folders before it.
func TestWhatEndsARefusedRelease(test *testing.T) {
	cases := []struct {
		name          string
		panicsThrough int64
		refuse        func(test *testing.T, store *Store)
		mend          func(test *testing.T, store *Store)
		told          []fixtures.Telling
	}{
		{
			name: "a refused reload, then a coming out", panicsThrough: panicsNever, refuse: reloadRefused, mend: comeOutTaken,
			told: []fixtures.Telling{{Way: fixtures.Fired, Key: "release-refused"}},
		},
		{
			name: "a refused coming out, then a coming out", panicsThrough: panicsOnTheSecond, refuse: comeOutRefused,
			mend: comeOutTaken,
			told: []fixtures.Telling{{Way: fixtures.Fired, Key: "release-refused"}, {Way: fixtures.Resolved, Key: "release-refused"}},
		},
		{
			name: "a refused coming out, then a reload", panicsThrough: panicsOnTheSecond, refuse: comeOutRefused,
			mend: reloadTaken,
			told: []fixtures.Telling{{Way: fixtures.Fired, Key: "release-refused"}, {Way: fixtures.Resolved, Key: "release-refused"}},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				teller := fixtures.NewRecordedTeller()
				store, _, _ := comingPostStore(test, testCase.panicsThrough, teller)
				time.Sleep(comingIn)
				testCase.refuse(test, store)
				testCase.mend(test, store)
				if got := teller.Tellings(); !slices.Equal(got, testCase.told) {
					test.Errorf("the owner was told %+v, want %+v", got, testCase.told)
				}
			})
		})
	}
}

// reloadRefused reloads a store whose author has lost his name, which its check refuses.
func reloadRefused(test *testing.T, store *Store) {
	fixtures.ReplaceIn(test, store.folders.Content, profileFile, authorName, nameless)
	if err := store.Reload(test.Context()); err == nil {
		test.Fatalf("Reload of a nameless author = no error, want a refusal")
	}
}

// reloadTaken reloads a store's folders, which load.
func reloadTaken(test *testing.T, store *Store) {
	if err := store.Reload(test.Context()); err != nil {
		test.Fatalf("Reload = %v, want no error", err)
	}
}

// comeOutRefused has the post dated later come out, which a drawing that panics refuses.
func comeOutRefused(test *testing.T, store *Store) {
	if err := store.comeOut(test.Context()); err == nil {
		test.Fatalf("a coming out whose drawing panics = no error, want a refusal")
	}
}

// comeOutTaken has the post dated later come out, which is swapped in.
func comeOutTaken(test *testing.T, store *Store) {
	if err := store.comeOut(test.Context()); err != nil {
		test.Fatalf("a coming out = %v, want no error", err)
	}
}

// A store reloads only once Open has loaded it first.
func TestAStoreNotOpenIsNotReloaded(test *testing.T) {
	if err := NewStore(fixtureCopies(test), false, fixtures.NewRecordedTeller()).Reload(context.Background()); !errors.Is(err, errNotOpen) {
		test.Errorf("Reload before Open = %v, want %v", err, errNotOpen)
	}
}

// A post dated later coming out composes and draws the release served once again, at its moment and with no reload,
// swaps it in, the post served, and wakes whoever waits on a swap.
func TestAPostComingOutIsDrawnOnceAndSwappedIn(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store, counted, drawn := comingPostStore(test, panicsNever, fixtures.NewRecordedTeller())
		swaps := store.Swaps()
		go store.Run(test.Context(), slog.New(slog.DiscardHandler))
		synctest.Wait()
		before, servedBefore := counted.runs.Load(), servesPost(drawn.Current().composition, comingSlug)
		time.Sleep(comingIn)
		synctest.Wait()
		after, servedAfter := counted.runs.Load(), servesPost(drawn.Current().composition, comingSlug)
		if before != 1 || servedBefore || after != 2 || !servedAfter || len(swaps) != 1 {
			test.Errorf("drawn %d times serving the post %t before its moment, %d times serving it %t at it, waking %d; "+
				"want once and not, twice and served, waking once", before, servedBefore, after, servedAfter, len(swaps))
		}
	})
}

// A post's coming out refused, a drawing panicking, is logged and told the owner once and tried no more: the release
// served stays until the next reload, and the store waits for it rather than spin.
func TestARefusedComingOutIsLoggedOnceAndNotTriedAgain(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		teller := fixtures.NewRecordedTeller()
		store, counted, drawn := comingPostStore(test, panicsThroughTheFifth, teller)
		records := make(chan slog.Record, readsEach)
		go store.Run(test.Context(), slog.New(fixtures.RecordedLog{Records: records}))
		time.Sleep(comingIn)
		synctest.Wait()
		time.Sleep(comingIn)
		synctest.Wait()
		levels := []slog.Level{}
		for range len(records) {
			levels = append(levels, (<-records).Level)
		}
		runs, served := counted.runs.Load(), servesPost(drawn.Current().composition, comingSlug)
		told := []fixtures.Telling{{Way: fixtures.Fired, Key: "release-refused"}}
		if runs != panicsOnTheSecond || served || !slices.Equal(levels, []slog.Level{slog.LevelError}) ||
			!slices.Equal(teller.Tellings(), told) {
			test.Errorf("drawn %d times, serving the post %t, logging %v, telling %+v; want twice, the post not served, "+
				"logging %v, telling %+v", runs, served, levels, teller.Tellings(), []slog.Level{slog.LevelError}, told)
		}
	})
}

// A store's run ends when its context does, with a post still to come out.
func TestAStoresRunEndsWithItsContext(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		store, _, _ := comingPostStore(test, panicsNever, fixtures.NewRecordedTeller())
		ctx, stop := context.WithCancel(context.Background())
		ended := make(chan struct{})
		go runThenClose(ctx, store, ended)
		synctest.Wait()
		stop()
		synctest.Wait()
		select {
		case <-ended:
		default:
			test.Errorf("the store's run goes on after its context ended, want it ended")
		}
	})
}

// runThenClose runs the store until the context ends, then closes the channel.
func runThenClose(ctx context.Context, store *Store, ended chan<- struct{}) {
	store.Run(ctx, slog.New(slog.DiscardHandler))
	close(ended)
}

// A store of the author's holds the drafts too, which the public's does not.
func TestAnAuthorsStoreHoldsTheDraftsAndThePublicsDoesNot(test *testing.T) {
	cases := []struct {
		name   string
		drafts bool
	}{
		{name: "the public's", drafts: false},
		{name: "the author's", drafts: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			store := NewStore(fixtureCopies(test), testCase.drafts, fixtures.NewRecordedTeller())
			if err := store.Open(); err != nil {
				test.Fatalf("Open(fixtures) = %v, want no error", err)
			}
			if held := servesPost(store.Current(), fixtureDraftSlug); held != testCase.drafts {
				test.Errorf("a store with drafts %t serves the draft %q: %t, want %t", testCase.drafts, fixtureDraftSlug, held, testCase.drafts)
			}
		})
	}
}

// comingPostStore is an open store of the fixture content with the post dated later beside its own, and its one
// drawing, which panics on the runs up to the one given, from the second on; it tells the owner through the teller.
func comingPostStore(test *testing.T, panicsThrough int64, teller Teller) (*Store, *countedDrawing, *Drawing[drawnName]) {
	folders := Folders{
		Content: fixtures.Copy(test, fixtures.ContentFolder(test)), Build: fixtures.BuildFolder(test),
		Drawn: fixtures.DrawnWith(test, comingPostPath),
	}
	fixtures.WriteIn(test, folders.Content, comingPostFile, comingPostText)
	store := NewStore(folders, false, teller)
	counted := &countedDrawing{runs: atomic.Int64{}, panicsThrough: panicsThrough}
	drawn := Register(store, counted.draw)
	if err := store.Open(); err != nil {
		test.Fatalf("Open(fixtures) = %v, want no error", err)
	}
	return store, counted, drawn
}

// servesPost is whether a composition serves the post of a slug in the site's own language.
func servesPost(composition *Composition, slug string) bool {
	return slices.ContainsFunc(composition.Site.Own.Posts, func(post compose.ComposedPost) bool { return post.Document.Head.Page.Slug == slug })
}

// Readers racing a swap each read a release whole, the old or the new, what a drawing drew of it beside the
// composition it drew from, which -race holds to no read torn by the swap.
func TestReadersRacingASwapReadAWholeRelease(test *testing.T) {
	folders := fixtureCopies(test)
	store := NewStore(folders, false, fixtures.NewRecordedTeller())
	drawn := Register(store, (&countedDrawing{runs: atomic.Int64{}, panicsThrough: panicsNever}).draw)
	if err := store.Open(); err != nil {
		test.Fatalf("Open(fixtures) = %v, want no error", err)
	}
	fixtures.ReplaceIn(test, folders.Content, profileFile, authorName, "name: "+otherName)
	reloaded := atomic.Bool{}
	var readers sync.WaitGroup
	for range racingReaders {
		readers.Go(func() { readUntilReloaded(test, drawn, &reloaded) })
	}
	err := store.Reload(context.Background())
	reloaded.Store(true)
	readers.Wait()
	if got := drawn.Current().name; err != nil || got != otherName {
		test.Errorf("Reload = %v, reading %q; want no error, %q", err, got, otherName)
	}
}

// readUntilReloaded reads what a drawing drew of the release served, again and again until the reload is done, each
// read held whole.
func readUntilReloaded(test *testing.T, drawn *Drawing[drawnName], reloaded *atomic.Bool) {
	for !reloaded.Load() {
		readWhole(test, drawn.Current())
	}
}

// readWhole holds what a reader racing a swap read to the old or the new name, drawn from the composition it came with.
func readWhole(test *testing.T, got drawnName) {
	if drewFrom := got.composition.Snapshot.Content.Profile.Person.Name; !slices.Contains([]string{ownName, otherName}, got.name) || got.name != drewFrom {
		test.Errorf("a reader racing a swap read %q drawn from %q, want the old or the new name, drawn from itself", got.name, drewFrom)
	}
}

// countedDrawing draws the author's name of each release and counts how many times it drew, panicking on its runs from
// the second up to panicsThrough, as a face whose template breaks would.
type countedDrawing struct {
	runs          atomic.Int64
	panicsThrough int64
}

// drawnName is what a counted drawing drew: the author's name, and the composition it drew it from.
type drawnName struct {
	name        string
	composition *Composition
}

// The first run of a counted drawing, which never panics, so a store opens
const firstRun int64 = 1

// draw draws the author's name of a composition, and counts it; it panics on the runs it panics on.
func (counted *countedDrawing) draw(composition *Composition) drawnName {
	if run := counted.runs.Add(1); run > firstRun && run <= counted.panicsThrough {
		panic("the drawing breaks") //nolint:forbidigo // a drawing that panics, which the store refuses
	}
	return drawnName{name: composition.Snapshot.Content.Profile.Person.Name, composition: composition}
}
