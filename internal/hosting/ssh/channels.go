package ssh

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"slices"
	"sync"
	"time"

	charmssh "charm.land/ssh"
	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/time/rate"
)

// The largest terminal a session is drawn for, in columns and rows. A cell costs about 240 bytes, so a session takes
// about 20 MB at most, and a 4K screen at a common font fits. A larger terminal is drawn at this size, not refused.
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

// connectionRefusal is the kind of refusal, as the log names it.
type connectionRefusal string

const (
	// secondSessionRefused is a second session on a connection
	secondSessionRefused connectionRefusal = "second_session"
	// subsystemRefused is a subsystem a session asked for, which a kiosk serves none of
	subsystemRefused connectionRefusal = "subsystem"
	// openingTimedOut is a connection closed for starting no session within the opening limit
	openingTimedOut connectionRefusal = "opening_timed_out"
	// handshakeFailed is a connection whose handshake did not finish
	handshakeFailed connectionRefusal = "handshake_failed"
)

// logRefusal logs a refused connection with its kind and client address.
func logRefusal(logger *slog.Logger, remote net.Addr, kind connectionRefusal) {
	logger.Warn("the server refused a connection", remoteKey, remote.String(), refusalKey, string(kind))
}

// The context keys that mark a connection as having opened its session's channel, and as having started the session.
type (
	sessionOpened  struct{}
	sessionStarted struct{}
)

// sessionLimits are the limits on a connection's sessions.
type sessionLimits struct {
	logger *slog.Logger
}

// apply limits a connection to one session and bounds the terminal size before charm.land/ssh, Bubble Tea or the TUI
// reads it; a bound set later would come after they pass the size on.
func (limits sessionLimits) apply(server *charmssh.Server) error {
	server.ChannelHandlers = map[string]charmssh.ChannelHandler{sessionChannel: limits.open}
	return nil
}

