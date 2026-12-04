package compose

import (
	"slices"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// The halves a box's lifeline cuts it into: the left one, rounded down, before the lifeline, the rest after it
const boxHalves = 2

// LaidDrawing is a drawing laid out on a grid of cells for the room a face has: where each lifeline and label stands,
// each name and label wrapped to lines, and the cells the whole takes across, its margins among them. A drawing no
// wrapping brings into its room is wider than it, which a face stands in for or lets scroll.
type LaidDrawing struct {
	Participants []LaidParticipant
	Messages     []LaidMessage
	// Frames are the frames of the drawing's boxes, in their order across
	Frames []LaidFrame
	Width  int
	// BoxRows is the most lines any name takes, how many rows every box has between its top and its bottom
	BoxRows int
	// FrameRows is how many rows a frame takes above the participants' boxes, its top edge with its name set into it,
	// and as many under them, its bottom edge, which the lifelines run through: none where the drawing has no box
	FrameRows int
}

// LaidFrame is the frame of a box at its place on the grid: round the boxes of the participants from its first to its
// last, its padding inside it, and as wide as its name, which is never wrapped, needs. It frames the rows of the
// participants' boxes alone, not the messages, which cross from a participant in it to one outside it on any row.
type LaidFrame struct {
	document.Box
	// Left is the cell its left side stands at; Width is how many cells it takes across, both sides among them
	Left  int
	Width int
	// NameColumn is the cell its name starts at in its top edge
	NameColumn int
}

// A frame takes a row above the participants' boxes, its top edge, and one under them, its bottom edge
const frameEdgeRows = 1

// How far a frame's name stands from its side, the side's own cell among them: the edge's lead from the corner, then
// the air; past the name's end the frame reaches at least as far
const frameNameInset = boxEdgeCells + look.DiagramFrameNameLead + look.DiagramFrameNameAir

// How far a frame reaches past the box of the participant at either end of it: its padding, then its side
const frameReach = look.DiagramFramePadding + boxEdgeCells

// LaidParticipant is a participant at its place on the grid.
type LaidParticipant struct {
	document.Participant
	// Column is the cell its lifeline stands at. Its box, Box cells wide, takes the cells from Column − ⌊Box/2⌋ to
	// Column − ⌊Box/2⌋ + Box − 1
	Column int
	// Box is how many cells its box takes across: its widest line of the name, and the padding either side
	Box int
	// Lines are its name wrapped, one line at least
	Lines []string
}

// LaidMessage is a message at its place on the grid.
type LaidMessage struct {
	document.Message
	// LabelColumn is the cell its label starts at
	LabelColumn int
	// Lines are its label wrapped, one line at least
	Lines []string
}

// LayOut lays a drawing out in a room of cells: wrapped where it is wider than the room, by words and a path after its
// slashes, never a word broken, and as little as the room asks.
func LayOut(drawing document.Drawing, room int) LaidDrawing {
	return layOutGrid(drawing.Participants, drawing.Boxes, [][]document.Message{drawing.Messages}, room)[0]
}

// LayOutVariants lays a comparison's variants out, each in the room of one variant, and is the cells the comparison
// takes across, the widest variant's. Variants whose participants and boxes are the same, by id and name in the same
// order, share one grid, their frames among it, so each participant stands at the same column in every variant, each
// gap as wide as the widest of them needs, and the wrapping goes by all their labels at once; any others are laid out
// each alone.
func LayOutVariants(variants []document.Variant, room int) ([]LaidDrawing, int) {
	if len(variants) == 0 {
		return nil, 0
	}
	if sharesParticipants(variants) {
		messageLists := make([][]document.Message, 0, len(variants))
		for _, variant := range variants {
			messageLists = append(messageLists, variant.Messages)
		}
		laid := layOutGrid(variants[0].Participants, variants[0].Boxes, messageLists, room)
		return laid, laid[0].Width
	}
	laid, width := make([]LaidDrawing, 0, len(variants)), 0
	for _, variant := range variants {
		alone := LayOut(variant.Drawing, room)
		laid = append(laid, alone)
		width = max(width, alone.Width)
	}
	return laid, width
}

// sharesParticipants is whether every variant has the participants of the first, by id and name, and its boxes, in
// their order.
func sharesParticipants(variants []document.Variant) bool {
	first := variants[0]
	for _, variant := range variants[1:] {
		if !slices.EqualFunc(first.Participants, variant.Participants, isSameParticipant) || !slices.Equal(first.Boxes, variant.Boxes) {
			return false
		}
	}
	return true
}

// isSameParticipant is whether two participants have one id and one name, so one box on the grid.
func isSameParticipant(left, right document.Participant) bool {
	return left.ID == right.ID && left.Name == right.Name
}

// layOutGrid lays several lists of messages out over one list of participants and the boxes round them, one drawing
// each, sharing the grid, wrapped as little as the room asks.
func layOutGrid(participants []document.Participant, boxes []document.Box, messageLists [][]document.Message, room int) []LaidDrawing {
	plan := newWrapPlan(participants, boxes, messageLists)
	wrapToRoom(&plan, room)
	return plan.layOut()
}

// wrapPlan is how every name and label of a grid is wrapped, the names by their participant's place across and the
// labels by their message's place in its list, over the participants, the boxes and the messages they belong to.
type wrapPlan struct {
	participants []document.Participant
	boxes        []document.Box
	messageLists [][]document.Message
	names        []wrappedText
	labels       [][]wrappedText
}

// newWrapPlan is a plan that wraps nothing: each text on one line.
func newWrapPlan(participants []document.Participant, boxes []document.Box, messageLists [][]document.Message) wrapPlan {
	plan := wrapPlan{
		participants: participants, boxes: boxes, messageLists: messageLists,
		names: make([]wrappedText, 0, len(participants)), labels: make([][]wrappedText, 0, len(messageLists)),
	}
	for _, participant := range participants {
		plan.names = append(plan.names, unwrapped(participant.Name))
	}
	for _, messages := range messageLists {
		labels := make([]wrappedText, 0, len(messages))
		for _, message := range messages {
			labels = append(labels, unwrapped(message.Label))
		}
		plan.labels = append(plan.labels, labels)
	}
	return plan
}

// texts are the plan's texts, the names then each list's labels, as pointers into the plan, so that a step changes the
// one it picks in place.
func (plan *wrapPlan) texts() []*wrappedText {
	texts := make([]*wrappedText, 0, len(plan.names))
	for place := range plan.names {
		texts = append(texts, &plan.names[place])
	}
	for _, labels := range plan.labels {
		for place := range labels {
			texts = append(texts, &labels[place])
		}
	}
	return texts
}

// width is the cells the grid takes as the plan wraps it.
func (plan *wrapPlan) width() int {
	return plan.layOut()[0].Width
}

// layOut lays the grid out as the plan wraps it: one drawing for each list of messages, all on the same columns.
func (plan *wrapPlan) layOut() []LaidDrawing {
	laidParticipants, boxRows := make([]LaidParticipant, 0, len(plan.participants)), 1
	for place, participant := range plan.participants {
		lines := plan.names[place].lines
		laidParticipants = append(laidParticipants, LaidParticipant{Participant: participant, Column: 0, Box: boxWidth(lines), Lines: lines})
		boxRows = max(boxRows, len(lines))
	}
	laidLists := make([][]LaidMessage, 0, len(plan.messageLists))
	for list, messages := range plan.messageLists {
		laidMessages := make([]LaidMessage, 0, len(messages))
		for place, message := range messages {
			laidMessages = append(laidMessages, LaidMessage{Message: message, LabelColumn: 0, Lines: plan.labels[list][place].lines})
		}
		laidLists = append(laidLists, laidMessages)
	}
	width, frames := placeOnGrid(laidParticipants, plan.boxes, laidLists)
	frameRows := 0
	if len(frames) > 0 {
		frameRows = frameEdgeRows
	}
	laid := make([]LaidDrawing, 0, len(laidLists))
	for _, messages := range laidLists {
		laid = append(laid, LaidDrawing{Participants: laidParticipants, Messages: messages, Frames: frames, Width: width, BoxRows: boxRows, FrameRows: frameRows})
	}
	return laid
}

// placeOnGrid sets each participant's column and each message's label's, and is the width of the grid in cells and the
// frames of its boxes: each lifeline stands as far past the one before as the messages between them need, and as far
// as its box needs to keep its air from the box or the frame before it in the row of boxes; each label its offset past
// the lesser lifeline of its message; and the width past the last lifeline as far as its box, its frame or a message it
// sends itself reaches, then the margin. A grid of no participant takes no cells. Several lists of messages over the
// one list of participants share the grid, each gap as wide as the widest of them needs.
func placeOnGrid(participants []LaidParticipant, boxes []document.Box, messageLists [][]LaidMessage) (int, []LaidFrame) {
	row := boxRow{free: look.DiagramMargin, frameLeft: 0, frames: []LaidFrame{}}
	if len(participants) == 0 {
		return 0, row.frames
	}
	// the boxes by the ids of the participants that open them, and of those that close them
	opening, closing := map[string]bool{}, map[string]document.Box{}
	for _, box := range boxes {
		opening[box.First], closing[box.Last] = true, box
	}
	gaps := messageGaps(participants, messageLists)
	columns := map[string]int{}
	column := 0
	for place, participant := range participants {
		least := 0
		if place > 0 {
			least = column + gaps[place-1]
		}
		column = row.place(participant.Box, least, opening[participant.ID])
		if box, closes := closing[participant.ID]; closes {
			row.closeFrame(box)
		}
		participants[place].Column = column
		columns[participant.ID] = column
	}
	for _, messages := range messageLists {
		for index, message := range messages {
			messages[index].LabelColumn = min(columns[message.From], columns[message.To]) + look.DiagramLabelOffset
		}
	}
	last := participants[len(participants)-1]
	// the cell past the last one the row of boxes takes, its air left out
	rowEnd := row.free - look.DiagramBoxAir
	return max(rowEnd, column+selfRoom(messageLists, last.ID)) + look.DiagramMargin, row.frames
}

// boxRow is the row of a diagram's boxes as it is placed from left to right: the first cell the next box or frame may
// take, the left side of the frame being placed, and the frames placed.
type boxRow struct {
	free      int
	frameLeft int
	frames    []LaidFrame
}

// place places a participant's box, so many cells wide, in the row and is its lifeline's column: at the least column
// the messages before it leave it, or further, where the box, and the frame it opens where it opens one, would stand
// closer than the air to what the row holds before it.
func (row *boxRow) place(boxCells, least int, opensFrame bool) int {
	reach := 0
	if opensFrame {
		reach = frameReach
	}
	column := max(least, row.free+reach+leftReach(boxCells))
	if opensFrame {
		row.frameLeft = column - leftReach(boxCells) - frameReach
	}
	row.free = column + rightReach(boxCells) + 1 + look.DiagramBoxAir
	return column
}

// closeFrame closes a box's frame round the participant's box placed last, widened to the right as far as its name
// needs.
func (row *boxRow) closeFrame(box document.Box) {
	end := max(row.free-look.DiagramBoxAir+frameReach, row.frameLeft+frameNameInset+look.CellsOf(box.Name)+frameNameInset)
	row.frames = append(row.frames, LaidFrame{Box: box, Left: row.frameLeft, Width: end - row.frameLeft, NameColumn: row.frameLeft + frameNameInset})
	row.free = end + look.DiagramBoxAir
}

// messageGaps are the cells from each lifeline to the next the messages need, by the participant's place across: the
// room each label in the gap needs, a spanning label's room shared evenly among the gaps it spans, and the room of a
// message to itself in the gap right of its lifeline; none where no message needs any.
func messageGaps(participants []LaidParticipant, messageLists [][]LaidMessage) []int {
	places := map[string]int{}
	for place, participant := range participants {
		places[participant.ID] = place
	}
	gaps := make([]int, len(participants)-1)
	for _, messages := range messageLists {
		widenGaps(gaps, places, messages)
	}
	return gaps
}

// widenGaps widens each gap of a diagram to the room the messages need, by the places of the participants they name:
// a spanning label's room is shared evenly among the gaps it spans, and a message to itself takes the gap right of its
// lifeline.
func widenGaps(gaps []int, places map[string]int, messages []LaidMessage) {
	for _, message := range messages {
		first, past := min(places[message.From], places[message.To]), max(places[message.From], places[message.To])
		switch {
		case first != past:
			share := ceilingQuotient(look.DiagramLabelOffset+widestCells(message.Lines)+look.DiagramLabelAir, past-first)
			for gap := first; gap < past; gap++ {
				gaps[gap] = max(gaps[gap], share)
			}
		case first < len(gaps):
			// a message to itself loops into the gap right of its lifeline; on the last participant, which has none,
			// the diagram's width holds it
			gaps[first] = max(gaps[first], loopRoom(message))
		}
	}
}

// selfRoom is the cells right of a participant's lifeline, by its id, the widest message it sends itself needs, in any
// of the lists; none where it sends itself none.
func selfRoom(messageLists [][]LaidMessage, id string) int {
	room := 0
	for _, messages := range messageLists {
		for _, message := range messages {
			if message.From == id && message.To == id {
				room = max(room, loopRoom(message))
			}
		}
	}
	return room
}

// loopRoom is the cells right of its lifeline a message to itself needs: to its label's start, then its label, or its
// loop where that reaches further, its turn's cell among them, then the air before what follows.
func loopRoom(message LaidMessage) int {
	return look.DiagramLabelOffset + max(widestCells(message.Lines), look.DiagramSelfRoom+1) + look.DiagramLabelAir
}

// boxWidth is the cells a participant's box takes across: its widest line of the name, and the padding either side.
func boxWidth(lines []string) int {
	return look.DiagramBoxPadding + widestCells(lines) + look.DiagramBoxPadding
}

// leftReach is how many cells of a box stand left of its lifeline, half its width rounded down.
func leftReach(width int) int {
	return width / boxHalves
}

// rightReach is how many cells of a box stand right of its lifeline: the rest but the lifeline's own.
func rightReach(width int) int {
	return width - leftReach(width) - 1
}
