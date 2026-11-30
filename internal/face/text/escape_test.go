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

// words is the text of the whole tree as a renderer would write it, a line to each block holding text: a mark escaped
// by a backslash the mark alone, a reference to a character the character, a line break a line feed.
func (tree markdownTree) words() string {
	reading := &wordsReading{source: tree.source, builder: strings.Builder{}}
	_ = ast.Walk(tree.root, reading.visit)
	return reading.builder.String()
}

// wordsReading gathers the text of a walk through a tree.
type wordsReading struct {
	source  []byte
	builder strings.Builder
}

func (reading *wordsReading) visit(node ast.Node, entering bool) (ast.WalkStatus, error) {
	if written, isText := node.(*ast.Text); isText && entering {
		reading.builder.WriteString(content.Resolved(written.Segment.Value(reading.source)))
		if written.SoftLineBreak() || written.HardLineBreak() {
			reading.builder.WriteString(lineBreak)
		}
	}
	if first := node.FirstChild(); !entering && first != nil && first.Type() == ast.TypeInline && node.Type() == ast.TypeBlock {
		reading.builder.WriteString(lineBreak)
	}
	return ast.WalkContinue, nil
}

// lineBreak ends a line of words.
const lineBreak = "\n"

// kindsOfBlocks are the kinds of the blocks a document opens with, one after another.
func kindsOfBlocks(tree markdownTree) []ast.NodeKind {
	kinds := []ast.NodeKind{}
	for block := tree.root.FirstChild(); block != nil; block = block.NextSibling() {
		kinds = append(kinds, block.Kind())
	}
	return kinds
}

// markdownOf is the markdown a document with the blocks is written as.
func markdownOf(test *testing.T, blocks ...document.Block) string {
	test.Helper()
	composed := document.Document{Head: fixtures.HeadOf(document.Page{Kind: document.PageNone, Slug: "", Tab: ""}, nil), Blocks: blocks}
	return Markdown(composed, fixtures.Site(fixtures.LoadedContent(test)), ownWords(test))
}

// Text reads as the text it is, never as markup: not as emphasis, a link, HTML or a block opening a line. A gap
// keeps its brackets and code every backtick and space it holds.
func TestTextNeverReadsAsMarkup(test *testing.T) {
	cases := []struct {
		name  string
		span  document.Span
		words string
	}{
		{name: "emphasis marks in text", span: document.Text{Text: "a *b* _c_"}, words: "a *b* _c_"},
		{name: "a backtick and a backslash in text", span: document.Text{Text: "`d` \\e"}, words: "`d` \\e"},
		{name: "code with a backtick", span: document.Code{Text: "a`b"}, words: "a`b"},
		{name: "code that opens and closes with a backtick", span: document.Code{Text: "`x`"}, words: "`x`"},
		{name: "code between spaces", span: document.Code{Text: " a "}, words: " a "},
		{name: "a link's markup in text", span: document.Text{Text: "[a](https://evil.test)"}, words: "[a](https://evil.test)"},
		{name: "HTML in text", span: document.Text{Text: "<b> &copy;"}, words: "<b> &copy;"},
		{name: "a heading's mark opening a line", span: document.Text{Text: "# not a heading"}, words: "# not a heading"},
		{name: "a number opening a line", span: document.Text{Text: "1. not a list"}, words: "1. not a list"},
		{name: "a quote's mark opening a line", span: document.Text{Text: "> not a quote"}, words: "> not a quote"},
		{name: "a list's mark opening a line", span: document.Text{Text: "- not a list"}, words: "- not a list"},
		{name: "a heading's mark after a line break", span: document.Text{Text: "a\n# b"}, words: "a\n# b"},
		{name: "spaces opening a line", span: document.Text{Text: "    not code"}, words: "not code"},
		{name: "a gap keeps its brackets", span: document.Gap{Text: "[a *gap*]"}, words: "[a *gap*]"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			tree := parsedMarkdown(markdownOf(test, document.Paragraph{Spans: []document.Span{testCase.span}}))
			if got, want := tree.words(), testCase.words+lineBreak; !strings.HasSuffix(got, want) {
				test.Errorf("%+v reads as %q, want it to end with %q", testCase.span, got, want)
			}
		})
	}
}