// open opens a connection's first session as charm.land/ssh does, with its requests checked, refuses any later one,
// and closes the connection when the session ends: a reader needs one session, and each costs the TUI's memory. A
// client that shares one connection (OpenSSH's ControlMaster) sees the second refused and opens another.
func (limits sessionLimits) open(server *charmssh.Server, connection *gossh.ServerConn, channel gossh.NewChannel, ctx charmssh.Context) {
	if !isFirstSession(ctx) {
		_ = channel.Reject(gossh.ResourceShortage, secondSessionRefusal)
		logRefusal(limits.logger, connection.RemoteAddr(), secondSessionRefused)
		return
	}
	session, end := context.WithCancel(ctx)
	defer end()
	refusals := refusalLog{logger: limits.logger, remote: connection.RemoteAddr().String(), user: clientText(connection.User())}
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

// isFirstSession reports whether this is the connection's first session, and marks the connection as having opened
// one. A closed session keeps its place taken: its TUI ends only after its requests, so a freed place would let a
// client that opens and closes sessions hold more than one.
func isFirstSession(ctx charmssh.Context) bool {
	ctx.Lock()
	defer ctx.Unlock()
	if ctx.Value(sessionOpened{}) != nil {
		return false
	}
	ctx.SetValue(sessionOpened{}, true)
	return true
}

// openingLimit is how long a connection may take from connecting to starting its session. Past the handshake,
// charm.land/ssh would hold a connection that starts none until it is idle too long.
type openingLimit struct {
	timeout time.Duration
	logger  *slog.Logger
	closed  *closedConnections
}

// openingRecord is what the limit knows of one connection: whether charm.land/ssh has reported it closed, and whether
// the limit closed it. Both change only under the lock of the closedConnections that holds it.
type openingRecord struct {
	ended         bool
	closedByLimit bool
}

// closedConnections holds a record of each open connection by its client address, so the handshake the limit cut short
// is not logged as a second refusal. A record lives until charm.land/ssh reports the connection closed, which comes
// after the handshake's failure; the connection's context ends earlier or later, by how it closed.
type closedConnections struct {
	lock    sync.Mutex
	records map[string]*openingRecord
}

// register opens the record of a client's connection.
func (closed *closedConnections) register(client string) *openingRecord {
	closed.lock.Lock()
	defer closed.lock.Unlock()
	record := &openingRecord{ended: false, closedByLimit: false}
	closed.records[client] = record
	return record
}

// closeByLimit marks a connection as closed by the limit and reports whether it did: one that has ended needs no close.
func (closed *closedConnections) closeByLimit(record *openingRecord) bool {
	closed.lock.Lock()
	defer closed.lock.Unlock()
	if record.ended {
		return false
	}
	record.closedByLimit = true
	return true
}

// wasClosedByLimit reports whether the limit closed the client's connection.
func (closed *closedConnections) wasClosedByLimit(client string) bool {
	closed.lock.Lock()
	defer closed.lock.Unlock()
	record, found := closed.records[client]
	return found && record.closedByLimit
}

// end closes a client's record. A timer that fires later holds the record and sees it ended.
func (closed *closedConnections) end(client string) {
	closed.lock.Lock()
	defer closed.lock.Unlock()
	if record, found := closed.records[client]; found {
		record.ended = true
		delete(closed.records, client)
	}
}

// apply hooks the limit into the server from before the handshake, so it bounds the handshake too.
func (limit openingLimit) apply(server *charmssh.Server) error {
	server.ConnCallback = limit.watch
	server.SessionRequestCallback = limit.markStarted
	server.ConnectionFailedCallback = limit.failed
	server.ConnectionCloseCallback = limit.end
	return nil
}

// end closes a connection's record; charm.land/ssh reports a connection closed after its failure, if any.
func (limit openingLimit) end(connection net.Conn) {
	limit.closed.end(connection.RemoteAddr().String())
}

// failed logs a handshake that did not finish, unless the limit closed the connection and logged it.
func (limit openingLimit) failed(connection net.Conn, _ error) {
	if !limit.closed.wasClosedByLimit(connection.RemoteAddr().String()) {
		logRefusal(limit.logger, connection.RemoteAddr(), handshakeFailed)
	}
}

// watch closes a connection that has started no session within the limit.
func (limit openingLimit) watch(ctx charmssh.Context, connection net.Conn) net.Conn {
	record := limit.closed.register(connection.RemoteAddr().String())
	timer := time.AfterFunc(limit.timeout, func() { limit.closeUnstarted(ctx, connection, record) })
	// A timer left running would hold the connection for the whole limit, and a flood of short connections would add up.
	context.AfterFunc(ctx, func() { timer.Stop() })
	return connection
}

// closeUnstarted closes and logs a connection that has not started its session.
func (limit openingLimit) closeUnstarted(ctx charmssh.Context, connection net.Conn, record *openingRecord) {
	ctx.Lock()
	defer ctx.Unlock()
	if ctx.Value(sessionStarted{}) == nil && limit.closed.closeByLimit(record) {
		_ = connection.Close()
		logRefusal(limit.logger, connection.RemoteAddr(), openingTimedOut)
	}
}

// markStarted marks a connection as having started its session and accepts the request; charm.land/ssh asks for each
// request, which is the moment a session starts. It refuses a subsystem, as a kiosk serves none.
func (limit openingLimit) markStarted(session charmssh.Session, requestType string) bool {
	if requestType == subsystemRequestType {
		logRefusal(limit.logger, session.RemoteAddr(), subsystemRefused)
		return false
	}
	ctx := session.Context()
	ctx.Lock()
	defer ctx.Unlock()
	ctx.SetValue(sessionStarted{}, true)
	return true
}

// checkedChannel is a session's channel that checks what reaches charm.land/ssh: it bounds the terminal size, takes
// only the environment the colour profile reads, and paces the input.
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
// every variable sent. The refusals are logged once, so a flood writes one line.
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
	// unreadVariable is a request that sets an environment variable the colour profile never reads.
	unreadVariable
	// variableSetAlready is a request that sets an environment variable taken before.
	variableSetAlready
	// valueTooLong is a request that sets a variable to a value longer than any the colour profile reads.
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

// refusalLog logs a session's refused requests with its client.
type refusalLog struct {
	logger *slog.Logger
	remote string
	user   clientText
}

// write logs the counts of refused requests, if there are any.
func (refusals refusalLog) write(counts refusalCounts) {
	if counts != (refusalCounts{unreadable: 0, unread: 0, setAlready: 0, tooLong: 0}) {
		refusals.logger.Warn("the session refused requests", remoteKey, refusals.remote, userKey, refusals.user,
			unreadableKey, counts.unreadable, unreadVariableKey, counts.unread, setAlreadyKey, counts.setAlready,
			tooLongKey, counts.tooLong)
	}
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

// takenVariable takes a variable the colour profile reads, once and with a value no longer than it reads, and refuses
// any other: wish hands the colour profile the session's environment, and nothing else reads it.
func (check *requestCheck) takenVariable(request *gossh.Request) refusal {
	var asked environmentVariable
	if gossh.Unmarshal(request.Payload, &asked) != nil {
		return unreadablePayload
	}
	switch {
	case !slices.Contains(colourVariables(), asked.Name):
		return unreadVariable
	case check.variablesTaken[asked.Name]:
		return variableSetAlready
	case len(asked.Value) > longestColourValue:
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

// colourVariables are the variables charmbracelet/colorprofile reads to choose colours, apart from TERM, which wish
// takes from the terminal request.
func colourVariables() []string {
	return []string{"NO_COLOR", "CLICOLOR", "CLICOLOR_FORCE", "COLORTERM", "WT_SESSION", "GOOGLE_CLOUD_SHELL"}
}

// longestColourValue is the longest value taken; the longest the colour profile reads, Windows Terminal's session, is
// a GUID of 36 characters.
const longestColourValue = 64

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
