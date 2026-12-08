package html

import (
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// A post's diagram or chart is drawn on its page: its participants' or parts' names and its labels as words of the
// drawing, and its alt text as the label of the one picture a screen reader hears.
func TestAPostsDrawingIsDrawnWithItsWordsAndHeardByItsAlt(test *testing.T) {
	cases := []struct {
		name  string
		block document.Block
		alt   string
		words []string
	}{
		{
			name: "a diagram", block: diagramOf(document.Participant{ID: "Reader", Name: "Reader", Ours: true}, []document.Box{}, "a note"),
			alt: "The reader asks the page", words: []string{"Reader", "The page", "a note"},
		},
		{
			name:  "a diagram of a box",
			block: diagramOf(document.Participant{ID: "Reader", Name: "Reader", Ours: false}, []document.Box{{Name: "The reading side", First: "Reader", Last: "Reader"}}, "a note"),
			alt:   "The reader asks the page", words: []string{"Reader", "The reading side", "The page", "a note"},
		},
		{name: "a chart", block: chartOf(), alt: "The reader asks the page, which answers", words: []string{"Reader", "The page", "asks", "thinks", "answers"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			root := parsedPage(test, postOf(test, fixtureWriter(test), seriesPost(testCase.block), nil))
			heard := elementsWhere(root, func(node *xhtml.Node) bool {
				return attributeOf(node, roleAttribute) == drawnPictureRole && attributeOf(node, labelAttribute) == testCase.alt
			})
			drawn := textContent(soleElement(test, heard, "the drawing heard by its alt"))
			for _, word := range testCase.words {
				if !strings.Contains(drawn, word) {
					test.Errorf("the %s draws %q, want %q among its words", testCase.name, drawn, word)
				}
			}
		})
	}
}

// The stylesheet turns from a drawing laid out for the column to one laid out for a phone's where the figure grows
// narrower than the column's room at its least share, with its ground's padding: both of its container queries turn
// there, in ems of the small text, to a hundredth, so the two never drift apart.
func TestTheStylesheetTurnsToThePhonesLayoutWhereTheColumnsNoLongerHolds(test *testing.T) {
	stylesheet, err := os.ReadFile(diagramStylesheet)
	if err != nil {
		test.Fatalf("read the diagram's stylesheet: %v", err)
	}
	turns := regexp.MustCompile(containerTurn).FindAllStringSubmatch(string(stylesheet), -1)
	least := (diagramRoom*drawingLeastShare + groundSides*look.Cell2) * look.FaceAdvance
	want := strconv.FormatFloat(math.Round(least*hundredths)/hundredths, 'f', -1, floatBits)
	if len(turns) != containerQueries {
		test.Fatalf("the stylesheet holds %d container queries of the diagram, want %d", len(turns), containerQueries)
	}
	for _, turn := range turns {
		if turn[1] != want {
			test.Errorf("a container query of the diagram turns at %qem, want %qem", turn[1], want)
		}
	}
}

// Where the diagram's stylesheet stands from this package, how a container query of the figure writes its width, how
// many it holds, the column's hidden below the width and the phone's from it, and how finely it writes the width
const (
	diagramStylesheet = "../../../web/src/ui/diagram.css"
	containerTurn     = `@container diagram \(width (?:<|>=) ([0-9.]+)em\)`
	containerQueries  = 2
	hundredths        = 100
)

// diagramOf is a diagram of one participant and a page, the boxes given round them, the participant saying a label to
// the page.
func diagramOf(participant document.Participant, boxes []document.Box, label string) document.Diagram {
	return document.Diagram{
		Alt: "The reader asks the page", Caption: "",
		Drawing: document.Drawing{
			Participants: []document.Participant{participant, {ID: "Page", Name: "The page", Ours: false}},
			Boxes:        boxes,
			Messages:     []document.Message{{From: participant.ID, To: "Page", Label: label, New: true, Refused: false}},
		},
		Live: document.Anchor{Page: document.PostPage("second"), Name: "diagram"},
	}
}

// chartOf is a chart of a reader and a page: the reader asks the page, the page thinks, and answers the reader back.
func chartOf() document.Chart {
	return document.Chart{
		Alt: "The reader asks the page, which answers", Caption: "",
		Parts: []document.ChartPart{{ID: "Reader", Name: "Reader", Ours: true}, {ID: "Page", Name: "The page", Ours: false}},
		Edges: []document.ChartEdge{
			{From: "Reader", To: "Page", Label: "asks", Kind: document.ChartStep},
			{From: "Page", To: "Page", Label: "thinks", Kind: document.ChartLoop},
			{From: "Page", To: "Reader", Label: "answers", Kind: document.ChartReturn},
		},
		Live: document.Anchor{Page: document.PostPage("second"), Name: "chart"},
	}
}

// The role of a drawing a screen reader hears as one picture, by its label
const drawnPictureRole = "img"
