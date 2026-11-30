// Package pdf prints the CV as a PDF, cv.pdf (DESIGN.md, cv.pdf; ADR-0005). It reads the CV's document and the frame
// round it into the facts its template prints, as a face writes a document, and has internal/typst compile the
// template (cv.typ) with those facts as data, so no author's word is ever written into Typst's markup and the look
// lives in the template alone.
package pdf

import (
	"errors"
	"fmt"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/routes"
)

// errWayWithNoLink is the fault of a way to reach the author that leads nowhere: the CV prints each as a link.
var errWayWithNoLink = errors.New("a way to reach the author holds no link")

// Facts are the CV as its template prints it: the author's name, title and place over the ways to reach them, each
// section in the document's order, and the foot line.
type Facts struct {
	Name string `json:"name"`
	// Title is the author's title as its parts
	Title []string `json:"title"`
	// Place is where the author is, as its parts: the city, then where they work from
	Place    []string  `json:"place"`
	Ways     []Way     `json:"ways"`
	Sections []Section `json:"sections"`
	Foot     Foot      `json:"foot"`
}

// Way is a way to reach the author, a link: as a reader reads it, and the address it leads to, whole.
type Way struct {
	Text    string `json:"text"`
	Address string `json:"address"`
}

// Run is words of one kind: written, or a gap the author has still to fill, which the template shows faint.
type Run struct {
	Text string `json:"text"`
	Gap  bool   `json:"gap"`
}

// Section is a part of the CV under its name, holding whichever of these it has: paragraphs with lists beside them,
// as the summary is; roles; projects.
type Section struct {
	Title      string     `json:"title"`
	Paragraphs [][]Run    `json:"paragraphs"`
	Side       []SideList `json:"side"`
	Roles      []Role     `json:"roles"`
	Projects   []Project  `json:"projects"`
}

// SideList is a list beside a section's paragraphs under its name: facts, each a label and its value, as the skills
// put forward each with how long it was used; or parts, as the languages.
type SideList struct {
	Title string   `json:"title"`
	Facts []Fact   `json:"facts"`
	Parts []string `json:"parts"`
}

// Fact is a label and its value.
type Fact struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Role is a role the CV holds: its company, its dates, its title, its points, none where it stands by its heading
// alone, and what it worked with, as its parts.
type Role struct {
	Company      []Run   `json:"company"`
	Dates        string  `json:"dates"`
	Title        []Run   `json:"title"`
	Points       [][]Run `json:"points"`
	Technologies [][]Run `json:"technologies"`
}

// Project is a featured project: its name, where its code lives, none where the profile names no place, its line,
// and what it is made of.
type Project struct {
	Name    string   `json:"name"`
	Address string   `json:"address"`
	Line    []Run    `json:"line"`
	Stack   []string `json:"stack"`
}

// Foot is the foot line: each session, then the command that reads the site in a terminal, to be typed off the sheet.
type Foot struct {
	Sessions []Session `json:"sessions"`
	Read     string    `json:"read"`
}

// Session is a session of the foot line: its name, where it starts, the command that opens it over ssh, and whether
// it is the CV's own.
type Session struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Command string `json:"command"`
	Own     bool   `json:"own"`
}

// How a period is written: a known month by its number and its year, as a reader reads it (DESIGN.md, Content), and
// what parts a period's start from its end; each face writes a month its own way (docs/ARCHITECTURE.md, ADR-0003)
const (
	monthLayout = "01/2006"
	rangeDash   = " – "
)

