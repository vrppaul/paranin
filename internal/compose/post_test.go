package compose

import (
	"encoding/json"
	"os"
	"path"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/yuin/goldmark/ast"
	extensionast "github.com/yuin/goldmark/extension/ast"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
)

// The fixture's post of every kind of block, and its draft, whose file a case writes over with a post of its own,
// dated a moment of its own
const (
	fixturePostSlug  = "reading-slowly"
	samplePostSlug   = "notes-on-tools"
	samplePostFile   = "posts/notes-on-tools/post.en.md"
	sampleMoment     = "2026-11-10T09:00+01:00"
	samplePostFields = "---\nid: 2\ntitle: Notes on tools\ndescription: The tools a writer keeps.\npublished: " + sampleMoment + "\n"
)

// A drawing a case writes beside the sample post, by its name, four pixels by two
const (
	sampleDrawingName = "margin.svg"
	sampleDrawing     = `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2"/>`
)

// A post's body becomes the document's blocks kind by kind: its marks spans, its headings sections that nest by their
// level, its lists, quotes, code, tables and pauses blocks, and each citation of a footnote the note itself, numbered
// by the order of the first citations.
func TestAPostsBodyBecomesItsBlocks(test *testing.T) {
	cases := []struct {
		name string
		body string
		want []document.Block
	}{
		{
			name: "marks in a line",
			body: "Its *stressed*, **weighty** and `coded` words.",
			want: []document.Block{paragraphOf(
				document.Text{Text: "Its "}, document.Emphasis{Spans: textSpans("stressed")}, document.Text{Text: ", "},
				document.Strong{Spans: textSpans("weighty")}, document.Text{Text: " and "}, document.Code{Text: "coded"},
				document.Text{Text: " words."},
			)},
		},
		{
			name: "a term where the post defines it",
			body: "Call it a ==gateway==, or `a == b`.",
			want: []document.Block{paragraphOf(
				document.Text{Text: "Call it a "}, document.Highlight{Spans: textSpans("gateway")}, document.Text{Text: ", or "},
				document.Code{Text: "a == b"}, document.Text{Text: "."},
			)},
		},
		{
			name: "code fenced with words after its language",
			body: "```go title=\"main.go\"\nmain()\n```",
			want: []document.Block{document.CodeBlock{Language: "go", Runs: []document.CodeRun{
				{Kind: document.CodeFunction, Text: "main"}, {Kind: document.CodePunctuation, Text: "()"},
			}}},
		},
		{name: "a paragraph's lines joined", body: "Its text,\nand more.", want: []document.Block{paragraphOf(document.Text{Text: "Its text, and more."})}},
		{
			name: "links outside the site and to a mailbox",
			body: "[notes](https://notes.example.test) [mail](mailto:mira@example.test) <https://other.test> <mira@example.test>",
			want: []document.Block{paragraphOf(
				document.Link{Target: document.Address{URL: "https://notes.example.test"}, Spans: textSpans("notes")}, document.Text{Text: " "},
				document.Link{Target: document.Mail{Address: "mira@example.test"}, Spans: textSpans("mail")}, document.Text{Text: " "},
				document.Link{Target: document.Address{URL: "https://other.test"}, Spans: textSpans("https://other.test")}, document.Text{Text: " "},
				document.Link{Target: document.Mail{Address: "mira@example.test"}, Spans: textSpans("mira@example.test")},
			)},
		},
		{
			name: "links inside the site read back into the pages they lead to, and a section of one",
			body: "[home](/) [roles](/experience) [tool](/projects/tidy-tool) [list](/blog) [kept](/blog/reading-slowly#what-a-reader-keeps)",
			want: []document.Block{paragraphOf(
				document.Link{Target: document.PageOf(document.PageResume), Spans: textSpans("home")}, document.Text{Text: " "},
				document.Link{Target: document.Page{Kind: document.PageResume, Slug: "", Tab: "experience"}, Spans: textSpans("roles")}, document.Text{Text: " "},
				document.Link{Target: document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: ""}, Spans: textSpans("tool")}, document.Text{Text: " "},
				document.Link{Target: document.PageOf(document.PageBlog), Spans: textSpans("list")}, document.Text{Text: " "},
				document.Link{Target: document.Anchor{Page: document.PostPage(fixturePostSlug), Name: "what-a-reader-keeps"}, Spans: textSpans("kept")},
			)},
		},
		{
			name: "headings nest into sections by their level, each named by its words",
			body: "Before.\n\n## One\n\nIn one.\n\n### Inner\n\nIn inner.\n\n## Two\n\nIn two.",
			want: []document.Block{
				paragraphOf(document.Text{Text: "Before."}),
				document.Section{Title: textSpans("One"), Name: "one", Blocks: []document.Block{
					paragraphOf(document.Text{Text: "In one."}),
					document.Section{Title: textSpans("Inner"), Name: "inner", Blocks: []document.Block{paragraphOf(document.Text{Text: "In inner."})}},
				}},
				document.Section{Title: textSpans("Two"), Name: "two", Blocks: []document.Block{paragraphOf(document.Text{Text: "In two."})}},
			},
		},
		{
			name: "a heading of words named before takes its count after them, and one of no words a name of its own",
			body: "## Why\n\nOne.\n\n## Why\n\nTwo.\n\n## Why 2\n\nThree.\n\n## ?!\n\nFour.",
			want: []document.Block{
				document.Section{Title: textSpans("Why"), Name: "why", Blocks: []document.Block{paragraphOf(document.Text{Text: "One."})}},
				document.Section{Title: textSpans("Why"), Name: "why-2", Blocks: []document.Block{paragraphOf(document.Text{Text: "Two."})}},
				document.Section{Title: textSpans("Why 2"), Name: "why-2-2", Blocks: []document.Block{paragraphOf(document.Text{Text: "Three."})}},
				document.Section{Title: textSpans("?!"), Name: "heading", Blocks: []document.Block{paragraphOf(document.Text{Text: "Four."})}},
			},
		},
		{
			name: "a heading takes its name before the headings it holds, in reading order",
			body: "## Why\n\n### Why\n\nInside.",
			want: []document.Block{
				document.Section{Title: textSpans("Why"), Name: "why", Blocks: []document.Block{
					document.Section{Title: textSpans("Why"), Name: "why-2", Blocks: []document.Block{paragraphOf(document.Text{Text: "Inside."})}},
				}},
			},
		},
		{
			name: "a list nested in an item",
			body: "- one\n- two\n  - inner",
			want: []document.Block{document.List{Ordered: false, Start: 0, Tight: true, Items: []document.Item{
				{Blocks: []document.Block{paragraphOf(document.Text{Text: "one"})}},
				{Blocks: []document.Block{
					paragraphOf(document.Text{Text: "two"}),
					document.List{Ordered: false, Start: 0, Tight: true, Items: []document.Item{{Blocks: []document.Block{paragraphOf(document.Text{Text: "inner"})}}}},
				}},
			}}},
		},
		{
			name: "a list with a blank line between its items is loose",
			body: "- one\n\n- two",
			want: []document.Block{document.List{Ordered: false, Start: 0, Tight: false, Items: []document.Item{
				{Blocks: []document.Block{paragraphOf(document.Text{Text: "one"})}},
				{Blocks: []document.Block{paragraphOf(document.Text{Text: "two"})}},
			}}},
		},
		{
			name: "a list in order from its first number",
			body: "3. three\n4. four",
			want: []document.Block{document.List{Ordered: true, Start: 3, Tight: true, Items: []document.Item{
				{Blocks: []document.Block{paragraphOf(document.Text{Text: "three"})}},
				{Blocks: []document.Block{paragraphOf(document.Text{Text: "four"})}},
			}}},
		},
		{
			name: "a quote of two paragraphs",
			body: "> One.\n>\n> Two.",
			want: []document.Block{document.Quote{Blocks: []document.Block{paragraphOf(document.Text{Text: "One."}), paragraphOf(document.Text{Text: "Two."})}}},
		},
		{
			name: "a pause between paragraphs",
			body: "Before.\n\n***\n\nAfter.",
			want: []document.Block{paragraphOf(document.Text{Text: "Before."}), document.Pause{}, paragraphOf(document.Text{Text: "After."})},
		},
		{
			name: "a table under its header",
			body: "| Reading | Kept |\n| --- | --- |\n| Slow | **Most** |",
			want: []document.Block{document.Table{
				Header: document.Row{Cells: []document.Cell{
					{Spans: textSpans("Reading")},
					{Spans: textSpans("Kept")},
				}},
				Rows: []document.Row{{Cells: []document.Cell{
					{Spans: textSpans("Slow")},
					{Spans: []document.Span{document.Strong{Spans: textSpans("Most")}}},
				}}},
			}},
		},
		{
			name: "a note at each citation, numbered by the first citations",
			body: "One[^b] two[^a] three[^b].\n\n[^a]: Of *a*.\n[^b]: Of b.",
			want: []document.Block{paragraphOf(
				document.Text{Text: "One"}, document.Note{Number: 1, Spans: textSpans("Of b.")},
				document.Text{Text: " two"}, document.Note{Number: 2, Spans: []document.Span{document.Text{Text: "Of "}, document.Emphasis{Spans: textSpans("a")}, document.Text{Text: "."}}},
				document.Text{Text: " three"}, document.Note{Number: 1, Spans: textSpans("Of b.")}, document.Text{Text: "."},
			)},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot := withSamplePost(test, samplePostFields+"status: published\n---\n"+testCase.body+"\n")
			if got := postNamed(test, SiteOf(Prepare(snapshot), publicOnTheDay()).Own.Posts, samplePostSlug).Blocks; !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("the body %q composes to\n%#v\nwant\n%#v", testCase.body, got, testCase.want)
			}
		})
	}
}

