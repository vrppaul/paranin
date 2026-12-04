package compose

import (
	"slices"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
)

// The chart of an agent's payment a post draws: a resource, the agent, the permission and the money, each step's
// payload on its arrow, the agent's thinking a loop, and the payment the return from the money to the resource
const paymentChart = "R[Resource]\nA[Agent]\n%% ours\nP[Permission: the human or the rules]\n%% ours\nM[Money: access to the account]\n" +
	"R -->|402: /reports/2026-q3, 0.50 USD, pay.example.com, card/bank/usdc| A\nA -->|needed? worth it?| A\n" +
	"A -->|please pay: the terms| P\nP -->|allowed| M\nM -->|payment| R\n"

// A room the payment chart's row of parts does not fit, even wrapped, which its column does
const columnRoom = 50

// A chart stands in a row where the room holds the row: its parts left to right in their order, on one row, and the
// return drawn from the last part to the first.
func TestAChartStandsInARowWhereTheRoomHoldsTheRow(test *testing.T) {
	laid := LayOutChart(composedChart(test, paymentChart), spaciousRoom)
	if !standInARow(laid.Parts) {
		test.Errorf("the parts' boxes stand at %+v, want them on one row, left to right in their order", boxesOf(laid.Parts))
	}
	if !slices.ContainsFunc(laid.Edges, func(edge LaidEdge) bool { return edge.From == "M" && edge.To == "R" && len(edge.Path) > 1 }) {
		test.Errorf("the chart's edges are %+v, want the return from M to R drawn among them", laid.Edges)
	}
}

// A chart whose row does not fit its room even wrapped stands in a column within the room: each part under the one
// before.
func TestAChartStandsInAColumnWhereTheRowDoesNotFit(test *testing.T) {
	laid := LayOutChart(composedChart(test, paymentChart), columnRoom)
	if !standInAColumn(laid.Parts) || laid.Width > columnRoom {
		test.Errorf("the parts' boxes stand at %+v in a chart %d cells wide, want each under the one before, within %d", boxesOf(laid.Parts), laid.Width, columnRoom)
	}
}

// Where the row of parts is wider than its room, its labels wrap, the widest first, and the row then fits; a row
// exactly as wide as its room fits it, and stands as it is.
func TestARowWrapsItsLabelsToFitItsRoom(test *testing.T) {
	chart := composedChart(test, paymentChart)
	unwrapped := LayOutChart(chart, spaciousRoom).Width
	cases := []struct {
		name    string
		room    int
		wrapped bool
	}{
		{name: "a room a cell narrower than the row", room: unwrapped - 1, wrapped: true},
		{name: "a room as wide as the row", room: unwrapped, wrapped: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			laid := LayOutChart(chart, testCase.room)
			wrapped := slices.ContainsFunc(laid.Edges, func(edge LaidEdge) bool { return len(edge.Lines) > 1 })
			if !standInARow(laid.Parts) || laid.Width > testCase.room || wrapped != testCase.wrapped {
				test.Errorf("the parts' boxes stand at %+v in a chart %d cells wide in a room of %d, a label wrapped: %t; want a row within the room, a label wrapped: %t",
					boxesOf(laid.Parts), laid.Width, testCase.room, wrapped, testCase.wrapped)
			}
		})
	}
}

// standInARow is whether parts' boxes stand on one row, each right of the one before.
func standInARow(parts []LaidPart) bool {
	for place := 1; place < len(parts); place++ {
		before, after := parts[place-1].Box, parts[place].Box
		if after.Top != before.Top || after.Left < before.Left+before.Width {
			return false
		}
	}
	return true
}

// standInAColumn is whether parts' boxes stand one under another, each below the one before.
func standInAColumn(parts []LaidPart) bool {
	for place := 1; place < len(parts); place++ {
		above, below := parts[place-1].Box, parts[place].Box
		if below.Top < above.Top+above.Height {
			return false
		}
	}
	return true
}

// boxesOf are the boxes of parts, in their order.
func boxesOf(parts []LaidPart) []GridBox {
	boxes := make([]GridBox, 0, len(parts))
	for _, part := range parts {
		boxes = append(boxes, part.Box)
	}
	return boxes
}

// composedChart is the chart a post of the parts and edges written composes to, as its only block.
func composedChart(test *testing.T, written string) document.Chart {
	test.Helper()
	body := "```mermaid\nflowchart LR\naccDescr: The chart laid out.\n" + written + "```\n"
	blocks := postNamed(test, SiteOf(Prepare(withSamplePost(test, samplePostFields+"status: published\n---\n"+body)), publicOnTheDay()).Own.Posts, samplePostSlug).Blocks
	chart, isChart := blocks[0].(document.Chart)
	if !isChart {
		test.Fatalf("the post %q composes to %#v, want a chart", body, blocks)
	}
	return chart
}
