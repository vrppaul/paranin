package tui

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
	"github.com/vrppaul/paranin/internal/routes"
)

// A post's columns (DESIGN.md, The TUI), beside its Outline's and its sources', look.Rail and look.Aside wide: the gap
// after the Outline; its paragraphs' numbers and the gap after them; its text at the measure a paragraph is read at;
// the gap before the sources beside the text; and the width its title wraps at, a few words a line, as the page holds
// it
const (
	outlineGap   = 4
	numberWidth  = 4
	numberGap    = 2
	textMeasure  = 66
	sourcesGap   = 4
	titleMeasure = 44
)

// How a post's columns add up: the column its text starts at, after the numbers; the numbers and the text together;
// the width the sources stand beside the text from; and the width the Outline stands beside them from
const (
	textColumn   = numberWidth + numberGap
	articleWidth = textColumn + textMeasure
	sourcesFrom  = articleWidth + sourcesGap + look.Aside
	outlineFrom  = look.Rail + outlineGap + sourcesFrom
)

// The marks of a post's body: the bar beside a quote and the room it takes before the quote's words, the rows of air
// a pause keeps above and below it on top of the row its block keeps, and what opens each row of a line of code that
// goes on under itself, as Neovim's showbreak marks it
const (
	quoteBar       = "▎"
	quoteRoom      = 2
	pauseAir       = 1
	codeGoesOnMark = "↪ "
)

// How a post's parts stand apart: the rows between its head and its body and between its body and its panes; the
// room inside a frame of code at each side, and above and below what it holds; how far into a frame's top edge its
// name stands; and the gap between the panes' heading and the way to all of them, and between the word before where
// the post is discussed and the places
const (
	partRows       = 2
	framePadding   = 2
	frameRowsRound = 1
	frameNameInset = 2
	headingGap     = 4
	discussGap     = 2
)

// The columns of a post's panes standing one under the other
const oneUnderAnother = 1

// postShape is how a post stands, by the columns its page has room for (DESIGN.md, The TUI).
type postShape int

const (
	// narrowPost is its numbers and its text alone, its sources at the text's end, its panes one under the other
	narrowPost postShape = iota
	// sourcedPost has its sources beside its text and its head's facts beside its title, its panes side by side
	sourcedPost
	// outlinedPost has its Outline at its left as well
	outlinedPost
)

// postShapeOf is how a post stands on a page of a width: with its Outline and its sources beside its text each from
// the width it needs.
func postShapeOf(width int) postShape {
	switch {
	case width >= outlineFrom:
		return outlinedPost
	case width >= sourcesFrom:
		return sourcedPost
	}
	return narrowPost
}

// width is how wide a post of the shape stands on a page of a width: its numbers and its text alone no wider than the
// page.
func (shape postShape) width(page int) int {
	switch shape {
	case sourcedPost:
		return sourcesFrom
	case outlinedPost:
		return outlineFrom
	case narrowPost:
	}
	return min(page, articleWidth)
}

// articleStart is the column the post's numbers stand from: after the Outline and its gap where it stands.
func (shape postShape) articleStart() int {
	switch shape {
	case outlinedPost:
		return look.Rail + outlineGap
	case narrowPost, sourcedPost:
	}
	return 0
}

// sourcesBeside is whether the post's sources stand beside its text.
func (shape postShape) sourcesBeside() bool {
	switch shape {
	case sourcedPost, outlinedPost:
		return true
	case narrowPost:
	}
	return false
}

// sourcesStart is the column the sources beside the post's text stand from.
func (shape postShape) sourcesStart() int {
	return shape.articleStart() + articleWidth + sourcesGap
}

// post lays out a post (DESIGN.md, The TUI) as an article in the columns it has room for, its facts in its head, beside
// its title or under its lead, and the panes at its foot.
func (layout layout) post(post document.Document, kind document.HeadPost) laidTab {
	layout.place = wordsAroundPost
	shape := postShapeOf(layout.width)
	width := shape.width(layout.width)
	factsLaid := layout
	factsLaid.width = width
	if shape.sourcesBeside() {
		factsLaid.width = look.Aside
	}
	footed := layout
	footed.width = width - shape.articleStart()
	return layout.article(post, shape, factsLaid.postFacts(kind), footed.panes(kind.Place, shape.sourcesBeside()))
}

// notice lays out a notice (DESIGN.md, The TUI) as a post's article is laid out, with no facts in its head and no panes
// at its foot.
func (layout layout) notice(notice document.Document) laidTab {
	layout.place = wordsAroundPost
	return layout.article(notice, postShapeOf(layout.width), nil, unlinked(nil))
}

