package events

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// The statuses a test's requests are answered with: a file sent, one the reader's cache holds already, and the page
// of no page
const (
	statusSent        = 200
	statusNotModified = 304
	statusMissing     = 404
)

// How long a test waits for what the recorder takes to be written: its batch's second
const batchWritten = batchInterval

// reader is who a test's events are of: on a face, by the day's name or a session, reading with an agent.
type reader struct {
	face     Face
	visitor  string
	session  string
	agent    AgentKind
	network  NetworkKind
	referrer Referrer
	campaign Campaign
}

// The site a test's reader comes from, unless the test says otherwise
const otherSite = "example.org"

// browserReader is a reader of the web, by a day's name, in a browser, sent from another site.
func browserReader(visitor string) reader {
	return reader{
		face: FaceWeb, visitor: visitor, session: "", agent: AgentBrowser, network: NetworkUnlisted,
		referrer: Referrer{Host: otherSite, Page: ""}, campaign: Campaign{Source: "", Medium: "", Name: ""},
	}
}

// withAgent is the reader reading with an agent of another kind.
func (reading reader) withAgent(agent AgentKind) reader {
	reading.agent = agent
	return reading
}

// terminalReader is a reader over SSH, in a session, unnamed where they asked not to be counted.
func terminalReader(visitor, session string) reader {
	return reader{
		face: FaceSSH, visitor: visitor, session: session, agent: AgentTerminal, network: NetworkUnlisted,
		referrer: Referrer{Host: "", Page: ""}, campaign: Campaign{Source: "", Medium: "", Name: ""},
	}
}

// through is the reader come through a network of a kind, sent from no page and by no campaign's link.
func (reading reader) through(network NetworkKind) reader {
	reading.network, reading.referrer = network, Referrer{Host: "", Page: ""}
	return reading
}

// sentFrom is the reader sent from a page, of another site or of this one.
func (reading reader) sentFrom(referrer Referrer) reader {
	reading.referrer = referrer
	return reading
}

// inCampaign is the reader brought by a campaign's link.
func (reading reader) inCampaign(campaign Campaign) reader {
	reading.campaign = campaign
	return reading
}

// act is an event of the reader's, on a page, of a detail.
func (reading reader) act(page string, detail Detail) Event {
	return Event{
		Face: reading.face, Format: FormatHTML, Page: page, PageKind: readKind, OwnAddress: true, Language: "", Session: reading.session,
		Visitor: Visitor{
			ID: reading.visitor, Place: Place{Country: "CZ", City: "Prague"},
			Network: Network{Number: 0, Organization: "", Kind: reading.network},
			Agent:   Agent{Kind: reading.agent, Name: "", Verification: Unchecked},
		},
		Referrer: reading.referrer, Campaign: reading.campaign, Detail: detail,
	}
}

// writtenEnd is the detail of a visit's end, as a collector reads it.
type writtenEnd struct {
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
	Entry      string    `json:"entry"`
	Exit       string    `json:"exit"`
	Steps      int       `json:"steps"`
	Seconds    int64     `json:"seconds"`
	LetterSent bool      `json:"letter_sent"`
	Cut        bool      `json:"cut"`
	Verdict    string    `json:"verdict"`
	Reason     string    `json:"reason"`
}

// endOf is the detail of a line that ends a visit, the test failing where the line is no visit's end.
func endOf(test *testing.T, written writtenLine) writtenEnd {
	test.Helper()
	var ended writtenEnd
	if written.Event != visitEndName {
		test.Fatalf("the line %+v is no visit's end", written)
	}
	if err := json.Unmarshal(written.Detail, &ended); err != nil {
		test.Fatalf("the end of a visit reads as no JSON: %v", err)
	}
	return ended
}

// runningRecorder is a recorder running until its test stops it, writing its lines into a buffer.
type runningRecorder struct {
	recorder *Recorder
	written  *bytes.Buffer
	stop     context.CancelFunc
	returned chan struct{}
}

// startedRecorder is a recorder running, logging to a logger.
func startedRecorder(test *testing.T, logger *slog.Logger) runningRecorder {
	written := &bytes.Buffer{}
	ctx, stop := context.WithCancel(test.Context())
	running := runningRecorder{
		recorder: NewRecorder(NewLines(written), logger, crawlerRules), written: written, stop: stop, returned: make(chan struct{}),
	}
	go runUntilStopped(ctx, running.recorder, running.returned)
	return running
}

// lines are the lines written a batch's second after what was recorded so far.
func (running runningRecorder) lines(test *testing.T) []writtenLine {
	test.Helper()
	time.Sleep(batchWritten)
	synctest.Wait()
	return linesOf(test, running.written)
}

// stopped are the lines written once the recorder is stopped and has returned.
func (running runningRecorder) stopped(test *testing.T) []writtenLine {
	test.Helper()
	running.stop()
	<-running.returned
	return linesOf(test, running.written)
}

