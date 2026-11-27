package tui

import (
	"slices"
	"strings"
	"time"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
	"github.com/vrppaul/paranin/internal/routes"
)

// How a tab lays its blocks out: how far what nests under a title stands in, how far a point's lines after its
// first stand in under its text, the gap after the widest label and between columns, the least room a table's last
// column may have, about two words of a place it names, and how many lines of nothing part two blocks
const (
	nestIndent          = 2
	bulletHang          = 2
	columnGap           = 2
	narrowestLastColumn = 16
	blockGap            = 1
)

// The least room the words of an entry may have beside its period's column, where the period stands above them
const narrowestEntry = 30

// The marks and words of the layout itself: what parts a title from its subtitle and a subtitle from its place, the
// start of a period from its end, and a listing's title from its line, as the page parts them
const (
	subtitleMark = "—"
	placeMark    = "·"
	rangeMark    = "–"
	monthLayout  = "2006-01"
	listingEnd   = ":"
)

// The site's cursor: the bar after the author's name, as the page, the PDF and the card draw it
// (docs/FOUNDATION.md §3.4)
const cursorBar = "▎"

// tab is one screen of a document a reader moves between: the page it is of and its place among the page's tabs, which
// a reader's place in it is kept by; its title, the name it goes by, as the footer names it and the command line goes
// to it, and its body, which says what the tab shows and so how it is laid out.
type tab struct {
	page  document.Page
	place int
	title string
	slug  string
	body  tabBody
}

// laidTab is a tab laid out: its lines; the links a key goes to, in reading order, none on a tab the keys scroll, and
// the place among them of the one the keys stand on as the tab opens; whether it opens at its top though that link
// shows not there, as the résumé's first screen, whose links stand under the name, where the list opens scrolled to
// show its first tile; on the blog's list the groups whose names stay in sight while their tiles scroll; the column
// what stays in sight over the lines' left part ends at, gap and all, the groups' names' column or a post's Outline's,
// where the tab has one; and the line each named section starts at, a post's heading's and a series' group's, which a
// place of the page goes to; and on a post its Outline, none on any other tab.
type laidTab struct {
	lines      []line
	links      []laidLink
	opening    int
	opensAtTop bool
	groups     []laidGroup
	split      int
	sections   map[string]int
	outline    laidOutline
}

// overLines are the spans of a tab's lines what stays in sight may stand over: each group's of the blog's list, and
// a post's body beside its Outline.
func (laid laidTab) overLines() []lineSpan {
	spans := make([]lineSpan, 0, len(laid.groups)+1)
	for _, group := range laid.groups {
		spans = append(spans, lineSpan{first: group.first, end: group.end})
	}
	return append(spans, lineSpan{first: laid.outline.first, end: laid.outline.end})
}

// tabBody is what a tab shows: a document's opening, beside the brief, under a project's head, as a report of checks,
// as a list of skills or as it is, or a section, under its title or as it is; or the blog's list or a post, whole.
//
//sumtype:decl
type tabBody interface {
	tabBody()
}

// briefOpening is the résumé's opening as neofetch prints a system, where its first section holds details: the head,
// beside it those details as the brief, headed by the address, the first way to reach the author, the other ways after
// them; and the roles for the career's line under them.
type briefOpening struct {
	head    document.Head
	brief   []document.Fact
	address []document.Span
	career  []document.Entry
	ways    []document.Fact
}

// projectOpening is a project's opening: its head as the page lays it, then all its blocks, its sections among them,
// then its end.
type projectOpening struct {
	head   document.Head
	blocks []document.Block
}

// reportOpening is the health report's opening as Neovim's :checkhealth, laid out anew: the head, then the blocks
// before the first section.
type reportOpening struct {
	head   document.Head
	blocks []document.Block
}

// skillsOpening is the list of skills' opening as lazy.nvim's :Lazy, laid out anew: the head's title in the titles'
// font, then the blocks before the first section, the skills among them.
type skillsOpening struct {
	head   document.Head
	blocks []document.Block
}

