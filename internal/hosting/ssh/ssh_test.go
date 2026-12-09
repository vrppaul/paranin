package ssh

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	gossh "golang.org/x/crypto/ssh"

	"github.com/vrppaul/paranin/internal/events"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/release"
)

// A terminal's size, and timeouts too long to end a test's session.
const (
	terminalWidth  = 100
	terminalHeight = 30
	longTimeout    = time.Hour
	// logLines is more lines than a session logs, so the server never waits on the test.
	logLines = 16
	// testDeadline is how long a connection lasts before the client gives up, instead of hanging until go test does.
	testDeadline = 10 * time.Second
	// logWait is how long a test waits for the server to log, within the connection's deadline, so the server is what
	// closes the session.
	logWait = 3 * time.Second
	// openingTimeout is how long a connection may take to start its session: ample on a busy machine, within the
	// connection's deadline.
	openingTimeout = 6 * time.Second
	// sessionEndTolerance is how soon after its session a connection closes, on a bubble's clock, which moves only on
	// the TUI's frames while the session ends.
	sessionEndTolerance = time.Second
	// sftpSubsystem is the subsystem a client asks for to move files.
	sftpSubsystem = "sftp"
	// clientVersion is the line an SSH client opens with, naming its protocol and software.
	clientVersion = "SSH-2.0-test\r\n"
	// lastTab is the footer's last window on the résumé; a test reads up to it, so the first screen is whole.
	lastTab = "3:projects"
	// loopbackClient is the address a test's client connects from; endOfTransmission is Ctrl+D as a terminal sends it.
	loopbackClient    = "127.0.0.1"
	endOfTransmission = "\x04"
	// sessionsAtOnce is more sessions than a test opens at once.
	sessionsAtOnce = 8
)

// commonTerminal is the size of a reader's terminal, well within the bound.
func commonTerminal() terminalSize {
	return terminalSize{width: terminalWidth, height: terminalHeight}
}

// A session opens on the blog page its user's name reaches (D26): the list, a post by number, or an older version by
// its address; the server hands the TUI the blog in every language beside the site's pages.
func TestASessionOpensOnTheBlogsPageItsUserNames(test *testing.T) {
	cases := []struct {
		user  string
		shown string
	}{
		{user: "blog", shown: "1:posts*"},
		{user: "blog/1", shown: "2:reading-slowly*"},
		{user: "blog/reading-slowly/2026-11-10", shown: "Slow reading"},
		{user: "ru/blog/1", shown: "Медленное чтение"},
	}
	address := serving(test, slog.New(slog.DiscardHandler))
	for _, testCase := range cases {
		test.Run(testCase.user, func(test *testing.T) {
			output, _ := openTerminal(test, clientSession(test, address, testCase.user), commonTerminal())
			readUntil(test, output, testCase.shown)
		})
	}
}

// A draft's number opens the draft only on a server run to read drafts; on any other it names no post and the list
// is shown.
func TestADraftOpensForItsAuthorAlone(test *testing.T) {
	cases := []struct {
		name   string
		drafts bool
		shown  string
	}{
		{name: "to the public", drafts: false, shown: "1:posts*"},
		{name: "to its author", drafts: true, shown: "2:notes-on-tools*"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			address := listening(test, newServer(test, slog.New(slog.DiscardHandler), fixtureSettings(test), testCase.drafts))
			output, _ := openTerminal(test, clientSession(test, address, "blog/2"), commonTerminal())
			readUntil(test, output, testCase.shown)
		})
	}
}

// Terminal sizes beyond the bound in one direction, within what Bubble Tea takes (4096 a side, about a million cells),
// and a width too narrow for the footer to name the last tab.
const (
	widestChange  = 4096
	tallestChange = 2048
	narrowWidth   = 30
)

// sessionAllocation is the most a session may allocate, in bytes, from opening to its first screen: at the bound it
// takes about 20 MB, and a terminal one size over the bound would take more than 140 MB.
const sessionAllocation = 64 << 20

// A terminal larger than the bound, as it opens or as it grows, takes a session no more memory than the bound's,
// and its reader still reads the résumé. A narrow terminal opened first names the last tab only once it has grown.
func TestATerminalLargerThanTheBoundTakesTheBoundsMemory(test *testing.T) {
	narrow := terminalSize{width: narrowWidth, height: terminalHeight}
	wider := terminalSize{width: widestChange, height: tallestTerminal}
	taller := terminalSize{width: widestTerminal, height: tallestChange}
	cases := []struct {
		name    string
		opening terminalSize
		changes []terminalSize
	}{
		{name: "opening wider", opening: wider, changes: nil},
		{name: "opening taller", opening: taller, changes: nil},
		{name: "growing wider", opening: narrow, changes: []terminalSize{wider}},
		{name: "growing taller", opening: narrow, changes: []terminalSize{taller}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			address := serving(test, slog.New(slog.DiscardHandler))
			before := allocated()
			session := clientSession(test, address, "reader")
			output, _ := openTerminal(test, session, testCase.opening)
			for _, size := range testCase.changes {
				if err := session.WindowChange(size.height, size.width); err != nil {
					test.Fatalf("WindowChange(%+v) = %v, want the terminal grown", size, err)
				}
			}
			readUntil(test, output, lastTab)
			if taken := allocated() - before; taken > sessionAllocation {
				test.Errorf("a terminal opening at %+v and changing to %+v took %d bytes to draw, want %d at most", testCase.opening,
					testCase.changes, taken, sessionAllocation)
			}
		})
	}
}

// strayTerminalRequest is a terminal request (RFC 4254) with a byte after its end.
type strayTerminalRequest struct {
	Term         string
	Columns      uint32
	Rows         uint32
	WidthPixels  uint32
	HeightPixels uint32
	Modes        string
	Stray        uint8
}

