package ssh

import (
	"bytes"
	"context"
	"log/slog"
	"maps"
	"net/netip"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	gossh "golang.org/x/crypto/ssh"

	"github.com/vrppaul/paranin/internal/clients"
	"github.com/vrppaul/paranin/internal/events"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/visitors"
)

// The user name a test's prober tries, and the variable its client sends, as OpenSSH sends the locale
const proberName = "prober"

// localeOf is the payload of the locale's variable a client sends with its session.
func localeOf() []byte {
	return gossh.Marshal(&variable{Name: "LANG", Value: "C.UTF-8"})
}

// notedProbe is a probe as a test reads it: its kind, the address it came from, and the user name it tried.
type notedProbe struct {
	kind    probeKind
	address string
	user    string
}

// notedIn are the probes handed over to probes not running, read off their queue as Run reads it.
func notedIn(probes *Probes) []notedProbe {
	read := []notedProbe{}
	for len(probes.queue) > 0 {
		found := <-probes.queue
		read = append(read, notedProbe{kind: found.kind, address: found.address.String(), user: found.user})
	}
	return read
}

// quietProbes are probes that keep no file and log nowhere, which a test reads off their queue.
func quietProbes(test *testing.T) *Probes {
	return NewProbes("", testVisitors(test), slog.New(slog.DiscardHandler))
}

// addressOf is the address a remote address names, as a probe holds it.
func addressOf(remote string) string {
	return clients.AddressOf(remote).String()
}

// runUntilStopped runs probes until their context ends and they return, then says so.
func runUntilStopped(ctx context.Context, probes *Probes, returned chan<- struct{}) {
	defer close(returned)
	probes.Run(ctx)
}

// visitAndProbe, inside a bubble, reads a page in a session from a client, then probes from it: a session with no
// terminal, of the prober's name, and a connection that leaves before its handshake. Both sessions' clients send their
// locale, as OpenSSH does.
func visitAndProbe(test *testing.T, server *Server, remote string) {
	readerEnd, _ := connected(server, remote)
	reader, readerSession := sessionOver(test, readerEnd, memoryAddress, "reader")
	if _, err := readerSession.SendRequest(environmentType, true, localeOf()); err != nil {
		test.Fatalf("send the locale = %v, want it answered", err)
	}
	output, _ := openTerminal(test, readerSession, commonTerminal())
	readUntil(test, output, lastTab)
	closeClient(reader, readerSession)
	synctest.Wait()
	proberEnd, _ := connected(server, remote)
	_, proberSession := sessionOver(test, proberEnd, memoryAddress, proberName)
	if _, err := proberSession.SendRequest(environmentType, true, localeOf()); err != nil {
		test.Fatalf("send the locale = %v, want it answered", err)
	}
	_ = proberSession.Run("")
	synctest.Wait()
	leavingEnd, _ := connected(server, remote)
	_ = leavingEnd.Close()
	synctest.Wait()
}

// A connection refused and a session that showed no TUI are each a probe, handed over with the address it came from,
// its kind and the user name it tried; a session that showed the TUI is none.
func TestAProbeIsHandedOverWithItsAddressAndKind(test *testing.T) {
	probes := quietProbes(test)
	settings := fixtureSettings(test)
	settings.Probes = probes
	server := newServer(test, slog.New(slog.DiscardHandler), settings, false)
	remote := portOf(cappedClient, 0)
	synctest.Test(test, func(test *testing.T) {
		visitAndProbe(test, server, remote)
	})
	want := []notedProbe{
		{kind: tuiUnshown, address: addressOf(remote), user: proberName},
		{kind: handshakeFailed, address: addressOf(remote), user: ""},
	}
	if noted := notedIn(probes); !slices.Equal(noted, want) {
		test.Errorf("a session read, one with no terminal and a connection that left noted the probes %+v; want %+v", noted, want)
	}
}

// visitedAndProbed runs probes, made outside a bubble as the server is, while a reader visits and a prober probes in
// one, then stops them, so they log the sum of the probes; it returns what the server and the probes logged.
func visitedAndProbed(test *testing.T) []slog.Record {
	test.Helper()
	records := make(chan slog.Record, logLines)
	logger := slog.New(fixtures.RecordedLog{Records: records})
	probes := NewProbes("", testVisitors(test), logger)
	settings := fixtureSettings(test)
	settings.Probes = probes
	server := newServer(test, logger, settings, false)
	ctx, stop := context.WithCancel(test.Context())
	returned := make(chan struct{})
	go runUntilStopped(ctx, probes, returned)
	synctest.Test(test, func(test *testing.T) {
		visitAndProbe(test, server, portOf(cappedClient, 0))
	})
	stop()
	<-returned
	return recordsOf(records)
}