// plainOpening is any other opening: the head, then the blocks before the first section.
type plainOpening struct {
	head   document.Head
	blocks []document.Block
}

// titledSection is a section of the résumé, which stands under its title.
type titledSection struct {
	blocks []document.Block
}

// plainSection is a section of another document, which stands as it is, named in the footer alone.
type plainSection struct {
	blocks []document.Block
}

// listBody is the blog's list, its head and its groups, as the page's: one tab, the blog's first window.
type listBody struct {
	head   document.Head
	groups []document.Block
}

// postBody is a post, as the page draws it: one tab, the blog's window after its list's.
type postBody struct {
	post document.Document
}

func (briefOpening) tabBody()   {}
func (projectOpening) tabBody() {}
func (reportOpening) tabBody()  {}
func (skillsOpening) tabBody()  {}
func (plainOpening) tabBody()   {}
func (titledSection) tabBody()  {}
func (plainSection) tabBody()   {}
func (listBody) tabBody()       {}
func (postBody) tabBody()       {}

// tabsOf lays a document's tabs out as the TUI shows them, as document.TabsOf parts it: the blog's list, filtered or
// not, and a post whole are one tab each, which the blog's session names as its windows (Model.windows).
func tabsOf(composed document.Document) []tab {
	head := composed.Head
	page := head.Page
	parted := document.TabsOf(composed)
	opening := parted.Opening
	tabs := []tab{{page: page, place: 0, title: document.PlainText(opening.Title), slug: opening.Slug, body: openingBody(composed, opening)}}
	for _, shown := range parted.Rest {
		body := sectionBody(page.Kind, shown.Blocks)
		tabs = append(tabs, tab{page: page, place: len(tabs), title: document.PlainText(shown.Title), slug: shown.Slug, body: body})
	}
	return tabs
}

// openingBody is what a document's first tab shows: its brief as neofetch prints a system, or by the kind of its page
// a project's head and its blocks, the health report, the list of skills, a post whole, the blog's list, or the head as
// it is.
func openingBody(composed document.Document, opening document.Opening) tabBody {
	head, blocks := composed.Head, opening.Blocks
	if briefed := opening.Brief; briefed != nil {
		return briefOpening{head: head, brief: briefed.Brief.List, address: briefed.Address(), career: briefed.Roles, ways: briefed.OtherWays()}
	}
	switch head.Page.Kind {
	case document.PageProject:
		return projectOpening{head: head, blocks: blocks}
	case document.PageHealth:
		return reportOpening{head: head, blocks: blocks}
	case document.PageSkills:
		return skillsOpening{head: head, blocks: blocks}
	case document.PagePost:
		return postBody{post: composed}
	case document.PageBlog, document.PageBlogSeries:
		return listBody{head: head, groups: blocks}
	case document.PageNone, document.PageResume, document.PageIndex:
	}
	return plainOpening{head: head, blocks: blocks}
}

// sectionBody is what a section's tab shows of its blocks: on the résumé under its title, on another page as they are;
// a project's page has no section tabs.
func sectionBody(kind document.PageKind, blocks []document.Block) tabBody {
	switch kind {
	case document.PageResume:
		return titledSection{blocks: blocks}
	case document.PageNone, document.PageProject, document.PageIndex, document.PageHealth, document.PageSkills, document.PagePost, document.PageBlog, document.PageBlogSeries:
	}
	return plainSection{blocks: blocks}
}

// layout lays a tab out in lines of a width, on a page of a number of rows, on a day; the site writes the address
// each link leads to, and siteWords are the site's words of the frame a post and the blog's list lay out round them.
type layout struct {
	site      routes.Site
	siteWords compose.Frame
	width     int
	// pageRows are how many rows the page shows
	pageRows int
	// today is the day a role still held runs to on the career's line
	today time.Time
}

