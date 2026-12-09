package events

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// writtenLine is a line the sink wrote, as a collector reads it, by the keys a test reads.
type writtenLine struct {
	Kind       string          `json:"kind"`
	Time       time.Time       `json:"time"`
	Event      string          `json:"event"`
	Schema     int             `json:"schema"`
	ID         string          `json:"id"`
	Face       Face            `json:"face"`
	Page       string          `json:"page"`
	PageKind   PageKind        `json:"page_kind"`
	OwnAddress bool            `json:"own_address"`
	Step       *bool           `json:"step"`
	Visitor    string          `json:"visitor"`
	Country    string          `json:"country"`
	Network    NetworkKind     `json:"network_kind"`
	Visit      string          `json:"visit"`
	Session    string          `json:"session"`
	Detail     json.RawMessage `json:"detail"`
}

// linesOf are the lines a sink wrote into a buffer so far, each read as a collector reads it.
func linesOf(test *testing.T, written *bytes.Buffer) []writtenLine {
	test.Helper()
	read := []writtenLine{}
	decoder := json.NewDecoder(bytes.NewReader(written.Bytes()))
	for decoder.More() {
		var next writtenLine
		if err := decoder.Decode(&next); err != nil {
			test.Fatalf("a line the sink wrote is no JSON: %v", err)
		}
		read = append(read, next)
	}
	return read
}

// countingLog keeps what a recorder logs, to read its counts back.
type countingLog struct {
	mutex   sync.Mutex
	records []slog.Record
}

func (log *countingLog) Enabled(context.Context, slog.Level) bool { return true }

func (log *countingLog) Handle(_ context.Context, record slog.Record) error {
	log.mutex.Lock()
	defer log.mutex.Unlock()
	log.records = append(log.records, record.Clone())
	return nil
}

func (log *countingLog) WithAttrs([]slog.Attr) slog.Handler { return log }

func (log *countingLog) WithGroup(string) slog.Handler { return log }

// counts are the counts of every heartbeat the log holds, in order.
func (log *countingLog) counts() []heartbeatCounts {
	log.mutex.Lock()
	defer log.mutex.Unlock()
	beats := []heartbeatCounts{}
	for _, record := range log.records {
		counted := heartbeatCounts{emitted: 0, dropped: 0, crowdedOut: 0}
		record.Attrs(counted.read)
		beats = append(beats, counted)
	}
	return beats
}

// heartbeatCounts are what a heartbeat counted.
type heartbeatCounts struct {
	emitted    int64
	dropped    int64
	crowdedOut int64
}

// read takes a heartbeat's attribute into the counts, where it is a count, and goes on to the next.
func (counted *heartbeatCounts) read(attribute slog.Attr) bool {
	switch attribute.Key {
	case emittedKey:
		counted.emitted = attribute.Value.Int64()
	case droppedKey:
		counted.dropped = attribute.Value.Int64()
	case crowdedOutKey:
		counted.crowdedOut = attribute.Value.Int64()
	}
	return true
}

// refusingSink refuses every batch.
type refusingSink struct{}

func (refusingSink) Write([]Event) error { return errors.New("the journal is gone") }

// The kind of page a test's page read is on, and the address of the crawler's rules, as a host hands them in
const (
	readKind     PageKind = "post"
	crawlerRules          = "/robots.txt"
)

// A page read on the web, as a test hands it in.
func pageRead(page string) Event {
	return Event{
		Face: FaceWeb, Format: FormatHTML, Page: page, PageKind: readKind, OwnAddress: true, Language: "",
		Visitor:  Visitor{ID: "a1b2", Place: Place{Country: "CZ", City: "Prague"}, Network: Network{Number: 0, Organization: "", Kind: NetworkHosting}, Agent: Agent{Kind: AgentBrowser, Name: "", Verification: Unchecked}},
		Referrer: Referrer{Host: "", Page: ""}, Campaign: Campaign{Source: "", Medium: "", Name: ""}, Detail: PageView{Prefetch: false},
	}
}