// article lays out an article, a post's or a notice's, in the middle of the page, in the columns of a shape: its head
// with its facts; its body numbered in the margin, its sources beside the lines that cite them or at its end under a
// rule; the panes at its foot, where it has any; with the line each heading stands at, and the Outline, which stands in
// sight beside its body as it scrolls. Its links, which j and k choose in sight, are gathered column by column, so a
// link a line breaks stays one beside another, and stand in reading order.
func (layout layout) article(composed document.Document, shape postShape, facts []line, panes linkedLines) laidTab {
	width := shape.width(layout.width)
	headed, numbered := layout, layout
	headed.width, numbered.width = width, min(width, articleWidth)
	numbered.place = wordsInPostText
	head := headed.articleHead(composed.Head, facts, shape).followedBy(unlinked(make([]line, partRows)))
	body := article{layout: numbered, paragraphs: 0, headings: map[string]int{}, drawingRoom: numbered.width - textColumn, reaching: nil}
	if shape.sourcesBeside() {
		body.drawingRoom += sourcesGap + look.Aside
	}
	lines := slices.Concat(head.lines, shiftedLines(body.body(composed.Blocks, len(head.lines)), shape.articleStart()))
	notes := document.NotesOf(composed.Blocks)
	var laidOut linkedLines
	if shape.sourcesBeside() {
		sourced := numbered
		sourced.width = look.Aside
		moved, beside := sourced.sourcesBeside(lines, len(head.lines), notes, body.reaching, body.headings)
		laidOut = besideLinks(head.followedBy(wordLinked(moved[len(head.lines):])), shape.sourcesStart(), wordLinked(beside))
	} else {
		laidOut = head.followedBy(wordLinked(stacked(lines, numbered.sources(notes))[len(head.lines):]))
	}
	bodyEnd := len(laidOut.lines)
	if len(panes.lines) > 0 {
		laidOut = laidOut.followedBy(unlinked(make([]line, partRows))).followedBy(panes.standingIn(shape.articleStart()))
	}
	shift := (layout.width - width) / sides
	laid := linkedTab(laidOut.standingIn(shift))
	laid.links, laid.walk, laid.opening, laid.sections = inReadingOrder(laid.links), linkInSight, noLink, body.headings
	if shape == outlinedPost {
		outlined := layout
		outlined.width = marginHang + look.Rail
		laid.split, laid.outline = shift+shape.articleStart(), outlined.outline(composed.Blocks, body.headings, len(head.lines), bodyEnd)
	}
	return laid
}

// inReadingOrder are links gathered column by column in reading order: line by line from the top, and on a line from
// the left.
func inReadingOrder(links []laidLink) []laidLink {
	ordered := slices.Clone(links)
	slices.SortStableFunc(ordered, func(first, second laidLink) int {
		return cmp.Or(cmp.Compare(first.top, second.top), cmp.Compare(first.across().start, second.across().start))
	})
	return ordered
}

// shiftedLines are lines standing a number of columns further in.
func shiftedLines(lines []line, by int) []line {
	moved := make([]line, 0, len(lines))
	for _, shown := range lines {
		moved = append(moved, append(line{gapRun(by)}, shown...))
	}
	return moved
}

// articleHead is an article's head (DESIGN.md, PostHead): its title bold, a few words a line, its lead under it, and
// its facts laid out, a post's the day it came out, its series and where it stands in it, and its tags: beside the
// title in the sources' column where the article has one, under the lead where not; the links among them gathered
// column by column.
func (layout layout) articleHead(head document.Head, facts []line, shape postShape) linkedLines {
	titled, led := layout, layout
	titled.width, led.width = min(layout.width, titleMeasure), min(layout.width, look.PostLead)
	intro := stacked(titled.fill(layout.words(head.Title, kindStrong), 0), led.fill(layout.words(head.Lead, kindText), 0))
	if !shape.sourcesBeside() {
		return wordLinked(stacked(intro, facts))
	}
	return besideLinks(wordLinked(intro), shape.sourcesStart(), wordLinked(facts))
}

// postFact is a fact of a post's head: its label, and its value's words.
type postFact struct {
	label string
	value []word
}

// versionFacts are the facts of the version of a post read: its day, or the word a draft gives in its place, and under
// it the note of a version a reader may rather read, the newer over an older version or the original a translation is
// older than; none where the head names no version. gochecksumtype holds the switch to every kind.
func (layout layout) versionFacts(read document.Version) []postFact {
	label, frame := layout.siteFrame.Words.Version, layout.siteFrame
	switch version := read.(type) {
	case document.VersionOut:
		day := postFact{label: label, value: textWords(frame.Day(version.Day), kindText)}
		if version.Outdated == nil {
			return []postFact{day}
		}
		return []postFact{day, {label: "", value: layout.versionNoteWords(version.Outdated.Spans())}}
	case document.VersionOlder:
		return []postFact{
			{label: label, value: textWords(frame.Day(version.Day), kindText)},
			{label: "", value: layout.versionNoteWords(version.NewerSpans(frame.Day(version.Newer.Day)))},
		}
	case document.VersionDraft:
		return []postFact{{label: label, value: textWords(version.Word, kindText)}}
	}
	return []postFact{}
}

// postFacts lays out a post's facts, each value in a column after the widest label, those the post has.
func (layout layout) postFacts(post document.HeadPost) []line {
	labels := layout.siteFrame.Words
	facts := layout.versionFacts(post.Version)
	if series := post.Place.Series; series != nil {
		partOf := layout.siteFrame.PartOf(series.Reading(), len(series.Parts))
		facts = append(facts, postFact{label: labels.Series, value: append(layout.words(series.Title, kindText), textWords(partOf, kindMuted)...)})
	}
	if len(post.Languages) > 0 {
		facts = append(facts, postFact{label: labels.Language, value: layout.languageWords(post.Languages)})
	}
	if len(post.Filters) > 0 {
		tags := []word{}
		for _, filter := range post.Filters {
			tags = append(tags, filterWord(filter, filter.Page))
		}
		facts = append(facts, postFact{label: labels.Tags, value: tags})
	}
	column := 0
	for _, fact := range facts {
		column = max(column, textWidth(fact.label)+columnGap)
	}
	lines := []line{}
	for _, fact := range facts {
		lines = append(lines, layout.continued(line{gapRun(0), plainRun(padded(fact.label, column), kindMuted)}, fact.value, column)...)
	}
	return lines
}

// languageWords are a post's languages as its head lists them, a dot between two, each other a link to its web page.
func (layout layout) languageWords(languages []document.Language) []word {
	words := []word{}
	for _, language := range languages {
		words = markedWords(words, layout.words(language.Spans(), kindText), placeMark)
	}
	return words
}

