package document

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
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

// Quote is blocks a post quotes from someone else.
type Quote struct {
	Blocks []Block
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
	Technologies []UsedTechnology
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

// UsedTechnology is a technology the experience puts forward, and how long it was used.
type UsedTechnology struct {
	Technology Technology
	Used       []Span
}

// TechnologyFacts are technologies put forward as facts, as a face that lists them so writes them and the CV holds
// them: each labelled by its name, its value how long it was used.
func TechnologyFacts(technologies []UsedTechnology) []Fact {
	facts := make([]Fact, 0, len(technologies))
	for _, used := range technologies {
		facts = append(facts, Fact{Label: used.Technology.Name, Value: used.Used})
	}
	return facts
}

// Entry is a role, work for an employer or a client, over a span of time, with what came of it: the technologies it
// was done with, its points, and its description, paragraphs that tell it at length; and whether a view of the
// experience filters it out.
type Entry struct {
	Period       Period
	Title        []Span
	Subtitle     []Span
	Technologies RoleTechnologies
	Points       []Point
	Description  []Paragraph
	// FilteredOut is whether the experience is shown filtered by a technology the role did not work with
	FilteredOut bool
}

// RoleTechnologies are what a role worked with: the technologies the profile names, or the gap still to fill where it
// names none.
//
//sumtype:decl
type RoleTechnologies interface {
	roleTechnologies()
}

// NamedTechnologies are the technologies the profile names a role worked with, in its order.
type NamedTechnologies struct {
	List []Technology
}

// TechnologiesToFill is the gap still to fill where the profile names no technology a role worked with.
type TechnologiesToFill struct {
	Gap Gap
}

func (NamedTechnologies) roleTechnologies()  {}
func (TechnologiesToFill) roleTechnologies() {}

// Named are the technologies the profile names the role worked with; none where it names none.
func (entry Entry) Named() []Technology {
	switch typed := entry.Technologies.(type) {
	case NamedTechnologies:
		return typed.List
	case TechnologiesToFill:
	}
	return nil
}

// TechnologyNames are what the role worked with as parts, for a face that writes them as words: each technology's
// name, or the gap still to fill where the profile names none.
func (entry Entry) TechnologyNames() Parts {
	switch typed := entry.Technologies.(type) {
	case NamedTechnologies:
		names := make([]string, 0, len(typed.List))
		for _, technology := range typed.List {
			names = append(names, technology.Name)
		}
		return NameParts(names)
	case TechnologiesToFill:
		return Parts{List: [][]Span{{typed.Gap}}}
	}
	return Parts{List: nil}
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

// Clip is a recording of a project at work, which a section's side opens with (DESIGN.md, ProjectSection): its
// recording and its still, files the site serves beside the project's page, and the still's size in pixels, by which a
// page keeps its room before it comes; what it shows, and how long it runs.
type Clip struct {
	Recording   File
	Still       File
	StillWidth  int
	StillHeight int
	Shows       []Span
	Length      time.Duration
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

// ToldProject is a project told in words alone, leading nowhere: its name, its line and its description.
type ToldProject struct {
	Name        []Span
	Tagline     []Span
	Description []Span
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
func (Facts) block()       {}
func (Experience) block()  {}
func (Points) block()      {}
func (Side) block()        {}
func (Clip) block()        {}
func (Reference) block()   {}
func (ProjectList) block() {}
func (Contents) block()    {}
