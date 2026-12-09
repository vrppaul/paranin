package events

import (
	"strconv"
	"time"
)

// Detail is what an event says beyond the envelope every event shares, one type for each event's name; a change to
// what a type holds that a collector reads otherwise raises its schema's number.
//
//sumtype:decl
type Detail interface {
	named() name
}

// name is an event's name, as a collector tells events apart by, and the number of its detail's schema.
type name struct {
	event  string
	schema int
}

// PageView is a page read: on the web a page sent whole, on SSH a tab or a page shown. Prefetch marks a page a
// browser fetched ahead, which its reader may never see. Took is how long the web took to answer it; a page shown over
// SSH answers no request, so it has none, and its line leaves the key out rather than write a zero read as instant.
type PageView struct {
	Prefetch bool       `json:"prefetch"`
	Took     AnswerTime `json:"took_us,omitzero"`
}

// Request is any other answer of the web, by its status and what it answered with, and how long it took: a page asked
// for its head alone, a file the site serves, a feed, a card, the CV, robots.txt or the sitemap, by its path in the
// envelope; a move by its kind and the page of the site's own it concerns, where there is one; a 404 by no path,
// since a path the site does not serve is the asker's own text. A line leaves the move out of any other answer, so a
// move that says none was written before the record said it.
type Request struct {
	Status   int        `json:"status"`
	Answer   Answer     `json:"answer"`
	Move     Move       `json:"move,omitempty"`
	Prefetch bool       `json:"prefetch"`
	Took     AnswerTime `json:"took_us"`
}

// AnswerTime is how long the web took to answer a request, from its handler taking the request to the answer written.
type AnswerTime time.Duration

// The base a line writes an answer's microseconds in
const decimalBase = 10

// MarshalJSON writes the time in whole microseconds.
func (took AnswerTime) MarshalJSON() ([]byte, error) {
	return strconv.AppendInt(nil, time.Duration(took).Microseconds(), decimalBase), nil
}

// Answer is what the web answered a request with.
type Answer string

const (
	AnswerHead    Answer = "head"
	AnswerFile    Answer = "file"
	AnswerMoved   Answer = "moved"
	AnswerMissing Answer = "missing"
)

// Move is why the web sent a request on to another address: a browser that came by plain http, sent to https at the
// same path, or a known address, sent to the page it names now; none for an answer that is no move.
type Move string

const (
	MoveNone    Move = ""
	MoveHTTPS   Move = "https"
	MoveAddress Move = "address"
)

// LetterSent is a letter the inbox took, written on the web's contact page or in the TUI's form.
type LetterSent struct{}

// LetterWithheld is a letter the host judged a bot's and kept from the inbox, by why: its sender was answered as if it
// were taken, and it reaches the owner nowhere but here. Its words are kept nowhere, as no letter's are.
type LetterWithheld struct {
	Reason Withholding `json:"reason"`
}

// Withholding is why a letter is judged a bot's: it filled the field no reader sees (letter.TrapName), or it came
// sooner after its reader's visit began than a person writes one (Recorder.LetterTooSoon); none where it goes on.
type Withholding string

const (
	WithheldNone    Withholding = ""
	WithheldTrap    Withholding = "trap"
	WithheldTooSoon Withholding = "too_soon"
)

// SessionOpen is a session over SSH opened on its first page, in a terminal of a size, in cells.
type SessionOpen struct {
	Columns int `json:"columns"`
	Rows    int `json:"rows"`
}

// SessionClose is a session over SSH ended: how long it lasted, in whole seconds, and how many pages it showed.
type SessionClose struct {
	LastedSeconds int64 `json:"lasted_seconds"`
	Pages         int   `json:"pages"`
}

// CommandRun is a line run on the TUI's command line, by the command it ran, never what was typed.
type CommandRun struct {
	Command Command `json:"command"`
}

// Command is what a line of the TUI's command line ran: a command by its own name, a place gone to, or nothing known.
type Command string

const (
	CommandQuit    Command = "quit"
	CommandQuitAll Command = "quit_all"
	CommandEdit    Command = "edit"
	CommandHelp    Command = "help"
	CommandHire    Command = "hire"
	CommandPlace   Command = "place"
	CommandUnknown Command = "unknown"
)

// SearchRun is a search run in the TUI, by how much it found, never what was searched for.
type SearchRun struct {
	Found Found `json:"found"`
}

// FormStep is a step of the TUI's form: opened, a question asked, by its field, sent on, or closed.
type FormStep struct {
	Step  Step   `json:"step"`
	Field string `json:"field,omitempty"`
}