// A quote folds at its fold: the blocks before it are the quote's, the blocks after it stay folded, and a quote with
// no fold folds nothing.
func TestAQuoteIsSplitAtItsFold(test *testing.T) {
	cases := []struct {
		name string
		body string
		want document.Quote
	}{
		{
			name: "a quote with a fold",
			body: "> Shown.\n>\n> …\n>\n> Folded.\n>\n> More.",
			want: document.Quote{
				Blocks: []document.Block{document.Paragraph{Spans: textSpans("Shown.")}},
				Folded: []document.Block{document.Paragraph{Spans: textSpans("Folded.")}, document.Paragraph{Spans: textSpans("More.")}},
				Tail:   nil,
				Fold:   "fold",
			},
		},
		{
			name: "a quote whose fold is closed",
			body: "> Shown.\n>\n> …\n>\n> Folded.\n>\n> …\n>\n> Who said it.",
			want: document.Quote{
				Blocks: []document.Block{document.Paragraph{Spans: textSpans("Shown.")}},
				Folded: []document.Block{document.Paragraph{Spans: textSpans("Folded.")}},
				Tail:   []document.Block{document.Paragraph{Spans: textSpans("Who said it.")}},
				Fold:   "fold",
			},
		},
		{
			name: "a quote with no fold",
			body: "> Shown.",
			want: document.Quote{Blocks: []document.Block{document.Paragraph{Spans: textSpans("Shown.")}}, Folded: nil, Tail: nil, Fold: ""},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot := withSamplePost(test, samplePostFields+"status: published\n---\n"+testCase.body+"\n")
			got := postNamed(test, SiteOf(Prepare(snapshot), publicOnTheDay()).Own.Posts, samplePostSlug).Blocks
			if want := []document.Block{testCase.want}; !reflect.DeepEqual(got, want) {
				test.Errorf("the body %q composes to\n%#v\nwant\n%#v", testCase.body, got, want)
			}
		})
	}
}

// Two quotes that fold in one post name their folds apart, so a face that opens a fold knows which it opens.
func TestTwoFoldsOfAPostHaveTwoNames(test *testing.T) {
	body := "> One.\n>\n> …\n>\n> More.\n\n> Two.\n>\n> …\n>\n> More."
	snapshot := withSamplePost(test, samplePostFields+"status: published\n---\n"+body+"\n")
	blocks := postNamed(test, SiteOf(Prepare(snapshot), publicOnTheDay()).Own.Posts, samplePostSlug).Blocks
	first, second := as[document.Quote](test, blocks[0]), as[document.Quote](test, blocks[1])
	if first.Fold == "" || first.Fold == second.Fold {
		test.Errorf("the folds of the body %q are named %q and %q, want two names, apart", body, first.Fold, second.Fold)
	}
}

