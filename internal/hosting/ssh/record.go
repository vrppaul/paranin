package ssh

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"time"

	charmssh "charm.land/ssh"

	"github.com/vrppaul/paranin/internal/clients"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/events"
	"github.com/vrppaul/paranin/internal/face/tui"
	"github.com/vrppaul/paranin/internal/look"
	"github.com/vrppaul/paranin/internal/routes"
	"github.com/vrppaul/paranin/internal/visitors"
	"github.com/vrppaul/paranin/internal/words"
)

// Recorder takes what a reader did, never making them wait, and says whether a letter came too soon after its
// reader's visit began, unless its form says it was open long enough, the letter waiting on it a moment at most. The
// events package's recorder is one.
type Recorder interface {
	Record(event events.Event)
	LetterTooSoon(ctx context.Context, sending events.Event, formOpen time.Duration) bool
}

// How long the TUI's form says it was open: nothing, as the session is its visit and no tab outlives it
const formOpenUnsaid time.Duration = 0

// Visitors names a reader by the address and the client they arrive with, keeping neither. The visitors package's
// are one.
type Visitors interface {
	Of(arrival visitors.Arrival) events.Visitor
}

// The variable a reader's client sets in the session's environment to ask not to be counted, as SetEnv
// DO_NOT_TRACK=1 in their SSH configuration does, and the value that asks it
const (
	doNotTrackVariable = "DO_NOT_TRACK"
	doNotTrackSet      = doNotTrackVariable + "=1"
)

// sessionRecorded is the context key a session's record is held by, from the middleware that makes it to the TUI it
// witnesses.
type sessionRecorded struct{}

// sessionRecorder makes the record of each session: it names the reader, and once the session's TUI has shown its
// first page, records what the reader does until it closes.
type sessionRecorder struct {
	recorder Recorder
	visitors Visitors
}

// recording records a session: the TUI witnessed through the record the context holds, and the session's close.
func (recording sessionRecorder) recording(next charmssh.Handler) charmssh.Handler {
	return recordedSession{sessionRecorder: recording, next: next}.serve
}

// recordedSession is a session handler that records its sessions.
type recordedSession struct {
	sessionRecorder
	next charmssh.Handler
}

func (recorded recordedSession) serve(session charmssh.Session) {
	terminal, _, _ := session.Pty()
	arrival := visitors.Arrival{
		Address: clients.AddressOf(session.RemoteAddr().String()), Agent: session.Context().ClientVersion(),
		OptedOut: slices.Contains(session.Environ(), doNotTrackSet),
	}
	record := &sessionRecord{
		mutex: sync.Mutex{}, recorder: recorded.recorder, visitor: recorded.visitors.Of(arrival), session: sessionNameOf(session.Context()),
		columns: terminal.Window.Width, rows: terminal.Window.Height, opened: time.Time{}, shown: document.PageOf(document.PageNone),
		pages: 0,
	}
	session.Context().SetValue(sessionRecorded{}, record)
	recorded.next(session)
	record.close()
}

// showedTUIIn is whether the session a context belongs to showed its TUI: one that showed no page is a probe.
func showedTUIIn(ctx context.Context) bool {
	witness := witnessIn(ctx)
	return witness != nil && witness.showedTUI()
}

// witnessIn is the record a session's context holds, which its TUI is witnessed by; none before its handlers start.
func witnessIn(ctx context.Context) *sessionRecord {
	// the recording middleware sets it before the TUI's, and nothing else sets the key
	record, _ := ctx.Value(sessionRecorded{}).(*sessionRecord)
	return record
}

// sessionRecord is the record of one session, the witness of its TUI: the reader, named once as the session began; the
// session's own name, which the record's visit is kept by whether or not the reader is counted; the size of their
// terminal; and since the TUI showed its first page, when that was, the page it shows, and how many it has shown.
type sessionRecord struct {
	mutex    sync.Mutex
	recorder Recorder
	visitor  events.Visitor
	session  string
	columns  int
	rows     int
	opened   time.Time
	shown    document.Page
	pages    int
}

