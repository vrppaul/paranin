package ssh

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/events"
	"github.com/vrppaul/paranin/internal/visitors"
)

// The name a test's reader connects by, which reaches no page of the blog, so the session opens on the résumé; and more
// events than a test's session records
const (
	readerName    = "mira-the-reader"
	eventsAtMost  = 64
	secondTabPage = "/experience"
)

// sessionEvents hands on every event a server records, in order, dropping none while a test reads them and any past
// its room where none does, so a session never waits on a test; it says of every letter that it came too soon, or of
// none.
type sessionEvents struct {
	recorded       chan events.Event
	lettersTooSoon bool
}

// newSessionEvents holds no event yet, and says of no letter that it came too soon.
func newSessionEvents() sessionEvents {
	return sessionEvents{recorded: make(chan events.Event, eventsAtMost), lettersTooSoon: false}
}

func (kept sessionEvents) LetterTooSoon(context.Context, events.Event, events.Writing) bool {
	return kept.lettersTooSoon
}

func (kept sessionEvents) Record(event events.Event) {
	select {
	case kept.recorded <- event:
	default:
	}
}

// next is the next event recorded, the test failing where none comes in time.
func (kept sessionEvents) next(test *testing.T) events.Event {
	select {
	case event := <-kept.recorded:
		return event
	case <-time.After(logWait):
		test.Fatalf("no event was recorded for %s", logWait)
		return events.Event{}
	}
}

// testVisitors are the visitors of an empty folder, of no IP data, logging nowhere.
func testVisitors(test *testing.T) *visitors.Visitors {
	test.Helper()
	made, err := visitors.New(visitors.Folders{IPData: test.TempDir(), Salt: ""}, slog.New(slog.DiscardHandler))
	if err != nil {
		test.Fatalf("make the visitors: %v", err)
	}
	return made
}

// eventsOfASession are the events of a session of a reader, who may first set variables, then goes to the second tab
// by its digit and leaves: the session's opening and its first page, the second tab, and its close.
func eventsOfASession(test *testing.T, variables ...variable) []events.Event {
	kept := newSessionEvents()
	settings := fixtureSettings(test)
	settings.Recorder = kept
	address := listening(test, newServer(test, slog.New(slog.DiscardHandler), settings, false))
	session := clientSession(test, address, readerName)
	for _, set := range variables {
		if err := session.Setenv(set.Name, set.Value); err != nil {
			test.Fatalf("Setenv(%q) = %v, want it taken", set.Name, err)
		}
	}
	output, input := openTerminal(test, session, commonTerminal())
	readUntil(test, output, lastTab)
	go func() { _, _ = io.Copy(io.Discard, output) }()
	opened := []events.Event{kept.next(test), kept.next(test)}
	if _, err := io.WriteString(input, "2"); err != nil {
		test.Fatalf("press 2 = %v, want the session open", err)
	}
	second := kept.next(test)
	_ = session.Close()
	return append(opened, second, kept.next(test))
}

// namesOf are events as a test reads them: their details' types, each with the page it was on and the page's kind.
func namesOf(kept []events.Event) []string {
	names := []string{}
	for _, event := range kept {
		names = append(names, fmt.Sprintf("%T %s %s", event.Detail, event.Page, event.PageKind))
	}
	return names
}

// A session is recorded as it opens on its first page, each page it shows, and as it closes, with how many it showed,
// every event named by the session and on the kind of page it shows, the résumé's tabs here.
func TestASessionIsRecordedOpeningShowingAndClosing(test *testing.T) {
	kept := eventsOfASession(test)
	const resume = " " + string(document.PageResume)
	want := []string{
		"events.SessionOpen /" + resume, "events.PageView /" + resume, "events.PageView " + secondTabPage + resume,
		"events.SessionClose " + secondTabPage + resume,
	}
	if got := namesOf(kept); !slices.Equal(got, want) {
		test.Fatalf("a session going to its second tab recorded %q; want %q", got, want)
	}
	if closed, _ := kept[len(kept)-1].Detail.(events.SessionClose); closed.Pages != 2 {
		test.Errorf("the session's close is %+v; want two pages shown", closed)
	}
	sessions := []string{kept[0].Session, kept[1].Session, kept[2].Session, kept[3].Session}
	if sessions[0] == "" || len(slices.Compact(slices.Clone(sessions))) != 1 {
		test.Errorf("the session's events are named by the sessions %q; want one name, four times", sessions)
	}
}

// No line of a session's record holds the address the reader came from or the name they connected by; a reader whose
// client sets DO_NOT_TRACK=1 is recorded unnamed.
func TestASessionsRecordHoldsNoAddressNorName(test *testing.T) {
	cases := []struct {
		name      string
		variables []variable
		named     bool
	}{
		{name: "a reader counted", variables: nil, named: true},
		{name: "a reader who asks not to be", variables: []variable{{Name: doNotTrackVariable, Value: "1"}}, named: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			kept := eventsOfASession(test, testCase.variables...)
			var written bytes.Buffer
			if err := events.NewLines(&written).Write(kept); err != nil {
				test.Fatalf("write the events: %v", err)
			}
			lines := written.String()
			named := kept[0].Visitor.ID != ""
			if strings.Contains(lines, loopbackClient) || strings.Contains(lines, readerName) || named != testCase.named {
				test.Errorf("the record, its visitor named %t where %t is wanted, holds:\n%s", named, testCase.named, lines)
			}
		})
	}
}