// A page opens a visit, and every later event of its reader carries the visit's id; an event before it carries none.
func TestAVisitOpensOnAPageAndStampsItsReadersLaterEvents(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		running := startedRecorder(test, slog.New(slog.DiscardHandler))
		defer running.stop()
		reading := browserReader("a1b2")
		running.recorder.Record(reading.act("", Request{Status: statusMissing, Answer: AnswerMissing, Prefetch: false}))
		running.recorder.Record(reading.act("/", PageView{Prefetch: false}))
		running.recorder.Record(reading.act("", Request{Status: statusMissing, Answer: AnswerMissing, Prefetch: false}))
		running.recorder.Record(reading.act("/blog", PageView{Prefetch: false}))
		lines := running.lines(test)
		if len(lines) != 4 {
			test.Fatalf("four events wrote %d lines; want 4", len(lines))
		}
		opened := lines[1].Visit
		if lines[0].Visit != "" || opened == "" || lines[2].Visit != opened || lines[3].Visit != opened {
			test.Errorf("the events carry the visits %q, %q, %q and %q; want none, then one visit three times",
				lines[0].Visit, lines[1].Visit, lines[2].Visit, lines[3].Visit)
		}
	})
}

// Of a reader's acts, a page read or a file fetched opens a visit, and a session's opening over SSH; a page fetched
// ahead, a file the reader's cache holds, a move, a 404, a head or a letter open none.
func TestWhichActsOpenAVisit(test *testing.T) {
	cases := []struct {
		name   string
		event  Event
		opened bool
	}{
		{name: "a page read", event: browserReader("a1b2").act("/", PageView{Prefetch: false}), opened: true},
		{name: "a page fetched ahead", event: browserReader("a1b2").act("/", PageView{Prefetch: true}), opened: false},
		{name: "a file fetched", event: browserReader("a1b2").act("/cv.pdf", Request{Status: statusSent, Answer: AnswerFile, Prefetch: false}), opened: true},
		{name: "a file fetched ahead", event: browserReader("a1b2").act("/cv.pdf", Request{Status: statusSent, Answer: AnswerFile, Prefetch: true}), opened: false},
		{name: "a file the cache holds", event: browserReader("a1b2").act("/feed.xml", Request{Status: statusNotModified, Answer: AnswerFile, Prefetch: false}), opened: false},
		{name: "a head", event: browserReader("a1b2").act("/", Request{Status: statusSent, Answer: AnswerHead, Prefetch: false}), opened: false},
		{name: "a 404", event: browserReader("a1b2").act("", Request{Status: statusMissing, Answer: AnswerMissing, Prefetch: false}), opened: false},
		{name: "a letter", event: browserReader("a1b2").act("/contact", LetterSent{}), opened: false},
		{name: "a session's opening", event: terminalReader("c3d4", "s1").act("/", SessionOpen{Columns: 80, Rows: 24}), opened: true},
		{name: "a command", event: terminalReader("c3d4", "s1").act("/", CommandRun{Command: CommandHelp}), opened: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				running := startedRecorder(test, slog.New(slog.DiscardHandler))
				defer running.stop()
				running.recorder.Record(testCase.event)
				lines := running.lines(test)
				if len(lines) != 1 || (lines[0].Visit != "") != testCase.opened {
					test.Errorf("the act wrote %+v; want one line, opening a visit: %t", lines, testCase.opened)
				}
			})
		})
	}
}

// A reader who asked not to be counted has no visit on the web, which names them by nothing, and one over SSH, whose
// session names it.
func TestAReaderNotCountedHasAVisitOverSSHAlone(test *testing.T) {
	cases := []struct {
		name   string
		event  Event
		opened bool
	}{
		{name: "on the web", event: browserReader("").act("/", PageView{Prefetch: false}), opened: false},
		{name: "over SSH", event: terminalReader("", "s1").act("/", PageView{Prefetch: false}), opened: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				running := startedRecorder(test, slog.New(slog.DiscardHandler))
				defer running.stop()
				running.recorder.Record(testCase.event)
				lines := running.lines(test)
				if len(lines) != 1 || (lines[0].Visit != "") != testCase.opened {
					test.Errorf("a page read by a reader not counted wrote %+v; want one line, in a visit: %t", lines, testCase.opened)
				}
			})
		})
	}
}

