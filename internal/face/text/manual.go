package text

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
	"github.com/vrppaul/paranin/internal/routes"
	"github.com/vrppaul/paranin/internal/words"
)

// The layout of a manual page, as man(1) lays one out in a terminal of eighty columns.
const (
	pageWidth = 78
	// sectionIndent is the indent of a section's text; what nests under it stands in as far again.
	sectionIndent = 7
	// bulletHang is how far a bullet's later lines stand in, under its text.
	bulletHang = 2
	// labelGap is the gap after the widest label of a list of labels and values.
	labelGap = 3
	// columnGap is the gap right-aligned text keeps from what stands left of it.
	columnGap = 2
	// sides halves the free room to centre a text.
	sides = 2
)

// manualSection is the manual section every page belongs to; bulletMark opens a list item.
const (
	manualSection = "(1)"
	bulletMark    = "-"
)

// The marks of a post's blocks: a quote's bar and its text's indent from the bar, the brackets round the number of a
// note or of an address outside the site, and the rule under a table's header.
const (
	quoteBar     = "│"
	quoteIndent  = 2
	numberOpens  = "["
	numberCloses = "]"
	headerRule   = "─"
)

// tabLetter is a tab in a line of code.
const tabLetter = '\t'

// How a link to a page of the site is written: its text, then its address between angle brackets. pathRoot opens a
// path and separates its folders; nameJoint joins them in a manual's name, as in git-log(1).
const (
	addressOpening = "<"
	addressClosing = ">"
	pathRoot       = "/"
	nameJoint      = "-"
)

// The schemes a link's text may leave out of the address it spells.
const (
	secureScheme = "https://"
	plainScheme  = "http://"
)

// The marks between the parts of one line: a title and its subtitle, or two tags.
const (
	dashWord = "—"
	dotWord  = "·"
)

// manualWord is a word the manual lays in lines, by its pieces: a plain word one piece, a part each of its words, which
// wrap lays whole where the part fits the line and apart where it is wider, a space between two.
type manualWord struct {
	pieces []string
}

// text is a word as a line writes it whole.
//
//wrapper:names a word written whole, which wrap measures against the line and every line writes
func (written manualWord) text() string {
	return strings.Join(written.pieces, space)
}

// plainWords are texts as words of one piece each.
func plainWords(texts ...string) []manualWord {
	words := make([]manualWord, 0, len(texts))
	for _, text := range texts {
		words = append(words, manualWord{pieces: []string{text}})
	}
	return words
}

// fieldWords are a text's words, split at its spaces: a place, a tag, a day.
//
//wrapper:names the words a text of no marks is read as, the manual's every plain text
func fieldWords(text string) []manualWord {
	return plainWords(strings.Fields(text)...)
}

// wordsText is words as one line writes them.
func wordsText(words []manualWord) string {
	texts := make([]string, 0, len(words))
	for _, written := range words {
		texts = append(texts, written.text())
	}
	return strings.Join(texts, space)
}

// manualWriter writes one document as a manual page. The site gives its addresses and the résumé's name; siteWords
// names the sections in the page's language. The register of the addresses its links lead to outside the site fills as
// the page is written.
type manualWriter struct {
	site      routes.Site
	siteWords words.Words
	addresses *addressRegister
}

// Manual writes a document as a man page in plain text, with section names in capitals in the page's language: a title
// line, NAME, DESCRIPTION, the document's sections, NOTES, the numbered addresses its links lead to outside the site,
// AUTHOR, as man pages close, and a closing line where man(1) puts the date.
func Manual(composed document.Document, writing Writing) string {
	site, siteWords := writing.Site, writing.Words
	// A manual is written once, in order, so its notes take the first numbers and the links' addresses the rest.
	notes := document.NotesOf(composed.Blocks)
	writer := manualWriter{site: site, siteWords: siteWords, addresses: &addressRegister{first: len(notes) + 1, addresses: nil}}
	title := strings.ToUpper(writer.pageName(composed.Head.Page)) + manualSection
	loose, sections := document.SectionsOf(composed.Blocks)
	others, details := detailsApart(loose)
	lines := []string{columns(title, siteWords.ManualSection, title)}
	lines = append(lines, writer.name(composed.Head)...)
	lines = append(lines, writer.description(composed.Head, others)...)
	for _, section := range sections {
		lines = append(lines, writer.pageSection(section)...)
	}
	for _, reference := range details {
		lines = append(lines, writer.reference(reference)...)
	}
	if project, isProject := composed.Head.Kind.(document.HeadProject); isProject {
		for _, section := range project.Project.EndSections() {
			lines = append(lines, writer.pageSection(section)...)
		}
	}
	for _, section := range postLinkSections(composed.Head, siteWords) {
		lines = append(lines, writer.linkSection(section)...)
	}
	lines = append(lines, writer.notes(notes)...)
	lines = append(lines, writer.references()...)
	lines = append(lines, writer.author(writing.Author)...)
	lines = append(lines, "", columns(site.Host(), versionText(composed.Head), title))
	return strings.Join(lines, lineEnd) + lineEnd
}

