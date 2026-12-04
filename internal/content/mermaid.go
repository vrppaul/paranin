package content

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// The language a mermaid block's fence names, as mermaid writes it, whose body is a diagram or a chart by the line it
// opens with
const mermaidLanguage = "mermaid"

// How mermaid writes the lines every kind of its body may hold: a comment, which mermaid and GitHub skip, and its
// configuration, which looks like one; the alt text and the caption, each a keyword, then the colon and its words,
// where a brace would open mermaid's form of many lines
const (
	commentMark    = "%%"
	configMark     = "%%{"
	altKeyword     = "accDescr"
	captionKeyword = "accTitle"
	labelMark      = ":"
)

// The comments that mark the line after them: a diagram's message as new in it, the owner's device for what it adds to
// the one before; a diagram's participant or a chart's part as the post's author's own
const (
	newDirective  = "new"
	oursDirective = "ours"
	// noDirective is what a line no directive marks takes
	noDirective = ""
)

// What mermaid reads as a mark of its own wherever a line holds it: a semicolon ends the line, a hash opens a comment
// or a character's code
const lineMarks = ";#"

// mermaidReading reads each fenced block of a post's tree whose language is mermaid as the post is parsed, into a
// chart's node where its first line that is no comment opens a chart, and a diagram's node otherwise, so nothing
// changes the tree after the load: never a block of code, whatever its body holds.
type mermaidReading struct{}

// Transform implements parser.ASTTransformer: each mermaid block, wherever it stands, becomes its node.
func (mermaidReading) Transform(tree *ast.Document, reader text.Reader, _ parser.Context) {
	written := Markdown{Source: reader.Source(), Tree: tree}
	for _, fence := range fencesIn(written, tree, mermaidLanguage) {
		// a body that opens as neither a chart nor a diagram reads as a diagram, whose reading faults it
		body := fencedBody(written.Source, fence.Lines())
		if opensChart(body) {
			standInPlace(fence, readChart(body))
			continue
		}
		standInPlace(fence, readDiagram(body))
	}
}

// standInPlace puts the node read from a fenced block where the block stood.
func standInPlace(fence *ast.FencedCodeBlock, node ast.Node) {
	node.SetPos(fence.Pos())
	fence.Parent().ReplaceChild(fence.Parent(), fence, node)
}

// opensChart is whether the first line of a mermaid body that is no comment opens a chart.
func opensChart(body []byte) bool {
	for _, line := range saidLines(body) {
		if !strings.HasPrefix(line.words, commentMark) {
			return line.words == chartHeader
		}
	}
	return false
}

// diagramLine is a line of a mermaid body that says something: its line counted from the block's fence, and its
// words, trimmed of the indent mermaid lets a line take.
type diagramLine struct {
	offset int
	words  string
}

// directiveMark is a directive waiting for the line it marks: the comment's line, and the directive it writes.
type directiveMark struct {
	line      diagramLine
	directive string
}

// The format of a problem a reading holds worded already, which names no value
const wordedProblem = "%s"

// opening is the line a mermaid body of a kind opens with, and the faults of a body that opens otherwise: one at the
// line it opens with, and one at the fence where it holds no line.
type opening struct {
	header        string
	otherProblem  string
	noLineProblem string
}

// mermaidLines is what reading a mermaid body holds, whatever its kind: how it opens, whether it has opened, the
// keywords of the alt text and the caption written already, each of which it writes once, the directives waiting for
// the line they mark, the fault of one that marks nothing, and the faults found.
type mermaidLines struct {
	opening     opening
	headed      bool
	written     map[string]bool
	marks       []directiveMark
	idleProblem string
	faults      readingFaults
}

// newMermaidLines is a reading of a body that opens as given, whose idle directives are faulted by the problem given,
// that has read nothing yet.
func newMermaidLines(opening opening, idleProblem string) mermaidLines {
	return mermaidLines{opening: opening, headed: false, written: map[string]bool{}, marks: nil, idleProblem: idleProblem, faults: nil}
}

// readLines reads a mermaid body: a comment wherever it stands, mermaid's configuration refused; the header before any
// other line, where a body that opens otherwise is read no further, being some other kind; then each line, handed to
// the reader of the body's kind. Every directive left waiting at the end marks nothing, and a body of no line is a
// fault at its fence.
func (reading *mermaidLines) readLines(body []byte, readStatement func(diagramLine)) {
	for _, line := range saidLines(body) {
		switch {
		case strings.HasPrefix(line.words, configMark):
			reading.faults.add(line.offset, FaultUnknownDiagramLine, diagramConfigProblem, line.words)
		case strings.HasPrefix(line.words, commentMark):
			reading.readComment(line)
		case !reading.headed && line.words != reading.opening.header:
			reading.faults.add(line.offset, FaultUnknownDiagram, reading.opening.otherProblem, line.words)
			return
		case !reading.headed:
			reading.takeMarks(noDirective)
			reading.headed = true
		default:
			readStatement(line)
		}
	}
	reading.takeMarks(noDirective)
	if !reading.headed {
		reading.faults.add(fenceOffset, FaultUnknownDiagram, wordedProblem, reading.opening.noLineProblem)
	}
}

// saidLines are the lines of a mermaid body that say something, each trimmed, a blank line left out.
func saidLines(body []byte) []diagramLine {
	lines := []diagramLine{}
	offset := fenceOffset
	for written := range bytes.Lines(body) {
		offset++
		if words := strings.TrimSpace(string(written)); words != "" {
			lines = append(lines, diagramLine{offset: offset, words: words})
		}
	}
	return lines
}

// readComment keeps a directive waiting for the line it marks; any other comment says nothing to the site.
func (reading *mermaidLines) readComment(line diagramLine) {
	directive := strings.TrimSpace(strings.TrimPrefix(line.words, commentMark))
	if directive == newDirective || directive == oursDirective {
		reading.marks = append(reading.marks, directiveMark{line: line, directive: directive})
	}
}

// refusesMarks is whether words of a line hold one of the marks mermaid reads as its own, and writes the fault of the
// first where they do.
func (reading *mermaidLines) refusesMarks(line diagramLine, words, marks string) bool {
	at := strings.IndexAny(words, marks)
	if at < 0 {
		return false
	}
	reading.faults.add(line.offset, FaultMermaidCharacter, diagramCharacterProblem, line.words, words[at:at+1])
	return true
}

// takeMarks takes the directives waiting for a line, and says whether one of them is the directive a line of its kind
// takes; each other, a second of that directive among them, marks nothing, a fault at its own line.
func (reading *mermaidLines) takeMarks(taken string) bool {
	marked := false
	for _, mark := range reading.marks {
		if mark.directive == taken && !marked {
			marked = true
			continue
		}
		reading.faults.add(mark.line.offset, FaultIdleMark, reading.idleProblem, mark.line.words)
	}
	reading.marks = nil
	return marked
}

// keywordLine is the words a line of the alt text or the caption writes after its keyword, held to a colon and one line
// of words, written once.
func (reading *mermaidLines) keywordLine(offset int, keyword, afterKeyword string) string {
	words, isOneLine := strings.CutPrefix(strings.TrimSpace(afterKeyword), labelMark)
	words = strings.TrimSpace(words)
	switch {
	case !isOneLine || words == "":
		reading.faults.add(offset, FaultNotOneLine, diagramOneLineProblem, keyword)
	case reading.written[keyword]:
		reading.faults.add(offset, FaultNamedTwice, diagramWrittenTwiceProblem, keyword)
	}
	reading.written[keyword] = true
	return words
}