// A request for a terminal whose size cannot be read is refused, and the session has no terminal, however much of
// the request charm.land/ssh would read: what it read would be the size unbounded.
func TestATerminalOfAnUnreadableSizeIsRefused(test *testing.T) {
	address := serving(test, slog.New(slog.DiscardHandler))
	session := clientSession(test, address, "reader")
	asked := strayTerminalRequest{
		Term: "xterm-256color", Columns: widestChange, Rows: tallestChange, WidthPixels: 0, HeightPixels: 0,
		Modes: "", Stray: 0,
	}
	if accepted, err := session.SendRequest(terminalRequestType, true, gossh.Marshal(&asked)); accepted || err != nil {
		test.Fatalf("a terminal request with a stray byte = %t, %v; want it refused", accepted, err)
	}
	if _, err := session.CombinedOutput(""); err == nil {
		test.Errorf("the session after its terminal was refused ran with no error, want it refused for want of a terminal")
	}
}

// variable is an environment request payload (RFC 4254).
type variable struct {
	Name  string
	Value string
}

// strayByte stands where a payload should start with a name's length; it is too short to hold one.
const strayByte = 0xff

// A variable a client sets in its session's environment, as OpenSSH's SendEnv does, is taken only if the colour
// profile or the record reads it, once, and with a value no longer than any read; any other is refused, and one whose
// payload cannot be read, since charm.land/ssh would keep every one it was sent.
func TestOnlyTheVariablesOfTheEnvironmentReadAreTaken(test *testing.T) {
	noColour := variable{Name: "NO_COLOR", Value: "1"}
	cases := []struct {
		name    string
		before  []variable
		payload []byte
		refused bool
	}{
		{name: "a variable of colour", before: nil, payload: gossh.Marshal(&noColour), refused: false},
		{name: "the ask not to be counted", before: nil, payload: gossh.Marshal(&variable{Name: doNotTrackVariable, Value: "1"}), refused: false},
		{name: "a variable nothing reads", before: nil, payload: gossh.Marshal(&variable{Name: "LANG", Value: "C.UTF-8"}), refused: true},
		{
			name: "a variable of colour again", before: []variable{noColour},
			payload: gossh.Marshal(&variable{Name: "NO_COLOR", Value: "0"}), refused: true,
		},
		{
			name: "a variable of colour too long", before: nil,
			payload: gossh.Marshal(&variable{Name: "COLORTERM", Value: strings.Repeat(floodKey, longestTakenValue+1)}), refused: true,
		},
		{name: "a payload that cannot be read", before: nil, payload: []byte{strayByte}, refused: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			session := clientSession(test, serving(test, slog.New(slog.DiscardHandler)), "reader")
			for _, taken := range testCase.before {
				if err := session.Setenv(taken.Name, taken.Value); err != nil {
					test.Fatalf("Setenv(%q, %q) = %v, want it taken", taken.Name, taken.Value, err)
				}
			}
			accepted, err := session.SendRequest(environmentType, true, testCase.payload)
			if err != nil || accepted == testCase.refused {
				test.Errorf("an env request of %q after %+v = %t, %v; want refused %t", testCase.payload, testCase.before,
					accepted, err, testCase.refused)
			}
		})
	}
}

// The requests a session that showed the TUI refuses reach the log once, as its requests end, by the session's name,
// with how many there were of each reason, so a client sending a flood of them writes one line.
func TestASessionsRefusedRequestsAreLoggedOnce(test *testing.T) {
	language := localeOf()
	noColour := gossh.Marshal(&variable{Name: "NO_COLOR", Value: "1"})
	tooLong := gossh.Marshal(&variable{Name: "COLORTERM", Value: strings.Repeat(floodKey, longestTakenValue+1)})
	cases := []struct {
		name     string
		payloads [][]byte
		counted  refusalsCounted
	}{
		{
			name: "one", payloads: [][]byte{language},
			counted: refusalsCounted{unreadable: 0, unread: 1, setAlready: 0, tooLong: 0},
		},
		{
			name: "several, each for its reason", payloads: [][]byte{language, language, noColour, noColour, tooLong, {strayByte}},
			counted: refusalsCounted{unreadable: 1, unread: 2, setAlready: 1, tooLong: 1},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			records := make(chan slog.Record, logLines)
			session := clientSession(test, serving(test, slog.New(fixtures.RecordedLog{Records: records})), "reader")
			for _, payload := range testCase.payloads {
				if _, err := session.SendRequest(environmentType, true, payload); err != nil {
					test.Fatalf("an env request of %q = %v, want it answered", payload, err)
				}
			}
			output, _ := openTerminal(test, session, commonTerminal())
			readUntil(test, output, lastTab)
			if err := session.Close(); err != nil {
				test.Fatalf("Close of the session = %v, want it closed", err)
			}
			// the refusals' line and the session's close, in whichever order the requests and the session end
			first, second := nextRecord(test, records), nextRecord(test, records)
			counted := countedIn(first).plus(countedIn(second))
			if counted != testCase.counted || !hasKey(first, sessionKey) || !hasKey(second, sessionKey) || len(records) > 0 {
				test.Errorf("the log after the requests %q = %v, %v, counting %+v; want the session's close and one line counting "+
					"%+v, each by the session's name", testCase.payloads, first, second, counted, testCase.counted)
			}
		})
	}
}

// refusalsCounted holds the refused-request counts the log reports, by reason.
type refusalsCounted struct {
	unreadable int64
	unread     int64
	setAlready int64
	tooLong    int64
}

// plus are two lines' counts together.
func (counted refusalsCounted) plus(other refusalsCounted) refusalsCounted {
	return refusalsCounted{
		unreadable: counted.unreadable + other.unreadable, unread: counted.unread + other.unread,
		setAlready: counted.setAlready + other.setAlready, tooLong: counted.tooLong + other.tooLong,
	}
}

