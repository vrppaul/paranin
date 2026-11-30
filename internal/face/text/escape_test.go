package text

import (
	"slices"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// markdownTree is what a markdown text reads as under GFM's tables, with the text it was read from.
type markdownTree struct {
	root   ast.Node
	source []byte
}

// parsedMarkdown reads a markdown text as GFM does.
func parsedMarkdown(markdown string) markdownTree {
	source := []byte(markdown)
	parser := goldmark.New(goldmark.WithExtensions(extension.Table)).Parser()
	return markdownTree{root: parser.Parse(text.NewReader(source)), source: source}
}

// plainText is the words a node reads as, as a renderer would write them: a mark escaped by a backslash the mark alone
// and a reference to a character the character, code as written, a line break as a line feed.
func (tree markdownTree) plainText(node ast.Node) string {
	return tree.read(node).builder.String()
}

// read walks a node and gathers its words and the addresses its links lead to.
func (tree markdownTree) read(node ast.Node) *plainReading {
	reading := &plainReading{source: tree.source, builder: strings.Builder{}, destinations: nil}
	_ = ast.Walk(node, reading.visit)
	return reading
}

// plainReading gathers the words and the links of a walk through a tree.
type plainReading struct {
	source       []byte
	builder      strings.Builder
	destinations []string
}

func (reading *plainReading) visit(node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	switch typed := node.(type) {
	case *ast.Link:
		reading.destinations = append(reading.destinations, content.ResolvedAddress(typed.Destination))
	case *ast.CodeSpan:
		for child := typed.FirstChild(); child != nil; child = child.NextSibling() {
			reading.builder.Write(child.(*ast.Text).Segment.Value(reading.source))
		}
		return ast.WalkSkipChildren, nil
	case *ast.Text:
		reading.builder.WriteString(content.Resolved(typed.Segment.Value(reading.source)))
		if typed.SoftLineBreak() || typed.HardLineBreak() {
			reading.builder.WriteString("\n")
		}
	case *ast.String:
		reading.builder.Write(typed.Value)
	}
	return ast.WalkContinue, nil
}

// markdownOf is the markdown a document with the blocks is written as.
func markdownOf(test *testing.T, blocks ...document.Block) string {
	test.Helper()
	composed := document.Document{Head: fixtures.HeadOf(document.Page{Kind: document.PageNone, Slug: "", Tab: ""}, nil), Blocks: blocks}
	return Markdown(composed, fixtures.Site(fixtures.LoadedContent(test)), ownWords(test))
}

// Text reads as the text it is, never as markup: not as emphasis, a link, HTML or a block opening a line. A gap
// keeps its brackets, code every backtick and space it holds, and an address its spaces and brackets.
func TestTextNeverReadsAsMarkup(test *testing.T) {
	cases := []struct {
		name         string
		span         document.Span
		words        string
		destinations []string
	}{
		{name: "emphasis marks in text", span: document.Text{Text: "a *b* _c_"}, words: "a *b* _c_", destinations: nil},
		{name: "a backtick and a backslash in text", span: document.Text{Text: "`d` \\e"}, words: "`d` \\e", destinations: nil},
		{name: "code with a backtick", span: document.Code{Text: "a`b"}, words: "a`b", destinations: nil},
		{name: "code that opens and closes with a backtick", span: document.Code{Text: "`x`"}, words: "`x`", destinations: nil},
		{name: "code between spaces", span: document.Code{Text: " a "}, words: " a ", destinations: nil},
		{name: "a link's markup in text", span: document.Text{Text: "[a](https://evil.test)"}, words: "[a](https://evil.test)", destinations: nil},
		{name: "HTML in text", span: document.Text{Text: "<b> &copy;"}, words: "<b> &copy;", destinations: nil},
		{name: "a heading's mark opening a line", span: document.Text{Text: "# not a heading"}, words: "# not a heading", destinations: nil},
		{name: "a number opening a line", span: document.Text{Text: "1. not a list"}, words: "1. not a list", destinations: nil},
		{name: "a quote's mark opening a line", span: document.Text{Text: "> not a quote"}, words: "> not a quote", destinations: nil},
		{name: "a list's mark opening a line", span: document.Text{Text: "- not a list"}, words: "- not a list", destinations: nil},
		{name: "a heading's mark after a line break", span: document.Text{Text: "a\n# b"}, words: "a\n# b", destinations: nil},
		{name: "spaces opening a line", span: document.Text{Text: "    not code"}, words: "not code", destinations: nil},
		{name: "a gap keeps its brackets", span: document.Gap{Text: "[a *gap*]"}, words: "[a *gap*]", destinations: nil},
		{
			name: "an address with a parenthesis", span: document.Link{Target: document.Address{URL: "https://a.test/b(c)"}, Spans: []document.Span{document.Text{Text: "x"}}},
			words: "x", destinations: []string{"https://a.test/b(c)"},
		},
		{
			name: "an address with a space", span: document.Link{Target: document.Address{URL: "https://a.test/b c"}, Spans: []document.Span{document.Text{Text: "x"}}},
			words: "x", destinations: []string{"https://a.test/b c"},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			tree := parsedMarkdown(markdownOf(test, document.Paragraph{Spans: []document.Span{testCase.span}}))
			paragraph := tree.root.LastChild()
			reading := tree.read(paragraph)
			if got := reading.builder.String(); paragraph.Kind() != ast.KindParagraph || got != testCase.words || !slices.Equal(reading.destinations, testCase.destinations) {
				test.Errorf("%+v reads as a %v of %q leading to %q, want a paragraph of %q leading to %q", testCase.span, paragraph.Kind(), got,
					reading.destinations, testCase.words, testCase.destinations)
			}
		})
	}
}

