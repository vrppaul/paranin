package html

import (
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// The tag of a line of words inside a drawing's text
const lineOfWordsTag = "tspan"

// A post's diagram is drawn on its page: its participants' names and its messages' labels as words of the drawing, and
// its alt text as the label of the one picture a screen reader hears.
func TestAPostsDiagramIsDrawnWithItsWordsAndHeardByItsAlt(test *testing.T) {
	diagram := diagramOf(document.Participant{ID: "Reader", Name: "Reader", Ours: true}, "a note")
	root := parsedPage(test, postOf(test, fixtureWriter(test), seriesPost(diagram), nil))
	heard := elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == drawingTag && attributeOf(node, roleAttribute) == drawnPictureRole && attributeOf(node, labelAttribute) == diagram.Alt
	})
	drawn := textContent(soleElement(test, heard, "the drawing heard by the diagram's alt"))
	for _, word := range []string{"Reader", "The page", "a note"} {
		if !strings.Contains(drawn, word) {
			test.Errorf("the diagram draws %q, want %q among its words", drawn, word)
		}
	}
}

// A label wider than the column is drawn on more than one line, by words, so the diagram fits the column.
func TestALabelWiderThanTheColumnIsDrawnOnMoreThanOneLine(test *testing.T) {
	label := strings.Repeat("a long label of words ", look.ColumnInSmallCells/len("a long label of words ")+1)
	label = strings.TrimSpace(label)
	diagram := diagramOf(document.Participant{ID: "Reader", Name: "Reader", Ours: false}, label)
	root := parsedPage(test, postOf(test, fixtureWriter(test), seriesPost(diagram), nil))
	lines := elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == lineOfWordsTag && strings.Contains(label, textContent(node)) && textContent(node) != label
	})
	whole := elementsWhere(root, func(node *xhtml.Node) bool { return node.Data == lineOfWordsTag && textContent(node) == label })
	if len(lines) < 2 || len(whole) != 0 {
		test.Errorf("the label of %d cells is drawn on %d lines of its words and %d whole, want it on several, none whole", len(label), len(lines), len(whole))
	}
}

// diagramOf is a diagram of one participant and a page, the participant saying a label to the page.
func diagramOf(participant document.Participant, label string) document.Diagram {
	return document.Diagram{
		Alt: "The reader asks the page", Caption: "",
		Drawing: document.Drawing{
			Participants: []document.Participant{participant, {ID: "Page", Name: "The page", Ours: false}},
			Messages:     []document.Message{{From: participant.ID, To: "Page", Label: label, New: true}},
		},
		Live: document.Anchor{Page: document.PostPage("second"), Name: "diagram"},
	}
}

// The role of a drawing a screen reader hears as one picture, by its label
const drawnPictureRole = "img"