// Half an hour with no act of its reader closes a visit, its end written at the half hour's end, with the first
// event's envelope and no reader's name, and the moments of its first act and its last; the reader's next page opens
// another.
func TestAGapOfHalfAnHourClosesAVisit(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		running := startedRecorder(test, slog.New(slog.DiscardHandler))
		defer running.stop()
		reading := browserReader("a1b2")
		// between two ticks of the recorder, so the end is written at the gap's end and not at the tick's
		const readFor = visitGap - time.Minute + batchInterval/2
		firstAct := time.Now().UTC()
		running.recorder.Record(reading.act("/", PageView{Prefetch: false}))
		time.Sleep(readFor)
		lastAct := time.Now().UTC()
		running.recorder.Record(reading.act("/blog", PageView{Prefetch: false}))
		// the tick closes a visit a batch's second after its gap, so an act already waiting finds it open
		time.Sleep(visitGap + batchInterval)
		if written := running.lines(test); len(written) != 3 {
			test.Fatalf("two pages and a gap wrote %d lines; want 3, the visit's end among them", len(written))
		}
		running.recorder.Record(reading.act("/", PageView{Prefetch: false}))
		lines := running.lines(test)
		ended, closing := endOf(test, lines[2]), lines[2]
		want := writtenEnd{
			Start: firstAct, End: lastAct, Entry: "/", Exit: "/blog", Steps: 2, Seconds: int64(readFor / time.Second),
			LetterSent: false, Cut: false, Verdict: string(verdictHuman), Reason: string(reasonAgent),
		}
		if ended != want || closing.Visit != lines[0].Visit || !closing.Time.Equal(lastAct.Add(visitGap)) {
			test.Errorf("the visit ends %+v at %v, of the visit %q; want %+v at %v, of %q",
				ended, closing.Time, closing.Visit, want, lastAct.Add(visitGap), lines[0].Visit)
		}
		if closing.Visitor != "" || closing.Page != "" || closing.PageKind != "" || closing.Country != "CZ" || closing.Face != FaceWeb {
			test.Errorf("the visit's end is %+v; want the web's, from CZ, of no reader's name and no page of any kind", closing)
		}
		if lines[3].Visit == "" || lines[3].Visit == lines[0].Visit {
			test.Errorf("the page after the gap is in the visit %q; want one other than %q", lines[3].Visit, lines[0].Visit)
		}
	})
}

// The end of the UTC day a visit opened in closes it, as the web names its reader anew then.
func TestTheEndOfItsDayClosesAVisit(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		const beforeMidnight = 10 * time.Minute
		midnight := time.Now().UTC().Truncate(visitDay).Add(visitDay)
		time.Sleep(time.Until(midnight) - beforeMidnight)
		running := startedRecorder(test, slog.New(slog.DiscardHandler))
		defer running.stop()
		running.recorder.Record(browserReader("a1b2").act("/", PageView{Prefetch: false}))
		// the tick closes a visit a batch's second after its day's end
		time.Sleep(beforeMidnight + batchInterval)
		lines := running.lines(test)
		if len(lines) != 2 || lines[1].Event != visitEndName || !lines[1].Time.Equal(midnight) {
			test.Errorf("a page read ten minutes before midnight wrote %+v; want it, and its visit's end at %v", lines, midnight)
		}
	})
}

// A session's close over SSH closes its visit at once, every act of the session in it.
func TestASessionsCloseClosesItsVisitAtOnce(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		running := startedRecorder(test, slog.New(slog.DiscardHandler))
		defer running.stop()
		reading := terminalReader("c3d4", "s1")
		running.recorder.Record(reading.act("/", SessionOpen{Columns: 80, Rows: 24}))
		running.recorder.Record(reading.act("/", PageView{Prefetch: false}))
		running.recorder.Record(reading.act("/", CommandRun{Command: CommandHelp}))
		running.recorder.Record(reading.act("/", SessionClose{LastedSeconds: 0, Pages: 1}))
		lines := running.lines(test)
		if len(lines) != 5 {
			test.Fatalf("a session of four events wrote %d lines; want 5", len(lines))
		}
		opened := lines[0].Visit
		visits := []string{lines[0].Visit, lines[1].Visit, lines[2].Visit, lines[3].Visit, lines[4].Visit}
		if opened == "" || visits[1] != opened || visits[2] != opened || visits[3] != opened || visits[4] != opened {
			test.Errorf("the session's lines carry the visits %q; want one visit, five times", visits)
		}
		if ended := endOf(test, lines[4]); ended.Cut || ended.Steps != 1 {
			test.Errorf("the session's visit ends %+v; want of one step, whole", ended)
		}
	})
}

// A letter sent in a visit is said by its end.
func TestAVisitsEndSaysALetterWasSent(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		running := startedRecorder(test, slog.New(slog.DiscardHandler))
		reading := browserReader("a1b2")
		running.recorder.Record(reading.act("/contact", PageView{Prefetch: false}))
		running.recorder.Record(reading.act("/contact", LetterSent{}))
		lines := running.stopped(test)
		if ended := endOf(test, lines[len(lines)-1]); !ended.LetterSent {
			test.Errorf("a visit that sent a letter ends %+v; want a letter sent", ended)
		}
	})
}

