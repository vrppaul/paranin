package compose

import (
	"github.com/vrppaul/paranin/internal/look"
)

// ChartMarks is a chart drawn in box marks on its layout, row by row, as a terminal draws it: each part's box and its
// name inside, as a diagram's; each edge's stroke, leaving its box by a tee of the box's edge, turning by a box's
// corners and coming to the box it reaches in its head; and each label. A wide glyph takes two cells, the second
// covered.
func ChartMarks(laid LaidChart) []DiagramMarkRow {
	rows := blankRows(laid.Width, laid.Height)
	for _, part := range laid.Parts {
		drawBox(rows, part.Box, part.Ours, part.NameAt, part.Lines)
	}
	for _, edge := range laid.Edges {
		drawStroke(rows, edge.Path)
		for index, line := range edge.Lines {
			writeLetters(rows[edge.LabelAt.Row+index], edge.LabelAt.Column, line, DiagramMark{Glyph: blankGlyph, Kind: MarkLabel, New: false, Refused: false, Ours: false})
		}
	}
	return rows
}

// drawStroke draws an edge's stroke along its path: a tee where it leaves its box's edge, its line across or down
// between the cells it turns at, a corner at each turn, and its head in the cell before the box's edge it reaches,
// which it leaves as the box drew it.
func drawStroke(rows []DiagramMarkRow, path []GridCell) {
	mark := DiagramMark{Glyph: blankGlyph, Kind: MarkArrow, New: false, Refused: false, Ours: false}
	for index := 1; index < len(path); index++ {
		from, to := path[index-1], path[index]
		direction := DirectionBetween(from, to)
		// a stroke goes straight, so the cells it crosses are as many as its one length that is not nought
		span := max(to.Column-from.Column, from.Column-to.Column, to.Row-from.Row, from.Row-to.Row)
		for offset := 1; offset < span; offset++ {
			rows[from.Row+offset*direction.Down][from.Column+offset*direction.Across] = withGlyph(mark, lineGlyph(direction))
		}
		if index < len(path)-1 {
			rows[to.Row][to.Column] = withGlyph(mark, cornerGlyph(direction, DirectionBetween(to, path[index+1])))
		}
	}
	leaves, last := path[0], len(path)-1
	rows[leaves.Row][leaves.Column] = withGlyph(mark, teeGlyph(DirectionBetween(leaves, path[1])))
	arrival := DirectionBetween(path[last-1], path[last])
	rows[path[last].Row-arrival.Down][path[last].Column-arrival.Across] = withGlyph(mark, headGlyph(arrival))
}

// The ways a stroke goes, a cell right or left, a row down or up
const (
	goingRight = 1
	goingLeft  = -1
	goingDown  = 1
	goingUp    = -1
)

// lineGlyph is the glyph of a stroke's line going a way: across or down.
func lineGlyph(direction Direction) string {
	if direction.Down != 0 {
		return look.BoxDown
	}
	return look.BoxAcross
}

// teeGlyph is the tee of a box's edge a stroke leaves it by, going a way: by its right side, its left, or its bottom,
// since no stroke of a chart leaves a box by its top.
func teeGlyph(direction Direction) string {
	switch direction.Across {
	case goingRight:
		return look.ArrowLeavesRight
	case goingLeft:
		return look.ArrowLeavesLeft
	}
	return look.ArrowLeavesDown
}

// headGlyph is the head of a stroke arriving going a way, which points it.
func headGlyph(direction Direction) string {
	switch {
	case direction.Across == goingRight:
		return look.ArrowHeadRight
	case direction.Across == goingLeft:
		return look.ArrowHeadLeft
	case direction.Down == goingDown:
		return look.ArrowHeadDown
	}
	return look.ArrowHeadUp
}

// cornerGlyph is the glyph of a stroke's turn, by the way it comes and the way it goes on: the box's corner that joins
// the side it comes from to the side it goes to.
func cornerGlyph(coming, going Direction) string {
	switch {
	case (coming.Across == goingRight && going.Down == goingDown) || (coming.Down == goingUp && going.Across == goingLeft):
		return look.BoxTopRight
	case (coming.Across == goingLeft && going.Down == goingDown) || (coming.Down == goingUp && going.Across == goingRight):
		return look.BoxTopLeft
	case (coming.Across == goingRight && going.Down == goingUp) || (coming.Down == goingDown && going.Across == goingLeft):
		return look.BoxBottomRight
	}
	return look.BoxBottomLeft
}