// Each event is a line of its own, marked as an event and named by its detail's type, its values under flat keys.
func TestEachEventIsALineOfFlatKeys(test *testing.T) {
	var written bytes.Buffer
	first, second := pageRead("/blog"), pageRead("/experience")
	second.Detail = Request{Status: 200, Answer: AnswerFile, Prefetch: false}
	if err := NewLines(&written).Write([]Event{first, second}); err != nil {
		test.Fatalf("write two events: %v", err)
	}
	lines := linesOf(test, &written)
	if len(lines) != 2 {
		test.Fatalf("two events wrote %d lines; want 2", len(lines))
	}
	cases := []struct {
		name  string
		line  writtenLine
		event string
		page  string
	}{
		{name: "a page read", line: lines[0], event: pageViewName, page: "/blog"},
		{name: "a request", line: lines[1], event: requestName, page: "/experience"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			got := testCase.line
			if got.Kind != eventKind || got.Event != testCase.event || got.Page != testCase.page || got.PageKind != readKind || !got.OwnAddress || got.Visitor != "a1b2" || got.Country != "CZ" || got.Network != NetworkHosting {
				test.Errorf("the line reads %+v; want an event %q of the page %q, a %q at its own address, by the visitor a1b2 from CZ, through a hosting provider's network", got, testCase.event, testCase.page, readKind)
			}
		})
	}
}

// Each line says whether its event is a step of its visit, false as plainly as true, so a line that says neither was
// written before the record said it: a page read or a file sent whole is a step, and nothing else is.
func TestEachLineSaysWhetherItsEventIsAStep(test *testing.T) {
	cases := []struct {
		name   string
		detail Detail
		step   bool
	}{
		{name: "a page read", detail: PageView{Prefetch: false, Took: 0}, step: true},
		{name: "a page fetched ahead", detail: PageView{Prefetch: true, Took: 0}, step: false},
		{name: "a file sent", detail: Request{Status: statusSent, Answer: AnswerFile, Prefetch: false, Took: 0}, step: true},
		{name: "a file the cache holds", detail: Request{Status: statusNotModified, Answer: AnswerFile, Prefetch: false, Took: 0}, step: false},
		{name: "a 404", detail: Request{Status: statusMissing, Answer: AnswerMissing, Prefetch: false, Took: 0}, step: false},
		{name: "a session's opening", detail: SessionOpen{Columns: 80, Rows: 24}, step: false},
		{name: "a letter", detail: LetterSent{}, step: false},
		{name: "a letter withheld", detail: LetterWithheld{Reason: WithheldTrap}, step: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			var written bytes.Buffer
			event := pageRead("/")
			event.Detail = testCase.detail
			readers := newVisits("")
			recorded := readers.take(event, nil)
			if err := NewLines(&written).Write(recorded[:1]); err != nil {
				test.Fatalf("write an event: %v", err)
			}
			if step := linesOf(test, &written)[0].Step; step == nil || *step != testCase.step {
				test.Errorf("the line of %+v says it is a step: %v; want it to say %t", testCase.detail, step, testCase.step)
			}
		})
	}
}

// writtenTook is the answer time a line's detail holds, nil where it holds none.
type writtenTook struct {
	Took *int64 `json:"took_us"`
}

