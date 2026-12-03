package compose

import (
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
)

// A comparison of two variants whose diagrams are written under their titles, and the table that follows it
func comparisonOf(firstDiagram, secondDiagram string) string {
	return "```compare\nalt: Two ways.\ncaption: Ways\nvariants:\n" +
		"  - title: First\n    diagram: |\n      sequenceDiagram\n" + indented(firstDiagram) +
		"  - title: Second\n    diagram: |\n      sequenceDiagram\n" + indented(secondDiagram) +
		"```\n\n| | First | Second |\n| --- | --- | --- |\n| Cost | High | Low |\n"
}

// indented is lines of a diagram as the block scalar of a variant holds them: each under the scalar's own indent.
func indented(lines string) string {
	var scalar strings.Builder
	for _, line := range strings.Split(lines, "\n") {
		scalar.WriteString("      " + line + "\n")
	}
	return scalar.String()
}

// composedComparison is the comparison a post of the body composes to, as its first block.
func composedComparison(test *testing.T, body string) document.Compare {
	test.Helper()
	blocks := postNamed(test, SiteOf(Prepare(withSamplePost(test, samplePostFields+"status: published\n---\n"+body)), publicOnTheDay()).Own.Posts, samplePostSlug).Blocks
	comparison, isComparison := blocks[0].(document.Compare)
	if !isComparison {
		test.Fatalf("the post %q composes to %#v, want a comparison first", body, blocks)
	}
	return comparison
}

// A comparison's block is a comparison of the document: its alt text, its caption, its variants with their titles, its
// table read as a table of the body is, and the post's page at its anchor.
func TestAComparisonsBlockIsAComparisonNamedForALink(test *testing.T) {
	comparison := composedComparison(test, comparisonOf("A->>B: ask", "A->>B: ask"))
	if comparison.Alt != "Two ways." || comparison.Caption != "Ways" || len(comparison.Variants) != 2 ||
		comparison.Variants[1].Title != "Second" || len(comparison.Table.Rows) != 1 || len(comparison.Table.Header.Cells) != 3 ||
		comparison.Live != (document.Anchor{Page: document.PostPage(samplePostSlug), Name: "ways"}) {
		test.Errorf("the comparison composes to %#v, want its alt text, caption, two variants, its table and its anchor", comparison)
	}
}
