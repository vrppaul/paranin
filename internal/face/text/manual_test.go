package text

import (
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/routes"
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
	if got := Manual(composed, fixtureWriting(test)); !strings.Contains(got, command) {
		test.Errorf("Manual = %q, want the command %q on one line", got, command)
	}
}

// A tab in code reaches no terminal, which would move the cursor by it: the code's words arrive and no tab with them.
func TestATabInCodeReachesNoTerminal(test *testing.T) {
	composed := document.Document{
		Head:   fixtures.HeadOf(document.Page{Kind: document.PagePost, Slug: "post", Tab: ""}, nil),
		Blocks: []document.Block{document.CodeBlock{Language: "go", Runs: []document.CodeRun{{Kind: document.CodePlain, Text: "if x {\n\treturn\n}\nab\tc"}}}},
	}
	got := Manual(composed, fixtureWriting(test))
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
		label string
		shown []string
	}{
		{name: "a diagram that fits", label: "a note", shown: []string{"Reader", "a note"}},
		{name: "a label of words wider than the page, wrapped", label: strings.Repeat("a note ", pageWidth), shown: []string{"Reader", "a note"}},
		{name: "a label of one word wider than the page", label: unbreakableLabel(), shown: []string{"The reader asks", "https://example.test/blog/reading-slowly#diagram"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			diagram := document.Diagram{
				Alt: "The reader asks the page", Caption: "",
				Drawing: handDrawing(testCase.label),
				Live:    document.Anchor{Page: post, Name: "diagram"},
			}
			composed := document.Document{Head: fixtures.HeadOf(post, nil), Blocks: []document.Block{diagram}}
			got := Manual(composed, fixtureWriting(test))
			for _, shown := range testCase.shown {
				if !strings.Contains(got, shown) {
					test.Errorf("Manual = %q, want %q in it", got, shown)
				}
			}
		})
	}
}

// unbreakableLabel is a label of one word wider than the manual's page, which no wrapping breaks.
func unbreakableLabel() string {
	return strings.Repeat("n", pageWidth+1)
}

// handDrawing is a drawing of two participants and a message between them, the label given.
func handDrawing(label string) document.Drawing {
	return document.Drawing{
		Participants: []document.Participant{{ID: "Reader", Name: "Reader", Ours: false}, {ID: "Page", Name: "Page", Ours: false}},
		Messages:     []document.Message{{From: "Reader", To: "Page", Label: label, New: false, Refused: false}},
	}
}