// How many missing paths a bot that sent a letter from a hosting network asked for in its first second, between its
// first page and its letter
const incidentProbes = 30

// incidentActs are what that bot did before its letter, as its reader: its first page read, then a probe of missing
// paths.
func incidentActs(reading reader) []Event {
	acts := []Event{reading.act("/", PageView{Prefetch: false, Took: 0})}
	for range incidentProbes {
		acts = append(acts, reading.act("", Request{Status: statusMissing, Answer: AnswerMissing, Prefetch: false, Took: 0}))
	}
	return acts
}

// A letter is too soon where it comes sooner after its reader's visit began than a person writes one, on any face, a
// session over SSH of a reader not counted among them; never where its reader has no visit open, as a reader back
// after the visit's gap has none, nor one not counted on the web; never where its form says it was open the least
// time at least, as a tab restored after the gap says, or that it came back filled, as a reload says.
func TestALetterSoonerAfterItsVisitBeganThanAPersonWritesOneIsTooSoon(test *testing.T) {
	const (
		// as that bot posted after its first page, and a person who wrote for two minutes
		straightAfter = 1100 * time.Millisecond
		personsWrite  = 2 * time.Minute
	)
	browsing, terminal := browserReader("a1b2"), terminalReader("c3d4", "s1")
	uncounted, terminalUncounted := browserReader(""), terminalReader("", "s2")
	firstPage := []Event{browsing.act("/", PageView{Prefetch: false, Took: 0})}
	// what a form posted with no script says of its writing, and the TUI's
	unsaid := Writing{Open: 0, Restored: false}
	cases := []struct {
		name    string
		acts    []Event
		after   time.Duration
		said    Writing
		sending Event
		want    bool
	}{
		{name: "as the visit's first page is still waiting", acts: firstPage, after: 0, said: unsaid, sending: browsing.act("/contact", LetterSent{}), want: true},
		{name: "straight after the visit's first page", acts: firstPage, after: straightAfter, said: unsaid, sending: browsing.act("/contact", LetterSent{}), want: true},
		{name: "after a page and a probe of missing paths, as a bot of a hosting network did", acts: incidentActs(browsing), after: straightAfter, said: unsaid, sending: browsing.act("/contact", LetterSent{}), want: true},
		{name: "just under the least time", acts: firstPage, after: leastWritingTime - time.Millisecond, said: unsaid, sending: browsing.act("/contact", LetterSent{}), want: true},
		{name: "at the least time", acts: firstPage, after: leastWritingTime, said: unsaid, sending: browsing.act("/contact", LetterSent{}), want: false},
		{name: "after a person's writing", acts: firstPage, after: personsWrite, said: unsaid, sending: browsing.act("/contact", LetterSent{}), want: false},
		{name: "from a form open just under the least time", acts: firstPage, after: straightAfter, said: Writing{Open: leastWritingTime - time.Millisecond, Restored: false}, sending: browsing.act("/contact", LetterSent{}), want: true},
		{name: "from a form open the least time, in a visit just begun", acts: firstPage, after: straightAfter, said: Writing{Open: leastWritingTime, Restored: false}, sending: browsing.act("/contact", LetterSent{}), want: false},
		{name: "from a form come back filled on a reload, in a visit just begun", acts: firstPage, after: straightAfter, said: Writing{Open: straightAfter, Restored: true}, sending: browsing.act("/contact", LetterSent{}), want: false},
		{name: "with no visit open", acts: []Event{}, after: 0, said: unsaid, sending: browsing.act("/contact", LetterSent{}), want: false},
		{name: "back after the visit's gap", acts: firstPage, after: visitGap, said: unsaid, sending: browsing.act("/contact", LetterSent{}), want: false},
		{name: "of a reader not counted on the web", acts: []Event{uncounted.act("/", PageView{Prefetch: false, Took: 0})}, after: straightAfter, said: unsaid, sending: uncounted.act("/contact", LetterSent{}), want: false},
		{name: "over SSH straight after the session opened", acts: []Event{terminal.act("/", SessionOpen{Columns: 80, Rows: 24})}, after: straightAfter, said: unsaid, sending: terminal.act("/", LetterSent{}), want: true},
		{name: "over SSH of a reader not counted", acts: []Event{terminalUncounted.act("/", SessionOpen{Columns: 80, Rows: 24})}, after: straightAfter, said: unsaid, sending: terminalUncounted.act("/", LetterSent{}), want: true},
		{name: "over SSH after a person's writing", acts: []Event{terminal.act("/", SessionOpen{Columns: 80, Rows: 24})}, after: personsWrite, said: unsaid, sending: terminal.act("/", LetterSent{}), want: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				running := startedRecorder(test, slog.New(slog.DiscardHandler))
				defer running.stop()
				for _, acted := range testCase.acts {
					running.recorder.Record(acted)
				}
				time.Sleep(testCase.after)
				if got := running.recorder.LetterTooSoon(test.Context(), testCase.sending, testCase.said); got != testCase.want {
					test.Errorf("a letter %s, %v after, its form saying %+v, is too soon: %t; want %t", testCase.name, testCase.after, testCase.said, got, testCase.want)
				}
			})
		})
	}
}