// countedIn returns the refused-request counts of a record; zeros if it has none.
func countedIn(record slog.Record) refusalsCounted {
	return refusalsCounted{
		unreadable: countOf(record, unreadableKey), unread: countOf(record, unreadVariableKey),
		setAlready: countOf(record, setAlreadyKey), tooLong: countOf(record, tooLongKey),
	}
}

// countOf returns the count under a key in the record, or 0.
func countOf(record slog.Record, key string) int64 {
	value, _ := valueOf(record, key)
	count, _ := value.Any().(int64)
	return count
}

// A connection opens one session: a second is refused for want of resources while the first is open, so one connection
// cannot hold the TUI's memory many times over, and the refusal is a probe of its kind from the client's address
// (SEC-13).
func TestASecondSessionOnAConnectionIsRefusedAsAProbe(test *testing.T) {
	kept := quietProbes(test)
	settings := fixtureSettings(test)
	settings.Probes = kept
	address := listening(test, newServer(test, slog.New(slog.DiscardHandler), settings, false))
	connection := dialed(test, address)
	client, first := sessionOver(test, connection, address, "reader")
	output, _ := openTerminal(test, first, commonTerminal())
	readUntil(test, output, lastTab)
	var refusal *gossh.OpenChannelError
	if _, err := client.NewSession(); !errors.As(err, &refusal) || refusal.Reason != gossh.ResourceShortage {
		test.Errorf("a second session on the connection = %v, want it refused for want of resources", err)
	}
	want := notedProbe{kind: secondSessionRefused, address: addressOf(connection.LocalAddr().String()), user: "reader"}
	if noted := notedIn(kept); !slices.Contains(noted, want) {
		test.Errorf("the probes noted are %+v, want %+v among them", noted, want)
	}
}

// A session its reader closes leaves no goroutine behind once the server has stopped: the bubble fails on one still
// blocked as it ends.
func TestAClosedSessionLeavesNoGoroutineBehind(test *testing.T) {
	server := newServer(test, slog.New(slog.DiscardHandler), fixtureSettings(test), false)
	synctest.Test(test, func(test *testing.T) {
		clientEnd, serverEnd := memoryConnections(memoryAddress)
		go server.server.HandleConn(serverEnd)
		client, session := sessionOver(test, clientEnd, memoryAddress, "reader")
		output, _ := openTerminal(test, session, commonTerminal())
		readUntil(test, output, lastTab)
		closeClient(client, session)
		if err := server.Shutdown(test.Context()); err != nil {
			test.Errorf("Shutdown after the session closed = %v, want the server stopped", err)
		}
	})
}

// A connection that starts no session, however far it goes, is closed once its time to start one is up, so a client
// that only connects, or only shakes hands, holds a descriptor of the server's for that time at most; its refusal is
// noted once as a probe of its kind, and a handshake the limit cut short is not noted again (SEC-13).
func TestAConnectionThatStartsNoSessionIsClosedAndNotedOnce(test *testing.T) {
	cases := []struct {
		name    string
		reaches func(test *testing.T, connection net.Conn)
		want    []probeKind
	}{
		{name: "sending nothing", reaches: sendingNothing, want: []probeKind{openingTimedOut}},
		{name: "shaking hands", reaches: shakingHands, want: []probeKind{openingTimedOut}},
		{name: "opening a channel with no shell", reaches: openingAChannel, want: []probeKind{openingTimedOut}},
		{name: "asking for a subsystem", reaches: askingForASubsystem, want: []probeKind{subsystemRefused, openingTimedOut}},
		{name: "leaving the handshake", reaches: leavingTheHandshake, want: []probeKind{handshakeFailed}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			kept := quietProbes(test)
			settings := fixtureSettings(test)
			settings.Probes = kept
			server := newServer(test, slog.New(slog.DiscardHandler), settings, false)
			synctest.Test(test, func(test *testing.T) {
				clientEnd, serverEnd := memoryConnections(memoryAddress)
				go server.server.HandleConn(serverEnd)
				opened := time.Now()
				testCase.reaches(test, clientEnd)
				<-serverEnd.own.closed
				if held := time.Since(opened); held > openingTimeout {
					test.Errorf("a connection %s was held %s, want it closed within %s", testCase.name, held, openingTimeout)
				}
			})
			kinds := []probeKind{}
			for _, noted := range notedIn(kept) {
				kinds = append(kinds, noted.kind)
			}
			if !slices.Equal(kinds, testCase.want) {
				test.Errorf("a connection %s noted the probes %+v, want %+v", testCase.name, kinds, testCase.want)
			}
		})
	}
}

// sendingNothing is a client that connects and sends nothing.
func sendingNothing(*testing.T, net.Conn) {}

// shakingHands is a client that finishes its handshake and opens no channel.
//
//wrapper:a case of the table, in the shape the table hands every case
func shakingHands(test *testing.T, connection net.Conn) {
	clientOver(test, connection, memoryAddress, "reader")
}

// openingAChannel is a client that opens a channel for a session and asks it for nothing.
func openingAChannel(test *testing.T, connection net.Conn) {
	if _, err := clientOver(test, connection, memoryAddress, "reader").NewSession(); err != nil {
		test.Fatalf("NewSession = %v, want a channel for a session", err)
	}
}

// askingForASubsystem is a client that asks its session for a subsystem, which a kiosk refuses.
func askingForASubsystem(test *testing.T, connection net.Conn) {
	session, err := clientOver(test, connection, memoryAddress, "reader").NewSession()
	if err != nil {
		test.Fatalf("NewSession = %v, want a channel for a session", err)
	}
	if err := session.RequestSubsystem(sftpSubsystem); err == nil {
		test.Errorf("RequestSubsystem(%q) = %v, want it refused", sftpSubsystem, err)
	}
}