// tab lays out a tab as its body says: the résumé's brief alone, as about.go lays it out; another opening's head, then
// its blocks; a section under its title, in the titles' font; another section as it is; the blog's list and a post as
// list.go and post.go lay them out.
func (layout layout) tab(shown tab) laidTab {
	switch body := shown.body.(type) {
	case briefOpening:
		return layout.about(body)
	case projectOpening:
		return linesAlone(stacked(stacked(layout.projectHead(body.head), layout.blocks(body.blocks, 0)), layout.projectEnd(body.head)))
	case reportOpening:
		return linesAlone(stacked(layout.report(body.head, body.blocks), layout.blocks(body.blocks, 0)))
	case skillsOpening:
		return linesAlone(stacked(layout.titleRows(document.PlainText(body.head.Title)), layout.blocks(body.blocks, 0)))
	case plainOpening:
		return linesAlone(stacked(layout.head(body.head), layout.blocks(body.blocks, 0)))
	case titledSection:
		return linesAlone(slices.Concat(layout.heading(shown.title), layout.blocks(body.blocks, 0)))
	case plainSection:
		return linesAlone(layout.blocks(body.blocks, 0))
	case listBody:
		return layout.list(body.head, body.groups)
	case postBody:
		return layout.post(body.post)
	}
	return linesAlone(nil)
}

// linesAlone is a tab laid out in lines, with no link, no group of the blog's list and no named section.
func linesAlone(lines []line) laidTab {
	return laidTab{lines: lines, links: nil, opening: 0, opensAtTop: false, groups: nil, split: 0, sections: nil, outline: noOutline()}
}

// stacked is lines above others, a row of nothing between where there are lines on both sides.
func stacked(above, below []line) []line {
	if len(above) == 0 || len(below) == 0 {
		return slices.Concat(above, below)
	}
	return slices.Concat(above, blankLines(), below)
}

// quietRule is the quiet line across a width, from an indent, that sets a part of a page apart from what stands
// before it: a post's sources at its end, a project's end.
func quietRule(indent, width int) line {
	return line{gapRun(indent), plainRun(strings.Repeat(frameAcross, max(width, 0)), kindQuietLine)}
}

// headParts are the parts of a head every opening lays out alike, about its title: the greeting and the lead; each
// nothing where the head has none.
type headParts struct {
	greeting []line
	lead     []line
}

// headParts lays out the parts of a head every opening lays out alike.
func (layout layout) headParts(head document.Head) headParts {
	return headParts{
		greeting: layout.fill(textWords(head.Greeting, kindMuted), 0),
		lead:     layout.fill(layout.words(head.Lead, kindText), 0),
	}
}

// subtitleLines are a head's subtitle with its place beside it, under the title.
func (layout layout) subtitleLines(head document.Head) []line {
	return layout.fill(markedWords(layout.words(head.Subtitle, kindText), placeWords(head.Place), placeMark), 0)
}

// placeWords are where the author is, each part muted, the place mark between each two, as the page writes them.
func placeWords(location *document.Location) []word {
	words := []word{}
	for _, part := range location.Parts() {
		words = markedWords(words, textWords(part, kindMuted), placeMark)
	}
	return words
}

// head lays out the greeting, where the head has one, then the title, with the site's cursor after it where the
// page carries one, the subtitle and place, and the lead. A project's head is laid as the page lays it (projectHead).
func (layout layout) head(head document.Head) []line {
	parts := layout.headParts(head)
	title := layout.words(head.Title, kindStrong)
	if carriesCursor(head.Page.Kind) {
		title = withCursor(title)
	}
	lines := slices.Concat(parts.greeting, layout.fill(title, 0), layout.subtitleLines(head))
	return stacked(lines, parts.lead)
}

// carriesCursor is whether a page's head ends in the site's cursor: the résumé's does, after the author's name, as
// the first version's page drew it; a project's, the index's and the hidden pages' do not.
func carriesCursor(kind document.PageKind) bool {
	switch kind {
	case document.PageResume:
		return true
	case document.PageNone, document.PageProject, document.PageIndex, document.PageHealth, document.PageSkills, document.PagePost,
		document.PageBlog, document.PageBlogSeries:
	}
	return false
}

