package content

import (
	"fmt"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// readingFault is a fault the reading of a block, a widget's, a diagram's, a chart's, a card's or a comparison's,
// found: its line counted from the block's fence, its kind, and what is wrong.
type readingFault struct {
	offset  int
	kind    FaultKind
	problem string
}

// readingFaults are the faults a block's reading found as the post was parsed.
type readingFaults []readingFault

// add writes a fault at a line counted from the block's fence, from its kind and its problem's format and the values it
// names.
func (faults *readingFaults) add(offset int, kind FaultKind, format string, values ...any) {
	*faults = append(*faults, readingFault{offset: offset, kind: kind, problem: fmt.Sprintf(format, values...)})
}

// A fault of a block read as the post was parsed that stands at the line of its fence: of its place, of a widget's
// name, or of the body as a whole
const fenceOffset = 0

// The words a fault names a block read as the post was parsed by
const (
	widgetWord  = "widget"
	diagramWord = "diagram"
	chartWord   = "chart"
	cardWord    = "card"
	compareWord = "comparison"
)

// fencesIn are the fenced blocks a node holds whose language is the one given, at any depth, in reading order.
func fencesIn(written Markdown, parent ast.Node, language string) []*ast.FencedCodeBlock {
	fences := []*ast.FencedCodeBlock{}
	for child := parent.FirstChild(); child != nil; child = child.NextSibling() {
		if fence, isFence := child.(*ast.FencedCodeBlock); isFence && written.Language(fence) == language {
			fences = append(fences, fence)
		}
		fences = append(fences, fencesIn(written, child, language)...)
	}
	return fences
}

// fencedBody is a fenced block's body as its text writes it, its lines one after another, each with its line's end.
func fencedBody(source []byte, segments *text.Segments) []byte {
	body := []byte{}
	for index := range segments.Len() {
		line := segments.At(index)
		body = append(body, line.Value(source)...)
	}
	return body
}

// inspectReadBlock holds a block read as the post was parsed, by the word given, at its line of
// the post, to a block of the post's own, never inside a quote, a list's item or a footnote, which no face draws it in,
// and writes the faults its reading found at the post's lines.
func (checked *bodyInspection) inspectReadBlock(block ast.Node, line int, faults readingFaults, word string) {
	if block.Parent().Kind() != ast.KindDocument {
		checked.inspection.addAtLine(line, FaultMisplacedBlock, blockPlaceProblem, word, word)
	}
	for _, fault := range faults {
		checked.inspection.addReading(line, fault)
	}
}