// versionNoteWords are what a post says under its day of the version a reader may rather read (DESIGN.md, PostHead):
// the arrow in the accent, then the note's words, a link to that version, bold on the tint. An older version's note
// names the newer that stands over it, and a translation's older than its original names the original.
func (layout layout) versionNoteWords(note []document.Span) []word {
	form := run{text: "", kind: kindStrong, highlighted: true, address: "", copied: "", tone: 0, cites: noCitation, action: nil, linkPart: notLink, goesOnLink: false}
	return append([]word{wordOf(look.VersionNoteMark, kindLookMark)}, layout.formWords(note, form)...)
}

// article lays out a post's body: its layout, how many of its paragraphs it has numbered so far, and the line of the
// post each heading stands at, by its anchor.
type article struct {
	layout     layout
	paragraphs int
	headings   map[string]int
	// drawingRoom is how many cells a drawing may take from the text's column: the text's, and the sources' and the
	// gap before them where they stand beside the text, as the page gives a diagram
	drawingRoom int
	// reaching are the rows of the drawings laid out so far that reach past the text's column, which no source stands
	// beside
	reaching []rowSpan
}

// rowSpan is a run of a post's lines: the line it starts at, and how many it takes.
type rowSpan struct {
	start int
	rows  int
}

// body lays out the blocks of a post's body or of a section in the text's column, starting at a line of the post, a
// row of nothing between each two: each section under its heading, bold, whose line it keeps by the heading's anchor,
// and the paragraphs numbered in the margin.
func (writing *article) body(blocks []document.Block, from int) []line {
	lines := []line{}
	for _, block := range blocks {
		section, isSection := block.(document.Section)
		if !isSection {
			laid := writing.block(block, textColumn, true)
			if laid.drawnWidth > writing.layout.width-textColumn {
				writing.reaching = append(writing.reaching, rowSpan{start: stackedFrom(from, lines), rows: len(laid.lines)})
			}
			lines = stacked(lines, laid.lines)
			continue
		}
		start := stackedFrom(from, lines)
		writing.headings[section.Name] = start
		heading := writing.layout.fill(writing.layout.words(section.Title, kindStrong), textColumn)
		lines = stacked(lines, stacked(heading, writing.body(section.Blocks, stackedFrom(start, heading))))
	}
	return lines
}

// laidBlock is a block of a post laid out: its lines, and how many cells it draws diagrams across, none where it draws
// none or stands in for them.
type laidBlock struct {
	lines      []line
	drawnWidth int
}

// undrawn is a block of lines that draws no diagram.
func undrawn(lines []line) laidBlock {
	return laidBlock{lines: lines, drawnWidth: 0}
}

// stackedFrom is the line of the post that lines stacked under others, which start at a line, start at.
func stackedFrom(from int, above []line) int {
	if len(above) == 0 {
		return from
	}
	return from + len(above) + blockGap
}

// blocks lays out the blocks a quote holds from a column, a row of nothing between each two, no paragraph numbered.
func (writing *article) blocks(blocks []document.Block, column int) []line {
	lines := []line{}
	for _, block := range blocks {
		lines = stacked(lines, writing.block(block, column, false).lines)
	}
	return lines
}

// block lays out a block of a post that is no section from a column (DESIGN.md, Article), and the cells it draws
// diagrams across: a diagram, a chart or a comparison is laid out for the room a drawing may take, once, and drawn or
// stood in by what that gives; any other block draws none.
func (writing *article) block(block document.Block, column int, numbered bool) laidBlock {
	if diagram, isDiagram := block.(document.Diagram); isDiagram {
		return writing.drawnOrStoodIn(compose.MarkedDiagram(diagram.Drawing, writing.drawingRoom), diagram.Live, diagram.Alt, diagram.Caption, column)
	}
	if chart, isChart := block.(document.Chart); isChart {
		return writing.drawnOrStoodIn(compose.MarkedChart(chart, writing.drawingRoom), chart.Live, chart.Alt, chart.Caption, column)
	}
	if compare, isCompare := block.(document.Compare); isCompare {
		return writing.compare(compare, column)
	}
	return undrawn(writing.textBlock(block, column, numbered))
}

// textBlock lays out a block of a post that draws no diagram from a column: a paragraph numbered where it is numbered,
// a table, code in a frame, a list, a quote, a pause, a picture, a widget and a card in a frame.
func (writing *article) textBlock(block document.Block, column int, numbered bool) []line {
	layout := writing.layout
	switch typed := block.(type) {
	case document.Paragraph:
		words := layout.words(typed.Spans, kindText)
		if !numbered {
			return layout.fill(words, column)
		}
		writing.paragraphs++
		number := strconv.Itoa(writing.paragraphs)
		lead := line{gapRun(column - numberGap - textWidth(number)), plainRun(number, kindFaint), gapRun(numberGap)}
		return layout.continued(lead, words, column)
	case document.Table:
		return layout.articleTable(typed, column)
	case document.CodeBlock:
		return layout.codeFrame(typed, column)
	case document.List:
		return writing.list(typed, column)
	case document.Quote:
		return writing.quote(typed, column)
	case document.Pause:
		return layout.pause(column)
	case document.Figure:
		return layout.framedStandIn(imageLabel, typed.Picture, typed.Alt, typed.Caption, column)
	case document.Widget:
		return layout.widget(typed, column)
	case document.Card:
		return layout.card(typed, column)
	case document.Diagram, document.Chart, document.Compare:
		// block draws them, with the cells they take
	case document.Section, document.Facts, document.Experience, document.Points, document.Side, document.Clip,
		document.Reference, document.ProjectList, document.Contents, document.Posts:
		// body lays out the body's sections, and the load refuses a heading inside a list's item or a quote; a post's
		// body holds none of the résumé's blocks, a project's nor the blog's list
	}
	return nil
}

