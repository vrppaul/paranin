package content

import (
	"slices"
	"strings"

	"github.com/yuin/goldmark/ast"
	extensionast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"go.yaml.in/yaml/v3"
)

// Compare is a comparison of variants a post shows as a block of its own (docs/FOUNDATION.md §5.4, Layout of a post):
// the sequence diagram of each, side by side, above the table that follows the block and compares them.
type Compare struct {
	// Alt is the words that stand for the comparison wherever it is not drawn
	Alt string
	// Caption is the line under the comparison; none where it writes none
	Caption  string
	Variants []Variant
}

// Variant is one way of the comparison: its title, which the table's header repeats, and its diagram.
type Variant struct {
	Title   string
	Diagram Diagram
}

// KindCompare is the kind of a comparison's node in a post's tree.
var KindCompare = ast.NewNodeKind("Compare") //nolint:gochecknoglobals // goldmark names a kind once, by a count it keeps, as its own extensions do

// CompareNode is a comparison where a post's tree holds it, read from its fenced block as the post is parsed: the
// comparison, and the faults its reading found, each at its line counted from the block's fence, which the load writes
// at the post's lines. The table it compares with stays the next node of the tree.
type CompareNode struct {
	ast.BaseBlock
	Compare Compare
	faults  readingFaults
}

// Kind implements ast.Node.Kind.
func (*CompareNode) Kind() ast.NodeKind {
	return KindCompare
}

// Dump implements ast.Node.Dump.
func (node *CompareNode) Dump(source []byte, level int) {
	ast.DumpHelper(node, source, level, nil, nil)
}

// The language a comparison's fenced block names, how a fault names a variant, and the fewest variants a comparison
// holds, since one compares with nothing
const (
	compareLanguage = "compare"
	variantWord     = "variant"
	fewestVariants  = 2
)

// The keys of a comparison's body, and of each variant
const (
	variantsKey = "variants"
	titleKey    = "title"
	diagramKey  = "diagram"
)

// compareKeys are the keys a comparison's body takes, alt text and caption among them.
func compareKeys() []string {
	return []string{altKey, captionKey, variantsKey}
}

// variantKeys are the keys a variant takes.
func variantKeys() []string {
	return []string{titleKey, diagramKey}
}

// compareReading reads each fenced block of a post's tree whose language is compare into a comparison's node as the
// post is parsed, so nothing changes the tree after the load: never a block of code, whatever its body holds.
type compareReading struct{}

// Transform implements parser.ASTTransformer: each comparison's fenced block, wherever it stands, becomes its node.
func (compareReading) Transform(tree *ast.Document, reader text.Reader, _ parser.Context) {
	written := Markdown{Source: reader.Source(), Tree: tree}
	for _, fence := range fencesIn(written, tree, compareLanguage) {
		fence.Parent().ReplaceChild(fence.Parent(), fence, readCompare(written.Source, fence))
	}
}

// readCompare reads a comparison's fenced block into its node at the block's place: a body that is a mapping of the
// keys a comparison takes, none else.
func readCompare(source []byte, fence *ast.FencedCodeBlock) *CompareNode {
	props := &propsReading{block: compareWord, body: fencedBody(source, fence.Lines()), faults: nil}
	compare := Compare{Alt: "", Caption: "", Variants: []Variant{}}
	if mapping, isMapping := props.mapping(); isMapping {
		props.inspect(mapping)
		props.refuseUnknownKeys(mapping, compareKeys())
		compare = props.compare(mapping)
	}
	node := &CompareNode{BaseBlock: ast.BaseBlock{}, Compare: compare, faults: props.faults}
	node.SetPos(fence.Pos())
	return node
}

// compare is the comparison a body's mapping writes, each key held to its form.
func (reading *propsReading) compare(props *yaml.Node) Compare {
	return Compare{
		Alt:      reading.altText(props),
		Caption:  reading.optionalLine(props, captionKey),
		Variants: reading.variants(props),
	}
}