// A picture standing alone in a post's body is a figure, wherever it stands: at its file beside the post, its alt text
// and its caption read as a reader reads them, its size its file's.
func TestAPictureStandingAloneIsAFigure(test *testing.T) {
	file := fixtureFile(samplePostSlug, sampleDrawingName)
	cases := []struct {
		name string
		body string
		want []document.Block
	}{
		{
			name: "a picture under its caption", body: `![A page, read](margin.svg "The margin")`,
			want: []document.Block{document.Figure{Picture: file, Alt: "A page, read", Caption: "The margin", Width: 4, Height: 2}},
		},
		{
			name: "a picture with no caption, its alt text's lines joined", body: "![A page\nread twice](margin.svg)",
			want: []document.Block{document.Figure{Picture: file, Alt: "A page read twice", Caption: "", Width: 4, Height: 2}},
		},
		{
			name: "a picture in a list's item, after its words", body: "- One:\n\n  ![A page](margin.svg)",
			want: []document.Block{document.List{Ordered: false, Start: 0, Tight: false, Items: []document.Item{
				{Blocks: []document.Block{
					paragraphOf(document.Text{Text: "One:"}), document.Figure{Picture: file, Alt: "A page", Caption: "", Width: 4, Height: 2},
				}},
			}}},
		},
		{
			name: "a picture in a quote", body: "> ![A page](margin.svg)",
			want: []document.Block{document.Quote{Blocks: []document.Block{document.Figure{Picture: file, Alt: "A page", Caption: "", Width: 4, Height: 2}}}},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot := withSamplePost(test, samplePostFields+"status: published\n---\n"+testCase.body+"\n",
				samplePicture{name: sampleDrawingName, text: sampleDrawing})
			if got := postNamed(test, SiteOf(Prepare(snapshot), publicOnTheDay()).Own.Posts, samplePostSlug).Blocks; !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("the body %q composes to\n%#v\nwant\n%#v", testCase.body, got, testCase.want)
			}
		})
	}
}

// A widget's block is a widget of the document: the component it names, its alt text and its caption, its props as
// JSON, and the post's page at its anchor, the widget's name, counted where an earlier widget of the post took it,
// which no heading's anchor, all small letters, takes.
func TestAWidgetsBlockIsAWidgetNamedForALink(test *testing.T) {
	page := document.PostPage(samplePostSlug)
	cases := []struct {
		name string
		body string
		want []document.Block
	}{
		{
			name: "a widget under its caption, its props beside it", body: "```widget PageCache\nalt: A page read twice.\ncaption: The cache\npages: 4\n```",
			want: []document.Block{document.Widget{
				Name: "PageCache", Alt: "A page read twice.", Caption: "The cache", Props: json.RawMessage(`{"pages":4}`),
				Live: document.Anchor{Page: page, Name: "PageCache"},
			}},
		},
		{
			name: "a widget with no caption and no props", body: "```widget PageCache\nalt: A page read twice.\n```",
			want: []document.Block{document.Widget{
				Name: "PageCache", Alt: "A page read twice.", Caption: "", Props: json.RawMessage(`{}`), Live: document.Anchor{Page: page, Name: "PageCache"},
			}},
		},
		{
			name: "a widget twice, counted", body: "```widget PageCache\nalt: Once.\n```\n\n```widget PageCache\nalt: Twice.\n```",
			want: []document.Block{
				document.Widget{Name: "PageCache", Alt: "Once.", Caption: "", Props: json.RawMessage(`{}`), Live: document.Anchor{Page: page, Name: "PageCache"}},
				document.Widget{Name: "PageCache", Alt: "Twice.", Caption: "", Props: json.RawMessage(`{}`), Live: document.Anchor{Page: page, Name: "PageCache-2"}},
			},
		},
		{
			name: "a widget beside a heading of its words", body: "## Page cache\n\n```widget PageCache\nalt: A page read twice.\n```",
			want: []document.Block{document.Section{Title: textSpans("Page cache"), Name: "page-cache", Blocks: []document.Block{
				document.Widget{
					Name: "PageCache", Alt: "A page read twice.", Caption: "", Props: json.RawMessage(`{}`), Live: document.Anchor{Page: page, Name: "PageCache"},
				},
			}}},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot := withSamplePost(test, samplePostFields+"status: published\n---\n"+testCase.body+"\n")
			if got := postNamed(test, SiteOf(Prepare(snapshot), publicOnTheDay()).Own.Posts, samplePostSlug).Blocks; !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("the body %q composes to\n%#v\nwant\n%#v", testCase.body, got, testCase.want)
			}
		})
	}
}

// A diagram's block is a diagram of the document: its alt text, its caption, its participants and messages as the load
// read them, and the post's page at its anchor, its caption's slug or the word for a diagram where it has none, counted
// where an earlier heading or diagram took it.
func TestADiagramsBlockIsADiagramNamedForALink(test *testing.T) {
	page := document.PostPage(samplePostSlug)
	const (
		captioned   = "```mermaid\nsequenceDiagram\naccTitle: Asking\naccDescr: The agent asks.\n%% ours\nparticipant Agent\n%% new\nAgent->>Gateway: may it?\n```"
		uncaptioned = "```mermaid\nsequenceDiagram\naccDescr: The gateway answers.\nGateway->>Agent: yes\n```"
	)
	asking := document.Diagram{
		Alt: "The agent asks.", Caption: "Asking",
		Drawing: document.Drawing{
			Participants: []document.Participant{{ID: "Agent", Name: "Agent", Ours: true}, {ID: "Gateway", Name: "Gateway", Ours: false}},
			Boxes:        []document.Box{},
			Messages:     []document.Message{{From: "Agent", To: "Gateway", Label: "may it?", New: true, Refused: false}},
		},
		Live: document.Anchor{Page: page, Name: "asking"},
	}
	answering := document.Diagram{
		Alt: "The gateway answers.", Caption: "",
		Drawing: document.Drawing{
			Participants: []document.Participant{{ID: "Gateway", Name: "Gateway", Ours: false}, {ID: "Agent", Name: "Agent", Ours: false}},
			Boxes:        []document.Box{},
			Messages:     []document.Message{{From: "Gateway", To: "Agent", Label: "yes", New: false, Refused: false}},
		},
		Live: document.Anchor{Page: page, Name: "diagram"},
	}
	answeringAgain := answering
	answeringAgain.Live = document.Anchor{Page: page, Name: "diagram-2"}
	askingUnderItsHeading := asking
	askingUnderItsHeading.Live = document.Anchor{Page: page, Name: "asking-2"}
	cases := []struct {
		name string
		body string
		want []document.Block
	}{
		{name: "a diagram named by its caption", body: captioned, want: []document.Block{asking}},
		{name: "a diagram of no caption", body: uncaptioned, want: []document.Block{answering}},
		{name: "two diagrams of no caption, counted", body: uncaptioned + "\n\n" + uncaptioned, want: []document.Block{answering, answeringAgain}},
		{
			name: "a caption a heading took already, counted", body: "## Asking\n\n" + captioned,
			want: []document.Block{document.Section{Title: textSpans("Asking"), Name: "asking", Blocks: []document.Block{askingUnderItsHeading}}},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot := withSamplePost(test, samplePostFields+"status: published\n---\n"+testCase.body+"\n")
			if got := postNamed(test, SiteOf(Prepare(snapshot), publicOnTheDay()).Own.Posts, samplePostSlug).Blocks; !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("the body %q composes to\n%#v\nwant\n%#v", testCase.body, got, testCase.want)
			}
		})
	}
}