// FactsOf are the facts of a CV as a reader of the finished work sees them, a point or a technology put forward that
// holds nothing but a gap left out (document.WrittenBlocks), in the frame round it, each address whole as the site
// writes it; a fault where a way to reach the author holds no link.
func FactsOf(printedCV compose.Headed[document.HeadCV], frame compose.Frame, site routes.Site) (Facts, error) {
	head := printedCV.Document.Head
	facts := Facts{
		Name:     document.PlainText(head.Title),
		Title:    printedCV.Kind.Role.Texts(),
		Place:    printedCV.Kind.Location.Parts(),
		Ways:     []Way{},
		Sections: []Section{},
		Foot:     footOf(head.Page, frame, site),
	}
	for _, block := range document.WrittenBlocks(printedCV.Document.Blocks) {
		switch typed := block.(type) {
		case document.List:
			ways, err := waysOf(typed, site)
			if err != nil {
				return Facts{}, fmt.Errorf("the CV of %q: %w", facts.Name, err)
			}
			facts.Ways = append(facts.Ways, ways...)
		case document.Section:
			facts.Sections = append(facts.Sections, sectionOf(typed, site))
		case document.Paragraph, document.Table, document.CodeBlock, document.Quote, document.Pause, document.Figure,
			document.Widget, document.Side, document.Clip, document.Facts, document.Experience, document.Points,
			document.ProjectList, document.Reference, document.Contents, document.Posts:
		}
	}
	return facts, nil
}

// waysOf are the ways to reach the author a list holds, an item each: its words, and the address of the link among
// them; a fault where an item holds no link.
func waysOf(list document.List, site routes.Site) ([]Way, error) {
	ways := make([]Way, 0, len(list.Items))
	for _, item := range list.Items {
		spans := itemSpans(item)
		link, found := linkAmong(spans)
		if !found {
			return nil, fmt.Errorf("%w: %q", errWayWithNoLink, document.PlainText(spans))
		}
		ways = append(ways, Way{Text: document.PlainText(spans), Address: site.Address(link.Target, routes.FormatChosen)})
	}
	return ways, nil
}

// itemSpans are the words of a list's item: its paragraphs' spans, one after another.
func itemSpans(item document.Item) []document.Span {
	spans := []document.Span{}
	for _, block := range item.Blocks {
		if paragraph, isParagraph := block.(document.Paragraph); isParagraph {
			spans = append(spans, paragraph.Spans...)
		}
	}
	return spans
}

// linkAmong is the first link among spans, and whether they hold one.
func linkAmong(spans []document.Span) (document.Link, bool) {
	for _, span := range spans {
		if link, isLink := span.(document.Link); isLink {
			return link, true
		}
	}
	return document.Link{Target: nil, Spans: nil}, false
}

// sectionOf is a section of the CV under its title, with each block it holds.
func sectionOf(section document.Section, site routes.Site) Section {
	shown := Section{
		Title: document.PlainText(section.Title), Paragraphs: [][]Run{}, Side: []SideList{}, Roles: []Role{}, Projects: []Project{},
	}
	for _, block := range section.Blocks {
		switch typed := block.(type) {
		case document.Paragraph:
			shown.Paragraphs = append(shown.Paragraphs, runsOf(typed.Spans))
		case document.Side:
			shown.Side = append(shown.Side, sideListsOf(typed)...)
		case document.Experience:
			shown.Roles = append(shown.Roles, rolesOf(typed)...)
		case document.ProjectList:
			shown.Projects = append(shown.Projects, projectsOf(typed, site)...)
		case document.Section, document.Table, document.CodeBlock, document.List, document.Quote, document.Pause,
			document.Figure, document.Widget, document.Clip, document.Facts, document.Points, document.Reference,
			document.Contents, document.Posts:
		}
	}
	return shown
}

// sideListsOf are the lists beside a section's paragraphs, each section of the side a list under its title.
func sideListsOf(side document.Side) []SideList {
	lists := []SideList{}
	for _, block := range side.Blocks {
		if section, isSection := block.(document.Section); isSection {
			lists = append(lists, sideListOf(section))
		}
	}
	return lists
}

