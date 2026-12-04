package compose

import (
	"slices"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// DiagramMarkKind is what a cell of a diagram or a chart drawn in box marks shows, which each face colours its own way.
type DiagramMarkKind int

const (
	// The zero kind names none
	_ DiagramMarkKind = iota
	// MarkBlank is a cell nothing is drawn in
	MarkBlank
	// MarkBox is a mark of a participant's or a part's box
	MarkBox
	// MarkLifeline is a mark of a lifeline running down from its box
	MarkLifeline
	// MarkArrow is a mark of a message's or an edge's arrow, its head among them
	MarkArrow
	// MarkName is a letter of a participant's or a part's name
	MarkName
	// MarkLabel is a letter of a message's or an edge's label
	MarkLabel
	// MarkFrame is a mark of a box's frame, or a letter of the box's name set into the frame's top edge
	MarkFrame
)

// DiagramMark is a cell of a diagram drawn in box marks: its glyph, a grapheme cluster as a terminal draws it in one
// place, what it shows, whether it is of a message new in its picture or of one that is a refusal, and whether it is of
// the box of the participant that is ours.
type DiagramMark struct {
	Glyph   string
	Kind    DiagramMarkKind
	New     bool
	Refused bool
	Ours    bool
}

// DiagramMarkRow is a row of a diagram's cells, as wide as its layout.
type DiagramMarkRow []DiagramMark

// MarkedDrawing is a diagram or a chart laid out for a room as a terminal draws it: the cells it takes across, wider
// than the room where no wrapping brought it there, and its box marks.
type MarkedDrawing struct {
	Width int
	Marks []DiagramMarkRow
}

// MarkedDiagram is a diagram's drawing laid out for a room in box marks.
func MarkedDiagram(drawing document.Drawing, room int) MarkedDrawing {
	laid := LayOut(drawing, room)
	return MarkedDrawing{Width: laid.Width, Marks: DiagramMarks(laid)}
}

// MarkedChart is a chart laid out for a room in box marks.
func MarkedChart(chart document.Chart, room int) MarkedDrawing {
	laid := LayOutChart(chart, room)
	return MarkedDrawing{Width: laid.Width, Marks: ChartMarks(laid)}
}

// coveredGlyph is the glyph of a cell a wide glyph before it covers: none, so a face writing a row's glyphs one after
// another writes the wide one in its cells
const coveredGlyph = ""

// What a cell nothing is drawn in holds
const blankGlyph = " "

// A name shorter than its box's rows stands in them with half the rows it leaves above it and half below, whole rows,
// the odd one below; in a chart's box, wider than its name, the same across, the odd cell after it
const nameCentreHalves = 2

// DiagramMarks is a drawing, a diagram's or a comparison's variant's, drawn in box marks on its layout, row by row, as
// a terminal draws it: the participants' boxes on a top row, the rows their names take and a bottom row, inside the
// frames of the drawing's boxes, where any, which take a row above them and one under them; each message on a row for
// each line of its label then its arrow's row, or two where it goes to itself, its loop out and back; and a row of
// lifelines at the foot. A wide glyph takes two cells, the second covered.
func DiagramMarks(laid LaidDrawing) []DiagramMarkRow {
	columns := map[string]int{}
	for _, participant := range laid.Participants {
		columns[participant.ID] = participant.Column
	}
	rows := boxMarkRowsOf(laid)
	for _, message := range laid.Messages {
		for _, line := range message.Lines {
			label := lifelineRow(laid)
			writeLetters(label, message.LabelColumn, line, DiagramMark{Glyph: blankGlyph, Kind: MarkLabel, New: message.New, Refused: message.Refused, Ours: false})
			rows = append(rows, label)
		}
		rows = append(rows, arrowRows(laid, message, columns[message.From], columns[message.To])...)
	}
	return append(rows, lifelineRow(laid))
}

// boxMarkRowsOf are the rows of the participants' boxes: each box's top, a row for each line the longest name takes,
// where each name's lines stand between its sides, centred in those rows, and each box's bottom, which its lifeline
// leaves at its column; round them, the frames of the drawing's boxes, the rows of a frame's top edge above them and of
// its bottom edge under them, which the lifelines run through.
func boxMarkRowsOf(laid LaidDrawing) []DiagramMarkRow {
	boxHeight := laid.BoxRows + boxSides*boxEdgeCells
	rows := blankRows(laid.Width, laid.FrameRows+boxHeight)
	for _, participant := range laid.Participants {
		box := GridBox{Left: participant.Column - leftReach(participant.Box), Top: laid.FrameRows, Width: participant.Box, Height: boxHeight}
		nameRow := box.Top + boxEdgeCells + (laid.BoxRows-len(participant.Lines))/nameCentreHalves
		drawBox(rows, box, participant.Ours, GridCell{Column: box.Left + boxEdgeCells, Row: nameRow}, participant.Lines)
		rows[len(rows)-boxEdgeCells][participant.Column] = withGlyph(boxMark(participant.Ours), look.BoxLifelineTee)
	}
	for range laid.FrameRows {
		rows = append(rows, lifelineRow(laid))
	}
	for _, frame := range laid.Frames {
		drawFrame(rows, frame, laid.Participants)
	}
	return rows
}

// drawFrame draws a box's frame from the first of the rows to the last, as a participant's box is drawn: its name set
// into its top edge, the air either side of it left blank, and a cross on its bottom edge where the lifeline of each
// participant from its first to its last runs through it.
func drawFrame(rows []DiagramMarkRow, frame LaidFrame, participants []LaidParticipant) {
	mark := DiagramMark{Glyph: blankGlyph, Kind: MarkFrame, New: false, Refused: false, Ours: false}
	top, bottom, left, right := 0, len(rows)-boxEdgeCells, frame.Left, frame.Left+frame.Width-boxEdgeCells
	drawAcross(rows[top], left, right, mark, look.BoxTopLeft, look.BoxAcross, look.BoxTopRight)
	drawAcross(rows[bottom], left, right, mark, look.BoxBottomLeft, look.BoxAcross, look.BoxBottomRight)
	for row := top + boxEdgeCells; row < bottom; row++ {
		rows[row][left], rows[row][right] = withGlyph(mark, look.BoxDown), withGlyph(mark, look.BoxDown)
	}
	nameEnd := frame.NameColumn + look.CellsOf(frame.Name)
	for cell := frame.NameColumn - look.DiagramFrameNameAir; cell < nameEnd+look.DiagramFrameNameAir; cell++ {
		rows[top][cell] = blankMark()
	}
	writeLetters(rows[top], frame.NameColumn, frame.Name, mark)
	for _, participant := range participants[placeAcross(participants, frame.First) : placeAcross(participants, frame.Last)+1] {
		rows[bottom][participant.Column] = withGlyph(mark, look.BoxLifelineCrosses)
	}
}

// placeAcross is the place across of the participant of an id.
func placeAcross(participants []LaidParticipant, id string) int {
	return slices.IndexFunc(participants, func(participant LaidParticipant) bool { return participant.ID == id })
}

// drawBox draws a box of a diagram or a chart, its top and bottom edges across and its sides down, the one that is ours
// marked so, and its name's lines inside it, one under another from a cell.
func drawBox(rows []DiagramMarkRow, box GridBox, ours bool, nameAt GridCell, lines []string) {
	mark := boxMark(ours)
	left, right, bottom := box.Left, box.Left+box.Width-boxEdgeCells, box.Top+box.Height-boxEdgeCells
	drawAcross(rows[box.Top], left, right, mark, look.BoxTopLeft, look.BoxAcross, look.BoxTopRight)
	drawAcross(rows[bottom], left, right, mark, look.BoxBottomLeft, look.BoxAcross, look.BoxBottomRight)
	for row := box.Top + boxEdgeCells; row < bottom; row++ {
		rows[row][left], rows[row][right] = withGlyph(mark, look.BoxDown), withGlyph(mark, look.BoxDown)
	}
	for index, line := range lines {
		writeLetters(rows[nameAt.Row+index], nameAt.Column, line, DiagramMark{Glyph: blankGlyph, Kind: MarkName, New: false, Refused: false, Ours: false})
	}
}

// boxMark is a mark of a box, of the participant or the part that is ours where it is.
func boxMark(ours bool) DiagramMark {
	return DiagramMark{Glyph: blankGlyph, Kind: MarkBox, New: false, Refused: false, Ours: ours}
}

// blankRows are rows of cells nothing is drawn in, as many as asked.
func blankRows(width, count int) []DiagramMarkRow {
	rows := make([]DiagramMarkRow, 0, count)
	for range count {
		rows = append(rows, blankRow(width))
	}
	return rows
}

// arrowRows are the rows of a message's arrow, by its two participants' columns: one from the sender's lifeline to the
// receiver's, leaving the one by its tee and coming to the other's in its head, over every lifeline between; or, for a
// message to itself, two of a loop out of its lifeline to as far past its label's start as the token says and back.
func arrowRows(laid LaidDrawing, message LaidMessage, from, to int) []DiagramMarkRow {
	mark := DiagramMark{Glyph: blankGlyph, Kind: MarkArrow, New: message.New, Refused: message.Refused, Ours: false}
	arrow := lifelineRow(laid)
	switch {
	case from == to:
		back, loopEnd := lifelineRow(laid), message.LabelColumn+look.DiagramSelfRoom
		drawAcross(arrow, from, loopEnd, mark, look.ArrowLeavesRight, look.BoxAcross, look.BoxTopRight)
		drawAcross(back, from, loopEnd, mark, look.ArrowHeadLeft, look.BoxAcross, look.BoxBottomRight)
		return []DiagramMarkRow{arrow, back}
	case from < to:
		drawAcross(arrow, from, to, mark, look.ArrowLeavesRight, look.BoxAcross, look.ArrowHeadRight)
	default:
		drawAcross(arrow, to, from, mark, look.ArrowHeadLeft, look.BoxAcross, look.ArrowLeavesLeft)
	}
	return []DiagramMarkRow{arrow}
}

// drawAcross draws a mark's line across a row from one cell to another: its first glyph, its line between, its last.
func drawAcross(row DiagramMarkRow, first, last int, mark DiagramMark, opening, between, closing string) {
	row[first] = withGlyph(mark, opening)
	for cell := first + 1; cell < last; cell++ {
		row[cell] = withGlyph(mark, between)
	}
	row[last] = withGlyph(mark, closing)
}

// writeLetters writes words into a row from a cell, each grapheme cluster a mark of the kind given, cut and counted as
// the layout measured the words: a wide one taking two cells, the second covered, and one that takes no cell, which a
// terminal draws in none, left out.
func writeLetters(row DiagramMarkRow, start int, words string, mark DiagramMark) {
	cell := start
	for _, cluster := range look.ClustersOf(words) {
		if cluster.Cells == 0 {
			continue
		}
		row[cell] = withGlyph(mark, cluster.Text)
		past := cell + cluster.Cells
		for covered := cell + 1; covered < past; covered++ {
			row[covered] = withGlyph(mark, coveredGlyph)
		}
		cell = past
	}
}

// lifelineRow is a row of a drawing's lifelines alone, each at its participant's column.
func lifelineRow(laid LaidDrawing) DiagramMarkRow {
	row := blankRow(laid.Width)
	for _, participant := range laid.Participants {
		row[participant.Column] = DiagramMark{Glyph: look.BoxDown, Kind: MarkLifeline, New: false, Refused: false, Ours: false}
	}
	return row
}

// blankRow is a row of cells nothing is drawn in.
func blankRow(width int) DiagramMarkRow {
	row := make(DiagramMarkRow, width)
	for cell := range row {
		row[cell] = blankMark()
	}
	return row
}

// blankMark is a cell nothing is drawn in.
func blankMark() DiagramMark {
	return DiagramMark{Glyph: blankGlyph, Kind: MarkBlank, New: false, Refused: false, Ours: false}
}

// withGlyph is a mark with another glyph.
func withGlyph(mark DiagramMark, glyph string) DiagramMark {
	mark.Glyph = glyph
	return mark
}