// The site serves the pictures of the posts it serves, each at its file beside its post: a draft's never, nor a post's
// that comes later than its reader until it is out.
func TestThePicturesServedAreThePostsServed(test *testing.T) {
	fixtureMargin, sampleMargin := fixtureFile(fixturePostSlug, "margin.png"), fixtureFile(samplePostSlug, sampleDrawingName)
	cases := []struct {
		name   string
		status content.Status
		at     time.Time
		want   []document.File
	}{
		{name: "a published post's", status: content.StatusPublished, at: fixturesite.Day(), want: []document.File{fixtureMargin, sampleMargin}},
		{name: "a draft's", status: content.StatusDraft, at: fixturesite.Day(), want: []document.File{fixtureMargin}},
		{name: "a published post's, read before both come out", status: content.StatusPublished, at: fixtures.MomentOf(test, sampleMoment).Add(-time.Minute), want: []document.File{}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot := withSamplePost(test, samplePostFields+"status: "+string(testCase.status)+"\n---\n![A page](margin.svg)\n",
				samplePicture{name: sampleDrawingName, text: sampleDrawing})
			site := SiteOf(Prepare(snapshot), Audience{At: testCase.at, Drafts: false})
			served := []document.File{}
			for _, shown := range site.Own.Pictures {
				served = append(served, shown.File)
			}
			if !sameMembers(served, testCase.want) {
				test.Errorf("the pictures served = %+v, want %+v", served, testCase.want)
			}
		})
	}
}

// fixtureFile is the file of a name beside the post of a slug.
func fixtureFile(slug, name string) document.File {
	return document.File{Page: document.Page{Kind: document.PagePost, Slug: slug, Tab: ""}, Name: name}
}