// A visit that opened after a letter came is not the visit it was written in: the letter is not too soon for it, as a
// question the recorder takes late finds a page read after the letter already taken.
func TestALetterIsNotTooSoonForAVisitOpenedAfterTheLetter(test *testing.T) {
	const openedAfter = 500 * time.Millisecond
	readers := newVisits(crawlerRules)
	moment := time.Now()
	page := browserReader("a1b2").act("/contact", PageView{Prefetch: false, Took: 0})
	page.at = moment.Add(openedAfter)
	readers.take(page, nil)
	key, _ := keyOf(page)
	if readers.letterTooSoon(key, moment) {
		test.Errorf("a letter come %v before its reader's visit opened is too soon; want it not", openedAfter)
	}
}

// A letter sent while the recorder runs no more goes on: no host waits for an answer that never comes.
func TestALetterIsNotTooSoonWhereTheRecorderDoesNotAnswer(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		running := startedRecorder(test, slog.New(slog.DiscardHandler))
		reading := browserReader("a1b2")
		running.recorder.Record(reading.act("/", PageView{Prefetch: false, Took: 0}))
		running.stopped(test)
		if running.recorder.LetterTooSoon(test.Context(), reading.act("/contact", LetterSent{}), Writing{Open: 0, Restored: false}) {
			test.Errorf("a letter asked of a recorder stopped is too soon; want it to go on")
		}
	})
}

// A letter withheld as a bot's makes its visit a bot's, on any face and through any network, and is no person's sign as
// a letter sent is.
func TestAVisitWhoseLetterWasWithheldIsABots(test *testing.T) {
	const readFor = 20 * time.Second
	cases := []struct {
		name    string
		reading reader
	}{
		{name: "a browser", reading: browserReader("a1b2")},
		{name: "a browser in a hosting provider's network, sent by another site", reading: browserReader("a1b2").through(NetworkHosting).sentFrom(Referrer{Host: otherSite, Page: ""})},
		{name: "a terminal over SSH", reading: terminalReader("c3d4", "s1")},
	}
	want := writtenEnd{LetterSent: false, Verdict: string(verdictBot), Reason: string(reasonLetter)}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				running := startedRecorder(test, slog.New(slog.DiscardHandler))
				running.recorder.Record(testCase.reading.act("/contact", PageView{Prefetch: false, Took: 0}))
				time.Sleep(readFor)
				running.recorder.Record(testCase.reading.act("/contact", LetterWithheld{Reason: WithheldTooSoon}))
				lines := running.stopped(test)
				ended := endOf(test, lines[len(lines)-1])
				if got := (writtenEnd{LetterSent: ended.LetterSent, Verdict: ended.Verdict, Reason: ended.Reason}); got != want {
					test.Errorf("a visit whose letter was withheld is judged %+v; want %+v", got, want)
				}
			})
		})
	}
}

// An act that comes after its visit's gap, before the recorder looks for visits to close, ends that visit and opens
// another.
func TestAnActPastItsVisitsGapOpensAnother(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		running := startedRecorder(test, slog.New(slog.DiscardHandler))
		defer running.stop()
		reading := browserReader("a1b2")
		// between two ticks, so the act after the gap comes before any tick could close the visit
		time.Sleep(batchInterval / 2)
		running.recorder.Record(reading.act("/", PageView{Prefetch: false}))
		time.Sleep(visitGap)
		running.recorder.Record(reading.act("/blog", PageView{Prefetch: false}))
		lines := running.lines(test)
		if len(lines) != 3 || lines[1].Event != visitEndName || lines[1].Visit != lines[0].Visit || lines[2].Visit == "" || lines[2].Visit == lines[0].Visit {
			test.Errorf("a page past its visit's gap wrote %+v; want the first page, its visit's end, and the page in another visit", lines)
		}
	})
}

