// Package text draws documents as text for an agent or a terminal (docs/ARCHITECTURE.md, ADR-0003): CommonMark for an
// agent, and a man page of 78 columns for a terminal. Both write every address through routes. The site's index is
// markdown too, laid out as llmstxt.org lays out llms.txt. NotFound is the text of an address with no page.
//
// Every markdown text is escaped by one rule, wherever CommonMark could read it as markup, so a `curl` reader sees the
// escapes (search\_code). One rule for all text is simpler and safer than a rule for each place in a line.
package text

import (
	"slices"
	"strconv"
	"strings"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/routes"
	"github.com/vrppaul/paranin/internal/words"
)

// The marks and separators markdown is written with.
const (
	headingMark   = "#"
	listMark      = "- "
	orderedMark   = ". "
	quoteMark     = ">"
	breakMark     = "***"
	highlightMark = "**"
	strongMark    = "**"
	emphasisMark  = "*"
	codeMark      = "`"
	escapeMark    = `\`
	blankLine     = "\n\n"
	lineEnd       = "\n"
	space         = " "
	// titleDepth is the heading level of the title; sectionDepth, of the headings under it.
	titleDepth   = 1
	sectionDepth = 2
	// shortestFence is the fewest backticks that fence a block of code.
	shortestFence = 3
)

// The fence's language of a card, which the post's format reads as the approval card its YAML describes
const cardLanguage = "card"

// How a diagram is written in mermaid's sequenceDiagram, which GitHub, and any reader of markdown that can, draws: the
// fence's language, the line the diagram opens with, its caption and alt text after their keywords, a participant
// declared, with what comes before its name, a box round some participants, its name after the keyword and
// transparent, mermaid's colour that is none, so a name that opens with a colour's word reads back whole, its end, and
// the indent of its lines inside it, a message's arrow between its participants and the mark before its label, and the
// comments that mark a message new and a participant ours. They are this face's own words for the format, as
// content's reading has its own: a face reads no part of content.
const (
	diagramLanguage    = "mermaid"
	sequenceHeader     = "sequenceDiagram"
	captionKeyword     = "accTitle: "
	altKeyword         = "accDescr: "
	participantKeyword = "participant "
	participantName    = " as "
	boxKeyword         = "box transparent "
	boxEnd             = "end"
	boxIndent          = "    "
	drawnArrow         = "->>"
	labelMark          = ":"
	newMark            = "%% new"
	refusedMark        = "%% refused"
	oursMark           = "%% ours"
)

// How a chart is written in mermaid's flowchart drawn left to right, in the same fence as a diagram, its caption, its
// alt text and its parts ours marked as a diagram's: the line it opens with, a part's id then its name between
// brackets, and an edge's arrow between its parts, its label between bars after the arrow where it has one
const (
	chartHeader = "flowchart LR"
	nameOpens   = "["
	nameCloses  = "]"
	chartArrow  = "-->"
	labelBar    = "|"
)

// A table with a header is written as GFM does: cells between bars, a rule under the header.
const (
	cellBar  = "|"
	cellRule = "---"
)

// A note is written as a GFM footnote: [^1] where cited, [^1]: and its words at the end.
const (
	noteOpening    = "[^"
	noteClosing    = "]"
	definitionMark = ":"
)

// A link is [text](address), with the address in angle brackets if it holds a space or a parenthesis. A picture is a
// link after a mark, its caption the title in quotes; titleMarkup is what an escape keeps from closing the title or
// opening a character reference.
const (
	linkTextOpening        = "["
	linkTextClosing        = "]"
	linkAddressOpening     = "("
	linkAddressClosing     = ")"
	enclosedOpening        = "<"
	enclosedClosing        = ">"
	addressBreakingLetters = " ()"
	pictureMark            = "!"
	titleQuote             = `"`
	titleMarkup            = `\"&`
)

// The letters CommonMark reads as markup inside a line: an escape, emphasis, code, a link, HTML, an entity. A gap keeps
// its brackets.
const (
	inlineMarkup = `\*_` + "`" + "[]<&"
	gapMarkup    = `\*_` + "`" + "<&"
)

// What opens a block at the start of a line: a heading, a quote, a list, a rule, a fence, a table, or a number ended by
// one of orderedListEnds. Leading spaces would make code, so they are dropped.
const (
	blockOpeners    = "#>-+=|~"
	digits          = "0123456789"
	orderedListEnds = ".)"
	lineIndent      = " \t"
)

