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
	Width        int
	// BoxRows is the most lines any name takes, how many rows every box has between its top and its bottom
	BoxRows int
}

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
	return layOutGrid(drawing.Participants, [][]document.Message{drawing.Messages}, room)[0]
}

// LayOutVariants lays a comparison's variants out, each in the room of one variant, and is the cells the comparison
// takes across, the widest variant's. Variants whose participants are the same, by id and name in the same order,
// share one grid, so each participant stands at the same column in every variant, each gap as wide as the widest of
// them needs, and the wrapping goes by all their labels at once; any others are laid out each alone.
func LayOutVariants(variants []document.Variant, room int) ([]LaidDrawing, int) {
	if len(variants) == 0 {
		return nil, 0
	}
	if sharesParticipants(variants) {
		messageLists := make([][]document.Message, 0, len(variants))
		for _, variant := range variants {
			messageLists = append(messageLists, variant.Messages)
		}
		laid := layOutGrid(variants[0].Participants, messageLists, room)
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

// sharesParticipants is whether every variant has the participants of the first, by id and name, in its order.
func sharesParticipants(variants []document.Variant) bool {
	first := variants[0].Participants
	for _, variant := range variants[1:] {
		if !slices.EqualFunc(first, variant.Participants, isSameParticipant) {
			return false
		}
	}
	return true
}

// isSameParticipant is whether two participants have one id and one name, so one box on the grid.
func isSameParticipant(left, right document.Participant) bool {
	return left.ID == right.ID && left.Name == right.Name
}

// layOutGrid lays several lists of messages out over one list of participants, one drawing each, sharing the grid,
// wrapped as little as the room asks.
func layOutGrid(participants []document.Participant, messageLists [][]document.Message, room int) []LaidDrawing {
	plan := newWrapPlan(participants, messageLists)
	wrapToRoom(&plan, room)
	return plan.layOut()
}

// wrapPlan is how every name and label of a grid is wrapped, the names by their participant's place across and the
// labels by their message's place in its list, over the participants and messages they belong to.
type wrapPlan struct {
	participants []document.Participant
	messageLists [][]document.Message
	names        []wrappedText
	labels       [][]wrappedText
}

// newWrapPlan is a plan that wraps nothing: each text on one line.
func newWrapPlan(participants []document.Participant, messageLists [][]document.Message) wrapPlan {
	plan := wrapPlan{
		participants: participants, messageLists: messageLists,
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
	width := placeOnGrid(laidParticipants, laidLists)
	laid := make([]LaidDrawing, 0, len(laidLists))
	for _, messages := range laidLists {
		laid = append(laid, LaidDrawing{Participants: laidParticipants, Messages: messages, Width: width, BoxRows: boxRows})
	}
	return laid
}

// placeOnGrid sets each participant's column and each message's label's, and is the width of the grid in cells: the
// first lifeline its box's left reach and the margin from the edge, each next one its gap after the one before; each
// label its offset past the lesser lifeline of its message; and the width past the last lifeline as far as its box or
// a message it sends itself reaches, then the margin. A grid of no participant takes no cells. Several lists of
// messages over the one list of participants share the grid, each gap as wide as the widest of them needs.
func placeOnGrid(participants []LaidParticipant, messageLists [][]LaidMessage) int {
	if len(participants) == 0 {
		return 0
	}
	gaps := diagramGaps(participants, messageLists)
	columns := map[string]int{}
	column := leftReach(participants[0].Box) + look.DiagramMargin
	for place := range participants {
		if place > 0 {
			column += gaps[place-1]
		}
		participants[place].Column = column
		columns[participants[place].ID] = column
	}
	for _, messages := range messageLists {
		for index, message := range messages {
			messages[index].LabelColumn = min(columns[message.From], columns[message.To]) + look.DiagramLabelOffset
		}
	}
	last := participants[len(participants)-1]
	return column + max(rightReach(last.Box)+1, selfRoom(messageLists, last.ID)) + look.DiagramMargin
}

// diagramGaps are the cells from each lifeline to the next, by the participant's place across: as far as its box
// reaches right, then the air between two boxes, then as far as the next box reaches left; and at least the room each
// label in the gap needs, a spanning label's room shared evenly among the gaps it spans, and the room of a message to
// itself in the gap right of its lifeline.
func diagramGaps(participants []LaidParticipant, messageLists [][]LaidMessage) []int {
	places := map[string]int{}
	gaps := make([]int, 0, len(participants)-1)
	for place, participant := range participants {
		places[participant.ID] = place
		if place > 0 {
			gaps = append(gaps, rightReach(participants[place-1].Box)+1+look.DiagramBoxAir+leftReach(participant.Box))
		}
	}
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
