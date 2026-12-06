package compose

import (
	"slices"
	"strings"

	"github.com/yuin/goldmark/ast"
	extensionast "github.com/yuin/goldmark/extension/ast"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
)

// The level a post's body and a container's blocks stand at, above every heading's, so each heading opens a section;
// and the level goldmark gives emphasis that is strong
const (
	bodyLevel   = 0
	strongLevel = 2
)

// What a paragraph's line is joined to the next with where its author broke it, and what ends a line of code, which
// the code's last line drops
const (
	lineJoint   = " "
	codeLineEnd = "\n"
)

// composedPosts are the posts the blog serves its audience, each a document of its current version with its record, in
// the snapshot's order; each link inside the site read into the page or the feed at its path among paths.
func composedPosts(prepared *Prepared, read blog, paths map[string]document.Target) []ComposedPost {
	author := authorOf(prepared.snapshot.Profile.Person)
	posts := []ComposedPost{}
	for _, post := range read.served {
		drawn := postDocument(currentOf(post), read, prepared, paths)
		posts = append(posts, ComposedPost{Composed: composedPage(drawn.Document, read.postRecord(post, author), read.words), Post: drawn.Kind})
	}
	return posts
}

// PostPicture is a picture of a post the site serves: its file beside the post, and the picture.
type PostPicture struct {
	File    document.File
	Picture content.Picture
}

// picturesOf are the pictures of the posts the blog serves its audience, each at its file beside its post, in no
// order.
func picturesOf(read blog) []PostPicture {
	pictures := []PostPicture{}
	for _, post := range read.served {
		for name, picture := range post.Pictures {
			pictures = append(pictures, PostPicture{File: document.File{Page: postPage(post), Name: name}, Picture: picture})
		}
	}
	return pictures
}

// postHeads are the heads of the posts composedPosts makes and of their older versions olderDocuments makes, their
// bodies left unread: where the site serves each version of each post.
func postHeads(read blog) []document.Head {
	heads := []document.Head{}
	for _, post := range read.served {
		head, _ := postHead(currentOf(post), read)
		heads = append(heads, head)
		for _, version := range read.olderVersionsOf(post) {
			head, _ := postHead(version, read)
			heads = append(heads, head)
		}
	}
	return heads
}

// postDocument is a version of a post as every face draws it, where the post stands in the blog: its head, then its
// body walked from the tree the load parsed, which nothing here writes to, its code as Prepare split it, its pictures
// the post's, each heading, widget and diagram named for a link to reach it and each link inside the site read into the
// page or the feed at its path among paths.
func postDocument(version postVersion, read blog, prepared *Prepared, paths map[string]document.Target) Headed[document.HeadPost] {
	text := version.text
	head, kind := postHead(version, read)
	body := bodyReader{
		body: text.Body, page: head.Page, pictures: version.post.Pictures, links: text.SiteLinks, paths: paths, codes: prepared.codes,
		notes: map[int][]document.Span{}, anchors: anchors{},
	}
	return Headed[document.HeadPost]{Document: document.Document{Head: head, Blocks: body.bodyBlocks()}, Kind: kind}
}

// postHead is the head of a version of a post: its page, the post's own or its revision's, its number, the language of
// the blog's words, the version's title, its description as its lead and its page's description, the post's tags as
// the filters of the list they are, the version read, where the post stands in the blog, the feeds that follow it, and
// the languages it is read in.
func postHead(version postVersion, read blog) (document.Head, document.HeadPost) {
	post, description, siteWords := version.post, textSpans(version.text.Description), read.words
	languages := read.languagesOf(version)
	kind := document.HeadPost{
		Number: post.ID, Filters: read.postFilters(post), Version: read.versionOf(version, siteWords, languages),
		Place: read.placeOf(post), Description: description, Feeds: read.feedLinks(read.seriesShownOn(post)), Languages: languages,
	}
	return document.Head{Page: version.page, Language: siteWords.Tag(), Title: textSpans(version.text.Title), Lead: description, Kind: kind}, kind
}

