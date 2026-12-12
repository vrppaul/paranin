package release

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/vrppaul/paranin/internal/alert"
	"github.com/vrppaul/paranin/internal/compose"
)

// The key of the faults a post's coming out is refused with, which Run logs
const faultsKey = "faults"

// What a store refuses to reload before its first load, which Open alone makes
var errNotOpen = errors.New("the store reloads only once it is open")

// What the owner is told, by its key, while the site serves an older release than its folders hold, as a reload or a
// post coming out was refused, until a reload loads them
const (
	refusedKey     = "release-refused"
	refusedSummary = "Your site serves an older release: the newest was refused."
	refusedAction  = "The error beside it holds the faults: mend the content, then reload."
)

// refusal is what raised the alert of a release refused: a reload, whose folders stay unloaded until a reload loads
// them, or a post's coming out, which a later coming out or a reload mends; none while the alert is not open.
type refusal int

const (
	refusedByNone refusal = iota
	refusedByReload
	refusedByComingOut
)

// Teller tells the owner of a problem with an end: fired while it lasts, resolved when it ends.
type Teller interface {
	Fire(ctx context.Context, problem alert.Alert)
	Resolve(ctx context.Context, key string)
}

// Composition is a snapshot composed for the audience a store serves, at the moment it was composed: what every
// drawing a host registers draws from.
type Composition struct {
	Snapshot *Snapshot
	Audience compose.Audience
	Site     compose.Site
}

// served is a release as a store serves it: its composition, and what each drawing drew of it, by the place the
// drawing was registered at.
type served struct {
	composition *Composition
	drawn       []any
}

// drawer draws a composition as a host's drawing does, its value of that drawing's own type.
type drawer func(*Composition) any

// Store holds the release a running site serves. A load, or a post dated later coming out, composes the snapshot once
// for the store's audience, runs every drawing a host registered over that composition, and only then swaps the whole
// in, so a reader sees the old release or the new one, never a part of each; a step that fails leaves the old in place,
// and the owner is told until a reload loads the folders.
type Store struct {
	folders Folders
	// drafts is whether the site is composed for its author, who reads the drafts too
	drafts bool
	teller Teller
	// refusedBy is what raised the alert of a release refused that is open, which says what ends it
	refusedBy refusal
	// drawers and swaps are what the hosts registered, each read at every swap
	drawers []drawer
	swaps   []chan<- struct{}
	current atomic.Pointer[served]
	// changing lets one swap be worked out at a time, so a post coming out during a reload lands before it or after it
	changing sync.Mutex
}

// NewStore is a store of a release's folders that has loaded nothing yet, composing for the author where drafts says,
// else for the public, and telling the owner of a release refused: each host registers its drawing on it before it
// opens.
func NewStore(folders Folders, drafts bool, teller Teller) *Store {
	return &Store{
		folders: folders, drafts: drafts, teller: teller, refusedBy: refusedByNone, drawers: nil, swaps: nil,
		current: atomic.Pointer[served]{}, changing: sync.Mutex{},
	}
}

// Drawing is what a host draws of each release the store serves, of a type the host's own.
type Drawing[Value any] struct {
	store *Store
	place int
}

// Register takes a host's drawing on the store, which draws it over each release's composition before it serves the
// release; a drawing that panics refuses the release. Every host registers before the store opens: a drawing
// registered later would be missing from the release served, so the program cannot start.
func Register[Value any](store *Store, draw func(*Composition) Value) *Drawing[Value] {
	store.changing.Lock()
	defer store.changing.Unlock()
	if store.current.Load() != nil {
		panic("a drawing is registered after its store opened") //nolint:forbidigo // a fault of the program's start
	}
	store.drawers = append(store.drawers, func(composition *Composition) any { return draw(composition) })
	return &Drawing[Value]{store: store, place: len(store.drawers) - 1}
}

// Current is what the drawing drew of the release the store serves.
func (drawing *Drawing[Value]) Current() Value {
	// the store drew it by this drawing's own draw, so it is of this type
	value, _ := drawing.store.current.Load().drawn[drawing.place].(Value)
	return value
}

// Swaps wakes its reader each time the store swaps another release in; a wake still waiting stands for every swap
// after it.
func (store *Store) Swaps() <-chan struct{} {
	store.changing.Lock()
	defer store.changing.Unlock()
	swaps := make(chan struct{}, 1)
	store.swaps = append(store.swaps, swaps)
	return swaps
}

// Open loads the folders for the first time, once every host has registered its drawing; a site cannot start on a
// release that does not load or draw.
func (store *Store) Open() error {
	store.changing.Lock()
	defer store.changing.Unlock()
	return store.load()
}

// Current is the composition of the release the store serves.
func (store *Store) Current() *Composition {
	return store.current.Load().composition
}