// Step is a step of the TUI's form.
type Step string

const (
	StepOpened  Step = "opened"
	StepAsked   Step = "asked"
	StepSending Step = "sending"
	StepClosed  Step = "closed"
)

// Copy is a value copied in the TUI, or a copy that found none, never the value.
type Copy struct {
	Copied bool `json:"copied"`
}

// ThemeSet is the theme a terminal said it shows, light or dark.
type ThemeSet struct {
	Theme Theme `json:"theme"`
}

// Theme is a terminal's theme.
type Theme string

const (
	ThemeLight Theme = "light"
	ThemeDark  Theme = "dark"
)

// visitEnd is what a visit came to, written as it closes; only the recorder writes one, so the type is the package's.
type visitEnd struct {
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
	Entry      string    `json:"entry"`
	Exit       string    `json:"exit"`
	Steps      int       `json:"steps"`
	Seconds    int64     `json:"seconds"`
	LetterSent bool      `json:"letter_sent"`
	Cut        bool      `json:"cut"`
	Verdict    verdict   `json:"verdict"`
	Reason     reason    `json:"reason"`
}

// verdict is whether a person read a visit, a bot, or the site cannot tell.
type verdict string

const (
	verdictHuman   verdict = "human"
	verdictBot     verdict = "bot"
	verdictUnknown verdict = "unknown"
)

// reason is what a verdict rests on: the agent read with, the pace of the steps, how many they were, the visit's entry
// by robots.txt, the network its browser came through, or a letter of the visit's withheld as a bot's.
type reason string

const (
	reasonAgent   reason = "agent"
	reasonPace    reason = "pace"
	reasonSteps   reason = "steps"
	reasonRobots  reason = "robots"
	reasonNetwork reason = "network"
	reasonLetter  reason = "letter"
)

// The names of the events and the numbers of their schemas
const (
	firstSchema = 1
	// secondSchema is a page read's and a request's, which the answer time raised
	secondSchema         = 2
	pageViewName         = "page.view"
	requestName          = "request"
	letterSentName       = "letter.sent"
	letterWithheldName   = "letter.withheld"
	sessionOpenName      = "session.open"
	sessionCloseName     = "session.close"
	commandRunName       = "command.run"
	searchRunName        = "search.run"
	formStepName         = "form.step"
	copyName             = "copy"
	themeSetName         = "theme.set"
	visitEndName         = "visit.end"
	pageViewSchema       = secondSchema
	requestSchema        = secondSchema
	letterSentSchema     = firstSchema
	letterWithheldSchema = firstSchema
	sessionOpenSchema    = firstSchema
	sessionCloseSchema   = firstSchema
	commandRunSchema     = firstSchema
	searchRunSchema      = firstSchema
	formStepSchema       = firstSchema
	copySchema           = firstSchema
	themeSetSchema       = firstSchema
	visitEndSchema       = firstSchema
)

func (PageView) named() name   { return name{event: pageViewName, schema: pageViewSchema} }
func (Request) named() name    { return name{event: requestName, schema: requestSchema} }
func (LetterSent) named() name { return name{event: letterSentName, schema: letterSentSchema} }
func (LetterWithheld) named() name {
	return name{event: letterWithheldName, schema: letterWithheldSchema}
}
func (SessionOpen) named() name  { return name{event: sessionOpenName, schema: sessionOpenSchema} }
func (SessionClose) named() name { return name{event: sessionCloseName, schema: sessionCloseSchema} }
func (CommandRun) named() name   { return name{event: commandRunName, schema: commandRunSchema} }
func (SearchRun) named() name    { return name{event: searchRunName, schema: searchRunSchema} }
func (FormStep) named() name     { return name{event: formStepName, schema: formStepSchema} }
func (Copy) named() name         { return name{event: copyName, schema: copySchema} }
func (ThemeSet) named() name     { return name{event: themeSetName, schema: themeSetSchema} }
func (visitEnd) named() name     { return name{event: visitEndName, schema: visitEndSchema} }

// Found is how much a search found, as a few bands, so the count never hints at what was searched for.
type Found string

const (
	FoundNone Found = "none"
	FoundOne  Found = "one"
	FoundFew  Found = "few"
	FoundMany Found = "many"
)

// The most matches a search finds that count as few; past it they are many
const mostFew = 9

// FoundOf is the band a count of matches falls in.
func FoundOf(count int) Found {
	switch {
	case count <= 0:
		return FoundNone
	case count == 1:
		return FoundOne
	case count <= mostFew:
		return FoundFew
	default:
		return FoundMany
	}
}
