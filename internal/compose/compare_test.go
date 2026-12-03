package compose

import (
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// A label far longer than the box of the participant it leaves, which widens the gap it spans
const longLabel = "a label far longer than any box"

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

// Variants whose participants are alike stand each participant at one column in every variant, and every variant is as
// wide as the comparison, the gaps as wide as the widest label any variant sends across them.
func TestVariantsOfAlikeParticipantsShareOneGrid(test *testing.T) {
	comparison := composedComparison(test, comparisonOf("A->>B: ask", "A->>B: "+longLabel))
	first, second := comparison.Variants[0].Drawing, comparison.Variants[1].Drawing
	for place := range first.Participants {
		if first.Participants[place].Column != second.Participants[place].Column {
			test.Errorf("participant %d stands at column %d in the first variant and %d in the second, want one",
				place, first.Participants[place].Column, second.Participants[place].Column)
		}
	}
	if first.Width != comparison.Width || second.Width != comparison.Width {
		test.Errorf("the variants are %d and %d cells wide, the comparison %d, want all alike", first.Width, second.Width, comparison.Width)
	}
	if room := first.Participants[1].Column - first.Participants[0].Column; room < look.CellsOf(longLabel) {
		test.Errorf("the gap is %d cells wide, want the room of the longer label, %d at least", room, look.CellsOf(longLabel))
	}
}

// Variants whose participants differ are laid out each alone, the comparison as wide as the widest.
func TestVariantsOfUnlikeParticipantsAreLaidOutAlone(test *testing.T) {
	comparison := composedComparison(test, comparisonOf("A->>B: ask", "A->>C: "+longLabel))
	first, second := comparison.Variants[0].Drawing, comparison.Variants[1].Drawing
	if first.Width >= second.Width || comparison.Width != second.Width {
		test.Errorf("the variants are %d and %d cells wide, the comparison %d, want each its own and the comparison the widest",
			first.Width, second.Width, comparison.Width)
	}
}