// An answer's time is written in whole microseconds; a page shown over SSH, which answers no request, writes none
// rather than a zero that would read as instant.
func TestAnAnswersTimeIsWrittenInWholeMicroseconds(test *testing.T) {
	const (
		pageTook        = 1234567 * time.Nanosecond
		pageMicros      = 1234
		fileTook        = 2 * time.Millisecond
		fileMicros      = 2000
		unwrittenMicros = 0
	)
	cases := []struct {
		name    string
		detail  Detail
		written bool
		micros  int64
	}{
		{name: "a page answered", detail: PageView{Prefetch: false, Took: AnswerTime(pageTook)}, written: true, micros: pageMicros},
		{name: "a file answered", detail: Request{Status: 200, Answer: AnswerFile, Prefetch: false, Took: AnswerTime(fileTook)}, written: true, micros: fileMicros},
		{name: "a page shown over SSH", detail: PageView{Prefetch: false, Took: 0}, written: false, micros: unwrittenMicros},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			var written bytes.Buffer
			event := pageRead("/")
			event.Detail = testCase.detail
			if err := NewLines(&written).Write([]Event{event}); err != nil {
				test.Fatalf("write an event: %v", err)
			}
			var took writtenTook
			if err := json.Unmarshal(linesOf(test, &written)[0].Detail, &took); err != nil {
				test.Fatalf("the detail reads as no JSON: %v", err)
			}
			if (took.Took != nil) != testCase.written || took.Took != nil && *took.Took != testCase.micros {
				test.Errorf("the detail %+v is written with the answer time %v; want written: %t, %d µs", testCase.detail, took.Took, testCase.written, testCase.micros)
			}
		})
	}
}

// A value longer than a line holds is cut, so no probe's path makes a line as long as it likes.
func TestAValuePastItsBoundIsCut(test *testing.T) {
	var written bytes.Buffer
	long := "/" + strings.Repeat("é", longestValue)
	if err := NewLines(&written).Write([]Event{pageRead(long)}); err != nil {
		test.Fatalf("write an event: %v", err)
	}
	got := linesOf(test, &written)[0].Page
	if len(got) > longestValue || !strings.HasPrefix(long, got) {
		test.Errorf("a page of %d bytes is written as %d bytes; want at most %d, the page's start", len(long), len(got), longestValue)
	}
}

// The recorder hands the sink each event within a second of its record, at the moment it was recorded, each named
// apart.
func TestTheRecorderHandsEachEventOnWithinASecond(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		var written bytes.Buffer
		recorder := NewRecorder(NewLines(&written), slog.New(slog.DiscardHandler), crawlerRules)
		ctx, stop := context.WithCancel(test.Context())
		defer stop()
		go recorder.Run(ctx)
		recordedAt := time.Now().UTC()
		recorder.Record(pageRead("/"))
		recorder.Record(pageRead("/blog"))
		time.Sleep(batchInterval)
		synctest.Wait()
		lines := linesOf(test, &written)
		if len(lines) != 2 || lines[0].Page != "/" || lines[1].Page != "/blog" {
			test.Fatalf("a second after two records the sink holds %+v; want the two, in order", lines)
		}
		if !lines[0].Time.Equal(recordedAt) || lines[0].ID == "" || lines[0].ID == lines[1].ID {
			test.Errorf("the lines are stamped %v and named %q and %q; want %v, and two names apart", lines[0].Time, lines[0].ID, lines[1].ID, recordedAt)
		}
	})
}

// A record never waits: an event that finds the room full is dropped, and the next heartbeat counts it.
func TestARecordNeverWaitsAndCountsTheDropped(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		var written bytes.Buffer
		const overflow = 3
		log := &countingLog{mutex: sync.Mutex{}, records: nil}
		recorder := NewRecorder(NewLines(&written), slog.New(log), crawlerRules)
		for range pendingCapacity + overflow {
			recorder.Record(pageRead("/"))
		}
		ctx, stop := context.WithCancel(test.Context())
		defer stop()
		go recorder.Run(ctx)
		time.Sleep(heartbeatInterval)
		synctest.Wait()
		want := heartbeatCounts{emitted: pendingCapacity, dropped: overflow}
		if got := log.counts(); len(got) != 1 || got[0] != want {
			test.Errorf("the heartbeats count %+v; want one of %+v", got, want)
		}
	})
}