// drawnOrStoodIn lays out a diagram or a chart, laid out for the room a drawing may take, from a column: in its box
// marks where it fits that room, and the cells it takes; else, since a wrapped picture is no picture, as a picture
// stands in, by the post's page at it, its alt text and its caption.
func (writing *article) drawnOrStoodIn(marked compose.MarkedDrawing, live document.Anchor, alt, caption string, column int) laidBlock {
	if marked.Width > writing.drawingRoom {
		return undrawn(writing.layout.captionedStandIn(live, alt, caption, column))
	}
	return laidBlock{lines: writing.layout.drawn(marked.Marks, caption, column), drawnWidth: marked.Width}
}

// articleTable lays out a table of a post from a column, its header over its rows.
func (layout layout) articleTable(table document.Table, column int) []line {
	return layout.table(document.Table{Header: table.Header, Rows: slices.Concat(headerRows(table.Header), table.Rows)}, column)
}

// headerRows are a table's header as rows over its own, none where it has none.
func headerRows(header document.Row) []document.Row {
	if len(header.Cells) == 0 {
		return nil
	}
	return []document.Row{header}
}

// list lays out a list from a column, inside the text's, so its marks never read as the paragraphs' numbers: each
// item's mark, a faint dash or its number muted, the numbers standing to their right edge; its words after the widest
// mark, standing in under themselves.
func (writing *article) list(list document.List, column int) []line {
	marks := make([]string, 0, len(list.Items))
	for index := range list.Items {
		mark := look.PointMark
		if list.Ordered {
			mark = list.Number(index)
		}
		marks = append(marks, mark)
	}
	markKind, markWidth := kindFaint, 0
	if list.Ordered {
		markKind = kindMuted
	}
	for _, mark := range marks {
		markWidth = max(markWidth, textWidth(mark))
	}
	lines := []line{}
	for index, item := range list.Items {
		lead := line{gapRun(column + markWidth - textWidth(marks[index])), plainRun(marks[index], markKind), gapRun(spaceWidth)}
		lines = append(lines, writing.item(item, lead, column+markWidth+spaceWidth)...)
	}
	return lines
}

// item lays out an item of a list after its mark's lead, as wide as a column, its blocks laid out in the room right of
// it, each under the one before, a list among them: its first block's first line on the mark's line, its first words,
// a picture's alt text, a code frame's top, a quote's or a table's first line, or a list's first mark; the lines after
// it standing in at the column; the mark alone where it holds no block.
func (writing *article) item(item document.Item, lead line, column int) []line {
	inside := article{layout: writing.layout, paragraphs: 0, headings: nil, drawingRoom: writing.layout.width - column, reaching: nil}
	inside.layout.width = writing.layout.width - column
	laid := []line{}
	for _, block := range item.Blocks {
		laid = append(laid, inside.block(block, 0, false).lines...)
	}
	if len(laid) == 0 {
		return []line{lead}
	}
	lines := []line{slices.Concat(lead, laid[0])}
	for _, shown := range laid[1:] {
		lines = append(lines, slices.Concat(line{gapRun(column)}, shown))
	}
	return lines
}

// quote lays out a quote from a column: its blocks, none numbered, each line after a bar as the page draws it; where it
// folds, the blocks before the fold, then the line that opens the rest, which stands under it while the reader holds
// it open (DESIGN.md, The TUI).
func (writing *article) quote(quote document.Quote, column int) []line {
	inside := article{layout: writing.layout, paragraphs: 0, headings: nil, drawingRoom: writing.layout.width - column - quoteRoom, reaching: nil}
	inside.layout.width = writing.layout.width - column - quoteRoom
	bar := line{gapRun(column), plainRun(quoteBar, kindQuoteBar), gapRun(quoteRoom - textWidth(quoteBar))}
	inner := inside.blocks(quote.Blocks, 0)
	if len(quote.Folded) > 0 {
		inner = append(inner, inside.foldedQuote(quote)...)
	}
	inner = stacked(inner, inside.blocks(quote.Tail, 0))
	lines := []line{}
	for _, shown := range inner {
		lines = append(lines, slices.Concat(bar, shown))
	}
	return lines
}

// foldedQuote lays out what a quote holds after its fold: the line that opens it, and under that line, while the
// reader holds it open, its blocks.
func (writing *article) foldedQuote(quote document.Quote) []line {
	key := quoteKey{name: quote.Fold}
	words := writing.layout.siteFrame.Words
	mark, shown, open := look.QuoteShutMark, words.QuoteWhole, writing.layout.unfolded[key]
	if open {
		mark, shown = look.QuoteOpenMark, words.Hide
	}
	fold := writing.layout.toggleLine(togglingFold{fold: key}, mark, shown)
	if !open {
		return fold
	}
	return stacked(fold, writing.blocks(quote.Folded, 0))
}

// pause lays out a pause (DESIGN.md, Article): three stars faint in the middle of the text's column, a row of air more
// above and below.
func (layout layout) pause(column int) []line {
	stars := line{gapRun(column + (layout.width-column-textWidth(look.PauseMark))/sides), plainRun(look.PauseMark, kindFaint)}
	return slices.Concat(make([]line, pauseAir), []line{stars}, make([]line, pauseAir))
}

// captionedStandIn lays out a diagram or a chart too wide to draw from a column as a terminal, which draws neither,
// shows it (docs/FOUNDATION.md §5.4): what stands in for it, then its caption muted, as the page sets it.
func (layout layout) captionedStandIn(target document.Target, alt, caption string, column int) []line {
	return append(layout.standIn(target, alt, column), layout.fill(textWords(caption, kindMuted), column)...)
}

