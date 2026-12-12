package alert_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vrppaul/paranin/internal/alert"
)

// The alerts the tests tell, a problem's summary as it changes, and the faults it comes with
const (
	someKey        = "disk-full:backups"
	someSummary    = "The backups' disk is full."
	changedSummary = "The backups' disk is full and refuses writes."
	someAction     = "Free the backups' disk."
	someFault      = "write /backups/day: no space left on device"
	laterFault     = "write /backups/night: no space left on device"
)

// The contract's longest gap between two firing lines of a problem that lasts
const contractsLongestGap = 30 * time.Minute

// toldLine is a line of the log as the platform reads it: an alert line by the contract's fields, or a count of the
// events written.
type toldLine struct {
	Event   string `json:"event"`
	ID      string `json:"id"`
	Key     string `json:"alert"`
	State   string `json:"state"`
	Summary string `json:"summary"`
	Action  string `json:"action"`
	Error   string `json:"error"`
	Emitted int64  `json:"emitted"`
}

// linesOf are the lines the log holds so far, read from its JSON as the platform reads them, and the log emptied.
func linesOf(test *testing.T, written *bytes.Buffer) []toldLine {
	test.Helper()
	decoder := json.NewDecoder(written)
	lines := []toldLine{}
	for {
		var line toldLine
		err := decoder.Decode(&line)
		if errors.Is(err, io.EOF) {
			return lines
		}
		if err != nil {
			test.Fatalf("decode a line of the log: %v", err)
		}
		lines = append(lines, line)
	}
}

// withoutIDs are lines with their ids left out, which a test compares with lines it wrote.
func withoutIDs(lines []toldLine) []toldLine {
	blanked := slices.Clone(lines)
	for place := range blanked {
		blanked[place].ID = ""
	}
	return blanked
}

// alertLine is an alert line of the test's key, as a test expects it, its id left out.
func alertLine(state, summary, action, fault string) toldLine {
	return toldLine{
		Event: "alert", ID: "", Key: someKey, State: state, Summary: summary, Action: action, Error: fault, Emitted: 0,
	}
}

// countLine is the count of one event written, which follows each alert line.
func countLine() toldLine {
	return toldLine{Event: "", ID: "", Key: "", State: "", Summary: "", Action: "", Error: "", Emitted: 1}
}

// teller is a teller whose lines a test reads from the buffer, as JSON as the platform reads them.
func teller() (*alert.Lines, *bytes.Buffer) {
	written := &bytes.Buffer{}
	return alert.NewLines(slog.New(slog.NewJSONHandler(written, nil))), written
}

// A happening told once is one line of the contract's fields, the event, an id, the key, the state, the summary, the
// action and the fault, then a count of one event written, so the platform sees the line lost on its way.
func TestAHappeningIsOneLineOfTheContractsFieldsAndItsCount(test *testing.T) {
	lines, written := teller()
	lines.Once(context.Background(), alert.Alert{Key: someKey, Summary: someSummary, Action: someAction, Fault: errors.New(someFault)})
	got := linesOf(test, written)
	want := []toldLine{alertLine("once", someSummary, someAction, someFault), countLine()}
	if !slices.Equal(withoutIDs(got), want) || got[0].ID == "" {
		test.Errorf("a happening told wrote %+v, want %+v with an id", got, want)
	}
}

// Two lines told have ids of their own.
func TestEachAlertLineHasAnIDOfItsOwn(test *testing.T) {
	lines, written := teller()
	lines.Once(context.Background(), alert.Alert{Key: someKey, Summary: someSummary, Action: "", Fault: nil})
	lines.Once(context.Background(), alert.Alert{Key: someKey, Summary: someSummary, Action: "", Fault: nil})
	got := linesOf(test, written)
	want := []toldLine{alertLine("once", someSummary, "", ""), countLine(), alertLine("once", someSummary, "", ""), countLine()}
	if !slices.Equal(withoutIDs(got), want) || got[0].ID == got[2].ID {
		test.Errorf("two happenings told wrote %+v, want %+v of different ids", got, want)
	}
}

// A problem fired again with the same summary writes nothing new, whatever its fault, and one whose summary changed is
// told again.
func TestAProblemFiredAgainIsToldOnlyWhereItsSummaryChanged(test *testing.T) {
	lines, written := teller()
	lines.Fire(context.Background(), alert.Alert{Key: someKey, Summary: someSummary, Action: someAction, Fault: errors.New(someFault)})
	lines.Fire(context.Background(), alert.Alert{Key: someKey, Summary: someSummary, Action: someAction, Fault: errors.New(laterFault)})
	lines.Fire(context.Background(), alert.Alert{Key: someKey, Summary: changedSummary, Action: someAction, Fault: errors.New(laterFault)})
	want := []toldLine{
		alertLine("firing", someSummary, someAction, someFault), countLine(),
		alertLine("firing", changedSummary, someAction, laterFault), countLine(),
	}
	if got := withoutIDs(linesOf(test, written)); !slices.Equal(got, want) {
		test.Errorf("the problem fired thrice wrote %+v, want %+v", got, want)
	}
}

// An open problem is told again while it lasts, within the contract's thirty minutes, with the fault it was last fired
// with, and once resolved it is told resolved, with its summary and no fault, and no more.
func TestAnOpenProblemIsToldAgainUntilResolved(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		lines, written := teller()
		ctx, stop := context.WithCancel(context.Background())
		defer stop()
		go lines.Run(ctx)
		lines.Fire(ctx, alert.Alert{Key: someKey, Summary: someSummary, Action: someAction, Fault: errors.New(someFault)})
		lines.Fire(ctx, alert.Alert{Key: someKey, Summary: someSummary, Action: someAction, Fault: errors.New(laterFault)})
		time.Sleep(contractsLongestGap)
		synctest.Wait()
		whileOpen := withoutIDs(linesOf(test, written))
		lines.Resolve(ctx, someKey)
		time.Sleep(2 * contractsLongestGap)
		synctest.Wait()
		afterResolved := withoutIDs(linesOf(test, written))
		want := []toldLine{
			alertLine("firing", someSummary, someAction, someFault), countLine(),
			alertLine("firing", someSummary, someAction, laterFault), countLine(),
		}
		if !slices.Equal(whileOpen, want) {
			test.Errorf("over %v the open problem wrote %+v, want %+v", contractsLongestGap, whileOpen, want)
		}
		if want := []toldLine{alertLine("resolved", someSummary, someAction, ""), countLine()}; !slices.Equal(afterResolved, want) {
			test.Errorf("once resolved the problem wrote %+v, want %+v", afterResolved, want)
		}
	})
}

// A key that is not open is resolved with no line.
func TestResolvingAKeyNotOpenWritesNothing(test *testing.T) {
	lines, written := teller()
	lines.Resolve(context.Background(), someKey)
	if got := linesOf(test, written); len(got) != 0 {
		test.Errorf("resolving a key not open wrote %+v, want nothing", got)
	}
}