// A connection ends with its one session, since it may open no other: a client that keeps its connection, as
// OpenSSH's ControlPersist does, holds no descriptor of the server's for a session it has closed.
func TestAConnectionEndsWithItsSession(test *testing.T) {
	server := newServer(test, slog.New(slog.DiscardHandler), fixtureSettings(test), false)
	synctest.Test(test, func(test *testing.T) {
		clientEnd, serverEnd := memoryConnections(memoryAddress)
		go server.server.HandleConn(serverEnd)
		client, session := sessionOver(test, clientEnd, memoryAddress, "reader")
		output, _ := openTerminal(test, session, commonTerminal())
		readUntil(test, output, lastTab)
		closed := time.Now()
		if err := session.Close(); err != nil {
			test.Fatalf("Close of the session = %v, want it closed", err)
		}
		if err := client.Wait(); err == nil {
			test.Fatalf("Wait on the connection after its session = %v, want it ended by the server", err)
		}
		if held := time.Since(closed); held > sessionEndTolerance {
			test.Errorf("a connection was held %s after its session closed, want it closed within %s", held, sessionEndTolerance)
		}
	})
}

// The idle and maximum times of a session, for a test that waits on one of them.
const (
	shortIdleTimeout    = 5 * time.Minute
	shortMaximumTimeout = 20 * time.Minute
)

// A session is closed once its reader has sat idle for the idle timeout, and once it has lasted the maximum timeout,
// whichever comes first.
func TestASessionIsClosedByItsIdleAndItsMaximumTimeout(test *testing.T) {
	cases := []struct {
		name        string
		idle        time.Duration
		maximum     time.Duration
		closesAfter time.Duration
	}{
		{name: "left idle", idle: shortIdleTimeout, maximum: longTimeout, closesAfter: shortIdleTimeout},
		{name: "kept to the maximum", idle: longTimeout, maximum: shortMaximumTimeout, closesAfter: shortMaximumTimeout},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			settings := fixtureSettings(test)
			settings.IdleTimeout, settings.MaxTimeout = testCase.idle, testCase.maximum
			server := newServer(test, slog.New(slog.DiscardHandler), settings, false)
			synctest.Test(test, func(test *testing.T) {
				clientEnd, serverEnd := memoryConnections(memoryAddress)
				go server.server.HandleConn(serverEnd)
				_, session := sessionOver(test, clientEnd, memoryAddress, "reader")
				output, _ := openTerminal(test, session, commonTerminal())
				readUntil(test, output, lastTab)
				opened := time.Now()
				<-serverEnd.own.closed
				if held := time.Since(opened); held < testCase.closesAfter-sessionEndTolerance || held > testCase.closesAfter+sessionEndTolerance {
					test.Errorf("a session %s was held %s, want it closed after %s", testCase.name, held, testCase.closesAfter)
				}
			})
		})
	}
}

// A connection that starts its session in time keeps it past the time to start one: its reader still reads.
func TestASessionStartedInTimeOutlivesItsTimeToStart(test *testing.T) {
	server := newServer(test, slog.New(slog.DiscardHandler), fixtureSettings(test), false)
	synctest.Test(test, func(test *testing.T) {
		clientEnd, serverEnd := memoryConnections(memoryAddress)
		go server.server.HandleConn(serverEnd)
		client, session := sessionOver(test, clientEnd, memoryAddress, "reader")
		output, input := openTerminal(test, session, commonTerminal())
		readUntil(test, output, lastTab)
		time.Sleep(openingTimeout)
		if _, err := io.WriteString(input, ":e tidy-tool\r"); err != nil {
			test.Fatalf("type :e tidy-tool past the time to start = %v, want the session open", err)
		}
		readUntil(test, output, "tidies files")
		closeClient(client, session)
		if err := server.Shutdown(test.Context()); err != nil {
			test.Errorf("Shutdown after the session closed = %v, want the server stopped", err)
		}
	})
}

// What a test floods a session with, and the bytes that open and close a bracketed paste.
const (
	floodBytes  = 8 << 10
	floodKey    = "z"
	pasteOpens  = "\x1b[200~"
	pasteCloses = "\x1b[201~"
)

// The pace no reader outruns, in bytes a second, and the most an ordinary paste sends at once.
const (
	readersPace   = 200
	ordinaryPaste = 4 << 10
)

// The room a test leaves for an ordinary paste (its marks, the command after it and the terminal's answers as the TUI
// opens), and how soon a paste must arrive to count as at once.
const (
	pasteRoom  = 256
	pasteDelay = time.Second
)

// A flood of a client's input, keys or a paste left open, reaches the TUI no faster than a reader types, so a client
// can spend the server's time and memory only at that pace: a command typed after the flood is answered no sooner. An
// ordinary paste is never stalled by that pace: a command typed after it is answered within a second.
func TestInputReachesTheTUIAtAReadersPaceAndAPasteAtOnce(test *testing.T) {
	flood := strings.Repeat(floodKey, floodBytes)
	cases := []struct {
		name    string
		sent    string
		atLeast time.Duration
		atMost  time.Duration
	}{
		{
			name: "a flood of keys", sent: flood,
			atLeast: time.Duration(len(flood)-ordinaryPaste) * time.Second / readersPace, atMost: longTimeout,
		},
		{
			name: "a flood of a paste", sent: pasteOpens + flood + pasteCloses,
			atLeast: time.Duration(len(flood)+len(pasteOpens)+len(pasteCloses)-ordinaryPaste) * time.Second / readersPace, atMost: longTimeout,
		},
		{
			name: "an ordinary paste", sent: pasteOpens + strings.Repeat(floodKey, ordinaryPaste-pasteRoom) + pasteCloses,
			atLeast: 0, atMost: pasteDelay,
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			server := newServer(test, slog.New(slog.DiscardHandler), fixtureSettings(test), false)
			synctest.Test(test, func(test *testing.T) {
				clientEnd, serverEnd := memoryConnections(memoryAddress)
				go server.server.HandleConn(serverEnd)
				client, session := sessionOver(test, clientEnd, memoryAddress, "reader")
				output, input := openTerminal(test, session, commonTerminal())
				readUntil(test, output, lastTab)
				sent := time.Now()
				if _, err := io.WriteString(input, testCase.sent+":e tidy-tool\r"); err != nil {
					test.Fatalf("send %s = %v, want it taken", testCase.name, err)
				}
				readUntil(test, output, "tidies files")
				if taken := time.Since(sent); taken < testCase.atLeast || taken > testCase.atMost {
					test.Errorf("%s of %d bytes took %s to reach the TUI, want between %s and %s", testCase.name, len(testCase.sent),
						taken, testCase.atLeast, testCase.atMost)
				}
				closeClient(client, session)
			})
		})
	}
}

