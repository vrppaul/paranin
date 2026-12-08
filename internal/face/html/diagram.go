package html

import (
	"math"
	"strconv"

	"github.com/a-h/templ"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// How a diagram stands on its rows (DESIGN.md, Article), counted in rows from its top: the boxes on as many rows as
// their longest name has lines, then a row of air; each message's label a row for each line, its arrow along the foot
// of the last, so a label reads with the arrow under it and never the one above; a message to itself loops a row tall
// out of that foot and back; then a row of air before the next message, and under the last. Where the diagram has a
// box, a row is added before the boxes for its frame's top edge, its name on a ground of that row, and one after them
// for its bottom edge. They count rows, not sizes: a row's size is the tokens'
const (
	frameTopRow     = 0
	nameGroundRows  = 1
	rowCentre       = 0.5
	rowsBeforeLabel = 1
	selfLoopRows    = 1
	rowsAfterArrow  = 1
)

// A block of rows centred in a taller one has half the difference above it, and half below
const centredHalves = 2

// Which way a diagram's arrow comes to its head, right or left, and that it goes no way down
const (
	rightward = 1
	leftward  = -1
	level     = 0
)

// The classes the stylesheet sets a diagram's or a chart's strokes and words by: a lifeline, an arrow's line, a stroke
// of its head, a name, a label and a box's name in its frame
const (
	diagramLifelineClass  = "diagram-lifeline"
	diagramArrowClass     = "diagram-arrow"
	diagramHeadClass      = "diagram-head"
	diagramNameClass      = "diagram-name"
	diagramLabelClass     = "diagram-label"
	diagramFrameNameClass = "diagram-frame-name"
)

// A lifeline stands in the middle of its cell; a box's lifeline cuts it into two halves, the left one rounded down, as
// the layout places a box
const (
	cellMiddle = 0.5
	boxHalves  = 2
)

// How finely a length is written in the SVG, in ems of the small text the stylesheet sets it in, so the drawing grows
// with the text the reader set: to a thousandth, under a fiftieth of a pixel at the small text's size
const precisionInEms = 1000

// The units of a drawing's viewBox in an em of its small text: a CSS pixel of that text at the browser's default size,
// 0.875 of 16 pixels, so the corners the stylesheet rounds in rem stand at their size there. The SVG is as many ems
// wide as its drawing, so it maps the units onto the reader's text at any size, and onto its room where it shrinks
const drawingUnitsPerFontSize = 14

// How far a drawing shrinks to its room, a share of its size: its small text to 10.5 pixels at the browser's default,
// about the least a phone's screen reads without zooming, past which its ground scrolls instead
const drawingLeastShare = 0.75

// The sides of the ground a drawing stands on, left and right, each padded by the stylesheet (article.css), a diagram's
// and a comparison's panel's alike
const groundSides = 2

// diagramRoom is the cells a diagram's drawing has on the page: the article's column in cells of the small text, less
// the padding of both sides of the ground it stands on
const diagramRoom = look.ColumnInSmallCells - groundSides*look.Cell2

// The classes of a drawing laid out for the column and of one laid out for a phone's, where the two differ, which the
// stylesheet shows by the room the figure has; a drawing both share has neither, and stands in any room
const (
	columnLayoutClass = "diagram-column"
	phoneLayoutClass  = "diagram-phone"
	everyRoomClass    = ""
)

// drawnSize is how big a drawing stands on the page, in ems of the small text, so it grows with the text the reader
// set: its width and height, the least width it shrinks to, and its viewBox, which maps its own units onto them.
type drawnSize struct {
	width      string
	height     string
	leastWidth string
	viewBox    string
}

// fittedDrawing is a drawing as a figure shows it: its size, the class of the layout it is, and its strokes.
type fittedDrawing struct {
	size    drawnSize
	layout  string
	strokes templ.Component
}

// variantRoomOf is the cells each of a comparison's variants has on the page, standing side by side: the room of a
// drawing less the panel's column gap between each two, shared among them.
func variantRoomOf(variantCount int) int {
	return (diagramRoom - (variantCount-1)*look.Cell3) / variantCount
}

// diagramDrawing is a diagram as the page draws it on the grid its layout gives: its size, and what it draws.
type diagramDrawing struct {
	size      drawnSize
	frames    []drawnFrame
	boxes     []drawnBox
	lifelines []drawnLine
	messages  []drawnMessage
}

// drawnFrame is a box's frame round the boxes of its participants: its edge, the ground its name and the air either
// side of it stand on, which hides the edge behind them, and its name.
type drawnFrame struct {
	edge   drawnRect
	ground drawnRect
	name   drawnText
}

// drawnRect is a rectangle: where it starts across and down, and how wide and tall it is.
type drawnRect struct {
	left   string
	top    string
	width  string
	height string
}

// drawnBox is a participant's box of a diagram or a part's of a chart: where it starts across and down and how wide and
// tall it is, its name's lines, and whether the participant or the part is ours.
type drawnBox struct {
	left   string
	top    string
	width  string
	height string
	name   []drawnText
	ours   bool
}

// drawnText is a line of words and where it starts: its left edge across and its baseline down.
type drawnText struct {
	words  string
	across string
	down   string
}

// drawnLine is a straight stroke from one point to another.
type drawnLine struct {
	fromAcross string
	fromDown   string
	toAcross   string
	toDown     string
}

// drawnHead is an arrow's open head: two strokes from its tip, one above the arrow and one below.
type drawnHead struct {
	upper drawnLine
	lower drawnLine
}

// drawnMessage is a message: its label's lines, its arrow's strokes, a line or a loop of three, its head, whether it is
// new in this picture, and whether it is a refusal.
type drawnMessage struct {
	label     []drawnText
	shaft     []drawnLine
	head      drawnHead
	isNew     bool
	isRefused bool
}

// diagramFigureOf is the drawings of a diagram's figure: laid out for the column and for a phone's, each shown where
// the figure's room suits it, or one in any room where both lay it out alike.
func diagramFigureOf(drawing document.Drawing) []fittedDrawing {
	return figureOf(fittedDiagramOf(compose.LayOut(drawing, diagramRoom)), fittedDiagramOf(compose.LayOut(drawing, look.PhoneBlockRoomInSmallCells)))
}

// chartFigureOf is the drawings of a chart's figure, laid out as a diagram's are.
func chartFigureOf(chart document.Chart) []fittedDrawing {
	return figureOf(fittedChartOf(compose.LayOutChart(chart, diagramRoom)), fittedChartOf(compose.LayOutChart(chart, look.PhoneBlockRoomInSmallCells)))
}

// figureOf is the drawings a figure shows of the same drawing laid out for the column and for a phone's, each marked
// by its layout, or the column's alone in any room where the two are the same size, which they are only where the
// phone's room wraps nothing. A figure laid out twice is sent twice, the price of choosing a layout with no script.
func figureOf(column, phone fittedDrawing) []fittedDrawing {
	if column.size == phone.size {
		column.layout = everyRoomClass
		return []fittedDrawing{column}
	}
	column.layout, phone.layout = columnLayoutClass, phoneLayoutClass
	return []fittedDrawing{column, phone}
}

// fittedDiagramOf is a laid out diagram, a post's or a comparison's variant's, as a figure shows it, in any room.
func fittedDiagramOf(laid compose.LaidDrawing) fittedDrawing {
	drawing := diagramDrawingOf(laid)
	return fittedDrawing{size: drawing.size, layout: everyRoomClass, strokes: diagramStrokes(drawing)}
}

// fittedChartOf is a laid out chart as a figure shows it, in any room.
func fittedChartOf(laid compose.LaidChart) fittedDrawing {
	drawing := chartDrawingOf(laid)
	return fittedDrawing{size: drawing.size, layout: everyRoomClass, strokes: chartStrokes(drawing)}
}

// drawnSizeOf is the size of a drawing so many ems wide and tall: the least width a share of its width, and its viewBox
// as many units to the em as its words are written in.
func drawnSizeOf(width, height float64) drawnSize {
	return drawnSize{
		width: lengthInEms(width), height: lengthInEms(height), leastWidth: lengthInEms(width * drawingLeastShare),
		viewBox: viewBoxOf(drawingUnitsOf(width), drawingUnitsOf(height)),
	}
}

// drawingUnitsOf is a length in ems in a drawing's own units, as finely as a length in ems is written.
func drawingUnitsOf(ems float64) float64 {
	return math.Round(ems*drawingUnitsPerFontSize*precisionInEms) / precisionInEms
}

// diagramDrawingOf is a laid out drawing as the page draws it, a diagram's or a comparison's variant's, every place in
// ems from its layout's cells and rows.
func diagramDrawingOf(laid compose.LaidDrawing) diagramDrawing {
	columns := map[string]int{}
	for _, participant := range laid.Participants {
		columns[participant.ID] = participant.Column
	}
	messages, endRow := drawnMessagesOf(laid, columns)
	height, boxBottom := rowsDown(endRow), rowsDown(float64(laid.FrameRows+laid.BoxRows))
	drawing := diagramDrawing{
		size:   drawnSizeOf(cellsAcross(float64(laid.Width)), height),
		frames: make([]drawnFrame, 0, len(laid.Frames)), boxes: []drawnBox{}, lifelines: []drawnLine{}, messages: messages,
	}
	for _, frame := range laid.Frames {
		drawing.frames = append(drawing.frames, drawnFrameOf(frame, laid.FrameRows+laid.BoxRows))
	}
	for _, participant := range laid.Participants {
		drawing.boxes = append(drawing.boxes, drawnBoxOf(participant, laid.FrameRows, laid.BoxRows))
		lifeline := cellsAcross(float64(participant.Column) + cellMiddle)
		drawing.lifelines = append(drawing.lifelines, lineOf(lifeline, boxBottom, lifeline, height))
	}
	return drawing
}

// drawnFrameOf is a box's frame, a number of rows from its top edge to its bottom edge, each edge in the middle of its
// row as a terminal draws it in its cells: the top in the middle of the diagram's first row, the bottom in the middle
// of the row under the participants' boxes; its name in its top edge, on a ground as wide as the name and its air
// either side, the first row tall.
func drawnFrameOf(frame compose.LaidFrame, edgeRows int) drawnFrame {
	groundLeft := frame.NameColumn - look.DiagramFrameNameAir
	groundWidth := look.DiagramFrameNameAir + look.CellsOf(frame.Name) + look.DiagramFrameNameAir
	return drawnFrame{
		edge: drawnRect{
			left: lengthInEms(cellsAcross(float64(frame.Left))), top: lengthInEms(rowsDown(frameTopRow + rowCentre)),
			width: lengthInEms(cellsAcross(float64(frame.Width))), height: lengthInEms(rowsDown(float64(edgeRows))),
		},
		ground: drawnRect{
			left: lengthInEms(cellsAcross(float64(groundLeft))), top: lengthInEms(rowsDown(frameTopRow)),
			width: lengthInEms(cellsAcross(float64(groundWidth))), height: lengthInEms(rowsDown(nameGroundRows)),
		},
		name: drawnTextOf(frame.Name, cellsAcross(float64(frame.NameColumn)), frameTopRow+rowCentre),
	}
}

// drawnBoxOf is a participant's box in a row of boxes a number of rows tall, from a row down, under the frames' top
// edges: its name's lines one under another, at the left of the box inside its padding, as a block centred in the rows.
func drawnBoxOf(participant compose.LaidParticipant, top, boxRows int) drawnBox {
	left := participant.Column - participant.Box/boxHalves
	nameAcross := cellsAcross(float64(left + look.DiagramBoxPadding))
	firstNameRow := firstCentredRow(float64(top)+float64(boxRows)/centredHalves, len(participant.Lines))
	return drawnBox{
		left: lengthInEms(cellsAcross(float64(left))), top: lengthInEms(rowsDown(float64(top))),
		width: lengthInEms(cellsAcross(float64(participant.Box))), height: lengthInEms(rowsDown(float64(boxRows))),
		name: drawnLinesOf(participant.Lines, nameAcross, firstNameRow), ours: participant.Ours,
	}
}

// firstCentredRow is the middle of the first of so many lines, a row each, standing as a block centred on a place down,
// in rows.
func firstCentredRow(centre float64, lineCount int) float64 {
	return centre - float64(lineCount-1)/centredHalves
}

// drawnLinesOf are lines of words, one row under another, from the middle of the first's row, each at the same place
// across.
func drawnLinesOf(lines []string, across, firstMiddleRow float64) []drawnText {
	drawn := make([]drawnText, 0, len(lines))
	for index, words := range lines {
		drawn = append(drawn, drawnTextOf(words, across, firstMiddleRow+float64(index)))
	}
	return drawn
}

// drawnTextOf is a line of words starting at a place across, centred on a row's middle as a line box centres its text:
// its baseline as far under the middle as the face sets it, so it needs no baseline of the browser's, which not every
// browser hands from an SVG's text down to its lines.
func drawnTextOf(words string, across, middleRow float64) drawnText {
	return drawnText{words: words, across: lengthInEms(across), down: lengthInEms(rowsDown(middleRow) + look.FaceBaseline)}
}

// drawnMessagesOf are the messages of a drawing as the page draws them, by the columns of its participants' lifelines,
// each under the one before, and the row where a next message would start, which is the drawing's height: the row of
// air under the last arrow.
func drawnMessagesOf(laid compose.LaidDrawing, columns map[string]int) ([]drawnMessage, float64) {
	messages := make([]drawnMessage, 0, len(laid.Messages))
	// the rows of the frames' top edges, of the boxes, and of the frames' bottom edges
	labelRow := float64(laid.FrameRows + laid.BoxRows + laid.FrameRows + rowsBeforeLabel)
	for _, message := range laid.Messages {
		drawn, endRow := drawnMessageOf(message, labelRow, columns[message.From], columns[message.To])
		messages = append(messages, drawn)
		labelRow = endRow + rowsAfterArrow
	}
	return messages, labelRow
}

// drawnMessageOf is a message as the page draws it, by the row its label starts on and the columns of its two
// participants' lifelines, and the row it ends on: its label's lines, and along their foot an arrow from the sender's
// lifeline to the receiver's, or a loop out of the sender's a row down and back.
func drawnMessageOf(message compose.LaidMessage, labelRow float64, fromColumn, toColumn int) (drawnMessage, float64) {
	footRow := labelRow + float64(len(message.Lines))
	arrow := rowsDown(footRow)
	from, to := cellsAcross(float64(fromColumn)+cellMiddle), cellsAcross(float64(toColumn)+cellMiddle)
	drawn := drawnMessage{
		label: drawnLinesOf(message.Lines, cellsAcross(float64(message.LabelColumn)), labelRow+rowCentre),
		shaft: []drawnLine{lineOf(from, arrow, to, arrow)}, head: headOf(to, arrow, compose.Direction{Across: rightward, Down: level}), isNew: message.New,
		isRefused: message.Refused,
	}
	switch {
	case message.From == message.To:
		loopBottom := rowsDown(footRow + selfLoopRows)
		loopEnd := cellsAcross(float64(message.LabelColumn + look.DiagramSelfRoom))
		drawn.shaft = []drawnLine{
			lineOf(from, arrow, loopEnd, arrow), lineOf(loopEnd, arrow, loopEnd, loopBottom), lineOf(loopEnd, loopBottom, to, loopBottom),
		}
		drawn.head = headOf(to, loopBottom, compose.Direction{Across: leftward, Down: level})
		return drawn, footRow + selfLoopRows
	case to < from:
		drawn.head = headOf(to, arrow, compose.Direction{Across: leftward, Down: level})
	}
	return drawn, footRow
}

// headOf is an open head with its tip at a place, in ems, the arrow coming to it going one way, across or down: its
// strokes reach back a cell's width and spread as far as its token says either side of the arrow.
func headOf(tipAcross, tipDown float64, way compose.Direction) drawnHead {
	across, down := float64(way.Across), float64(way.Down)
	backAcross, backDown := tipAcross-across*cellsAcross(look.Cell), tipDown-down*cellsAcross(look.Cell)
	// the strokes spread at a right angle to the arrow: down either side of one across, across either side of one down
	spreadAcross, spreadDown := math.Abs(down)*look.DiagramHeadSpreadInSmall, math.Abs(across)*look.DiagramHeadSpreadInSmall
	return drawnHead{
		upper: lineOf(tipAcross, tipDown, backAcross-spreadAcross, backDown-spreadDown),
		lower: lineOf(tipAcross, tipDown, backAcross+spreadAcross, backDown+spreadDown),
	}
}

// lineOf is a stroke from one place to another, each across and down in ems.
func lineOf(fromAcross, fromDown, toAcross, toDown float64) drawnLine {
	return drawnLine{fromAcross: lengthInEms(fromAcross), fromDown: lengthInEms(fromDown), toAcross: lengthInEms(toAcross), toDown: lengthInEms(toDown)}
}

// cellsAcross is a place or a length across, in cells, in ems.
func cellsAcross(cells float64) float64 {
	return cells * look.FaceAdvance
}

// rowsDown is a place or a length down, in rows, in ems.
func rowsDown(rows float64) float64 {
	return rows * look.RowInSmall
}

// lengthInEms is a length in ems as the SVG writes it, to a thousandth, in the fewest digits that write it.
func lengthInEms(ems float64) string {
	return strconv.FormatFloat(math.Round(ems*precisionInEms)/precisionInEms, 'f', shortestDecimals, floatBits) + fontSizeUnit
}