// author writes the AUTHOR section, which names who wrote the page, as a man page's does.
func (writer manualWriter) author(name string) []string {
	named := writer.words([]document.Span{document.Text{Text: name}})
	return append([]string{"", strings.ToUpper(writer.siteWords.ManualAuthor)}, paragraph(sectionIndent, 0, named)...)
}

// linkSection writes a section of links: its heading in capitals over its entries, a line each.
func (writer manualWriter) linkSection(section linkSection) []string {
	lines := []string{"", strings.ToUpper(section.heading)}
	for _, entry := range section.entries {
		lines = append(lines, paragraph(sectionIndent, 0, writer.words(entry))...)
	}
	return lines
}

// reference writes a project's details after its story, set off by a pause line.
func (writer manualWriter) reference(reference document.Reference) []string {
	lines := []string{"", pauseLine(sectionIndent)}
	for _, section := range reference.Sections {
		lines = append(lines, writer.pageSection(section)...)
	}
	return lines
}

// detailsApart splits the blocks outside sections into those for the description and a project's details.
func detailsApart(blocks []document.Block) ([]document.Block, []document.Reference) {
	others, details := []document.Block{}, []document.Reference{}
	for _, block := range blocks {
		if reference, isReference := block.(document.Reference); isReference {
			details = append(details, reference)
		} else {
			others = append(others, block)
		}
	}
	return others, details
}

// pageName is the name of a page's manual: the host for the résumé, the slug for a project, a post or a notice, the
// path with hyphens for the blog's lists (blog-series) and the contact page, and for a filtered view the name of the
// page it filters. The index is served in markdown alone and has no manual, so its name is blank.
func (writer manualWriter) pageName(shown document.Page) string {
	page, _ := shown.Unfiltered()
	switch page.Kind {
	case document.PageResume:
		return writer.site.Host()
	case document.PageProject, document.PagePost, document.PageNotice:
		return page.Slug
	case document.PageBlog, document.PageBlogSeries, document.PageContact:
		return strings.ReplaceAll(strings.TrimPrefix(routes.Path(page, routes.FormatChosen), pathRoot), pathRoot, nameJoint)
	case document.PageNone, document.PageIndex, document.PageCV:
	}
	return ""
}

// name writes the NAME section: the title with its subtitle, then the author's location on its own line.
func (writer manualWriter) name(head document.Head) []string {
	name := joinedWords(dashWord, writer.words(head.Title), writer.words(head.Subtitle()))
	place := [][]manualWord{}
	for _, part := range writer.locationParts(head) {
		place = append(place, fieldWords(part))
	}
	lines := append([]string{"", strings.ToUpper(writer.siteWords.ManualName)}, paragraph(sectionIndent, 0, name)...)
	return append(lines, paragraph(sectionIndent, 0, joinedWords(dotWord, place...))...)
}

// locationParts returns the author's location as the site's words say it, on the résumé only.
func (writer manualWriter) locationParts(head document.Head) []string {
	if resume, isResume := head.Kind.(document.HeadResume); isResume {
		return resume.Location.Said(writer.siteWords.BasedIn.Fill)
	}
	return nil
}

// description writes the DESCRIPTION section, which is what the page says about itself outside its sections; nothing if
// there is none.
func (writer manualWriter) description(head document.Head, others []document.Block) []string {
	lines := paragraph(sectionIndent, 0, writer.words(head.Lead))
	switch kind := head.Kind.(type) {
	case document.HeadPost:
		lines = writer.postDescription(head, kind, lines)
	case document.HeadList:
		lines = append(lines, writer.tagLines(kind.Filters)...)
	case document.HeadProject:
		lines = append(lines, writer.project(kind.Project)...)
	case document.HeadResume, document.HeadContact, document.HeadNotice, document.HeadIndex, document.HeadCV, document.HeadTab,
		document.HeadView:
	}
	lines = trimBlank(append(lines, writer.blocks(others, sectionIndent)...))
	if len(lines) == 0 {
		return nil
	}
	return append([]string{"", strings.ToUpper(writer.siteWords.ManualDescription)}, lines...)
}

// postDescription adds a post's version note before the lead's lines, and its languages and tags after.
func (writer manualWriter) postDescription(head document.Head, post document.HeadPost, lead []string) []string {
	lines := lead
	if note := versionNote(head); len(note) > 0 {
		lines = append(append(paragraph(sectionIndent, 0, writer.words(note)), ""), lines...)
	}
	if len(post.Languages) > 0 {
		languages := make([][]manualWord, 0, len(post.Languages))
		for _, language := range post.Languages {
			languages = append(languages, writer.words(language.Spans()))
		}
		lines = append(append(lines, ""), paragraph(sectionIndent, 0, joinedWords(dotWord, languages...))...)
	}
	return append(lines, writer.tagLines(post.Filters)...)
}

