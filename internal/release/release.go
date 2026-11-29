// Package release holds what the site serves: a release's content, its front-end build and its pages' cards, loaded
// together and held as one snapshot that nothing changes after, which a store swaps whole (docs/ARCHITECTURE.md,
// ADR-0003, ADR-0004, ADR-0005). A page names the files of the build it was drawn with, so the parts are never swapped
// apart: a load that fails in any keeps all as they were. The content and the cards are held, beside their own loads,
// to checks the composition root hands in from the parts over a release, which it knows nothing of. What a host
// draws from a snapshot is worked out once for each, and again once what it drew lapses (Derived). Watch looks at
// folders in a goroutine of its own, until its context ends, and says when they changed and held still, for whoever
// reloads or draws again (watch.go). A folder on disk is read so no read leaves it (ReadFolder).
package release

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/content"
)

// Folders are where a release is read from on disk, by their paths: its content, its front-end build, and the cards the
// build drew of its pages.
type Folders struct {
	Content string
	Build   string
	Cards   string
}

// Paths are the paths of every folder of a release, which a watch looks at.
func (folders Folders) Paths() []string {
	return []string{folders.Content, folders.Build, folders.Cards}
}

// ReadFolder reads a folder on disk through one root (os.Root), opened for the read and closed after it: no read
// leaves the folder, by a link inside it among others, and every file of the read comes from the folder its path
// named as the read began, so a release switched in by a link while one is read is read whole at the next.
func ReadFolder[Value any](folderPath string, read func(fs.FS) (Value, error)) (Value, error) {
	root, err := os.OpenRoot(folderPath)
	if err != nil {
		var none Value
		return none, fmt.Errorf("open the folder %q: %w", folderPath, err)
	}
	value, err := read(root.FS())
	return value, errors.Join(err, root.Close())
}

// Snapshot is a release as one load read it.
type Snapshot struct {
	Content *content.Snapshot
	Build   *assets.Build
	Cards   *assets.Cards
}

// Checks are what the parts over a release hold it to beyond each part's own load, which the composition root hands
// in, since a release knows nothing of them. Each hands back the faults it finds, none where it finds none.
type Checks struct {
	// Content holds the content, as soon as it loads, to no two of its pages sharing an address, and to each link of a
	// post inside the site leading to a page and, where it names one, a section of it
	Content func(*content.Snapshot) error
	// Cards holds the cards, once they and the content load, to one for every page a preview shows, now or as a post
	// dated later comes out
	Cards func(*content.Snapshot, *assets.Cards) error
}

// Load reads the three parts of a release and checks each whole, the content by its check too: a snapshot, or every
// fault of any part. Once all load, it holds them together: a snapshot, or the faults of every page whose card the
// cards lack, and of every widget a post shows whose code the build lacks or whose props its schema refuses.
func Load(folders Folders, checks Checks) (*Snapshot, error) {
	loaded, contentErr := ReadFolder(folders.Content, content.Load)
	if contentErr == nil {
		contentErr = checks.Content(loaded)
	}
	build, buildErr := ReadFolder(folders.Build, assets.Load)
	cards, cardsErr := ReadFolder(folders.Cards, assets.LoadCards)
	if err := errors.Join(contentErr, buildErr, cardsErr); err != nil {
		return nil, err
	}
	if err := errors.Join(checks.Cards(loaded, cards), widgetFaults(loaded, build)); err != nil {
		return nil, err
	}
	return &Snapshot{Content: loaded, Build: build, Cards: cards}, nil
}

// What a post is refused with that shows a widget the build holds no code for, by the widget's name and its
// component's path from web/; and one that shows a widget with a prop its schema refuses, by the widget's name, the
// prop's place in its props, a JSON Pointer, and what the schema says of it
const (
	noCodeProblem       = "shows the widget %q, whose component, web/%s, the page's build holds no code of"
	refusedPropsProblem = "shows the widget %q with props%s its schema refuses: %s"
)

// widgetFaults are the faults of every widget a post shows, in any language and version, whose code the build lacks or
// whose props its schema refuses, each where the post's file shows it; none where the build holds every one and its
// schema takes its props.
func widgetFaults(loaded *content.Snapshot, build *assets.Build) error {
	faults := content.Faults{}
	for _, shown := range shownWidgets(loaded) {
		name := shown.Widget.Name
		if !build.HoldsWidget(name) {
			faults = append(faults, content.Fault{File: shown.File, Field: "", Line: shown.Line, Kind: content.FaultNamesNothing, Problem: fmt.Sprintf(noCodeProblem, name, assets.WidgetSource(name))})
		}
		for _, refused := range build.RefusedProps(name, shown.Widget.Props) {
			faults = append(faults, content.Fault{File: shown.File, Field: "", Line: shown.Line, Kind: content.FaultRefusedProps, Problem: fmt.Sprintf(refusedPropsProblem, name, refused.Prop, refused.Rule)})
		}
	}
	if len(faults) > 0 {
		return faults
	}
	return nil
}