// sideListOf is a section of a side as a list under its title: its facts, each a label and its value, and its list's
// items, each a part.
func sideListOf(section document.Section) SideList {
	listed := SideList{Title: document.PlainText(section.Title), Facts: []Fact{}, Parts: []string{}}
	for _, block := range section.Blocks {
		switch typed := block.(type) {
		case document.Facts:
			for _, fact := range typed.List {
				listed.Facts = append(listed.Facts, Fact{Label: fact.Label, Value: document.PlainText(fact.Value)})
			}
		case document.List:
			for _, item := range typed.Items {
				listed.Parts = append(listed.Parts, document.PlainText(itemSpans(item)))
			}
		case document.Section, document.Paragraph, document.Table, document.CodeBlock, document.Quote, document.Pause,
			document.Figure, document.Widget, document.Side, document.Clip, document.Experience, document.Points,
			document.ProjectList, document.Reference, document.Contents, document.Posts:
		}
	}
	return listed
}

// rolesOf are an experience's roles, newest first, as the CV holds them.
func rolesOf(experience document.Experience) []Role {
	roles := make([]Role, 0, len(experience.Roles))
	for _, entry := range experience.Roles {
		points := make([][]Run, 0, len(entry.Points))
		for _, point := range entry.Points {
			points = append(points, runsOf(point.Spans))
		}
		technologies := entry.TechnologyNames().List
		parts := make([][]Run, 0, len(technologies))
		for _, part := range technologies {
			parts = append(parts, runsOf(part))
		}
		roles = append(roles, Role{
			Company: runsOf(entry.Title), Dates: periodText(entry.Period), Title: runsOf(entry.Subtitle), Points: points,
			Technologies: parts,
		})
	}
	return roles
}

// periodText writes a period's start and end.
func periodText(period document.Period) string {
	return monthText(period.Start) + rangeDash + monthText(period.End)
}

// monthText writes a month: a known one by its number and its year, what still goes on by the site's word for it.
func monthText(month document.Month) string {
	switch typed := month.(type) {
	case document.KnownMonth:
		return typed.Start.Format(monthLayout)
	case document.CurrentMonth:
		return typed.Text
	}
	return ""
}

// projectsOf are a project list's featured projects, each leading to its repository, the one place of a project's
// the CV leads to.
func projectsOf(list document.ProjectList, site routes.Site) []Project {
	projects := make([]Project, 0, len(list.Featured))
	for _, featured := range list.Featured {
		address := ""
		if featured.Repository != nil {
			address = site.Address(*featured.Repository, routes.FormatChosen)
		}
		projects = append(projects, Project{
			Name: document.PlainText(featured.Name), Address: address, Line: runsOf(featured.Tagline), Stack: featured.Stack,
		})
	}
	return projects
}

// runsOf are spans as runs of words, their marks gone but a gap's: each gap a run of its own, among written words.
// A note's words stand apart from the line that cites them, so they are none of its runs.
func runsOf(spans []document.Span) []Run {
	runs := []Run{}
	for _, span := range spans {
		switch typed := span.(type) {
		case document.Gap:
			runs = append(runs, Run{Text: typed.Text, Gap: true})
		case document.Highlight:
			runs = append(runs, runsOf(typed.Spans)...)
		case document.Emphasis:
			runs = append(runs, runsOf(typed.Spans)...)
		case document.Strong:
			runs = append(runs, runsOf(typed.Spans)...)
		case document.Link:
			runs = append(runs, runsOf(typed.Spans)...)
		case document.Text, document.Code, document.Parts:
			runs = append(runs, Run{Text: document.PlainText([]document.Span{span}), Gap: false})
		case document.Note:
		}
	}
	return runs
}

// footOf is the CV's foot line: each session of the frame, the one holding the CV's page its own, each leading to where
// it starts; then the command that reads the site in a terminal by its host, to be typed off the sheet.
func footOf(page document.Page, frame compose.Frame, site routes.Site) Foot {
	sessions := make([]Session, 0, len(frame.Sessions))
	for _, held := range frame.Sessions {
		sessions = append(sessions, Session{
			Name: held.Name, Address: site.Address(held.Start, routes.FormatChosen),
			Command: frame.SSHWayToSession(held).Command.Text, Own: held.Holds(page),
		})
	}
	return Foot{Sessions: sessions, Read: site.HostReadCommand()}
}