// The probes are logged as one sum after the session read, counted by kind, with the user names they tried and the
// requests the probe sessions refused, which write no line of their own.
func TestTheProbesAreLoggedAsOneSum(test *testing.T) {
	logged := visitedAndProbed(test)
	want := summary{
		kinds: map[string]int64{string(tuiUnshown): 1, string(handshakeFailed): 1}, users: map[string]int64{proberName: 1},
		requests: map[string]int64{unreadableKey: 0, unreadVariableKey: 1, setAlreadyKey: 0, tooLongKey: 0},
	}
	// the reader's refused locale and the reader's close, in whichever order the requests and the session end, then the
	// sum of the probes as they stop
	if len(logged) != 3 || !summaryOf(logged[2]).equal(want) {
		test.Errorf("a session read and two probes logged %d lines; want three, the last summing %+v", len(logged), want)
	}
}

// The sum is logged each minute there were probes, and a minute with none logs nothing.
func TestTheSumIsLoggedEachMinuteOfProbes(test *testing.T) {
	records := make(chan slog.Record, logLines)
	synctest.Test(test, func(test *testing.T) {
		probes := NewProbes("", placedOrigins{}, slog.New(fixtures.RecordedLog{Records: records}))
		ctx, stop := context.WithCancel(test.Context())
		returned := make(chan struct{})
		go runUntilStopped(ctx, probes, returned)
		probes.note(portOf(cappedClient, 0), handshakeFailed, "")
		time.Sleep(probeSummaryInterval)
		synctest.Wait()
		afterFirst := len(records)
		time.Sleep(probeSummaryInterval)
		synctest.Wait()
		if afterFirst != 1 || len(records) != 1 {
			test.Errorf("a minute with a probe, then one with none, logged %d lines, then %d; want one sum, then nothing more",
				afterFirst, len(records))
		}
		stop()
		<-returned
	})
}

// recordsOf are the records a log holds so far, in order.
func recordsOf(records <-chan slog.Record) []slog.Record {
	read := []slog.Record{}
	for len(records) > 0 {
		read = append(read, <-records)
	}
	return read
}

// summary is a minute's sum of probes as a test reads it: the counts by kind, by user name and of refused requests by
// reason.
type summary struct {
	kinds    map[string]int64
	users    map[string]int64
	requests map[string]int64
}

// summaryOf is the sum a record logs.
func summaryOf(record slog.Record) summary {
	kinds, _ := valueOf(record, kindsKey)
	users, _ := valueOf(record, usersKey)
	requests, _ := valueOf(record, requestsKey)
	return summary{kinds: countsOf(kinds), users: countsOf(users), requests: countsOf(requests)}
}

// countsOf are the counts a group of the log holds, by their keys; none where a record left an empty group out.
func countsOf(group slog.Value) map[string]int64 {
	counts := map[string]int64{}
	for _, attribute := range innerAttributes()[group.Kind() == slog.KindGroup](group) {
		counts[attribute.Key] = attribute.Value.Int64()
	}
	return counts
}

// equal is whether two sums count alike.
func (counted summary) equal(other summary) bool {
	return maps.Equal(counted.kinds, other.kinds) && maps.Equal(counted.users, other.users) &&
		maps.Equal(counted.requests, other.requests)
}

