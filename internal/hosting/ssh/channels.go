package ssh

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"slices"

	charmssh "charm.land/ssh"
	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/time/rate"
)

// The largest terminal a session is drawn for, in columns and rows. A cell costs about 240 bytes, so this size bounds
// what a session costs, the cost the composition root sizes the sessions' cap by, and a 4K screen at a common font
// fits. A larger terminal is drawn at this size, not refused.
const (
	widestTerminal  = 400
	tallestTerminal = 150
)

// How fast a session's input reaches the TUI, in bytes a second, and how much may come at once. A typist or a held key
// sends under 200 bytes a second; an ordinary paste, or the terminal's answers as the TUI opens, a few kilobytes at
// once. A wheel step is 10 to 15 bytes, so the burst carries about 300 steps and the wheel then runs at about 15 a
// second. At the largest terminal the costliest key costs the TUI 2.8 ms, so a flood at this pace takes up to half a
// core, and a paste left open grows by under a megabyte an hour.
const (
	inputRate  = 192
	inputBurst = 4 << 10
)

// The channel kind of a session and its request types: a terminal and its resize, a subsystem, and an environment
// variable (RFC 4254, 6.1, 6.2, 6.7, 6.5, 6.4).
const (
	sessionChannel       = "session"
	terminalRequestType  = "pty-req"
	windowChangeType     = "window-change"
	subsystemRequestType = "subsystem"
	environmentType      = "env"
)

// terminalAsked is the payload of a terminal request (RFC 4254).
type terminalAsked struct {
	Term         string
	Columns      uint32
	Rows         uint32
	WidthPixels  uint32
	HeightPixels uint32
	Modes        string
}

// windowChange is the payload of a terminal resize (RFC 4254).
type windowChange struct {
	Columns      uint32
	Rows         uint32
	WidthPixels  uint32
	HeightPixels uint32
}

// sizedPayload is a request payload holding a terminal size, which bound limits in place.
type sizedPayload interface {
	bound()
}

// secondSessionRefusal is the reason the client is told for a second session.
const secondSessionRefusal = "one session a connection"

// sessionOpened is the context key a connection's session is named by once it has opened its channel, which marks the
// connection as having opened one: the name the session's log lines and its record share, made once.
type sessionOpened struct{}

// sessionLimits are the limits on a connection's sessions; probes take the second session refused.
type sessionLimits struct {
	logger *slog.Logger
	probes *Probes
}

// apply limits a connection to one session and bounds the terminal size before charm.land/ssh, Bubble Tea or the TUI
// reads it; a bound set later would come after they pass the size on.
func (limits sessionLimits) apply(server *charmssh.Server) error {
	server.ChannelHandlers = map[string]charmssh.ChannelHandler{sessionChannel: limits.open}
	return nil
}

// open opens a connection's first session as charm.land/ssh does, with its requests checked, refuses any later one,
// and closes the connection when the session ends: a reader needs one session, and each costs the TUI's memory. A
// client that shares one connection (OpenSSH's ControlMaster) sees the second refused and opens another. The refusal
// is noted before the client is told, as every refusal of the server is, so a client that has its answer finds it
// noted.
func (limits sessionLimits) open(server *charmssh.Server, connection *gossh.ServerConn, channel gossh.NewChannel, ctx charmssh.Context) {
	named, isFirst := firstSessionNamed(ctx)
	if !isFirst {
		limits.probes.note(connection.RemoteAddr().String(), secondSessionRefused, connection.User())
		_ = channel.Reject(gossh.ResourceShortage, secondSessionRefusal)
		return
	}
	session, end := context.WithCancel(ctx)
	defer end()
	refusals := refusalLog{logger: limits.logger, session: named, ctx: ctx, probes: limits.probes}
	checked := checkedChannel{NewChannel: channel, session: session, refusals: refusals}
	charmssh.DefaultSessionHandler(server, connection, checked, sessionContext{Context: ctx, session: session})
	_ = connection.Close()
}

// sessionContext is the connection's context as its session sees it: it ends when the session's channel closes.
// charm.land/ssh hands a session its connection's context, so wish would keep the TUI running, reading closed window
// changes, for as long as the connection stays open.
type sessionContext struct {
	charmssh.Context
	session context.Context
}

func (sessionCtx sessionContext) Done() <-chan struct{} {
	return sessionCtx.session.Done()
}