// Saw records what the reader did: the session opened with the first page shown, and each page after; a command, a
// search, a step of the form, a copy, a theme.
func (record *sessionRecord) Saw(happening tui.Happening) {
	record.mutex.Lock()
	defer record.mutex.Unlock()
	switch typed := happening.(type) {
	case tui.PageShown:
		record.pageShown(typed.Page)
	case tui.CommandRan:
		record.record(events.CommandRun{Command: commandsRun()[typed.Command]})
	case tui.SearchRan:
		record.record(events.SearchRun{Found: events.FoundOf(typed.Found)})
	case tui.FormStepped:
		record.record(events.FormStep{Step: formSteps()[typed.Step], Field: typed.Field.Name()})
	case tui.Copied:
		record.record(events.Copy{Copied: typed.Found})
	case tui.ThemeSet:
		record.record(events.ThemeSet{Theme: themeNames()[typed.Theme]})
	}
}

// letterTooSoon is whether the session's letter, sent now, came sooner after the session's visit began than a person
// writes one, as the recorder judges it.
func (record *sessionRecord) letterTooSoon(ctx context.Context) bool {
	record.mutex.Lock()
	sending := record.eventOf(events.LetterSent{})
	// the recorder may take a moment to answer, and the session's other acts are not held while it does
	record.mutex.Unlock()
	return record.recorder.LetterTooSoon(ctx, sending, formOpenUnsaid)
}

// letterRecorded records a letter of the session's, sent or withheld.
func (record *sessionRecord) letterRecorded(detail events.Detail) {
	record.mutex.Lock()
	defer record.mutex.Unlock()
	record.record(detail)
}

// pageShown records a page shown, the session's opening first where it is the first.
func (record *sessionRecord) pageShown(page document.Page) {
	record.shown = page
	if record.opened.IsZero() {
		record.opened = time.Now()
		record.record(events.SessionOpen{Columns: record.columns, Rows: record.rows})
	}
	record.pages++
	// a page shown answers no request, so it has no answer time
	record.record(events.PageView{Prefetch: false, Took: 0})
}

// close records the session's close, how long it lasted and how many pages it showed, where its TUI opened.
func (record *sessionRecord) close() {
	record.mutex.Lock()
	defer record.mutex.Unlock()
	if record.opened.IsZero() {
		return
	}
	record.record(events.SessionClose{LastedSeconds: int64(time.Since(record.opened) / time.Second), Pages: record.pages})
}

// showedTUI is whether the session's TUI showed a page: a session that showed none is a probe.
func (record *sessionRecord) showedTUI() bool {
	record.mutex.Lock()
	defer record.mutex.Unlock()
	return !record.opened.IsZero()
}

// record records an event of the session's.
func (record *sessionRecord) record(detail events.Detail) {
	record.recorder.Record(record.eventOf(detail))
}

// eventOf is an event of the session, of a detail, of the reader, on the page it shows, by its address and its kind.
func (record *sessionRecord) eventOf(detail events.Detail) events.Event {
	return events.Event{
		Face: events.FaceSSH, Format: events.FormatTUI, Visitor: record.visitor, Page: routes.Path(record.shown, routes.FormatChosen),
		PageKind: events.PageKind(record.shown.Kind), OwnAddress: record.shown.OwnAddress(),
		Language: cmp.Or(record.shown.Translation, words.English), Referrer: events.Referrer{Host: "", Page: ""},
		Campaign: events.Campaign{Source: "", Medium: "", Name: ""}, Session: record.session, Detail: detail,
	}
}

// commandsRun are the record's commands, by what a line of the TUI's command line ran.
func commandsRun() map[tui.CommandKind]events.Command {
	return map[tui.CommandKind]events.Command{
		tui.CommandQuit: events.CommandQuit, tui.CommandQuitAll: events.CommandQuitAll, tui.CommandEdit: events.CommandEdit,
		tui.CommandHelp: events.CommandHelp, tui.CommandHire: events.CommandHire, tui.CommandPlace: events.CommandPlace,
		tui.CommandUnknown: events.CommandUnknown,
	}
}

// formSteps are the record's steps of the form, by the TUI's.
func formSteps() map[tui.FormStep]events.Step {
	return map[tui.FormStep]events.Step{
		tui.FormOpened: events.StepOpened, tui.FormAsked: events.StepAsked, tui.FormSending: events.StepSending, tui.FormClosed: events.StepClosed,
	}
}

// themeNames are the record's themes, by the design's.
func themeNames() map[look.Theme]events.Theme {
	return map[look.Theme]events.Theme{look.ThemeLight: events.ThemeLight, look.ThemeDark: events.ThemeDark}
}