// bodyReader reads a post's body into blocks: the body; the post's page and its pictures, by their names, which its
// figures stand beside and are sized by; its links inside the site, as the load read them, by their nodes, and the
// site's pages and feeds by the paths they name; its code as Prepare split it, by its node; the words of each footnote
// by its number, read first, which every citation of it carries; and the anchors its headings, widgets and diagrams
// took so far.
type bodyReader struct {
	body     content.Markdown
	page     document.Page
	pictures map[string]content.Picture
	links    map[*ast.Link]content.WrittenLink
	paths    map[string]document.Target
	codes    map[ast.Node]document.CodeBlock
	notes    map[int][]document.Span
	anchors  anchors
}

// bodyBlocks are the blocks of the body the reader reads, its footnotes' words read first, which every citation of one
// carries.
func (reader bodyReader) bodyBlocks() []document.Block {
	// readNote returns no error, so the walk ends with none
	_ = ast.Walk(reader.body.Tree, reader.readNote)
	return reader.containedBlocks(reader.body.Tree)
}

// readNote keeps the words of a footnote the walk meets, by its number; the load holds a footnote to one paragraph.
func (reader bodyReader) readNote(node ast.Node, entering bool) (ast.WalkStatus, error) {
	footnote, isFootnote := node.(*extensionast.Footnote)
	if !isFootnote || !entering {
		return ast.WalkContinue, nil
	}
	reader.notes[footnote.Index] = reader.spans(footnote.FirstChild())
	return ast.WalkSkipChildren, nil
}

// containedBlocks are the blocks a node holds: the body's, a quote's, a list item's.
func (reader bodyReader) containedBlocks(parent ast.Node) []document.Block {
	return reader.blocksOf(childrenOf(parent))
}

// blocksOf are the blocks of nodes that stand at the body's level.
func (reader bodyReader) blocksOf(nodes []ast.Node) []document.Block {
	blocks, _ := reader.nested(nodes, bodyLevel)
	return blocks
}

// childrenOf are the nodes a node holds, in order.
func childrenOf(parent ast.Node) []ast.Node {
	children := []ast.Node{}
	for child := parent.FirstChild(); child != nil; child = child.NextSibling() {
		children = append(children, child)
	}
	return children
}

// quote is a quote of the body: its blocks before its fold, those between the fold and the second fold that closes it,
// which stay folded, those after the second, shown again, and the fold's name, counted as an anchor is; none of the
// tail where the fold runs to the quote's end, and none of the last three where the quote has no fold.
func (reader bodyReader) quote(quote ast.Node) document.Quote {
	children := childrenOf(quote)
	fold := slices.IndexFunc(children, isFold)
	if fold < 0 {
		return document.Quote{Blocks: reader.blocksOf(children), Folded: nil, Tail: nil, Fold: ""}
	}
	// the fold takes its name before the blocks it holds, so names are counted in reading order
	name := reader.anchors.given(foldAnchor)
	after := children[fold+1:]
	closing := slices.IndexFunc(after, isFold)
	if closing < 0 {
		return document.Quote{Blocks: reader.blocksOf(children[:fold]), Folded: reader.blocksOf(after), Tail: nil, Fold: name}
	}
	return document.Quote{
		Blocks: reader.blocksOf(children[:fold]), Folded: reader.blocksOf(after[:closing]), Tail: reader.blocksOf(after[closing+1:]), Fold: name,
	}
}

// isFold is whether a node is where a quote folds or closes its fold.
func isFold(node ast.Node) bool {
	return node.Kind() == content.KindFold
}

// nested are the blocks of nodes under a heading of a level, and the nodes after them: each heading deeper than the
// level opens a section holding what follows it up to the next heading of its own level or above, where the run
// under the level ends.
func (reader bodyReader) nested(nodes []ast.Node, level int) ([]document.Block, []ast.Node) {
	blocks := []document.Block{}
	for len(nodes) > 0 {
		heading, isHeading := nodes[0].(*ast.Heading)
		switch {
		case isHeading && heading.Level <= level:
			return blocks, nodes
		case isHeading:
			title := reader.spans(heading)
			// the heading takes its anchor before what it holds, so anchors are counted in reading order
			name := reader.anchors.headingAnchor(title)
			inside, rest := reader.nested(nodes[1:], heading.Level)
			blocks = append(blocks, document.Section{Title: title, Name: name, Blocks: inside})
			nodes = rest
		default:
			if block, isBlock := reader.block(nodes[0]); isBlock {
				blocks = append(blocks, block)
			}
			nodes = nodes[1:]
		}
	}
	return blocks, nil
}

