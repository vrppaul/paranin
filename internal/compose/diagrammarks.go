package compose

import (
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// DiagramMarkKind is what a cell of a diagram drawn in box marks shows, which each face colours its own way.
type DiagramMarkKind int

const (
	// The zero kind names none
	_ DiagramMarkKind = iota
	// MarkBlank is a cell nothing is drawn in
	MarkBlank
	// MarkBox is a mark of a participant's box
	MarkBox
	// MarkLifeline is a mark of a lifeline running down from its box
	MarkLifeline
	// MarkArrow is a mark of a message's arrow, its head among them
	MarkArrow
	// MarkName is a letter of a participant's name
	MarkName
	// MarkLabel is a letter of a message's label
	MarkLabel
)

// DiagramMark is a cell of a diagram drawn in box marks: its glyph, a grapheme cluster as a terminal draws it in one
// place, what it shows, whether it is of a message new in its picture, and whether it is of the box of the participant
// that is ours.
type DiagramMark struct {
	Glyph string
	Kind  DiagramMarkKind
	New   bool
	Ours  bool
}

// DiagramMarkRow is a row of a diagram's cells, as wide as its layout.
type DiagramMarkRow []DiagramMark

// coveredGlyph is the glyph of a cell a wide glyph before it covers: none, so a face writing a row's glyphs one after
// another writes the wide one in its cells
const coveredGlyph = ""

// What a cell nothing is drawn in holds; and how far a box's last cell stands before the cell its width reaches, and
// its name after its first: its side's one cell
const (
	blankGlyph        = " "
	boxLastCellOffset = 1
)

// DiagramMarks is a drawing, a diagram's or a comparison's variant's, drawn in box marks on its layout, row by row, as
// a terminal draws it: the participants' boxes on three rows, each message on two, its label then its arrow, or on
// three where it goes to itself, its label then its loop out and back; and a row of lifelines at the foot. A wide
// glyph takes two cells, the second covered.
func DiagramMarks(drawing document.Drawing) []DiagramMarkRow {
	columns := map[string]int{}
	for _, participant := range drawing.Participants {
		columns[participant.ID] = participant.Column
	}
	rows := boxMarkRowsOf(drawing)
	for _, message := range drawing.Messages {
		label := lifelineRow(drawing)
		writeLetters(label, message.LabelColumn, message.Label, DiagramMark{Glyph: blankGlyph, Kind: MarkLabel, New: message.New, Ours: false})
		rows = append(rows, label)
		rows = append(rows, arrowRows(drawing, message, columns[message.From], columns[message.To])...)
	}
	return append(rows, lifelineRow(drawing))
}

// boxMarkRowsOf are the three rows of the participants' boxes: each box's top, its name between its sides, and its
// bottom, which its lifeline leaves at its column.
func boxMarkRowsOf(drawing document.Drawing) []DiagramMarkRow {
	top, middle, bottom := blankRow(drawing.Width), blankRow(drawing.Width), blankRow(drawing.Width)
	for _, participant := range drawing.Participants {
		left := participant.Column - leftReach(participant.Box)
		right := left + participant.Box - boxLastCellOffset
		mark := DiagramMark{Glyph: blankGlyph, Kind: MarkBox, New: false, Ours: participant.Ours}
		drawAcross(top, left, right, mark, look.BoxTopLeft, look.BoxAcross, look.BoxTopRight)
		drawAcross(bottom, left, right, mark, look.BoxBottomLeft, look.BoxAcross, look.BoxBottomRight)
		bottom[participant.Column] = withGlyph(mark, look.BoxLifelineTee)
		middle[left], middle[right] = withGlyph(mark, look.BoxDown), withGlyph(mark, look.BoxDown)
		writeLetters(middle, left+boxLastCellOffset, participant.Name, DiagramMark{Glyph: blankGlyph, Kind: MarkName, New: false, Ours: false})
	}
	return []DiagramMarkRow{top, middle, bottom}
}

// arrowRows are the rows of a message's arrow, by its two participants' columns: one from the sender's lifeline to the
// receiver's, leaving the one by its tee and coming to the other's in its head, over every lifeline between; or, for a
// message to itself, two of a loop out of its lifeline to as far past its label's start as the token says and back.
func arrowRows(drawing document.Drawing, message document.Message, from, to int) []DiagramMarkRow {
	mark := DiagramMark{Glyph: blankGlyph, Kind: MarkArrow, New: message.New, Ours: false}
	arrow := lifelineRow(drawing)
	switch {
	case from == to:
		back, loopEnd := lifelineRow(drawing), message.LabelColumn+look.DiagramSelfRoom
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
func lifelineRow(drawing document.Drawing) DiagramMarkRow {
	row := blankRow(drawing.Width)
	for _, participant := range drawing.Participants {
		row[participant.Column] = DiagramMark{Glyph: look.BoxDown, Kind: MarkLifeline, New: false, Ours: false}
	}
	return row
}

// blankRow is a row of cells nothing is drawn in.
func blankRow(width int) DiagramMarkRow {
	row := make(DiagramMarkRow, width)
	for cell := range row {
		row[cell] = DiagramMark{Glyph: blankGlyph, Kind: MarkBlank, New: false, Ours: false}
	}
	return row
}

// withGlyph is a mark with another glyph.
func withGlyph(mark DiagramMark, glyph string) DiagramMark {
	mark.Glyph = glyph
	return mark
}
