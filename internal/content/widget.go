package content

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// Widget is an island a post shows as a block of its own (docs/FOUNDATION.md §5.4, Layout of a post): the component of
// web/src/widgets it names, its alt text, which stands for it wherever it does not run, its caption, none where it
// has none, and its props, held to their form as the post loads.
type Widget struct {
	Name    string
	Alt     string
	Caption string
	// Props are a JSON object of every prop the block writes but its alt text and caption, in their written order
	Props json.RawMessage
}

// ShownWidget is a widget where a post's file shows it: the widget, and the file and the line of its block's fence.
type ShownWidget struct {
	Widget Widget
	File   string
	Line   int
}

// KindWidget is the kind of a widget's node in a post's tree.
var KindWidget = ast.NewNodeKind("Widget") //nolint:gochecknoglobals // goldmark names a kind once, by a count it keeps, as its own extensions do

// WidgetNode is a widget where a post's tree holds it, read from its fenced block as the post is parsed: the widget,
// and the faults its reading found, each at its line counted from the block's fence, which the load writes at the
// post's lines.
type WidgetNode struct {
	ast.BaseBlock
	Widget Widget
	faults readingFaults
}

// Kind implements ast.Node.Kind.
func (*WidgetNode) Kind() ast.NodeKind {
	return KindWidget
}

// Dump implements ast.Node.Dump.
func (node *WidgetNode) Dump(source []byte, level int) {
	ast.DumpHelper(node, source, level, nil, nil)
}

// The language a widget's fenced block names, and how the component named after it is written, as Svelte names one: a
// capital letter, then letters and digits
const (
	widgetLanguage    = "widget"
	widgetNamePattern = `^[A-Z][A-Za-z0-9]*$`
)

// widgetReading reads each fenced block of a post's tree whose language is widget into a widget's node as the post is
// parsed, so nothing changes the tree after the load. It holds the form a component's name is written in, compiled
// once for every post the parser reads.
type widgetReading struct {
	name *regexp.Regexp
}

// Transform implements parser.ASTTransformer: each widget's fenced block, wherever it stands, becomes its node.
func (reading widgetReading) Transform(tree *ast.Document, reader text.Reader, _ parser.Context) {
	written := Markdown{Source: reader.Source(), Tree: tree}
	for _, fence := range fencesIn(written, tree, widgetLanguage) {
		fence.Parent().ReplaceChild(fence.Parent(), fence, reading.read(written.Source, fence))
	}
}

// read reads a widget's fenced block into its node at the block's place: the component it names, and a body that is a
// mapping of its props, a line of alt text and a line of caption among them, written as blockReading holds them, the
// rest kept as JSON.
func (reading widgetReading) read(source []byte, fence *ast.FencedCodeBlock) *WidgetNode {
	info := string(fence.Info.Segment.Value(source))
	props := newBlockReading(widgetWord, fencedBody(source, fence.Lines()))
	_, name, _ := strings.Cut(info, languageEnd)
	if !reading.name.MatchString(name) {
		props.faults.add(fenceOffset, FaultNotAWidgetName, widgetNameProblem, info)
	}
	widget := Widget{Name: name, Alt: "", Caption: "", Props: nil}
	if mapping, isMapping := props.mapping(); isMapping {
		props.inspect(mapping)
		widget.Alt, widget.Caption, widget.Props = props.altText(mapping), props.optionalLine(mapping, captionKey), props.propsJSON(mapping)
	}
	node := &WidgetNode{BaseBlock: ast.BaseBlock{}, Widget: widget, faults: props.faults}
	node.SetPos(fence.Pos())
	return node
}

// inspectWidget holds a widget to a block of the post's own, never inside a quote, a list's item or a footnote, writes
// the faults its reading found at the post's lines, and keeps where it is shown.
func (checked *bodyInspection) inspectWidget(widget *WidgetNode) {
	line := checked.lineOf(widget)
	checked.shown.widgets = append(checked.shown.widgets, ShownWidget{Widget: widget.Widget, File: checked.inspection.file, Line: line})
	checked.inspectReadBlock(widget, line, widget.faults, widgetWord)
}
