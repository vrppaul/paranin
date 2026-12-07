package ssh

import (
	"log/slog"
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vrppaul/paranin/internal/clients"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// More probes than a test's server notes, so it never waits on the test
const probesAtMost = 64

// The user name a test's prober tries, and the keys a line that holds an address writes it under
const (
	proberName = "prober"
	remoteKey  = "remote"
	clientKey  = "client"
	userKey    = "user"
)

// keptProbes keeps every probe a server notes, in order, dropping any past its room, so a server never waits on a test.
type keptProbes struct {
	probes chan probe
}

// newKeptProbes keeps no probe yet.
func newKeptProbes() keptProbes {
	return keptProbes{probes: make(chan probe, probesAtMost)}
}

func (kept keptProbes) take(found probe) {
	select {
	case kept.probes <- found:
	default:
	}
}

func (kept keptProbes) droppedSince() int64 { return 0 }

// notedProbe is a probe as a test reads it: its kind, the address it came from, and the user name it tried.
type notedProbe struct {
	kind    connectionRefusal
	address string
	user    string
}

// noted are the probes noted so far, in order.
func (kept keptProbes) noted() []notedProbe {
	read := []notedProbe{}
	for len(kept.probes) > 0 {
		found := <-kept.probes
		read = append(read, notedProbe{kind: found.kind, address: found.address.String(), user: found.user})
	}
	return read
}

// addressOf is the address a remote address names, as a probe holds it.
func addressOf(remote string) string {
	return clients.AddressOf(remote).String()
}

// visitAndProbe, inside a bubble, reads a page in a session from a client, then probes from it: a session with no
// terminal, of the prober's name, and a connection that leaves before its handshake.
func visitAndProbe(test *testing.T, server *Server, remote string) {
	readerEnd, _ := connected(server, remote)
	reader, readerSession := sessionOver(test, readerEnd, memoryAddress, "reader")
	output, _ := openTerminal(test, readerSession, commonTerminal())
	readUntil(test, output, lastTab)
	closeClient(reader, readerSession)
	synctest.Wait()
	proberEnd, _ := connected(server, remote)
	_, proberSession := sessionOver(test, proberEnd, memoryAddress, proberName)
	_ = proberSession.Run("")
	synctest.Wait()
	leavingEnd, _ := connected(server, remote)
	_ = leavingEnd.Close()
	synctest.Wait()
}

// A connection refused and a session that showed no TUI are each a probe, handed on with the address it came from, its
// kind and the user name it tried; a session that showed the TUI is none.
func TestAProbeIsHandedOnWithItsAddressAndKind(test *testing.T) {
	kept := newKeptProbes()
	settings := fixtureSettings(test)
	settings.Probes = kept
	server := newServer(test, slog.New(slog.DiscardHandler), settings, false)
	remote := portOf(cappedClient, 0)
	synctest.Test(test, func(test *testing.T) {
		visitAndProbe(test, server, remote)
	})
	want := []notedProbe{
		{kind: tuiUnshown, address: addressOf(remote), user: proberName},
		{kind: handshakeFailed, address: addressOf(remote), user: ""},
	}
	if noted := kept.noted(); !slices.Equal(noted, want) {
		test.Errorf("a session read, one with no terminal and a connection that left noted the probes %+v; want %+v", noted, want)
	}
}

// A minute's probes are logged as one line, after the session read, counted by kind, with the user names they tried.
func TestAMinutesProbesAreLoggedAsOneSum(test *testing.T) {
	records := make(chan slog.Record, logLines)
	server := newServer(test, slog.New(fixtures.RecordedLog{Records: records}), fixtureSettings(test), false)
	synctest.Test(test, func(test *testing.T) {
		visitAndProbe(test, server, portOf(cappedClient, 0))
		time.Sleep(probeSummaryInterval)
		synctest.Wait()
	})
	logged := recordsOf(records)
	want := summary{kinds: map[string]int64{string(tuiUnshown): 1, string(handshakeFailed): 1}, users: map[string]int64{proberName: 1}}
	if len(logged) != 2 || !summaryOf(logged[1]).equal(want) {
		test.Errorf("a session read and a minute of two probes logged %d lines; want two, the second summing %+v", len(logged), want)
	}
}

// recordsOf are the records a log holds so far, in order.
func recordsOf(records <-chan slog.Record) []slog.Record {
	read := []slog.Record{}
	for len(records) > 0 {
		read = append(read, <-records)
	}
	return read
}

// summary is a minute's sum of probes as a test reads it: the counts by kind and by user name.
type summary struct {
	kinds map[string]int64
	users map[string]int64
}

// summaryOf is the sum a record logs.
func summaryOf(record slog.Record) summary {
	kinds, _ := valueOf(record, kindsKey)
	users, _ := valueOf(record, usersKey)
	return summary{kinds: countsOf(kinds), users: countsOf(users)}
}

// countsOf are the counts a group of the log holds, by their keys.
func countsOf(group slog.Value) map[string]int64 {
	counts := map[string]int64{}
	for _, attribute := range group.Group() {
		counts[attribute.Key] = attribute.Value.Int64()
	}
	return counts
}

// equal is whether two sums count alike.
func (counted summary) equal(other summary) bool {
	return maps.Equal(counted.kinds, other.kinds) && maps.Equal(counted.users, other.users)
}

// No line the server logs of sessions, probes or their sum holds an address, under any key or as any value.
func TestNoLogLineHoldsAnAddress(test *testing.T) {
	records := make(chan slog.Record, logLines)
	server := newServer(test, slog.New(fixtures.RecordedLog{Records: records}), fixtureSettings(test), false)
	remote := portOf(cappedClient, 0)
	synctest.Test(test, func(test *testing.T) {
		visitAndProbe(test, server, remote)
		time.Sleep(probeSummaryInterval)
		synctest.Wait()
	})
	logged := recordsOf(records)
	if len(logged) == 0 {
		test.Errorf("a session read and two probes logged nothing; want the session's close and the probes' sum")
	}
	for _, record := range logged {
		for _, attribute := range attributesOf(record) {
			if slices.Contains([]string{remoteKey, clientKey, userKey}, attribute.Key) ||
				strings.Contains(attribute.Value.String(), addressOf(remote)) {
				test.Errorf("the log line %q holds %s=%v; want no address in any line", record.Message, attribute.Key, attribute.Value)
			}
		}
	}
}

// attributeList gathers a record's attributes, those of its groups among them.
type attributeList struct {
	found []slog.Attr
}

// add gathers an attribute, and those of its group where it is one, and goes on to the next.
func (list *attributeList) add(attribute slog.Attr) bool {
	list.found = append(list.found, flattened(attribute)...)
	return true
}

// attributesOf are a record's attributes, those of its groups among them.
func attributesOf(record slog.Record) []slog.Attr {
	list := &attributeList{found: nil}
	record.Attrs(list.add)
	return list.found
}

// flattened is an attribute, and those of its group where it is one.
func flattened(attribute slog.Attr) []slog.Attr {
	found := []slog.Attr{attribute}
	value := attribute.Value.Resolve()
	for _, inner := range innerAttributes()[value.Kind() == slog.KindGroup](value) {
		found = append(found, flattened(inner)...)
	}
	return found
}

// innerAttributes are the attributes a value holds, by whether it is a group: a group's own, and none of any other.
func innerAttributes() map[bool]func(slog.Value) []slog.Attr {
	return map[bool]func(slog.Value) []slog.Attr{true: slog.Value.Group, false: noAttributes}
}

// noAttributes are the attributes a value that is no group holds: none.
func noAttributes(slog.Value) []slog.Attr {
	return nil
}
