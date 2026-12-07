package ssh

import (
	"fmt"
	"log/slog"
	"net/netip"
	"slices"
	"testing"
	"testing/synctest"
)

// The addresses the caps are tested from: a client, at a port of its own for each connection; a client of its own
// allocation for each connection; and a client of one IPv4 allocation, or of one IPv6 allocation, for each connection.
const (
	cappedClient           = "203.0.113.7"
	firstPort              = 50000
	ownAllocations         = "2001:db8:%x::1"
	oneIPv4AllocationsHost = "198.51.100.%d"
	oneIPv6AllocationsHost = "2001:db8:1:%x::1"
)

// A connection past a cap is closed as it connects, the server writing nothing to it, so it costs no cryptography: a
// client's connections, those of a client that have not started their session, an allocation's connections, those of
// every client together that have not started their session, and a second connection from an address and port held
// open, which the server could not tell apart. A place comes free once a connection closes, so a client that closes
// one connects again: nothing a refusal or a close counts is left behind. The refusal is logged with its cause.
func TestAConnectionPastACapIsRefusedUntilAPlaceComesFree(test *testing.T) {
	cases := []struct {
		name     string
		cap      int
		started  int
		remoteOf func(place int) string
		want     connectionRefusal
	}{
		{
			name: "one client's connections", cap: clientConnectionCap, started: clientConnectionCap - clientOpeningCap,
			remoteOf: func(place int) string { return portOf(cappedClient, place) }, want: clientCapReached,
		},
		{
			name: "one client's openings", cap: clientOpeningCap, started: 0,
			remoteOf: func(place int) string { return portOf(cappedClient, place) }, want: clientOpeningCapReached,
		},
		{
			name: "one IPv4 allocation's connections", cap: allocationConnectionCap, started: 0,
			remoteOf: func(place int) string { return clientOf(oneIPv4AllocationsHost, place) }, want: allocationCapReached,
		},
		{
			name: "one IPv6 allocation's connections", cap: allocationConnectionCap, started: 0,
			remoteOf: func(place int) string { return clientOf(oneIPv6AllocationsHost, place) }, want: allocationCapReached,
		},
		{
			name: "every client's openings", cap: openingConnectionCap, started: 0,
			remoteOf: func(place int) string { return clientOf(ownAllocations, place) }, want: openingCapReached,
		},
		{
			name: "one address and port", cap: 1, started: 0, remoteOf: func(int) string { return portOf(cappedClient, 0) },
			want: remoteInUse,
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			kept := newKeptProbes()
			settings := fixtureSettings(test)
			settings.Probes = kept
			server := newServer(test, slog.New(slog.DiscardHandler), settings, false)
			synctest.Test(test, func(test *testing.T) {
				held := []*memoryConnection{}
				for place := range testCase.started {
					clientEnd, _ := connected(server, testCase.remoteOf(place))
					_, session := sessionOver(test, clientEnd, memoryAddress, "reader")
					output, _ := openTerminal(test, session, commonTerminal())
					readUntil(test, output, lastTab)
					held = append(held, clientEnd)
				}
				for place := testCase.started; place < testCase.cap; place++ {
					clientEnd, _ := connected(server, testCase.remoteOf(place))
					held = append(held, clientEnd)
				}
				refusedClientEnd, refusedServerEnd := connected(server, testCase.remoteOf(testCase.cap))
				_ = held[len(held)-1].Close()
				synctest.Wait()
				admittedClientEnd, admittedServerEnd := connected(server, testCase.remoteOf(testCase.cap+1))
				if !isClosed(refusedServerEnd.own.closed) || len(refusedClientEnd.incoming) > 0 || isClosed(admittedServerEnd.own.closed) {
					test.Errorf("past %s, a connection was closed %t with %d writes to it, and one after a close was closed %t; "+
						"want the first closed with none and the second open", testCase.name, isClosed(refusedServerEnd.own.closed),
						len(refusedClientEnd.incoming), isClosed(admittedServerEnd.own.closed))
				}
				closeEvery(append(held, admittedClientEnd))
			})
			want := notedProbe{kind: testCase.want, address: addressOf(testCase.remoteOf(testCase.cap)), user: ""}
			if noted := kept.noted(); !slices.Contains(noted, want) {
				test.Errorf("the probes noted are %+v, want %+v among them", noted, want)
			}
		})
	}
}

