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