// tagLines writes the tags a page filters the blog's list by, after a blank line; none if it has none.
func (writer manualWriter) tagLines(filters []document.Filter) []string {
	named := document.TagsOf(filters)
	if len(named) == 0 {
		return nil
	}
	tags := make([][]manualWord, 0, len(named))
	for _, tag := range named {
		tags = append(tags, fieldWords(tag))
	}
	return append([]string{""}, paragraph(sectionIndent, 0, joinedWords(dotWord, tags...))...)
}

// project writes where a project's code lives and how to install it as labelled pairs, each other way to get it under
// its note (a note is too long a label for the pairs' column), then the facts about it.
func (writer manualWriter) project(project document.Project) []string {
	gets := project.Repository.Facts()
	if install, installed := project.InstallFact(); installed {
		gets = append(gets, install)
	}
	lines := append([]string{""}, writer.pairs(sectionIndent, gets)...)
	for _, alternative := range project.Alternatives {
		lines = append(append(lines, ""), paragraph(sectionIndent, 0, writer.words(alternative.Note))...)
		lines = append(lines, codeLines(sectionIndent+bulletHang, alternative.Command)...)
	}
	if about := project.AboutFacts(); len(about) > 0 {
		lines = append(append(lines, ""), writer.pairs(sectionIndent, about)...)
	}
	return lines
}

// pageSection writes a section: its title in capitals over its blocks.
func (writer manualWriter) pageSection(section document.Section) []string {
	lines := []string{"", strings.ToUpper(wordsText(writer.words(section.Title)))}
	return append(lines, trimBlank(writer.blocks(section.Blocks, sectionIndent))...)
}

// blocks writes the blocks at an indent, a blank line before each.
func (writer manualWriter) blocks(blocks []document.Block, indent int) []string {
	lines := []string{}
	for _, block := range blocks {
		lines = append(append(lines, ""), writer.block(block, indent)...)
	}
	return lines
}

func (writer manualWriter) block(block document.Block, indent int) []string {
	switch typed := block.(type) {
	case document.Section:
		title := paragraph(indent, 0, writer.words(typed.Title))
		return append(title, trimBlank(writer.blocks(typed.Blocks, indent+sectionIndent))...)
	case document.Paragraph:
		return paragraph(indent, 0, writer.words(typed.Spans))
	case document.Table:
		return writer.table(indent, typed)
	case document.CodeBlock:
		return codeLines(indent, typed.Text())
	case document.List:
		return writer.list(indent, typed)
	case document.Quote:
		return writer.quote(indent, typed)
	case document.Pause:
		return pause(indent)
	case document.Figure:
		return standIn(indent, typed.Alt, writer.site.Address(typed.Picture, routes.FormatManual), typed.Caption)
	case document.Widget:
		// The post's page runs the live widget.
		return standIn(indent, typed.Alt, writer.site.Address(typed.Live, routes.FormatChosen), typed.Caption)
	case document.Card:
		return writer.card(indent, typed)
	case document.Compare:
		return writer.compare(indent, typed)
	case document.Diagram:
		return writer.drawnOrStoodIn(indent, compose.MarkedDiagram(typed.Drawing, pageWidth-indent), typed.Live, typed.Alt, typed.Caption)
	case document.Chart:
		return writer.drawnOrStoodIn(indent, compose.MarkedChart(typed, pageWidth-indent), typed.Live, typed.Alt, typed.Caption)
	case document.Facts:
		return writer.pairs(indent, typed.List)
	case document.Experience:
		return writer.experience(indent, typed)
	case document.Points:
		return writer.bullets(indent, typed.List)
	case document.Side:
		return trimBlank(writer.blocks(typed.Blocks, indent))
	case document.Clip:
		// A terminal cannot play a recording: it stands in as a picture does.
		return standIn(indent, document.PlainText(typed.Shows), writer.site.Address(typed.Plays, routes.FormatManual), "")
	case document.Reference:
		// Manual writes these after the sections (detailsApart), so none is among these blocks.
		return nil
	case document.ProjectList:
		return writer.projectList(indent, typed)
	case document.Contents:
		return writer.contents(indent, typed)
	case document.Posts:
		return writer.posts(indent, typed)
	}
	return nil
}

