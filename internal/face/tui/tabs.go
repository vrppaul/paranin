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

// The marks of the layout itself: what parts a subtitle from its place, and a listing's title from its line, as the
// page parts them
const (
	placeMark  = "·"
	listingEnd = ":"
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
	// view is the view of the tab it shows, filtered by a word; PageNone where it shows the tab whole
	view document.Page
}

// laidTab is a tab laid out for a size: what the keys move through on it, and what stays in sight over it.
type laidTab struct {
	lines []line
	// links are what a key goes to, in reading order, none on a tab the keys scroll
	links []laidLink
	// walk is how j and k go over the links: from link to link, or choosing one in sight, as on a post
	walk linkWalk
	// opening is the place among the links of the one the keys stand on as the tab opens, noLink where none is chosen
	opening int
	// opensAtTop is whether the tab stays at its top, that link out of sight, till a key stands on a link, as the
	// résumé's first screen does
	opensAtTop bool
	// groups are the blog's list's groups, whose names stay in sight while their tiles scroll
	groups []laidGroup
	// split is the column what stays in sight over the lines' left part ends at, gap and all, 0 where nothing does
	split int
	// sections are the line each named section starts at, a post's heading's or a series' group's
	sections map[string]int
	// outline is a post's Outline, none on any other tab
	outline laidOutline
	// margin are the marks the lines hang in the page's margin, the experience's career's bar
	margin []marginMark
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
// beside it those details as the brief, headed by the address, the first way to reach the author; and the roles for
// the career's line under them. Its kind is its head's, read once by openingBody.
type briefOpening struct {
	head    document.Head
	resume  document.HeadResume
	brief   []document.Fact
	address []document.Span
	career  []document.Entry
}

// projectOpening is a project's opening: its head as the page lays it, then all its blocks, its sections among them,
// then its end. Its kind is its head's, read once by openingBody.
type projectOpening struct {
	head    document.Head
	project document.HeadProject
	blocks  []document.Block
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

// listBody is the blog's list, its head and its groups, as the page's: one tab, the blog's first window. Its kind is
// its head's, read once by openingBody.
type listBody struct {
	head   document.Head
	list   document.HeadList
	groups []document.Block
}

// postBody is a post, as the page draws it: one tab, the blog's window after its list's. Its kind is its head's, read
// once by openingBody.
type postBody struct {
	post document.Document
	kind document.HeadPost
}

// noticeBody is a notice, laid out as a post's article is: one tab.
type noticeBody struct {
	notice document.Document
}

func (briefOpening) tabBody()   {}
func (projectOpening) tabBody() {}
func (plainOpening) tabBody()   {}
func (titledSection) tabBody()  {}
func (listBody) tabBody()       {}
func (postBody) tabBody()       {}
func (noticeBody) tabBody()     {}

// tabsOf lays a document's tabs out as the TUI shows them, as document.TabsOf parts it: the blog's list, filtered or
// not, and a post whole are one tab each, which the blog's session names as its windows (Model.windows).
func tabsOf(composed document.Document) []tab {
	head := composed.Head
	page := head.Page
	parted := document.TabsOf(composed)
	opening := parted.Opening
	whole := document.PageOf(document.PageNone)
	tabs := []tab{{page: page, place: 0, title: document.PlainText(opening.Title), slug: opening.Slug, body: openingBody(composed, opening), view: whole}}
	for _, shown := range parted.Rest {
		tabs = append(tabs, tab{page: page, place: len(tabs), title: document.PlainText(shown.Title), slug: shown.Slug, body: titledSection{blocks: shown.Blocks}, view: whole})
	}
	return tabs
}

// openingBody is what a document's first tab shows: its brief as neofetch prints a system, or by the kind of its page
// a project's head and its blocks, a post or a notice whole, the blog's list, or the head as it is.
func openingBody(composed document.Document, opening document.Opening) tabBody {
	head, blocks := composed.Head, opening.Blocks
	switch kind := head.Kind.(type) {
	case document.HeadResume:
		if briefed := opening.Brief; briefed != nil {
			return briefOpening{head: head, resume: kind, brief: briefed.Brief.List, address: briefed.Address(), career: briefed.Roles}
		}
	case document.HeadProject:
		return projectOpening{head: head, project: kind, blocks: blocks}
	case document.HeadPost:
		return postBody{post: composed, kind: kind}
	case document.HeadNotice:
		return noticeBody{notice: composed}
	case document.HeadList:
		return listBody{head: head, list: kind, groups: blocks}
	case document.HeadContact, document.HeadIndex, document.HeadCV, document.HeadTab, document.HeadView:
	}
	return plainOpening{head: head, blocks: blocks}
}

// layout lays a tab out in lines of a width, on a page of a number of rows, on a day; the site writes the address
// each link leads to, and siteWords are the site's words of the frame a post and the blog's list lay out round them.
type layout struct {
	site      routes.Site
	siteFrame compose.Frame
	width     int
	// pageRows are how many rows the page shows
	pageRows int
	// today is the day a role still held runs to on the career's line
	today time.Time
	// unfolded are the roles whose description and the quotes whose rest the reader opened on the page laid out
	unfolded foldSet
	// place is where on a page the words laid out stand, which says what their links do and how a highlight reads
	place wordPlace
}

// wordPlace is where on a page words stand (DESIGN.md, The TUI).
type wordPlace int

const (
	// wordsOnPage are on any page but a post's: a highlight among them is a result worth seeing first, a link to a page
	// of the site opens it, and any other leads by the terminal's own click alone
	wordsOnPage wordPlace = iota
	// wordsAroundPost are a post's head and foot: a link to a page of the site opens it, and any other copies its
	// address, as the server opens no browser of the reader's
	wordsAroundPost
	// wordsInPostText are a post's text and its sources (DESIGN.md, Article): their links do as those around the post,
	// staying underlined, and a highlight among them is a term the post defines, drawn strong as well
	wordsInPostText
)

// tab lays out a tab as its body says: the résumé's brief alone, as about.go lays it out; another opening's head, then
// its blocks; a section under its title, in the titles' font; another section as it is; the blog's list, a post and a
// notice as list.go and post.go lay them out.
func (layout layout) tab(shown tab) laidTab {
	switch body := shown.body.(type) {
	case briefOpening:
		return layout.about(body)
	case projectOpening:
		return linesAlone(stacked(stacked(layout.projectHead(body.head, body.project), layout.blocks(body.blocks, 0).lines), layout.projectEnd(body.project.Project)))
	case plainOpening:
		return linesAlone(stacked(layout.head(body.head), layout.blocks(body.blocks, 0).lines))
	case titledSection:
		laid := linkedTab(stackedLinks(unlinked(layout.titleRows(shown.title)), layout.blocks(body.blocks, 0)))
		// the experience opens at its top, its head before its first fold (DESIGN.md, The TUI); the projects open on
		// their first tile
		laid.opensAtTop = holdsExperience(body.blocks)
		return laid
	case listBody:
		return layout.list(body.head, body.list, body.groups)
	case postBody:
		return layout.post(body.post, body.kind)
	case noticeBody:
		return layout.notice(body.notice)
	}
	return linesAlone(nil)
}

// linesAlone is a tab laid out in lines, with no link, no group of the blog's list, no named section and no mark in
// the margin.
func linesAlone(lines []line) laidTab {
	return laidTab{lines: lines, links: nil, walk: linkToLink, opening: 0, opensAtTop: false, groups: nil, split: 0, sections: nil, outline: noOutline(), margin: nil}
}

// stacked is lines above others, a blank row between the two where both hold lines.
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

// greeting is a greeting laid out, nothing where there is none.
func (layout layout) greeting(greeting string) []line {
	return layout.fill(textWords(greeting, kindMuted), 0)
}

// lead is a head's lead, the headline, laid out, nothing where the head has none.
func (layout layout) lead(head document.Head) []line {
	return layout.fill(layout.words(head.Lead, kindText), 0)
}

// subtitleLines are a subtitle with the place beside it, under the title.
func (layout layout) subtitleLines(subtitle []document.Span, location *document.Location) []line {
	return layout.fill(markedWords(layout.words(subtitle, kindText), layout.placeWords(location), placeMark), 0)
}

// placeWords are where the author is, each part muted as the site's words say it, the place mark between each two, as
// the page writes them.
func (layout layout) placeWords(location *document.Location) []word {
	words := []word{}
	for _, part := range location.Said(layout.siteFrame.Words.BasedIn.Fill) {
		words = markedWords(words, textWords(part, kindMuted), placeMark)
	}
	return words
}

// head lays out the title, with the site's cursor after it on the résumé, which greets the reader before it and says
// where the author is under it; the subtitle where the page has one, and the lead. A project's head is laid as the page
// lays it (projectHead).
func (layout layout) head(head document.Head) []line {
	title := layout.words(head.Title, kindStrong)
	lines := []line{}
	switch kind := head.Kind.(type) {
	case document.HeadResume:
		lines = slices.Concat(layout.greeting(kind.Greeting), layout.fill(withCursor(title), 0), layout.subtitleLines(kind.Role.Spans(), kind.Location))
	case document.HeadProject, document.HeadPost, document.HeadList, document.HeadContact, document.HeadNotice, document.HeadIndex,
		document.HeadCV, document.HeadTab, document.HeadView:
		lines = slices.Concat(layout.fill(title, 0), layout.subtitleLines(head.Subtitle(), nil))
	}
	return stacked(lines, layout.lead(head))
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

// blocks lays out blocks at an indent, a blank line between each two, with the links a key goes to among them, which
// only a tab that walks its links takes.
func (layout layout) blocks(blocks []document.Block, indent int) linkedLines {
	laid := unlinked([]line{})
	for index, block := range blocks {
		if index > 0 {
			laid.lines = append(laid.lines, blankLines()...)
		}
		laid = laid.followedBy(layout.block(block, indent))
	}
	return laid
}

// block lays out a block at an indent, with the links a key goes to among its lines, a list of projects' featured
// tiles, and the marks its lines hang in the margin, the experience's career's bar; a block that holds blocks, theirs.
// Any other block's links the terminal alone follows.
func (layout layout) block(block document.Block, indent int) linkedLines {
	var lines []line
	switch typed := block.(type) {
	case document.Section:
		title := unlinked(layout.fill(layout.words(typed.Title, kindStrong), indent))
		return title.followedBy(layout.blocks(typed.Blocks, indent+nestIndent))
	case document.Paragraph:
		lines = layout.fill(layout.words(typed.Spans, kindText), indent)
	case document.Table:
		lines = layout.table(typed, indent)
	case document.CodeBlock:
		lines = codeLines(typed.Text(), indent+nestIndent)
	case document.Facts:
		lines = layout.factBlock(typed.List, indent)
	case document.Experience:
		return layout.insetBy(indent).experience(typed).standingIn(indent)
	case document.Points:
		lines = layout.points(typed.List, indent)
	case document.Side:
		// a section's side under its words (DESIGN.md, The TUI)
		return layout.blocks(typed.Blocks, indent)
	case document.Clip:
		// a recording, which a cell cannot hold, stood in for by what it shows and its address (DESIGN.md, The TUI)
		lines = layout.standIn(typed.Plays, document.PlainText(typed.Shows), indent)
	case document.Reference:
		// the details set apart from the story by the quiet rule a post's sources stand under
		rule := unlinked([]line{quietRule(indent, layout.width-indent)})
		return stackedLinks(rule, layout.blocks(typed.Blocks(), indent))
	case document.ProjectList:
		return layout.insetBy(indent).projectTiles(typed).standingIn(indent)
	case document.Contents:
		lines = layout.contents(typed, indent)
	case document.List, document.Quote, document.Pause, document.Figure, document.Widget, document.Diagram, document.Chart, document.Card,
		document.Compare, document.Posts:
		// a post's and the blog's list's alone, which post.go and list.go lay out
	}
	return unlinked(lines)
}

// insetBy is the layout of the room an indent leaves, for a block laid out from the page's left edge that then stands
// in at the indent (linkedLines.standingIn).
func (layout layout) insetBy(indent int) layout {
	inset := layout
	inset.width = layout.width - indent
	return inset
}

// points lays out points at an indent, an entry's or a project's section's, each a bullet.
func (layout layout) points(points []document.Point, indent int) []line {
	lines := []line{}
	for _, point := range points {
		lines = append(lines, layout.bullet(layout.words(point.Spans, kindText), indent)...)
	}
	return lines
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
	labelRoom := max(width-textWidth(frameTopLeft+frameAcross+space+space+frameTopRight), 0)
	label := cutRuns([]run{plainRun(fact.Label, kindMuted)}, labelRoom)
	topRoom := labelRoom - runsWidth(label)
	// a screen narrower than the box's edges still gets a letter a row inside it
	inside := max(width-textWidth(frameDown+space)-textWidth(space+frameDown), 1)
	lines := []line{slices.Concat(line{gapRun(indent), boxRun(frameTopLeft + frameAcross + space)}, label, line{boxRun(space + strings.Repeat(frameAcross, topRoom) + frameTopRight)})}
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
		words = append(words, word{runs: []run{{text: written, kind: kindCode, highlighted: false, address: "", copied: command, tone: 0, cites: noCitation, action: nil, linkPart: notLink, goesOnLink: false}}, spaceBefore: wordSpace{kind: kindCode, highlighted: false, action: nil, linkPart: notLink, inPart: false}})
	}
	prompt := line{plainRun(look.PromptMark, kindPrompt), gapRun(spaceWidth)}
	return packed(prompt, line{plainRun(codeGoesOnMark, kindFaint)}, words, width)
}

// boxRun is a piece of a box's edge, muted as the page draws the Command's hairline, so the box shows on any ground.
func boxRun(edge string) run {
	return run{text: edge, kind: kindMuted, highlighted: false, address: "", copied: "", tone: 0, cites: noCitation, action: nil, linkPart: notLink, goesOnLink: false}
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