// shownWidgets are the widgets the posts of a snapshot show, in every language.
func shownWidgets(loaded *content.Snapshot) []content.ShownWidget {
	shown := []content.ShownWidget{}
	for _, edition := range loaded.Editions() {
		for _, post := range edition.Posts {
			shown = append(shown, post.Widgets...)
		}
	}
	return shown
}

// Store holds the release a running site serves. Each load makes a whole snapshot and swaps it in at once, so a
// reader sees the old one or the new one, never one half loaded; a load that fails leaves the old in place.
type Store struct {
	folders Folders
	checks  Checks
	current atomic.Pointer[Snapshot]
	// reloading lets one load run at a time, so an older read never lands after a newer one
	reloading sync.Mutex
}

// Open loads the folders for the first time, held to the checks at each load; a site cannot start on a release that
// does not load.
func Open(folders Folders, checks Checks) (*Store, error) {
	store := &Store{folders: folders, checks: checks, current: atomic.Pointer[Snapshot]{}, reloading: sync.Mutex{}}
	if err := store.Reload(); err != nil {
		return nil, err
	}
	return store, nil
}

// Current is the snapshot loaded last.
func (store *Store) Current() *Snapshot {
	return store.current.Load()
}

// Reload loads the folders again and swaps the new snapshot in. On a fault it keeps the one it has and hands back
// the faults, for whoever asked to log.
func (store *Store) Reload() error {
	store.reloading.Lock()
	defer store.reloading.Unlock()
	snapshot, err := Load(store.folders, store.checks)
	if err != nil {
		return err
	}
	store.current.Store(snapshot)
	return nil
}

// Derived is a value worked out from the store's snapshots at a moment, once for each snapshot a reader meets, and
// kept until the store holds another or the moment its work says it lapses at comes: what a host draws from a release,
// which no request or session works out again.
type Derived[Value any] struct {
	store *Store
	work  Work[Value]
	// last is the value of the last snapshot a reader met
	last atomic.Pointer[derivation[Value]]
}

// Work works a value out from a snapshot at a moment, and says when it lapses: the zero time where it holds as long as
// its snapshot.
type Work[Value any] func(snapshot *Snapshot, moment time.Time) (Value, time.Time)

// derivation is a value, the snapshot it was worked out from and when it lapses, the zero time where it never does.
type derivation[Value any] struct {
	snapshot *Snapshot
	value    Value
	lapses   time.Time
}

// Derive is a value the store's snapshots make, by the work that makes it.
func Derive[Value any](store *Store, work Work[Value]) *Derived[Value] {
	return &Derived[Value]{store: store, work: work, last: atomic.Pointer[derivation[Value]]{}}
}

// DeriveFromContent is a value the content of the store's snapshots makes alone, which holds as long as its snapshot:
// the zero time (Work).
func DeriveFromContent[Value any](store *Store, work func(*content.Snapshot) Value) *Derived[Value] {
	return Derive(store, func(snapshot *Snapshot, _ time.Time) (Value, time.Time) { return work(snapshot.Content), time.Time{} })
}

// Current is the value of the store's current snapshot at a moment.
//
//wrapper:names the snapshot a reader meets, the store's current one, which Of is handed
func (derived *Derived[Value]) Current(moment time.Time) Value {
	return derived.Of(derived.store.Current(), moment)
}

// Of is the value of a snapshot at a moment, the one kept where it holds: a value worked out from a snapshot another
// value is worked out from in turn reads the same snapshot, though the store swaps in another meanwhile. The value of
// the snapshot asked for replaces the one kept, an older snapshot's too, so readers of two snapshots at once may work a
// value out again; none is ever handed a value of another snapshot.
func (derived *Derived[Value]) Of(snapshot *Snapshot, moment time.Time) Value {
	found := derived.last.Load()
	if found.holds(snapshot, moment) {
		return found.value
	}
	value, lapses := derived.work(snapshot, moment)
	worked := &derivation[Value]{snapshot: snapshot, value: value, lapses: lapses}
	derived.last.CompareAndSwap(found, worked)
	return worked.value
}

// holds is whether a derivation, none where nothing was worked out yet, is the value of a snapshot at a moment: worked
// out from it, and not lapsed by then.
func (found *derivation[Value]) holds(snapshot *Snapshot, moment time.Time) bool {
	return found != nil && found.snapshot == snapshot && (found.lapses.IsZero() || moment.Before(found.lapses))
}