// The separators between the parts of one line.
const (
	// dot separates a title and its place, a tag and a subtitle, and the names of a project's stack.
	dot = " · "
	// dash separates a title and its subtitle, and the cells of a row.
	dash = " — "
	// rangeDash separates the start and the end of a period, and the first and the last release a post covers.
	rangeDash = " – "
	// labelEnd follows a label.
	labelEnd = ": "
)

// replacementWidth is the letters an escaper writes for one: the escape, then the letter.
const replacementWidth = 2

// Writing is what a text face writes a page with: the site, which writes its addresses; the site's words in the page's
// language, which name the manual's own sections; and the author's name, which a post's markdown and every manual name.
type Writing struct {
	Site   routes.Site
	Words  words.Words
	Author string
}

// How a post's front matter is written: between two fences, a field a line, its name, then its value quoted; the
// fields its author and the address a search engine knows it by
const (
	frontMatterFence = "---"
	fieldEnd         = ": "
	authorField      = "author"
	canonicalField   = "canonical"
)

// markdownWriter writes one document: the site gives the addresses, its words those the page says of its own, and the
// escapers keep text, gaps and a picture's title from reading as markup.
type markdownWriter struct {
	site        routes.Site
	siteWords   words.Words
	textEscape  *strings.Replacer
	gapEscape   *strings.Replacer
	titleEscape *strings.Replacer
}

// Markdown writes a document as CommonMark, in the site's words: a post's front matter, the head, the blocks with a
// blank line between, a project's end sections, and the notes at the end.
func Markdown(composed document.Document, writing Writing) string {
	siteWords := writing.Words
	writer := markdownWriter{
		site: writing.Site, siteWords: siteWords,
		textEscape: escaperOf(inlineMarkup), gapEscape: escaperOf(gapMarkup), titleEscape: escaperOf(titleMarkup),
	}
	chunks := slices.Concat(writer.frontMatter(composed.Head, writing.Author), writer.head(composed.Head))
	chunks = writer.blocks(chunks, composed.Blocks, sectionDepth)
	if project, isProject := composed.Head.Kind.(document.HeadProject); isProject {
		for _, section := range project.Project.EndSections() {
			chunks = writer.block(chunks, section, sectionDepth)
		}
	}
	for _, section := range postLinkSections(composed.Head, siteWords) {
		chunks = appendChunk(appendChunk(chunks, heading(sectionDepth, writer.text(section.heading))), writer.linkEntries(section))
	}
	chunks = appendChunk(chunks, writer.notes(document.NotesOf(composed.Blocks)))
	return strings.Join(chunks, blankLine) + lineEnd
}

// frontMatter is a post's front matter, as a reader of a markdown file finds who wrote it and where it stands: its
// author and, where a search engine indexes it, the address it is known by; none for any other page, whose head says
// it already.
func (writer markdownWriter) frontMatter(head document.Head, author string) []string {
	if _, isPost := head.Kind.(document.HeadPost); !isPost {
		return nil
	}
	fields := []string{frontMatterFence, authorField + fieldEnd + strconv.Quote(author)}
	if head.Indexed() {
		fields = append(fields, canonicalField+fieldEnd+strconv.Quote(writer.site.Address(head.Page, routes.FormatChosen)))
	}
	return []string{strings.Join(append(fields, frontMatterFence), lineEnd)}
}

// escaperOf returns a replacer that puts an escape before each of the letters.
func escaperOf(letters string) *strings.Replacer {
	pairs := make([]string, 0, len(letters)*replacementWidth)
	for _, letter := range letters {
		pairs = append(pairs, string(letter), escapeMark+string(letter))
	}
	return strings.NewReplacer(pairs...)
}

