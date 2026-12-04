package content

import (
	"reflect"
	"testing"
)

// The start of a chart of three parts, A, B and C, whose lines after the fence are the post's 13th to 17th, so a line
// after them is its 18th
const chainOfThree = "flowchart LR\naccDescr: A chain.\nA[A]\nB[B]\nC[C]\n"

// A mermaid block that opens with flowchart LR reads as a chart: its alt text and caption, its parts in the order
// declared, each with its id, its name and whether it is ours, and its edges in order, each from and to its parts' ids,
// with its label, none where it has none, and the step of the chain it is: a step to the next part, a loop on a part
// and the return from the last to the first.
func TestAMermaidFlowchartReadsAsAChart(test *testing.T) {
	body := "flowchart LR\n" +
		"    accTitle: Who pays\n" +
		"    accDescr: The resource answers the agent, which asks for permission.\n" +
		"    R[Resource]\n" +
		"    A[Agent]\n" +
		"    %% ours\n" +
		"    P[Permission: the human or the rules]\n" +
		"    R -->|402: /reports/2026-q3, 0.50 USD| A\n" +
		"    A -->|needed? worth it?| A\n" +
		"    A --> P\n" +
		"    P -->|payment| R\n"
	want := Chart{
		Alt: "The resource answers the agent, which asks for permission.", Caption: "Who pays",
		Parts: []ChartPart{
			{ID: "R", Name: "Resource", Ours: false},
			{ID: "A", Name: "Agent", Ours: false},
			{ID: "P", Name: "Permission: the human or the rules", Ours: true},
		},
		Edges: []ChartEdge{
			{From: "R", To: "A", Label: "402: /reports/2026-q3, 0.50 USD", Kind: ChartStep},
			{From: "A", To: "A", Label: "needed? worth it?", Kind: ChartLoop},
			{From: "A", To: "P", Label: "", Kind: ChartStep},
			{From: "P", To: "R", Label: "payment", Kind: ChartReturn},
		},
	}
	written := sampleWith(test, samplePost, "Its text.", "```mermaid\n"+body+"```")
	snapshot, err := Load(writtenFile(fixtureFolder(test), samplePostFile, written))
	if err != nil {
		test.Fatalf("Load with the chart %q = %v, want no error", body, err)
	}
	// the chart stands in place of the sample's last paragraph
	last := postNamed(test, snapshot, "", samplePostSlug).Body.Tree.LastChild()
	node, isChart := last.(*ChartNode)
	if !isChart {
		test.Fatalf("the chart %q reads as a %v, want a chart", body, last.Kind())
	}
	if !reflect.DeepEqual(node.Chart, want) {
		test.Errorf("the chart %q reads as\n%+v\nwant\n%+v", body, node.Chart, want)
	}
}