// No batch the sink is handed holds more than largestBatch events, however many visits close as a batch fills.
func TestNoBatchOutgrowsItsBound(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		var written bytes.Buffer
		sink := &measuringSink{mutex: sync.Mutex{}, lines: NewLines(&written), largest: 0}
		recorder := NewRecorder(sink, slog.New(slog.DiscardHandler), crawlerRules)
		ctx, stop := context.WithCancel(test.Context())
		defer stop()
		go recorder.Run(ctx)
		const (
			visitsClosing = 2 * largestBatch
			nearlyFull    = largestBatch - 3
		)
		for visitor := range visitsClosing {
			recorder.Record(browserReader(strconv.Itoa(visitor)).act("/", PageView{Prefetch: false}))
		}
		// past the visits' gap and between two ticks, a batch nearly full of readers who open no visit waits for the
		// tick that closes them
		time.Sleep(visitGap + batchInterval/2)
		for range nearlyFull {
			recorder.Record(browserReader("").act("/", PageView{Prefetch: false}))
		}
		time.Sleep(visitsClosing / largestBatch * 2 * batchInterval)
		synctest.Wait()
		if got, largest := len(linesOf(test, &written)), sink.largestWritten(); got != 2*visitsClosing+nearlyFull || largest > largestBatch {
			test.Errorf("the sink wrote %d lines, %d at most at once; want %d, %d at most at once", got, largest, 2*visitsClosing+nearlyFull, largestBatch)
		}
	})
}

// measuringSink writes its batches to lines and keeps the size of the largest.
type measuringSink struct {
	mutex   sync.Mutex
	lines   *Lines
	largest int
}

func (sink *measuringSink) Write(batch []Event) error {
	sink.mutex.Lock()
	defer sink.mutex.Unlock()
	sink.largest = max(sink.largest, len(batch))
	return sink.lines.Write(batch)
}

// largestWritten is the size of the largest batch written.
func (sink *measuringSink) largestWritten() int {
	sink.mutex.Lock()
	defer sink.mutex.Unlock()
	return sink.largest
}

// A visit's entry and exit are cut as the line cuts a page, so no probe's path makes its end as long as it likes.
func TestAVisitsPagesAreCutToTheLinesBound(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		running := startedRecorder(test, slog.New(slog.DiscardHandler))
		long := "/" + strings.Repeat("é", longestValue)
		running.recorder.Record(browserReader("a1b2").act(long, PageView{Prefetch: false}))
		lines := running.stopped(test)
		ended := endOf(test, lines[len(lines)-1])
		if len(ended.Entry) > longestValue || len(ended.Exit) > longestValue || !strings.HasPrefix(long, ended.Entry) || !strings.HasPrefix(long, ended.Exit) {
			test.Errorf("a visit of a page of %d bytes enters by %d bytes and leaves by %d; want at most %d, the page's start", len(long), len(ended.Entry), len(ended.Exit), longestValue)
		}
	})
}

// A stop closes every visit open, each written as cut.
func TestAStopWritesEveryOpenVisitAsCut(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		running := startedRecorder(test, slog.New(slog.DiscardHandler))
		running.recorder.Record(browserReader("a1b2").act("/", PageView{Prefetch: false}))
		running.recorder.Record(terminalReader("c3d4", "s1").act("/", PageView{Prefetch: false}))
		lines := running.stopped(test)
		if len(lines) != 4 {
			test.Fatalf("two readers' pages and a stop wrote %d lines; want 4", len(lines))
		}
		cutOf := map[string]bool{lines[2].Visit: endOf(test, lines[2]).Cut, lines[3].Visit: endOf(test, lines[3]).Cut}
		if len(cutOf) != 2 || !cutOf[lines[0].Visit] || !cutOf[lines[1].Visit] {
			test.Errorf("the stop ended the visits %v, by whether each was cut; want %q and %q, both cut", cutOf, lines[0].Visit, lines[1].Visit)
		}
	})
}

// A stop that finds a visit past its gap, before the recorder has closed it, writes it whole, at its gap's end.
func TestAStopWritesAVisitPastItsGapWhole(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		running := startedRecorder(test, slog.New(slog.DiscardHandler))
		// between two ticks, so the stop comes past the gap and before any tick could close the visit
		time.Sleep(batchInterval / 2)
		gapEnd := time.Now().UTC().Add(visitGap)
		running.recorder.Record(browserReader("a1b2").act("/", PageView{Prefetch: false}))
		time.Sleep(visitGap + batchInterval/4)
		lines := running.stopped(test)
		if ended := endOf(test, lines[len(lines)-1]); ended.Cut || !lines[len(lines)-1].Time.Equal(gapEnd) {
			test.Errorf("the stop wrote the visit's end %+v at %v; want it whole, at %v", ended, lines[len(lines)-1].Time, gapEnd)
		}
	})
}