// head writes the title as a heading, then the lines the kind of page has (subtitle, location, version, languages,
// tags), the lead as a quote, and for a project what gets it and tells about it.
func (writer markdownWriter) head(head document.Head) []string {
	chunks := []string{heading(titleDepth, writer.spans(head.Title))}
	lead := quote(lineStart(writer.spans(head.Lead)))
	switch kind := head.Kind.(type) {
	case document.HeadResume:
		chunks = appendLine(chunks, writer.parts(kind.Role))
		chunks = appendLine(chunks, joined(dot, writer.texts(kind.Location.Said(writer.siteWords.BasedIn.Fill))...))
		return appendChunk(chunks, lead)
	case document.HeadProject:
		chunks = appendLine(chunks, writer.spans(kind.Subtitle))
		return writer.project(appendChunk(chunks, lead), kind.Project)
	case document.HeadPost:
		version := joined(dot, writer.text(versionText(head)), writer.spans(versionNote(head)))
		chunks = appendLine(chunks, version)
		languages := make([]string, 0, len(kind.Languages))
		for _, language := range kind.Languages {
			languages = append(languages, writer.spans(language.Spans()))
		}
		chunks = appendLine(chunks, joined(dot, languages...))
		chunks = appendLine(chunks, joined(dot, writer.texts(document.TagsOf(kind.Filters))...))
		return appendChunk(chunks, lead)
	case document.HeadList:
		chunks = appendLine(chunks, writer.spans(kind.Subtitle))
		chunks = appendLine(chunks, joined(dot, writer.texts(document.TagsOf(kind.Filters))...))
		return appendChunk(chunks, lead)
	case document.HeadView:
		chunks = appendLine(chunks, writer.spans(kind.Subtitle))
		return appendChunk(chunks, lead)
	case document.HeadContact, document.HeadNotice, document.HeadIndex, document.HeadCV, document.HeadTab:
	}
	return appendChunk(chunks, lead)
}

func (writer markdownWriter) texts(parts []string) []string {
	written := make([]string, 0, len(parts))
	for _, part := range parts {
		written = append(written, writer.text(part))
	}
	return written
}

// project writes where the code lives, the install and each other way to get it, each on a line of its own, then the
// facts about it as a list. The first are lines, not items, since markdown reads two lists in a row as one.
func (writer markdownWriter) project(chunks []string, project document.Project) []string {
	for _, fact := range project.Repository.Facts() {
		chunks = appendLine(chunks, writer.fact(fact))
	}
	if install, installed := project.InstallFact(); installed {
		chunks = appendLine(chunks, writer.fact(install))
	}
	for _, alternative := range project.Alternatives {
		chunks = appendLine(chunks, writer.spans(alternative.Note)+labelEnd+writer.spans([]document.Span{document.Code{Text: alternative.Command}}))
	}
	return appendChunk(chunks, writer.facts(project.AboutFacts()))
}

func (writer markdownWriter) blocks(chunks []string, blocks []document.Block, depth int) []string {
	for _, block := range blocks {
		chunks = writer.block(chunks, block, depth)
	}
	return chunks
}

func (writer markdownWriter) block(chunks []string, block document.Block, depth int) []string {
	switch typed := block.(type) {
	case document.Section:
		chunks = appendChunk(chunks, heading(depth, writer.spans(typed.Title)))
		return writer.blocks(chunks, typed.Blocks, depth+1)
	case document.Paragraph:
		return appendLine(chunks, writer.spans(typed.Spans))
	case document.Table:
		return appendChunk(chunks, writer.table(typed))
	case document.CodeBlock:
		return appendChunk(chunks, codeBlock(typed.Text(), typed.Language))
	case document.List:
		return appendChunk(chunks, writer.list(typed, depth))
	case document.Quote:
		return appendChunk(chunks, quote(strings.Join(writer.blocks(nil, typed.Whole(), depth), blankLine)))
	case document.Pause:
		return appendChunk(chunks, breakMark)
	case document.Figure:
		return appendChunk(chunks, writer.figure(typed))
	case document.Widget:
		return appendChunk(chunks, writer.widget(typed))
	case document.Diagram:
		return appendChunk(chunks, codeBlock(mermaid(typed), diagramLanguage))
	case document.Chart:
		return appendChunk(chunks, codeBlock(flowchart(typed), diagramLanguage))
	case document.Card:
		return appendChunk(chunks, codeBlock(cardYAML(typed), cardLanguage))
	case document.Compare:
		return writer.compare(chunks, typed)
	case document.Facts:
		return writer.factsBlock(chunks, typed)
	case document.Experience:
		return writer.experience(chunks, typed, depth)
	case document.Points:
		return appendChunk(chunks, writer.points(typed.List))
	case document.Side:
		return writer.side(chunks, typed, depth)
	case document.Clip:
		// A recording stands as a picture does: a link by what it shows, to where a reader plays it.
		return appendLine(chunks, writer.spans([]document.Span{document.Link{Target: typed.Plays, Spans: typed.Shows}}))
	case document.Reference:
		// A thematic break sets the details apart from the story.
		return writer.blocks(appendChunk(chunks, breakMark), typed.Blocks(), depth)
	case document.ProjectList:
		return writer.projectList(chunks, typed, depth)
	case document.Contents:
		return appendChunk(chunks, writer.contents(typed))
	case document.Posts:
		chunks = appendLine(appendLine(chunks, writer.spans(typed.Line)), writer.spans(typed.Count))
		for _, post := range typed.List {
			chunks = writer.listedPost(chunks, post, depth)
		}
		return chunks
	}
	return chunks
}