// A session its reader closes ends there, its TUI with it, though its client keeps the connection, as OpenSSH's
// ControlPersist does: the client holds no TUI it has closed. It runs on a socket: a TUI left
// running once its session is closed keeps wish reading the session's closed window changes, which no synctest
// bubble sees blocked.
func TestASessionClosedOnAnOpenConnectionEnds(test *testing.T) {
	records := make(chan slog.Record, logLines)
	address := serving(test, slog.New(fixtures.RecordedLog{Records: records}))
	session := clientSession(test, address, "reader")
	output, _ := openTerminal(test, session, commonTerminal())
	readUntil(test, output, lastTab)
	if err := session.Close(); err != nil {
		test.Fatalf("Close of the session = %v, want it closed", err)
	}
	if !hasKey(nextRecord(test, records), lastedKey) {
		test.Errorf("the log after the session closed holds no session's close, want it closed with its connection open")
	}
}

// allocated is how many bytes the process has allocated since it started, freed or not.
func allocated() uint64 {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	return memory.TotalAlloc
}

// A stop whose wait runs out closes the sessions still open, and stops cleanly: a reader may keep a session open
// for as long as the server lets them. The server's end of the session is what closes, well before the client's
// own deadline would.
func TestAStopClosesTheSessionsStillOpen(test *testing.T) {
	records := make(chan slog.Record, logLines)
	server := newServer(test, slog.New(fixtures.RecordedLog{Records: records}), fixtureSettings(test), false)
	address := listening(test, server)
	output, _ := openTerminal(test, clientSession(test, address, "reader"), commonTerminal())
	readUntil(test, output, lastTab)
	ended, end := context.WithCancel(context.Background())
	end()
	if err := server.Shutdown(ended); err != nil {
		test.Errorf("Shutdown with the wait run out = %v, want the sessions closed and no error", err)
	}
	if closed := nextRecord(test, records); !hasKey(closed, lastedKey) {
		test.Errorf("the log = %v, want the session closed by the stop with how long it lasted", closed)
	}
}

// hasKey is whether a record holds a value under a key.
func hasKey(record slog.Record, key string) bool {
	_, held := valueOf(record, key)
	return held
}

// The signal that stops the server leaves its sessions open: the server alone ends them, once it has waited for
// them, so no session's program may take the signal for its own.
func TestTheServersSignalLeavesItsSessionsOpen(test *testing.T) {
	address := serving(test, slog.New(slog.DiscardHandler))
	output, input := openTerminal(test, clientSession(test, address, "reader"), commonTerminal())
	readUntil(test, output, lastTab)
	stops := make(chan os.Signal, 1)
	signal.Notify(stops, syscall.SIGTERM)
	defer signal.Stop(stops)
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		test.Fatalf("send the stop signal: %v", err)
	}
	<-stops
	if _, err := io.WriteString(input, "l"); err != nil {
		test.Fatalf("press l = %v, want the session still open", err)
	}
	readUntil(test, output, "Kept the queue")
}

// A session opens a project's page with :e: the server hands the TUI the projects' pages beside the site's others.
func TestASessionOpensAProjectsPage(test *testing.T) {
	address := serving(test, slog.New(slog.DiscardHandler))
	output, input := openTerminal(test, clientSession(test, address, "reader"), commonTerminal())
	readUntil(test, output, lastTab)
	if _, err := io.WriteString(input, ":e tidy-tool\r"); err != nil {
		test.Fatalf("type :e tidy-tool = %v, want the session open", err)
	}
	readUntil(test, output, "tidies files")
}

// clientLetters hands on the client each letter came from, and answers it as sent.
type clientLetters struct {
	clients chan netip.Addr
}

func (letters clientLetters) Receive(_ context.Context, fields letter.Fields, offer letter.Offer, client netip.Addr) letter.Outcome {
	letters.clients <- client
	written, _, _ := letter.Read(fields, offer)
	return letter.Sent{Letter: written}
}

// A letter written in a session's form reaches the letters the server was given from the address the session's client
// connected from: the form opened by :hire, the mail answered, the name and the subject skipped, the message sent by
// Ctrl+D.
func TestALetterFromTheFormComesFromTheSessionsClient(test *testing.T) {
	letters := clientLetters{clients: make(chan netip.Addr, 1)}
	settings := fixtureSettings(test)
	settings.Letters = letters
	address := listening(test, newServer(test, slog.New(slog.DiscardHandler), settings, false))
	output, input := openTerminal(test, clientSession(test, address, "reader"), commonTerminal())
	readUntil(test, output, lastTab)
	go func() { _, _ = io.Copy(io.Discard, output) }()
	if _, err := io.WriteString(input, ":hire\rreader@example.test\r\t\r\t\rHello"+endOfTransmission); err != nil {
		test.Fatalf("write a letter in the form = %v, want the session open", err)
	}
	want := netip.MustParseAddr(loopbackClient)
	select {
	case client := <-letters.clients:
		if client != want {
			test.Errorf("the letter came from %s, want %s", client, want)
		}
	case <-time.After(logWait):
		test.Fatalf("no letter reached the letters for %s", logWait)
	}
}