// projectList writes the projects section: featured, auxiliary and told-in-words projects, as the page groups them.
func (writer manualWriter) projectList(indent int, list document.ProjectList) []string {
	lines := paragraph(indent, 0, writer.words(list.Line))
	inner := indent + sectionIndent
	for _, project := range list.Featured {
		lines = append(lines, writer.projectTitle(indent, project.Name, project.Tagline)...)
		lines = append(lines, paragraph(inner, 0, writer.words(project.Description))...)
		lines = append(lines, paragraph(inner, 0, writer.partWords(document.NameParts(project.Stack)))...)
		lines = append(lines, paragraph(inner, 0, fieldWords(writer.site.Address(project.Page, routes.FormatManual)))...)
	}
	for _, project := range list.Auxiliary {
		lines = append(lines, writer.projectTitle(indent, project.Name, project.Tagline)...)
		lines = append(lines, paragraph(inner, 0, plainWords(project.Repository.URL))...)
	}
	if len(list.Told) > 0 {
		lines = append(lines, "", pauseLine(indent))
	}
	for _, project := range list.Told {
		lines = append(lines, writer.projectTitle(indent, project.Name, project.Tagline)...)
		lines = append(lines, paragraph(inner, 0, writer.words(project.Description))...)
	}
	return trimBlank(lines)
}

// projectTitle writes a project's name and tagline with a dash between, after a blank line.
func (writer manualWriter) projectTitle(indent int, name, tagline []document.Span) []string {
	return append([]string{""}, paragraph(indent, 0, joinedWords(dashWord, writer.words(name), writer.words(tagline)))...)
}

// partWords are parts as words: each part one word, its words its pieces, and a dot on the last piece of each but the
// last, so a line breaks after a dot and a dot never opens one.
func (writer manualWriter) partWords(parts document.Parts) []manualWord {
	words := make([]manualWord, 0, len(parts.List))
	for index, part := range parts.List {
		pieces := []string{}
		for _, written := range writer.words(part) {
			pieces = append(pieces, written.pieces...)
		}
		if last := len(pieces) - 1; last >= 0 && index < len(parts.List)-1 {
			pieces[last] += space + dotWord
		}
		words = append(words, manualWord{pieces: pieces})
	}
	return words
}

// posts writes a group of the blog's list: its line and count, then each post after a blank line; a series' parts on a
// project's page, which have neither, open with the first post.
func (writer manualWriter) posts(indent int, posts document.Posts) []string {
	lines := paragraph(indent, 0, writer.words(posts.Line))
	lines = append(lines, paragraph(indent, 0, writer.words(posts.Count))...)
	for _, post := range posts.List {
		lines = append(append(lines, ""), writer.listedPost(indent, post)...)
	}
	return trimBlank(lines)
}

// listedPost writes one post of the blog's list, or of a series on a project's page, as an entry: title and day, then
// the lines that say what it is, where it stands and the releases it covers among them.
func (writer manualWriter) listedPost(indent int, post document.ListedPost) []string {
	when, address := []manualWord{}, ""
	switch typed := post.Readiness.(type) {
	case document.PostOut:
		when, address = fieldWords(dayText(typed.Published)), writer.site.Address(typed.Page, routes.FormatManual)
	case document.ComingPart:
		when = writer.words(typed.Coming)
	}
	lines := titleLine(indent, writer.words(post.Title), when)
	inner := indent + sectionIndent
	lines = append(lines, paragraph(inner, 0, writer.words(post.Lead))...)
	releases := fieldWords(strings.Join(post.Releases.Ends(), rangeDash))
	lines = append(lines, paragraph(inner, 0, joinedWords(dotWord, writer.words(post.Part), writer.words(post.Series), releases))...)
	tags := make([][]manualWord, 0, len(post.Tags))
	for _, tag := range post.Tags {
		tags = append(tags, fieldWords(tag))
	}
	lines = append(lines, paragraph(inner, 0, joinedWords(dotWord, tags...))...)
	return append(lines, paragraph(inner, 0, fieldWords(address))...)
}

// contents writes each listing as a bullet: title, address (linkAddress) and a note.
func (writer manualWriter) contents(indent int, contents document.Contents) []string {
	lines := []string{}
	for _, listing := range contents.Listings {
		title := writer.words(listing.Title)
		if address := writer.linkAddress(listing.Target); address != "" {
			title = append(title, plainWords(addressOpening+address+addressClosing)...)
		}
		lines = append(lines, bullet(indent, joinedWords(dashWord, title, writer.words(listing.Note)))...)
	}
	return lines
}

// linkAddress returns where a link leads: the manual of a site page, or an outside address whole; blank for a mail, a
// file or a feed.
func (writer manualWriter) linkAddress(target document.Target) string {
	if outside, isOutside := target.(document.Address); isOutside {
		return outside.URL
	}
	return writer.siteAddress(target)
}

