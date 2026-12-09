package events

import (
	"crypto/rand"
	"time"
)

// How long a visit waits for its reader's next act before it closes: half an hour, the common convention, as Google
// Analytics keeps it
const visitGap = 30 * time.Minute

// A day from midnight UTC, at whose end a visit closes: the web names its readers anew then
const visitDay = 24 * time.Hour

// The most visits open at once, past which a new reader opens none: a visit holds its first event and at most
// mostStepsKept moments, some 3 KB, so about 12 MB at most, where a half hour brings the site a dozen readers
const mostOpenVisits = 4096

// The most steps a visit keeps the moments of, past which it counts them alone and is a bot: more than a person reads
// of the site in one visit, the résumé's every tab and every post many times over; 100 moments are 2.4 KB
const mostStepsKept = 100

// A run of steps no person reads at: five pages within four seconds, under a second a page, where the bots that name
// themselves browsers read ten a second
const (
	paceRun  = 5
	paceSpan = 4 * time.Second
)

// The least time a person takes from their visit's start to a letter sent, on its quickest way: the contact page
// entered straight, its form open with every question at once, the mail taken from the browser's offer, the message
// field chosen, the message pasted, Send; four presses, the optional questions left blank. The Dialog asks more: one
// press to open it and one Next for each of its four questions. Before each press what to press is read, some 600 ms,
// a choice reaction's time. A bot that posts straight after its first page sends within a second.
const (
	leastPresses     = 4
	leastPressTime   = 600 * time.Millisecond
	leastWritingTime = leastPresses * leastPressTime
)

// The statuses of a file sent, whole or in part, as against one the reader's cache holds already
const (
	firstSent = 200
	lastSent  = 299
)

// visitKey is whose a visit is: on the web the reader's name for the day, over SSH the session, each on its face, so
// no visit spans two faces.
type visitKey struct {
	face Face
	name string
}

// visit is one reader's run of acts on one face, from the act that opened it to its last. take counts its opening act
// as it opens it, before anything reads it, so no visit is left open without a closing.
type visit struct {
	id string
	// opening is the event that opened it, whose envelope its end carries
	opening  Event
	entry    string
	exit     string
	firstAct time.Time
	lastAct  time.Time
	// dayEnd is the end of the UTC day it opened in
	dayEnd time.Time
	// closes is when it closes if no act comes first: a gap after its last act, or its day's end
	closes      time.Time
	stepMoments []time.Time
	steps       int
	letterSent  bool
	// letterWithheld is whether a letter of the visit's was judged a bot's
	letterWithheld bool
}

// visits are the visits open, held by the recorder's Run alone, which takes every event through them: no lock, and no
// event reaches them but one the recorder took.
type visits struct {
	byReader map[visitKey]*visit
	// crowdedOut counts, since the heartbeat last asked, the acts that would have opened a visit while mostOpenVisits
	// were open
	crowdedOut int64
	// crawlerRules is the address of the file a crawler reads first to learn what it may read, robots.txt (RFC 9309):
	// no browser asks for it, and a person curious to read it has most likely read a page of the site first
	crawlerRules string
}

// newVisits are no visits open, which judge a visit entering by the crawler's rules at an address a crawler's.
func newVisits(crawlerRules string) visits {
	return visits{byReader: make(map[visitKey]*visit), crowdedOut: 0, crawlerRules: crawlerRules}
}

// act is what an event does to its reader's visit.
type act int

const (
	// actOther extends a visit open, and opens none
	actOther act = iota
	// actStep is a page read or a file fetched, a step of the visit, which opens one where none is open
	actStep
	// actOpening is a session's opening over SSH, written just before its first page, which opens a visit too
	actOpening
	// actLetter is a letter sent in the visit
	actLetter
	// actWithheld is a letter of the visit's withheld as a bot's
	actWithheld
	// actLeaving is a session's close, which closes its visit at once
	actLeaving
)

// actOf is what an event of a detail does to its reader's visit.
func actOf(detail Detail) act {
	switch typed := detail.(type) {
	case PageView:
		return stepIf(!typed.Prefetch)
	case Request:
		return stepIf(typed.Answer == AnswerFile && typed.Status >= firstSent && typed.Status <= lastSent && !typed.Prefetch)
	case LetterSent:
		return actLetter
	case LetterWithheld:
		return actWithheld
	case SessionOpen:
		return actOpening
	case SessionClose:
		return actLeaving
	case CommandRun, SearchRun, FormStep, Copy, ThemeSet, visitEnd:
		return actOther
	}
	return actOther
}

// stepIf is a step where the reader saw what the event names, and any other act where not.
func stepIf(seen bool) act {
	if seen {
		return actStep
	}
	return actOther
}

// opens is whether the act opens a visit where its reader has none open.
func (acted act) opens() bool {
	return acted == actStep || acted == actOpening
}