// listedPost writes one post of the blog's list, or of a series on a project's page, as an entry: its title, a line of
// where it stands, its day, its part, its series and the releases it covers, then its tags and its lead.
func (writer markdownWriter) listedPost(chunks []string, post document.ListedPost, depth int) []string {
	title, when := post.Title, ""
	switch typed := post.Readiness.(type) {
	case document.PostOut:
		title, when = linkedTo(typed.Page, post.Title), dayText(typed.Published)
	case document.ComingPart:
		when = writer.spans(typed.Coming)
	}
	chunks = appendChunk(chunks, heading(depth, writer.spans(title)))
	releases := writer.text(strings.Join(post.Releases.Ends(), rangeDash))
	chunks = appendLine(chunks, joined(dot, when, writer.spans(post.Part), writer.spans(post.Series), releases))
	tags := make([]string, 0, len(post.Tags))
	for _, tag := range post.Tags {
		tags = append(tags, writer.text(tag))
	}
	chunks = appendLine(chunks, joined(dot, tags...))
	return appendLine(chunks, writer.spans(post.Lead))
}

// linkedTo wraps spans in a link to the page, unless it is none.
func linkedTo(page document.Page, spans []document.Span) []document.Span {
	if page.Kind == document.PageNone {
		return spans
	}
	return []document.Span{document.Link{Target: page, Spans: spans}}
}

// table writes a table with a header as GFM does; one without (a skill group) as a list, each row an item.
func (writer markdownWriter) table(table document.Table) string {
	if len(table.Header.Cells) > 0 {
		return writer.headedTable(table)
	}
	items := make([]string, 0, len(table.Rows))
	for _, row := range table.Rows {
		cells := make([]string, 0, len(row.Cells))
		for _, cell := range row.Cells {
			cells = append(cells, writer.spans(cell.Spans))
		}
		items = append(items, joined(dash, cells...))
	}
	return list(items)
}

// headedTable writes the header row, a rule under it, then the rows.
func (writer markdownWriter) headedTable(table document.Table) string {
	rule := make([]string, 0, len(table.Header.Cells))
	for range table.Header.Cells {
		rule = append(rule, cellRule)
	}
	lines := []string{writer.tableRow(table.Header), barred(rule)}
	for _, row := range table.Rows {
		lines = append(lines, writer.tableRow(row))
	}
	return strings.Join(lines, lineEnd)
}

// tableRow writes a row, escaping any bar in a cell, which GFM would read as the cell's end.
func (writer markdownWriter) tableRow(row document.Row) string {
	cells := make([]string, 0, len(row.Cells))
	for _, cell := range row.Cells {
		cells = append(cells, strings.ReplaceAll(writer.spans(cell.Spans), cellBar, escapeMark+cellBar))
	}
	return barred(cells)
}

// barred writes cells as a table row, with a bar before, between and after them.
func barred(cells []string) string {
	return cellBar + space + strings.Join(cells, space+cellBar+space) + space + cellBar
}

