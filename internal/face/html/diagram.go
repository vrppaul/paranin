package html

import (
	"math"
	"strconv"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// How a diagram stands on its rows (DESIGN.md, Article), counted in rows from its top, as the owner's storyboard stands
// it: the boxes on the first, a row tall; each message two rows below the one before, its label centred a row clear of
// the boxes for the first and its arrow a row under its label; and the rows the height counts besides the messages',
// the boxes' and the row of air under the last arrow. They count rows, not sizes: a row's size is the tokens'
const (
	boxRows        = 1
	rowCentre      = 0.5
	rowsPerMessage = 2
	labelRowOffset = boxRows + 1
	arrowRowOffset = labelRowOffset + 1
	framingRows    = boxRows + 1
)

// Which way an arrow comes to its head, right or left
const (
	rightward = 1
	leftward  = -1
)

// The classes the stylesheet colours a diagram's strokes by: a lifeline, an arrow's line, a stroke of its head; and the
// top of the boxes, the drawing's own
const (
	diagramLifelineClass = "diagram-lifeline"
	diagramArrowClass    = "diagram-arrow"
	diagramHeadClass     = "diagram-head"
	diagramTop           = "0"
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

// diagramDrawing is a diagram as the page draws it on the grid its layout gives: its size, and what it draws.
type diagramDrawing struct {
	width  string
	height string
	// boxHeight is how tall every box is, a row, and nameDown where every name is centred, the middle of that row
	boxHeight string
	nameDown  string
	boxes     []drawnBox
	lifelines []drawnLine
	messages  []drawnMessage
}

// drawnBox is a participant's box: where it starts and how wide it is, where its name starts, the name, and whether the
// participant is ours.
type drawnBox struct {
	left       string
	width      string
	nameAcross string
	name       string
	ours       bool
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

// drawnMessage is a message: its label and where it stands, its arrow's strokes, a line or a loop of three, its head,
// and whether it is new in this picture.
type drawnMessage struct {
	label       string
	labelAcross string
	labelDown   string
	shaft       []drawnLine
	head        drawnHead
	isNew       bool
}

// diagramDrawingOf is a drawing as the page draws it, a diagram's or a comparison's variant's, every place in
// ems from its layout's cells and rows.
func diagramDrawingOf(layout document.Drawing) diagramDrawing {
	height := rowsDown(float64(framingRows + rowsPerMessage*len(layout.Messages)))
	drawing := diagramDrawing{
		width: lengthInEms(cellsAcross(float64(layout.Width))), height: lengthInEms(height),
		boxHeight: lengthInEms(rowsDown(boxRows)), nameDown: lengthInEms(rowsDown(rowCentre)),
		boxes: []drawnBox{}, lifelines: []drawnLine{}, messages: []drawnMessage{},
	}
	columns := map[string]int{}
	for _, participant := range layout.Participants {
		columns[participant.ID] = participant.Column
		left := participant.Column - participant.Box/boxHalves
		drawing.boxes = append(drawing.boxes, drawnBox{
			left: lengthInEms(cellsAcross(float64(left))), width: lengthInEms(cellsAcross(float64(participant.Box))),
			nameAcross: lengthInEms(cellsAcross(float64(left + look.DiagramBoxPadding))), name: participant.Name, ours: participant.Ours,
		})
		lifeline := cellsAcross(float64(participant.Column) + cellMiddle)
		drawing.lifelines = append(drawing.lifelines, lineOf(lifeline, rowsDown(boxRows), lifeline, height))
	}
	for index, message := range layout.Messages {
		drawing.messages = append(drawing.messages, drawnMessageOf(message, index, columns[message.From], columns[message.To]))
	}
	return drawing
}

// drawnMessageOf is a message as the page draws it, by its place among the diagram's messages and the columns of its
// two participants' lifelines: its label on its first row, and on its second an arrow from the sender's lifeline to the
// receiver's, or a loop out of the sender's and back.
func drawnMessageOf(message document.Message, index, fromColumn, toColumn int) drawnMessage {
	arrowRow := rowsDown(arrowRowOffset + float64(rowsPerMessage*index))
	from, to := cellsAcross(float64(fromColumn)+cellMiddle), cellsAcross(float64(toColumn)+cellMiddle)
	drawn := drawnMessage{
		label: message.Label, labelAcross: lengthInEms(cellsAcross(float64(message.LabelColumn))),
		labelDown: lengthInEms(rowsDown(labelRowOffset + float64(rowsPerMessage*index))),
		shaft:     []drawnLine{lineOf(from, arrowRow, to, arrowRow)}, head: headOf(to, arrowRow, rightward), isNew: message.New,
	}
	switch {
	case message.From == message.To:
		loopTop, loopBottom := arrowRow-look.RowHalfInSmall, arrowRow+look.RowHalfInSmall
		loopEnd := cellsAcross(float64(message.LabelColumn + look.DiagramSelfRoom))
		drawn.shaft = []drawnLine{
			lineOf(from, loopTop, loopEnd, loopTop), lineOf(loopEnd, loopTop, loopEnd, loopBottom), lineOf(loopEnd, loopBottom, to, loopBottom),
		}
		drawn.head = headOf(to, loopBottom, leftward)
	case to < from:
		drawn.head = headOf(to, arrowRow, leftward)
	}
	return drawn
}

// headOf is an open head with its tip at a place, in ems, the arrow coming to it going one way: its strokes reach back
// a cell and spread as far as its token says either side.
func headOf(tipAcross, tipDown, way float64) drawnHead {
	backAcross := tipAcross - way*cellsAcross(look.Cell)
	return drawnHead{
		upper: lineOf(tipAcross, tipDown, backAcross, tipDown-look.DiagramHeadSpreadInSmall),
		lower: lineOf(tipAcross, tipDown, backAcross, tipDown+look.DiagramHeadSpreadInSmall),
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