func (sessionCtx sessionContext) Err() error {
	return sessionCtx.session.Err() //nolint:wrapcheck // a context's Err is context.Canceled itself, as its contract asks
}

// firstSessionNamed names the connection's first session, marking the connection as having opened one, and reports
// whether this is it. A closed session keeps its place taken: its TUI ends only after its requests, so a freed place
// would let a client that opens and closes sessions hold more than one.
func firstSessionNamed(ctx charmssh.Context) (string, bool) {
	ctx.Lock()
	defer ctx.Unlock()
	if ctx.Value(sessionOpened{}) != nil {
		return "", false
	}
	named := rand.Text()
	ctx.SetValue(sessionOpened{}, named)
	return named, true
}

// sessionNameOf is the name of the session a context belongs to, made as its channel opened.
func sessionNameOf(ctx context.Context) string {
	// firstSessionNamed alone sets the key, and to a name
	named, _ := ctx.Value(sessionOpened{}).(string)
	return named
}

// checkedChannel is a session's channel that checks what reaches charm.land/ssh: it bounds the terminal size, takes
// only the environment the colour profile and the record read, and paces the input.
type checkedChannel struct {
	gossh.NewChannel
	session  context.Context
	refusals refusalLog
}

func (channel checkedChannel) Accept() (gossh.Channel, <-chan *gossh.Request, error) {
	accepted, requests, err := channel.NewChannel.Accept()
	if err != nil {
		return nil, nil, fmt.Errorf("accept a session's channel: %w", err)
	}
	checked := make(chan *gossh.Request)
	go passChecked(requests, checked, channel.refusals)
	paced := pacedChannel{Channel: accepted, pace: rate.NewLimiter(inputRate, inputBurst), session: channel.session}
	return paced, checked, nil
}

// passChecked hands a session's requests to charm.land/ssh only after checking them. A refused request is answered
// here and never passed on: charm.land/ssh would read as much of an unreadable size as it could, unbounded, and keep
// every variable sent. The refusals are counted once, as the requests end, so a flood writes one line at most.
func passChecked(requests <-chan *gossh.Request, checked chan<- *gossh.Request, refusals refusalLog) {
	defer close(checked)
	check := requestCheck{variablesTaken: map[string]bool{}, refused: refusalCounts{unreadable: 0, unread: 0, setAlready: 0, tooLong: 0}}
	for request := range requests {
		if refused := check.checked(request); refused != notRefused {
			check.refused.add(refused)
			_ = request.Reply(false, nil)
			continue
		}
		checked <- request
	}
	refusals.write(check.refused)
}

// refusal is the reason a session refuses a request, or notRefused.
type refusal int

const (
	// notRefused is a request passed on.
	notRefused refusal = iota
	// unreadablePayload is a request whose payload cannot be read whole.
	unreadablePayload
	// unreadVariable is a request that sets an environment variable nothing reads.
	unreadVariable
	// variableSetAlready is a request that sets an environment variable taken before.
	variableSetAlready
	// valueTooLong is a request that sets a variable to a value longer than any taken.
	valueTooLong
)

// requestCheck holds the environment variables a session has taken and how many requests it refused.
type requestCheck struct {
	variablesTaken map[string]bool
	refused        refusalCounts
}

// refusalCounts counts the requests a session refused, by reason.
type refusalCounts struct {
	unreadable int
	unread     int
	setAlready int
	tooLong    int
}

// add counts a refusal.
func (counts *refusalCounts) add(refused refusal) {
	switch refused {
	case notRefused:
	case unreadablePayload:
		counts.unreadable++
	case unreadVariable:
		counts.unread++
	case variableSetAlready:
		counts.setAlready++
	case valueTooLong:
		counts.tooLong++
	}
}

// addAll counts another session's refusals.
func (counts *refusalCounts) addAll(other refusalCounts) {
	counts.unreadable += other.unreadable
	counts.unread += other.unread
	counts.setAlready += other.setAlready
	counts.tooLong += other.tooLong
}

// attributes are the counts as a log's attributes, by reason.
func (counts refusalCounts) attributes() []any {
	return []any{
		slog.Int(unreadableKey, counts.unreadable), slog.Int(unreadVariableKey, counts.unread),
		slog.Int(setAlreadyKey, counts.setAlready), slog.Int(tooLongKey, counts.tooLong),
	}
}