// The label a picture's block sets into its top edge, as a code frame sets its language: the TUI's own word for what
// the block stands in for
const imageLabel = "image"

// framedStandIn lays out what a terminal cannot draw, a picture, from a column as a block in a quiet frame across the
// text's column, as code's (DESIGN.md, The TUI): a label saying what it stands in for set into the top edge; inside,
// its alt text, then its address faint, broken after its slashes where it is wider than the frame; its caption under
// the frame, muted. The frame's inside is one link, which copies the address; of its rows, those of the address alone
// lead to the picture by the terminal's own click as well.
func (layout layout) framedStandIn(label string, target document.Target, alt, caption string, column int) []line {
	address := layout.site.Address(target, routes.FormatChosen)
	copying := textCopy(address)
	inside := layout
	inside.width = layout.frameRoom(column)
	described := plainRun("", kindText)
	described.copied = address
	rows := append(inside.fill(inside.formWords([]document.Span{document.Text{Text: alt}}, described), 0), addressLines(address, inside.width, copying)...)
	frame := textFrame{left: line{plainRun(space+label+space, kindFaint)}, right: line{}, edge: kindQuietLine, leads: copying}
	return append(layout.framed(column, frame, rows), layout.fill(textWords(caption, kindMuted), column)...)
}

// addressLines are an address in lines of a width, faint, a link to it that copies it: broken after its slashes where
// it is wider, as print breaks a path, and a piece wider than a line where the line ends, so none of it is lost.
func addressLines(address string, width int, copying copyingText) []line {
	shown := linkRun("", kindFaint, copying)
	shown.address, shown.copied = address, address
	width = max(width, spaceWidth)
	lines, current := []line{}, ""
	for _, piece := range compose.SplitAfterSlashes(address) {
		if current != "" && textWidth(current+piece) > width {
			lines, current = append(lines, addressLine(current, shown)), ""
		}
		current += piece
		for textWidth(current) > width {
			shown.text = current
			head, rest := cutWord(word{runs: []run{shown}, spaceBefore: textSpace()}, width)
			lines, current = append(lines, append(line{gapRun(0)}, head.runs...)), runsText(rest.runs)
		}
	}
	if current == "" && len(lines) > 0 {
		return lines
	}
	return append(lines, addressLine(current, shown))
}

// addressLine is a line of an address, its text in the form of the address's runs.
func addressLine(text string, shown run) line {
	shown.text = text
	return line{gapRun(0), shown}
}

// drawn lays out a diagram's or a chart's box marks from a column (DESIGN.md, The TUI), each row of its marks a line,
// each run of marks of one kind a run of the kind the paint colours it by; its caption under it, muted, as a picture's.
func (layout layout) drawn(rows []compose.DiagramMarkRow, caption string, column int) []line {
	return append(markLines(rows, column), layout.fill(textWords(caption, kindMuted), column)...)
}

// markLines are a drawing's box marks from a column, each row of its marks a line.
func markLines(rows []compose.DiagramMarkRow, column int) []line {
	lines := []line{}
	for _, row := range rows {
		lines = append(lines, append(line{gapRun(column)}, diagramRuns(row)...))
	}
	return lines
}

// diagramRuns are a row of a diagram's marks as runs, the marks of one kind joined into one; a cell a wide glyph covers
// holds no glyph, since the glyph takes it.
func diagramRuns(row compose.DiagramMarkRow) line {
	runs := line{}
	for _, mark := range row {
		shown := diagramKindOf(mark)
		if last := len(runs) - 1; last >= 0 && runs[last].kind == shown {
			runs[last].text += mark.Glyph
			continue
		}
		runs = append(runs, plainRun(mark.Glyph, shown))
	}
	return runs
}

// diagramKindOf is the kind a diagram's mark is painted as: its marks muted, those of the box that is ours and of a new
// message's arrow in the accent; a name bold, a label in the text's colour, a new one's in the accent; a box's frame
// and its name muted. A refused message's arrow and label are in the error's colour, new or not.
func diagramKindOf(mark compose.DiagramMark) kind {
	switch mark.Kind {
	case compose.MarkBox:
		return accentWhere(mark.Ours)
	case compose.MarkArrow:
		if mark.Refused {
			return kindDiagramRefused
		}
		return accentWhere(mark.New)
	case compose.MarkName:
		return kindStrong
	case compose.MarkLabel:
		if mark.Refused {
			return kindDiagramRefused
		}
		if mark.New {
			return kindDiagramNewLabel
		}
		return kindText
	case compose.MarkLifeline, compose.MarkFrame:
		return kindMuted
	case compose.MarkBlank:
	}
	return kindText
}

// accentWhere is the kind of a diagram's mark: in the accent where it is marked out, muted where it is not.
func accentWhere(markedOut bool) kind {
	if markedOut {
		return kindDiagramAccent
	}
	return kindMuted
}

// widget lays out a widget from a column as a terminal, which runs none, shows it (DESIGN.md, The TUI): in a muted
// frame across the text's column, as the page's window, its name bold set into the top edge at the left and the dot and
// the word that say it runs at the right; inside, what stands in for it; its caption under the frame, muted, as the
// page sets it.
func (layout layout) widget(widget document.Widget, column int) []line {
	frame := textFrame{
		left:  line{plainRun(space+widget.Name+space, kindStrong)},
		right: line{plainRun(space+look.LiveMark, kindLiveMark), plainRun(space+layout.siteFrame.Words.Live+space, kindMuted)},
		edge:  kindMuted,
		leads: nil,
	}
	inside := layout
	inside.width = layout.frameRoom(column)
	return append(layout.framed(column, frame, inside.standIn(widget.Live, widget.Alt, 0)), layout.fill(textWords(widget.Caption, kindMuted), column)...)
}

