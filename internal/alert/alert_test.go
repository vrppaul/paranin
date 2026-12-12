package alert_test

import (
	"context"
	"log/slog"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vrppaul/paranin/internal/alert"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// The alerts the tests tell, a problem's summary as it changes, and how many lines a test's log holds at most
const (
	someKey        = "disk-full:backups"
	someSummary    = "The backups' disk is full."
	changedSummary = "The backups' disk is full and refuses writes."
	someAction     = "Free the backups' disk."
	recordsRoom    = 64
)

// The contract's longest gap between two firing lines of a problem that lasts
const contractsLongestGap = 30 * time.Minute

// toldLine is a line of the log as a test reads it: an alert line by the contract's fields, or a count of the events
// written.
type toldLine struct {
	event   string
	id      string
	key     string
	state   string
	summary string
	action  string
	emitted int64
}

// lineOf is a log record read by the contract's fields and the count.
func lineOf(record slog.Record) toldLine {
	told := toldLine{event: "", id: "", key: "", state: "", summary: "", action: "", emitted: 0}
	record.Attrs(func(attribute slog.Attr) bool { return readInto(&told, attribute) })
	return told
}

// readInto sets the field of a line an attribute names.
func readInto(told *toldLine, attribute slog.Attr) bool {
	texts := map[string]*string{
		"event": &told.event, "id": &told.id, "alert": &told.key, "state": &told.state, "summary": &told.summary,
		"action": &told.action,
	}
	if field, isText := texts[attribute.Key]; isText {
		*field = attribute.Value.String()
	}
	if attribute.Key == "emitted" {
		told.emitted = attribute.Value.Int64()
	}
	return true
}

// linesOf are the lines a log holds so far.
func linesOf(records <-chan slog.Record) []toldLine {
	lines := []toldLine{}
	for range len(records) {
		lines = append(lines, lineOf(<-records))
	}
	return lines
}

// withoutIDs are lines with their ids left out, which a test compares with lines it wrote.
func withoutIDs(lines []toldLine) []toldLine {
	blanked := slices.Clone(lines)
	for place := range blanked {
		blanked[place].id = ""
	}
	return blanked
}

// alertLine is an alert line of the test's key, as a test expects it, its id left out.
func alertLine(state, summary, action string) toldLine {
	return toldLine{event: "alert", id: "", key: someKey, state: state, summary: summary, action: action, emitted: 0}
}

// countLine is the count of one event written, which follows each alert line.
func countLine() toldLine {
	return toldLine{event: "", id: "", key: "", state: "", summary: "", action: "", emitted: 1}
}

// teller is a teller whose lines a test reads from the channel.
func teller() (*alert.Lines, chan slog.Record) {
	records := make(chan slog.Record, recordsRoom)
	return alert.NewLines(slog.New(fixtures.RecordedLog{Records: records})), records
}

// A happening told once is one line of the contract's fields, the event, an id, the key, the state, the summary and
// the action, then a count of one event written, so the platform sees the line lost on its way.
func TestAHappeningIsOneLineOfTheContractsFieldsAndItsCount(test *testing.T) {
	lines, records := teller()
	lines.Once(context.Background(), alert.Alert{Key: someKey, Summary: someSummary, Action: someAction})
	got := linesOf(records)
	want := []toldLine{alertLine("once", someSummary, someAction), countLine()}
	if !slices.Equal(withoutIDs(got), want) || got[0].id == "" {
		test.Errorf("a happening told wrote %+v, want %+v with an id", got, want)
	}
}

// Two lines told have ids of their own.
func TestEachAlertLineHasAnIDOfItsOwn(test *testing.T) {
	lines, records := teller()
	lines.Once(context.Background(), alert.Alert{Key: someKey, Summary: someSummary, Action: ""})
	lines.Once(context.Background(), alert.Alert{Key: someKey, Summary: someSummary, Action: ""})
	got := linesOf(records)
	want := []toldLine{alertLine("once", someSummary, ""), countLine(), alertLine("once", someSummary, ""), countLine()}
	if !slices.Equal(withoutIDs(got), want) || got[0].id == got[2].id {
		test.Errorf("two happenings told wrote %+v, want %+v of different ids", got, want)
	}
}

// A problem fired again with the same summary writes nothing new, and one whose summary changed is told again.
func TestAProblemFiredAgainIsToldOnlyWhereItsSummaryChanged(test *testing.T) {
	lines, records := teller()
	lines.Fire(context.Background(), alert.Alert{Key: someKey, Summary: someSummary, Action: someAction})
	lines.Fire(context.Background(), alert.Alert{Key: someKey, Summary: someSummary, Action: someAction})
	lines.Fire(context.Background(), alert.Alert{Key: someKey, Summary: changedSummary, Action: someAction})
	want := []toldLine{
		alertLine("firing", someSummary, someAction), countLine(), alertLine("firing", changedSummary, someAction), countLine(),
	}
	if got := withoutIDs(linesOf(records)); !slices.Equal(got, want) {
		test.Errorf("the problem fired thrice wrote %+v, want %+v", got, want)
	}
}

// An open problem is told again while it lasts, within the contract's thirty minutes, and once resolved it is told
// resolved, with its summary, and no more.
func TestAnOpenProblemIsToldAgainUntilResolved(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		lines, records := teller()
		ctx, stop := context.WithCancel(context.Background())
		defer stop()
		go lines.Run(ctx)
		lines.Fire(ctx, alert.Alert{Key: someKey, Summary: someSummary, Action: someAction})
		time.Sleep(contractsLongestGap)
		synctest.Wait()
		whileOpen := withoutIDs(linesOf(records))
		lines.Resolve(ctx, someKey)
		time.Sleep(2 * contractsLongestGap)
		synctest.Wait()
		afterResolved := withoutIDs(linesOf(records))
		firing := alertLine("firing", someSummary, someAction)
		if want := []toldLine{firing, countLine(), firing, countLine()}; !slices.Equal(whileOpen, want) {
			test.Errorf("over %v the open problem wrote %+v, want %+v", contractsLongestGap, whileOpen, want)
		}
		if want := []toldLine{alertLine("resolved", someSummary, someAction), countLine()}; !slices.Equal(afterResolved, want) {
			test.Errorf("once resolved the problem wrote %+v, want %+v", afterResolved, want)
		}
	})
}

// A key that is not open is resolved with no line.
func TestResolvingAKeyNotOpenWritesNothing(test *testing.T) {
	lines, records := teller()
	lines.Resolve(context.Background(), someKey)
	if got := linesOf(records); len(got) != 0 {
		test.Errorf("resolving a key not open wrote %+v, want nothing", got)
	}
}