// keyOf is whose visit an event belongs to, and none where it names no reader: a reader of the web who asked not to
// be counted has no name, while a session over SSH is one visit whoever reads it.
func keyOf(event Event) (visitKey, bool) {
	var name string
	switch event.Face {
	case FaceWeb:
		name = event.Visitor.ID
	case FaceSSH:
		name = event.Session
	}
	return visitKey{face: event.Face, name: name}, name != ""
}

// take adds an event to a batch, stamped with whether it is a step and with its reader's visit: the visit a gap or its
// day's end has closed by the event's moment ended first, a visit opened where the event opens one, and the visit a
// session's close ends ended after it.
func (visits *visits) take(event Event, batch []Event) []Event {
	acted := actOf(event.Detail)
	event.step = acted == actStep
	key, keyed := keyOf(event)
	if !keyed {
		return append(batch, event)
	}
	current, isOpen := visits.byReader[key]
	if isOpen && current.expired(event.at) {
		batch = append(batch, visits.closed(key, current.closes, false))
		isOpen = false
	}
	if !isOpen && acted.opens() {
		current, isOpen = visits.opened(key, event)
	}
	if !isOpen {
		return append(batch, event)
	}
	event.visit = current.id
	current.took(event, acted)
	batch = append(batch, event)
	if acted == actLeaving {
		batch = append(batch, visits.closed(key, event.at, false))
	}
	return batch
}

// opened is the visit an event opens for its reader, and none, counted, where mostOpenVisits are open.
func (visits *visits) opened(key visitKey, event Event) (*visit, bool) {
	if len(visits.byReader) >= mostOpenVisits {
		visits.crowdedOut++
		return nil, false
	}
	started := &visit{
		id: rand.Text(), opening: event, entry: "", exit: "", firstAct: event.at, lastAct: time.Time{},
		dayEnd: event.at.UTC().Truncate(visitDay).Add(visitDay), closes: time.Time{}, stepMoments: nil, steps: 0,
		letterSent: false, letterWithheld: false,
	}
	visits.byReader[key] = started
	return started, true
}

// closeExpired adds to a batch the end of each visit a gap or its day's end has closed by a moment, while the batch
// has room: a visit closed later waits for the next look. A look reads every visit open, at most mostOpenVisits a
// second, where a queue ordered by closing would be reordered at every act.
func (visits *visits) closeExpired(moment time.Time, batch []Event) []Event {
	for key, current := range visits.byReader {
		if !hasRoom(batch) {
			break
		}
		if current.expired(moment) {
			batch = append(batch, visits.closed(key, current.closes, false))
		}
	}
	return batch
}

// closeAll adds to a batch the end of every visit open as the site stops at a moment: one a gap or its day's end has
// closed by then, at its own closing; any other cut at the moment.
func (visits *visits) closeAll(moment time.Time, batch []Event) []Event {
	for key, current := range visits.byReader {
		if current.expired(moment) {
			batch = append(batch, visits.closed(key, current.closes, false))
			continue
		}
		batch = append(batch, visits.closed(key, moment, true))
	}
	return batch
}

// closed is the end of a reader's visit at a moment, which is open no more.
func (visits *visits) closed(key visitKey, moment time.Time, cut bool) Event {
	ending := visits.byReader[key]
	delete(visits.byReader, key)
	return ending.ended(moment, cut, visits.crawlerRules)
}

// letterTooSoon is whether a reader's letter, come at a moment, came sooner after their visit began than a person
// writes one: never where they have no visit open at that moment, as a reader back after the gap has none, nor where
// their visit opened after it, by a page read once the letter came, which a late question finds already taken.
func (visits *visits) letterTooSoon(key visitKey, moment time.Time) bool {
	current, isOpen := visits.byReader[key]
	begunBy := isOpen && !current.firstAct.After(moment) && !current.expired(moment)
	return begunBy && moment.Sub(current.firstAct) < leastWritingTime
}

// crowdedOutCounted is how many acts found no room for a visit since it was last asked, and counts again from none.
func (visits *visits) crowdedOutCounted() int64 {
	counted := visits.crowdedOut
	visits.crowdedOut = 0
	return counted
}

// took counts an act of the visit's: when it came, so that it closes a gap after it or at its day's end before that,
// and what it was.
func (current *visit) took(event Event, acted act) {
	current.lastAct = event.at
	current.closes = current.dayEnd
	if gapEnd := event.at.Add(visitGap); gapEnd.Before(current.dayEnd) {
		current.closes = gapEnd
	}
	switch acted {
	case actStep:
		current.stepped(event)
	case actLetter:
		current.letterSent = true
	case actWithheld:
		current.letterWithheld = true
	case actOther, actOpening, actLeaving:
	}
}

// stepped counts a step: the page it entered by where it is the first, the page it is on now, and its moment, where
// the visit keeps room for one. Its pages are cut as a line cuts the envelope's, since the line writes a detail as is.
func (current *visit) stepped(event Event) {
	page := bounded(event.Page)
	if current.steps == 0 {
		current.entry = page
	}
	current.exit = page
	current.steps++
	if len(current.stepMoments) < mostStepsKept {
		current.stepMoments = append(current.stepMoments, event.at)
	}
}

