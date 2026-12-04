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
	if laid.Stacked {
		test.Fatalf("the chart is stacked in a room of %d cells, want a row", spaciousRoom)
	}
	for place := 1; place < len(laid.Parts); place++ {
		before, after := laid.Parts[place-1].Box, laid.Parts[place].Box
		if after.Top != before.Top || after.Left < before.Left+before.Width {
			test.Errorf("part %d's box stands at row %d from cell %d, part %d's at row %d from cell %d to %d; want one row, in order",
				place, after.Top, after.Left, place-1, before.Top, before.Left, before.Left+before.Width-1)
		}
	}
	if !slices.ContainsFunc(laid.Edges, func(edge LaidEdge) bool { return edge.From == "M" && edge.To == "R" && len(edge.Path) > 1 }) {
		test.Errorf("the chart's edges are %+v, want the return from M to R drawn among them", laid.Edges)
	}
}

// A chart whose row does not fit its room even wrapped stands in a column within the room: each part under the one
// before.
func TestAChartStandsInAColumnWhereTheRowDoesNotFit(test *testing.T) {
	laid := LayOutChart(composedChart(test, paymentChart), columnRoom)
	if !laid.Stacked || laid.Width > columnRoom {
		test.Fatalf("the chart is stacked: %t and %d cells wide, want stacked within %d", laid.Stacked, laid.Width, columnRoom)
	}
	for place := 1; place < len(laid.Parts); place++ {
		above, below := laid.Parts[place-1].Box, laid.Parts[place].Box
		if below.Top < above.Top+above.Height {
			test.Errorf("part %d's box starts at row %d, inside part %d's, which ends at row %d", place, below.Top, place-1, above.Top+above.Height-1)
		}
	}
}

// Where the row of parts is wider than its room, its labels wrap, the widest first, and the row then fits.
func TestARowWrapsItsLabelsToFitItsRoom(test *testing.T) {
	chart := composedChart(test, paymentChart)
	room := LayOutChart(chart, spaciousRoom).Width - 1
	laid := LayOutChart(chart, room)
	wrapped := slices.ContainsFunc(laid.Edges, func(edge LaidEdge) bool { return len(edge.Lines) > 1 })
	if laid.Stacked || laid.Width > room || !wrapped {
		test.Errorf("the chart is stacked: %t, %d cells wide in a room of %d, a label wrapped: %t; want a row within the room, a label wrapped",
			laid.Stacked, laid.Width, room, wrapped)
	}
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