// A post's code is split into runs of the kinds of word a reader of code tells apart, by the language its author
// names in any case, each run the longest of its kind, so a face colours each kind; code in a language compose lexes
// none of, or in none, stays one plain run, its text whole.
func TestCodeIsSplitIntoItsKindsOfWord(test *testing.T) {
	cases := []struct {
		name string
		body string
		want document.CodeBlock
	}{
		{
			name: "a Go function",
			body: "```go\nfunc twice(page string) int {\n\treturn len(page) * 2 // twice\n}\n```",
			want: document.CodeBlock{Language: "go", Runs: []document.CodeRun{
				{Kind: document.CodeKeyword, Text: "func"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeFunction, Text: "twice"},
				{Kind: document.CodePunctuation, Text: "("},
				{Kind: document.CodePlain, Text: "page "},
				{Kind: document.CodeType, Text: "string"},
				{Kind: document.CodePunctuation, Text: ")"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeType, Text: "int"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodePunctuation, Text: "{"},
				{Kind: document.CodePlain, Text: "\n\t"},
				{Kind: document.CodeKeyword, Text: "return"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeBuiltin, Text: "len"},
				{Kind: document.CodePunctuation, Text: "("},
				{Kind: document.CodePlain, Text: "page"},
				{Kind: document.CodePunctuation, Text: ")"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeOperator, Text: "*"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeNumber, Text: "2"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeComment, Text: "// twice"},
				{Kind: document.CodePlain, Text: "\n"},
				{Kind: document.CodePunctuation, Text: "}"},
			}},
		},
		{
			name: "a Go call of a string and a constant",
			body: "```go\nfmt.Println(\"twice\", true)\n```",
			want: document.CodeBlock{Language: "go", Runs: []document.CodeRun{
				{Kind: document.CodePlain, Text: "fmt"},
				{Kind: document.CodePunctuation, Text: "."},
				{Kind: document.CodeFunction, Text: "Println"},
				{Kind: document.CodePunctuation, Text: "("},
				{Kind: document.CodeString, Text: `"twice"`},
				{Kind: document.CodePunctuation, Text: ","},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeNumber, Text: "true"},
				{Kind: document.CodePunctuation, Text: ")"},
			}},
		},
		{
			name: "a shell's line",
			body: "```sh\nPAGER=less man \"$HOME/notes\"\n```",
			want: document.CodeBlock{Language: "sh", Runs: []document.CodeRun{
				{Kind: document.CodeVariable, Text: "PAGER"},
				{Kind: document.CodeOperator, Text: "="},
				{Kind: document.CodePlain, Text: "less man "},
				{Kind: document.CodeString, Text: `"`},
				{Kind: document.CodeVariable, Text: "$HOME"},
				{Kind: document.CodeString, Text: `/notes"`},
			}},
		},
		{
			name: "YAML",
			body: "```yaml\ntitle: Slowly\ncount: 2 # read twice\nread: 2026-11-10\n```",
			want: document.CodeBlock{Language: "yaml", Runs: []document.CodeRun{
				{Kind: document.CodeFunction, Text: "title"},
				{Kind: document.CodePunctuation, Text: ":"},
				{Kind: document.CodePlain, Text: " Slowly\n"},
				{Kind: document.CodeFunction, Text: "count"},
				{Kind: document.CodePunctuation, Text: ":"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeNumber, Text: "2"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeComment, Text: "# read twice"},
				{Kind: document.CodePlain, Text: "\n"},
				{Kind: document.CodeFunction, Text: "read"},
				{Kind: document.CodePunctuation, Text: ":"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeString, Text: "2026-11-10"},
			}},
		},
		{
			name: "a Python class, its operators written as words plain",
			body: "```python\nclass Page:\n    read = 2 in pages and None\n```",
			want: document.CodeBlock{Language: "python", Runs: []document.CodeRun{
				{Kind: document.CodeKeyword, Text: "class"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeType, Text: "Page"},
				{Kind: document.CodePunctuation, Text: ":"},
				{Kind: document.CodePlain, Text: "\n    read "},
				{Kind: document.CodeOperator, Text: "="},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeNumber, Text: "2"},
				{Kind: document.CodePlain, Text: " in pages and "},
				{Kind: document.CodeNumber, Text: "None"},
			}},
		},
		{
			name: "an HTTP request with a JSON body, its head as HTTP's, its body as JSON",
			body: "```http\nPOST /pay HTTP/1.1\nContent-Type: application/json\n\n{\"amount\": 1}\n```",
			want: document.CodeBlock{Language: "http", Runs: []document.CodeRun{
				{Kind: document.CodeKeyword, Text: "POST"},
				{Kind: document.CodePlain, Text: " /pay "},
				{Kind: document.CodeKeyword, Text: "HTTP/1.1"},
				{Kind: document.CodePlain, Text: "\n"},
				{Kind: document.CodeFunction, Text: "Content-Type"},
				{Kind: document.CodePunctuation, Text: ":"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeString, Text: "application/json"},
				{Kind: document.CodePlain, Text: "\n\n"},
				{Kind: document.CodePunctuation, Text: "{"},
				{Kind: document.CodeFunction, Text: `"amount"`},
				{Kind: document.CodePunctuation, Text: ":"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeNumber, Text: "1"},
				{Kind: document.CodePunctuation, Text: "}"},
			}},
		},
		{
			name: "an HTTP response with a body of a type no language is held for, its body plain",
			body: "```http\nHTTP/1.1 402 Payment Required\nContent-Type: application/x-unknown\n\n{\"amount\": 1}\n```",
			want: document.CodeBlock{Language: "http", Runs: []document.CodeRun{
				{Kind: document.CodeKeyword, Text: "HTTP/1.1"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeNumber, Text: "402"},
				{Kind: document.CodePlain, Text: " Payment Required\n"},
				{Kind: document.CodeFunction, Text: "Content-Type"},
				{Kind: document.CodePunctuation, Text: ":"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeString, Text: "application/x-unknown"},
				{Kind: document.CodePlain, Text: "\n\n{\"amount\": 1}"},
			}},
		},
		{
			name: "a log, its time a number, its arrow and tree punctuation, what follows an arrow a string",
			body: "```log\n12:04 agent asks\n├─ gateway → may it?\n└─ at 12:05\n```",
			want: document.CodeBlock{Language: "log", Runs: []document.CodeRun{
				{Kind: document.CodeNumber, Text: "12:04"},
				{Kind: document.CodePlain, Text: " agent asks\n"},
				{Kind: document.CodePunctuation, Text: "├─"},
				{Kind: document.CodePlain, Text: " gateway "},
				{Kind: document.CodePunctuation, Text: "→"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeString, Text: "may it?"},
				{Kind: document.CodePlain, Text: "\n"},
				{Kind: document.CodePunctuation, Text: "└─"},
				{Kind: document.CodePlain, Text: " at 12:05"},
			}},
		},
		{
			name: "a session, the human's words a keyword, a status line a comment, a tool call's name a function and its argument a string, a result a comment",
			body: "```session\n❯ make a detailed analysis\n✻ Thinking…\n\n⏺ Fetch(https://data.example.com/markets?from=2006)\n  ⎿ 403 Forbidden: subscribe\n\n⏺ The data is paid: $12. Human, pay.\n```",
			want: document.CodeBlock{Language: "session", Runs: []document.CodeRun{
				{Kind: document.CodePunctuation, Text: "❯"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeKeyword, Text: "make a detailed analysis"},
				{Kind: document.CodePlain, Text: "\n"},
				{Kind: document.CodeComment, Text: "✻ Thinking…"},
				{Kind: document.CodePlain, Text: "\n\n"},
				{Kind: document.CodePunctuation, Text: "⏺"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeFunction, Text: "Fetch"},
				{Kind: document.CodePunctuation, Text: "("},
				{Kind: document.CodeString, Text: "https://data.example.com/markets?from=2006"},
				{Kind: document.CodePunctuation, Text: ")"},
				{Kind: document.CodePlain, Text: "\n  "},
				{Kind: document.CodePunctuation, Text: "⎿"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeComment, Text: "403 Forbidden: subscribe"},
				{Kind: document.CodePlain, Text: "\n\n"},
				{Kind: document.CodePunctuation, Text: "⏺"},
				{Kind: document.CodePlain, Text: " The data is paid: $12. Human, pay."},
			}},
		},
		{
			name: "a Rust constant",
			body: "```Rust\nconst MAX: u32 = 2;\n```",
			want: document.CodeBlock{Language: "Rust", Runs: []document.CodeRun{
				{Kind: document.CodeKeyword, Text: "const"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeNumber, Text: "MAX"},
				{Kind: document.CodePlain, Text: ": "},
				{Kind: document.CodeType, Text: "u32"},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeOperator, Text: "="},
				{Kind: document.CodePlain, Text: " "},
				{Kind: document.CodeNumber, Text: "2"},
				{Kind: document.CodePunctuation, Text: ";"},
			}},
		},
		{
			name: "a diff",
			body: "```diff\ndiff --git a/x b/x\n@@ -1 +1 @@\n-old\n+new\n same\n```",
			want: document.CodeBlock{Language: "diff", Runs: []document.CodeRun{
				{Kind: document.CodeComment, Text: "diff --git a/x b/x\n@@ -1 +1 @@\n"},
				{Kind: document.CodeDeleted, Text: "-old\n"},
				{Kind: document.CodeInserted, Text: "+new\n"},
				{Kind: document.CodePlain, Text: " same"},
			}},
		},
		{
			name: "a language the highlighter does not know",
			body: "```klingon\nqaStaH nuq \"'e'\"\n```",
			want: document.CodeBlock{Language: "klingon", Runs: []document.CodeRun{{Kind: document.CodePlain, Text: `qaStaH nuq "'e'"`}}},
		},
		{
			name: "a language the highlighter knows and compose lexes none of",
			body: "```ruby\nPAGES = 2\n```",
			want: document.CodeBlock{Language: "ruby", Runs: []document.CodeRun{{Kind: document.CodePlain, Text: "PAGES = 2"}}},
		},
		{
			name: "code indented, in no language",
			body: "    ls -la\n    ls",
			want: document.CodeBlock{Language: "", Runs: []document.CodeRun{{Kind: document.CodePlain, Text: "ls -la\nls"}}},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot := withSamplePost(test, samplePostFields+"status: published\n---\n"+testCase.body+"\n")
			want := []document.Block{testCase.want}
			if got := postNamed(test, SiteOf(Prepare(snapshot), publicOnTheDay()).Own.Posts, samplePostSlug).Blocks; !reflect.DeepEqual(got, want) {
				test.Errorf("the body %q composes to\n%#v\nwant\n%#v", testCase.body, got, want)
			}
		})
	}
}

