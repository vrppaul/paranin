// Package ssh serves the TUI over SSH as a kiosk, not a shell (docs/REQUIREMENTS.md): anyone may connect without a
// key or a password (FR-1), a session with a terminal reads the site and opens on the blog page its user's name reaches
// (D26), and nothing else is served (SEC-1, SEC-2). A session with no terminal is refused, a panic ends only its own
// session, limits on time and memory bound what a connection can cost, and caps bound how many connections and
// sessions are open (SEC-3 to SEC-7). No line of the log holds an address: a session that showed the TUI is logged as
// it closes, by its name; a refused connection, or a session that showed none, is a probe, its address handed to a
// file the host's blocker reads and the log summing the probes up once a minute (probes.go; SEC-13, SEC-15). What
// each session's reader does is recorded once its TUI shows a page (record.go), the reader named for the day and never
// by address, and unnamed where their client sets DO_NOT_TRACK=1.
//
// A panic in the TUI is logged with its session and stack and passed up to Bubble Tea, which ends the session. The
// server alone ends sessions: no session's program answers the server's signals, so a stop waits for the open ones.
// Each session draws the site as it stood when it opened, so a reload or a post coming out reaches later sessions.
package ssh

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"runtime/debug"
	"slices"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	charmssh "charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	"charm.land/wish/v2/bubbletea"

	"github.com/vrppaul/paranin/internal/clients"
	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/face/tui"
	"github.com/vrppaul/paranin/internal/release"
)

// The keys of the log's values.
const (
	sessionKey = "session"
	lastedKey  = "lasted"
	panicKey   = "panic"
	stackKey   = "stack"
	// The counts of requests a session refused, by reason.
	unreadableKey     = "unreadable"
	unreadVariableKey = "unread_variable"
	setAlreadyKey     = "set_already"
	tooLongKey        = "too_long"
)

// longestLoggedText is the most bytes of a client's text a probe holds, twice the longest user name a system takes;
// textCut marks where a longer one is cut.
const (
	longestLoggedText = 64
	textCut           = "…"
)

// Settings configure the server. OpeningTimeout is how long a connection may take, handshake included, to start its
// session; IdleTimeout and MaxTimeout bound a session.
type Settings struct {
	// HostKeyPath is the host key file, created on the first start if missing (SEC-10).
	HostKeyPath    string
	OpeningTimeout time.Duration
	IdleTimeout    time.Duration
	MaxTimeout     time.Duration
	// SessionCap is the most sessions open at once, all clients together (SEC-6): a host sizes it by the memory it
	// leaves them
	SessionCap int
	// Letters take the letters written in a session's form, the inbox the web's form writes to
	Letters tui.LetterTaker
	// Recorder records what each session's reader does, each named by Visitors
	Recorder Recorder
	Visitors Visitors
	// Probes keep each probe's address for the host's blocker and sum the probes up in the log, once their Run runs
	Probes *Probes
}

// Server serves the TUI to each session with a terminal.
type Server struct {
	server *charmssh.Server
}

// sessions open each session's TUI on what the current release draws, its form writing to the letters.
type sessions struct {
	logger  *slog.Logger
	drawn   *release.Drawing[*tui.Holdings]
	letters tui.LetterTaker
}

// guard logs each session that showed the TUI and notes any other as a probe, and ends one that panics, leaving the
// server up.
type guard struct {
	logger *slog.Logger
	probes *Probes
}

// New returns a server of the site the store serves. It registers its drawing on the store, which must not be open yet.
func New(store *release.Store, logger *slog.Logger, settings Settings) (*Server, error) {
	opening := sessions{logger: logger, drawn: release.Register(store, draw), letters: settings.Letters}
	watching := guard{logger: logger, probes: settings.Probes}
	recording := sessionRecorder{recorder: settings.Recorder, visitors: settings.Visitors}
	life := connectionLife{
		openingTimeout: settings.OpeningTimeout, registry: newConnectionRegistry(settings.SessionCap), probes: settings.Probes,
	}
	// wish lists middleware innermost first. Outermost first they run: the log, the panic guard, the record, the
	// refusal of a session with no terminal, the TUI.
	server, err := wish.NewServer(
		wish.WithHostKeyPath(settings.HostKeyPath),
		wish.WithIdleTimeout(settings.IdleTimeout),
		wish.WithMaxTimeout(settings.MaxTimeout),
		life.apply,
		sessionLimits{logger: logger, probes: settings.Probes}.apply,
		wish.WithMiddleware(
			bubbletea.Middleware(opening.open),
			activeterm.Middleware(),
			recording.recording,
			watching.recovering,
			watching.logging,
		),
	)
	if err != nil {
		return nil, fmt.Errorf("make the SSH server with the host key %q: %w", settings.HostKeyPath, err)
	}
	return &Server{server: server}, nil
}

// Serve serves sessions on the listener until the server shuts down.
func (server *Server) Serve(listener net.Listener) error {
	if err := server.server.Serve(listener); err != nil {
		return fmt.Errorf("serve SSH at %s: %w", listener.Addr(), err)
	}
	return nil
}