// No line the server logs of sessions, probes or their sum holds a client's address as any value.
func TestNoLogLineHoldsAnAddress(test *testing.T) {
	logged := visitedAndProbed(test)
	if len(logged) == 0 {
		test.Errorf("a session read and two probes logged nothing; want the session's close and the probes' sum")
	}
	for _, record := range logged {
		for _, attribute := range attributesOf(record) {
			if strings.Contains(attribute.Value.String(), addressOf(portOf(cappedClient, 0))) {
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

// placedOrigins place each address of a table where the table says, and any other nowhere.
type placedOrigins map[netip.Addr]visitors.Origin

func (placed placedOrigins) OriginOf(address netip.Addr) visitors.Origin {
	return placed[address]
}

// originOf is where an address lies: a network held by an organization, in a country.
func originOf(organization, country string) visitors.Origin {
	return visitors.Origin{
		Network: events.Network{Number: 0, Organization: organization, Kind: events.NetworkUnlisted},
		Place:   events.Place{Country: country, City: ""},
	}
}

// summedOnce runs probes in a bubble, hands them the probes noted, stops them, and returns what they logged.
func summedOnce(test *testing.T, origins origins, noted []notedProbe) []slog.Record {
	test.Helper()
	records := make(chan slog.Record, logLines)
	synctest.Test(test, func(test *testing.T) {
		probes := NewProbes("", origins, slog.New(fixtures.RecordedLog{Records: records}))
		ctx, stop := context.WithCancel(test.Context())
		returned := make(chan struct{})
		go runUntilStopped(ctx, probes, returned)
		for _, found := range noted {
			probes.note(netip.AddrPortFrom(netip.MustParseAddr(found.address), firstPort).String(), found.kind, found.user)
		}
		synctest.Wait()
		stop()
		<-returned
	})
	return recordsOf(records)
}

// The sum names the networks its probes came from: an organization and its country, either alone, or unknown.
func TestTheSumNamesTheNetworksOfItsProbes(test *testing.T) {
	const (
		bothKnown    = "203.0.113.1"
		holderAlone  = "203.0.113.2"
		countryAlone = "203.0.113.3"
		neither      = "203.0.113.4"
	)
	origins := placedOrigins{
		netip.MustParseAddr(bothKnown): originOf("Example Networks", "DE"), netip.MustParseAddr(holderAlone): originOf("Example Hosting", ""),
		netip.MustParseAddr(countryAlone): originOf("", "CZ"),
	}
	noted := []notedProbe{}
	for _, address := range []string{bothKnown, holderAlone, countryAlone, neither} {
		noted = append(noted, notedProbe{kind: handshakeFailed, address: address, user: ""})
	}
	logged := summedOnce(test, origins, noted)
	if len(logged) != 1 {
		test.Fatalf("probes from four networks logged %d lines; want one sum", len(logged))
	}
	grouped, _ := valueOf(logged[0], networksKey)
	want := map[string]int64{"Example Networks (DE)": 1, "Example Hosting": 1, "CZ": 1, unknownNetwork: 1}
	if networks := countsOf(grouped); !maps.Equal(networks, want) {
		test.Errorf("probes from four networks named the networks %v; want %v", networks, want)
	}
}

// Past the bound on user names, the sum counts a name among the others, so a flood of names holds a bounded memory.
func TestTheSumCountsUserNamesPastItsBoundAsOthers(test *testing.T) {
	const pastTheBound = 3
	noted := []notedProbe{}
	for place := range mostUsersNamed + pastTheBound {
		noted = append(noted, notedProbe{kind: tuiUnshown, address: cappedClient, user: proberName + strconv.Itoa(place)})
	}
	logged := summedOnce(test, placedOrigins{}, noted)
	if len(logged) != 1 {
		test.Fatalf("%d user names logged %d lines; want one sum", len(noted), len(logged))
	}
	users, _ := valueOf(logged[0], usersKey)
	others, _ := valueOf(logged[0], otherUsersKey)
	if named := len(countsOf(users)); named != mostUsersNamed || others.Int64() != pastTheBound {
		test.Errorf("%d user names were summed as %d named and %d others; want %d named and %d others", len(noted), named,
			others.Int64(), mostUsersNamed, pastTheBound)
	}
}

// A stop logs the probes summed since the last minute, so the last of them is not lost.
func TestAStopLogsTheProbesOfTheLastMinute(test *testing.T) {
	logged := summedOnce(test, placedOrigins{}, []notedProbe{{kind: handshakeFailed, address: cappedClient, user: ""}})
	if len(logged) != 1 || !summaryOf(logged[0]).equal(summary{
		kinds: map[string]int64{string(handshakeFailed): 1}, users: map[string]int64{},
		requests: map[string]int64{unreadableKey: 0, unreadVariableKey: 0, setAlreadyKey: 0, tooLongKey: 0},
	}) {
		test.Errorf("a probe noted, then a stop, logged %d lines; want one sum, of the probe", len(logged))
	}
}

// A file that cannot be written is said so in the log at most once a minute, however many probes fail to reach it.
func TestAFailingFileIsLoggedOnceAMinute(test *testing.T) {
	var warnings bytes.Buffer
	synctest.Test(test, func(test *testing.T) {
		missing := filepath.Join(test.TempDir(), "missing", probeFileName)
		probes := NewProbes(missing, placedOrigins{}, slog.New(slog.NewJSONHandler(&warnings, &slog.HandlerOptions{Level: slog.LevelWarn})))
		ctx, stop := context.WithCancel(test.Context())
		returned := make(chan struct{})
		go runUntilStopped(ctx, probes, returned)
		probes.note(portOf(cappedClient, 0), handshakeFailed, "")
		probes.note(portOf(cappedClient, 1), handshakeFailed, "")
		synctest.Wait()
		time.Sleep(probeFaultInterval)
		probes.note(portOf(cappedClient, 2), handshakeFailed, "")
		synctest.Wait()
		stop()
		<-returned
	})
	if lines := bytes.Count(warnings.Bytes(), []byte{lineEnd}); lines != 2 {
		test.Errorf("three probes the file failed, two within a minute, logged %d warnings; want 2", lines)
	}
}