// experience writes the line, the technologies in a paragraph, then each role a view does not filter out, each part
// after a blank line.
func (writer manualWriter) experience(indent int, experience document.Experience) []string {
	head := experience.Head
	parts := [][]string{paragraph(indent, 0, writer.words(head.Line)), paragraph(indent, 0, writer.partWords(document.TechnologyParts(head.Technologies)))}
	for _, role := range experience.Roles {
		if !role.FilteredOut {
			parts = append(parts, writer.entry(indent, role))
		}
	}
	lines := []string{}
	for _, part := range parts {
		if len(part) > 0 {
			lines = append(append(lines, ""), part...)
		}
	}
	return trimBlank(lines)
}

// entry writes an entry's title and subtitle with its period at the right, then its technologies, points and
// description paragraphs, each paragraph after a blank line.
func (writer manualWriter) entry(indent int, entry document.Entry) []string {
	left := joinedWords(dashWord, writer.words(entry.Title), writer.words(entry.Subtitle))
	lines := titleLine(indent, left, fieldWords(periodText(entry.Period)))
	inner := indent + sectionIndent
	lines = append(lines, paragraph(inner, 0, writer.partWords(document.TechnologyParts(entry.Technologies)))...)
	lines = append(lines, writer.bullets(inner, entry.Points)...)
	for _, passage := range entry.Description {
		lines = append(append(lines, ""), paragraph(inner, 0, writer.words(passage.Spans))...)
	}
	return lines
}

// table writes a table with a header in columns, as tbl(1) does, when it fits the page. Otherwise (no header, or too
// wide) each row is a bullet of its cells, the header first.
func (writer manualWriter) table(indent int, table document.Table) []string {
	rows := table.Rows
	if len(table.Header.Cells) > 0 {
		rows = append([]document.Row{table.Header}, rows...)
	}
	cellWords := make([][][]manualWord, 0, len(rows))
	cellTexts := make([][]string, 0, len(rows))
	for _, row := range rows {
		words, texts := [][]manualWord{}, []string{}
		for _, cell := range row.Cells {
			words = append(words, writer.words(cell.Spans))
			texts = append(texts, wordsText(words[len(words)-1]))
		}
		cellWords, cellTexts = append(cellWords, words), append(cellTexts, texts)
	}
	widths := cellWidths(cellTexts)
	if len(table.Header.Cells) > 0 && indent+widthOfColumns(widths) <= pageWidth {
		return columnedRows(indent, cellTexts, widths)
	}
	lines := []string{}
	for _, words := range cellWords {
		lines = append(lines, bullet(indent, joinedWords(dashWord, words...))...)
	}
	return lines
}

// columnedRows lays rows out in columns of the widths, with a rule under the header, the first row.
func columnedRows(indent int, cells [][]string, widths []int) []string {
	rule := make([]string, 0, len(widths))
	for _, width := range widths {
		rule = append(rule, strings.Repeat(headerRule, width))
	}
	lines := []string{}
	for index, row := range cells {
		lines = append(lines, columnedLine(indent, row, widths))
		if index == 0 {
			lines = append(lines, columnedLine(indent, rule, widths))
		}
	}
	return lines
}

// columnedLine writes one row, each cell but the last padded to its column's width.
func columnedLine(indent int, row []string, widths []int) string {
	var line strings.Builder
	line.WriteString(strings.Repeat(space, indent))
	for place, text := range row {
		line.WriteString(text)
		if place < len(row)-1 {
			line.WriteString(strings.Repeat(space, widths[place]-textWidth(text)+columnGap))
		}
	}
	return line.String()
}

// cellWidths returns each column's width, that of its widest cell.
func cellWidths(cells [][]string) []int {
	widths := []int{}
	for _, row := range cells {
		for place, text := range row {
			if place == len(widths) {
				widths = append(widths, 0)
			}
			widths[place] = max(widths[place], textWidth(text))
		}
	}
	return widths
}

// widthOfColumns is the total width of the columns and the gaps between them.
func widthOfColumns(widths []int) int {
	total := 0
	for _, width := range widths {
		total += width
	}
	return total + max(len(widths)-1, 0)*columnGap
}

// list writes a list's items after their marks, a dash or a number, with later lines standing in under the text as
// far as the widest mark takes.
func (writer manualWriter) list(indent int, list document.List) []string {
	marks := listMarks(list)
	hang := bulletHang
	for _, mark := range marks {
		hang = max(hang, textWidth(mark)+1)
	}
	lines := []string{}
	for index, item := range list.Items {
		inner := writer.itemBlocks(item.Blocks, indent+hang)
		first := strings.Repeat(space, indent) + marks[index]
		if len(inner) > 0 {
			first += strings.Repeat(space, hang-textWidth(marks[index])) + strings.TrimPrefix(inner[0], strings.Repeat(space, indent+hang))
			inner = inner[1:]
		}
		lines = append(append(lines, first), inner...)
	}
	return lines
}