// list writes a list's items, later lines standing in under the mark's text. A loose list sets its items apart by a
// blank line. A nested list follows the block before it on the next line and keeps the list tight; any other block
// after another is set off by a blank line, which makes the list loose, as CommonMark reads it.
func (writer markdownWriter) list(list document.List, depth int) string {
	items := make([]string, 0, len(list.Items))
	separator := lineEnd
	if !list.Tight {
		separator = blankLine
	}
	for index, item := range list.Items {
		written := ""
		for place, block := range item.Blocks {
			chunk := strings.Join(writer.block(nil, block, depth), blankLine)
			_, isList := block.(document.List)
			switch {
			case place == 0:
				written = chunk
			case isList:
				written += lineEnd + chunk
			default:
				written += blankLine + chunk
				separator = blankLine
			}
		}
		items = append(items, hung(itemMark(list, index), written))
	}
	return strings.Join(items, separator)
}

// itemMark is the dash, or in an ordered list the number, an item opens with.
func itemMark(list document.List, index int) string {
	if !list.Ordered {
		return listMark
	}
	return strconv.Itoa(list.Start+index) + orderedMark
}

// hung writes text after a mark, later lines standing in as far as the mark so markdown reads them as the item's;
// blank lines stay blank.
func hung(mark, text string) string {
	lines := strings.Split(text, lineEnd)
	indent := strings.Repeat(space, len(mark))
	for index, line := range lines[1:] {
		if line != "" {
			lines[index+1] = indent + line
		}
	}
	return mark + strings.Join(lines, lineEnd)
}

// linkEntries writes the entries of a section of links as a list.
func (writer markdownWriter) linkEntries(section linkSection) string {
	items := make([]string, 0, len(section.entries))
	for _, entry := range section.entries {
		items = append(items, writer.spans(entry))
	}
	return list(items)
}

// notes writes the cited notes as GFM footnotes, a line each.
func (writer markdownWriter) notes(notes []document.Note) string {
	lines := make([]string, 0, len(notes))
	for _, note := range notes {
		lines = append(lines, noteReference(note.Number)+definitionMark+space+writer.spans(note.Spans))
	}
	return strings.Join(lines, lineEnd)
}

// noteReference is a note's number in brackets, where it is cited and where its words open.
func noteReference(number int) string {
	return noteOpening + strconv.Itoa(number) + noteClosing
}

// factsBlock writes details as a list and the ways to reach the author as paragraphs, since they follow the details
// and markdown reads two lists in a row as one.
func (writer markdownWriter) factsBlock(chunks []string, facts document.Facts) []string {
	switch facts.Kind {
	case document.FactsWays:
		for _, fact := range facts.List {
			chunks = appendLine(chunks, writer.fact(fact))
		}
		return chunks
	case document.FactsDetails:
	}
	return appendChunk(chunks, writer.facts(facts.List))
}

func (writer markdownWriter) facts(facts []document.Fact) string {
	items := make([]string, 0, len(facts))
	for _, fact := range facts {
		items = append(items, writer.fact(fact))
	}
	return list(items)
}

func (writer markdownWriter) fact(fact document.Fact) string {
	return writer.text(fact.Label) + labelEnd + writer.spans(fact.Value)
}

// experience writes the line, the technologies on one line, then each role a view does not filter out.
func (writer markdownWriter) experience(chunks []string, experience document.Experience, depth int) []string {
	chunks = appendLine(chunks, writer.spans(experience.Head.Line))
	chunks = appendLine(chunks, writer.parts(document.TechnologyParts(experience.Head.Technologies)))
	for _, role := range experience.Roles {
		if !role.FilteredOut {
			chunks = writer.entry(chunks, role, depth)
		}
	}
	return chunks
}

// entry writes an entry under a heading of its title and subtitle: the period, the technologies, the points, then the
// description paragraphs.
func (writer markdownWriter) entry(chunks []string, entry document.Entry, depth int) []string {
	chunks = appendChunk(chunks, heading(depth, joined(dash, writer.spans(entry.Title), writer.spans(entry.Subtitle))))
	chunks = appendLine(chunks, writer.text(periodText(entry.Period)))
	chunks = appendChunk(appendLine(chunks, writer.parts(document.TechnologyParts(entry.Technologies))), writer.points(entry.Points))
	for _, passage := range entry.Description {
		chunks = appendLine(chunks, writer.spans(passage.Spans))
	}
	return chunks
}

// points writes points as a list.
func (writer markdownWriter) points(points []document.Point) string {
	items := make([]string, 0, len(points))
	for _, point := range points {
		items = append(items, writer.spans(point.Spans))
	}
	return list(items)
}