// The details a session records a letter by, sent or withheld, by their types' names
func letterDetails() map[string]bool {
	return map[string]bool{fmt.Sprintf("%T", events.LetterSent{}): true, fmt.Sprintf("%T", events.LetterWithheld{}): true}
}

// A letter written in a session's form reaches the letters and is recorded as sent; one the record says came too soon
// after the session's visit began is kept from them and recorded as withheld, by why.
func TestALetterFromTheFormTooSoonIsKeptFromTheLetters(test *testing.T) {
	cases := []struct {
		name    string
		tooSoon bool
		taken   int
		want    events.Detail
	}{
		{name: "a letter in time", tooSoon: false, taken: 1, want: events.LetterSent{}},
		{name: "a letter too soon", tooSoon: true, taken: 0, want: events.LetterWithheld{Reason: events.WithheldTooSoon}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			letters := clientLetters{clients: make(chan netip.Addr, 1)}
			kept := newSessionEvents()
			kept.lettersTooSoon = testCase.tooSoon
			settings := fixtureSettings(test)
			settings.Letters, settings.Recorder = letters, kept
			address := listening(test, newServer(test, slog.New(slog.DiscardHandler), settings, false))
			output, input := openTerminal(test, clientSession(test, address, "reader"), commonTerminal())
			readUntil(test, output, lastTab)
			go func() { _, _ = io.Copy(io.Discard, output) }()
			if _, err := io.WriteString(input, ":hire\rreader@example.test\r\t\r\t\rHello"+endOfTransmission); err != nil {
				test.Fatalf("write a letter in the form = %v, want the session open", err)
			}
			recorded := kept.next(test)
			for !letterDetails()[fmt.Sprintf("%T", recorded.Detail)] {
				recorded = kept.next(test)
			}
			if recorded.Detail != testCase.want || len(letters.clients) != testCase.taken {
				test.Errorf("the letter is recorded as %+v, the letters taking %d; want %+v, %d taken", recorded.Detail, len(letters.clients), testCase.want, testCase.taken)
			}
		})
	}
}

// A session with no terminal is refused, and a command sent with it is never run: the server is a kiosk, not a
// shell.
func TestASessionWithoutATerminalIsRefused(test *testing.T) {
	address := serving(test, slog.New(slog.DiscardHandler))
	output, err := clientSession(test, address, "reader").CombinedOutput("echo ran")
	if err == nil || strings.Contains(string(output), "ran") {
		test.Errorf("a command with no terminal = %q, %v; want it refused, not run", output, err)
	}
}

// A session that showed the TUI is logged once, as it closes, by the name its record keeps it by, with how long it
// lasted.
func TestASessionThatShowedTheTUIIsLoggedByNameAtTheClose(test *testing.T) {
	records := make(chan slog.Record, logLines)
	kept := newSessionEvents()
	settings := fixtureSettings(test)
	settings.Recorder = kept
	address := listening(test, newServer(test, slog.New(fixtures.RecordedLog{Records: records}), settings, false))
	session := clientSession(test, address, "reader")
	output, _ := openTerminal(test, session, commonTerminal())
	readUntil(test, output, lastTab)
	recorded := kept.next(test)
	_ = session.Close()
	closed := nextRecord(test, records)
	named, _ := valueOf(closed, sessionKey)
	_, lasted := valueOf(closed, lastedKey)
	if named.String() == "" || named.String() != recorded.Session || !lasted || len(records) > 0 {
		test.Errorf("the log = %v, %d more lines; want one line, of the session %q, with how long it lasted", closed,
			len(records), recorded.Session)
	}
}

// A session that showed no TUI is a probe, the user name it tried cut as a client's text is.
func TestAProbesUserNameIsCut(test *testing.T) {
	cases := []struct {
		name string
		user string
		cut  string
	}{
		{name: "a name", user: "mira", cut: "mira"},
		{name: "a name too long", user: strings.Repeat("m", longestLoggedText+1), cut: strings.Repeat("m", longestLoggedText) + textCut},
		{
			name: "a name too long cut before a letter of two bytes", user: strings.Repeat("m", longestLoggedText-1) + "üü",
			cut: strings.Repeat("m", longestLoggedText-1) + textCut,
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			kept := quietProbes(test)
			settings := fixtureSettings(test)
			settings.Probes = kept
			server := newServer(test, slog.New(slog.DiscardHandler), settings, false)
			synctest.Test(test, func(test *testing.T) {
				clientEnd, _ := connected(server, portOf(cappedClient, 0))
				_, session := sessionOver(test, clientEnd, memoryAddress, testCase.user)
				_ = session.Run("")
				synctest.Wait()
			})
			want := []notedProbe{{kind: tuiUnshown, address: addressOf(portOf(cappedClient, 0)), user: testCase.cut}}
			if noted := notedIn(kept); !slices.Equal(noted, want) {
				test.Errorf("a session with no terminal of the user %q noted %+v; want %+v", testCase.user, noted, want)
			}
		})
	}
}