// refusalLog logs a session's refused requests: a session that showed the TUI by its name, any other, a probe, in the
// minute's sum of probes, as OpenSSH sends its locale with every session and a probe writes no line of its own.
type refusalLog struct {
	logger  *slog.Logger
	session string
	// ctx is the session's, which holds its record once its handlers start
	ctx    context.Context //nolint:containedctx // read as the session's requests end, never to wait on
	probes *Probes
}

// write logs the counts of refused requests, if there are any.
func (refusals refusalLog) write(counts refusalCounts) {
	if counts == (refusalCounts{unreadable: 0, unread: 0, setAlready: 0, tooLong: 0}) {
		return
	}
	if showedTUIIn(refusals.ctx) {
		// at Info, as a reader's client sends its locale with every session: a routine habit, no fault to warn of
		refusals.logger.Info("the session refused requests", append([]any{sessionKey, refusals.session}, counts.attributes()...)...)
		return
	}
	refusals.probes.noteRequests(counts)
}

// checked bounds the terminal size in a request and refuses an environment variable the session does not take.
func (check *requestCheck) checked(request *gossh.Request) refusal {
	switch request.Type {
	case terminalRequestType:
		return boundPayload(request, new(terminalAsked))
	case windowChangeType:
		return boundPayload(request, new(windowChange))
	case environmentType:
		return check.takenVariable(request)
	}
	return notRefused
}

// takenVariable takes a variable the colour profile or the record reads, once and with a value no longer than any
// read, and refuses any other: wish hands the colour profile the session's environment, the record reads whether the
// reader asks not to be counted, and nothing else reads it.
func (check *requestCheck) takenVariable(request *gossh.Request) refusal {
	var asked environmentVariable
	if gossh.Unmarshal(request.Payload, &asked) != nil {
		return unreadablePayload
	}
	switch {
	case !slices.Contains(takenVariables(), asked.Name):
		return unreadVariable
	case check.variablesTaken[asked.Name]:
		return variableSetAlready
	case len(asked.Value) > longestTakenValue:
		return valueTooLong
	}
	check.variablesTaken[asked.Name] = true
	return notRefused
}

// environmentVariable is the payload of an environment request (RFC 4254).
type environmentVariable struct {
	Name  string
	Value string
}

// takenVariables are the variables a session takes: those charmbracelet/colorprofile reads to choose colours, apart
// from TERM, which wish takes from the terminal request, and the one the record reads.
func takenVariables() []string {
	return []string{"NO_COLOR", "CLICOLOR", "CLICOLOR_FORCE", "COLORTERM", "WT_SESSION", "GOOGLE_CLOUD_SHELL", doNotTrackVariable}
}

// longestTakenValue is the longest value taken; the longest read, Windows Terminal's session, is a GUID of 36
// characters.
const longestTakenValue = 64

// pacedChannel is a session's channel whose input reaches charm.land/ssh at a reader's pace, so a flood waits in the
// channel's window, which x/crypto bounds, and never in the TUI.
type pacedChannel struct {
	gossh.Channel
	pace    *rate.Limiter
	session context.Context
}

func (channel pacedChannel) Read(buffer []byte) (int, error) {
	count, err := channel.Channel.Read(buffer[:min(len(buffer), inputBurst)])
	if waited := channel.pace.WaitN(channel.session, count); waited != nil {
		return count, fmt.Errorf("wait for the pace of a session's input: %w", waited)
	}
	return count, err //nolint:wrapcheck // a reader's io.EOF stays io.EOF, as its readers compare it
}

// boundPayload bounds the size in a request's payload and writes it back; it refuses a payload it cannot read whole.
func boundPayload(request *gossh.Request, payload sizedPayload) refusal {
	if gossh.Unmarshal(request.Payload, payload) != nil {
		return unreadablePayload
	}
	payload.bound()
	request.Payload = gossh.Marshal(payload)
	return notRefused
}

func (asked *terminalAsked) bound() {
	asked.Columns, asked.Rows = boundedSize(asked.Columns, asked.Rows)
}

func (changed *windowChange) bound() {
	changed.Columns, changed.Rows = boundedSize(changed.Columns, changed.Rows)
}

// boundedSize limits columns and rows to the largest terminal.
func boundedSize(columns, rows uint32) (uint32, uint32) {
	return min(columns, widestTerminal), min(rows, tallestTerminal)
}