// Shutdown stops taking sessions and waits for the open ones to end. If the context ends first it closes them and stops
// cleanly: a session open at a stop is no fault, as a reader may keep one open as long as the limits allow.
func (server *Server) Shutdown(ctx context.Context) error {
	err := server.server.Shutdown(ctx)
	if err == nil {
		return nil
	}
	if ctx.Err() == nil {
		return fmt.Errorf("shut the SSH server down: %w", err)
	}
	if err := server.server.Close(); err != nil {
		return fmt.Errorf("close the sessions still open: %w", err)
	}
	return nil
}

// draw returns what a release's sessions hold: the pages and their filtered views, and the blog in each language, its
// notices among it, with the site's words of the frame, worked out once for every session the release serves.
func draw(composition *release.Composition) *tui.Holdings {
	site := composition.Site
	documents := slices.Concat(compose.DocumentsOf(site.Pages), compose.ViewsOf(site.Pages))
	for _, blog := range site.Blogs() {
		documents = append(documents, blog.Served()...)
	}
	return tui.HoldingsOf(tui.Drawing{Documents: documents, Frames: site.Frames(), Site: site.Addresses})
}

// open starts a session's TUI at the terminal's size, on the page its user's name reaches (D26), its form writing
// from the client's address, witnessed by the session's record, which judges each letter before the letters take it.
func (opening sessions) open(session charmssh.Session) (tea.Model, []tea.ProgramOption) {
	terminal, _, _ := session.Pty()
	record := witnessIn(session.Context())
	opened := tui.Session{
		ReachedBy: session.User(), Width: terminal.Window.Width, Height: terminal.Window.Height, Today: time.Now(),
		Letters: sessionLetters{letters: opening.letters, record: record}, Client: clients.AddressOf(session.RemoteAddr().String()),
		Witness: record,
	}
	model := watchedModel{logger: opening.logger, model: tui.New(opening.drawn.Current(), opened), session: sessionNameOf(session.Context())}
	return model, []tea.ProgramOption{tea.WithoutSignalHandler()}
}

// watchedModel is a session's TUI that logs its panics, with the session's name and the stack, before they reach
// Bubble Tea, which ends the session.
type watchedModel struct {
	logger  *slog.Logger
	model   tea.Model
	session string
}

func (watched watchedModel) Init() tea.Cmd {
	defer watched.passPanicOn()
	return watched.model.Init()
}

func (watched watchedModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	defer watched.passPanicOn()
	next, command := watched.model.Update(message)
	watched.model = next
	return watched, command
}

func (watched watchedModel) View() tea.View {
	defer watched.passPanicOn()
	return watched.model.View()
}

// passPanicOn logs a panic of the TUI and passes it on to Bubble Tea, whose recovery is set before Init runs.
func (watched watchedModel) passPanicOn() {
	if cause := recover(); cause != nil {
		logPanic(watched.logger, watched.session, cause)
		panic(cause) //nolint:forbidigo // one already caught, passed on to the recovery that ends the session
	}
}

// logPanic logs a panic with its stack. Deferred calls reach it before the panic leaves its frames, so the stack holds
// them.
func logPanic(logger *slog.Logger, session string, cause any) {
	logger.Error("a session panicked", sessionKey, session, panicKey, fmt.Sprint(cause), stackKey, string(debug.Stack()))
}

// logging logs a session that showed the TUI as it closes, with its name and its length, and notes any other as a
// probe.
func (watching guard) logging(next charmssh.Handler) charmssh.Handler {
	return loggedSession{guard: watching, next: next}.serve
}

// recovering ends a session that panics and logs the panic; the server and other sessions go on.
func (watching guard) recovering(next charmssh.Handler) charmssh.Handler {
	return recoveredSession{guard: watching, next: next}.serve
}

// loggedSession is a session handler that logs its sessions.
type loggedSession struct {
	guard
	next charmssh.Handler
}

// serve serves a session and, as it ends, logs it where its TUI showed a page, or notes it as a probe; the record,
// which the next handlers set, says which.
func (logged loggedSession) serve(session charmssh.Session) {
	opened := time.Now()
	logged.next(session)
	if showedTUIIn(session.Context()) {
		logged.logger.Info("the session closed", sessionKey, sessionNameOf(session.Context()), lastedKey, time.Since(opened))
		return
	}
	logged.probes.note(session.RemoteAddr().String(), tuiUnshown, session.User())
}

// cutText is text a client sent, cut to longestLoggedText where a character begins; whoever writes it quotes it.
func cutText(text string) string {
	if len(text) <= longestLoggedText {
		return text
	}
	cut := longestLoggedText
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + textCut
}

// recoveredSession is a session handler whose panics end only its own session.
type recoveredSession struct {
	guard
	next charmssh.Handler
}

func (recovered recoveredSession) serve(session charmssh.Session) {
	defer recovered.catch(session)
	recovered.next(session)
}

// catch logs a panic that ended the session.
func (recovered recoveredSession) catch(session charmssh.Session) {
	if cause := recover(); cause != nil {
		logPanic(recovered.logger, sessionNameOf(session.Context()), cause)
	}
}
