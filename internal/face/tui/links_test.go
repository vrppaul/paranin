package tui

import (
	"testing"

	"github.com/vrppaul/paranin/internal/document"
)

// A link a line breaks stays one stop, and two links to one page stay two, however a line breaks them: on a line wide
// enough for both, and on lines so narrow that each word stands alone.
func TestLinksStayAsManyAsTheWordsHoldAcrossABreak(test *testing.T) {
	// a line wide enough for both words, and one as narrow as the longer word
	const (
		roomyLine  = 20
		narrowLine = 6
	)
	page := openingPage{page: document.PageOf(document.PageResume).InTab("projects")}
	inLink := textSpace()
	inLink.action = page
	twoLinks := []word{
		{runs: []run{linkRun("alpha", kindText, page)}, spaceBefore: textSpace()},
		{runs: []run{linkRun("beta", kindText, page)}, spaceBefore: textSpace()},
	}
	oneLink := []word{
		{runs: []run{linkRun("alpha", kindText, page)}, spaceBefore: textSpace()},
		{runs: []run{linkRun("beta", kindText, page)}, spaceBefore: inLink},
	}
	cases := []struct {
		name  string
		words []word
		width int
		links int
	}{
		{name: "two links on one line", words: twoLinks, width: roomyLine, links: 2},
		{name: "two links a line breaks between", words: twoLinks, width: narrowLine, links: 2},
		{name: "one link on one line", words: oneLink, width: roomyLine, links: 1},
		{name: "one link a line breaks", words: oneLink, width: narrowLine, links: 1},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if links := wordLinks(packed(line{}, line{}, testCase.words, testCase.width)); len(links) != testCase.links {
				test.Errorf("at a width of %d the words lay out %d links, want %d", testCase.width, len(links), testCase.links)
			}
		})
	}
}
