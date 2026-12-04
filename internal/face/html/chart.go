package html

import (
	"github.com/vrppaul/paranin/internal/compose"
)

// A box's last cell stands one before the cell its width reaches, across and down
const lastCellOffset = 1

// chartDrawing is a chart as the page draws it on the grid its layout gives: its size, its boxes and its edges.
type chartDrawing struct {
	width  string
	height string
	boxes  []drawnChartBox
	edges  []drawnEdge
}

// drawnChartBox is a part's box: where it starts across and down and how wide and tall it is, its name's lines, and
// whether the part is ours.
type drawnChartBox struct {
	left   string
	top    string
	width  string
	height string
	name   []drawnText
	ours   bool
}

// drawnEdge is an edge: its stroke's lines, its head, and its label's lines.
type drawnEdge struct {
	shaft []drawnLine
	head  drawnHead
	label []drawnText
}

// chartDrawingOf is a laid out chart as the page draws it, every place in ems from its layout's cells and rows: a box's
// edge, a stroke and the turn of a stroke in the middle of its cell, so a stroke leaves a box and its head reaches one
// on the box's edge.
func chartDrawingOf(laid compose.LaidChart) chartDrawing {
	drawing := chartDrawing{
		width: lengthInEms(cellsAcross(float64(laid.Width))), height: lengthInEms(rowsDown(float64(laid.Height))),
		boxes: make([]drawnChartBox, 0, len(laid.Parts)), edges: make([]drawnEdge, 0, len(laid.Edges)),
	}
	for _, part := range laid.Parts {
		drawing.boxes = append(drawing.boxes, drawnChartBoxOf(part))
	}
	for _, edge := range laid.Edges {
		drawing.edges = append(drawing.edges, drawnEdgeOf(edge))
	}
	return drawing
}

// drawnChartBoxOf is a part's box from the middle of its first cell to the middle of its last, across and down, and
// its name's lines one under another.
func drawnChartBoxOf(part compose.LaidPart) drawnChartBox {
	box := part.Box
	left, top := cellsAcross(float64(box.Left)+cellMiddle), rowsDown(float64(box.Top)+rowCentre)
	right, bottom := cellsAcross(float64(box.Left+box.Width-lastCellOffset)+cellMiddle), rowsDown(float64(box.Top+box.Height-lastCellOffset)+rowCentre)
	return drawnChartBox{
		left: lengthInEms(left), top: lengthInEms(top), width: lengthInEms(right - left), height: lengthInEms(bottom - top),
		name: drawnLinesOf(part.Lines, cellsAcross(float64(part.NameAt.Column)), float64(part.NameAt.Row)+rowCentre), ours: part.Ours,
	}
}

// drawnEdgeOf is an edge as the page draws it: a line from each cell its stroke turns at to the next, through their
// middles, its open head at the last, and its label's lines one under another.
func drawnEdgeOf(edge compose.LaidEdge) drawnEdge {
	shaft := make([]drawnLine, 0, len(edge.Path)-1)
	for index := 1; index < len(edge.Path); index++ {
		from, to := edge.Path[index-1], edge.Path[index]
		shaft = append(shaft, lineOf(cellMiddleAcross(from), cellMiddleDown(from), cellMiddleAcross(to), cellMiddleDown(to)))
	}
	last := len(edge.Path) - 1
	tip, way := edge.Path[last], compose.StepBetween(edge.Path[last-1], edge.Path[last])
	return drawnEdge{
		shaft: shaft, head: headOf(cellMiddleAcross(tip), cellMiddleDown(tip), way),
		label: drawnLinesOf(edge.Lines, cellsAcross(float64(edge.LabelAt.Column)), float64(edge.LabelAt.Row)+rowCentre),
	}
}

// cellMiddleAcross is where the middle of a cell stands across, in ems.
func cellMiddleAcross(cell compose.GridCell) float64 {
	return cellsAcross(float64(cell.Column) + cellMiddle)
}

// cellMiddleDown is where the middle of a cell stands down, in ems.
func cellMiddleDown(cell compose.GridCell) float64 {
	return rowsDown(float64(cell.Row) + rowCentre)
}