// In every language compose lexes, a post's code is read into more than one kind of word and its runs join to its
// text whole, a letter past ASCII among it, no line end added or changed, since a reader copies the text and the text
// faces write it; and a case stands for every language lexedLanguages names, so a language added is held too.
func TestCodeRunsJoinToTheCodesTextWhole(test *testing.T) {
	cases := []struct {
		language string
		code     string
	}{
		{language: "go", code: `x := "é"`},
		{language: "sh", code: `echo "$HOME" é`},
		{language: "bash", code: `echo "$HOME" é`},
		{language: "shell", code: `echo "$HOME" é`},
		{language: "console", code: "$ echo \"$HOME\"\n/home/é"},
		{language: "shell-session", code: "$ echo \"$HOME\"\n/home/é"},
		{language: "yaml", code: "title: é # read"},
		{language: "yml", code: "title: é # read"},
		{language: "json", code: `{"title": "é"}`},
		{language: "toml", code: `title = "é"`},
		{language: "python", code: `def read(): return "é"`},
		{language: "py", code: `def read(): return "é"`},
		{language: "rust", code: `fn main() { let title = "é"; }`},
		{language: "rs", code: `fn main() { let title = "é"; }`},
		{language: "typescript", code: `const title: string = "é"`},
		{language: "ts", code: `const title: string = "é"`},
		{language: "javascript", code: `const title = "é"`},
		{language: "js", code: `const title = "é"`},
		{language: "sql", code: "SELECT 'é' FROM pages"},
		{language: "dockerfile", code: "FROM golang:1.26 # é"},
		{language: "makefile", code: "all:\n\tgo build é"},
		{language: "make", code: "all:\n\tgo build é"},
		{language: "html", code: `<p class="title">é</p>`},
		{language: "css", code: "p { color: red } /* é */"},
		{language: "c", code: `int main(void) { return 0; } // é`},
		{language: "diff", code: "-é\n+é"},
		{language: "patch", code: "-é\n+é"},
		{language: "http", code: "GET /é HTTP/1.1\nHost: é\n\né"},
		{language: "log", code: "12:04 é\n├─ é → é"},
		{language: "session", code: "❯ é $5\n\n⏺ Fetch(é)\n  ⎿ é\n\n⏺ é"},
		{language: "svelte", code: `<script>let title = "é"</script>`},
	}
	languages := []string{}
	for _, testCase := range cases {
		languages = append(languages, testCase.language)
		test.Run(testCase.language, func(test *testing.T) {
			snapshot := withSamplePost(test, samplePostFields+"status: published\n---\n```"+testCase.language+"\n"+testCase.code+"\n```\n")
			code := codeOf(test, postNamed(test, SiteOf(Prepare(snapshot), publicOnTheDay()).Own.Posts, samplePostSlug))
			if got := code.Text(); got != testCase.code || len(kindsOfRuns(code.Runs)) < 2 {
				test.Errorf("the code %q in %s = runs %+v, joined %q; want them joined to the code, of more than one kind",
					testCase.code, testCase.language, code.Runs, got)
			}
		})
	}
	if lexed := lexedNames(); !sameMembers(languages, lexed) {
		test.Errorf("the languages a case holds = %q, want every language compose lexes, %q", languages, lexed)
	}
}

// lexedNames are the names of every language compose lexes, as an author writes one.
func lexedNames() []string {
	names := []string{}
	for _, lexed := range lexedLanguages() {
		names = append(names, lexed.names...)
	}
	return names
}

// codeOf is the one block of a post whose body is a block of code.
func codeOf(test *testing.T, post document.Document) document.CodeBlock {
	test.Helper()
	code, isCode := post.Blocks[0].(document.CodeBlock)
	if len(post.Blocks) != 1 || !isCode {
		test.Fatalf("the post's blocks = %+v, want one block of code", post.Blocks)
	}
	return code
}

// kindsOfRuns are the kinds runs of code hold, each once.
func kindsOfRuns(runs []document.CodeRun) map[document.CodeKind]bool {
	kinds := map[document.CodeKind]bool{}
	for _, run := range runs {
		kinds[run.Kind] = true
	}
	return kinds
}

// Every word a post writes reaches its document as a phrase of its own, wherever it stands: a face that shows every
// phrase shows the whole post.
func TestEveryWordOfAPostReachesItsDocument(test *testing.T) {
	phrases := document.Phrases(postNamed(test, SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Own.Posts, fixturePostSlug))
	cases := []struct {
		name string
		want string
	}{
		{name: "the title", want: "Reading slowly"},
		{name: "a tag", want: "terminals"},
		{name: "a heading", want: "What a reader keeps"},
		{name: "a table's header", want: "Reading"},
		{name: "strong words in a cell", want: "Most"},
		{name: "a picture's caption", want: "The margin, where a slow reader writes back."},
		{name: "a widget's alt text", want: "Two readers of one page, the slow one keeping three notes where the fast one keeps none."},
		{name: "a widget's caption", want: "Slow the pace, and the margin fills."},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if !slices.Contains(phrases, testCase.want) {
				test.Errorf("phrases = %q, want one %q", phrases, testCase.want)
			}
		})
	}
}

