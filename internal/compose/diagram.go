package compose

import (
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// The halves a box's lifeline cuts it into: the left one, rounded down, before the lifeline, the rest after it
const boxHalves = 2

// diagram is a diagram of the body, laid out on the grid of cells once for every face, and the post's page at its
// anchor: its caption's slug, as a heading's title's, or the word for a diagram where it has none, counted where an
// earlier heading, widget or diagram took it.
func (reader bodyReader) diagram(diagram content.Diagram) document.Diagram {
	return composedDiagram(diagram, reader.anchorFor(diagram.Caption, diagramAnchor))
}

// composedDiagram is a diagram laid out on a grid of its own, at an anchor.
func composedDiagram(diagram content.Diagram, live document.Anchor) document.Diagram {
	participants, messages := participantsOf(diagram), messagesOf(diagram)
	return document.Diagram{
		Alt: diagram.Alt, Caption: diagram.Caption, Participants: participants, Messages: messages,
		Width: layOut(participants, messages), Live: live,
	}
}

// participantsOf are the participants of a diagram, in their order across, each in a box as wide as its name, not yet
// at a column.
func participantsOf(diagram content.Diagram) []document.Participant {
	participants := make([]document.Participant, 0, len(diagram.Participants))
	for _, participant := range diagram.Participants {
		participants = append(participants, document.Participant{
			ID: participant.ID, Name: participant.Name, Ours: participant.Ours, Column: 0, Box: boxWidth(participant.Name),
		})
	}
	return participants
}

// messagesOf are the messages of a diagram, in their order down, none yet at a column.
func messagesOf(diagram content.Diagram) []document.Message {
	messages := make([]document.Message, 0, len(diagram.Messages))
	for _, message := range diagram.Messages {
		messages = append(messages, document.Message{From: message.From, To: message.To, Label: message.Label, New: message.New, LabelColumn: 0})
	}
	return messages
}

// layOut lays a diagram out in cells, setting each participant's column and each message's label's, and is its width:
// the first lifeline its box's left reach and the margin from the edge, each next one its gap after the one before;
// each label its offset past the lesser lifeline of its message; and the width past the last lifeline as far as its
// box or a message it sends itself reaches, then the margin. A diagram of no participant takes no cells. Several lists
// of messages over the one list of participants share the grid, each gap as wide as the widest of them needs.
func layOut(participants []document.Participant, messageLists ...[]document.Message) int {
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
func diagramGaps(participants []document.Participant, messageLists [][]document.Message) []int {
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
func widenGaps(gaps []int, places map[string]int, messages []document.Message) {
	for _, message := range messages {
		first, past := min(places[message.From], places[message.To]), max(places[message.From], places[message.To])
		switch {
		case first != past:
			share := ceilingQuotient(look.DiagramLabelOffset+look.CellsOf(message.Label)+look.DiagramLabelAir, past-first)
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
func selfRoom(messageLists [][]document.Message, id string) int {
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
func loopRoom(message document.Message) int {
	return look.DiagramLabelOffset + max(look.CellsOf(message.Label), look.DiagramSelfRoom+1) + look.DiagramLabelAir
}

// boxWidth is the cells a participant's box takes across: its name, and the padding either side.
func boxWidth(name string) int {
	return look.DiagramBoxPadding + look.CellsOf(name) + look.DiagramBoxPadding
}

// leftReach is how many cells of a box stand left of its lifeline, half its width rounded down.
func leftReach(width int) int {
	return width / boxHalves
}

// rightReach is how many cells of a box stand right of its lifeline: the rest but the lifeline's own.
func rightReach(width int) int {
	return width - leftReach(width) - 1
}

// ceilingQuotient is a count of cells shared among parts, each part's share rounded up.
func ceilingQuotient(cells, parts int) int {
	return (cells + parts - 1) / parts
}
