package compose

import (
	"slices"
	"strings"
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

// A room no drawing of these tests is wider than, so none is wrapped
const spaciousRoom = 1000

// A label far longer than the box of the participant it leaves, which widens the gap it spans
const longLabel = "a label far longer than any box"

// A label of one word, wider than the rooms the tests wrap to
const unbreakableLabel = "Unbreakable-word-of-forty-two-cells-long-here"

// A name of one word of forty cells, which no wrapping narrows, and a label of several words that sets the width of the
// gap it stands in, twenty-four cells
const (
	oneWordName  = "abcdefghijklmnopqrstuvwxyzabcdefghijklmn"
	bindingLabel = "a binding label of words"
)

// A label that is one URL of forty-four cells, which wraps only after its slashes
const urlLabel = "http://169.254.169.254/latest/meta-data/iam/"

// A name of three words, which a narrow room wraps to a line each
const longName = "Payment gateway service"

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
	cases := []struct {
		name    string
		message string
	}{
		{name: "a label spanning two gaps", message: "A->>C: " + longLabel},
		{name: "a message a middle participant sends itself", message: "B->>B: " + longLabel},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			diagram := laidDiagram(test, threeParticipants+testCase.message+"\n")
			labelEnd := diagram.Messages[0].LabelColumn + look.CellsOf(longLabel) - 1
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
		follows func(LaidDrawing) int
	}{
		{name: "a middle participant's", message: "B->>B: ok", follows: func(diagram LaidDrawing) int { return diagram.Participants[2].Column }},
		{name: "the last participant's", message: "C->>C: ok", follows: func(diagram LaidDrawing) int { return diagram.Width - look.DiagramMargin }},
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

// Where a drawing is wider than its room, the widest label wraps first, by words, and the drawing then fits: a label
// that is narrow already stays on its line.
func TestTheWidestLabelWrapsFirstAndTheDrawingFitsItsRoom(test *testing.T) {
	drawing := document.Drawing{
		Participants: []document.Participant{{ID: "A", Name: "A", Ours: false}, {ID: "B", Name: "B", Ours: false}},
		Messages: []document.Message{
			{From: "A", To: "B", Label: "ask", New: false, Refused: false}, {From: "B", To: "A", Label: longLabel, New: false, Refused: false},
		},
	}
	room := LayOut(drawing, spaciousRoom).Width - 1
	laid := LayOut(drawing, room)
	if laid.Width > room {
		test.Errorf("the drawing is %d cells wide, want %d at most", laid.Width, room)
	}
	if len(laid.Messages[0].Lines) != 1 || len(laid.Messages[1].Lines) < 2 {
		test.Errorf("the labels take %d and %d lines, want the narrow one on one and the wide one on more", len(laid.Messages[0].Lines), len(laid.Messages[1].Lines))
	}
}

// A label whose widest line ties with a word that cannot be wrapped narrower, as «ab cd»/«efghi» does, is laid out all
// the same: the drawing stays wider than its room and the layout returns.
func TestALabelWhoseWidestLineTiesWithAWordEndsTheWrapping(test *testing.T) {
	drawing := document.Drawing{
		Participants: []document.Participant{{ID: "A", Name: "A", Ours: false}, {ID: "B", Name: "B", Ours: false}},
		Messages:     []document.Message{{From: "A", To: "B", Label: "ab cd efghi", New: false, Refused: false}},
	}
	const room = 1
	if laid := LayOut(drawing, room); laid.Width <= room {
		test.Errorf("the drawing is %d cells wide, want it wider than %d, a word of the label being wider", laid.Width, room)
	}
}

// A drawing that fits its room is not wrapped: no name takes a second row and no label a second line.
func TestADrawingThatFitsItsRoomIsNotWrapped(test *testing.T) {
	drawing := document.Drawing{
		Participants: []document.Participant{{ID: "A", Name: longName, Ours: false}, {ID: "B", Name: "B", Ours: false}},
		Messages: []document.Message{
			{From: "A", To: "B", Label: longLabel, New: false, Refused: false}, {From: "B", To: "A", Label: "ok then", New: false, Refused: false},
		},
	}
	fitting := LayOut(drawing, LayOut(drawing, spaciousRoom).Width)
	if fitting.BoxRows != 1 || len(fitting.Messages[0].Lines) != 1 || len(fitting.Messages[1].Lines) != 1 {
		test.Errorf("the drawing wraps its name on %d rows and its labels on %d and %d lines, want one each",
			fitting.BoxRows, len(fitting.Messages[0].Lines), len(fitting.Messages[1].Lines))
	}
}

// Where the widest label does not set the width, the label that does wraps and the widest stays on its line: the gap
// between two boxes of a name of one long word is as wide as the boxes need, whatever its label.
func TestALabelThatDoesNotSetTheWidthStaysOnItsLine(test *testing.T) {
	drawing := gapsOfTwoKindsDrawing(bindingLabel)
	room := LayOut(drawing, spaciousRoom).Width - 1
	laid := LayOut(drawing, room)
	widest, binding := laid.Messages[0], laid.Messages[1]
	if laid.Width > room || len(widest.Lines) != 1 || len(binding.Lines) < 2 {
		test.Errorf("the drawing is %d cells wide in a room of %d, its widest label on %d lines and the label that sets the width on %d, want it to fit, one and several",
			laid.Width, room, len(widest.Lines), len(binding.Lines))
	}
}

// Where two equal labels share a gap, so that wrapping one alone leaves the width, the grid is wrapped until it fits
// and then every text takes back the lines the room can spare: no text stays wrapped that fits on fewer lines.
func TestNoTextStaysWrappedThatFitsOnFewerLines(test *testing.T) {
	drawing := gapsOfTwoKindsDrawing(bindingLabel)
	drawing.Messages = append(drawing.Messages, document.Message{From: "C", To: "B", Label: bindingLabel, New: false, Refused: false})
	room := LayOut(drawing, spaciousRoom).Width - 1
	laid := LayOut(drawing, room)
	if sparable := textsThatCouldTakeFewerLines(drawing, laid, room); laid.Width > room || len(sparable) != 0 {
		test.Errorf("the drawing is %d cells wide in a room of %d, the texts %q wrapped though they fit on fewer lines, want it to fit and none",
			laid.Width, room, sparable)
	}
}

// gapsOfTwoKindsDrawing is a drawing of three participants and two labels: the first two have names of one long word,
// so the gap between them is as wide as their boxes need, and the widest label stands there; the gap between the last
// two is as wide as the label that stands there, the second.
func gapsOfTwoKindsDrawing(binding string) document.Drawing {
	return document.Drawing{
		Participants: []document.Participant{
			{ID: "A", Name: oneWordName, Ours: false}, {ID: "B", Name: oneWordName, Ours: false}, {ID: "C", Name: "C", Ours: false},
		},
		Messages: []document.Message{{From: "A", To: "B", Label: longLabel, New: false, Refused: false}, {From: "B", To: "C", Label: binding, New: false, Refused: false}},
	}
}

// textsThatCouldTakeFewerLines are the texts of a drawing laid out, each as its lines read in one, that are wrapped and
// would still fit the room on one line fewer, each tried alone with the rest as laid.
func textsThatCouldTakeFewerLines(drawing document.Drawing, laid LaidDrawing, room int) []string {
	plan := newWrapPlan(drawing.Participants, drawing.Boxes, [][]document.Message{drawing.Messages})
	for place, participant := range laid.Participants {
		plan.names[place].lines = participant.Lines
	}
	for place, message := range laid.Messages {
		plan.labels[0][place].lines = message.Lines
	}
	sparable := []string{}
	for _, text := range plan.texts() {
		wrapped := text.lines
		for lineCount := len(wrapped) - 1; lineCount >= 1; lineCount-- {
			text.lines = wrapPieces(text.pieces, lineCount)
			if len(text.lines) < len(wrapped) {
				break
			}
		}
		if len(text.lines) < len(wrapped) && plan.width() <= room {
			sparable = append(sparable, strings.Join(wrapped, " "))
		}
		text.lines = wrapped
	}
	return sparable
}

// Where no room fits a drawing, a label that does not set its width stands on one line, wrapped for nothing: a word
// wider than the room sets the width, and the label beside it is not wrapped.
func TestALabelBesideAWordNoRoomFitsStandsOnOneLine(test *testing.T) {
	const beside = "a label that does not set the width"
	drawing := document.Drawing{
		Participants: []document.Participant{{ID: "A", Name: "A", Ours: false}, {ID: "B", Name: "B", Ours: false}},
		Messages: []document.Message{
			{From: "A", To: "B", Label: unbreakableLabel, New: false, Refused: false}, {From: "B", To: "A", Label: beside, New: false, Refused: false},
		},
	}
	const room = 20
	laid := LayOut(drawing, room)
	if laid.Width <= room || len(laid.Messages[1].Lines) != 1 {
		test.Errorf("the drawing is %d cells wide in a room of %d, the label beside the word on %d lines, want it wider and the label on one",
			laid.Width, room, len(laid.Messages[1].Lines))
	}
}

// A label of one long word is never broken: it stays on one line and the drawing stays wider than its room.
func TestAWordIsNeverBroken(test *testing.T) {
	drawing := document.Drawing{
		Participants: []document.Participant{{ID: "A", Name: "A", Ours: false}, {ID: "B", Name: "B", Ours: false}},
		Messages:     []document.Message{{From: "A", To: "B", Label: unbreakableLabel, New: false, Refused: false}},
	}
	const room = 20
	laid := LayOut(drawing, room)
	if len(laid.Messages[0].Lines) != 1 || laid.Messages[0].Lines[0] != unbreakableLabel || laid.Width <= room {
		test.Errorf("the label lies on %q in a drawing %d cells wide, want it whole on one line in one wider than %d", laid.Messages[0].Lines, laid.Width, room)
	}
}

// A label that is one URL, wider than its room, wraps after its slashes with nothing added at the break, and the
// drawing then fits.
func TestAPathBreaksAfterItsSlashesAndTheDrawingFits(test *testing.T) {
	drawing := drawingOfLabel(urlLabel)
	const room = 40
	laid := LayOut(drawing, room)
	lines := laid.Messages[0].Lines
	if strings.Join(lines, "") != urlLabel || laid.Width > room || len(lines) < 2 {
		test.Errorf("the label lies on %q in a drawing %d cells wide, want its pieces joined with nothing on several lines, within %d", lines, laid.Width, room)
	}
	for _, line := range lines[:len(lines)-1] {
		if !strings.HasSuffix(line, "/") {
			test.Errorf("the line %q of the label breaks away from a slash", line)
		}
	}
}

// A path whose pieces fit on one line stays on it, its pieces joined with nothing, its words with a space.
func TestAPathThatFitsStaysOnOneLine(test *testing.T) {
	const label = "GET /.well-known/payment-key"
	laid := LayOut(drawingOfLabel(label), spaciousRoom)
	if lines := laid.Messages[0].Lines; len(lines) != 1 || lines[0] != label {
		test.Errorf("the label lies on %q, want %q on one line", lines, label)
	}
}

// A text's pieces are its words, each further split after a run of slashes: a run stays with the piece before it, a
// leading run with the piece after it, and a word with no slash is one piece.
func TestAWordSplitsAfterItsRunsOfSlashes(test *testing.T) {
	cases := []struct {
		name  string
		words string
		want  []string
	}{
		{name: "a URL", words: urlLabel, want: []string{"http://", "169.254.169.254/", "latest/", "meta-data/", "iam/"}},
		{name: "a rooted path", words: "/reports/2026-q3", want: []string{"/reports/", "2026-q3"}},
		{name: "a verb and a hidden path", words: "GET /.well-known/payment-key", want: []string{"GET", "/.well-known/", "payment-key"}},
		{name: "a word with no slash", words: "plain words", want: []string{"plain", "words"}},
		{name: "a bare run of slashes", words: "a // b", want: []string{"a", "//", "b"}},
		{name: "a word of slashes alone", words: "///", want: []string{"///"}},
		{name: "a Cyrillic path", words: "ключ лежит тут: /ключи/облака", want: []string{"ключ", "лежит", "тут:", "/ключи/", "облака"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := pieceTexts(piecesOf(testCase.words)); !slices.Equal(got, testCase.want) {
				test.Errorf("the pieces of %q are %q, want %q", testCase.words, got, testCase.want)
			}
		})
	}
}

// drawingOfLabel is a drawing of two participants and one message between them, of a label.
func drawingOfLabel(label string) document.Drawing {
	return document.Drawing{
		Participants: []document.Participant{{ID: "A", Name: "A", Ours: false}, {ID: "B", Name: "B", Ours: false}},
		Messages:     []document.Message{{From: "A", To: "B", Label: label, New: false, Refused: false}},
	}
}

// pieceTexts are the texts of pieces, in order.
func pieceTexts(pieces []piece) []string {
	texts := make([]string, 0, len(pieces))
	for _, next := range pieces {
		texts = append(texts, next.text)
	}
	return texts
}

// A name wraps like a label, and every box is as tall as the tallest name, a shorter name on its first lines.
func TestAWrappedNameMakesEveryBoxAsTall(test *testing.T) {
	drawing := document.Drawing{
		Participants: []document.Participant{{ID: "G", Name: longName, Ours: false}, {ID: "B", Name: "Bank", Ours: false}},
		Messages:     nil,
	}
	const room = 30
	laid := LayOut(drawing, room)
	if len(laid.Participants[0].Lines) < 2 || laid.BoxRows != len(laid.Participants[0].Lines) || len(laid.Participants[1].Lines) != 1 || laid.Width > room {
		test.Errorf("the names take %d and %d lines in %d box rows and %d cells, want the first on several, every box as tall, within %d",
			len(laid.Participants[0].Lines), len(laid.Participants[1].Lines), laid.BoxRows, laid.Width, room)
	}
}

// Variants of alike participants wrap together on one grid: each participant keeps one column in every variant, every
// variant is as wide as the grid, and a label of the one variant wraps to the room of the comparison's one variant.
func TestVariantsOfAlikeParticipantsWrapTogetherOnOneGrid(test *testing.T) {
	participants := []document.Participant{{ID: "A", Name: "A", Ours: false}, {ID: "B", Name: "B", Ours: false}}
	variants := []document.Variant{
		{Title: "First", Drawing: document.Drawing{Participants: participants, Messages: []document.Message{{From: "A", To: "B", Label: "ask", New: false, Refused: false}}}},
		{Title: "Second", Drawing: document.Drawing{Participants: participants, Messages: []document.Message{{From: "A", To: "B", Label: longLabel, New: false, Refused: false}}}},
	}
	_, spacious := LayOutVariants(variants, spaciousRoom)
	room := spacious - 1
	laid, width := LayOutVariants(variants, room)
	first, second := laid[0], laid[1]
	for place := range first.Participants {
		if first.Participants[place].Column != second.Participants[place].Column {
			test.Errorf("participant %d stands at column %d in the first variant and %d in the second, want one",
				place, first.Participants[place].Column, second.Participants[place].Column)
		}
	}
	if first.Width != width || second.Width != width || width > room || len(second.Messages[0].Lines) < 2 {
		test.Errorf("the variants are %d and %d cells wide, the comparison %d, the second's label on %d lines, want all alike, within %d, and the label wrapped",
			first.Width, second.Width, width, len(second.Messages[0].Lines), room)
	}
}

// Variants of alike participants in alike boxes share one grid, their boxes' frames standing alike in each.
func TestVariantsOfAlikeBoxesShareTheirFrames(test *testing.T) {
	const (
		box  = "box Agent\nparticipant A\nparticipant B\nend\n"
		name = "Agent"
	)
	comparison := composedComparison(test, comparisonOf(box+"A->>C: ask", box+"A->>C: "+longLabel))
	laid, _ := LayOutVariants(comparison.Variants, spaciousRoom)
	first, second := laid[0], laid[1]
	if len(first.Frames) != 1 || first.Frames[0].Name != name || !slices.Equal(first.Frames, second.Frames) ||
		first.Participants[2].Column != second.Participants[2].Column {
		test.Errorf("the variants' frames are %+v and %+v, the last lifelines at %d and %d, want the one frame %q in both and one column",
			first.Frames, second.Frames, first.Participants[2].Column, second.Participants[2].Column, name)
	}
}

// Variants whose participants differ only in the box round them are laid out each alone, each with its own frames.
func TestVariantsOfUnlikeBoxesAreLaidOutAlone(test *testing.T) {
	comparison := composedComparison(test, comparisonOf("box Agent\nparticipant A\nend\nA->>B: ask", "A->>B: ask"))
	laid, _ := LayOutVariants(comparison.Variants, spaciousRoom)
	if len(laid[0].Frames) != 1 || len(laid[1].Frames) != 0 {
		test.Errorf("the variants draw %d and %d frames, want the first's one and none in the second", len(laid[0].Frames), len(laid[1].Frames))
	}
}

// The participants of a diagram, the middle two in a box, between two that stand in none
const boxedBetween = "participant Before\nbox Agent\nparticipant LLM\nparticipant Wrapper\nend\nparticipant After\n"

// A box's frame stands its padding round the boxes of its participants, and a participant's box beside it keeps the air
// from the frame that it keeps from a box.
func TestTheFrameOfABoxStandsRoundItsParticipantsAndKeepsItsNeighboursAir(test *testing.T) {
	diagram := laidDiagram(test, boxedBetween)
	if len(diagram.Frames) != 1 {
		test.Fatalf("the diagram of %q draws %d frames, want one", boxedBetween, len(diagram.Frames))
	}
	frame, before, first, last, after := diagram.Frames[0], diagram.Participants[0], diagram.Participants[1], diagram.Participants[2], diagram.Participants[3]
	frameRight := frame.Left + frame.Width - 1
	paddingLeft, paddingRight := leftEdge(first)-frame.Left-1, frameRight-rightEdge(last)-1
	airBefore, airAfter := frame.Left-rightEdge(before)-1, leftEdge(after)-frameRight-1
	if frame.Name != "Agent" || paddingLeft != look.DiagramFramePadding || paddingRight != look.DiagramFramePadding ||
		airBefore != look.DiagramBoxAir || airAfter != look.DiagramBoxAir {
		test.Errorf("the frame %q pads its boxes by %d and %d cells and stands %d and %d from its neighbours, want %q, %d each side and %d each side",
			frame.Name, paddingLeft, paddingRight, airBefore, airAfter, "Agent", look.DiagramFramePadding, look.DiagramBoxAir)
	}
}

// Two boxes side by side, of one name, are two frames, each round its own participants, the air between them.
func TestTwoBoxesOfOneNameSideBySideAreTwoFrames(test *testing.T) {
	const twoAgents = "box Agent\nparticipant A\nend\nbox Agent\nparticipant B\nend\n"
	diagram := laidDiagram(test, twoAgents)
	if len(diagram.Frames) != 2 {
		test.Fatalf("the diagram of %q draws %d frames, want two", twoAgents, len(diagram.Frames))
	}
	left, right := diagram.Frames[0], diagram.Frames[1]
	if air := right.Left - (left.Left + left.Width); left.First != "A" || right.First != "B" || air != look.DiagramBoxAir {
		test.Errorf("the frames hold %q and %q, %d cells apart, want A and B, %d apart", left.First, right.First, air, look.DiagramBoxAir)
	}
}

// A box's name is never wrapped: where it is wider than the boxes of its participants, its frame widens to the right
// to hold it whole in its top edge, clear of both corners by the edge's lead and the air, in the narrowest room too,
// the frame keeping the diagram's margin and its right neighbour its air.
func TestTheNameOfABoxWidensItsFrameAndIsNeverWrapped(test *testing.T) {
	const name = "A box named by many words"
	drawing := composedDiagram(test, "box "+name+"\nparticipant A\nend\nparticipant B\n").Drawing
	diagram := LayOut(drawing, narrowestRoom)
	frame, after := diagram.Frames[0], diagram.Participants[1]
	frameRight, nameEnd := frame.Left+frame.Width-1, frame.NameColumn+look.CellsOf(name)-1
	clearance := look.DiagramFrameNameLead + look.DiagramFrameNameAir
	if frame.Left != look.DiagramMargin || frame.NameColumn-frame.Left-1 != clearance || frameRight-nameEnd-1 < clearance ||
		leftEdge(after)-frameRight-1 != look.DiagramBoxAir {
		test.Errorf("the frame stands from %d to %d, its name from %d to %d, its neighbour from %d, want it at the margin %d, the name %d clear of each corner, the neighbour %d past it",
			frame.Left, frameRight, frame.NameColumn, nameEnd, leftEdge(after), look.DiagramMargin, clearance, look.DiagramBoxAir)
	}
}

// Variants whose participants differ are laid out each alone, the comparison as wide as the widest.
func TestVariantsOfUnlikeParticipantsAreLaidOutAlone(test *testing.T) {
	comparison := composedComparison(test, comparisonOf("A->>B: ask", "A->>C: "+longLabel))
	laid, width := LayOutVariants(comparison.Variants, spaciousRoom)
	if laid[0].Width >= laid[1].Width || width != laid[1].Width {
		test.Errorf("the variants are %d and %d cells wide, the comparison %d, want each its own and the comparison the widest",
			laid[0].Width, laid[1].Width, width)
	}
}

// composedDiagram is the diagram a post of the participants and messages written composes to, as its only block.
func composedDiagram(test *testing.T, written string) document.Diagram {
	test.Helper()
	body := "```mermaid\nsequenceDiagram\naccDescr: The diagram laid out.\n" + written + "```\n"
	blocks := postNamed(test, SiteOf(Prepare(withSamplePost(test, samplePostFields+"status: published\n---\n"+body)), publicOnTheDay()).Own.Posts, samplePostSlug).Blocks
	diagram, isDiagram := blocks[0].(document.Diagram)
	if !isDiagram {
		test.Fatalf("the post %q composes to %#v, want a diagram", body, blocks)
	}
	return diagram
}

// laidDiagram is the diagram a post of the participants and messages written composes to, laid out in a room that
// wraps nothing.
func laidDiagram(test *testing.T, written string) LaidDrawing {
	test.Helper()
	return LayOut(composedDiagram(test, written).Drawing, spaciousRoom)
}

// leftEdge is the first cell of a participant's box, as the layout places a box.
func leftEdge(participant LaidParticipant) int {
	return participant.Column - participant.Box/boxHalves
}

// rightEdge is the last cell of a participant's box.
func rightEdge(participant LaidParticipant) int {
	return leftEdge(participant) + participant.Box - 1
}