// A chart is written in its box marks, its parts' names and its labels among them, where it fits the manual's page;
// where it is wider even in a column, its alt text and the address of the post's page stand in for it.
func TestAChartIsWrittenWhereThePageHoldsTheChart(test *testing.T) {
	post := document.Page{Kind: document.PagePost, Slug: "reading-slowly", Tab: ""}
	cases := []struct {
		name  string
		label string
		shown []string
	}{
		{name: "a chart that fits", label: "asks", shown: []string{"Reader", "The page", "asks", "answers"}},
		{name: "a label of one word wider than the page", label: unbreakableLabel(), shown: []string{"The reader asks the page", "https://example.test/blog/reading-slowly#chart"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			chart := document.Chart{
				Alt: "The reader asks the page, which answers", Caption: "",
				Parts: []document.ChartPart{{ID: "Reader", Name: "Reader", Ours: false}, {ID: "Page", Name: "The page", Ours: false}},
				Edges: []document.ChartEdge{
					{From: "Reader", To: "Page", Label: testCase.label, Kind: document.ChartStep},
					{From: "Page", To: "Reader", Label: "answers", Kind: document.ChartReturn},
				},
				Live: document.Anchor{Page: post, Name: "chart"},
			}
			composed := document.Document{Head: fixtures.HeadOf(post, nil), Blocks: []document.Block{chart}}
			got := Manual(composed, fixtureWriting(test))
			for _, shown := range testCase.shown {
				if !strings.Contains(got, shown) {
					test.Errorf("Manual = %q, want %q in it", got, shown)
				}
			}
		})
	}
}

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
	got := Manual(composed, fixtureWriting(test))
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
	cases := []struct {
		name    string
		written string
	}{
		{name: "markdown", written: Markdown(composed, fixtureWriting(test))},
		{name: "the manual", written: Manual(composed, fixtureWriting(test))},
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

// A card is written as lines: what it asks, the payee's place in the registry, what it is for, its payee, its note, its
// checkbox's words and its caption arrive, and one a human answered shows the time of the answer.
func TestACardIsWrittenAsLines(test *testing.T) {
	post := document.Page{Kind: document.PagePost, Slug: "reading-slowly", Tab: ""}
	card := document.Card{
		Domain: "notes.example.test", Signature: document.SignatureOK, Registry: document.RegistryListed, Item: "A year of margins", Amount: "4.00 USD",
		Payee: "Margins Ltd", Note: "new, never paid before", Tick: "Remember this payee", Ticked: false,
		Foot: document.CardActions{Actions: []document.CardAction{document.ActionConfirm, document.ActionDecline}},
		Alt:  "A card asking for four dollars", Caption: "What the reader is asked before paying.",
		Live: document.Anchor{Page: post, Name: "card"},
	}
	answered := card
	answered.Foot = document.CardOutcome{Kind: document.OutcomeConfirmed, At: "14:03"}
	cases := []struct {
		name  string
		card  document.Card
		shown []string
	}{
		{
			name: "at rest", card: card,
			shown: []string{
				"notes.example.test", ownWords(test).CardRegistryListed, "A year of margins", "4.00 USD", "Margins Ltd", "new, never paid before",
				"Remember this payee", "What the reader is asked",
			},
		},
		{name: "answered", card: answered, shown: []string{"14:03"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			composed := document.Document{Head: fixtures.HeadOf(post, nil), Blocks: []document.Block{testCase.card}}
			got := Manual(composed, fixtureWriting(test))
			for _, shown := range testCase.shown {
				if !strings.Contains(got, shown) {
					test.Errorf("Manual = %q, want %q in it", got, shown)
				}
			}
		})
	}
}

// A quote folded at its ellipsis is written whole in the manual, which has no fold to open.
func TestTheManualWritesAFoldedQuoteWhole(test *testing.T) {
	post := document.Page{Kind: document.PagePost, Slug: "reading-slowly", Tab: ""}
	quote := document.Quote{
		Blocks: []document.Block{document.Paragraph{Spans: []document.Span{document.Text{Text: "What a reader sees first."}}}},
		Folded: []document.Block{document.Paragraph{Spans: []document.Span{document.Text{Text: "What waits behind the fold."}}}},
	}
	composed := document.Document{Head: fixtures.HeadOf(post, nil), Blocks: []document.Block{quote}}
	got := Manual(composed, fixtureWriting(test))
	for _, shown := range []string{"What a reader sees first.", "What waits behind the fold."} {
		if !strings.Contains(got, shown) {
			test.Errorf("Manual = %q, want %q in it", got, shown)
		}
	}
}

// Every manual closes with the AUTHOR section naming who wrote the page, in the page's language, before the line man(1)
// puts the date on, as a man page does.
func TestEveryManualNamesItsAuthor(test *testing.T) {
	writing := fixtureWriting(test)
	pages := []document.Page{
		{Kind: document.PagePost, Slug: "reading-slowly", Tab: ""},
		{Kind: document.PageProject, Slug: "tidy", Tab: ""},
		document.PageOf(document.PageResume),
	}
	section := "\n\n" + strings.ToUpper(writing.Words.ManualAuthor) + "\n" + strings.Repeat(" ", sectionIndent) + writing.Author + "\n\n"
	for _, page := range pages {
		test.Run(routes.Path(page, routes.FormatManual), func(test *testing.T) {
			if got := Manual(document.Document{Head: fixtures.HeadOf(page, nil), Blocks: nil}, writing); !strings.Contains(got, section) {
				test.Errorf("Manual = %q, want the section %q in it", got, section)
			}
		})
	}
}

// A comparison is written as its variants' diagrams one under another, each under its title, then its table, where the
// widest diagram fits the page; where it is wider, its alt text and the address of the post's page stand in for the
// diagrams, and the table is still written.
func TestAComparisonIsWrittenWhereThePageHoldsItsDiagrams(test *testing.T) {
	post := document.Page{Kind: document.PagePost, Slug: "reading-slowly", Tab: ""}
	cases := []struct {
		name  string
		label string
		shown []string
	}{
		{name: "diagrams that fit", label: "a note", shown: []string{"First variant", "Reader", "a note", "Notes kept"}},
		{
			name: "diagrams wider than the page even wrapped", label: unbreakableLabel(),
			shown: []string{"One reading against two", "https://example.test/blog/reading-slowly#compare", "Notes kept"},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			drawing := handDrawing(testCase.label)
			compare := document.Compare{
				Alt: "One reading against two", Caption: "One reading, or two.",
				Variants: []document.Variant{{Title: "First variant", Drawing: drawing}, {Title: "Second variant", Drawing: drawing}},
				Table: document.Table{
					Header: document.Row{Cells: []document.Cell{{Spans: nil}, {Spans: []document.Span{document.Text{Text: "First variant"}}}, {Spans: []document.Span{document.Text{Text: "Second variant"}}}}},
					Rows:   []document.Row{{Cells: []document.Cell{{Spans: []document.Span{document.Text{Text: "Notes kept"}}}, {Spans: []document.Span{document.Text{Text: "Few"}}}, {Spans: []document.Span{document.Text{Text: "Most"}}}}}},
				},
				Live: document.Anchor{Page: post, Name: "compare"},
			}
			composed := document.Document{Head: fixtures.HeadOf(post, nil), Blocks: []document.Block{compare}}
			got := Manual(composed, fixtureWriting(test))
			for _, shown := range testCase.shown {
				if !strings.Contains(got, shown) {
					test.Errorf("Manual = %q, want %q in it", got, shown)
				}
			}
		})
	}
}
