package compose

import (
	"cmp"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// LaidChart is a chart laid out on a grid of cells for the room a face has: where each box, stroke and label stands,
// each name and label wrapped to lines, and the cells across and the rows down the whole takes, its margins among
// them. Its parts stand in a row where the row fits the room, wrapped, and one under another where it does not; a chart
// no wrapping brings into its room is wider than it, which a face stands in for or lets scroll.
type LaidChart struct {
	Parts  []LaidPart
	Edges  []LaidEdge
	Width  int
	Height int
}

// GridCell is a cell of a drawing's grid: its column across and its row down, each counted from nought.
type GridCell struct {
	Column int
	Row    int
}

// GridBox is a box on a drawing's grid: the cell of its top left corner, and the cells across and the rows down it
// takes, its edge's among them.
type GridBox struct {
	Left   int
	Top    int
	Width  int
	Height int
}

// LaidPart is a part at its place on the grid: its box, and its name wrapped to lines, one under another from the cell
// of the first line's first letter, the block of them centred in the box.
type LaidPart struct {
	document.ChartPart
	Box    GridBox
	NameAt GridCell
	Lines  []string
}

// LaidEdge is an edge at its place on the grid: the cells its stroke turns at, from the cell of the edge of the box it
// leaves to the cell of the edge of the box its head reaches, each straight across or down from the one before; and its
// label wrapped to lines, one under another from the cell of the first line's first letter, one line at least.
type LaidEdge struct {
	document.ChartEdge
	Path    []GridCell
	LabelAt GridCell
	Lines   []string
}

// Direction is the way a stroke goes from one cell of its path towards the next: a cell across, right or left, or a row
// down, down or up.
type Direction struct {
	Across int
	Down   int
}

// DirectionBetween is the way a stroke goes from one cell of its path towards the next, straight across or down.
func DirectionBetween(from, to GridCell) Direction {
	return Direction{Across: cmp.Compare(to.Column, from.Column), Down: cmp.Compare(to.Row, from.Row)}
}

// A box's edge takes a cell on either side across and a row on either side down, so its sides take two of each; its
// corner is a cell of its edge
const (
	boxEdgeCells = 1
	boxSides     = 2
)

// A stroke's glyphs each take a cell: an arrow's head, a leg leaving or entering a box, and the turn of a loop
const (
	headCells = 1
	legCells  = 1
	turnCells = 1
)

// Where the first stroke leaves or enters the bottom of a box, its corner and the air past it in from its left edge;
// and how far apart two strokes do, a leg's cell and the air between them
const (
	portInset = boxEdgeCells + look.ChartPortAir
	portGap   = legCells + look.ChartLegAir
)

// The cells an arrow across takes past its label's end: the air, then its head
const headRoom = look.ChartHeadAir + headCells

// The rows a loop takes, out and back: under its box in a row, its legs and its turn; beside it in a column, the two
// rows of its box it leaves and comes back by
const loopRows = 2

// The legs a loop under its box in a row leaves and enters the box's bottom by, out and back
const loopLegs = 2

// The rows an arrow down between two boxes of a column takes at least: its line and its head
const arrowLeastRows = 2

// The rows the return's legs take under the boxes of a row at least: the row of the head and the row it turns on
const returnLegRows = 2

// The cells the return takes left of the boxes of a column: the lane it runs up, and its head's
const returnLaneCells = 2

// The strokes that leave or enter the top or the bottom of a box in a column, at its inset: the arrows down
const columnPorts = 1

// The place among a chart's edges of none
const noEdge = -1

// LayOutChart lays a chart out in a room of cells: its parts in a row, wrapped as little as the room asks, where that
// fits the room; else one under another, wrapped as little as the room asks.
func LayOutChart(chart document.Chart, room int) LaidChart {
	row := newChartPlan(chart, false)
	wrapToRoom(&row, room)
	if laid := row.layOut(); laid.Width <= room {
		return laid
	}
	column := newChartPlan(chart, true)
	wrapToRoom(&column, room)
	return column.layOut()
}

// chartPlan is how a chart's names and labels are wrapped and whether its parts stand one under another, over the
// parts and edges they belong to.
type chartPlan struct {
	stacked bool
	parts   []plannedPart
	edges   []plannedEdge
	// back is the place among the edges of the return from the last part to the first; noEdge where none
	back int
}

// plannedPart is a part and its name as the plan wraps it, with the places among the edges of its loop and its step
// to the next part, noEdge where it has none.
type plannedPart struct {
	part document.ChartPart
	name wrappedText
	loop int
	step int
}

// plannedEdge is an edge, the places along the chain of the parts it leaves and reaches, and its label as the plan
// wraps it.
type plannedEdge struct {
	edge  document.ChartEdge
	from  int
	to    int
	label wrappedText
}

// newChartPlan is a plan that wraps nothing, each text on one line, its parts in a row or one under another, each part
// knowing the places among the edges of its loop and its step, and the plan the return's.
func newChartPlan(chart document.Chart, stacked bool) chartPlan {
	plan := chartPlan{stacked: stacked, parts: make([]plannedPart, 0, len(chart.Parts)), edges: make([]plannedEdge, 0, len(chart.Edges)), back: noEdge}
	places := map[string]int{}
	for place, part := range chart.Parts {
		places[part.ID] = place
		plan.parts = append(plan.parts, plannedPart{part: part, name: unwrapped(part.Name), loop: noEdge, step: noEdge})
	}
	for _, edge := range chart.Edges {
		from, knowsFrom := places[edge.From]
		to, knowsTo := places[edge.To]
		if !knowsFrom || !knowsTo {
			// the load refuses an edge naming a part no line declared, so none is left out here
			continue
		}
		place := len(plan.edges)
		switch edge.Kind {
		case document.ChartStep:
			plan.parts[from].step = place
		case document.ChartLoop:
			plan.parts[from].loop = place
		case document.ChartReturn:
			plan.back = place
		}
		plan.edges = append(plan.edges, plannedEdge{edge: edge, from: from, to: to, label: unwrapped(edge.Label)})
	}
	return plan
}

// texts are the plan's texts, the names then the labels, as pointers into the plan, so that a step changes the one it
// picks in place.
func (plan *chartPlan) texts() []*wrappedText {
	texts := make([]*wrappedText, 0, len(plan.parts)+len(plan.edges))
	for place := range plan.parts {
		texts = append(texts, &plan.parts[place].name)
	}
	for place := range plan.edges {
		texts = append(texts, &plan.edges[place].label)
	}
	return texts
}

// width is the cells the chart takes as the plan wraps it.
func (plan *chartPlan) width() int {
	return plan.layOut().Width
}

// layOut lays the chart out as the plan wraps it, in a row or one under another; a chart of no part takes no cells.
func (plan *chartPlan) layOut() LaidChart {
	if len(plan.parts) == 0 {
		return LaidChart{Parts: nil, Edges: nil, Width: 0, Height: 0}
	}
	if plan.stacked {
		return plan.layOutColumn()
	}
	return plan.layOutRow()
}

// layOutRow lays the parts out in a row, every box as tall as the longest name, each step's arrow across the gap from
// a box's right edge to the next box's left on one row, its label over it, the boxes standing low enough for the
// longest label; each loop under its box, its label beside it; and the return under them all, from the last box's
// bottom to the first's, its label under it.
func (plan *chartPlan) layOutRow() LaidChart {
	nameRows, labelRows, underRows := 1, 0, 0
	for _, planned := range plan.parts {
		nameRows = max(nameRows, len(planned.name.lines))
		if planned.step != noEdge {
			labelRows = max(labelRows, len(plan.edges[planned.step].label.lines))
		}
		if planned.loop != noEdge {
			underRows = max(underRows, loopRows, len(plan.edges[planned.loop].label.lines))
		}
	}
	arrowOffset := boxEdgeCells + (nameRows-1)/nameCentreHalves
	top := max(0, labelRows-arrowOffset)
	parts := make([]LaidPart, 0, len(plan.parts))
	left := look.DiagramMargin
	for place, planned := range plan.parts {
		box := GridBox{Left: left, Top: top, Width: chartBoxWidth(planned.name.lines, plan.portCount(place)), Height: nameRows + boxSides*boxEdgeCells}
		parts = append(parts, laidPartIn(planned, box))
		left = box.Left + box.Width + plan.gapAfter(place, box)
	}
	bottom := top + nameRows + boxEdgeCells
	edges := make([]LaidEdge, 0, len(plan.edges))
	for _, planned := range plan.edges {
		from, to := parts[planned.from].Box, parts[planned.to].Box
		switch planned.edge.Kind {
		case document.ChartStep:
			edges = append(edges, rowStep(planned, from, to, top+arrowOffset))
		case document.ChartLoop:
			edges = append(edges, rowLoop(planned, plan.portsOf(planned.from, from), bottom))
		case document.ChartReturn:
			outLeg, inLeg := plan.portsOf(planned.from, from).returnLeg, plan.portsOf(planned.to, to).returnLeg
			edges = append(edges, rowReturn(planned, outLeg, inLeg, bottom, bottom+returnLegRows+underRows))
		}
	}
	return laidChartOf(parts, edges)
}

// bottomPorts are the columns at which strokes leave or enter the bottom of a box in a row: the return's leg, on the
// first and the last box where the chart draws a return, then a loop's leg out and its leg back, each a gap past the
// one before.
type bottomPorts struct {
	returnLeg int
	loopOut   int
	loopBack  int
}

// portsOf are the columns at which strokes leave or enter the bottom of a part's box in a row, by its place along the
// chain.
func (plan *chartPlan) portsOf(place int, box GridBox) bottomPorts {
	first := box.Left + portInset
	loopOut := first
	if plan.holdsReturnLeg(place) {
		loopOut += portGap
	}
	return bottomPorts{returnLeg: first, loopOut: loopOut, loopBack: loopOut + portGap}
}

// holdsReturnLeg is whether a part's box holds a leg of the return, by its place along the chain: the first's and the
// last's, where the chart draws one.
func (plan *chartPlan) holdsReturnLeg(place int) bool {
	return plan.back != noEdge && (place == 0 || place == len(plan.parts)-1)
}

// portCount is how many strokes leave or enter the bottom of a part's box in a row, by its place along the chain: the
// return's leg, and a loop's two.
func (plan *chartPlan) portCount(place int) int {
	count := 0
	if plan.holdsReturnLeg(place) {
		count++
	}
	if plan.parts[place].loop != noEdge {
		count += loopLegs
	}
	return count
}

// gapAfter is the cells between a part's box in a row and the next box: the arrow across, its label's air, its label
// and its head's room, the label none where no step joins the two; and at least as far as the label of a loop under the
// box reaches past it, then the air before the next box.
func (plan *chartPlan) gapAfter(place int, box GridBox) int {
	planned := plan.parts[place]
	gap := look.ChartLabelAir + headRoom
	if planned.step != noEdge {
		gap += widestCells(plan.edges[planned.step].label.lines)
	}
	if planned.loop != noEdge {
		labelEnd := plan.portsOf(place, box).loopBack + legCells + look.ChartLabelAir + widestCells(plan.edges[planned.loop].label.lines)
		gap = max(gap, labelEnd-(box.Left+box.Width)+look.ChartLabelAir)
	}
	return gap
}

// rowStep is a step in a row: an arrow from the right edge of the box it leaves to the left edge of the next, on the
// arrows' row, its label over it, its last line on the row above the arrow's.
func rowStep(planned plannedEdge, from, to GridBox, arrowRow int) LaidEdge {
	leaves := GridCell{Column: from.Left + from.Width - boxEdgeCells, Row: arrowRow}
	return LaidEdge{
		ChartEdge: planned.edge, Path: []GridCell{leaves, {Column: to.Left, Row: arrowRow}},
		LabelAt: GridCell{Column: leaves.Column + boxEdgeCells + look.ChartLabelAir, Row: arrowRow - len(planned.label.lines)}, Lines: planned.label.lines,
	}
}

// rowLoop is a loop under its box in a row, by the box's ports and its bottom row: out of the bottom, down to its turn,
// across and back up into the bottom, its label beside the leg back.
func rowLoop(planned plannedEdge, ports bottomPorts, bottom int) LaidEdge {
	turn := bottom + loopRows
	return LaidEdge{
		ChartEdge: planned.edge,
		Path: []GridCell{
			{Column: ports.loopOut, Row: bottom}, {Column: ports.loopOut, Row: turn}, {Column: ports.loopBack, Row: turn}, {Column: ports.loopBack, Row: bottom},
		},
		LabelAt: GridCell{Column: ports.loopBack + legCells + look.ChartLabelAir, Row: bottom + 1}, Lines: planned.label.lines,
	}
}

// rowReturn is the return under a row, by the columns of its leg out of the last box and its leg into the first, the
// boxes' bottom row and the row it runs back on: out of the last box's bottom, down, back along under every box and
// loop, and up into the first box's bottom, its label under it.
func rowReturn(planned plannedEdge, outLeg, inLeg, bottom, backRow int) LaidEdge {
	return LaidEdge{
		ChartEdge: planned.edge,
		Path: []GridCell{
			{Column: outLeg, Row: bottom}, {Column: outLeg, Row: backRow}, {Column: inLeg, Row: backRow}, {Column: inLeg, Row: bottom},
		},
		LabelAt: GridCell{Column: inLeg + legCells + look.ChartLabelAir, Row: backRow + 1}, Lines: planned.label.lines,
	}
}

// layOutColumn lays the parts out one under another, their left edges in line, right of the return's lane where the
// chart draws a return: each box as tall as its name, or as its loop and its label where it has one; each step an arrow
// down from a box's bottom to the next box's top, its label beside it; each loop out of its box's right side and back,
// its label beside it; and the return down out of the last box, its label beside it, then back up the lane into the
// first box's left side.
func (plan *chartPlan) layOutColumn() LaidChart {
	left := look.DiagramMargin
	if plan.back != noEdge {
		left += returnLaneCells
	}
	arrowColumn := left + portInset
	parts := make([]LaidPart, 0, len(plan.parts))
	top := 0
	for _, planned := range plan.parts {
		innerRows := len(planned.name.lines)
		if planned.loop != noEdge {
			innerRows = max(innerRows, loopRows, len(plan.edges[planned.loop].label.lines))
		}
		box := GridBox{Left: left, Top: top, Width: chartBoxWidth(planned.name.lines, columnPorts), Height: innerRows + boxSides*boxEdgeCells}
		parts = append(parts, laidPartIn(planned, box))
		arrowRows := arrowLeastRows
		if planned.step != noEdge {
			arrowRows = max(arrowRows, len(plan.edges[planned.step].label.lines))
		}
		top = box.Top + box.Height + arrowRows
	}
	edges := make([]LaidEdge, 0, len(plan.edges))
	for _, planned := range plan.edges {
		from, to := parts[planned.from].Box, parts[planned.to].Box
		switch planned.edge.Kind {
		case document.ChartStep:
			edges = append(edges, columnStep(planned, arrowColumn, from, to))
		case document.ChartLoop:
			edges = append(edges, columnLoop(planned, from))
		case document.ChartReturn:
			edges = append(edges, columnReturn(planned, arrowColumn, from, to))
		}
	}
	return laidChartOf(parts, edges)
}

// columnStep is a step in a column: an arrow down the arrows' column from the bottom edge of the box it leaves to the
// top edge of the next, its label beside it from the row under the box.
func columnStep(planned plannedEdge, arrowColumn int, from, to GridBox) LaidEdge {
	leaves := GridCell{Column: arrowColumn, Row: from.Top + from.Height - boxEdgeCells}
	return LaidEdge{
		ChartEdge: planned.edge, Path: []GridCell{leaves, {Column: arrowColumn, Row: to.Top}},
		LabelAt: GridCell{Column: arrowColumn + legCells + look.ChartLabelAir, Row: leaves.Row + 1}, Lines: planned.label.lines,
	}
}

// columnLoop is a loop beside its box in a column: out of the box's right side on its first row inside, across to its
// turn, down a row and back into the side, its label beside its turn.
func columnLoop(planned plannedEdge, box GridBox) LaidEdge {
	side, out := box.Left+box.Width-boxEdgeCells, box.Top+boxEdgeCells
	turn := side + look.ChartLoopReach + turnCells
	return LaidEdge{
		ChartEdge: planned.edge,
		Path: []GridCell{
			{Column: side, Row: out}, {Column: turn, Row: out}, {Column: turn, Row: out + 1}, {Column: side, Row: out + 1},
		},
		LabelAt: GridCell{Column: turn + turnCells + look.ChartLabelAir, Row: out}, Lines: planned.label.lines,
	}
}

// columnReturn is the return in a column: down the arrows' column out of the last box's bottom, its label beside it,
// left to the lane at the margin, up it, and right into the first box's left side on its first row inside.
func columnReturn(planned plannedEdge, arrowColumn int, from, to GridBox) LaidEdge {
	leaves := GridCell{Column: arrowColumn, Row: from.Top + from.Height - boxEdgeCells}
	turn, lane, enters := leaves.Row+1+len(planned.label.lines), look.DiagramMargin, to.Top+boxEdgeCells
	return LaidEdge{
		ChartEdge: planned.edge,
		Path: []GridCell{
			leaves, {Column: arrowColumn, Row: turn}, {Column: lane, Row: turn}, {Column: lane, Row: enters}, {Column: to.Left, Row: enters},
		},
		LabelAt: GridCell{Column: arrowColumn + legCells + look.ChartLabelAir, Row: leaves.Row + 1}, Lines: planned.label.lines,
	}
}

// laidPartIn is a part in its box, its name's lines centred in the box across and in the rows inside its edge.
func laidPartIn(planned plannedPart, box GridBox) LaidPart {
	lines := planned.name.lines
	nameAt := GridCell{
		Column: box.Left + (box.Width-widestCells(lines))/nameCentreHalves,
		Row:    box.Top + boxEdgeCells + (box.Height-boxSides*boxEdgeCells-len(lines))/nameCentreHalves,
	}
	return LaidPart{ChartPart: planned.part, Box: box, NameAt: nameAt, Lines: lines}
}

// chartBoxWidth is the cells a part's box takes across: its edges, its padding and its widest line of the name, or as
// many as hold the strokes that leave or enter its bottom, each end inset and each a gap past the one before.
func chartBoxWidth(lines []string, ports int) int {
	width := boxEdgeCells + look.DiagramBoxPadding + widestCells(lines) + look.DiagramBoxPadding + boxEdgeCells
	if ports == 0 {
		return width
	}
	return max(width, portInset+(ports-1)*portGap+legCells+portInset)
}

// laidChartOf is a chart of its parts and edges laid out, as wide as its furthest box, stroke or label reaches, then
// the margin, and as tall as its lowest reaches.
func laidChartOf(parts []LaidPart, edges []LaidEdge) LaidChart {
	width, height := 0, 0
	for _, part := range parts {
		width, height = max(width, part.Box.Left+part.Box.Width), max(height, part.Box.Top+part.Box.Height)
	}
	for _, edge := range edges {
		width = max(width, edge.LabelAt.Column+widestCells(edge.Lines))
		height = max(height, edge.LabelAt.Row+len(edge.Lines))
		for _, cell := range edge.Path {
			width, height = max(width, cell.Column+1), max(height, cell.Row+1)
		}
	}
	return LaidChart{Parts: parts, Edges: edges, Width: width + look.DiagramMargin, Height: height}
}
