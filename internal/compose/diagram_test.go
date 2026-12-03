package compose

import (
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// The participants of a diagram whose boxes are of odd and even widths, the last odd, as each rounds its half
const boxesOfBothWidths = "participant A\nparticipant Even\nparticipant Odd\n"

// The participants of a diagram of three narrow boxes, the middle one's lifeline the first's right neighbour
const threeParticipants = "participant A\nparticipant B\nparticipant C\n"

// Two cells: a label or a loop ends at least as far before the next lifeline
const labelAir = 2

// Between any two neighbouring boxes of a diagram stand the cells of air its tokens give, whatever their widths.
func TestNeighbouringBoxesKeepTheirAirBetweenThem(test *testing.T) {
	participants := laidDiagram(test, boxesOfBothWidths).Participants
	for index := 1; index < len(participants); index++ {
		left, right := participants[index-1], participants[index]
		if air := leftEdge(right) - rightEdge(left) - 1; air != look.DiagramBoxAir {
			test.Errorf("the boxes of %q and %q have %d cells of air between them, want %d", left.ID, right.ID, air, look.DiagramBoxAir)
		}
	}
}

// A diagram keeps its margin before its first box and after its last, an odd box's as an even one's.
func TestADiagramKeepsItsMarginAtBothEdges(test *testing.T) {
	cases := []struct {
		name         string
		participants string
	}{
		{name: "an odd last box", participants: boxesOfBothWidths},
		{name: "an even last box", participants: "participant Odd\nparticipant Even\n"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			diagram := laidDiagram(test, testCase.participants)
			first, last := diagram.Participants[0], diagram.Participants[len(diagram.Participants)-1]
			before, after := leftEdge(first), diagram.Width-rightEdge(last)-1
			if before != look.DiagramMargin || after != look.DiagramMargin {
				test.Errorf("the margins of %q are %d before and %d after, want %d each", testCase.participants, before, after, look.DiagramMargin)
			}
		})
	}
}

// A message's label ends at least two cells before the lifeline after it: the receiver's for a label spanning two
// gaps, the right neighbour's for a message a middle participant sends itself, which pushes that neighbour.
func TestALabelEndsTwoCellsBeforeTheNextLifeline(test *testing.T) {
	const label = "a label far longer than any box"
	cases := []struct {
		name    string
		message string
	}{
		{name: "a label spanning two gaps", message: "A->>C: " + label},
		{name: "a message a middle participant sends itself", message: "B->>B: " + label},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			diagram := laidDiagram(test, threeParticipants+testCase.message+"\n")
			labelEnd := diagram.Messages[0].LabelColumn + look.CellsOf(label) - 1
			if air := diagram.Participants[2].Column - labelEnd - 1; air < labelAir {
				test.Errorf("the label of %q ends %d cells before the last lifeline, want %d at least", testCase.message, air, labelAir)
			}
		})
	}
}

// A message to itself loops out as far past its label's start as its token says, however short the label, and the
// loop turns at least two cells before what follows it: the next lifeline, or the diagram's margin.
func TestALoopTurnsTwoCellsBeforeWhatFollowsTheLoop(test *testing.T) {
	cases := []struct {
		name    string
		message string
		follows func(document.Diagram) int
	}{
		{name: "a middle participant's", message: "B->>B: ok", follows: func(diagram document.Diagram) int { return diagram.Participants[2].Column }},
		{name: "the last participant's", message: "C->>C: ok", follows: func(diagram document.Diagram) int { return diagram.Width - look.DiagramMargin }},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			diagram := laidDiagram(test, threeParticipants+testCase.message+"\n")
			turn := diagram.Messages[0].LabelColumn + look.DiagramSelfRoom
			if air := testCase.follows(diagram) - turn - 1; air < labelAir {
				test.Errorf("the loop of %q turns %d cells before what follows it, want %d at least", testCase.message, air, labelAir)
			}
		})
	}
}

// A label starts its offset past the lesser lifeline of its two participants, whichever way its message goes.
func TestALabelStartsPastTheLesserLifeline(test *testing.T) {
	diagram := laidDiagram(test, "participant A\nparticipant B\nA->>B: there\nB->>A: back\n")
	want := diagram.Participants[0].Column + look.DiagramLabelOffset
	for index, message := range diagram.Messages {
		if message.LabelColumn != want {
			test.Errorf("the label of message %d starts at %d, want %d", index, message.LabelColumn, want)
		}
	}
}

// A wide glyph counts two cells, so a name of two wide glyphs takes a box as wide as one of four narrow letters.
func TestAWideGlyphCountsTwoCells(test *testing.T) {
	participants := laidDiagram(test, "participant 日本\nparticipant ABCD\n").Participants
	if participants[0].Box != participants[1].Box {
		test.Errorf("the box of 日本 takes %d cells and the box of ABCD %d, want them alike", participants[0].Box, participants[1].Box)
	}
}

// laidDiagram is the diagram a post of the participants and messages written composes to, as its only block.
func laidDiagram(test *testing.T, written string) document.Diagram {
	test.Helper()
	body := "```mermaid\nsequenceDiagram\naccDescr: The diagram laid out.\n" + written + "```\n"
	blocks := postNamed(test, SiteOf(Prepare(withSamplePost(test, samplePostFields+"status: published\n---\n"+body)), publicOnTheDay()).Own.Posts, samplePostSlug).Blocks
	diagram, isDiagram := blocks[0].(document.Diagram)
	if !isDiagram {
		test.Fatalf("the post %q composes to %#v, want a diagram", body, blocks)
	}
	return diagram
}

// leftEdge is the first cell of a participant's box, as the layout places a box.
func leftEdge(participant document.Participant) int {
	return participant.Column - participant.Box/boxHalves
}

// rightEdge is the last cell of a participant's box.
func rightEdge(participant document.Participant) int {
	return leftEdge(participant) + participant.Box - 1
}