// standIn lays out what stands in a terminal for a widget, a diagram or a Clip from a column, each part from a line of
// its own: its alt text, then the address of the post's page at it or the Clip's, faint, each a link there by the
// terminal's own click alone, so an address broken across lines leads there from each.
func (layout layout) standIn(target document.Target, alt string, column int) []line {
	address := layout.site.Address(target, routes.FormatChosen)
	return slices.Concat(layout.fill(layout.addressedWords(alt, address, kindText), column), layout.fill(layout.addressedWords(address, address, kindFaint), column))
}

// addressedWords are a text's words of a kind, a link to an address no key goes to, which y copies.
func (layout layout) addressedWords(text, address string, shown kind) []word {
	addressed := plainRun("", shown)
	addressed.address, addressed.copied = address, address
	return layout.formWords([]document.Span{document.Text{Text: text}}, addressed)
}

// codeFrame lays out a block of code from a column in a quiet frame across the text's column (DESIGN.md, The TUI): its
// language set into the top edge, each kind of word in its colour, a tab standing to the next of look.TabStop's stops,
// and a line wider than the frame going on under itself after the mark that says so, so no letter is lost; each line
// carries the whole block for y to copy once a search finds it. The frame's inside is one link, which copies the code
// as written.
func (layout layout) codeFrame(block document.CodeBlock, column int) []line {
	frame := textFrame{left: line{}, right: line{}, edge: kindQuietLine, leads: layout.copyingCode(block.Text())}
	if block.Language != "" {
		frame.left = line{plainRun(space+block.Language+space, kindFaint)}
	}
	return layout.framed(column, frame, codeRows(block, layout.frameRoom(column)))
}

// copyingCode copies a block's code as written: the command line naming a line of it by the code itself, and more by
// how many lines they are, in the site's words.
func (layout layout) copyingCode(code string) copyingText {
	lines := strings.Count(strings.TrimSuffix(code, lineEnd), lineEnd) + 1
	if lines == 1 {
		return textCopy(code)
	}
	return copyingText{text: code, named: layout.siteFrame.Words.CopiedLines.Of(lines)}
}

// textFrame is a frame of a post's text: what it sets into its top edge, at its left and at its right, the kind of
// line its edge is, and what its inside does as a link, none where it is no link.
type textFrame struct {
	left  line
	right line
	edge  kind
	leads linkAction
}

// room is blanks a width wide inside the frame: where the frame is a link, of its ground, going on it from the row
// above where it does.
func (frame textFrame) room(width int, goesOn bool) run {
	blanks := gapRun(width)
	if frame.leads == nil {
		return blanks
	}
	blanks.action, blanks.linkPart, blanks.goesOnLink = frame.leads, linkGround, goesOn
	return blanks
}

// inside is a row inside the frame: where the frame is a link, each run of it that is part of no link of its own taken
// into the frame's ground, as an image block's alt text and a line of code; the row as it is where the frame is none.
func (frame textFrame) inside(row line) line {
	if frame.leads == nil {
		return row
	}
	taken := slices.Clone(row)
	for index := range taken {
		if !taken[index].isLink() {
			taken[index].action, taken[index].linkPart = frame.leads, linkGround
		}
	}
	return taken
}

// frameRoom is how wide the rows inside a frame across the text's column from a column stand.
func (layout layout) frameRoom(column int) int {
	return layout.width - column - sides*(textWidth(frameDown)+framePadding)
}

// framed lays out rows in a frame across the text's column from a column, as tmux frames a pane: what the frame sets
// into its top edge, each as far in from its corner, and a row of room above and below the rows, which stand as wide
// as frameRoom says; where the frame is a link, every row inside it one link, its room the link's ground.
func (layout layout) framed(column int, frame textFrame, rows []line) []line {
	across := layout.width - column - sides*textWidth(frameDown)
	inset := strings.Repeat(frameAcross, frameNameInset)
	room := max(across-sides*frameNameInset, 0)
	left := cutRuns(frame.left, room)
	right := cutRuns(frame.right, room-runsWidth(left))
	between := strings.Repeat(frameAcross, room-runsWidth(left)-runsWidth(right))
	top := slices.Concat(
		line{gapRun(column), plainRun(frameTopLeft+inset, frame.edge)}, left, line{plainRun(between, frame.edge)}, right,
		line{plainRun(inset+frameTopRight, frame.edge)},
	)
	lines := []line{top}
	for index, shown := range slices.Concat(make([]line, frameRowsRound), rows, make([]line, frameRowsRound)) {
		row := append(line{frame.room(framePadding, index > 0)}, frame.inside(shown)...)
		lines = append(lines, slices.Concat(line{gapRun(column), plainRun(frameDown, frame.edge)}, row, line{frame.room(across-runsWidth(row), false), plainRun(frameDown, frame.edge)}))
	}
	bottom := plainRun(frameBottomLeft+strings.Repeat(frameAcross, max(across, 0))+frameBottomRight, frame.edge)
	return append(lines, line{gapRun(column), bottom})
}