// parts joins parts in one line with dots: a role's technologies, a project's stack, the author's title.
func (writer markdownWriter) parts(parts document.Parts) string {
	written := make([]string, 0, len(parts.List))
	for _, part := range parts.List {
		written = append(written, writer.spans(part))
	}
	return joined(dot, written...)
}

// projectList writes the projects section: featured, auxiliary and told-in-words projects, as the page groups them.
func (writer markdownWriter) projectList(chunks []string, list document.ProjectList, depth int) []string {
	chunks = appendLine(chunks, writer.spans(list.Line))
	for _, project := range list.Featured {
		chunks = appendChunk(chunks, heading(depth, writer.spans([]document.Span{document.Link{Target: project.Page, Spans: project.Name}})))
		chunks = appendLine(appendLine(chunks, writer.spans(project.Tagline)), writer.spans(project.Description))
		chunks = appendLine(chunks, writer.parts(document.NameParts(project.Stack)))
	}
	for _, project := range list.Auxiliary {
		chunks = appendChunk(chunks, heading(depth, writer.spans([]document.Span{document.Link{Target: project.Repository, Spans: project.Name}})))
		chunks = appendLine(chunks, writer.spans(project.Tagline))
	}
	if len(list.Told) > 0 {
		chunks = appendChunk(chunks, breakMark)
	}
	for _, project := range list.Told {
		chunks = appendChunk(chunks, heading(depth, writer.spans(project.Name)))
		chunks = appendLine(appendLine(chunks, writer.spans(project.Tagline)), writer.spans(project.Description))
	}
	return chunks
}

// contents writes the listings as a list.
func (writer markdownWriter) contents(contents document.Contents) string {
	items := make([]string, 0, len(contents.Listings))
	for _, listing := range contents.Listings {
		items = append(items, writer.listing(listing))
	}
	return list(items)
}

// listing writes a link to the place, then a note on it.
func (writer markdownWriter) listing(listing document.Listing) string {
	title := writer.spans([]document.Span{document.Link{Target: listing.Target, Spans: listing.Title}})
	return joined(labelEnd, title, writer.spans(listing.Note))
}

// side writes each link as a paragraph, like the ways to reach the author: they may follow the section's points, and
// markdown reads two lists in a row as one.
func (writer markdownWriter) side(chunks []string, side document.Side, depth int) []string {
	for _, block := range side.Blocks {
		contents, isContents := block.(document.Contents)
		if !isContents {
			chunks = writer.block(chunks, block, depth)
			continue
		}
		for _, listing := range contents.Listings {
			chunks = appendLine(chunks, writer.listing(listing))
		}
	}
	return chunks
}

func (writer markdownWriter) spans(spans []document.Span) string {
	var builder strings.Builder
	for _, span := range spans {
		switch typed := span.(type) {
		case document.Text:
			builder.WriteString(writer.text(typed.Text))
		case document.Code:
			builder.WriteString(codeSpan(typed.Text))
		case document.Gap:
			builder.WriteString(writer.gapEscape.Replace(typed.Text))
		case document.Parts:
			builder.WriteString(writer.parts(typed))
		case document.Highlight:
			builder.WriteString(highlightMark + writer.spans(typed.Spans) + highlightMark)
		case document.Emphasis:
			builder.WriteString(emphasisMark + writer.spans(typed.Spans) + emphasisMark)
		case document.Strong:
			builder.WriteString(strongMark + writer.spans(typed.Spans) + strongMark)
		case document.Link:
			builder.WriteString(link(writer.spans(typed.Spans), linkAddress(writer.site.Address(typed.Target, routes.FormatMarkdown))))
		case document.Note:
			builder.WriteString(noteReference(typed.Number))
		case document.KnownMonth:
			builder.WriteString(writer.text(monthText(typed)))
		case document.StatusMark:
			// the words after the mark say the status
		}
	}
	return builder.String()
}

// text escapes a text, every line of it.
func (writer markdownWriter) text(text string) string {
	lines := strings.Split(writer.textEscape.Replace(text), lineEnd)
	for index, line := range lines[1:] {
		lines[index+1] = lineStart(line)
	}
	return strings.Join(lines, lineEnd)
}

// heading writes a title at a depth, escaping a closing # mark, which CommonMark would drop.
func heading(depth int, title string) string {
	if closed, found := strings.CutSuffix(title, headingMark); found {
		title = closed + escapeMark + headingMark
	}
	return strings.Repeat(headingMark, depth) + space + title
}

