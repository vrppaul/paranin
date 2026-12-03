package content

import (
	"bytes"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// Diagram is a sequence diagram a post shows as a block of its own (docs/FOUNDATION.md §5.4, Layout of a post), read
// from the subset of mermaid's sequenceDiagram every face draws and mermaid reads alike, so GitHub draws the same
// source.
type Diagram struct {
	// Alt is the words that stand for the diagram wherever it is not drawn, its accDescr
	Alt string
	// Caption is the line under the diagram, its accTitle; none where it writes none
	Caption string
	Drawing
}

// Drawing is what a sequence diagram draws: its participants in their order across, and what they say in their order
// down.
type Drawing struct {
	Participants []Participant
	Messages     []Message
}

// Participant is one who talks in a diagram, in its place across.
type Participant struct {
	// ID is what the diagram's messages name the participant by
	ID string
	// Name is what the diagram draws: the name a participant line gives after as, or the participant's id
	Name string
	// Ours is whether the participant is the post's author's own part, marked by %% ours before its line
	Ours bool
}

// Message is what one participant of a diagram says to another, or to itself.
type Message struct {
	// From and To are the ids of the participants the message leaves and reaches
	From  string
	To    string
	Label string
	// New is whether the message is what this diagram adds to the one before it, marked by %% new before its line
	New bool
}

// KindDiagram is the kind of a diagram's node in a post's tree.
var KindDiagram = ast.NewNodeKind("Diagram") //nolint:gochecknoglobals // goldmark names a kind once, by a count it keeps, as its own extensions do

// DiagramNode is a diagram where a post's tree holds it, read from its fenced block as the post is parsed: the diagram,
// and the faults its reading found, each at its line counted from the block's fence, which the load writes at the
// post's lines.
type DiagramNode struct {
	ast.BaseBlock
	Diagram Diagram
	faults  readingFaults
}

// Kind implements ast.Node.Kind.
func (*DiagramNode) Kind() ast.NodeKind {
	return KindDiagram
}

// Dump implements ast.Node.Dump.
func (node *DiagramNode) Dump(source []byte, level int) {
	ast.DumpHelper(node, source, level, nil, nil)
}

// The language a diagram's fenced block names, and the line its body opens with, as mermaid writes them
const (
	diagramLanguage = "mermaid"
	sequenceHeader  = "sequenceDiagram"
)

// How mermaid writes a diagram's lines: a comment, which mermaid and GitHub skip, and its configuration, which looks
// like one; the alt text and the caption, each a keyword, then a colon and its words, where a brace would open
// mermaid's form of many lines; a participant declared, with the name it is drawn by after the joint where it has one;
// and a message, its two participants joined by the one arrow the site draws, its label after the colon
const (
	commentMark        = "%%"
	configMark         = "%%{"
	altKeyword         = "accDescr"
	captionKeyword     = "accTitle"
	labelMark          = ":"
	participantKeyword = "participant "
	nameJoint          = " as "
	drawnArrow         = "->>"
)

// The comments that mark the line after them: a message as new in this diagram, the owner's device for what it adds to
// the one before; a participant as the post's author's own
const (
	newDirective  = "new"
	oursDirective = "ours"
	// noDirective is what a line no directive marks takes
	noDirective = ""
)

// What mermaid reads as a mark of its own wherever a line holds it: a semicolon ends the line, a hash opens a comment
// or a character's code
const lineMarks = ";#"

// What mermaid reads as a mark of its own inside a participant's id: an activation's plus, the brackets and slashes of
// its other shapes, an arrow's head and the comma of a list
const idMarks = `+()/\<=>,`

// The marks that, written before ->>, make it another arrow of mermaid's: -->>, dashed, and <<->>, both ways
const otherArrowEnds = "-<"

// otherArrowMarks are the marks mermaid's other arrows hold where they hold no ->>: an open line (-> and -->), a cross
// (-x and --x) and an open head (-) and --)).
func otherArrowMarks() []string {
	return []string{"->", "-x", "-)"}
}

// The mark mermaid reads after an arrow, before the participant it leads to, as ending its activation, which no face
// draws; idMarks holds the plus that starts one
const deactivationMark = "-"

// diagramReading reads each fenced block of a post's tree whose language is mermaid into a diagram's node as the post
// is parsed, so nothing changes the tree after the load: never a block of code, whatever its body holds.
type diagramReading struct{}

// Transform implements parser.ASTTransformer: each diagram's fenced block, wherever it stands, becomes its node.
func (diagramReading) Transform(tree *ast.Document, reader text.Reader, _ parser.Context) {
	written := Markdown{Source: reader.Source(), Tree: tree}
	for _, fence := range fencesIn(written, tree, diagramLanguage) {
		fence.Parent().ReplaceChild(fence.Parent(), fence, readDiagram(written.Source, fence))
	}
}

// readDiagram reads a diagram's fenced block into its node at the block's place.
func readDiagram(source []byte, fence *ast.FencedCodeBlock) *DiagramNode {
	reading := newSequenceReading(mermaidBlock)
	reading.read(fencedBody(source, fence.Lines()))
	node := &DiagramNode{BaseBlock: ast.BaseBlock{}, Diagram: reading.diagram, faults: reading.faults}
	node.SetPos(fence.Pos())
	return node
}

// diagramLine is a line of a diagram's body that says something: its line counted from the block's fence, and its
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

// sequenceReading reads a diagram's body line by line, holding what it has read so far.
type sequenceReading struct {
	diagram Diagram
	// known are the ids of the participants declared so far, by a line or by a message
	known map[string]bool
	// kind is what the body is of, which sets the lines it takes
	kind sequenceKind
	// headed is whether the body has opened with sequenceDiagram
	headed bool
	// written are the keywords of the alt text and the caption written already, each of which a diagram writes once
	written map[string]bool
	// marks are the directives waiting for the line they mark
	marks  []directiveMark
	faults readingFaults
}

// emptyDrawing is a drawing that says nothing yet.
func emptyDrawing() Drawing {
	return Drawing{Participants: []Participant{}, Messages: []Message{}}
}

// sequenceKind is what a body of mermaid's sequenceDiagram is the body of.
type sequenceKind int

const (
	// mermaidBlock is a block of its own, which requires alt text and takes a caption
	mermaidBlock sequenceKind = iota
	// comparisonVariant is a variant of a comparison, which refuses both: its title and the comparison's alt text name it
	comparisonVariant
)

// newSequenceReading is a reading that has read nothing yet, which a diagram's body, a mermaid block's or a
// comparison's variant's, is read by; a variant's body holds a drawing alone, its title and the comparison's alt text
// standing for its caption and its alt text.
func newSequenceReading(kind sequenceKind) *sequenceReading {
	return &sequenceReading{
		diagram: Diagram{Alt: "", Caption: "", Drawing: emptyDrawing()}, kind: kind,
		known: map[string]bool{}, headed: false, written: map[string]bool{}, marks: nil, faults: nil,
	}
}

// read reads a diagram's body: a comment wherever it stands, mermaid's configuration refused; sequenceDiagram before
// any other line, where a body that opens otherwise is read no further, being some other diagram; then each line by
// its form. Every directive left waiting at the end marks nothing, and a diagram with no alt text is a fault at its
// fence.
func (reading *sequenceReading) read(body []byte) {
	for _, line := range saidLines(body) {
		switch {
		case strings.HasPrefix(line.words, configMark):
			reading.faults.add(line.offset, FaultUnknownDiagramLine, diagramConfigProblem, line.words)
		case strings.HasPrefix(line.words, commentMark):
			reading.readComment(line)
		case !reading.headed && line.words != sequenceHeader:
			reading.faults.add(line.offset, FaultNotASequence, diagramSequenceProblem, line.words)
			return
		case !reading.headed:
			reading.takeMarks(noDirective)
			reading.headed = true
		default:
			reading.readStatement(line)
		}
	}
	reading.takeMarks(noDirective)
	switch {
	case !reading.headed:
		reading.faults.add(fenceOffset, FaultNotASequence, diagramEmptyProblem)
	case !reading.written[altKeyword] && reading.kind != comparisonVariant:
		reading.faults.add(fenceOffset, FaultNoAlt, diagramAltProblem)
	}
}

// saidLines are the lines of a diagram's body that say something, each trimmed, a blank line left out.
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
func (reading *sequenceReading) readComment(line diagramLine) {
	directive := strings.TrimSpace(strings.TrimPrefix(line.words, commentMark))
	if directive == newDirective || directive == oursDirective {
		reading.marks = append(reading.marks, directiveMark{line: line, directive: directive})
	}
}

// readStatement reads a line of the diagram after sequenceDiagram by its form: its alt text, its caption, a participant
// declared, or a message, which any other line fails to be. The alt text and the caption take the rest of their line
// whole, as mermaid reads them; any other line holding a mark mermaid reads otherwise is refused whatever its form, and
// the directives waiting for it go with it unfaulted, since each did stand before a line.
func (reading *sequenceReading) readStatement(line diagramLine) {
	alt, isAlt := strings.CutPrefix(line.words, altKeyword)
	caption, isCaption := strings.CutPrefix(line.words, captionKeyword)
	declared, isDeclared := strings.CutPrefix(line.words, participantKeyword)
	switch {
	case (isAlt || isCaption) && reading.kind == comparisonVariant:
		reading.takeMarks(noDirective)
		reading.faults.add(line.offset, FaultUnknownDiagramLine, variantKeywordProblem, line.words)
	case isAlt:
		reading.takeMarks(noDirective)
		reading.diagram.Alt = reading.keywordLine(line.offset, altKeyword, alt)
	case isCaption:
		reading.takeMarks(noDirective)
		reading.diagram.Caption = reading.keywordLine(line.offset, captionKeyword, caption)
	case reading.refusesMarks(line, line.words, lineMarks):
		reading.marks = nil
	case isDeclared:
		reading.declare(line, declared, reading.takeMarks(oursDirective))
	default:
		reading.readMessage(line, reading.takeMarks(newDirective))
	}
}

// refusesMarks is whether words of a line hold one of the marks mermaid reads as its own, and writes the fault of the
// first where they do.
func (reading *sequenceReading) refusesMarks(line diagramLine, words, marks string) bool {
	at := strings.IndexAny(words, marks)
	if at < 0 {
		return false
	}
	reading.faults.add(line.offset, FaultMermaidCharacter, diagramCharacterProblem, line.words, words[at:at+1])
	return true
}

// takeMarks takes the directives waiting for a line, and says whether one of them is the directive a line of its kind
// takes; each other, a second of that directive among them, marks nothing, a fault at its own line.
func (reading *sequenceReading) takeMarks(taken string) bool {
	marked := false
	for _, mark := range reading.marks {
		if mark.directive == taken && !marked {
			marked = true
			continue
		}
		reading.faults.add(mark.line.offset, FaultIdleMark, diagramIdleMarkProblem, mark.line.words)
	}
	reading.marks = nil
	return marked
}

// keywordLine is the words a line of the alt text or the caption writes after its keyword, held to a colon and one line
// of words, written once.
func (reading *sequenceReading) keywordLine(offset int, keyword, afterKeyword string) string {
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

// declare takes a participant into the diagram in its place across, by its id and the name it is drawn by, the id
// where it gives none. An id that a name follows is one word, as mermaid reads it; a participant a line or a message
// declared already is a fault.
func (reading *sequenceReading) declare(line diagramLine, declared string, ours bool) {
	id, name, isNamed := strings.Cut(declared, nameJoint)
	id, name = strings.TrimSpace(id), strings.TrimSpace(name)
	if !isNamed {
		name = id
	}
	switch {
	case reading.refusesMarks(line, id, idMarks):
	case isNamed && strings.ContainsFunc(id, unicode.IsSpace):
		reading.faults.add(line.offset, FaultMermaidCharacter, participantWordsProblem, line.words)
	case !isParticipantID(id) || name == "":
		reading.faults.add(line.offset, FaultUnknownDiagramLine, diagramLineProblem, line.words)
	case reading.known[id]:
		reading.faults.add(line.offset, FaultNamedTwice, participantTwiceProblem, id)
	default:
		reading.addParticipant(Participant{ID: id, Name: name, Ours: ours})
	}
}

// readMessage reads a line as a message, from one participant to another or to itself, by the one arrow the site
// draws, its label after the colon: a participant it names first is declared by it, as mermaid does.
func (reading *sequenceReading) readMessage(line diagramLine, isNew bool) {
	head, label, isLabelled := strings.Cut(line.words, labelMark)
	from, to, isDrawn := strings.Cut(head, drawnArrow)
	from, to = strings.TrimSpace(from), strings.TrimSpace(to)
	switch {
	case isLabelled && isOtherArrow(head):
		reading.faults.add(line.offset, FaultOtherArrow, diagramArrowProblem, line.words)
	case reading.refusesMarks(line, from, idMarks), reading.refusesMarks(line, to, idMarks):
	case !isDrawn || !isLabelled || !isParticipantID(from) || !isParticipantID(to):
		reading.faults.add(line.offset, FaultUnknownDiagramLine, diagramLineProblem, line.words)
	default:
		reading.declareByUse(from)
		reading.declareByUse(to)
		reading.diagram.Messages = append(reading.diagram.Messages, Message{From: from, To: to, Label: strings.TrimSpace(label), New: isNew})
	}
}

// isOtherArrow is whether what a message's line writes before its label has the form of a message, an id, an arrow and
// an id, by an arrow of mermaid's other than ->>; a mark of an arrow inside a word of some other line is none.
func isOtherArrow(head string) bool {
	from, to, isDrawn := strings.Cut(head, drawnArrow)
	if isDrawn {
		return strings.TrimRight(from, otherArrowEnds) != from && joinsIDs(strings.TrimRight(from, otherArrowEnds), to)
	}
	for _, mark := range otherArrowMarks() {
		if before, after, isMarked := strings.Cut(head, mark); isMarked && joinsIDs(before, after) {
			return true
		}
	}
	return false
}

// joinsIDs is whether the words either side of an arrow are each some words, as a message's participants are.
func joinsIDs(from, to string) bool {
	return strings.TrimSpace(from) != "" && strings.TrimSpace(to) != ""
}

// declareByUse declares a participant a message names, where no line declared it yet, drawn by its id, in the next
// place across.
func (reading *sequenceReading) declareByUse(id string) {
	if !reading.known[id] {
		reading.addParticipant(Participant{ID: id, Name: id, Ours: false})
	}
}

// addParticipant takes a participant into the diagram's next place across.
func (reading *sequenceReading) addParticipant(participant Participant) {
	reading.known[participant.ID] = true
	reading.diagram.Participants = append(reading.diagram.Participants, participant)
}

// isParticipantID is whether words name a participant as mermaid reads an id: some words, spaces among them, with no
// arrow, joint or colon, which a line reads otherwise, and no mark that ends an activation before them; the marks
// mermaid reads otherwise inside an id are refused before.
func isParticipantID(words string) bool {
	return words != "" && !strings.Contains(words, drawnArrow) && !strings.Contains(words, nameJoint) &&
		!strings.Contains(words, labelMark) && !strings.HasPrefix(words, deactivationMark)
}