// withCursor is a title's words with the site's cursor at the end of the last, so a line parts the two only where
// that word is wider than the line and breaks, bar and all, as fill breaks any; a title of no words is left with
// none. It stands still: a blink would paint the head again each half second, where a tab is painted once.
//
//wrapper:names the site's cursor standing after a title, which the name's banner and a tab's heading both carry
func withCursor(words []word) []word {
	return endedWith(words, plainRun(cursorBar, kindCursor))
}

// endedWith are words with a mark joined to the end of the last, so a line never parts the two: the site's cursor
// after a title, the colon after a listing's title; words of none are left with none.
func endedWith(words []word, mark run) []word {
	last := len(words) - 1
	if last < 0 {
		return words
	}
	marked := slices.Clone(words)
	marked[last].runs = append(slices.Clone(marked[last].runs), mark)
	return marked
}

// heading is a tab's title over its page as titleRows lays it out, a row of nothing under it; nothing where there is
// no title to lay out.
func (layout layout) heading(title string) []line {
	rows := layout.titleRows(title)
	if len(rows) == 0 {
		return nil
	}
	return slices.Concat(rows, blankLines())
}

// titleRows are a tab's title: in the titles' font, smaller than the name's, its colours going from the accent to the
// host's, where the font draws every letter of it and it and a row of nothing under it fit the page; as text in the
// same colours where that fits; nothing where neither does, or the tab has no title, the footer naming the tab.
func (layout layout) titleRows(title string) []line {
	if title == "" {
		return nil
	}
	if rows := look.TitleFont().Banner([]string{strings.ToUpper(title)}); len(rows) > 0 {
		if banner := tonedBanner(rows, kindHeading, rowsWidth(rows[0])); layout.fits(slices.Concat(banner, blankLines())) {
			return banner
		}
	}
	if text := layout.fill(gradientWords(title, kindHeading), 0); layout.fits(slices.Concat(text, blankLines())) {
		return text
	}
	return nil
}

// blocks lays out blocks at an indent, a blank line between each two.
func (layout layout) blocks(blocks []document.Block, indent int) []line {
	lines := []line{}
	for index, block := range blocks {
		if index > 0 {
			lines = append(lines, blankLines()...)
		}
		lines = append(lines, layout.block(block, indent)...)
	}
	return lines
}

// block lays out a block at an indent.
func (layout layout) block(block document.Block, indent int) []line {
	switch typed := block.(type) {
	case document.Section:
		title := layout.fill(layout.words(typed.Title, kindStrong), indent)
		return append(title, layout.blocks(typed.Blocks, indent+nestIndent)...)
	case document.Paragraph:
		return layout.fill(layout.words(typed.Spans, kindText), indent)
	case document.Table:
		return layout.table(typed, indent)
	case document.CodeBlock:
		return codeLines(typed.Text(), indent+nestIndent)
	case document.Facts:
		return layout.factBlock(typed.List, indent)
	case document.Experience:
		return layout.experience(typed, indent)
	case document.Points:
		return layout.points(typed.List, indent)
	case document.Side:
		// a section's side under its words (DESIGN.md, The TUI)
		return layout.blocks(typed.Blocks, indent)
	case document.Clip:
		// a recording, which a cell cannot hold, drawn as a picture is (DESIGN.md, The TUI)
		return layout.standIn(typed.Recording, document.PlainText(typed.Shows), indent)
	case document.Reference:
		// the details set apart from the story by the quiet rule a post's sources stand under
		return stacked([]line{quietRule(indent, layout.width-indent)}, layout.blocks(typed.Blocks(), indent))
	case document.ProjectList:
		return layout.projectList(typed, indent)
	case document.Contents:
		return layout.contents(typed, indent)
	case document.Checks:
		return layout.checks(typed, indent)
	case document.Skills:
		return layout.skills(typed, indent)
	case document.List, document.Quote, document.Pause, document.Figure, document.Widget, document.Posts:
		// a post's and the blog's list's alone, which post.go and list.go lay out
	}
	return nil
}

