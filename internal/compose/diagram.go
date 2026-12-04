package compose

import (
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
)

// diagram is a diagram of the body, and the post's page at its anchor: its caption's slug, as a heading's title's, or
// the word for a diagram where it has none, counted where an earlier heading, widget, diagram, chart, card or
// comparison took it.
func (reader bodyReader) diagram(diagram content.Diagram) document.Diagram {
	return document.Diagram{
		Alt: diagram.Alt, Caption: diagram.Caption, Drawing: drawingOf(diagram.Drawing), Live: reader.anchorFor(diagram.Caption, diagramAnchor),
	}
}

// drawingOf is a drawing of the content as the document holds it: facts alone, which a face lays out for its room by
// LayOut.
func drawingOf(drawing content.Drawing) document.Drawing {
	participants := make([]document.Participant, 0, len(drawing.Participants))
	for _, participant := range drawing.Participants {
		participants = append(participants, document.Participant{ID: participant.ID, Name: participant.Name, Ours: participant.Ours})
	}
	boxes := make([]document.Box, 0, len(drawing.Boxes))
	for _, box := range drawing.Boxes {
		boxes = append(boxes, document.Box{Name: box.Name, First: box.First, Last: box.Last})
	}
	messages := make([]document.Message, 0, len(drawing.Messages))
	for _, message := range drawing.Messages {
		messages = append(messages, document.Message{From: message.From, To: message.To, Label: message.Label, New: message.New, Refused: message.Refused})
	}
	return document.Drawing{Participants: participants, Boxes: boxes, Messages: messages}
}
