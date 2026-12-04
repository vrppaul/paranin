package content

import (
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
)

// Chart is a chart of parts and what passes between them a post shows as a block of its own (docs/FOUNDATION.md §5.4,
// Layout of a post), read from the subset of mermaid's flowchart LR every face draws and mermaid reads alike: its parts
// in a chain, in the order declared, each edge joining a part to the next, a part to itself, or, once, the last part
// back to the first.
type Chart struct {
	// Alt is the words that stand for the chart wherever it is not drawn, its accDescr
	Alt string
	// Caption is the line under the chart, its accTitle; none where it writes none
	Caption string
	Parts   []ChartPart
	Edges   []ChartEdge
}

// ChartPart is one part of a chart, in its place along the chain.
type ChartPart struct {
	// ID is what the chart's edges name the part by
	ID   string
	Name string
	// Ours is whether the part is the post's author's own, marked by %% ours before its line
	Ours bool
}

// ChartEdge is what passes from one part of a chart to another, or to itself.
type ChartEdge struct {
	// From and To are the ids of the parts the edge leaves and reaches
	From string
	To   string
	// Label is what passes, written between the arrow's bars; none where the arrow has none
	Label string
}

// KindChart is the kind of a chart's node in a post's tree.
var KindChart = ast.NewNodeKind("Chart") //nolint:gochecknoglobals // goldmark names a kind once, by a count it keeps, as its own extensions do

// ChartNode is a chart where a post's tree holds it, read from its fenced block as the post is parsed: the chart, and
// the faults its reading found, each at its line counted from the block's fence, which the load writes at the post's
// lines.
type ChartNode struct {
	ast.BaseBlock
	Chart  Chart
	faults readingFaults
}

// Kind implements ast.Node.Kind.
func (*ChartNode) Kind() ast.NodeKind {
	return KindChart
}

// Dump implements ast.Node.Dump.
func (node *ChartNode) Dump(source []byte, level int) {
	ast.DumpHelper(node, source, level, nil, nil)
}

// The line a chart's body opens with, as mermaid writes it: a flowchart drawn left to right
const chartHeader = "flowchart LR"

// How mermaid writes a chart's own lines: a part, its id, then its name between square brackets; and an edge, its two
// parts joined by the one arrow the site draws, its label between bars after the arrow where it has one
const (
	nameOpens  = "["
	nameCloses = "]"
	chartArrow = "-->"
	labelBar   = "|"
)

// What mermaid reads as a mark of its own inside a part's name or an edge's label: the brackets, braces and parentheses
// of its shapes, the bars round a label and the quotes round a text
const chartTextMarks = `[](){}|"`

// What mermaid lets an id hold besides letters and digits
const idJoiner = '_'

// chartOpening is how a chart's body opens, with flowchart LR, which the faults of a mermaid block that opens otherwise
// name.
func chartOpening() opening {
	return opening{header: chartHeader, otherProblem: mermaidOpeningProblem, noLineProblem: mermaidEmptyProblem}
}

// readChart reads a mermaid block's body into a chart's node.
func readChart(body []byte) *ChartNode {
	reading := chartReading{
		mermaidLines: newMermaidLines(chartOpening(), chartIdleMarkProblem),
		chart:        Chart{Alt: "", Caption: "", Parts: []ChartPart{}, Edges: []ChartEdge{}},
		places:       map[string]int{}, drawn: []placedEdge{},
	}
	reading.readLines(body, reading.readStatement)
	if reading.headed && !reading.written[altKeyword] {
		reading.faults.add(fenceOffset, FaultNoAlt, diagramAltProblem)
	}
	reading.chainEdges()
	return &ChartNode{BaseBlock: ast.BaseBlock{}, Chart: reading.chart, faults: reading.faults}
}

// placedEdge is an edge as its line wrote it, waiting for the chain to be known whole: its line, and the edge.
type placedEdge struct {
	line diagramLine
	edge ChartEdge
}

// chartReading reads a chart's body line by line, holding what it has read so far.
type chartReading struct {
	mermaidLines
	chart Chart
	// places are the parts' places along the chain, by their ids, of the parts declared so far
	places map[string]int
	// drawn are the edges whose lines read, in order, which the chain holds or refuses once every part is declared
	drawn []placedEdge
}