// listMarks returns the mark of each item: a dash, or its number.
func listMarks(list document.List) []string {
	marks := make([]string, 0, len(list.Items))
	for index := range list.Items {
		mark := bulletMark
		if list.Ordered {
			mark = list.Number(index)
		}
		marks = append(marks, mark)
	}
	return marks
}

// itemBlocks writes an item's blocks: a nested list directly under the block before it, as markdown does, any other
// block after a blank line.
func (writer manualWriter) itemBlocks(blocks []document.Block, indent int) []string {
	lines := []string{}
	for place, block := range blocks {
		if _, isList := block.(document.List); place > 0 && !isList {
			lines = append(lines, "")
		}
		lines = append(lines, writer.block(block, indent)...)
	}
	return lines
}

// drawnOrStoodIn writes a diagram or a chart, laid out for the page's width, in its box marks where it fits the page,
// its caption under it; else, since a wrapped picture is no picture, its alt text, the address of the post's page at
// it, and its caption stand in for it, as a widget's do.
func (writer manualWriter) drawnOrStoodIn(indent int, marked compose.MarkedDrawing, live document.Anchor, alt, caption string) []string {
	if marked.Width > pageWidth-indent {
		return standIn(indent, alt, writer.site.Address(live, routes.FormatChosen), caption)
	}
	return append(markLines(indent, marked.Marks), paragraph(indent, 0, fieldWords(caption))...)
}

// compare writes a comparison: its variants' diagrams in box marks one under another, each under its title, then its
// table and its caption, each laid out for the page's whole width, the manual standing none beside another; where the
// widest diagram is wider than the page even wrapped, since a wrapped picture is no picture, its alt text and the
// address of the post's page stand in for the diagrams.
func (writer manualWriter) compare(indent int, compare document.Compare) []string {
	under := slices.Concat([]string{""}, writer.table(indent, compare.Table), paragraph(indent, 0, fieldWords(compare.Caption)))
	laid, width := compose.LayOutVariants(compare.Variants, pageWidth-indent)
	if width > pageWidth-indent {
		return slices.Concat(standIn(indent, compare.Alt, writer.site.Address(compare.Live, routes.FormatChosen), ""), under)
	}
	lines := []string{}
	for place, variant := range compare.Variants {
		if place > 0 {
			lines = append(lines, "")
		}
		lines = slices.Concat(lines, paragraph(indent, 0, fieldWords(variant.Title)), markLines(indent, compose.DiagramMarks(laid[place])))
	}
	return slices.Concat(lines, under)
}

// quote writes a quote's blocks behind a bar; one that folds is written whole, the manual having no fold.
func (writer manualWriter) quote(indent int, quote document.Quote) []string {
	inner := trimBlank(writer.blocks(quote.Whole(), indent+quoteIndent))
	bar := strings.Repeat(space, indent) + quoteBar
	lines := make([]string, 0, len(inner))
	for _, line := range inner {
		lines = append(lines, bar+strings.TrimPrefix(line, strings.Repeat(space, indent+1)))
	}
	return lines
}

// pause writes a pause with a blank line above and below.
func pause(indent int) []string {
	return []string{"", pauseLine(indent), ""}
}

// pauseLine is the pause mark centred between the indent and the page's edge.
func pauseLine(indent int) string {
	room := pageWidth - indent - textWidth(look.PauseMark)
	return strings.Repeat(space, indent+room/sides) + look.PauseMark
}

// standIn writes what replaces a picture or a widget in a terminal: its alt text, its address and its caption, each on
// its own line.
func standIn(indent int, alt, address, caption string) []string {
	enclosed := addressOpening + address + addressClosing
	lines := slices.Concat(paragraph(indent, 0, fieldWords(alt)), paragraph(indent, 0, plainWords(enclosed)))
	return append(lines, paragraph(indent, 0, fieldWords(caption))...)
}

// notes writes the notes the blocks cite in their own section, each after its number; none if there are none.
func (writer manualWriter) notes(notes []document.Note) []string {
	if len(notes) == 0 {
		return nil
	}
	lines := []string{"", strings.ToUpper(writer.siteWords.ManualNotes)}
	for _, note := range notes {
		mark := numberMark(note.Number)
		lines = append(lines, paragraph(sectionIndent, textWidth(mark)+1, append(plainWords(mark), writer.words(note.Spans)...))...)
	}
	return lines
}

// numberMark is a number in brackets: a note's, where it is cited and where its words open, and an outside address's,
// where its link stands and where the page ends with it.
func numberMark(number int) string {
	return numberOpens + strconv.Itoa(number) + numberCloses
}

// addressRegister numbers the addresses outside the site that a manual's links lead to, in the order the page first
// leads to each, so a reader of the page, with no way to follow a link, finds where it goes at the page's end. Its
// numbers start at first, after the page's notes, so no number marks two things.
type addressRegister struct {
	first     int
	addresses []string
}