// A connection that starts its session gives its place among the openings back, so sessions that start and end one
// after another, more of them than the openings' cap, never shut a reader out.
func TestAStartedSessionGivesItsOpeningBack(test *testing.T) {
	server := newServer(test, slog.New(slog.DiscardHandler), fixtureSettings(test), false)
	synctest.Test(test, func(test *testing.T) {
		for range openingConnectionCap {
			clientEnd, serverEnd := connected(server, portOf(cappedClient, 0))
			session, err := clientOver(test, clientEnd, memoryAddress, "reader").NewSession()
			if err != nil {
				test.Fatalf("NewSession = %v, want a channel for a session", err)
			}
			_ = session.Run("")
			<-serverEnd.own.closed
			synctest.Wait()
		}
		clientEnd, serverEnd := connected(server, portOf(cappedClient, 0))
		if isClosed(serverEnd.own.closed) {
			test.Errorf("after %d sessions started and ended, a connection was refused; want it taken in", openingConnectionCap)
		}
		_ = clientEnd.Close()
	})
}

// Past the cap on sessions, all clients together, a connection that starts its session is refused and closed, so the
// server holds the memory of so many sessions at most; once a session ends, its place comes free.
func TestASessionPastTheCapIsRefusedUntilOneEnds(test *testing.T) {
	kept := newKeptProbes()
	settings := fixtureSettings(test)
	settings.SessionCap = 1
	settings.Probes = kept
	server := newServer(test, slog.New(slog.DiscardHandler), settings, false)
	synctest.Test(test, func(test *testing.T) {
		firstClientEnd, firstServerEnd := connected(server, clientOf(ownAllocations, 0))
		firstClient, firstSession := sessionOver(test, firstClientEnd, memoryAddress, "reader")
		output, _ := openTerminal(test, firstSession, commonTerminal())
		readUntil(test, output, lastTab)
		pastClientEnd, pastServerEnd := connected(server, clientOf(ownAllocations, 1))
		_, pastSession := sessionOver(test, pastClientEnd, memoryAddress, "reader")
		pastStarted := pastSession.Shell()
		synctest.Wait()
		if pastStarted == nil || !isClosed(pastServerEnd.own.closed) {
			test.Errorf("a session past the cap started with %v and its connection closed %t; want it refused and closed",
				pastStarted, isClosed(pastServerEnd.own.closed))
		}
		closeClient(firstClient, firstSession)
		<-firstServerEnd.own.closed
		synctest.Wait()
		againClientEnd, _ := connected(server, clientOf(ownAllocations, 2))
		againClient, againSession := sessionOver(test, againClientEnd, memoryAddress, "reader")
		output, _ = openTerminal(test, againSession, commonTerminal())
		readUntil(test, output, lastTab)
		closeClient(againClient, againSession)
	})
	want := notedProbe{kind: sessionCapReached, address: addressOf(clientOf(ownAllocations, 1)), user: "reader"}
	if noted := kept.noted(); !slices.Contains(noted, want) {
		test.Errorf("the probes noted are %+v, want %+v among them", noted, want)
	}
}

// closeEvery closes the client's end of each connection, so the server's goroutines end before the test's bubble.
func closeEvery(clientEnds []*memoryConnection) {
	for _, clientEnd := range clientEnds {
		_ = clientEnd.Close()
	}
}

// connected connects to the server in memory from a remote address and waits until the server has taken the
// connection in or refused it; it returns the client's end and the server's.
func connected(server *Server, remote string) (*memoryConnection, *memoryConnection) {
	clientEnd, serverEnd := memoryConnections(remote)
	go server.server.HandleConn(serverEnd)
	synctest.Wait()
	return clientEnd, serverEnd
}

// portOf is the remote address of a connection from a client, at a port of its own for each place.
func portOf(client string, place int) string {
	return netip.AddrPortFrom(netip.MustParseAddr(client), uint16(firstPort+place)).String()
}

// clientOf is the remote address of a connection from the address a format writes for a place, counted from one.
func clientOf(addressFormat string, place int) string {
	return netip.AddrPortFrom(netip.MustParseAddr(fmt.Sprintf(addressFormat, place+1)), firstPort).String()
}
