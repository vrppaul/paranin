package ssh

import (
	"context"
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

// connectionRefusal is the kind of probe, a connection refused or a session that showed no TUI, as the probes' file and
// the log's sum of them name it.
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
	// tuiUnshown is a session that ended before its TUI showed a page: it asked for no terminal, which the server
	// refuses, or left before the first page
	tuiUnshown connectionRefusal = "no_tui"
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
	probes         *probeTally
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
		life.probes.note(connection.RemoteAddr().String(), refusal, "")
		return nil
	}
	timer := time.AfterFunc(life.openingTimeout, func() { life.closeUnstarted(record) })
	// A timer left running would hold the connection for the whole limit, and a flood of short connections would add up.
	context.AfterFunc(ctx, func() { timer.Stop() })
	return connection
}

// closeUnstarted closes a connection that has not started its session, noted as a probe.
func (life connectionLife) closeUnstarted(record *connectionRecord) {
	if life.registry.closeUnstarted(record) {
		life.probes.note(record.connection.RemoteAddr().String(), openingTimedOut, "")
	}
}

// start starts a connection's session within the cap on sessions and accepts its request; charm.land/ssh asks as a
// session asks for its shell, a command or a subsystem, the moment the TUI would start. It refuses a subsystem, as a
// kiosk serves none.
func (life connectionLife) start(session charmssh.Session, requestType string) bool {
	if requestType == subsystemRequestType {
		life.probes.note(session.RemoteAddr().String(), subsystemRefused, session.User())
		return false
	}
	switch life.registry.start(session.RemoteAddr().String()) {
	case sessionTaken:
		return true
	case sessionPastCap:
		life.probes.note(session.RemoteAddr().String(), sessionCapReached, session.User())
		return false
	case connectionGone:
		return false
	}
	return false
}

// failed notes a handshake that did not finish as a probe, unless the opening timeout closed the connection and noted
// it.
func (life connectionLife) failed(connection net.Conn, _ error) {
	if !life.registry.wasClosedByLimit(connection.RemoteAddr().String()) {
		life.probes.note(connection.RemoteAddr().String(), handshakeFailed, "")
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