// readStatement reads a line of the chart after flowchart LR by its form: its alt text, its caption, a part declared,
// or an edge, which any other line fails to be. The alt text and the caption take the rest of their line whole, as
// mermaid reads them; any other line holding a mark mermaid reads otherwise is refused whatever its form, and the
// directives waiting for it go with it unfaulted, since each did stand before a line.
func (reading *chartReading) readStatement(line diagramLine) {
	alt, isAlt := strings.CutPrefix(line.words, altKeyword)
	caption, isCaption := strings.CutPrefix(line.words, captionKeyword)
	switch {
	case isAlt:
		reading.takeMarks(noDirective)
		reading.chart.Alt = reading.keywordLine(line.offset, altKeyword, alt)
	case isCaption:
		reading.takeMarks(noDirective)
		reading.chart.Caption = reading.keywordLine(line.offset, captionKeyword, caption)
	case reading.refusesMarks(line, line.words, lineMarks):
		reading.marks = nil
	case strings.Contains(line.words, chartArrow):
		reading.takeMarks(noDirective)
		reading.readEdge(line)
	default:
		reading.declare(line, reading.takeMarks(oursDirective))
	}
}

// declare takes a part into the chart's next place along the chain, by its id and the name between its brackets; a
// part declared already is a fault.
func (reading *chartReading) declare(line diagramLine, ours bool) {
	id, rest, isNamed := strings.Cut(line.words, nameOpens)
	name, isClosed := strings.CutSuffix(rest, nameCloses)
	name = strings.TrimSpace(name)
	switch {
	case !isNamed || !isClosed || !isChartID(id) || name == "":
		reading.faults.add(line.offset, FaultUnknownDiagramLine, chartLineProblem, line.words)
	case reading.refusesMarks(line, name, chartTextMarks):
	case reading.isDeclared(id):
		reading.faults.add(line.offset, FaultNamedTwice, partTwiceProblem, id)
	default:
		reading.places[id] = len(reading.chart.Parts)
		reading.chart.Parts = append(reading.chart.Parts, ChartPart{ID: id, Name: name, Ours: ours})
	}
}

// readEdge reads a line as an edge from one part to another or to itself by the one arrow the site draws, its label
// between bars after the arrow where it has one; each part it names is declared before it.
func (reading *chartReading) readEdge(line diagramLine) {
	from, rest, _ := strings.Cut(line.words, chartArrow)
	from, rest = strings.TrimSpace(from), strings.TrimSpace(rest)
	label, to, isLabelled := "", rest, false
	if barred, isBarred := strings.CutPrefix(rest, labelBar); isBarred {
		label, to, isLabelled = strings.Cut(barred, labelBar)
	}
	label, to = strings.TrimSpace(label), strings.TrimSpace(to)
	switch {
	case strings.HasPrefix(rest, labelBar) && !isLabelled, !isChartID(from), !isChartID(to):
		reading.faults.add(line.offset, FaultUnknownDiagramLine, chartLineProblem, line.words)
	case reading.refusesMarks(line, label, chartTextMarks):
	case !reading.isDeclared(from):
		reading.faults.add(line.offset, FaultNamesNothing, undeclaredPartProblem, line.words, from)
	case !reading.isDeclared(to):
		reading.faults.add(line.offset, FaultNamesNothing, undeclaredPartProblem, line.words, to)
	default:
		reading.drawn = append(reading.drawn, placedEdge{line: line, edge: ChartEdge{From: from, To: to, Label: label}})
	}
}

// isDeclared is whether a line declared a part by an id before.
func (reading *chartReading) isDeclared(id string) bool {
	_, isDeclared := reading.places[id]
	return isDeclared
}

// edgeEnds are the places along the chain of the two parts an edge joins, the one it leaves and the one it reaches.
type edgeEnds struct {
	from int
	to   int
}

// chainEdges takes into the chart, in their order, the edges the chain draws, by their parts' places along it: a step
// from a part to the next, a loop on a part, and the return from the last part to the first, each once, since the chart
// draws one arrow between two parts. Any other edge is a fault at its line.
func (reading *chartReading) chainEdges() {
	last := len(reading.chart.Parts) - 1
	joined := map[edgeEnds]bool{}
	for _, placed := range reading.drawn {
		ends := edgeEnds{from: reading.places[placed.edge.From], to: reading.places[placed.edge.To]}
		switch {
		case ends.to != ends.from+1 && ends.to != ends.from && (ends.from != last || ends.to != 0):
			reading.faults.add(placed.line.offset, FaultNotAChain, chainProblem, placed.line.words)
		case joined[ends]:
			reading.faults.add(placed.line.offset, FaultNotAChain, joinedTwiceProblem, placed.line.words)
		default:
			joined[ends] = true
			reading.chart.Edges = append(reading.chart.Edges, placed.edge)
		}
	}
}

// isChartID is whether words name a part as mermaid reads an id: letters, digits and the joiner, one word of them.
func isChartID(words string) bool {
	return words != "" && !strings.ContainsFunc(words, isOutsideID)
}

// isOutsideID is whether a character stands outside an id of a chart's part.
func isOutsideID(character rune) bool {
	return !unicode.IsLetter(character) && !unicode.IsDigit(character) && character != idJoiner
}