// Reload loads the folders again and swaps the new release in, once the store is open, and tells the owner the site
// serves its folders again. On a fault it keeps the one it has, tells the owner, and hands back the faults, for
// whoever asked to log.
func (store *Store) Reload(ctx context.Context) error {
	store.changing.Lock()
	defer store.changing.Unlock()
	if store.current.Load() == nil {
		return errNotOpen
	}
	if err := store.load(); err != nil {
		store.tellRefused(ctx, err, refusedByReload)
		return err
	}
	store.endRefused(ctx)
	return nil
}

// tellRefused tells the owner the site serves an older release, as a new one was refused for a fault by a reload or a
// coming out, and keeps what raised it: a refused reload stays the cause until a reload loads. Its caller holds
// changing.
func (store *Store) tellRefused(ctx context.Context, err error, cause refusal) {
	if store.refusedBy != refusedByReload {
		store.refusedBy = cause
	}
	store.teller.Fire(ctx, alert.Alert{Key: refusedKey, Summary: refusedSummary, Action: refusedAction, Fault: err})
}

// endRefused tells the owner the site serves its newest release again, where he was told it did not. Its caller holds
// changing.
func (store *Store) endRefused(ctx context.Context) {
	if store.refusedBy == refusedByNone {
		return
	}
	store.refusedBy = refusedByNone
	store.teller.Resolve(ctx, refusedKey)
}

// load loads the folders and swaps the release in, its site the one the check composed where the public reads it. Its
// caller holds changing.
func (store *Store) load() error {
	moment := time.Now()
	snapshot, site, err := Load(store.folders, moment)
	if err != nil {
		return err
	}
	audience := compose.Audience{At: moment, Drafts: store.drafts}
	if store.drafts {
		// the check composed the public's site; the author's holds the drafts too
		site = compose.SiteOf(snapshot.Prepared, audience)
	}
	return store.swapIn(&Composition{Snapshot: snapshot, Audience: audience, Site: site})
}

// Run swaps the release in again, composed and drawn anew, each time a post dated later comes out, until the context
// ends. A post's coming out that fails is logged and told the owner, and the release served stays until the next
// reload.
func (store *Store) Run(ctx context.Context, logger *slog.Logger) {
	swaps := store.Swaps()
	refused := time.Time{}
	for {
		comesOut := store.Current().Site.Until
		select {
		case <-ctx.Done():
			return
		case <-swaps:
		case <-comingOut(comesOut, refused):
			if err := store.comeOut(ctx); err != nil {
				logger.ErrorContext(ctx, "the site is not drawn again as a post comes out", faultsKey, err.Error())
				refused = comesOut
			}
		}
	}
}

// comingOut is when the site next changes by the clock, as a post dated later comes out: never where none comes later,
// or where that post's coming out was refused already.
func comingOut(comesOut, refused time.Time) <-chan time.Time {
	if comesOut.IsZero() || comesOut.Equal(refused) {
		return nil
	}
	return time.After(time.Until(comesOut))
}

// comeOut composes and draws the snapshot served again once a post dated later has come out, and swaps it in; nothing
// where a reload since composed a site past that moment. A coming out refused is told the owner, and one swapped in
// ends what a refused coming out told, never what a refused reload did, as the folders still are not loaded.
func (store *Store) comeOut(ctx context.Context) error {
	store.changing.Lock()
	defer store.changing.Unlock()
	last, moment := store.Current(), time.Now()
	if last.Site.Until.IsZero() || moment.Before(last.Site.Until) {
		return nil
	}
	audience := compose.Audience{At: moment, Drafts: store.drafts}
	composition := &Composition{Snapshot: last.Snapshot, Audience: audience, Site: compose.SiteOf(last.Snapshot.Prepared, audience)}
	if err := store.swapIn(composition); err != nil {
		store.tellRefused(ctx, err, refusedByComingOut)
		return err
	}
	if store.refusedBy == refusedByComingOut {
		store.endRefused(ctx)
	}
	return nil
}

// swapIn runs every drawing over a composition and swaps the whole in, waking whoever waits on a swap; where a drawing
// panics, it keeps the release it served. Its caller holds changing.
func (store *Store) swapIn(composition *Composition) error {
	drawn := make([]any, 0, len(store.drawers))
	for _, draw := range store.drawers {
		value, err := drawnOrRefused(draw, composition)
		if err != nil {
			return err
		}
		drawn = append(drawn, value)
	}
	store.current.Store(&served{composition: composition, drawn: drawn})
	for _, swaps := range store.swaps {
		sendUnlessWaiting(swaps)
	}
	return nil
}

// drawnOrRefused is what a drawing drew of a composition, or, where it panicked, a fault that names the panic and the
// stack it came up, so the release is refused and the process goes on serving the last.
func drawnOrRefused(draw drawer, composition *Composition) (drawn any, err error) {
	defer refusePanic(&err)
	return draw(composition), nil
}

// refusePanic turns a drawing's panic, where one came up, into the fault its release is refused with. A deferred call
// reads the stack before the panic has left the frames it came from, so the stack still holds them.
func refusePanic(err *error) {
	if cause := recover(); cause != nil {
		*err = fmt.Errorf("a drawing of the release panicked: %v\n%s", cause, debug.Stack())
	}
}
