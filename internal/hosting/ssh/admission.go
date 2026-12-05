package ssh

import (
	"context"
	"log/slog"
	"net"
	"net/netip"
	"sync"
	"time"

	charmssh "charm.land/ssh"

	"github.com/vrppaul/paranin/internal/clients"
)

// The caps on one client's connections as they connect, before the server spends any cryptography on one. A reader
// needs one connection, and a client is let a few more, for a second terminal or readers behind one NAT; two of them
// may be opening at once, so a client that only connects holds two of the openings at most.
const (
	clientConnectionCap = 4
	clientOpeningCap    = 2
)

// allocationConnectionCap is how many connections the clients of one allocation hold open together: an IPv6 /48 holds
// 65,536 client blocks, so without it one allocation could take every place.
const allocationConnectionCap = 16

// openingConnectionCap is how many connections of every client together may be opening at once, each holding a
// descriptor and a handshake's memory until it starts its session or the opening timeout closes it. A burst of
// readers stays far below it, and a flood needs 128 clients in 16 allocations to take every place. With the sessions
// and the web's connections the process holds well under 4096 descriptors, the open-file limit hosting sets above it
// (systemd's LimitNOFILE, a container's nofile): within it, a flood of silent connects leaves the web descriptors to
// accept a reader with.
const openingConnectionCap = 256

// refusalLogInterval is how often the log writes the refusals of one kind from one client at most.
const refusalLogInterval = time.Minute

// refusalSourcesTracked is how many sources of refusals, a kind from a client each, the log keeps a window for at
// once; past it, a refusal from a source it keeps none for counts in the window of its kind for every other client, so
// the table stays bounded and a flood from many clients writes at most two lines a source an interval.
const refusalSourcesTracked = 256

// otherClients is the client of a kind's window for every client the log keeps no window of its own for.
const otherClients = "others"

// connectionRefusal is the kind of refusal, as the log names it.
type connectionRefusal string

const (
	// secondSessionRefused is a second session on a connection
	secondSessionRefused connectionRefusal = "second_session"
	// subsystemRefused is a subsystem a session asked for, which a kiosk serves none of
	subsystemRefused connectionRefusal = "subsystem"
	// openingTimedOut is a connection closed for starting no session within the opening timeout
	openingTimedOut connectionRefusal = "opening_timed_out"
	// handshakeFailed is a connection whose handshake did not finish
	handshakeFailed connectionRefusal = "handshake_failed"
	// remoteInUse is a connection from an address and port a connection open already came from, which the registry
	// could not tell apart from it
	remoteInUse connectionRefusal = "remote_in_use"
	// clientCapReached is a connection past the cap on the connections of its client
	clientCapReached connectionRefusal = "client_cap"
	// clientOpeningCapReached is a connection past the cap on the openings of its client
	clientOpeningCapReached connectionRefusal = "client_opening_cap"
	// allocationCapReached is a connection past the cap on the connections of its allocation
	allocationCapReached connectionRefusal = "allocation_cap"
	// openingCapReached is a connection past the cap on the openings of every client together
	openingCapReached connectionRefusal = "opening_cap"
	// sessionCapReached is a session past the cap on sessions, whose connection is closed
	sessionCapReached connectionRefusal = "session_cap"
)

// sessionStart is what came of a connection's starting its session.
type sessionStart int

const (
	// sessionTaken is a session started within the cap on sessions.
	sessionTaken sessionStart = iota
	// sessionPastCap is a session refused past the cap on sessions, its connection closed.
	sessionPastCap
	// connectionGone is a session of a connection that has closed: the opening timeout closed it, or the registry has
	// let it go.
	connectionGone
)

// connectionLife hooks charm.land/ssh at each step of a connection's life: it admits the connection within the caps
// before its handshake, closes it if it starts no session within the opening timeout, where charm.land/ssh would hold
// it until it was idle too long, starts its session within the cap on sessions, and lets it go once it has closed.
// What it knows of each connection is in its registry.
type connectionLife struct {
	openingTimeout time.Duration
	registry       *connectionRegistry
	refusals       *refusalTally
}

// apply hooks the connection's life into the server from before the handshake, so the caps and the opening timeout
// bound the handshake too.
func (life connectionLife) apply(server *charmssh.Server) error {
	server.ConnCallback = life.admit
	server.SessionRequestCallback = life.start
	server.ConnectionFailedCallback = life.failed
	server.ConnectionCloseCallback = life.end
	return nil
}

// admit takes a connection in within the caps and closes it if it starts no session in time. Past a cap it refuses the
// connection, which charm.land/ssh closes for want of one handed back and never reports closed.
func (life connectionLife) admit(ctx charmssh.Context, connection net.Conn) net.Conn {
	record, refusal := life.registry.admit(connection)
	if record == nil {
		life.refusals.log(connection.RemoteAddr(), refusal)
		return nil
	}
	timer := time.AfterFunc(life.openingTimeout, func() { life.closeUnstarted(record) })
	// A timer left running would hold the connection for the whole limit, and a flood of short connections would add up.
	context.AfterFunc(ctx, func() { timer.Stop() })
	return connection
}