// A visit's verdict rests on its agent, and on the web on how fast and how many its steps came, on whether it entered
// by robots.txt, and on the network a browser came through: a person reads no page in under a second, nor more pages
// than the cap, enters by no crawler's file, and reads in no browser of a hosting provider's, unless another site sent
// them, as it sends a person behind a VPN.
func TestAVisitsVerdict(test *testing.T) {
	const (
		personsPace = 20 * time.Second
		botsPace    = 100 * time.Millisecond
		someSteps   = 3
		manySteps   = 37
		// a run of paceRun steps that spans just under paceSpan, one that spans it exactly, and one just over it
		pastPace   = paceSpan/(paceRun-1) - time.Millisecond
		atPace     = paceSpan / (paceRun - 1)
		withinPace = paceSpan/(paceRun-1) + time.Millisecond
		// the first page of a visit read by a person, and the file a crawler reads first
		home  = "/"
		rules = crawlerRules
	)
	cases := []struct {
		name    string
		reading reader
		entry   string
		steps   int
		between time.Duration
		want    writtenEnd
	}{
		{name: "a browser at a person's pace", reading: browserReader("a1b2"), entry: home, steps: someSteps, between: personsPace, want: writtenEnd{Steps: someSteps, Verdict: string(verdictHuman), Reason: string(reasonAgent)}},
		{name: "a terminal on the web", reading: browserReader("a1b2").withAgent(AgentTerminal), entry: home, steps: someSteps, between: personsPace, want: writtenEnd{Steps: someSteps, Verdict: string(verdictHuman), Reason: string(reasonAgent)}},
		{name: "a search crawler", reading: browserReader("a1b2").withAgent(AgentSearchCrawler), entry: home, steps: someSteps, between: personsPace, want: writtenEnd{Steps: someSteps, Verdict: string(verdictBot), Reason: string(reasonAgent)}},
		{name: "an AI assistant", reading: browserReader("a1b2").withAgent(AgentAssistant), entry: home, steps: someSteps, between: personsPace, want: writtenEnd{Steps: someSteps, Verdict: string(verdictBot), Reason: string(reasonAgent)}},
		{name: "a library", reading: browserReader("a1b2").withAgent(AgentLibrary), entry: home, steps: someSteps, between: personsPace, want: writtenEnd{Steps: someSteps, Verdict: string(verdictBot), Reason: string(reasonAgent)}},
		{name: "an unknown agent", reading: browserReader("a1b2").withAgent(AgentUnknown), entry: home, steps: someSteps, between: personsPace, want: writtenEnd{Steps: someSteps, Verdict: string(verdictUnknown), Reason: string(reasonAgent)}},
		{name: "a browser reading ten pages a second", reading: browserReader("a1b2"), entry: home, steps: manySteps, between: botsPace, want: writtenEnd{Steps: manySteps, Verdict: string(verdictBot), Reason: string(reasonPace)}},
		{name: "a run of steps just under the pace's span", reading: browserReader("a1b2"), entry: home, steps: paceRun, between: pastPace, want: writtenEnd{Steps: paceRun, Verdict: string(verdictBot), Reason: string(reasonPace)}},
		{name: "a run of steps spanning the pace's span exactly", reading: browserReader("a1b2"), entry: home, steps: paceRun, between: atPace, want: writtenEnd{Steps: paceRun, Verdict: string(verdictHuman), Reason: string(reasonAgent)}},
		{name: "a run of steps just over the pace's span", reading: browserReader("a1b2"), entry: home, steps: paceRun, between: withinPace, want: writtenEnd{Steps: paceRun, Verdict: string(verdictHuman), Reason: string(reasonAgent)}},
		{name: "a browser past the cap on steps", reading: browserReader("a1b2"), entry: home, steps: mostStepsKept + 1, between: personsPace / 4, want: writtenEnd{Steps: mostStepsKept + 1, Verdict: string(verdictBot), Reason: string(reasonSteps)}},
		{name: "a terminal flipping tabs over SSH", reading: terminalReader("c3d4", "s1"), entry: home, steps: manySteps, between: botsPace, want: writtenEnd{Steps: manySteps, Verdict: string(verdictHuman), Reason: string(reasonAgent)}},
		{name: "a browser entering by robots.txt", reading: browserReader("a1b2"), entry: rules, steps: someSteps, between: personsPace, want: writtenEnd{Steps: someSteps, Verdict: string(verdictBot), Reason: string(reasonRobots)}},
		{name: "a terminal entering by robots.txt", reading: browserReader("a1b2").withAgent(AgentTerminal), entry: rules, steps: someSteps, between: personsPace, want: writtenEnd{Steps: someSteps, Verdict: string(verdictBot), Reason: string(reasonRobots)}},
		{name: "a browser from a hosting provider's network", reading: browserReader("a1b2").through(NetworkHosting), entry: home, steps: someSteps, between: personsPace, want: writtenEnd{Steps: someSteps, Verdict: string(verdictBot), Reason: string(reasonNetwork)}},
		{name: "a browser through a relay", reading: browserReader("a1b2").through(NetworkRelay), entry: home, steps: someSteps, between: personsPace, want: writtenEnd{Steps: someSteps, Verdict: string(verdictHuman), Reason: string(reasonAgent)}},
		{name: "a terminal from a hosting provider's network", reading: browserReader("a1b2").withAgent(AgentTerminal).through(NetworkHosting), entry: home, steps: someSteps, between: personsPace, want: writtenEnd{Steps: someSteps, Verdict: string(verdictHuman), Reason: string(reasonAgent)}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				running := startedRecorder(test, slog.New(slog.DiscardHandler))
				running.recorder.Record(testCase.reading.act(testCase.entry, PageView{Prefetch: false}))
				time.Sleep(testCase.between)
				for range testCase.steps - 1 {
					running.recorder.Record(testCase.reading.act(home, PageView{Prefetch: false}))
					time.Sleep(testCase.between)
				}
				lines := running.stopped(test)
				ended := endOf(test, lines[len(lines)-1])
				got := writtenEnd{Steps: ended.Steps, Verdict: ended.Verdict, Reason: ended.Reason}
				if got != testCase.want {
					test.Errorf("the visit is judged %+v; want %+v", got, testCase.want)
				}
			})
		})
	}
}

