package compose

import (
	"slices"
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// The rows of marks the participants' boxes take, which the first message's rows follow
const boxMarkRows = 3

// A message to itself takes three rows of marks, its label and its loop out and back, where another takes two.
func TestAMessageToItselfTakesThreeRows(test *testing.T) {
	across := DiagramMarks(laidDiagram(test, "participant A\nparticipant B\nA->>B: there\n"))
	itself := DiagramMarks(laidDiagram(test, "participant A\nparticipant B\nA->>A: here\n"))
	if len(itself)-len(across) != 1 {
		test.Errorf("a message to itself takes %d rows and one across %d, want one more", len(itself), len(across))
	}
}

// An arrow ends in its head at the receiver's lifeline, pointing its way, and leaves the sender's from its lifeline.
func TestAnArrowEndsInItsHeadAtTheReceiver(test *testing.T) {
	cases := []struct {
		name     string
		message  string
		sender   int
		receiver int
		head     string
	}{
		{name: "rightward", message: "A->>B: there", sender: 0, receiver: 1, head: look.ArrowHeadRight},
		{name: "leftward", message: "B->>A: back", sender: 1, receiver: 0, head: look.ArrowHeadLeft},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			diagram := laidDiagram(test, "participant A\nparticipant B\n"+testCase.message+"\n")
			arrowRow := DiagramMarks(diagram)[boxMarkRows+1]
			head, tail := arrowRow[diagram.Participants[testCase.receiver].Column], arrowRow[diagram.Participants[testCase.sender].Column]
			if head.Glyph != testCase.head || head.Kind != MarkArrow || tail.Kind != MarkArrow {
				test.Errorf("the arrow of %q holds %q at the receiver and %v at the sender, want its head %q and the arrow's kind at both",
					testCase.message, head.Glyph, tail.Kind, testCase.head)
			}
		})
	}
}

// A label stands from the cell its layout gives it, each letter as a terminal draws it, accents and all, a cell of its
// kind, a wide one taking two, the second covered, an emoji of several joined one wide letter.
func TestALabelStandsAtItsColumn(test *testing.T) {
	const (
		accented = "é"
		joined   = "👨‍👩‍👧"
	)
	cases := []struct {
		name  string
		label string
		want  []DiagramMark
	}{
		{name: "a wide letter", label: "日x", want: []DiagramMark{
			{Glyph: "日", Kind: MarkLabel, New: false, Refused: false, Ours: false}, {Glyph: coveredGlyph, Kind: MarkLabel, New: false, Refused: false, Ours: false}, {Glyph: "x", Kind: MarkLabel, New: false, Refused: false, Ours: false},
		}},
		{name: "a letter with a combining accent", label: accented + "x", want: []DiagramMark{
			{Glyph: accented, Kind: MarkLabel, New: false, Refused: false, Ours: false}, {Glyph: "x", Kind: MarkLabel, New: false, Refused: false, Ours: false},
		}},
		{name: "an emoji of several joined", label: joined + "x", want: []DiagramMark{
			{Glyph: joined, Kind: MarkLabel, New: false, Refused: false, Ours: false}, {Glyph: coveredGlyph, Kind: MarkLabel, New: false, Refused: false, Ours: false}, {Glyph: "x", Kind: MarkLabel, New: false, Refused: false, Ours: false},
		}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			diagram := laidDiagram(test, "participant A\nparticipant B\nA->>B: "+testCase.label+"\n")
			labelRow, start := DiagramMarks(diagram)[boxMarkRows], diagram.Messages[0].LabelColumn
			got := labelRow[start : start+len(testCase.want)]
			if !slices.Equal(got, testCase.want) {
				test.Errorf("the label %q stands as %+v, want %+v", testCase.label, got, testCase.want)
			}
		})
	}
}

// A label at the diagram's right edge stays within its row, as wide as its layout counted it: one of emoji each of
// several joined, and one ending in a letter that takes no cell.
func TestALabelAtTheRightEdgeStaysWithinItsRow(test *testing.T) {
	cases := []struct {
		name  string
		label string
	}{
		{name: "emoji of several joined", label: "👨‍👩‍👧👨‍👩‍👧👨‍👩‍👧"},
		{name: "a letter that takes no cell last", label: "ends​"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			diagram := laidDiagram(test, "participant A\nA->>A: "+testCase.label+"\n")
			for index, row := range DiagramMarks(diagram) {
				var drawn strings.Builder
				for _, mark := range row {
					drawn.WriteString(mark.Glyph)
				}
				if cells := look.CellsOf(drawn.String()); cells != diagram.Width {
					test.Errorf("row %d, %q, takes %d cells on a terminal, want the diagram's %d", index, drawn.String(), cells, diagram.Width)
				}
			}
		})
	}
}

// A message new in its picture marks its label and its arrow new; the box of the participant that is ours marks its
// marks ours.
func TestNewAndOursReachTheirMarks(test *testing.T) {
	diagram := laidDiagram(test, "%% ours\nparticipant A\nparticipant B\n%% new\nA->>B: there\n")
	rows := DiagramMarks(diagram)
	box := rows[0][diagram.Participants[0].Column]
	label, arrow := rows[boxMarkRows][diagram.Messages[0].LabelColumn], rows[boxMarkRows+1][diagram.Participants[1].Column]
	if !box.Ours || !label.New || !arrow.New {
		test.Errorf("the box's top is ours: %t, the label new: %t, the arrow new: %t, want all three", box.Ours, label.New, arrow.New)
	}
}