// A host key that cannot be read or made, as one under a file where a folder is wanted, refuses the server.
func TestAnUnwritableHostKeyRefusesTheServer(test *testing.T) {
	settings := fixtureSettings(test)
	notFolder := filepath.Join(test.TempDir(), "file")
	if err := os.WriteFile(notFolder, nil, 0o600); err != nil {
		test.Fatalf("write %q: %v", notFolder, err)
	}
	settings.HostKeyPath = filepath.Join(notFolder, "host_key")
	store := release.NewStore(release.Folders{Content: fixtures.ContentFolder(test), Build: fixtures.BuildFolder(test), Drawn: fixtures.DrawnFolder(test)}, false)
	if server, err := New(store, slog.New(slog.DiscardHandler), settings); !errors.Is(err, syscall.ENOTDIR) {
		test.Errorf("New with a host key path under a file = %v, %v; want the fault %v", server, err, syscall.ENOTDIR)
	}
}

// A client may open no channel but a session: port forwarding and X11, whose channels would reach what the server
// can reach, are refused as of an unknown type (SEC-2).
func TestAChannelOfAnyTypeButASessionIsRefused(test *testing.T) {
	address := serving(test, slog.New(slog.DiscardHandler))
	for _, channelType := range []string{"direct-tcpip", "forwarded-tcpip", "x11", "tun@openssh.com"} {
		test.Run(channelType, func(test *testing.T) {
			client := clientOver(test, dialed(test, address), address, "reader")
			test.Cleanup(func() { _ = client.Close() })
			var refusal *gossh.OpenChannelError
			if _, _, err := client.OpenChannel(channelType, nil); !errors.As(err, &refusal) || refusal.Reason != gossh.UnknownChannelType {
				test.Errorf("a channel of the type %q = %v, want it refused as of an unknown type", channelType, err)
			}
		})
	}
}

// The panic message of the test screens, and the name of the session they are drawn for.
const (
	breakage      = "the model broke"
	readerSession = "SESSIONOFAREADER"
)

// A panic of a session's TUI reaches the server's log, with which session it was, what it panicked with and the
// function it panicked in, wherever the model panics: as it starts, as it takes a message, or as it draws a frame
// after one. The panic goes on up to Bubble Tea, which ends the program with it.
func TestAPanicOfASessionsScreenIsLogged(test *testing.T) {
	cases := []struct {
		name   string
		model  tea.Model
		source string
	}{
		{name: "as it starts", model: brokenInit{}, source: "brokenInit.Init"},
		{name: "as it takes a message", model: brokenUpdate{}, source: "brokenUpdate.Update"},
		{name: "drawing a frame after a message", model: calmModel{}, source: "brokenView.View"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			records := make(chan slog.Record, logLines)
			logger := slog.New(fixtures.RecordedLog{Records: records})
			screen := watchedModel{logger: logger, model: testCase.model, session: readerSession}
			running, stop := context.WithTimeout(test.Context(), testDeadline)
			defer stop()
			program := tea.NewProgram(screen, tea.WithContext(running), tea.WithInput(nil), tea.WithOutput(io.Discard),
				tea.WithoutSignalHandler(), tea.WithWindowSize(terminalWidth, terminalHeight))
			if _, err := program.Run(); !errors.Is(err, tea.ErrProgramPanic) {
				test.Errorf("Run of a screen that panics %s = %v, want %v", testCase.name, err, tea.ErrProgramPanic)
			}
			record := nextRecord(test, records)
			session, _ := valueOf(record, sessionKey)
			panicked, _ := valueOf(record, panicKey)
			stack, _ := valueOf(record, stackKey)
			if session.String() != readerSession || panicked.String() != breakage ||
				!strings.Contains(stack.String(), testCase.source) {
				test.Errorf("the log = %v, want the panic %q of the session %s, and %s in its stack", record, breakage,
					readerSession, testCase.source)
			}
		})
	}
}

// brokenInit panics in Init.
type brokenInit struct{}

func (brokenInit) Init() tea.Cmd { panic(breakage) }

func (brokenInit) Update(tea.Msg) (tea.Model, tea.Cmd) { return brokenInit{}, nil }

func (brokenInit) View() tea.View { return tea.NewView("") }

// brokenUpdate panics on the first message.
type brokenUpdate struct{}

func (brokenUpdate) Init() tea.Cmd { return nil }

func (brokenUpdate) Update(tea.Msg) (tea.Model, tea.Cmd) { panic(breakage) }

func (brokenUpdate) View() tea.View { return tea.NewView("") }

// calmModel draws its first frame, then becomes a model that panics drawing the next once it takes a message.
type calmModel struct{}

func (calmModel) Init() tea.Cmd { return nil }

func (calmModel) Update(tea.Msg) (tea.Model, tea.Cmd) { return brokenView{}, nil }

func (calmModel) View() tea.View { return tea.NewView("") }

// brokenView panics in View.
type brokenView struct{}

func (brokenView) Init() tea.Cmd { return nil }

func (brokenView) Update(tea.Msg) (tea.Model, tea.Cmd) { return brokenView{}, nil }

func (brokenView) View() tea.View { panic(breakage) }

// serving starts a server of the fixture that reads no drafts and returns its address; it runs until the test ends.
func serving(test *testing.T, logger *slog.Logger) string {
	return listening(test, newServer(test, logger, fixtureSettings(test), false))
}

// listening serves the server until the test ends and returns its address.
func listening(test *testing.T, server *Server) string {
	listener, err := (&net.ListenConfig{}).Listen(test.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		test.Fatalf("listen: %v", err)
	}
	go func() { _ = server.Serve(listener) }()
	test.Cleanup(func() { _ = server.Shutdown(context.Background()) })
	return listener.Addr().String()
}

// fixtureSettings are the settings of a fixture server, with timeouts too long to end a test's session and room for
// more sessions than a test opens.
func fixtureSettings(test *testing.T) Settings {
	return Settings{
		HostKeyPath: filepath.Join(test.TempDir(), "host_key"), OpeningTimeout: openingTimeout, IdleTimeout: longTimeout,
		MaxTimeout: longTimeout, SessionCap: sessionsAtOnce, Recorder: newSessionEvents(), Visitors: testVisitors(test),
		Probes: quietProbes(test),
	}
}

