package text

import (
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// A command too long for a line stays on one, so a reader who copies it pastes the whole command.
func TestACommandNeverBreaksAcrossLines(test *testing.T) {
	command := "toolkit add --scope user example -- runner --index example-index=https://packages.example.test example-tool"
	composed := document.Document{
		Head: fixtures.HeadOf(document.Page{Kind: document.PageProject, Slug: "tool", Tab: ""}, nil),
		Blocks: []document.Block{document.Facts{List: []document.Fact{
			{Label: "install", Value: []document.Span{document.Code{Text: command}}},
		}}},
	}
	if got := Manual(composed, fixtures.Site(fixtures.LoadedContent(test)), ownWords(test)); !strings.Contains(got, command) {
		test.Errorf("Manual = %q, want the command %q on one line", got, command)
	}
}

// A tab in code reaches no terminal, which would move the cursor by it: the code's words arrive and no tab with them.
func TestATabInCodeReachesNoTerminal(test *testing.T) {
	composed := document.Document{
		Head:   fixtures.HeadOf(document.Page{Kind: document.PagePost, Slug: "post", Tab: ""}, nil),
		Blocks: []document.Block{document.CodeBlock{Language: "go", Runs: []document.CodeRun{{Kind: document.CodePlain, Text: "if x {\n\treturn\n}\nab\tc"}}}},
	}
	got := Manual(composed, fixtures.Site(fixtures.LoadedContent(test)), ownWords(test))
	for _, word := range []string{"return", "ab"} {
		if !strings.Contains(got, word) {
			test.Errorf("Manual = %q, want the code's %q in it", got, word)
		}
	}
	if strings.Contains(got, "\t") {
		test.Errorf("Manual = %q, want no tab in it", got)
	}
}

// A diagram is written in its box marks, a participant's name and a message's label among them, where it fits the
// manual's page; where it is wider, since a wrapped picture is no picture, its alt text and the address of the post's
// page stand in for it.
func TestADiagramIsWrittenWhereThePageHoldsTheDiagram(test *testing.T) {
	post := document.Page{Kind: document.PagePost, Slug: "reading-slowly", Tab: ""}
	cases := []struct {
		name  string
		width int
		shown []string
	}{
		{name: "a diagram that fits", width: manualDiagramWidth, shown: []string{"Reader", "a note"}},
		{name: "a diagram wider than the page", width: pageWidth + 1, shown: []string{"The reader asks", "https://example.test/blog/reading-slowly#diagram"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			diagram := document.Diagram{
				Alt: "The reader asks the page", Caption: "",
				Drawing: document.Drawing{
					Participants: []document.Participant{
						{ID: "Reader", Name: "Reader", Ours: false, Column: 4, Box: 8}, {ID: "Page", Name: "Page", Ours: false, Column: 14, Box: 6},
					},
					Messages: []document.Message{{From: "Reader", To: "Page", Label: "a note", New: false, LabelColumn: 6}},
					Width:    testCase.width,
				},
				Live: document.Anchor{Page: post, Name: "diagram"},
			}
			composed := document.Document{Head: fixtures.HeadOf(post, nil), Blocks: []document.Block{diagram}}
			got := Manual(composed, fixtures.Site(fixtures.LoadedContent(test)), ownWords(test))
			for _, shown := range testCase.shown {
				if !strings.Contains(got, shown) {
					test.Errorf("Manual = %q, want %q in it", got, shown)
				}
			}
		})
	}
}

// The cells a hand-made diagram's layout takes across, two participants and one message
const manualDiagramWidth = 19

// outsideLink is a link of the words to an address outside the site.
func outsideLink(words, address string) document.Link {
	return document.Link{Target: document.Address{URL: address}, Spans: []document.Span{document.Text{Text: words}}}
}

// A link outside the site carries a number, and the same number leads, at the page's end, to the address; a second link
// to the same address carries the same number, and a link to another the next.
func TestAnOutsideLinksNumberLeadsToItsAddressAtThePagesEnd(test *testing.T) {
	const (
		firstAddress  = "https://first.example.test/a"
		secondAddress = "https://second.example.test/b"
	)
	paragraph := document.Paragraph{Spans: []document.Span{
		outsideLink("alpha", firstAddress), document.Text{Text: " "}, outsideLink("beta", secondAddress), document.Text{Text: " "}, outsideLink("gamma", firstAddress),
	}}
	post := document.Page{Kind: document.PagePost, Slug: "post", Tab: ""}
	composed := document.Document{Head: fixtures.HeadOf(post, nil), Blocks: []document.Block{paragraph}}
	got := Manual(composed, fixtures.Site(fixtures.LoadedContent(test)), ownWords(test))
	cases := []struct {
		label   string
		number  string
		address string
	}{
		{label: "alpha", number: "1", address: firstAddress},
		{label: "beta", number: "2", address: secondAddress},
		{label: "gamma", number: "1", address: firstAddress},
	}
	for _, testCase := range cases {
		test.Run(testCase.label, func(test *testing.T) {
			if !strings.Contains(got, testCase.label+"["+testCase.number+"]") {
				test.Errorf("Manual = %q, want %q numbered %s", got, testCase.label, testCase.number)
			}
			if !strings.Contains(got, "\n["+testCase.number+"] "+testCase.address+"\n") {
				test.Errorf("Manual = %q, want the address %q under its number %s", got, testCase.address, testCase.number)
			}
		})
	}
}

// An item of a list that opens with a block, a picture or code, keeps the block: what stands for it arrives, in
// markdown as in the manual.
func TestAnItemOpeningWithABlockKeepsTheBlock(test *testing.T) {
	post := document.Page{Kind: document.PagePost, Slug: "reading-slowly", Tab: ""}
	picture := document.Figure{Picture: document.File{Page: post, Name: "shelf.png"}, Alt: "A shelf", Caption: "", Width: 1, Height: 1}
	code := document.CodeBlock{Language: "go", Runs: []document.CodeRun{{Kind: document.CodePlain, Text: "main()"}}}
	list := document.List{Ordered: false, Start: 0, Tight: true, Items: []document.Item{{Blocks: []document.Block{picture}}, {Blocks: []document.Block{code}}}}
	composed := document.Document{Head: fixtures.HeadOf(post, nil), Blocks: []document.Block{list}}
	site := fixtures.Site(fixtures.LoadedContent(test))
	cases := []struct {
		name    string
		written string
	}{
		{name: "markdown", written: Markdown(composed, site, ownWords(test))},
		{name: "the manual", written: Manual(composed, site, ownWords(test))},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			for _, kept := range []string{"A shelf", "main()"} {
				if !strings.Contains(testCase.written, kept) {
					test.Errorf("%s = %q, want %q in it", testCase.name, testCase.written, kept)
				}
			}
		})
	}
}
