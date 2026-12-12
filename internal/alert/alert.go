// Package alert is paranin's side of the platform's alert contract (the infra repository's docs/contract.md, "Lines"):
// an error line tells the owner nothing by itself, so a part that wants him told says so here, and the platform makes
// the alert. A happening is told once; a problem fires, is told again while it lasts, and is resolved once it ends.
package alert

import (
	"context"
	"crypto/rand"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"
)

// Alert is what a part tells the owner. Key names it, the same while it lasts: lowercase letters, digits, `-`, `:` and
// `.`, at most 100 characters. Summary is one sentence, the same while it lasts, since a new summary is told as a new
// alert; Action is what to look at, empty where the part does not know.
type Alert struct {
	Key     string
	Summary string
	Action  string
}

// Teller tells the owner of a happening or a problem. Delivery is a line of the log today; another is added code.
type Teller interface {
	// Once tells a happening with no end.
	Once(ctx context.Context, told Alert)
	// Fire tells a problem, unless it is open with the same summary and action already.
	Fire(ctx context.Context, problem Alert)
	// Resolve tells that the open problem of a key has ended; nothing where none is open.
	Resolve(ctx context.Context, key string)
}

// state is where an alert stands, as the contract names it.
type state string

const (
	stateFiring   state = "firing"
	stateResolved state = "resolved"
	stateOnce     state = "once"
)

// The fields of an alert line, and the value that makes the line an alert event
const (
	eventKey   = "event"
	alertEvent = "alert"
	idKey      = "id"
	alertKey   = "alert"
	stateKey   = "state"
	summaryKey = "summary"
	actionKey  = "action"
)

// The level of an alert line: a warning, since what it tells is no fault of the process's own
const lineLevel = slog.LevelWarn

// What the log says after each alert line: a count of the one event it is, as the contract asks of a service that
// writes events, so the platform sees an alert line lost on its way
const (
	countLog      = "the alerts since the last count"
	emittedKey    = "emitted"
	eventsCounted = 1
)

// How often Run tells each open problem again: the contract asks for its firing line at least every 30 minutes, and 20
// leaves ten for a line late on its way
const repeatInterval = 20 * time.Minute

// Lines tells each alert as a line of the log, at Warn, its message the summary, which the platform reads as an alert
// event. It keeps the problems open, so Run tells them again while they last and Resolve tells each end once.
type Lines struct {
	logger *slog.Logger
	// telling holds one change of the open problems and its line at a time, so a problem's lines keep their order
	telling sync.Mutex
	open    map[string]Alert
}

// NewLines is a teller that writes its lines to a logger.
func NewLines(logger *slog.Logger) *Lines {
	return &Lines{logger: logger, telling: sync.Mutex{}, open: map[string]Alert{}}
}

// Once tells a happening.
func (lines *Lines) Once(ctx context.Context, told Alert) {
	lines.telling.Lock()
	defer lines.telling.Unlock()
	lines.write(ctx, told, stateOnce)
}

// Fire tells a problem where it is new or tells otherwise than it did, and keeps it open.
func (lines *Lines) Fire(ctx context.Context, problem Alert) {
	lines.telling.Lock()
	defer lines.telling.Unlock()
	if lines.open[problem.Key] == problem {
		return
	}
	lines.open[problem.Key] = problem
	lines.write(ctx, problem, stateFiring)
}

// Resolve tells the end of the problem of a key, where one is open, and forgets it.
func (lines *Lines) Resolve(ctx context.Context, key string) {
	lines.telling.Lock()
	defer lines.telling.Unlock()
	problem, isOpen := lines.open[key]
	if !isOpen {
		return
	}
	delete(lines.open, key)
	lines.write(ctx, problem, stateResolved)
}

// Run tells each open problem again while it lasts, as the contract asks, until the context ends.
func (lines *Lines) Run(ctx context.Context) {
	ticker := time.NewTicker(repeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			lines.repeat(ctx)
		}
	}
}

// repeat tells each open problem again, in the order of their keys.
func (lines *Lines) repeat(ctx context.Context) {
	lines.telling.Lock()
	defer lines.telling.Unlock()
	for _, key := range slices.Sorted(maps.Keys(lines.open)) {
		lines.write(ctx, lines.open[key], stateFiring)
	}
}

// write writes an alert's line in a state, then its count. Its caller holds telling.
func (lines *Lines) write(ctx context.Context, told Alert, standing state) {
	attributes := []slog.Attr{
		slog.String(eventKey, alertEvent), slog.String(idKey, rand.Text()), slog.String(alertKey, told.Key),
		slog.String(stateKey, string(standing)), slog.String(summaryKey, told.Summary),
	}
	if told.Action != "" {
		attributes = append(attributes, slog.String(actionKey, told.Action))
	}
	lines.logger.LogAttrs(ctx, lineLevel, told.Summary, attributes...)
	lines.logger.InfoContext(ctx, countLog, slog.Int(emittedKey, eventsCounted))
}