// Every kind of node a post may hold (content.PostKinds) has its case in the walk, so its words reach the document:
// a case of each kind, and no kind the load lets through without one, so a kind an extension brings is drawn here
// before any post holds it.
func TestEveryKindAPostHoldsReachesItsDocument(test *testing.T) {
	cases := []struct {
		kind     ast.NodeKind
		body     string
		pictures []samplePicture
		phrase   string
	}{
		{kind: ast.KindDocument, body: "A word.", pictures: nil, phrase: "A word."},
		{kind: ast.KindParagraph, body: "A word.", pictures: nil, phrase: "A word."},
		{kind: ast.KindText, body: "A word.", pictures: nil, phrase: "A word."},
		{kind: ast.KindTextBlock, body: "- an item", pictures: nil, phrase: "an item"},
		{kind: ast.KindList, body: "- an item", pictures: nil, phrase: "an item"},
		{kind: ast.KindListItem, body: "- an item", pictures: nil, phrase: "an item"},
		{kind: ast.KindHeading, body: "## A heading", pictures: nil, phrase: "A heading"},
		{kind: ast.KindFencedCodeBlock, body: "```go\nfenced()\n```", pictures: nil, phrase: "fenced()"},
		{kind: ast.KindCodeBlock, body: "    indented()", pictures: nil, phrase: "indented()"},
		{kind: ast.KindBlockquote, body: "> Quoted.", pictures: nil, phrase: "Quoted."},
		// a break has no phrase of its own: its row keeps the kinds whole, and TestAPostsBodyBecomesItsBlocks holds its block
		{kind: ast.KindThematicBreak, body: "Before.\n\n***\n\nAfter.", pictures: nil, phrase: "After."},
		{kind: ast.KindLinkReferenceDefinition, body: "[defined][x]\n\n[x]: https://other.test", pictures: nil, phrase: "defined"},
		{kind: ast.KindCodeSpan, body: "A `span`.", pictures: nil, phrase: "span"},
		{kind: ast.KindEmphasis, body: "*stressed*", pictures: nil, phrase: "stressed"},
		{kind: content.KindTerm, body: "A ==gateway==.", pictures: nil, phrase: "gateway"},
		{kind: ast.KindLink, body: "[linked](https://other.test)", pictures: nil, phrase: "linked"},
		{kind: ast.KindAutoLink, body: "<https://other.test>", pictures: nil, phrase: "https://other.test"},
		{
			kind: ast.KindImage, body: "![A page](margin.svg)", pictures: []samplePicture{{name: sampleDrawingName, text: sampleDrawing}},
			phrase: "A page",
		},
		{kind: extensionast.KindTable, body: "| Head |\n| --- |\n| Cell |", pictures: nil, phrase: "Cell"},
		{kind: extensionast.KindTableHeader, body: "| Head |\n| --- |\n| Cell |", pictures: nil, phrase: "Head"},
		{kind: extensionast.KindTableRow, body: "| Head |\n| --- |\n| Cell |", pictures: nil, phrase: "Cell"},
		{kind: extensionast.KindTableCell, body: "| Head |\n| --- |\n| Cell |", pictures: nil, phrase: "Cell"},
		{kind: extensionast.KindFootnoteList, body: "Cited.[^a]\n\n[^a]: A note.", pictures: nil, phrase: "A note."},
		{kind: extensionast.KindFootnote, body: "Cited.[^a]\n\n[^a]: A note.", pictures: nil, phrase: "A note."},
		{kind: extensionast.KindFootnoteLink, body: "Cited.[^a]\n\n[^a]: A note.", pictures: nil, phrase: "A note."},
		{kind: content.KindWidget, body: "```widget PageCache\nalt: A page read twice.\n```", pictures: nil, phrase: "A page read twice."},
		{kind: content.KindDiagram, body: "```mermaid\nsequenceDiagram\naccTitle: Talking\naccDescr: Two talk.\nA->>B: hi\n```", pictures: nil, phrase: "Talking"},
		{kind: content.KindChart, body: "```mermaid\nflowchart LR\naccTitle: Passing\naccDescr: A passes to B.\nA[A]\nB[B]\nA --> B\n```", pictures: nil, phrase: "Passing"},
		{kind: content.KindCard, body: "```card\ndomain: shop.example\nsignature: ok\npayee: Shop Ltd\nalt: A card of a payment.\n```", pictures: nil, phrase: "Shop Ltd"},
		{kind: content.KindCompare, body: comparisonOf("A->>B: ask", "A->>B: ask"), pictures: nil, phrase: "First"},
		{kind: content.KindFold, body: "> Shown.\n>\n> …\n>\n> Folded.", pictures: nil, phrase: "Folded."},
	}
	kinds := []ast.NodeKind{}
	for _, testCase := range cases {
		kinds = append(kinds, testCase.kind)
		test.Run(testCase.kind.String(), func(test *testing.T) {
			snapshot := withSamplePost(test, samplePostFields+"status: published\n---\n"+testCase.body+"\n", testCase.pictures...)
			post, _ := snapshot.Post("", samplePostSlug)
			phrases := document.Phrases(postNamed(test, SiteOf(Prepare(snapshot), publicOnTheDay()).Own.Posts, samplePostSlug))
			if !slices.Contains(kindsOf(post.Body.Tree), testCase.kind) || !slices.Contains(phrases, testCase.phrase) {
				test.Errorf("the body %q = kinds %v, phrases %q; want a %v among the kinds and %q among the phrases",
					testCase.body, kindsOf(post.Body.Tree), phrases, testCase.kind, testCase.phrase)
			}
		})
	}
	if !sameMembers(kinds, content.PostKinds()) {
		test.Errorf("the kinds a case holds = %v, want every kind a post may hold, %v", kinds, content.PostKinds())
	}
}

// sameMembers is whether two lists name the same members, whatever their order.
func sameMembers[Member comparable](first, second []Member) bool {
	return len(first) == len(second) && !slices.ContainsFunc(first, func(member Member) bool { return !slices.Contains(second, member) })
}

// kindsOf are the kinds of a tree's nodes, the root's first and then its children's, each in turn.
func kindsOf(node ast.Node) []ast.NodeKind {
	kinds := []ast.NodeKind{node.Kind()}
	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		kinds = append(kinds, kindsOf(child)...)
	}
	return kinds
}

// A post is served while it is published, and while it is unlisted, at its address though no list names it, each once
// the moment it is dated has come, and as a draft until then; a draft only to its author, who reads the drafts.
func TestAPostIsServedWhilePublishedOrUnlisted(test *testing.T) {
	dated := fixtures.MomentOf(test, sampleMoment)
	before := dated.Add(-time.Minute)
	cases := []struct {
		name   string
		status content.Status
		at     time.Time
		drafts bool
		served bool
	}{
		{name: "published, read at its moment", status: content.StatusPublished, at: dated, drafts: false, served: true},
		{name: "unlisted, read at its moment", status: content.StatusUnlisted, at: dated, drafts: false, served: true},
		{name: "published, read before its moment", status: content.StatusPublished, at: before, drafts: false, served: false},
		{name: "unlisted, read before its moment", status: content.StatusUnlisted, at: before, drafts: false, served: false},
		{name: "published, read before its moment by its author", status: content.StatusPublished, at: before, drafts: true, served: true},
		{name: "unlisted, read before its moment by its author", status: content.StatusUnlisted, at: before, drafts: true, served: true},
		{name: "a draft", status: content.StatusDraft, at: dated, drafts: false, served: false},
		{name: "a draft, read by its author", status: content.StatusDraft, at: before, drafts: true, served: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot := withSamplePost(test, samplePostFields+"status: "+string(testCase.status)+"\n---\nIts text.\n")
			site := SiteOf(Prepare(snapshot), Audience{At: testCase.at, Drafts: testCase.drafts})
			served := []string{}
			for _, post := range site.Own.Posts {
				served = append(served, post.Document.Head.Page.Slug)
			}
			if slices.Contains(served, samplePostSlug) != testCase.served {
				test.Errorf("the posts served = %q, want %q among them: %t", served, samplePostSlug, testCase.served)
			}
		})
	}
}

// A site holds until the first post that comes later than its reader comes out, published or unlisted alike, and as
// long as its snapshot where none comes later: a draft changes nothing at its date.
func TestTheSiteHoldsUntilTheNextPostComesOut(test *testing.T) {
	cases := []struct {
		name  string
		posts []writtenPost
		want  time.Time
	}{
		{name: "no post later", posts: []writtenPost{{slug: "first", id: 3, status: content.StatusPublished, published: earlier}}, want: time.Time{}},
		{
			name: "posts later",
			posts: []writtenPost{
				{slug: "coming", id: 3, status: content.StatusPublished, published: afterTheDay},
				{slug: "hidden", id: 4, status: content.StatusUnlisted, published: soonAfterTheDay},
			},
			want: fixtures.MomentOf(test, soonAfterTheDay),
		},
		{
			name:  "a draft dated later",
			posts: []writtenPost{{slug: "drafted", id: 3, status: content.StatusDraft, published: soonAfterTheDay}},
			want:  time.Time{},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := SiteOf(Prepare(withPostsAndSeries(test, testCase.posts, nil)), publicOnTheDay()).Until; !got.Equal(testCase.want) {
				test.Errorf("the site with the posts %+v holds until %v, want %v", testCase.posts, got, testCase.want)
			}
		})
	}
}