// experience lays out the experience at an indent, plainly, until its tab is drawn on a capture of its own: its line,
// the technologies it puts forward, then each role, their periods in one column as wide as the widest; a row of
// nothing between two.
func (layout layout) experience(experience document.Experience, indent int) []line {
	lines := stacked(layout.fill(layout.words(experience.Head.Line, kindText), indent), layout.usedTechnologies(experience.Head.Technologies, indent))
	periodWidth := periodWidthOf(experience.Roles)
	for _, role := range experience.Roles {
		lines = stacked(lines, layout.entry(role, indent, periodWidth))
	}
	return lines
}

// entry lays out an entry: its period in a column of a width, the widest period of those laid out with it, the one
// still going on standing out, and beside it its title and its subtitle, the rest of it under them; where the page
// leaves the words beside the column too little room, the period stands above them.
func (layout layout) entry(entry document.Entry, indent, periodWidth int) []line {
	periodKind := kindMuted
	if entry.Period.GoesOn() {
		periodKind = kindCurrent
	}
	period := textWords(periodText(entry.Period), periodKind)
	titleWords := markedWords(layout.words(entry.Title, kindStrong), layout.words(entry.Subtitle, kindMuted), subtitleMark)
	column := indent + periodWidth + columnGap
	if layout.width-column < narrowestEntry {
		return slices.Concat(layout.fill(period, indent), layout.fill(titleWords, indent), layout.entryBody(entry, indent))
	}
	lead := append(line{gapRun(indent)}, wordRuns(period)...)
	lead = append(lead, gapRun(column-runsWidth(lead)))
	return append(layout.continued(lead, titleWords, column), layout.entryBody(entry, column)...)
}

// entryBody is what stands under an entry's title at an indent: its technologies in a row, as a project's stack; its
// points; then its description, each of its paragraphs a row of nothing below what stands before it.
func (layout layout) entryBody(entry document.Entry, indent int) []line {
	lines := slices.Concat(layout.fill(layout.roleTechnologies(entry), indent), layout.points(entry.Points, indent))
	for _, passage := range entry.Description {
		lines = stacked(lines, layout.fill(layout.words(passage.Spans, kindText), indent))
	}
	return lines
}

// usedTechnologies lays out the technologies an experience puts forward at an indent, as facts stand: each name, muted,
// a link to the experience filtered by it, and how long it was used in a column after the widest name.
func (layout layout) usedTechnologies(technologies []document.UsedTechnology, indent int) []line {
	names := make([]string, 0, len(technologies))
	for _, used := range technologies {
		names = append(names, used.Technology.Name)
	}
	column := labelColumn(names)
	lines := []line{}
	for _, used := range technologies {
		lead := append(line{gapRun(indent)}, layout.technologyWord(used.Technology, kindMuted).runs...)
		lead = append(lead, gapRun(indent+column-runsWidth(lead)))
		lines = append(lines, layout.continued(lead, layout.valueWords(used.Used), indent+column)...)
	}
	return lines
}

// roleTechnologies are what a role worked with in a row, faint, as a project's stack: each technology a link to the
// experience filtered by it, or the gap still to fill where the profile names none.
func (layout layout) roleTechnologies(entry document.Entry) []word {
	switch technologies := entry.Technologies.(type) {
	case document.NamedTechnologies:
		groups := make([][]word, 0, len(technologies.List))
		for _, technology := range technologies.List {
			groups = append(groups, []word{layout.technologyWord(technology, kindFaint)})
		}
		return faintlyMarked(groups)
	case document.TechnologiesToFill:
		return faintParts([]document.Span{technologies.Gap})
	}
	return nil
}

// technologyWord is a technology's name as one word of a kind, never broken, the link to the experience filtered by it;
// one that filters nothing leads to no page, which has no address, so it stands as its name.
func (layout layout) technologyWord(technology document.Technology, shown kind) word {
	linked := plainRun(technology.Name, shown)
	linked.address = layout.site.Address(technology.View, routes.FormatChosen)
	return word{runs: []run{linked}, spaceBefore: textSpace()}
}

