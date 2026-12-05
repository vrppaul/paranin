package document

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// Block is one kind of block of a document.
//
//sumtype:decl
type Block interface {
	block()
}

// Section is a titled part of a document.
type Section struct {
	Title []Span
	// Name is the section's anchor on every face, which a link and the command line reach it by inside its page: a
	// post's heading's, unique on its page, and a series' group's, the series' name; none where nothing reaches it
	Name   string
	Blocks []Block
}

// Paragraph is a run of text.
type Paragraph struct {
	Spans []Span
}

// Table is rows of cells, each column one kind of value, under a header that names each column where the table has
// one: a post's table may. A row's first cell names the row.
type Table struct {
	// Header is the row naming the columns; a row of no cells where the table has none
	Header Row
	Rows   []Row
}

// Row is one row of a table.
type Row struct {
	Cells []Cell
}

// Cell is one cell of a row, words read as the text around them; the first cell's look is the Table's own rule.
type Cell struct {
	Spans []Span
}

// CodeBlock is text shown as it is, line for line: a post's code. Its runs hold the text whole by kind of word, so a
// face colours a kind and never reads a language.
type CodeBlock struct {
	// Language is what the code is written in, as its author names it: "go"; none where the author names none
	Language string
	Runs     []CodeRun
}

// CodeRun is a run of a code block's text, every word of it one kind.
type CodeRun struct {
	Kind CodeKind
	Text string
}

// CodeKind is the kind of word a run of code holds, as a reader of code tells words apart.
type CodeKind int

const (
	// The zero kind names none
	_ CodeKind = iota
	// CodePlain is a word of no kind below, a name a program gives among them, and the space between words
	CodePlain
	// CodeKeyword is a word of the language itself: func, return
	CodeKeyword
	// CodeString is text written into the code, in its quotes
	CodeString
	// CodeNumber is a number, or a constant the language names: 2, true, nil
	CodeNumber
	// CodeFunction is a function's name, or a key of data, as YAML's, which names what follows it as a function does
	CodeFunction
	// CodeType is the name of a type: int, string
	CodeType
	// CodeBuiltin is a function the language comes with: len
	CodeBuiltin
	// CodeOperator is a sign that works on values: *, :=
	CodeOperator
	// CodeVariable is a variable a language marks as one, as a shell's $HOME
	CodeVariable
	// CodeComment is words for the reader that the program skips
	CodeComment
	// CodePunctuation is a sign that holds the code's parts apart or together: brackets, a comma
	CodePunctuation
	// CodeInserted is a line a diff adds
	CodeInserted
	// CodeDeleted is a line a diff takes away
	CodeDeleted
)

// Text is the code whole, its runs joined: what a reader copies, and what a face that colours nothing writes.
func (block CodeBlock) Text() string {
	var builder strings.Builder
	for _, run := range block.Runs {
		builder.WriteString(run.Text)
	}
	return builder.String()
}

// List is items one after another, numbered from its start where it is in order: a post's list.
type List struct {
	Ordered bool
	// Start is the first item's number in a list in order; 0 in one that is not
	Start int
	// Tight is whether the list is written with no blank line between its items, which a face that keeps the
	// source's paragraphs writes as the source did
	Tight bool
	Items []Item
}

// What ends an item's number in a list in order, as a face writes it: 3.
const numberEnd = "."

// Number is an item's number as a face writes it in a list in order, by the item's place, counted from the list's
// start: 3.
func (list List) Number(index int) string {
	return strconv.Itoa(list.Start+index) + numberEnd
}

// Item is one item of a list, holding blocks as a section does: a paragraph, or more, a list nested in it among them.
type Item struct {
	Blocks []Block
}

// Quote is blocks a post quotes from someone else. Where the quote folds, Blocks are what stands before the fold, which
// a face shows, Folded what stands in it, which a face that can folds until the reader opens it, and Tail what stands
// after the fold's end, which a face shows again; a face that cannot fold shows the whole, Blocks, Folded, then Tail.
// Folded is none where the quote has no fold, and Tail none where the fold runs to the quote's end.
type Quote struct {
	Blocks []Block
	Folded []Block
	Tail   []Block
	// Fold names the fold among the post's anchors, which a face that lets the reader open it knows it by; none where
	// the quote has no fold
	Fold string
}

// Whole is every block of the quote in its order, the part a fold hides among them.
//
//wrapper:names the whole quote, which every face that cannot fold draws by, so none lists the three parts itself
func (quote Quote) Whole() []Block {
	return slices.Concat(quote.Blocks, quote.Folded, quote.Tail)
}

// Pause is a turn a post takes inside a part, which no heading names: a thematic break.
type Pause struct{}

