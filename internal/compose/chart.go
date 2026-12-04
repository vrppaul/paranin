package compose

import (
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
)

// chart is a chart of the body as the document holds it, facts alone, which a face lays out for its room by
// LayOutChart; and the post's page at its anchor: its caption's slug, as a heading's title's, or the word for a chart
// where it has none, counted where an earlier heading, widget, diagram or chart took it.
func (reader bodyReader) chart(chart content.Chart) document.Chart {
	parts := make([]document.ChartPart, 0, len(chart.Parts))
	for _, part := range chart.Parts {
		parts = append(parts, document.ChartPart{ID: part.ID, Name: part.Name, Ours: part.Ours})
	}
	edges := make([]document.ChartEdge, 0, len(chart.Edges))
	for _, edge := range chart.Edges {
		edges = append(edges, document.ChartEdge{From: edge.From, To: edge.To, Label: edge.Label, Kind: chartEdgeKinds()[edge.Kind]})
	}
	return document.Chart{Alt: chart.Alt, Caption: chart.Caption, Parts: parts, Edges: edges, Live: reader.anchorFor(chart.Caption, chartAnchor)}
}

// chartEdgeKinds are the steps of a chart's chain an edge may be, as the document names them.
func chartEdgeKinds() map[content.ChartEdgeKind]document.ChartEdgeKind {
	return map[content.ChartEdgeKind]document.ChartEdgeKind{
		content.ChartStep: document.ChartStep, content.ChartLoop: document.ChartLoop, content.ChartReturn: document.ChartReturn,
	}
}