// periodWidthOf is how wide the widest period of roles is.
func periodWidthOf(roles []document.Entry) int {
	width := 0
	for _, role := range roles {
		width = max(width, textWidth(periodText(role.Period)))
	}
	return width
}

// points lays out points at an indent, an entry's or a project's section's, each a bullet.
func (layout layout) points(points []document.Point, indent int) []line {
	lines := []line{}
	for _, point := range points {
		lines = append(lines, layout.bullet(layout.words(point.Spans, kindText), indent)...)
	}
	return lines
}

// projectList lays out the projects at an indent, plainly, until the tab is drawn on a capture of its own: their line;
// each featured project, then each auxiliary one, leading to its page or its repository; then, under a quiet rule as
// the page sets them, each one told in words; a row of nothing between two.
func (layout layout) projectList(list document.ProjectList, indent int) []line {
	lines := layout.fill(layout.words(list.Line, kindText), indent)
	for _, project := range list.Featured {
		name := []document.Span{document.Link{Target: project.Page, Spans: project.Name}}
		lines = stacked(lines, layout.projectLines(listedProject{name: name, tagline: project.Tagline, description: project.Description, stack: project.Stack}, indent))
	}
	for _, project := range list.Auxiliary {
		name := []document.Span{document.Link{Target: project.Repository, Spans: project.Name}}
		lines = stacked(lines, layout.projectLines(listedProject{name: name, tagline: project.Tagline, description: nil, stack: nil}, indent))
	}
	if len(list.Told) > 0 {
		lines = stacked(lines, []line{quietRule(indent, layout.width-indent)})
	}
	for _, project := range list.Told {
		lines = stacked(lines, layout.projectLines(listedProject{name: project.Name, tagline: project.Tagline, description: project.Description, stack: nil}, indent))
	}
	return lines
}

// listedProject is what the projects' list says of a project, where it has each: its name, a link where it leads
// somewhere, its line, its description and what it is made of.
type listedProject struct {
	name        []document.Span
	tagline     []document.Span
	description []document.Span
	stack       []string
}

// projectLines lay out a project of the list at an indent, one under another: its name, strong, its line, its
// description, muted, and what it is made of, faint, each name whole.
func (layout layout) projectLines(project listedProject, indent int) []line {
	return slices.Concat(
		layout.fill(layout.words(project.name, kindStrong), indent),
		layout.fill(layout.words(project.tagline, kindText), indent),
		layout.fill(layout.words(project.description, kindMuted), indent),
		layout.fill(faintParts(document.NameParts(project.stack)), indent),
	)
}

// contents lays out each listed place as the page's Contents draws it (DESIGN.md, Contents), on lines of its own with
// no mark before it: its title, leading to it, then a colon and the line on what it is, muted.
func (layout layout) contents(contents document.Contents, indent int) []line {
	lines := []line{}
	for _, listing := range contents.Listings {
		title := layout.words([]document.Span{document.Link{Target: listing.Target, Spans: listing.Title}}, kindText)
		if note := layout.words(listing.Note, kindMuted); len(note) > 0 {
			title = append(endedWith(title, plainRun(listingEnd, kindMuted)), note...)
		}
		lines = append(lines, layout.fill(title, indent)...)
	}
	return lines
}

// facts lays out labels of a kind and their values, each value in a column after the widest label.
func (layout layout) facts(facts []document.Fact, indent int, labelKind kind) []line {
	column := valueColumn(facts)
	lines := []line{}
	for _, fact := range facts {
		lines = append(lines, layout.fact(fact, indent, column, labelKind)...)
	}
	return lines
}

// valueColumn is how far in from their labels facts' values stand (labelColumn).
func valueColumn(facts []document.Fact) int {
	labels := make([]string, 0, len(facts))
	for _, fact := range facts {
		labels = append(labels, fact.Label)
	}
	return labelColumn(labels)
}

// labelColumn is how far in from labels the words under them stand: after the widest label, a gap between.
func labelColumn(labels []string) int {
	labelWidth := 0
	for _, label := range labels {
		labelWidth = max(labelWidth, textWidth(label))
	}
	return labelWidth + columnGap
}