// Figure is a picture a post shows as a block of its own: its file, served beside the post; its alt text, which stands
// for it wherever it is not seen; its caption, none where it has none; and its size in pixels, by which a page keeps
// its room before it comes.
type Figure struct {
	Picture File
	Alt     string
	Caption string
	Width   int
	Height  int
}

// Widget is an island a post shows as a block of its own: the component it names; its alt text, which stands for it
// wherever it does not run; its caption, none where it has none; its props, which the island hands the component;
// and the live one, the post's page at the widget's anchor, which every face that runs no island leads to.
type Widget struct {
	Name    string
	Alt     string
	Caption string
	// Props are a JSON object of the props the post writes, in their written order, but its alt text and caption: as
	// JSON, since each widget's own types are the page's (docs/FOUNDATION.md §5.4, Layout of a post)
	Props json.RawMessage
	Live  Anchor
}

// Diagram is a sequence diagram a post shows as a block of its own: who talks to whom, and in what order.
type Diagram struct {
	// Alt is the words that stand for the diagram wherever it is not drawn: a feed, a screen reader
	Alt string
	// Caption is the line under the diagram; none where it has none
	Caption string
	Drawing
	// Live is the post's page at the diagram's anchor, which a face that draws no diagram leads to
	Live Anchor
}

// Drawing is what a sequence diagram says: a diagram's, and a comparison's variant's, which has no alt text, caption
// or anchor of its own. Each face lays it out for the room it has, by compose.
type Drawing struct {
	// Participants are those who talk, in their order across
	Participants []Participant
	// Boxes are the boxes round some of the participants, in their order across
	Boxes []Box
	// Messages are what the participants say, in their order down
	Messages []Message
}

// Participant is one who talks in a diagram.
type Participant struct {
	// ID is what the diagram's messages name the participant by
	ID   string
	Name string
	// Ours is whether the participant is the post's author's own part, which a face sets apart
	Ours bool
}

// Box is a box round participants of a diagram that stand next to each other, which a face draws as a frame: its name,
// and the ids of the first and the last participant it holds.
type Box struct {
	Name  string
	First string
	Last  string
}

// Message is what one participant of a diagram says to another, or to itself.
type Message struct {
	// From and To are the ids of the participants the message leaves and reaches
	From  string
	To    string
	Label string
	// New is whether the message is what this diagram adds to the one before it, which a face sets apart
	New bool
	// Refused is whether the message is a refusal, which a face sets apart in the colour of what went wrong
	Refused bool
}

// Chart is a chart of parts and what passes between them a post shows as a block of its own: its parts in a chain, in
// their order, each edge joining a part to the next, a part to itself, or, once, the last part back to the first, the
// step it is told by its kind. Each face lays it out for the room it has, by compose.
type Chart struct {
	// Alt is the words that stand for the chart wherever it is not drawn: a feed, a screen reader
	Alt string
	// Caption is the line under the chart; none where it has none
	Caption string
	Parts   []ChartPart
	// Edges are what passes between the parts, in the order the author writes them
	Edges []ChartEdge
	// Live is the post's page at the chart's anchor, which a face that draws no chart leads to
	Live Anchor
}

// ChartPart is one part of a chart, in its place along the chain.
type ChartPart struct {
	// ID is what the chart's edges name the part by
	ID   string
	Name string
	// Ours is whether the part is the post's author's own, which a face sets apart
	Ours bool
}

// ChartEdge is what passes from one part of a chart to another, or to itself.
type ChartEdge struct {
	// From and To are the ids of the parts the edge leaves and reaches
	From string
	To   string
	// Label is what passes; none where the arrow has none
	Label string
	Kind  ChartEdgeKind
}

// ChartEdgeKind is the step of a chart's chain an edge is, by the places of its parts along it.
type ChartEdgeKind int

const (
	// The zero kind names none
	_ ChartEdgeKind = iota
	// ChartStep goes from a part to the next
	ChartStep
	// ChartLoop goes from a part to itself
	ChartLoop
	// ChartReturn goes from the last part back to the first
	ChartReturn
)

// Card is the approval card a human sees before an agent's payment, a post shows as a block of its own: who asks and
// the state of the domain's signature, what the payment is for, its amount and its payee, a checkbox, what the card
// shows at its foot, and its alt text, which stands for it wherever it is not drawn.
type Card struct {
	// Domain is who asks for the payment
	Domain    string
	Signature SignatureState
	// Registry is whether the payee stands in a registry of trusted payees; none where the card names no state
	Registry RegistryState
	// Item is what the payment is for; none where the card names none
	Item string
	// Amount is written as the author writes it; none where the card shows none
	Amount string
	Payee  string
	// Note stands under the payee; none where the card has none
	Note string
	// Tick is a checkbox's words, none where the card has no checkbox, and Ticked whether it is ticked
	Tick   string
	Ticked bool
	// Foot is what the card shows at its foot; nil where it shows nothing there
	Foot    CardFoot
	Alt     string
	Caption string
	// Live is the post's page at the card's anchor, which a face that draws no card leads to
	Live Anchor
}