// codeRows are a block of code's rows within a width: its runs, each in the kind its kind of word reads as, parted at
// each line's end, a tab written as the spaces to the next stop of its line, and a line going on under itself where it
// is wider, each row it goes on in opening with the mark that says so, faint.
func codeRows(block document.CodeBlock, width int) []line {
	copied := block.Text()
	rows := codeRowing{width: max(width, textWidth(codeGoesOnMark)+spaceWidth), rows: []line{}, current: line{}, used: 0, column: 0}
	for _, written := range block.Runs {
		shown := run{text: "", kind: codeKindOf(written.Kind), highlighted: false, address: "", copied: copied, tone: 0, cites: noCitation, action: nil, linkPart: notLink, goesOnLink: false}
		for _, letter := range written.Text {
			rows.add(letter, shown)
		}
	}
	return append(rows.rows, rows.current)
}

// codeRowing is a block of code being laid in rows of a width: the rows filled, the row being laid and how many
// columns it takes, and how far into its line of code the row being laid has come, which a tab's stops count from.
type codeRowing struct {
	width   int
	rows    []line
	current line
	used    int
	column  int
}

// add lays a letter of code of a run's form on the row being laid: a line's end opens the next line, a tab the spaces
// to the next stop, and a letter past the width opens a row it goes on in.
func (rowing *codeRowing) add(letter rune, form run) {
	text := string(letter)
	switch text {
	case lineEnd:
		rowing.open(line{}, 0)
		rowing.column = 0
		return
	case tabCharacter:
		text = strings.Repeat(space, look.TabStop-rowing.column%look.TabStop)
	}
	width := ansi.StringWidth(text)
	if rowing.used > 0 && rowing.used+width > rowing.width {
		rowing.open(line{plainRun(codeGoesOnMark, kindFaint)}, textWidth(codeGoesOnMark))
	}
	if last := len(rowing.current) - 1; last >= 0 && sameForm(rowing.current[last], form) {
		rowing.current[last].text += text
	} else {
		form.text = text
		rowing.current = append(rowing.current, form)
	}
	rowing.used += width
	rowing.column += width
}

// open ends the row being laid and opens the next, holding a lead of a width.
func (rowing *codeRowing) open(lead line, leadWidth int) {
	rowing.rows = append(rowing.rows, rowing.current)
	rowing.current, rowing.used = lead, leadWidth
}

// The tab a line of code may hold, which a face writes as the spaces to its next stop
const tabCharacter = "\t"

// codeKindOf is the kind a kind of word in code reads as (DESIGN.md, Article): a comment muted, punctuation faint,
// each other kind of colour its own, and every other word text. exhaustive holds the switch to every kind.
func codeKindOf(codeKind document.CodeKind) kind {
	switch codeKind {
	case document.CodeKeyword:
		return kindCodeKeyword
	case document.CodeString:
		return kindCodeString
	case document.CodeNumber:
		return kindCodeNumber
	case document.CodeFunction:
		return kindCodeFunction
	case document.CodeType:
		return kindCodeType
	case document.CodeBuiltin:
		return kindCodeBuiltin
	case document.CodeOperator:
		return kindCodeOperator
	case document.CodeVariable:
		return kindCodeVariable
	case document.CodeComment:
		return kindMuted
	case document.CodePunctuation:
		return kindFaint
	case document.CodeInserted:
		return kindCodeInserted
	case document.CodeDeleted:
		return kindCodeDeleted
	case document.CodePlain:
	}
	return kindText
}

// sources lays out a post's sources at the text's end (DESIGN.md, Article), in the text's column, each note once under
// a quiet rule; nothing where the post cites none.
func (layout layout) sources(notes []document.Note) []line {
	if len(notes) == 0 {
		return nil
	}
	noted := layout
	noted.width = layout.width - textColumn
	lines := []line{quietRule(textColumn, noted.width)}
	for _, note := range notes {
		lines = append(lines, shiftedLines(noted.noteLines(note), textColumn)...)
	}
	return lines
}

// sourcesBeside lays out a post's sources beside its lines, from a line on (DESIGN.md, Article): each note at the line
// that first cites it, or a row under the note before where that one runs on past it; none beside any other line, nor
// beside a drawing that reaches into their column, which starts a row clear of the last note above it, the lines
// after it and the headings among them moving down as far. It is the lines so moved, and the sources' lines.
func (layout layout) sourcesBeside(lines []line, from int, notes []document.Note, drawings []rowSpan, headings map[string]int) ([]line, []line) {
	beside, free, waiting, cited := []line{}, from, drawings, citedLines(lines)
	for _, note := range notes {
		for len(waiting) > 0 && waiting[0].start <= cited[note.Number] {
			lines, waiting, free = clearOfSources(lines, waiting, len(beside), free, headings)
			cited = citedLines(lines)
		}
		at := max(cited[note.Number], free)
		beside = slices.Concat(beside, make([]line, at-len(beside)), layout.noteLines(note))
		free = len(beside) + blockGap
	}
	for len(waiting) > 0 {
		lines, waiting, free = clearOfSources(lines, waiting, len(beside), free, headings)
	}
	return lines, beside
}

// clearOfSources moves the first of the drawings waiting down to start a row clear of the sources laid beside the
// lines above it, which end at a line, moving the lines after it and the headings among them as far; it is the lines
// so moved, the drawings still waiting, moved as far, and the line the next source may start at, past the drawing.
func clearOfSources(lines []line, waiting []rowSpan, sourcesEnd, free int, headings map[string]int) ([]line, []rowSpan, int) {
	drawing := waiting[0]
	moved := max(sourcesEnd+blockGap-drawing.start, 0)
	lines = slices.Insert(lines, drawing.start, make([]line, moved)...)
	for name, start := range headings {
		if start >= drawing.start {
			headings[name] = start + moved
		}
	}
	rest := make([]rowSpan, 0, len(waiting)-1)
	for _, later := range waiting[1:] {
		rest = append(rest, rowSpan{start: later.start + moved, rows: later.rows})
	}
	return lines, rest, max(free, drawing.start+moved+drawing.rows+blockGap)
}