// block is the block a node of the body is, of each block kind content.PostKinds names; none for the list of
// footnotes, whose words stand where a line cites them, and a link's definition, which the links it names carry. A
// heading the nesting reads, and the parts of a list or a table their own block. A paragraph that opens with a picture
// is a figure: the load holds a picture to a paragraph of its own. A fold is no block: quote splits a quote at it.
func (reader bodyReader) block(node ast.Node) (document.Block, bool) {
	switch typed := node.(type) {
	case *ast.Paragraph, *ast.TextBlock:
		if picture, isPicture := node.FirstChild().(*ast.Image); isPicture {
			return reader.figure(picture), true
		}
		return document.Paragraph{Spans: reader.spans(node)}, true
	case *ast.FencedCodeBlock, *ast.CodeBlock:
		return reader.codes[node], true
	case *content.WidgetNode:
		return reader.widget(typed.Widget), true
	case *content.DiagramNode:
		return reader.diagram(typed.Diagram), true
	case *content.ChartNode:
		return reader.chart(typed.Chart), true
	case *content.CardNode:
		return reader.card(typed.Card), true
	case *content.CompareNode:
		return reader.compare(typed), true
	case *ast.Blockquote:
		return reader.quote(node), true
	case *ast.ThematicBreak:
		return document.Pause{}, true
	case *ast.List:
		return reader.list(typed), true
	case *extensionast.Table:
		return reader.table(typed), true
	case *extensionast.FootnoteList, *ast.LinkReferenceDefinition:
	}
	return nil, false
}

// figure is a picture of the body: its file beside the post, by the name its address gives it, its alt text and its
// caption as a reader reads them, and the size of the picture the load read.
func (reader bodyReader) figure(picture *ast.Image) document.Figure {
	name := content.ResolvedAddress(picture.Destination)
	shown := reader.pictures[name]
	return document.Figure{
		Picture: document.File{Page: reader.page, Name: name},
		Alt:     reader.body.PlainWords(picture),
		Caption: content.Resolved(picture.Title),
		Width:   shown.Width,
		Height:  shown.Height,
	}
}

// widget is a widget of the body, the live one at the post's page by an anchor of the widget's name, counted where an
// earlier widget took it: a heading's anchor, all small letters, never holds the capital a name opens with, nor does a
// name hold the mark the page's own ids open with, so the widget's anchor is its own for good (ADR-0003).
func (reader bodyReader) widget(widget content.Widget) document.Widget {
	live := document.Anchor{Page: reader.page, Name: reader.anchors.given(widget.Name)}
	return document.Widget{Name: widget.Name, Alt: widget.Alt, Caption: widget.Caption, Props: widget.Props, Live: live}
}

// list is a list of the body, its items each holding blocks, numbered from its start where it is in order, tight as the
// source wrote it.
func (reader bodyReader) list(list *ast.List) document.List {
	items := []document.Item{}
	for item := list.FirstChild(); item != nil; item = item.NextSibling() {
		items = append(items, document.Item{Blocks: reader.containedBlocks(item)})
	}
	return document.List{Ordered: list.IsOrdered(), Start: list.Start, Tight: list.IsTight, Items: items}
}

// table is a table of the body: its header, then its rows.
func (reader bodyReader) table(table *extensionast.Table) document.Table {
	header, rows := document.Row{Cells: nil}, []document.Row{}
	for row := table.FirstChild(); row != nil; row = row.NextSibling() {
		if row.Kind() == extensionast.KindTableHeader {
			header = reader.row(row)
			continue
		}
		rows = append(rows, reader.row(row))
	}
	return document.Table{Header: header, Rows: rows}
}

func (reader bodyReader) row(row ast.Node) document.Row {
	cells := []document.Cell{}
	for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
		cells = append(cells, document.Cell{Spans: reader.spans(cell)})
	}
	return document.Row{Cells: cells}
}