// SignatureState is the state of the domain's signature a card shows.
type SignatureState int

const (
	// The zero state names none
	_ SignatureState = iota
	// SignatureOK is a signature that holds
	SignatureOK
	// SignatureFailed is a signature that does not match the domain
	SignatureFailed
	// SignatureNone is a domain that signs nothing
	SignatureNone
)

// RegistryState is whether the payee of a card stands in a registry of trusted payees.
type RegistryState int

const (
	// RegistryNone is a card that names no state, which draws no mark
	RegistryNone RegistryState = iota
	// RegistryListed is a payee the registry holds
	RegistryListed
	// RegistryUnlisted is a payee the registry does not hold
	RegistryUnlisted
)

// CardFoot is what a card shows at its foot, one of its kinds.
//
//sumtype:decl
type CardFoot interface {
	cardFoot()
}

// CardActions are the buttons a card offers, in the author's order.
type CardActions struct {
	Actions []CardAction
}

// CardAction is a button a card offers.
type CardAction int

const (
	// The zero action names none
	_ CardAction = iota
	// ActionConfirm lets the payment go
	ActionConfirm
	// ActionDecline stops it
	ActionDecline
)

// CardOutcome is what a human did with a card, and when, as the author writes the time; none where the card writes
// none.
type CardOutcome struct {
	Kind OutcomeKind
	At   string
}

// OutcomeKind is what a human did with a card.
type OutcomeKind int

const (
	// The zero kind names none
	_ OutcomeKind = iota
	// OutcomeConfirmed is a payment let go
	OutcomeConfirmed
	// OutcomeDeclined is a payment stopped
	OutcomeDeclined
)

// Compare is the sequence diagrams of two variants a post shows side by side, above the table that compares
// them: its alt text, which stands for it wherever it is not drawn, its caption, its variants and the table.
type Compare struct {
	Alt      string
	Caption  string
	Variants []Variant
	Table    Table
	// Live is the post's page at the comparison's anchor, which a face that draws no comparison leads to
	Live Anchor
}

// Variant is one way a comparison compares: its title and its drawing.
type Variant struct {
	Title string
	Drawing
}

// Facts is a list of labels and their values, of a kind a face finds them by, not by their place.
type Facts struct {
	Kind FactsKind
	List []Fact
}

// FactsKind is what a list of facts tells.
type FactsKind int

const (
	// The zero kind names none
	_ FactsKind = iota
	// FactsDetails are details of what the document is about: the author's facts, the languages they speak
	FactsDetails
	// FactsWays are the ways to reach the author, the mail first, which a face shows where it chooses
	FactsWays
)

// Experience is the author's work as one, the experience tab's (DESIGN.md, ExperienceHead and Position), or the CV's
// roles: its head, then each role in the profile's order, newest first, then its end.
type Experience struct {
	Head  ExperienceHead
	Roles []Entry
	// End is where the experience's reader goes next; none where the roles end the part, as on the CV
	End *ExperienceEnd
}

// ExperienceEnd is where the experience's reader goes next (DESIGN.md, ExperienceEnd), which a text face leaves out.
type ExperienceEnd struct {
	Contact Contact
	// Ways are the ways to the author after the mail, each a link: the CV, by its file's name, then each profile, by its
	// label
	Ways []Link
	// Projects are the projects with a page of their own; none where no project has one
	Projects *ProjectPanes
	// Blog is the blog's latest posts; none where no post is out
	Blog *EndBlog
}

// Contact is the author's mail under the site's word for it, which a page's end gives its reader to write to.
type Contact struct {
	Title []Span
	Mail  Mail
}

// ProjectPanes are projects with a page of their own as panes, under the site's word and the way to every project.
type ProjectPanes struct {
	Title []Span
	All   Link
	List  []OtherProject
}

// EndBlog is the blog's latest posts under the line that leads the experience's reader to them.
type EndBlog struct {
	Line   []Span
	Latest LatestPosts
}

// ExperienceHead is what the author's experience opens with (DESIGN.md, ExperienceHead): its line, the one thing a
// reader should keep of it, none where the profile writes none; the technologies it puts forward; and, on a view of
// the experience filtered by a technology, the way back to every role.
type ExperienceHead struct {
	Line         []Span
	Technologies []Technology
	// AllRoles leads to the experience unfiltered; none where it is shown so
	AllRoles *Link
}