// A browser in a hosting provider's network is a bot's, unless its visit bears a sign of a person behind a VPN: then
// the site cannot tell. The signs are another site or a page of this one that sent it, a campaign's link, a letter.
func TestAHostedBrowserWithAPersonsSignIsUnknown(test *testing.T) {
	const readFor = 20 * time.Second
	hosted := browserReader("a1b2").through(NetworkHosting)
	newsletter := Campaign{Source: "newsletter", Medium: "", Name: ""}
	cases := []struct {
		name string
		acts []Event
		want writtenEnd
	}{
		{name: "no sign", acts: []Event{hosted.act("/", PageView{Prefetch: false, Took: 0})}, want: writtenEnd{Verdict: string(verdictBot), Reason: string(reasonNetwork)}},
		{name: "sent by another site", acts: []Event{hosted.sentFrom(Referrer{Host: otherSite, Page: ""}).act("/", PageView{Prefetch: false, Took: 0})}, want: writtenEnd{Verdict: string(verdictUnknown), Reason: string(reasonNetwork)}},
		{name: "sent by a page of this site", acts: []Event{hosted.sentFrom(Referrer{Host: "", Page: "/blog"}).act("/", PageView{Prefetch: false, Took: 0})}, want: writtenEnd{Verdict: string(verdictUnknown), Reason: string(reasonNetwork)}},
		{name: "brought by a campaign", acts: []Event{hosted.inCampaign(newsletter).act("/", PageView{Prefetch: false, Took: 0})}, want: writtenEnd{Verdict: string(verdictUnknown), Reason: string(reasonNetwork)}},
		{name: "sending a letter", acts: []Event{hosted.act("/contact", PageView{Prefetch: false, Took: 0}), hosted.act("/contact", LetterSent{})}, want: writtenEnd{Verdict: string(verdictUnknown), Reason: string(reasonNetwork)}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				running := startedRecorder(test, slog.New(slog.DiscardHandler))
				for _, acted := range testCase.acts {
					running.recorder.Record(acted)
					time.Sleep(readFor)
				}
				lines := running.stopped(test)
				ended := endOf(test, lines[len(lines)-1])
				if got := (writtenEnd{Verdict: ended.Verdict, Reason: ended.Reason}); got != testCase.want {
					test.Errorf("the visit is judged %+v; want %+v", got, testCase.want)
				}
			})
		})
	}
}

// Past the cap on visits open, a new reader opens none, their events written with no visit, and the heartbeat counts
// them, and the next counts again from none.
func TestPastTheCapOnVisitsOpenAReaderOpensNone(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		log := &countingLog{mutex: sync.Mutex{}, records: nil}
		running := startedRecorder(test, slog.New(log))
		defer running.stop()
		for visitor := range mostOpenVisits {
			running.recorder.Record(browserReader(strconv.Itoa(visitor)).act("/", PageView{Prefetch: false}))
		}
		synctest.Wait()
		running.recorder.Record(browserReader("crowded").act("/", PageView{Prefetch: false}))
		time.Sleep(heartbeatInterval)
		synctest.Wait()
		lines := linesOf(test, running.written)
		if crowded := lines[len(lines)-1]; crowded.Visitor != "crowded" || crowded.Visit != "" {
			test.Errorf("the reader past the cap wrote %+v last; want their page, in no visit", crowded)
		}
		time.Sleep(heartbeatInterval)
		synctest.Wait()
		want := []heartbeatCounts{
			{emitted: mostOpenVisits + 1, dropped: 0, crowdedOut: 1},
			{emitted: 0, dropped: 0, crowdedOut: 0},
		}
		if counted := log.counts(); !slices.Equal(counted, want) {
			test.Errorf("the heartbeats count %+v; want %+v", counted, want)
		}
	})
}