// citedLines are the line among lines that first cites each note, by the note's number.
func citedLines(lines []line) map[int]int {
	cited := map[int]int{}
	for index, shown := range lines {
		for _, piece := range shown {
			if _, seen := cited[piece.cites]; !seen && piece.cites != noCitation {
				cited[piece.cites] = index
			}
		}
	}
	return cited
}

// noteLines are a note as a source stands (DESIGN.md, Article): its number, then its words muted, standing in under
// themselves.
func (layout layout) noteLines(note document.Note) []line {
	lead := line{gapRun(0), plainRun(strconv.Itoa(note.Number), kindLabel), gapRun(spaceWidth)}
	return layout.continued(lead, layout.words(note.Spans, kindMuted), runsWidth(lead))
}

// paneSide is a side of a post's foot: the name set into its pane's top edge, the post there, none on a side with
// nothing there, and what the side says then.
type paneSide struct {
	name      string
	neighbour *document.Neighbour
	none      string
}

// panes lays out a post's foot (DESIGN.md, Panes) from the text's column: a heading saying where its panes lead and
// the way to all of them, the blog's list or the series' group on the list by series, then the two panes, side by side
// or one under the other; then where the post is discussed.
func (layout layout) panes(place document.PostPlace, sideBySide bool) linkedLines {
	frame := layout.siteFrame
	foot := compose.FootOf(frame.Words, place)
	all := document.Link{Target: document.PageOf(document.PageBlog).InLanguage(frame.Words.Translation()), Spans: []document.Span{document.Text{Text: frame.Words.AllPosts}}}
	if series := place.Series; series != nil {
		all = document.Link{Target: series.Group, Spans: []document.Span{document.Text{Text: frame.Words.AllParts.Of(len(series.Parts))}}}
	}
	sides := foot.Sides
	after := paneSide{name: compose.PaneName(frame.Words, sides.After, place.Neighbours.After), neighbour: place.Neighbours.After, none: sides.After.None}
	before := paneSide{name: compose.PaneName(frame.Words, sides.Before, place.Neighbours.Before), neighbour: place.Neighbours.Before, none: sides.Before.None}
	title := slices.Concat(line{gapRun(textColumn), plainRun(foot.Heading, kindStrong), gapRun(headingGap)}, wordRuns(layout.words([]document.Span{all}, kindMuted)))
	lines := stackedLinks(wordLinked([]line{title}), layout.paneGrid(after, before, sideBySide).standingIn(textColumn))
	if len(place.Discussions) == 0 {
		return lines
	}
	discussed := []word{}
	for _, link := range place.Discussions {
		discussed = markedWords(discussed, layout.words([]document.Span{link}, kindText), placeMark)
	}
	lead := line{gapRun(textColumn), plainRun(frame.Words.Discuss, kindMuted), gapRun(discussGap)}
	return stackedLinks(lines, wordLinked(layout.continued(lead, discussed, runsWidth(lead))))
}

// paneGrid are a post's two panes as tmux splits a window, across the width the layout leaves after the text's column,
// sharing the line between them as the blog's tiles do, filling the width: side by side, the side before at the left,
// as the page sets them; else one under the other, the side after first. A pane that leads to a post is a link to it,
// as a tile of the blog's list is.
func (layout layout) paneGrid(after, before paneSide, sideBySide bool) linkedLines {
	sides, columns := []paneSide{after, before}, oneUnderAnother
	if sideBySide {
		sides, columns = []paneSide{before, after}, len(sides)
	}
	grid := filledGrid(columns, layout.width-textColumn)
	inside := layout
	inside.width = grid.inside()
	return grid.framed(inside.paneCells(sides))
}

// paneCells are sides of a post's foot as its grid's cells: each its name set into its top edge, bold where the pane
// leads somewhere, faint where not, what it holds, and the post it opens, none where it leads to none out.
func (layout layout) paneCells(sides []paneSide) []gridCell {
	cells := make([]gridCell, 0, len(sides))
	for _, side := range sides {
		nameKind, opens := kindFaint, document.PageOf(document.PageNone)
		if side.neighbour != nil {
			nameKind, opens = kindStrong, side.neighbour.Page
		}
		cells = append(cells, gridCell{label: line{plainRun(side.name, nameKind)}, words: tileWords{top: layout.paneWordsOf(side), foot: nil}, leads: side.neighbour != nil, opens: opens})
	}
	return cells
}

// paneWordsOf lays out what a pane holds (DESIGN.md, Panes): the post there by its title, bold and leading to it, its
// lead muted and, outside a series, its day faint; a part to come by its title muted and the word saying it comes; a
// side with nothing there by what it says then, faint.
func (layout layout) paneWordsOf(side paneSide) []line {
	neighbour := side.neighbour
	switch {
	case neighbour == nil:
		return layout.fill(textWords(side.none, kindFaint), 0)
	case neighbour.Page.Kind == document.PageNone:
		soon := textWords(compose.PartState(layout.siteFrame.Words, document.PartToCome), kindFaint)
		return layout.fill(append(layout.words(neighbour.Title, kindMuted), soon...), 0)
	}
	title := layout.words([]document.Span{document.Link{Target: neighbour.Page, Spans: neighbour.Title}}, kindStrong)
	lines := slices.Concat(layout.fill(title, 0), layout.fill(layout.words(neighbour.Lead, kindMuted), 0))
	if !neighbour.Published.IsZero() {
		lines = append(lines, layout.fill(textWords(layout.siteFrame.Day(neighbour.Published), kindFaint), 0)...)
	}
	return lines
}