// Technology is a technology the experience names, in its head or beside a role (DESIGN.md, Position): its name, the
// view of the experience filtered by it, which the name leads to, and whether that view is the one shown.
type Technology struct {
	Name string
	// View is PageNone where no role names the technology, whose view would filter every role out
	View    Page
	Current bool
}

// Filters is whether the technology leads to a view of the experience filtered by it, which it does where a role
// names it.
func (technology Technology) Filters() bool {
	return technology.View.Kind != PageNone
}

// TechnologyParts are technologies as parts, for a face that writes them as words: each by its name.
func TechnologyParts(technologies []Technology) Parts {
	names := make([]string, 0, len(technologies))
	for _, technology := range technologies {
		names = append(names, technology.Name)
	}
	return NameParts(names)
}

// Entry is a role, work for an employer or a client, over a span of time, with what came of it: the technologies it
// was done with, in the profile's order and none where it names none, its points, and its description, paragraphs
// that tell it at length; and whether a view of the experience filters it out.
type Entry struct {
	Period       Period
	Title        []Span
	Subtitle     []Span
	Technologies []Technology
	Points       []Point
	Description  []Paragraph
	// FilteredOut is whether the experience is shown filtered by a technology the role did not work with
	FilteredOut bool
}

// Point is one thing an entry or a project's section holds up.
type Point struct {
	Spans []Span
}

// Points are a project's section's points, after its paragraphs, each drawn as an entry's.
type Points struct {
	List []Point
}

// Reference is the details a user of a project looks up, sections of its page after its story, which a face sets
// apart from the story.
type Reference struct {
	Sections []Section
}

// Blocks are the details as blocks, so a walk over a page's blocks reaches the sections inside them.
func (reference Reference) Blocks() []Block {
	blocks := make([]Block, 0, len(reference.Sections))
	for _, section := range reference.Sections {
		blocks = append(blocks, section)
	}
	return blocks
}

// Clip is a recording of a project at work, which a section's side opens with (DESIGN.md, ProjectSection): its still,
// a file the site serves beside the project's page, and the still's size in pixels, by which a page keeps its room
// before it comes; where the recording plays, the project's README; and what it shows. The site hosts no recording.
type Clip struct {
	Still       File
	StillWidth  int
	StillHeight int
	Plays       Address
	Shows       []Span
}

// Side is what adds to a section of a project's page, which a face sets beside its words or after them: its clip, then
// its links, as contents.
type Side struct {
	Blocks []Block
}

// ProjectList is the author's projects at their three levels (DESIGN.md, ProjectList): the line the author gives them,
// none where the profile writes none; then the featured ones, the auxiliary ones and those told in words alone, each
// in the profile's order.
type ProjectList struct {
	Line      []Span
	Featured  []FeaturedProject
	Auxiliary []AuxiliaryProject
	Told      []ToldProject
}

// FeaturedProject is a project with a page of its own: its name, its line, its description, what it is made of, its
// language first, its page, and where its code lives, which a face that serves no page of the site, as the CV, links
// instead.
type FeaturedProject struct {
	Name        []Span
	Tagline     []Span
	Description []Span
	Stack       []string
	Page        Page
	// Repository is where the project's code lives; none where the profile names no place
	Repository *Address
}

// AuxiliaryProject is a project shown in brief: its name, its line, and its repository, where it leads.
type AuxiliaryProject struct {
	Name       []Span
	Tagline    []Span
	Repository Address
}

// ToldProject is a project told in words alone, leading nowhere: its name, its line, its description, and what it is
// made of, its language first, which only the CV prints.
type ToldProject struct {
	Name        []Span
	Tagline     []Span
	Description []Span
	Stack       []string
}

// Contents are places a document leads to, each by its title and a line on what it is: the site's index lists its
// pages so, and a project's section its links.
type Contents struct {
	Listings []Listing
}

// Listing is one place a list of contents leads to: a page of the site or an address outside it, its title, and a line
// on what it is.
type Listing struct {
	Target Target
	Title  []Span
	Note   []Span
}

func (Section) block()     {}
func (Paragraph) block()   {}
func (Table) block()       {}
func (CodeBlock) block()   {}
func (List) block()        {}
func (Quote) block()       {}
func (Pause) block()       {}
func (Figure) block()      {}
func (Widget) block()      {}
func (Diagram) block()     {}
func (Chart) block()       {}
func (Card) block()        {}
func (Compare) block()     {}
func (Facts) block()       {}
func (Experience) block()  {}
func (Points) block()      {}
func (Side) block()        {}
func (Clip) block()        {}
func (Reference) block()   {}
func (ProjectList) block() {}
func (Contents) block()    {}

func (CardActions) cardFoot() {}
func (CardOutcome) cardFoot() {}