// fact lays out a label of a kind and its value, the value in a column a width in from the label.
func (layout layout) fact(fact document.Fact, indent, column int, labelKind kind) []line {
	return layout.labelled(labelledWords{label: fact.Label, words: layout.valueWords(fact.Value)}, indent, column, labelKind)
}

// labelledWords are words under a label, as a fact stands: the label, and the words of its value.
type labelledWords struct {
	label string
	words []word
}

// labelled lays out a label of a kind and its words, the words in a column a width in from the label.
func (layout layout) labelled(labelled labelledWords, indent, column int, labelKind kind) []line {
	lead := line{gapRun(indent), plainRun(padded(labelled.label, column), labelKind)}
	return layout.continued(lead, labelled.words, indent+column)
}

// factBlock lays out a block of facts at an indent, in their order, the values in one column: each fact under its
// label, but a command, a fact whose value is code alone, in a box with its label in the top edge, as a README frames
// a command to type, a row of nothing round the box.
func (layout layout) factBlock(facts []document.Fact, indent int) []line {
	column := valueColumn(facts)
	parts, standing := [][]line{}, []line{}
	for _, fact := range facts {
		if box := layout.commandBox(fact, indent); len(box) > 0 {
			parts, standing = append(parts, standing, box), nil
			continue
		}
		standing = append(standing, layout.fact(fact, indent, column, kindMuted)...)
	}
	lines := []line{}
	for _, part := range append(parts, standing) {
		lines = stacked(lines, part)
	}
	return lines
}

// commandBox is a command in a box as wide as the page, as the page's Command stands: its label set into the top edge,
// and the command inside it after the prompt's mark; nothing for a fact that is no command.
func (layout layout) commandBox(fact document.Fact, indent int) []line {
	command, isCommand := fact.Command()
	if !isCommand {
		return nil
	}
	width := layout.width - indent
	topRoom := max(width-textWidth(frameTopLeft+frameAcross+space+fact.Label+space+frameTopRight), 0)
	// a screen narrower than the box's edges still gets a letter a row inside it
	inside := max(width-textWidth(frameDown+space)-textWidth(space+frameDown), 1)
	lines := []line{{gapRun(indent), boxRun(frameTopLeft + frameAcross + space), plainRun(fact.Label, kindMuted), boxRun(space + strings.Repeat(frameAcross, topRoom) + frameTopRight)}}
	for _, row := range commandRows(command, inside) {
		lines = append(lines, slices.Concat(line{gapRun(indent), boxRun(frameDown + space)}, row, line{gapRun(max(inside-runsWidth(row), 0)), boxRun(space + frameDown)}))
	}
	bottom := frameBottomLeft + strings.Repeat(frameAcross, max(width-textWidth(frameBottomLeft+frameBottomRight), 0)) + frameBottomRight
	return append(lines, line{gapRun(indent), boxRun(bottom)})
}

// commandRows are a command laid in rows of a width, as DESIGN.md's TUI lays a line wider than its frame: the prompt's
// mark before it, its words a space apart, a row breaking between them; each row it goes on in opens with the mark
// Neovim's showbreak sets, and a word wider than a row breaks inside it. Each word copies the command whole, so a
// reader copies it with y however it wraps.
func commandRows(command string, width int) []line {
	words := []word{}
	for written := range strings.FieldsSeq(command) {
		words = append(words, word{runs: []run{{text: written, kind: kindCode, highlighted: false, address: "", copied: command, tone: 0, cites: noCitation, opens: document.PageOf(document.PageNone)}}, spaceBefore: wordSpace{kind: kindCode, highlighted: false, opens: document.PageOf(document.PageNone)}})
	}
	prompt := line{plainRun(look.PromptMark, kindPrompt), gapRun(spaceWidth)}
	return packed(prompt, line{plainRun(codeGoesOnMark, kindFaint)}, words, width)
}

// boxRun is a piece of a box's edge, muted as the page draws the Command's hairline, so the box shows on any ground.
func boxRun(edge string) run {
	return run{text: edge, kind: kindMuted, highlighted: false, address: "", copied: "", tone: 0, cites: noCitation, opens: document.PageOf(document.PageNone)}
}