// expired is whether the visit has closed by a moment.
func (current *visit) expired(moment time.Time) bool {
	return !moment.Before(current.closes)
}

// ended is the event that ends the visit at a moment: of its opening event's envelope, with no reader's name and no
// page, and what the visit came to, judged by the address of the crawler's rules.
func (current *visit) ended(moment time.Time, cut bool, crawlerRules string) Event {
	opening, judgement := current.opening, current.judged(crawlerRules)
	return Event{
		Face: opening.Face, Format: opening.Format, Page: "", PageKind: "", OwnAddress: false, Language: opening.Language, Referrer: opening.Referrer,
		Campaign: opening.Campaign, Session: "",
		Visitor: Visitor{ID: "", Place: opening.Visitor.Place, Network: opening.Visitor.Network, Agent: opening.Visitor.Agent},
		Detail: visitEnd{
			Start: current.firstAct.UTC(), End: current.lastAct.UTC(), Entry: current.entry, Exit: current.exit,
			Steps: current.steps, Seconds: int64(current.lastAct.Sub(current.firstAct) / time.Second),
			LetterSent: current.letterSent, Cut: cut, Verdict: judgement.verdict, Reason: judgement.reason,
		},
		at: moment, visit: current.id, step: false, id: "",
	}
}

// judgement is what a visit is judged, and why.
type judgement struct {
	verdict verdict
	reason  reason
}

// judged is what a visit is judged by its own facts alone, so it can be judged again from its stored events: its
// opening event's face, agent, network, referrer and campaign, its entry, the moments of its steps and how many they
// were, and whether it sent a letter or had one withheld. An agent that is no person reading makes it a bot, and on any
// face so does a letter withheld as a bot's; on the web, where a step is a request, so do more steps than a person
// reads, a pace no person reads at, an entry by the crawler's rules, or a browser in a hosting provider's network;
// otherwise its agent says whether a person read it.
func (current *visit) judged(crawlerRules string) judgement {
	opening := current.opening
	byAgent := agentVerdict(opening.Visitor.Agent.Kind)
	switch {
	case byAgent == verdictBot:
		return judgement{verdict: byAgent, reason: reasonAgent}
	case current.letterWithheld:
		return judgement{verdict: verdictBot, reason: reasonLetter}
	case !pacedByRequests(opening.Face):
		return judgement{verdict: byAgent, reason: reasonAgent}
	case current.steps > mostStepsKept:
		return judgement{verdict: verdictBot, reason: reasonSteps}
	case fasterThanReading(current.stepMoments):
		return judgement{verdict: verdictBot, reason: reasonPace}
	case current.entry == crawlerRules:
		return judgement{verdict: verdictBot, reason: reasonRobots}
	case opening.Visitor.Agent.Kind == AgentBrowser && opening.Visitor.Network.Kind == NetworkHosting:
		return judgement{verdict: current.hostedBrowserVerdict(), reason: reasonNetwork}
	default:
		return judgement{verdict: byAgent, reason: reasonAgent}
	}
}

// hostedBrowserVerdict is what a browser in a hosting provider's network says of who reads with it: a bot, which runs
// there, unless the visit bears a sign of a person behind a VPN, whose exit is such a network: another site sent it,
// or a page of this one, as a reader back after a gap comes, a campaign's link brought it, or it sent a letter. Then
// the site cannot tell, as a bot may name a site or a campaign it never came from.
func (current *visit) hostedBrowserVerdict() verdict {
	opening := current.opening
	referred := opening.Referrer.Host != "" || opening.Referrer.Page != ""
	campaigned := opening.Campaign.Source != "" || opening.Campaign.Medium != "" || opening.Campaign.Name != ""
	if referred || campaigned || current.letterSent {
		return verdictUnknown
	}
	return verdictBot
}

// agentVerdict is what an agent's kind says of who reads with it: a person in a browser or a terminal, a bot in any
// agent no person reads with, and nothing of an unknown one.
func agentVerdict(kind AgentKind) verdict {
	switch kind {
	case AgentBrowser, AgentTerminal:
		return verdictHuman
	case AgentFeed, AgentSearchCrawler, AgentTrainingCrawler, AgentAssistant, AgentPreview, AgentMonitor, AgentLibrary,
		AgentAutomation:
		return verdictBot
	case AgentUnknown:
		return verdictUnknown
	}
	return verdictUnknown
}

// pacedByRequests is whether a face's steps come as its reader asks for pages, so their pace and number tell a person
// from a bot: not over SSH, where a step is a key press, which a person sends faster than any page is read.
func pacedByRequests(face Face) bool {
	switch face {
	case FaceWeb:
		return true
	case FaceSSH:
		return false
	}
	return false
}

// fasterThanReading is whether any run of paceRun steps came within paceSpan.
func fasterThanReading(stepMoments []time.Time) bool {
	for first := 0; first+paceRun <= len(stepMoments); first++ {
		if stepMoments[first+paceRun-1].Sub(stepMoments[first]) < paceSpan {
			return true
		}
	}
	return false
}
