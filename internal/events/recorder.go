package events

import (
	"context"
	"crypto/rand"
	"log/slog"
	"sync/atomic"
	"time"
)

// The most events waiting for the sink, past which an event is dropped and counted, so a reader never waits on the
// record: some four seconds of a thousand answers a second while the sink stalls, about 2 MB of events
const pendingCapacity = 4096

// How many events the sink is handed at once at most, and how long an event waits for others to join its batch: a
// line reaches the journal within a second, in one write for every few hundred
const (
	largestBatch  = 256
	batchInterval = time.Second
)

// The most events a batch grows by as Run takes one: the event, and the end of the visit it closes
const mostEventsATake = 2

// How often the log says how many events the sink took and how many were dropped since it last said
const heartbeatInterval = time.Minute

// The longest a host waits to learn whether a letter came too soon, past which the letter goes on: Run answers at once
// while it runs, so only a recorder stopped makes a host wait this long
const longestLetterAsking = time.Second

// StopGrace is how long Run goes on handing the sink the events still waiting once its context ends: it returns by
// then whatever the sink does, those it could not hand counted as dropped, so a stop never waits on a stuck sink.
const StopGrace = 5 * time.Second

// What the log says of the events and of a batch the sink refused, and its keys
const (
	heartbeatLog  = "the events since the last count"
	sinkFaultLog  = "the sink refused a batch of events"
	emittedKey    = "emitted"
	droppedKey    = "dropped"
	crowdedOutKey = "visits_crowded_out"
	errorKey      = "error"
	eventCountKey = "events"
)

// Sink takes the events in batches, in the order they were recorded, and writes them where a collector reads them;
// it keeps no batch after it returns.
type Sink interface {
	Write(batch []Event) error
}

// Recorder takes each event a host hands it at once, never making the host wait, gathers them into batches (Run),
// each stamped with its reader's visit, and hands each to its sink from a writer of its own, so a sink that stalls
// stops neither the gathering nor the count; it counts what the sink took and what was dropped, and logs both a
// minute. It knows the visits open, so it tells a host whether a letter came too soon after its visit began.
type Recorder struct {
	pending chan Event
	// letterAskings are the hosts' questions whether a letter came too soon, which Run answers from the visits
	letterAskings chan letterAsking
	// batches hands the writer a batch once it has written the last
	batches chan []Event
	sink    Sink
	logger  *slog.Logger
	// visits are Run's alone, as are the heartbeats that read their count
	visits  visits
	emitted atomic.Int64
	dropped atomic.Int64
	// inHand is how many events the writer is handing the sink now, which a stop whose grace runs out counts as
	// dropped, so the writer, once its sink returns, counts them no more
	inHand atomic.Int64
}

// NewRecorder is a recorder that hands its events to a sink and logs its counts to a logger, judging a visit that
// enters by the page of the crawler's rules, robots.txt at the address the host serves it, a crawler's.
func NewRecorder(sink Sink, logger *slog.Logger, crawlerRules string) *Recorder {
	return &Recorder{
		pending: make(chan Event, pendingCapacity), letterAskings: make(chan letterAsking), batches: make(chan []Event),
		sink: sink, logger: logger, visits: newVisits(crawlerRules), emitted: atomic.Int64{}, dropped: atomic.Int64{},
		inHand: atomic.Int64{},
	}
}

// letterAsking is a host's question whether a reader's letter, come at a moment, came too soon, and where Run puts the
// answer, which has room for it, so Run never waits to answer.
type letterAsking struct {
	key    visitKey
	moment time.Time
	answer chan bool
}

// Writing is what a letter's form says of how it was written, as the page's script says it: how long the form's page
// had been open, and whether the form came back filled, its fields holding text before any input on the page's load,
// as a reload restores them. A form posted with no script, and the TUI's, say neither.
type Writing struct {
	Open     time.Duration
	Restored bool
}

// LetterTooSoon is whether a letter, of the reader its event names, came sooner after their visit began than a person
// writes one, a bot's that posts straight after its first page: the minimum fill time against form spam, measured from
// the visit's start, as the server sees no form's steps on the web. What its form says is believed whatever the
// visit's age: a page open the least time at least, as a tab restored after the visit's gap says, whose page opens a
// new visit, and a form come back filled, as a reload says, which starts the page's time again. It is false where the
// reader has no visit open: on the web a reader back after the gap, or one not counted, has none, while a session over
// SSH has its visit whoever reads it. It is false too where Run does not take the question within
// longestLetterAsking, so a letter waits on the record no longer than that and is never withheld for its silence.
func (recorder *Recorder) LetterTooSoon(ctx context.Context, sending Event, said Writing) bool {
	key, keyed := keyOf(sending)
	if !keyed || said.Restored || said.Open >= leastWritingTime {
		return false
	}
	asking := letterAsking{key: key, moment: time.Now(), answer: make(chan bool, 1)}
	unanswered := time.NewTimer(longestLetterAsking)
	defer unanswered.Stop()
	select {
	case recorder.letterAskings <- asking:
		// Run answers in the same step that takes the question
		return <-asking.answer
	case <-unanswered.C:
		return false
	case <-ctx.Done():
		return false
	}
}

// Record takes an event at the moment it happens, or drops it, counted, where the events waiting fill the room.
func (recorder *Recorder) Record(event Event) {
	event.at = time.Now()
	select {
	case recorder.pending <- event:
	default:
		recorder.dropped.Add(1)
	}
}

// gathering is the batch Run gathers, and whether it is due to the writer: a second after its first event, or full.
type gathering struct {
	batch []Event
	due   bool
}