// spans are the spans of the inline nodes a node holds, a run of text one span.
func (reader bodyReader) spans(parent ast.Node) []document.Span {
	spans := []document.Span{}
	for child := parent.FirstChild(); child != nil; child = child.NextSibling() {
		spans = reader.appendSpan(spans, child)
	}
	return spans
}

// appendSpan adds the span an inline node is, of each inline kind content.PostKinds names: text as a reader reads
// it, code, emphasis or strong text, a term as a highlight, a link and its target, and a citation of a footnote as the
// note itself.
func (reader bodyReader) appendSpan(spans []document.Span, node ast.Node) []document.Span {
	switch typed := node.(type) {
	case *ast.Text:
		return appendJoined(spans, reader.text(typed))
	case *ast.CodeSpan:
		return append(spans, document.Code{Text: reader.codeSpan(typed)})
	case *ast.Emphasis:
		if typed.Level == strongLevel {
			return append(spans, document.Strong{Spans: reader.spans(typed)})
		}
		return append(spans, document.Emphasis{Spans: reader.spans(typed)})
	case *content.TermNode:
		return append(spans, document.Highlight{Spans: reader.spans(typed)})
	case *ast.Link:
		return append(spans, document.Link{Target: reader.linkTarget(typed), Spans: reader.spans(typed)})
	case *ast.AutoLink:
		label := string(typed.Label(reader.body.Source))
		return append(spans, document.Link{Target: autoLinkTarget(typed.AutoLinkType, label), Spans: textSpans(label)})
	case *extensionast.FootnoteLink:
		return append(spans, document.Note{Number: typed.Index, Spans: reader.notes[typed.Index]})
	}
	return spans
}

// text is a run of text as a reader reads it, a line its author broke joined to the next.
func (reader bodyReader) text(written *ast.Text) string {
	resolved := content.Resolved(written.Segment.Value(reader.body.Source))
	if written.SoftLineBreak() {
		resolved += lineJoint
	}
	return resolved
}

// codeSpan is the text of a code span as written, a line it is broken at joined to the next, as CommonMark reads it.
func (reader bodyReader) codeSpan(span *ast.CodeSpan) string {
	var builder strings.Builder
	for child := span.FirstChild(); child != nil; child = child.NextSibling() {
		if written, isText := child.(*ast.Text); isText {
			value := string(written.Segment.Value(reader.body.Source))
			builder.WriteString(strings.Replace(value, codeLineEnd, lineJoint, 1))
		}
	}
	return builder.String()
}

// appendJoined adds text to the spans, joined to the text that ends them, where they end in text.
func appendJoined(spans []document.Span, text string) []document.Span {
	if last := len(spans) - 1; last >= 0 {
		if before, isText := spans[last].(document.Text); isText {
			spans[last] = document.Text{Text: before.Text + text}
			return spans
		}
	}
	return append(spans, document.Text{Text: text})
}

// linkTarget is where a link leads: inside the site, its page, a section of it or a feed; else its address.
func (reader bodyReader) linkTarget(link *ast.Link) document.Target {
	written, isInside := reader.links[link]
	if !isInside {
		return addressTarget(content.ResolvedAddress(link.Destination))
	}
	target, isServed := reader.paths[written.Link.Path]
	switch {
	case !isServed:
		// a path nothing is served at reads as no page, which Check refuses
		return document.PageOf(document.PageNone)
	case written.Link.Anchor == "":
		return target
	}
	// a feed has no sections, so its section is one of no page, which Check refuses
	page, _ := target.(document.Page)
	return document.Anchor{Page: page, Name: written.Link.Anchor}
}

// addressTarget is where a link's address outside the site leads: a mailbox where it writes to one, an address of the
// web otherwise, which the load holds such an address to.
func addressTarget(address string) document.Target {
	if mailbox, isMail := content.Mailbox(address); isMail {
		return document.Mail{Address: mailbox}
	}
	return document.Address{URL: address}
}

// autoLinkTarget is where an address written between angle brackets leads: a mailbox, or an address of the web.
func autoLinkTarget(kind ast.AutoLinkType, written string) document.Target {
	if kind == ast.AutoLinkEmail {
		return document.Mail{Address: written}
	}
	return document.Address{URL: written}
}