// closeUnstarted closes and logs a connection that has not started its session.
func (life connectionLife) closeUnstarted(record *connectionRecord) {
	if life.registry.closeUnstarted(record) {
		life.refusals.log(record.connection.RemoteAddr(), openingTimedOut)
	}
}

// start starts a connection's session within the cap on sessions and accepts its request; charm.land/ssh asks as a
// session asks for its shell, a command or a subsystem, the moment the TUI would start. It refuses a subsystem, as a
// kiosk serves none.
func (life connectionLife) start(session charmssh.Session, requestType string) bool {
	if requestType == subsystemRequestType {
		life.refusals.log(session.RemoteAddr(), subsystemRefused)
		return false
	}
	switch life.registry.start(session.RemoteAddr().String()) {
	case sessionTaken:
		return true
	case sessionPastCap:
		life.refusals.log(session.RemoteAddr(), sessionCapReached)
		return false
	case connectionGone:
		return false
	}
	return false
}

// failed logs a handshake that did not finish, unless the opening timeout closed the connection and logged it.
func (life connectionLife) failed(connection net.Conn, _ error) {
	if !life.registry.wasClosedByLimit(connection.RemoteAddr().String()) {
		life.refusals.log(connection.RemoteAddr(), handshakeFailed)
	}
}

// end lets a connection go once charm.land/ssh reports it closed, after its failure, if any.
func (life connectionLife) end(connection net.Conn) {
	life.registry.end(connection.RemoteAddr().String())
}

// connectionRegistry is what the server knows of each open connection, and the counts the caps are held to, worked out
// as the records change. A record is found by the connection's remote address, the one name of it that every hook of
// charm.land/ssh is handed, the hooks of its failure and its close among them. A record lives from the connection's
// admission until charm.land/ssh reports it closed, which comes after a failed handshake is reported; the connection's
// context ends earlier or later, by how it closed.
type connectionRegistry struct {
	lock       sync.Mutex
	sessionCap int
	records    map[string]*connectionRecord
	// perClient counts each client's connections and perAllocation each allocation's; opening is how many of every
	// client's have not started their session, and sessions how many have
	perClient     map[netip.Prefix]clientCount
	perAllocation map[netip.Prefix]int
	opening       int
	sessions      int
}

// clientCount is how many connections a client holds open, and how many of them have not started their session.
type clientCount struct {
	open    int
	opening int
}

// connectionRecord is what the registry knows of one connection. Its connection, client and allocation never change;
// the rest change only under the registry's lock.
type connectionRecord struct {
	connection net.Conn
	client     netip.Prefix
	allocation netip.Prefix
	started    bool
	// closedByLimit is whether the opening timeout closed the connection, and ended whether charm.land/ssh has
	// reported it closed
	closedByLimit bool
	ended         bool
}

// newConnectionRegistry is a registry of no connection, its sessions held to a cap.
func newConnectionRegistry(sessionCap int) *connectionRegistry {
	return &connectionRegistry{
		lock: sync.Mutex{}, sessionCap: sessionCap, records: map[string]*connectionRecord{},
		perClient: map[netip.Prefix]clientCount{}, perAllocation: map[netip.Prefix]int{}, opening: 0, sessions: 0,
	}
}

// admit records a connection within the caps and returns its record; past a cap, no record and the cap it passed.
func (registry *connectionRegistry) admit(connection net.Conn) (*connectionRecord, connectionRefusal) {
	remote := connection.RemoteAddr().String()
	address := clients.AddressOf(remote)
	client, allocation := clients.BlockOf(address), clients.AllocationOf(address)
	registry.lock.Lock()
	defer registry.lock.Unlock()
	counted := registry.perClient[client]
	switch {
	case registry.records[remote] != nil:
		return nil, remoteInUse
	case counted.open >= clientConnectionCap:
		return nil, clientCapReached
	case counted.opening >= clientOpeningCap:
		return nil, clientOpeningCapReached
	case registry.perAllocation[allocation] >= allocationConnectionCap:
		return nil, allocationCapReached
	case registry.opening >= openingConnectionCap:
		return nil, openingCapReached
	}
	record := &connectionRecord{
		connection: connection, client: client, allocation: allocation, started: false, closedByLimit: false, ended: false,
	}
	registry.records[remote] = record
	registry.perClient[client] = clientCount{open: counted.open + 1, opening: counted.opening + 1}
	registry.perAllocation[allocation]++
	registry.opening++
	return record, ""
}

// start marks a connection as having started its session, within the cap on sessions; past it, it closes the
// connection instead. A connection asks once, as charm.land/ssh takes one shell or command a session, and the second
// session is refused before it asks.
func (registry *connectionRegistry) start(remote string) sessionStart {
	registry.lock.Lock()
	defer registry.lock.Unlock()
	record, found := registry.records[remote]
	switch {
	case !found || record.closedByLimit:
		return connectionGone
	case registry.sessions >= registry.sessionCap:
		_ = record.connection.Close()
		return sessionPastCap
	}
	record.started = true
	counted := registry.perClient[record.client]
	registry.perClient[record.client] = clientCount{open: counted.open, opening: counted.opening - 1}
	registry.opening--
	registry.sessions++
	return sessionTaken
}