// link writes [text](target).
func link(text, target string) string {
	return linkTextOpening + text + linkTextClosing + linkAddressOpening + target + linkAddressClosing
}

// figure writes a picture: a mark before a captioned link.
func (writer markdownWriter) figure(figure document.Figure) string {
	return pictureMark + writer.captionedLink(figure.Alt, writer.site.Address(figure.Picture, routes.FormatMarkdown), figure.Caption)
}

// widget writes a captioned link to the post's page, which runs the live widget.
func (writer markdownWriter) widget(widget document.Widget) string {
	return writer.captionedLink(widget.Alt, writer.site.Address(widget.Live, routes.FormatChosen), widget.Caption)
}

// compare writes a comparison as a captioned link to the post's page, then each variant's diagram as mermaid, its title
// as its caption, then the table that compares them.
func (writer markdownWriter) compare(chunks []string, compare document.Compare) []string {
	chunks = appendLine(chunks, writer.captionedLink(compare.Alt, writer.site.Address(compare.Live, routes.FormatChosen), compare.Caption))
	for _, variant := range compare.Variants {
		lines := append([]string{sequenceHeader, captionKeyword + variant.Title}, drawingLines(variant.Drawing)...)
		chunks = appendChunk(chunks, codeBlock(strings.Join(lines, lineEnd), diagramLanguage))
	}
	return appendChunk(chunks, writer.table(compare.Table))
}

// mermaid writes a diagram as mermaid's sequenceDiagram: its head; each participant declared in its place across, ours
// marked; then each message in order, new or refused marked.
func mermaid(diagram document.Diagram) string {
	lines := mermaidHead(sequenceHeader, diagram.Caption, diagram.Alt)
	return strings.Join(append(lines, drawingLines(diagram.Drawing)...), lineEnd)
}

// flowchart writes a chart as mermaid's flowchart drawn left to right: its head; each part declared in its place
// along the chain, ours marked; then each edge in order, its label between bars where it has one.
func flowchart(chart document.Chart) string {
	lines := mermaidHead(chartHeader, chart.Caption, chart.Alt)
	for _, part := range chart.Parts {
		if part.Ours {
			lines = append(lines, oursMark)
		}
		lines = append(lines, part.ID+nameOpens+part.Name+nameCloses)
	}
	for _, edge := range chart.Edges {
		label := ""
		if edge.Label != "" {
			label = labelBar + edge.Label + labelBar
		}
		lines = append(lines, edge.From+space+chartArrow+label+space+edge.To)
	}
	return strings.Join(lines, lineEnd)
}

// mermaidHead is the lines a mermaid block opens with: the line that says its kind, its caption, where it has one, and
// its alt text.
func mermaidHead(header, caption, alt string) []string {
	lines := []string{header}
	if caption != "" {
		lines = append(lines, captionKeyword+caption)
	}
	return append(lines, altKeyword+alt)
}

// drawingLines write a drawing's participants, then each message in order, new or refused marked.
func drawingLines(drawing document.Drawing) []string {
	lines := participantLines(drawing.Participants, drawing.Boxes)
	for _, message := range drawing.Messages {
		if message.New {
			lines = append(lines, newMark)
		}
		if message.Refused {
			lines = append(lines, refusedMark)
		}
		lines = append(lines, messageLine(message))
	}
	return lines
}

// participantLines declare participants, each in its place across, ours marked; a box opened before the participant
// that is its first and closed after the one that is its last, the lines between indented.
func participantLines(participants []document.Participant, boxes []document.Box) []string {
	// the names of the boxes by the ids of the participants that open them, and the ids of those that close them
	opening, closing := map[string]string{}, map[string]bool{}
	for _, box := range boxes {
		opening[box.First], closing[box.Last] = box.Name, true
	}
	lines, indent := []string{}, ""
	for _, participant := range participants {
		if name, opens := opening[participant.ID]; opens {
			lines, indent = append(lines, boxKeyword+name), boxIndent
		}
		if participant.Ours {
			lines = append(lines, indent+oursMark)
		}
		lines = append(lines, indent+participantLine(participant))
		if closing[participant.ID] {
			lines, indent = append(lines, boxEnd), ""
		}
	}
	return lines
}