// A post's head holds what its front matter says a face shows first: its page by its slug, its number, the
// language of the site's words, its title, its description as its lead and its page's description, its tags, when
// it came out, in the zone it was written in, and where it is discussed, each a link by its site's name; and its
// series and the posts beside it.
func TestAPostsHeadHoldsItsFrontMatter(test *testing.T) {
	head := postNamed(test, SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Own.Posts, fixturePostSlug).Head
	kind := fixtures.KindOf[document.HeadPost](test, head)
	description := textSpans("Why a page read twice is read once.")
	discussions := []document.Target{document.Address{URL: "https://lobsters.example.test/s/slow"}}
	page := document.PostPage(fixturePostSlug)
	out, _ := kind.Version.(document.VersionOut)
	got := seenPostHead{
		page: head.Page, language: head.Language, lead: head.Lead, number: kind.Number, description: kind.Description,
		listed: kind.Place.Listed, discussions: discussionTargets(kind.Place.Discussions), languages: kind.Languages,
		versionDay: out.Day, published: out.Published, versions: out.Versions,
	}
	want := seenPostHead{
		page: page, language: "en", lead: description, number: 1, description: description, listed: true, discussions: discussions,
		languages: []document.Language{
			{Tag: "en", Locale: "en_US", Page: page, Read: true},
			{Tag: "ru", Locale: "ru_RU", Page: page.InLanguage("ru"), Read: false},
		},
		versionDay: dayOf(test, fixtureCurrentDay), published: fixtures.MomentOf(test, fixturePostMoment), versions: fixtureVersions(test, page),
	}
	if !reflect.DeepEqual(got, want) {
		test.Errorf("the head = %+v, want %+v", got, want)
	}
}

// seenPostHead is what a post's head holds of its front matter, as a test reads it.
type seenPostHead struct {
	page        document.Page
	language    string
	lead        []document.Span
	number      int
	description []document.Span
	listed      bool
	discussions []document.Target
	languages   []document.Language
	// the version out: the day its current text came out, the moment the post did, and every version it lists
	versionDay time.Time
	published  time.Time
	versions   []document.PostVersion
}

// discussionTargets are where a post's discussions lead.
func discussionTargets(discussions []document.Link) []document.Target {
	targets := make([]document.Target, 0, len(discussions))
	for _, discussion := range discussions {
		targets = append(targets, discussion.Target)
	}
	return targets
}

// A draft's head, as its author reads it, gives its version as a draft, not the day it is dated.
func TestADraftsHeadIsMarkedAsADraft(test *testing.T) {
	snapshot := withSamplePost(test, samplePostFields+"status: "+string(content.StatusDraft)+"\n---\nIts text.\n")
	head := postNamed(test, SiteOf(Prepare(snapshot), Audience{At: fixturesite.Day(), Drafts: true}).Own.Posts, samplePostSlug).Head
	if version := fixtures.KindOf[document.HeadPost](test, head).Version; !reflect.DeepEqual(reflect.TypeOf(version), reflect.TypeFor[document.VersionDraft]()) {
		test.Errorf("the version of a draft = %+v, want a draft's", version)
	}
}

// A post out gives the day its version came out and the moment the post did, and lists itself alone where it has no
// older version.
func TestAPostOutGivesItsDayItsMomentAndItsOwnVersion(test *testing.T) {
	snapshot := withSamplePost(test, samplePostFields+"status: published\n---\nIts text.\n")
	head := postNamed(test, SiteOf(Prepare(snapshot), publicOnTheDay()).Own.Posts, samplePostSlug).Head
	out, isOut := fixtures.KindOf[document.HeadPost](test, head).Version.(document.VersionOut)
	want := document.VersionOut{Day: dayOf(test, "2026-11-10"), Published: fixtures.MomentOf(test, sampleMoment), Versions: []document.PostVersion{
		{Page: document.PostPage(samplePostSlug), Day: dayOf(test, "2026-11-10"), Name: "2026-11-10", Current: true, Read: true},
	}}
	if !isOut || !reflect.DeepEqual(out, want) {
		test.Errorf("the version of a post out = %+v, want %+v", out, want)
	}
}

// A post's head offers each of its tags as a filter of the blog's list, leading to the list it filters where the lists
// name the post: a post published and out; a tag of an unlisted post or a draft as its author reads it, which the
// lists name nowhere and whose tag may filter none, leads nowhere.
func TestAPostsTagsLeadToTheListWhereTheListsNameThePost(test *testing.T) {
	cases := []struct {
		name   string
		status content.Status
		leads  document.Page
	}{
		{name: "published", status: content.StatusPublished, leads: document.PageOf(document.PageBlog).FilteredBy("tools")},
		{name: "unlisted", status: content.StatusUnlisted, leads: document.PageOf(document.PageNone)},
		{name: "a draft", status: content.StatusDraft, leads: document.PageOf(document.PageNone)},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot := withSamplePost(test, samplePostFields+"tags: [tools]\nstatus: "+string(testCase.status)+"\n---\nIts text.\n")
			head := postNamed(test, SiteOf(Prepare(snapshot), Audience{At: fixturesite.Day(), Drafts: true}).Own.Posts, samplePostSlug).Head
			want := []document.Filter{{Tag: "tools", Page: testCase.leads, Current: false, WayOut: ""}}
			if filters := fixtures.KindOf[document.HeadPost](test, head).Filters; !reflect.DeepEqual(filters, want) {
				test.Errorf("the filters of %s = %+v, want %+v", testCase.name, filters, want)
			}
		})
	}
}

// samplePicture is a picture a test writes into the sample post's folder: its file's name, and what it holds.
type samplePicture struct {
	name string
	text string
}

// withSamplePost is the fixture content with the draft's file written over by a post's text, and the pictures beside
// it, loaded.
func withSamplePost(test *testing.T, text string, pictures ...samplePicture) *content.Snapshot {
	test.Helper()
	folder := fixtures.Copy(test, fixtures.ContentFolder(test))
	fixtures.WriteIn(test, folder, samplePostFile, text)
	for _, picture := range pictures {
		fixtures.WriteIn(test, folder, path.Join(path.Dir(samplePostFile), picture.name), picture.text)
	}
	snapshot, err := content.Load(os.DirFS(folder))
	if err != nil {
		test.Fatalf("load the fixture with the post %q: %v", text, err)
	}
	return snapshot
}

// publicOnTheDay is the public reading the site on the tests' day, after every post a case dates has come out.
func publicOnTheDay() Audience {
	return Audience{At: fixturesite.Day(), Drafts: false}
}

// postNamed is the document of the post of a slug among the posts compose made.
func postNamed(test *testing.T, posts []ComposedPost, slug string) document.Document {
	test.Helper()
	return fixtures.DocumentOf(test, DocumentsOf(posts), document.PostPage(slug))
}

func paragraphOf(spans ...document.Span) document.Paragraph {
	return document.Paragraph{Spans: spans}
}