// A refused message marks its label and its arrow refused, and the message after it is not.
func TestRefusedReachesItsMarks(test *testing.T) {
	diagram := laidDiagram(test, "participant A\nparticipant B\n%% refused\nA->>B: no\nB->>A: yes\n")
	rows := DiagramMarks(diagram)
	refusedLabel, refusedArrow := rows[boxMarkRows][diagram.Messages[0].LabelColumn], rows[boxMarkRows+1][diagram.Participants[1].Column]
	otherLabel, otherArrow := rows[boxMarkRows+2][diagram.Messages[1].LabelColumn], rows[boxMarkRows+3][diagram.Participants[0].Column]
	if !refusedLabel.Refused || !refusedArrow.Refused || otherLabel.Refused || otherArrow.Refused {
		test.Errorf("the refused label: %t, its arrow: %t, the next label: %t, its arrow: %t, want true, true, false, false",
			refusedLabel.Refused, refusedArrow.Refused, otherLabel.Refused, otherArrow.Refused)
	}
}

// A message takes a row for each line of its label, then its arrow's row.
func TestAMessageTakesARowForEachLineOfItsLabelAndItsArrow(test *testing.T) {
	drawing := document.Drawing{
		Participants: []document.Participant{{ID: "A", Name: "A", Ours: false}, {ID: "B", Name: "B", Ours: false}},
		Messages:     []document.Message{{From: "A", To: "B", Label: longLabel, New: false, Refused: false}},
	}
	whole := LayOut(drawing, spaciousRoom)
	wrapped := LayOut(drawing, whole.Width-1)
	lines := len(wrapped.Messages[0].Lines)
	if lines < 2 || len(DiagramMarks(wrapped))-len(DiagramMarks(whole)) != lines-1 {
		test.Errorf("the label takes %d lines and the drawing %d rows against %d unwrapped, want it %d rows more", lines, len(DiagramMarks(wrapped)), len(DiagramMarks(whole)), lines-1)
	}
}

// The rows of marks a drawing of no message takes besides its boxes' name rows: the boxes' top and bottom, and the row
// of lifelines at the foot
const boxFrameRows = 3

// A room no drawing of the names of three words is narrow enough to fit, so each word takes a line
const narrowestRoom = 1

// A wrapped name makes every box as many rows tall as the longest name has lines, and a shorter name stands centred in
// them, in whole rows.
func TestAWrappedNameTakesARowForEachLineAndAShorterOneStandsCentred(test *testing.T) {
	drawing := document.Drawing{
		Participants: []document.Participant{{ID: "G", Name: longName, Ours: false}, {ID: "B", Name: "Bank", Ours: false}},
		Messages:     nil,
	}
	laid := LayOut(drawing, narrowestRoom)
	rows := DiagramMarks(laid)
	bank := laid.Participants[1]
	centredRow := 1 + (laid.BoxRows-1)/2
	namedRows := []int{}
	for rowIndex, row := range rows {
		if row[bank.Column].Kind == MarkName {
			namedRows = append(namedRows, rowIndex)
		}
	}
	if laid.BoxRows != len(strings.Fields(longName)) || len(rows) != laid.BoxRows+boxFrameRows || !slices.Equal(namedRows, []int{centredRow}) {
		test.Errorf("the box rows are %d in %d rows, the name of Bank on rows %v, want one row for each word of %q, %d rows in all and Bank on row %d",
			laid.BoxRows, len(rows), namedRows, longName, len(strings.Fields(longName))+boxFrameRows, centredRow)
	}
}

// A box's frame takes a row above the participants' boxes, its name standing in it from its column, and a row under
// them, which every lifeline runs through.
func TestTheFrameOfABoxTakesARowAboveTheParticipantsAndOneUnderThem(test *testing.T) {
	boxed := laidDiagram(test, boxedBetween)
	unboxed := laidDiagram(test, "participant Before\nparticipant LLM\nparticipant Wrapper\nparticipant After\n")
	rows, plainRows := DiagramMarks(boxed), DiagramMarks(unboxed)
	frame := boxed.Frames[0]
	var name strings.Builder
	for _, mark := range rows[0][frame.NameColumn : frame.NameColumn+look.CellsOf(frame.Name)] {
		name.WriteString(mark.Glyph)
	}
	underBoxes := rows[boxed.FrameRows+boxMarkRows]
	atLifelines := []DiagramMarkKind{}
	for _, participant := range boxed.Participants {
		atLifelines = append(atLifelines, underBoxes[participant.Column].Kind)
	}
	if len(rows)-len(plainRows) != 2 || name.String() != frame.Name || slices.Contains(atLifelines, MarkBlank) {
		test.Errorf("the frame takes %d rows more, writes %q in its top row, and the row under the boxes holds %v at the lifelines, want 2, %q and no blank",
			len(rows)-len(plainRows), name.String(), atLifelines, frame.Name)
	}
}