// A title reads as the text it is too: a mark that ends a heading is no mark, and none of its text is markup.
func TestATitleNeverReadsAsMarkup(test *testing.T) {
	titles := []string{"Learn C #", "# not a heading", "a *b* _c_"}
	for _, title := range titles {
		test.Run(title, func(test *testing.T) {
			tree := parsedMarkdown(markdownOf(test, document.Section{Title: []document.Span{document.Text{Text: title}}, Blocks: nil}))
			heading := tree.root.LastChild()
			if got := tree.plainText(heading); heading.Kind() != ast.KindHeading || got != title {
				test.Errorf("a title %q reads as a %v of %q, want a heading of it", title, heading.Kind(), got)
			}
		})
	}
}

// A list item reads as the text it is too: a fact's value never opens a list or a quote inside its item.
func TestAListItemNeverOpensABlock(test *testing.T) {
	table := document.Table{Rows: []document.Row{
		{Cells: []document.Cell{{Spans: []document.Span{document.Text{Text: "- a"}}}}},
		{Cells: []document.Cell{{Spans: []document.Span{document.Text{Text: "1. b"}}}}},
	}}
	tree := parsedMarkdown(markdownOf(test, table))
	items := []string{}
	for item := tree.root.LastChild().FirstChild(); item != nil; item = item.NextSibling() {
		items = append(items, tree.plainText(item))
	}
	if list := tree.root.LastChild(); list.Kind() != ast.KindList || !slices.Equal(items, []string{"- a", "1. b"}) {
		test.Errorf("two values of %q and %q read as a %v of the items %q, want a list of them", "- a", "1. b", list.Kind(), items)
	}
}

// A picture's alt text and its caption read as the text they are: a bracket never closes the alt text, nor a quote the
// caption, and a reference to a character in either stays as written.
func TestAPicturesWordsNeverReadAsMarkup(test *testing.T) {
	post := document.Page{Kind: document.PagePost, Slug: "reading-slowly", Tab: ""}
	const alt, caption = "a ]*page* &amp;", `a "slow" \ page &copy;`
	figure := document.Figure{Picture: document.File{Page: post, Name: "margin.png"}, Alt: alt, Caption: caption, Width: 16, Height: 8}
	tree := parsedMarkdown(markdownOf(test, figure))
	image, isImage := tree.root.LastChild().FirstChild().(*ast.Image)
	if !isImage {
		test.Fatalf("a picture reads as a %v, want an image", tree.root.LastChild().FirstChild().Kind())
	}
	if got := tree.plainText(image); got != alt {
		test.Errorf("the picture's alt text reads as %q, want %q", got, alt)
	}
	if got := content.Resolved(image.Title); got != caption {
		test.Errorf("the picture's caption reads as %q, want %q", got, caption)
	}
}

// quotedParagraphs are the words of each paragraph of each quote a document holds.
func quotedParagraphs(tree markdownTree) []string {
	quoted := []string{}
	for block := tree.root.FirstChild(); block != nil; block = block.NextSibling() {
		if block.Kind() != ast.KindBlockquote {
			continue
		}
		for paragraph := block.FirstChild(); paragraph != nil; paragraph = paragraph.NextSibling() {
			quoted = append(quoted, tree.plainText(paragraph))
		}
	}
	return quoted
}

// A document's lead reads as one quote of the text it is, every paragraph of it inside, never opening a block
// inside the quote; a document with no lead has no quote.
func TestALeadReadsAsAQuoteOfItsText(test *testing.T) {
	cases := []struct {
		name       string
		lead       []document.Span
		paragraphs []string
	}{
		{name: "no lead", lead: nil, paragraphs: nil},
		{name: "a lead", lead: []document.Span{document.Text{Text: "Tidies files."}}, paragraphs: []string{"Tidies files."}},
		{name: "a lead opening with a heading's mark", lead: []document.Span{document.Text{Text: "# not a heading"}}, paragraphs: []string{"# not a heading"}},
		{name: "a lead of two paragraphs", lead: []document.Span{document.Text{Text: "first\n\nsecond"}}, paragraphs: []string{"first", "second"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			head := fixtures.HeadOf(document.Page{Kind: document.PageNone, Slug: "", Tab: ""}, []document.Span{document.Text{Text: "tool"}})
			head.Lead = testCase.lead
			composed := document.Document{Head: head, Blocks: nil}
			tree := parsedMarkdown(Markdown(composed, fixtures.Site(fixtures.LoadedContent(test)), ownWords(test)))
			if quoted := quotedParagraphs(tree); !slices.Equal(quoted, testCase.paragraphs) {
				test.Errorf("a lead %+v reads as the quoted paragraphs %q, want %q", testCase.lead, quoted, testCase.paragraphs)
			}
		})
	}
}
