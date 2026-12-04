package compose

import (
	"github.com/vrppaul/paranin/internal/look"
)

// ChartMarks is a chart drawn in box marks on its layout, row by row, as a terminal draws it: each part's box, its
// corners and edges, and its name inside; each edge's stroke, leaving its box by a tee of the box's edge, turning by a
// box's corners and coming to the box it reaches in its head; and each label. A wide glyph takes two cells, the second
// covered.
func ChartMarks(laid LaidChart) []DiagramMarkRow {
	rows := make([]DiagramMarkRow, 0, laid.Height)
	for range laid.Height {
		rows = append(rows, blankRow(laid.Width))
	}
	for _, part := range laid.Parts {
		drawBox(rows, part)
	}
	for _, edge := range laid.Edges {
		drawStroke(rows, edge.Path)
		for index, line := range edge.Lines {
			writeLetters(rows[edge.LabelAt.Row+index], edge.LabelAt.Column, line, DiagramMark{Glyph: blankGlyph, Kind: MarkLabel, New: false, Ours: false})
		}
	}
	return rows
}

// drawBox draws a part's box, its top and bottom edges across and its sides down, and its name's lines inside it.
func drawBox(rows []DiagramMarkRow, part LaidPart) {
	mark := DiagramMark{Glyph: blankGlyph, Kind: MarkBox, New: false, Ours: part.Ours}
	box := part.Box
	left, right, bottom := box.Left, box.Left+box.Width-boxEdgeCells, box.Top+box.Height-boxEdgeCells
	drawAcross(rows[box.Top], left, right, mark, look.BoxTopLeft, look.BoxAcross, look.BoxTopRight)
	drawAcross(rows[bottom], left, right, mark, look.BoxBottomLeft, look.BoxAcross, look.BoxBottomRight)
	for row := box.Top + boxEdgeCells; row < bottom; row++ {
		rows[row][left], rows[row][right] = withGlyph(mark, look.BoxDown), withGlyph(mark, look.BoxDown)
	}
	for index, line := range part.Lines {
		writeLetters(rows[part.NameAt.Row+index], part.NameAt.Column, line, DiagramMark{Glyph: blankGlyph, Kind: MarkName, New: false, Ours: false})
	}
}

// drawStroke draws an edge's stroke along its path: a tee where it leaves its box's edge, its line across or down
// between the cells it turns at, a corner at each turn, and its head in the cell before the box's edge it reaches,
// which it leaves as the box drew it.
func drawStroke(rows []DiagramMarkRow, path []GridCell) {
	mark := DiagramMark{Glyph: blankGlyph, Kind: MarkArrow, New: false, Ours: false}
	for index := 1; index < len(path); index++ {
		from, to := path[index-1], path[index]
		step := StepBetween(from, to)
		// a stroke goes straight, so the cells it crosses are as many as its one length that is not nought
		span := max(to.Column-from.Column, from.Column-to.Column, to.Row-from.Row, from.Row-to.Row)
		for offset := 1; offset < span; offset++ {
			rows[from.Row+offset*step.Down][from.Column+offset*step.Across] = withGlyph(mark, lineGlyph(step))
		}
		if index < len(path)-1 {
			rows[to.Row][to.Column] = withGlyph(mark, cornerGlyph(step, StepBetween(to, path[index+1])))
		}
	}
	// a stroke leaves its box by the tee that opens its way, and its head points the way it arrives
	leaves, last := path[0], len(path)-1
	leaving := StepBetween(leaves, path[1])
	rows[leaves.Row][leaves.Column] = withGlyph(mark, directed(leaving, look.ArrowLeavesRight, look.ArrowLeavesLeft, look.ArrowLeavesDown, look.ArrowLeavesUp))
	arrival := StepBetween(path[last-1], path[last])
	head := directed(arrival, look.ArrowHeadRight, look.ArrowHeadLeft, look.ArrowHeadDown, look.ArrowHeadUp)
	rows[path[last].Row-arrival.Down][path[last].Column-arrival.Across] = withGlyph(mark, head)
}

// The steps a stroke takes, a cell right or left, a row down or up
const (
	stepRight = 1
	stepLeft  = -1
	stepDown  = 1
	stepUp    = -1
)

// lineGlyph is the glyph of a stroke's line going a way: across or down.
func lineGlyph(step Step) string {
	if step.Down != 0 {
		return look.BoxDown
	}
	return look.BoxAcross
}

// directed is the one of four glyphs that goes a way: right, left, down or up.
func directed(step Step, rightward, leftward, downward, upward string) string {
	switch {
	case step.Across == stepRight:
		return rightward
	case step.Across == stepLeft:
		return leftward
	case step.Down == stepDown:
		return downward
	}
	return upward
}

// cornerGlyph is the glyph of a stroke's turn, by the way it comes and the way it goes on: the box's corner that joins
// the side it comes from to the side it goes to.
func cornerGlyph(coming, going Step) string {
	switch {
	case (coming.Across == stepRight && going.Down == stepDown) || (coming.Down == stepUp && going.Across == stepLeft):
		return look.BoxTopRight
	case (coming.Across == stepLeft && going.Down == stepDown) || (coming.Down == stepUp && going.Across == stepRight):
		return look.BoxTopLeft
	case (coming.Across == stepRight && going.Down == stepUp) || (coming.Down == stepDown && going.Across == stepLeft):
		return look.BoxBottomRight
	}
	return look.BoxBottomLeft
}