// Run gathers the events into batches, each stamped with its visit, and hands each to the writer until the context
// ends, a batch as it fills or a second after its first event came; it answers whether a letter came too soon as it
// is asked; each second it ends the visits a gap or a day's end has closed, and each minute it logs the counts. Then
// it ends every visit open, cutting those not yet closed, hands on what waits, for StopGrace at most, logs the counts a
// last time, and returns. It runs once.
//
// The batching tick ends the visits too, those closed a batch's second before it, so an act Record stamped before its
// visit closed, still waiting while a batch is handed on, finds the visit open; a visit's end comes two seconds late,
// more while the batch is full.
func (recorder *Recorder) Run(ctx context.Context) {
	written := make(chan struct{})
	go recorder.write(written)
	batching := time.NewTicker(batchInterval)
	defer batching.Stop()
	heartbeat := time.NewTicker(heartbeatInterval)
	defer heartbeat.Stop()
	gathered := gathering{batch: make([]Event, 0, largestBatch), due: false}
	for {
		select {
		case <-ctx.Done():
			recorder.drain(gathered.batch, written)
			return
		case event := <-gathered.room(recorder.pending):
			gathered.batch = recorder.visits.take(event, gathered.batch)
		case asking := <-recorder.letterAskings:
			gathered.batch = recorder.caughtUp(gathered.batch)
			asking.answer <- recorder.visits.letterTooSoon(asking.key, asking.moment)
		case gathered.handedTo(recorder.batches) <- gathered.batch:
			gathered = gathering{batch: make([]Event, 0, largestBatch), due: false}
		case <-batching.C:
			gathered.batch = recorder.visits.closeExpired(time.Now().Add(-batchInterval), gathered.batch)
			gathered.due = len(gathered.batch) > 0
		case <-heartbeat.C:
			recorder.beat()
		}
	}
}

// room is the channel of events waiting while the batch has room, and none, which never gives, while it is full.
func (gathered gathering) room(pending chan Event) chan Event {
	if !hasRoom(gathered.batch) {
		return nil
	}
	return pending
}

// handedTo is the writer's channel while the batch is due or full, and none, which never takes, otherwise.
func (gathered gathering) handedTo(batches chan []Event) chan []Event {
	if len(gathered.batch) == 0 || !gathered.due && hasRoom(gathered.batch) {
		return nil
	}
	return batches
}

// hasRoom is whether a batch has room for the most events taking one adds, so no batch grows past largestBatch.
func hasRoom(batch []Event) bool {
	return len(batch) <= largestBatch-mostEventsATake
}

// write hands each batch it is given to the sink until there are no more, then says so.
func (recorder *Recorder) write(written chan<- struct{}) {
	defer close(written)
	for batch := range recorder.batches {
		recorder.written(batch)
	}
}

// drain hands the writer the batch begun, every event still waiting and the end of every visit open, and waits for it
// to write them, until the grace runs out, counting as dropped those it could not hand and those the writer still
// holds; then it logs the counts. The writer ends once it has written what it was handed, however long its sink takes.
func (recorder *Recorder) drain(batch []Event, written <-chan struct{}) {
	grace := time.NewTimer(StopGrace)
	defer grace.Stop()
	defer recorder.beat()
	waiting := recorder.visits.closeAll(time.Now(), recorder.withWaiting(batch))
	for len(waiting) > 0 {
		next := waiting[:min(len(waiting), largestBatch)]
		select {
		case recorder.batches <- next:
			waiting = waiting[len(next):]
		case <-grace.C:
			recorder.dropped.Add(int64(len(waiting)) + recorder.inHand.Swap(0))
			close(recorder.batches)
			return
		}
	}
	close(recorder.batches)
	select {
	case <-written:
	case <-grace.C:
		recorder.dropped.Add(recorder.inHand.Swap(0))
	}
}

// caughtUp is a batch with the events waiting added while it has room, each stamped with its visit, so a question
// about a visit sees every act recorded before it: a page read just before a letter, still waiting, opens its visit
// first. A batch full while the sink stalls leaves the rest waiting, and the question is answered from what was taken.
func (recorder *Recorder) caughtUp(batch []Event) []Event {
	for hasRoom(batch) {
		select {
		case event := <-recorder.pending:
			batch = recorder.visits.take(event, batch)
		default:
			return batch
		}
	}
	return batch
}

// withWaiting is a batch with every event still waiting added, each stamped with its visit.
func (recorder *Recorder) withWaiting(batch []Event) []Event {
	for {
		select {
		case event := <-recorder.pending:
			batch = recorder.visits.take(event, batch)
		default:
			return batch
		}
	}
}

// written hands a batch to the sink, each event named first, and counts it as emitted or, where the sink refuses it,
// dropped; a batch a stop has counted as dropped already, its grace run out while the sink held it, it counts no more.
func (recorder *Recorder) written(batch []Event) {
	for place := range batch {
		batch[place].id = rand.Text()
	}
	recorder.inHand.Store(int64(len(batch)))
	err := recorder.sink.Write(batch)
	held := recorder.inHand.Swap(0)
	if err != nil {
		recorder.logger.Warn(sinkFaultLog, errorKey, err, eventCountKey, len(batch))
		recorder.dropped.Add(held)
		return
	}
	recorder.emitted.Add(held)
}

// beat logs how many events the sink took, how many were dropped and how many acts found no room for a visit since it
// last logged, and counts again from none.
func (recorder *Recorder) beat() {
	recorder.logger.Info(heartbeatLog, emittedKey, recorder.emitted.Swap(0), droppedKey, recorder.dropped.Swap(0),
		crowdedOutKey, recorder.visits.crowdedOutCounted())
}