// A stop writes the events still waiting before the recorder returns, and the end of the one visit they make.
func TestAStopWritesTheEventsStillWaiting(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		var written bytes.Buffer
		recorder := NewRecorder(NewLines(&written), slog.New(slog.DiscardHandler), crawlerRules)
		const waiting = largestBatch + 1
		for range waiting {
			recorder.Record(pageRead("/"))
		}
		ctx, stop := context.WithCancel(test.Context())
		stop()
		recorder.Run(ctx)
		if got := len(linesOf(test, &written)); got != waiting+1 {
			test.Errorf("a stop wrote %d lines of the %d events waiting; want them and their visit's end", got, waiting)
		}
	})
}

// A batch the sink refuses is counted as dropped.
func TestABatchTheSinkRefusesIsCountedAsDropped(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		log := &countingLog{mutex: sync.Mutex{}, records: nil}
		recorder := NewRecorder(refusingSink{}, slog.New(log), crawlerRules)
		ctx, stop := context.WithCancel(test.Context())
		defer stop()
		go recorder.Run(ctx)
		recorder.Record(pageRead("/"))
		time.Sleep(heartbeatInterval)
		synctest.Wait()
		heartbeats := log.counts()
		// the log holds the sink's refusal, then the heartbeat
		want := heartbeatCounts{emitted: 0, dropped: 1}
		if len(heartbeats) == 0 || heartbeats[len(heartbeats)-1] != want {
			test.Errorf("the heartbeats count %+v; want the last of %+v", heartbeats, want)
		}
	})
}

// A search's count is said as a band, so it hints at nothing searched for.
func TestASearchesCountIsABand(test *testing.T) {
	cases := []struct {
		count int
		want  Found
	}{
		{count: 0, want: FoundNone},
		{count: 1, want: FoundOne},
		{count: 2, want: FoundFew},
		{count: mostFew, want: FoundFew},
		{count: mostFew + 1, want: FoundMany},
	}
	for _, testCase := range cases {
		test.Run(strconv.Itoa(testCase.count), func(test *testing.T) {
			if got := FoundOf(testCase.count); got != testCase.want {
				test.Errorf("FoundOf(%d) = %q; want %q", testCase.count, got, testCase.want)
			}
		})
	}
}

// blockingSink holds every batch it is handed until it is released.
type blockingSink struct {
	released chan struct{}
}

func (sink blockingSink) Write([]Event) error {
	<-sink.released
	return nil
}

// runUntilStopped runs a recorder until its context ends, then says it returned.
func runUntilStopped(ctx context.Context, recorder *Recorder, returned chan<- struct{}) {
	defer close(returned)
	recorder.Run(ctx)
}

// A sink that never returns stops neither the count of what is dropped nor the stop, which comes within StopGrace
// and counts every event it could not see written as dropped, those the stuck sink holds among them and the end of
// the visit the stop cut.
func TestAStuckSinkStopsNeitherTheCountNorTheStop(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		released := make(chan struct{})
		defer close(released)
		log := &countingLog{mutex: sync.Mutex{}, records: nil}
		recorder := NewRecorder(blockingSink{released: released}, slog.New(log), crawlerRules)
		ctx, stop := context.WithCancel(test.Context())
		returned := make(chan struct{})
		go runUntilStopped(ctx, recorder, returned)
		for range pendingCapacity * 2 {
			recorder.Record(pageRead("/"))
		}
		time.Sleep(heartbeatInterval)
		synctest.Wait()
		if counted := log.counts(); len(counted) != 1 || counted[0].emitted != 0 || counted[0].dropped == 0 {
			test.Fatalf("with the sink stuck the heartbeats count %+v; want one, of nothing emitted and some dropped", counted)
		}
		stop()
		time.Sleep(StopGrace)
		synctest.Wait()
		select {
		case <-returned:
		default:
			test.Errorf("the recorder had not returned %s after its stop, with the sink stuck", StopGrace)
		}
		dropped := int64(0)
		for _, counted := range log.counts() {
			dropped += counted.dropped
		}
		// every event recorded, and the end of the one visit they make, which the stop cut
		if want := int64(pendingCapacity*2 + 1); dropped != want {
			test.Errorf("the heartbeats count %d dropped, none written; want %d, every event and the visit's end", dropped, want)
		}
	})
}