// newServer returns a fixture server that is not yet serving; its sessions read drafts if drafts is set. Its store
// opens before any test's bubble: the load prepares the posts' code with chroma (compose.Prepare), whose regexps start
// a clock goroutine (regexp2's fastclock) that no bubble outlives.
func newServer(test *testing.T, logger *slog.Logger, settings Settings, drafts bool) *Server {
	folders := release.Folders{Content: fixtures.ContentFolder(test), Build: fixtures.BuildFolder(test), Drawn: fixtures.DrawnFolder(test)}
	store := release.NewStore(folders, drafts)
	server, err := New(store, logger, settings)
	if err != nil {
		test.Fatalf("New = %v, want a server", err)
	}
	if err := store.Open(); err != nil {
		test.Fatalf("Open(fixtures) = %v, want no error", err)
	}
	return server
}

// terminalSize is the size a client says its terminal has.
type terminalSize struct {
	width  int
	height int
}

// openTerminal requests a terminal of the size and returns what the server writes and where the reader types.
func openTerminal(test *testing.T, session *gossh.Session, size terminalSize) (io.Reader, io.Writer) {
	if err := session.RequestPty("xterm-256color", size.height, size.width, gossh.TerminalModes{}); err != nil {
		test.Fatalf("RequestPty(%+v) = %v, want a terminal", size, err)
	}
	output, err := session.StdoutPipe()
	if err != nil {
		test.Fatalf("StdoutPipe = %v", err)
	}
	input, err := session.StdinPipe()
	if err != nil {
		test.Fatalf("StdinPipe = %v", err)
	}
	if err := session.Shell(); err != nil {
		test.Fatalf("Shell = %v, want the TUI", err)
	}
	return output, input
}

// clientSession returns a session of the named user, who offers no key or password, as anyone may.
func clientSession(test *testing.T, address, user string) *gossh.Session {
	_, session := sessionOver(test, dialed(test, address), address, user)
	return session
}

// dialed connects to the address; the client gives up before go test would.
func dialed(test *testing.T, address string) net.Conn {
	connection, err := (&net.Dialer{}).DialContext(test.Context(), "tcp", address)
	if err != nil {
		test.Fatalf("Dial = %v, want a connection", err)
	}
	if err := connection.SetDeadline(time.Now().Add(testDeadline)); err != nil {
		test.Fatalf("SetDeadline = %v", err)
	}
	return connection
}

// sessionOver returns a client over the connection, for the named user with no key or password, and a session of it;
// both close when the test ends.
func sessionOver(test *testing.T, connection net.Conn, address, user string) (*gossh.Client, *gossh.Session) {
	client := clientOver(test, connection, address, user)
	session, err := client.NewSession()
	if err != nil {
		test.Fatalf("NewSession = %v, want a session", err)
	}
	test.Cleanup(func() { closeClient(client, session) })
	return client, session
}

// clientOver returns a client over the connection, handshake done, for the named user with no key or password.
func clientOver(test *testing.T, connection net.Conn, address, user string) *gossh.Client {
	config := &gossh.ClientConfig{User: user, Auth: nil, HostKeyCallback: gossh.InsecureIgnoreHostKey()} //nolint:gosec // a test's own server
	clientConnection, channels, requests, err := gossh.NewClientConn(connection, address, config)
	if err != nil {
		test.Fatalf("NewClientConn = %v, want an SSH connection", err)
	}
	return gossh.NewClient(clientConnection, channels, requests)
}

// closeClient closes a session and its client, ignoring faults, as the test is ending.
func closeClient(client *gossh.Client, session *gossh.Session) {
	_ = session.Close()
	_ = client.Close()
}

// readUntil reads what the server writes, colours stripped, until it holds the text, and returns what it read.
func readUntil(test *testing.T, reader io.Reader, text string) string {
	var read strings.Builder
	chunk := make([]byte, 4096)
	for !strings.Contains(ansi.Strip(read.String()), text) {
		count, err := reader.Read(chunk)
		read.Write(chunk[:count])
		if err != nil {
			test.Fatalf("read = %v after %q, want %q", err, ansi.Strip(read.String()), text)
		}
	}
	return ansi.Strip(read.String())
}

// nextRecord returns the next record the server logs; the test fails if it logs nothing for too long.
func nextRecord(test *testing.T, records <-chan slog.Record) slog.Record {
	select {
	case record := <-records:
		return record
	case <-time.After(logWait):
		test.Fatalf("the server logged nothing for %s", logWait)
		return slog.Record{}
	}
}

// valueOf returns the value under a key in the record, resolved as a handler resolves it, and whether there is one.
func valueOf(record slog.Record, key string) (slog.Value, bool) {
	search := attributeSearch{key: key, found: slog.Value{}, held: false}
	record.Attrs(search.look)
	return search.found, search.held
}

// attributeSearch looks for a key among a record's attributes.
type attributeSearch struct {
	key   string
	found slog.Value
	held  bool
}

// look records the attribute if it has the key; it returns false once found, to stop the walk.
func (search *attributeSearch) look(attribute slog.Attr) bool {
	if attribute.Key == search.key {
		search.found, search.held = attribute.Value.Resolve(), true
	}
	return !search.held
}

// leavingTheHandshake is a client that sends its version, then leaves before the handshake is done.
func leavingTheHandshake(test *testing.T, connection net.Conn) {
	if _, err := io.WriteString(connection, clientVersion); err != nil {
		test.Fatalf("send the client's version = %v, want it sent", err)
	}
	if err := connection.Close(); err != nil {
		test.Fatalf("Close of the client's end = %v, want it closed", err)
	}
}