// table lays out a table's rows a line each, each cell in a column as wide as the widest cell of its own, the last
// wrapping under itself. Where the columns would leave the last less room than it needs, each row is words that
// wrap, its cells parted by the place mark and its lines after the first standing in under it, as a point's do, so a
// narrow terminal cuts no cell off and each row shows where it starts.
func (layout layout) table(table document.Table, indent int) []line {
	widths := layout.columnWidths(table.Rows)
	lastColumn := indent
	for _, width := range widths[:max(len(widths)-1, 0)] {
		lastColumn += width + columnGap
	}
	columned := layout.width-lastColumn >= narrowestLastColumn
	lines := []line{}
	for _, row := range table.Rows {
		lead := line{gapRun(indent)}
		if columned {
			lines = append(lines, layout.columnedRow(lead, row.Cells, widths, indent)...)
			continue
		}
		lines = append(lines, layout.continued(lead, layout.flowingCells(row.Cells), indent+bulletHang)...)
	}
	return lines
}

// columnedRow lays out a row's cells after its lead, each but the last padded to its column's width, the last
// wrapping under itself.
func (layout layout) columnedRow(lead line, cells []document.Cell, widths []int, column int) []line {
	for place, cell := range cells {
		words := layout.words(cell.Spans, cellLook(place))
		if place == len(cells)-1 {
			return layout.continued(lead, words, column)
		}
		lead = append(append(lead, wordRuns(words)...), gapRun(widths[place]+columnGap-wordsWidth(words)))
		column += widths[place] + columnGap
	}
	return []line{lead}
}

// flowingCells are a row's cells as words in a line, the place mark between two cells.
func (layout layout) flowingCells(cells []document.Cell) []word {
	words := []word{}
	for place, cell := range cells {
		words = markedWords(words, layout.words(cell.Spans, cellLook(place)), placeMark)
	}
	return words
}

// cellLook is how a cell of a row reads (DESIGN.md, Table): the first names the row, and the rest read as text.
func cellLook(place int) kind {
	if place == 0 {
		return kindStrong
	}
	return kindText
}

// columnWidths are the widths of the rows' columns, each as wide as its widest cell laid in a line.
func (layout layout) columnWidths(rows []document.Row) []int {
	widths := []int{}
	for _, row := range rows {
		for place, cell := range row.Cells {
			if place == len(widths) {
				widths = append(widths, 0)
			}
			widths[place] = max(widths[place], wordsWidth(layout.words(cell.Spans, kindText)))
		}
	}
	return widths
}

// bullet lays out words as a point: its mark, then the words, the lines after the first standing in under them.
func (layout layout) bullet(words []word, indent int) []line {
	lead := line{gapRun(indent), plainRun(look.PointMark+space, kindFaint)}
	return layout.continued(lead, words, indent+bulletHang)
}

// codeLines lays out text line for line at an indent, as it is written: never wrapped.
func codeLines(code string, indent int) []line {
	lines := []line{}
	for written := range strings.SplitSeq(code, lineEnd) {
		lines = append(lines, line{gapRun(indent), plainRun(written, kindMuted)})
	}
	return lines
}

// periodText writes a period: its start and its end, a known month as its year and its number.
func periodText(period document.Period) string {
	return monthText(period.Start) + space + rangeMark + space + monthText(period.End)
}

func monthText(month document.Month) string {
	switch typed := month.(type) {
	case document.KnownMonth:
		return typed.Start.Format(monthLayout)
	case document.CurrentMonth:
		return typed.Text
	}
	return ""
}

// markedWords are two runs of words with a mark between them where both are there: a title and its subtitle, words
// and their place.
func markedWords(first, second []word, mark string) []word {
	if len(first) == 0 || len(second) == 0 {
		return append(first, second...)
	}
	return append(append(first, textWords(mark, kindMuted)...), second...)
}

func blankLines() []line {
	return make([]line, blockGap)
}