// participantLine declares a participant by its id, with its name after where the two differ.
func participantLine(participant document.Participant) string {
	if participant.Name == participant.ID {
		return participantKeyword + participant.ID
	}
	return participantKeyword + participant.ID + participantName + participant.Name
}

// messageLine writes a message from one participant's id to the other's, its label after the mark, none where it has
// none.
func messageLine(message document.Message) string {
	line := message.From + drawnArrow + message.To + labelMark
	if message.Label == "" {
		return line
	}
	return line + space + message.Label
}

// captionedLink writes the alt text as a link to the whole address, with the caption, if any, as its title.
func (writer markdownWriter) captionedLink(alt, address, caption string) string {
	target := linkAddress(address)
	if caption != "" {
		target += space + titleQuote + writer.titleEscape.Replace(caption) + titleQuote
	}
	return link(writer.text(alt), target)
}

// linkAddress puts an address in angle brackets if a space or a parenthesis would end it.
func linkAddress(address string) string {
	if strings.ContainsAny(address, addressBreakingLetters) {
		return enclosedOpening + address + enclosedClosing
	}
	return address
}

// codeSpan writes code between backtick runs one longer than any run inside it. Code that starts or ends with a
// backtick, or both starts and ends with a space, gets a space inside each run, which CommonMark strips again.
func codeSpan(code string) string {
	fence := strings.Repeat(codeMark, longestRun(code, codeMark)+1)
	padded := strings.HasPrefix(code, codeMark) || strings.HasSuffix(code, codeMark) ||
		(strings.HasPrefix(code, space) && strings.HasSuffix(code, space) && strings.TrimSpace(code) != "")
	if padded {
		code = space + code + space
	}
	return fence + code + fence
}

// codeBlock fences code with more backticks than any run inside it, three at least, and the language after the opening
// fence.
func codeBlock(code, language string) string {
	fence := strings.Repeat(codeMark, max(shortestFence, longestRun(code, codeMark)+1))
	return fence + language + lineEnd + code + lineEnd + fence
}

// longestRun is the length of the longest run of the mark in the text.
func longestRun(text, mark string) int {
	longest, run := 0, 0
	for _, letter := range text {
		if string(letter) != mark {
			run = 0
			continue
		}
		run++
		longest = max(longest, run)
	}
	return longest
}

// lineStart escapes what would make the line a block, and drops its leading spaces.
func lineStart(line string) string {
	line = strings.TrimLeft(line, lineIndent)
	number := len(line) - len(strings.TrimLeft(line, digits))
	if number > 0 && strings.ContainsAny(line[number:min(number+1, len(line))], orderedListEnds) {
		return line[:number] + escapeMark + line[number:]
	}
	if number == 0 && line != "" && strings.ContainsAny(line[:1], blockOpeners) {
		return escapeMark + line
	}
	return line
}

// quote marks every line of the text, blank ones too, so two paragraphs stay one quote; nothing if the text is blank.
// A line reads after its mark as before it, so a list or code inside stays one.
func quote(text string) string {
	if text == "" {
		return ""
	}
	lines := strings.Split(text, lineEnd)
	for index, line := range lines {
		lines[index] = quoteLine(line)
	}
	return strings.Join(lines, lineEnd)
}

// quoteLine marks one line, with the mark alone for a blank one.
func quoteLine(line string) string {
	if line == "" {
		return quoteMark
	}
	return quoteMark + space + line
}

// list writes items as a list, a line each; an item is text, never a block.
func list(items []string) string {
	lines := make([]string, 0, len(items))
	for _, item := range items {
		lines = append(lines, listMark+lineStart(item))
	}
	return strings.Join(lines, lineEnd)
}

// joined joins the non-empty parts with the separator.
func joined(separator string, parts ...string) string {
	present := slices.DeleteFunc(slices.Clone(parts), func(part string) bool { return part == "" })
	return strings.Join(present, separator)
}

// appendLine adds a non-blank line, escaped so it opens no block.
func appendLine(chunks []string, line string) []string {
	return appendChunk(chunks, lineStart(line))
}

// appendChunk adds a chunk unless it is blank.
func appendChunk(chunks []string, chunk string) []string {
	if chunk == "" {
		return chunks
	}
	return append(chunks, chunk)
}