// numberOf is the number of an address; an address met before keeps its number.
func (register *addressRegister) numberOf(address string) int {
	if place := slices.Index(register.addresses, address); place >= 0 {
		return register.first + place
	}
	register.addresses = append(register.addresses, address)
	return register.first + len(register.addresses) - 1
}

// references writes the addresses the links of the page lead to, each after its number; none if no link leads outside.
func (writer manualWriter) references() []string {
	if len(writer.addresses.addresses) == 0 {
		return nil
	}
	lines := []string{""}
	for place, address := range writer.addresses.addresses {
		mark := numberMark(writer.addresses.first + place)
		lines = append(lines, paragraph(0, textWidth(mark)+1, plainWords(mark, address))...)
	}
	return lines
}

// pairs writes labels with their values in a column after the widest label.
func (writer manualWriter) pairs(indent int, facts []document.Fact) []string {
	labelWidth := 0
	for _, fact := range facts {
		labelWidth = max(labelWidth, textWidth(fact.Label))
	}
	column := labelWidth + labelGap
	lines := []string{}
	for _, fact := range facts {
		for index, line := range wrap(writer.words(fact.Value), pageWidth-indent-column) {
			lead := strings.Repeat(space, column)
			if index == 0 {
				lead = fact.Label + strings.Repeat(space, column-textWidth(fact.Label))
			}
			lines = append(lines, strings.Repeat(space, indent)+lead+line)
		}
	}
	return lines
}

// titleLine writes the left words and, right-aligned on the same line, the right words; they take their own lines if
// both do not fit.
func titleLine(indent int, left, right []manualWord) []string {
	leftText, rightText := wordsText(left), wordsText(right)
	gap := pageWidth - indent - textWidth(leftText) - textWidth(rightText)
	if rightText == "" || gap < columnGap {
		return append(paragraph(indent, 0, left), paragraph(indent, 0, right)...)
	}
	return []string{strings.Repeat(space, indent) + leftText + strings.Repeat(space, gap) + rightText}
}

// bullets writes the points, each as a bullet.
func (writer manualWriter) bullets(indent int, points []document.Point) []string {
	lines := []string{}
	for _, point := range points {
		lines = append(lines, bullet(indent, writer.words(point.Spans))...)
	}
	return lines
}

// bullet writes words as a list item, later lines standing in under its text.
func bullet(indent int, words []manualWord) []string {
	return paragraph(indent, bulletHang, append(plainWords(bulletMark), words...))
}

// paragraph wraps words at an indent; lines after the first stand in by the hang.
func paragraph(indent, hang int, words []manualWord) []string {
	lines := []string{}
	for index, line := range wrap(words, pageWidth-indent-hang) {
		lead := indent
		if index > 0 {
			lead += hang
		}
		lines = append(lines, strings.Repeat(space, lead)+line)
	}
	return lines
}

// codeLines writes code line for line at an indent, never wrapped, with tabs as spaces.
func codeLines(indent int, code string) []string {
	lines := []string{}
	for line := range strings.SplitSeq(code, lineEnd) {
		lines = append(lines, strings.Repeat(space, indent)+expandedTabs(line))
	}
	return lines
}

// markLines writes a diagram's or a chart's box marks, a line of plain text for each row, from an indent, as code is:
// each cell's glyph, a cell a wide glyph covers holding none, and no space at a line's end.
func markLines(indent int, rows []compose.DiagramMarkRow) []string {
	lines := []string{}
	for _, row := range rows {
		var builder strings.Builder
		for _, mark := range row {
			builder.WriteString(mark.Glyph)
		}
		lines = append(lines, strings.TrimRight(strings.Repeat(space, indent)+builder.String(), space))
	}
	return lines
}

// expandedTabs replaces each tab with spaces to the next tab stop, counted from the line's start. A tab is never left
// for the terminal, whose stops the page's indent would shift.
func expandedTabs(line string) string {
	var builder strings.Builder
	column := 0
	for _, letter := range line {
		if letter != tabLetter {
			builder.WriteRune(letter)
			column++
			continue
		}
		stop := look.TabStop - column%look.TabStop
		builder.WriteString(strings.Repeat(space, stop))
		column += stop
	}
	return builder.String()
}

// columns writes three texts at the left, centre and right of one line.
func columns(left, centre, right string) string {
	line := left
	start := max((pageWidth-textWidth(centre))/sides, textWidth(left)+1)
	line += strings.Repeat(space, start-textWidth(line)) + centre
	return line + strings.Repeat(space, max(pageWidth-textWidth(line)-textWidth(right), 1)) + right
}