// variants are the ways a comparison compares, a list of at least two, in the order written.
func (reading *propsReading) variants(props *yaml.Node) []Variant {
	variants := []Variant{}
	list, written := valueOf(props, variantsKey)
	switch {
	case !written:
		reading.faults.add(fenceOffset, FaultEmpty, blockKeyMissingProblem, reading.block, variantsKey)
		return variants
	case list.Kind != yaml.SequenceNode:
		reading.faults.add(list.Line, FaultMisshapen, blockListProblem, reading.block, variantsKey)
		return variants
	case len(list.Content) < fewestVariants:
		reading.faults.add(list.Line, FaultMisshapen, fewVariantsProblem, reading.block, fewestVariants)
	}
	for _, item := range list.Content {
		variants = append(variants, reading.variant(item))
	}
	return variants
}

// variant is a variant a list's item writes: a mapping of its title and its diagram.
func (reading *propsReading) variant(item *yaml.Node) Variant {
	if item.Kind != yaml.MappingNode {
		reading.faults.add(item.Line, FaultMisshapen, blockMappingKeyProblem, reading.block, variantWord)
		return Variant{Title: "", Diagram: emptyDiagram()}
	}
	reading.refuseUnknownKeys(item, variantKeys())
	return Variant{Title: reading.requiredLine(item, titleKey, item.Line), Diagram: reading.diagram(item)}
}

// diagram is the sequence diagram a variant writes, as a mermaid block's body is, one literal block of YAML, so its
// lines stay lines. Each fault of its reading stands at the line the post writes it on, counted from the line its
// scalar opens on.
func (reading *propsReading) diagram(variant *yaml.Node) Diagram {
	written, isWritten := valueOf(variant, diagramKey)
	switch {
	case !isWritten:
		reading.faults.add(variant.Line, FaultEmpty, blockKeyMissingProblem, reading.block, diagramKey)
		return emptyDiagram()
	case written.Kind != yaml.ScalarNode || written.Style&yaml.LiteralStyle == 0:
		reading.faults.add(written.Line, FaultMisshapen, variantDiagramProblem)
		return emptyDiagram()
	}
	sequence := newSequenceReading()
	sequence.read([]byte(written.Value))
	for _, fault := range sequence.faults {
		reading.faults = append(reading.faults, readingFault{offset: written.Line + fault.offset, kind: fault.kind, problem: fault.problem})
	}
	return sequence.diagram
}

// inspectCompare holds a comparison to a block of the post's own, writes the faults its reading found at the post's
// lines, and holds it to the table of its variants that follows it.
func (checked *bodyInspection) inspectCompare(compare *CompareNode) {
	line := checked.lineOf(compare)
	checked.inspectReadBlock(compare, line, compare.faults, compareWord)
	if !checked.isFollowedByItsTable(compare) {
		checked.inspection.addAtLine(line, FaultNoComparison, compareTableProblem)
	}
}

// isFollowedByItsTable is whether the next block of a comparison is a table whose header has one cell more than the
// comparison has variants, the cells after the first reading as their titles, in order.
func (checked *bodyInspection) isFollowedByItsTable(compare *CompareNode) bool {
	table, isTable := compare.NextSibling().(*extensionast.Table)
	if !isTable {
		return false
	}
	header, isHeader := table.FirstChild().(*extensionast.TableHeader)
	if !isHeader {
		return false
	}
	titles := []string{}
	for _, variant := range compare.Compare.Variants {
		titles = append(titles, strings.TrimSpace(variant.Title))
	}
	cells := []string{}
	for cell := header.FirstChild(); cell != nil; cell = cell.NextSibling() {
		cells = append(cells, plainWords(cell, checked.body.Source))
	}
	return len(cells) == len(titles)+1 && slices.Equal(cells[1:], titles)
}

// plainWords are the words a node holds, its marks left out, as a reader reads them, trimmed.
func plainWords(node ast.Node, source []byte) string {
	var words strings.Builder
	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		if written, isText := child.(*ast.Text); isText {
			words.WriteString(Resolved(written.Segment.Value(source)))
		} else {
			words.WriteString(plainWords(child, source))
		}
	}
	return strings.TrimSpace(words.String())
}
