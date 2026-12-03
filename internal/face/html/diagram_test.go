package html

import (
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"

	"github.com/vrppaul/paranin/internal/document"
)

// A post's diagram is drawn on its page: its participants' names and its messages' labels as words of the drawing, and
// its alt text as the label of the one picture a screen reader hears.
func TestAPostsDiagramIsDrawnWithItsWordsAndHeardByItsAlt(test *testing.T) {
	diagram := document.Diagram{
		Alt: "The reader asks the page", Caption: "",
		Drawing: document.Drawing{
			Participants: []document.Participant{
				{ID: "Reader", Name: "Reader", Ours: true, Column: 4, Box: 8},
				{ID: "Page", Name: "The page", Ours: false, Column: 16, Box: 10},
			},
			Messages: []document.Message{{From: "Reader", To: "Page", Label: "a note", New: true, LabelColumn: 6}},
			Width:    22,
		},
		Live: document.Anchor{Page: document.PostPage("second"), Name: "diagram"},
	}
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

// The role of a drawing a screen reader hears as one picture, by its label
const drawnPictureRole = "img"