// wrap breaks words into lines of at most width: a word whole where it fits, a part's pieces apart where the part is
// wider, and a longer piece on a line of its own.
func wrap(words []manualWord, width int) []string {
	lines := []string{}
	line := ""
	for _, word := range laidTexts(words, width) {
		switch {
		case line == "":
			line = word
		case textWidth(line)+1+textWidth(word) <= width:
			line += space + word
		default:
			lines = append(lines, line)
			line = word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

// laidTexts are words as wrap lays them in lines of a width: each whole where it fits the width, its pieces apart
// where it is wider.
func laidTexts(words []manualWord, width int) []string {
	laid := make([]string, 0, len(words))
	for _, word := range words {
		if whole := word.text(); textWidth(whole) <= width {
			laid = append(laid, whole)
			continue
		}
		laid = append(laid, word.pieces...)
	}
	return laid
}

// words returns the words of spans as a terminal shows them: marks dropped, a link as its text and, where it leads to
// a page or outside the site, its address, and a command as one unbreakable word.
func (writer manualWriter) words(spans []document.Span) []manualWord {
	reader := wordReader{words: []manualWord{}, word: ""}
	writer.readSpans(&reader, spans)
	return reader.done()
}

// siteAddress is the manual a link inside the site leads to; for a section it is its page's, as curl and man read no
// anchor.
func (writer manualWriter) siteAddress(target document.Target) string {
	switch typed := target.(type) {
	case document.Page:
		return writer.site.Address(typed, routes.FormatManual)
	case document.Anchor:
		return writer.site.Address(typed.Page, routes.FormatManual)
	case document.Address, document.Mail, document.File, document.Feed:
	}
	return ""
}

func (writer manualWriter) readSpans(reader *wordReader, spans []document.Span) {
	for _, span := range spans {
		switch typed := span.(type) {
		case document.Text:
			reader.read(typed.Text)
		case document.Code:
			reader.keep(typed.Text)
		case document.Gap:
			reader.read(typed.Text)
		case document.Parts:
			reader.end()
			reader.words = append(reader.words, writer.partWords(typed)...)
		case document.Highlight:
			writer.readSpans(reader, typed.Spans)
		case document.Emphasis:
			writer.readSpans(reader, typed.Spans)
		case document.Strong:
			writer.readSpans(reader, typed.Spans)
		case document.Note:
			reader.keep(numberMark(typed.Number))
		case document.Link:
			writer.readLink(reader, typed)
		case document.KnownMonth:
			reader.read(monthText(typed))
		case document.StatusMark:
			// the words after the mark say the status
		}
	}
}

// readLink reads a link's words, then where it leads: a link outside the site carries its address's number, which the
// page's end explains; a link to a page of the site, the address after it.
func (writer manualWriter) readLink(reader *wordReader, link document.Link) {
	writer.readSpans(reader, link.Spans)
	address := writer.linkAddress(link.Target)
	switch {
	case address == "" || namesAddress(link.Spans, address):
	case isOutside(link.Target):
		reader.keep(numberMark(writer.addresses.numberOf(address)))
	default:
		reader.read(space + addressOpening + address + addressClosing)
	}
}

// isOutside is whether a target is an address outside the site.
func isOutside(target document.Target) bool {
	_, outside := target.(document.Address)
	return outside
}

// namesAddress reports whether a link's text is already its address, with or without the scheme, so the manual does not
// write it twice.
func namesAddress(spans []document.Span, address string) bool {
	shown := document.PlainText(spans)
	return shown == address || shown == strings.TrimPrefix(strings.TrimPrefix(address, secureScheme), plainScheme)
}

// wordReader gathers words from text read piece by piece; a space ends a word.
type wordReader struct {
	words []manualWord
	word  string
}

// read takes text, ending a word at each space.
func (reader *wordReader) read(text string) {
	for _, letter := range text {
		if unicode.IsSpace(letter) {
			reader.end()
			continue
		}
		reader.word += string(letter)
	}
}

// keep adds text, spaces included, to the current word.
func (reader *wordReader) keep(text string) {
	reader.word += text
}

func (reader *wordReader) end() {
	if reader.word != "" {
		reader.words = append(reader.words, plainWords(reader.word)...)
	}
	reader.word = ""
}

func (reader *wordReader) done() []manualWord {
	reader.end()
	return reader.words
}

// joinedWords joins the non-empty parts with the separator between each two.
func joinedWords(separator string, parts ...[]manualWord) []manualWord {
	words := []manualWord{}
	for _, part := range parts {
		if len(part) == 0 {
			continue
		}
		if len(words) > 0 {
			words = append(words, plainWords(separator)...)
		}
		words = append(words, part...)
	}
	return words
}

// trimBlank drops a leading blank line, for blocks that stand directly under a title.
func trimBlank(lines []string) []string {
	if len(lines) > 0 && lines[0] == "" {
		return lines[1:]
	}
	return lines
}

// textWidth is how many terminal columns a text takes.
//
//wrapper:the one place the manual says how it measures a text, which every line it lays out reads
func textWidth(text string) int {
	return utf8.RuneCountInString(text)
}