// closeUnstarted closes a connection that has not started its session, as closed by the opening timeout, and reports
// whether it did: one started or ended is left as it is.
func (registry *connectionRegistry) closeUnstarted(record *connectionRecord) bool {
	registry.lock.Lock()
	defer registry.lock.Unlock()
	if record.started || record.ended {
		return false
	}
	record.closedByLimit = true
	_ = record.connection.Close()
	return true
}

// wasClosedByLimit reports whether the opening timeout closed the connection from a remote address.
func (registry *connectionRegistry) wasClosedByLimit(remote string) bool {
	registry.lock.Lock()
	defer registry.lock.Unlock()
	record, found := registry.records[remote]
	return found && record.closedByLimit
}

// end lets the connection from a remote address go, and with it the places it held. A timer that fires later holds
// the record and sees it ended.
func (registry *connectionRegistry) end(remote string) {
	registry.lock.Lock()
	defer registry.lock.Unlock()
	record, found := registry.records[remote]
	if !found {
		return
	}
	record.ended = true
	delete(registry.records, remote)
	registry.releaseClient(record)
	registry.perAllocation[record.allocation]--
	if registry.perAllocation[record.allocation] == 0 {
		delete(registry.perAllocation, record.allocation)
	}
}

// releaseClient gives back the places a connection's record held among its client's and every client's counts. The
// caller holds the lock.
func (registry *connectionRegistry) releaseClient(record *connectionRecord) {
	counted := registry.perClient[record.client]
	counted.open--
	if record.started {
		registry.sessions--
	} else {
		counted.opening--
		registry.opening--
	}
	registry.perClient[record.client] = counted
	if counted.open == 0 {
		delete(registry.perClient, record.client)
	}
}

// refusalTally logs the connections refused, a source at a time, each a kind from one client: a refusal of a source
// with no window open at once, with its client, opening the source's window, and the refusals of the source within the
// window as one line with their count as it ends. A window that counted none lets its source go.
type refusalTally struct {
	logger *slog.Logger
	lock   sync.Mutex
	// windows holds how many refusals each source's open window has counted
	windows map[refusalSource]int
}

// refusalSource is where refusals come from as the log counts them: their kind and their client's block, or
// otherClients.
type refusalSource struct {
	kind   connectionRefusal
	client string
}

// newRefusalTally is a tally of no refusal, logging to the logger.
func newRefusalTally(logger *slog.Logger) *refusalTally {
	return &refusalTally{logger: logger, lock: sync.Mutex{}, windows: map[refusalSource]int{}}
}

// log logs a refused connection with its kind and client, or counts it where its source's window is open.
func (tally *refusalTally) log(remote net.Addr, kind connectionRefusal) {
	client := clients.BlockOf(clients.AddressOf(remote.String())).String()
	if !tally.counted(refusalSource{kind: kind, client: client}) {
		tally.logger.Warn("the server refused a connection", remoteKey, remote.String(), refusalKey, string(kind))
	}
}

// counted counts a refusal in its source's open window and reports whether it did; where none is open, it opens one.
// Past the table's size, a source with no window counts as its kind from every other client.
func (tally *refusalTally) counted(source refusalSource) bool {
	tally.lock.Lock()
	defer tally.lock.Unlock()
	if _, open := tally.windows[source]; !open && len(tally.windows) >= refusalSourcesTracked {
		source = refusalSource{kind: source.kind, client: otherClients}
	}
	counted, open := tally.windows[source]
	if !open {
		tally.openWindow(source)
		return false
	}
	tally.windows[source] = counted + 1
	return true
}

// openWindow opens a source's window, which counts none yet and closes after the interval. The caller holds the lock.
func (tally *refusalTally) openWindow(source refusalSource) {
	tally.windows[source] = 0
	time.AfterFunc(refusalLogInterval, func() { tally.closeWindow(source) })
}

// closeWindow logs how many refusals a source's window counted and opens the next, so a flood that goes on writes one
// line a source an interval; a window that counted none lets its source go, so its next refusal is logged at once.
func (tally *refusalTally) closeWindow(source refusalSource) {
	if counted := tally.takeCount(source); counted > 0 {
		tally.logger.Warn("the server refused connections", refusalKey, string(source.kind), clientKey, source.client,
			countKey, counted)
	}
}

// takeCount returns how many refusals a source's window counted, and opens its next window where it counted any, or
// lets the source go.
func (tally *refusalTally) takeCount(source refusalSource) int {
	tally.lock.Lock()
	defer tally.lock.Unlock()
	counted := tally.windows[source]
	if counted == 0 {
		delete(tally.windows, source)
		return 0
	}
	tally.openWindow(source)
	return counted
}