// A link's address keeps its spaces and brackets: it leads where it was written to.
func TestAnAddressKeepsItsSpacesAndBrackets(test *testing.T) {
	for _, address := range []string{"https://a.test/b(c)", "https://a.test/b c"} {
		test.Run(address, func(test *testing.T) {
			link := document.Link{Target: document.Address{URL: address}, Spans: []document.Span{document.Text{Text: "x"}}}
			tree := parsedMarkdown(markdownOf(test, document.Paragraph{Spans: []document.Span{link}}))
			parsed, isLink := tree.root.LastChild().FirstChild().(*ast.Link)
			if !isLink || content.ResolvedAddress(parsed.Destination) != address {
				test.Errorf("a link to %q reads as %v, want a link to it", address, tree.root.LastChild().FirstChild().Kind())
			}
		})
	}
}

// A title reads as the text it is too: a mark that ends a heading is no mark, and none of its text is markup.
func TestATitleNeverReadsAsMarkup(test *testing.T) {
	for _, title := range []string{"Learn C #", "# not a heading", "a *b* _c_"} {
		test.Run(title, func(test *testing.T) {
			tree := parsedMarkdown(markdownOf(test, document.Section{Title: []document.Span{document.Text{Text: title}}, Blocks: nil}))
			if got, want := tree.words(), title+lineBreak; !strings.HasSuffix(got, want) || tree.root.LastChild().Kind() != ast.KindHeading {
				test.Errorf("a title %q reads as %q ending in a %v, want a heading of it", title, got, tree.root.LastChild().Kind())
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
	if got, want := tree.words(), "- a\n1. b\n"; !strings.HasSuffix(got, want) || tree.root.LastChild().Kind() != ast.KindList {
		test.Errorf("two values of %q and %q read as %q ending in a %v, want a list of them", "- a", "1. b", got, tree.root.LastChild().Kind())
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
	if got, want := tree.words(), alt+lineBreak; !strings.HasSuffix(got, want) || content.Resolved(image.Title) != caption {
		test.Errorf("the picture reads as %q titled %q, want %q titled %q", got, content.Resolved(image.Title), want, caption)
	}
}

// A document's lead reads as one quote of the text it is, every paragraph of it inside, never opening a block
// inside the quote; a document with no lead has no quote.
func TestALeadReadsAsAQuoteOfItsText(test *testing.T) {
	cases := []struct {
		name   string
		lead   []document.Span
		blocks []ast.NodeKind
		words  string
	}{
		{name: "no lead", lead: nil, blocks: []ast.NodeKind{ast.KindHeading}, words: "tool\n"},
		{name: "a lead", lead: []document.Span{document.Text{Text: "Tidies files."}}, blocks: []ast.NodeKind{ast.KindHeading, ast.KindBlockquote}, words: "tool\nTidies files.\n"},
		{
			name: "a lead opening with a heading's mark", lead: []document.Span{document.Text{Text: "# not a heading"}},
			blocks: []ast.NodeKind{ast.KindHeading, ast.KindBlockquote}, words: "tool\n# not a heading\n",
		},
		{
			name: "a lead of two paragraphs", lead: []document.Span{document.Text{Text: "first\n\nsecond"}},
			blocks: []ast.NodeKind{ast.KindHeading, ast.KindBlockquote}, words: "tool\nfirst\nsecond\n",
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			head := fixtures.HeadOf(document.Page{Kind: document.PageNone, Slug: "", Tab: ""}, []document.Span{document.Text{Text: "tool"}})
			head.Lead = testCase.lead
			tree := parsedMarkdown(Markdown(document.Document{Head: head, Blocks: nil}, fixtures.Site(fixtures.LoadedContent(test)), ownWords(test)))
			if blocks := kindsOfBlocks(tree); !slices.Equal(blocks, testCase.blocks) || tree.words() != testCase.words {
				test.Errorf("a lead %+v reads as the blocks %v of %q, want %v of %q", testCase.lead, blocks, tree.words(), testCase.blocks, testCase.words)
			}
		})
	}
}
