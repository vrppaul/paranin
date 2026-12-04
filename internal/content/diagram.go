package content

import (
	"slices"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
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

// Drawing is what a sequence diagram draws: its participants in their order across, the boxes round some of them in
// their order across, and what they say in their order down.
type Drawing struct {
	Participants []Participant
	Boxes        []Box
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

// Box is mermaid's box round the participants whose lines stand between its box and its end, which stand next to each
// other across: its name, and the ids of the first and the last of them.
type Box struct {
	Name  string
	First string
	Last  string
}

// Message is what one participant of a diagram says to another, or to itself.
type Message struct {
	// From and To are the ids of the participants the message leaves and reaches
	From  string
	To    string
	Label string
	// New is whether the message is what this diagram adds to the one before it, marked by %% new before its line
	New bool
	// Refused is whether the message is a refusal, marked by %% refused before its line
	Refused bool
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

// The line a diagram's body opens with, as mermaid writes it
const sequenceHeader = "sequenceDiagram"

// How mermaid writes a diagram's own lines: a participant declared, with the name it is drawn by after the joint where
// it has one; and a message, its two participants joined by the one arrow the site draws, its label after the colon
const (
	participantKeyword = "participant "
	nameJoint          = " as "
	drawnArrow         = "->>"
)

// How mermaid writes a box round some participants: the line that opens it, the keyword then the box's name, and the
// line that closes it. Mermaid reads the leading run of ASCII letters, digits and underscores of the name, where the
// browser reads it as a colour, as the box's colour, which the site draws none of, and transparent as a colour that
// is none, which an author writes before a name opening with a colour's word
const (
	boxKeyword        = "box"
	boxEnd            = "end"
	transparentColour = "transparent"
	// wordJoiner is the one character besides ASCII letters and digits mermaid reads inside a colour's word
	wordJoiner = '_'
)

// boxReading is a box a diagram's reading stands inside: the line that opened it, and the box as read so far.
type boxReading struct {
	line mermaidLine
	box  Box
}

// hold takes a participant into the box by its id: its last so far, and its first where it holds none yet.
func (reading *boxReading) hold(id string) {
	if reading.box.First == "" {
		reading.box.First = id
	}
	reading.box.Last = id
}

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

// readDiagram reads a mermaid block's body into a diagram's node.
func readDiagram(body []byte) *DiagramNode {
	reading := newSequenceReading(mermaidBlock)
	reading.read(body)
	return &DiagramNode{BaseBlock: ast.BaseBlock{}, Diagram: reading.diagram, faults: reading.faults}
}

// sequenceReading reads a diagram's body line by line, holding what it has read so far.
type sequenceReading struct {
	mermaidLines
	diagram Diagram
	// known are the ids of the participants declared so far, by a line or by a message
	known map[string]bool
	// kind is what the body is of, which sets the lines it takes
	kind sequenceKind
	// inBox is the box the lines read stand inside, none outside any
	inBox *boxReading
}

// emptyDrawing is a drawing that says nothing yet.
func emptyDrawing() Drawing {
	return Drawing{Participants: []Participant{}, Boxes: []Box{}, Messages: []Message{}}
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
		mermaidLines: newMermaidLines(diagramWord, diagramIdleMarkProblem),
		diagram:      Diagram{Alt: "", Caption: "", Drawing: emptyDrawing()},
		known:        map[string]bool{},
		kind:         kind,
		inBox:        nil,
	}
}

// read reads a diagram's body line by line. A body that opens with no sequenceDiagram is a fault at that line, which
// names a chart's header too where a mermaid block may open with it; one of no line is a fault at its fence; and a
// mermaid block's diagram with no alt text is one too.
func (reading *sequenceReading) read(body []byte) {
	opening, opensOtherwise := reading.readLines(body, sequenceHeader, reading.readStatement)
	if reading.inBox != nil {
		reading.faults.add(reading.inBox.line.offset, FaultUnmatchedBox, unclosedBoxProblem, reading.inBox.box.Name)
	}
	switch {
	case opensOtherwise && reading.kind == comparisonVariant:
		reading.faults.add(opening.offset, FaultUnknownDiagram, diagramSequenceProblem, opening.words)
	case opensOtherwise:
		reading.faults.add(opening.offset, FaultUnknownDiagram, mermaidOpeningProblem, opening.words)
	case !reading.headed && reading.kind == comparisonVariant:
		reading.faults.add(fenceOffset, FaultUnknownDiagram, diagramEmptyProblem)
	case !reading.headed:
		reading.faults.add(fenceOffset, FaultUnknownDiagram, mermaidEmptyProblem)
	case reading.kind == mermaidBlock:
		reading.requireAlt()
	}
}

// readStatement reads a line of the diagram after sequenceDiagram by its form: its alt text, its caption, a box opened
// or closed, a participant declared, or a message, which any other line fails to be. Inside a box, mermaid reads
// participant lines and the box's end alone. The alt text and the caption take the rest of their line whole, as mermaid
// reads them; any other line holding a mark mermaid reads otherwise is refused whatever its form, and the directives
// waiting for a refused line go with it unfaulted, since each did stand before a line.
func (reading *sequenceReading) readStatement(line mermaidLine) {
	alt, isAlt := strings.CutPrefix(line.words, altKeyword)
	caption, isCaption := strings.CutPrefix(line.words, captionKeyword)
	declared, isDeclared := strings.CutPrefix(line.words, participantKeyword)
	boxName, opensBox := boxNameOf(line.words)
	switch {
	case reading.inBox != nil && !isDeclared && line.words != boxEnd:
		reading.marks = nil
		reading.faults.add(line.offset, FaultInBox, inBoxProblem, line.words, reading.inBox.box.Name)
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
	case opensBox:
		reading.takeMarks(noDirective)
		reading.openBox(line, boxName)
	case line.words == boxEnd:
		reading.takeMarks(noDirective)
		reading.closeBox(line)
	case isDeclared:
		reading.declare(line, declared, reading.takeMarks(oursDirective)[oursDirective])
	default:
		reading.readMessage(line, reading.takeMarks(newDirective, refusedDirective))
	}
}

// boxNameOf is the name a line opening a box gives, the whole rest of the line after its keyword, and whether the line
// opens a box: its first word is the keyword.
func boxNameOf(words string) (string, bool) {
	keyword, name, _ := strings.Cut(words, wordSpace)
	return strings.TrimSpace(name), keyword == boxKeyword
}

// openBox opens a box round the participant lines after it, by the words after its keyword, a box inside a box refused
// before it: transparent opening the words, as mermaid reads a colour's word, is its colour that is none, and the rest
// is the name. A box of no name, or whose words open with any other colour mermaid reads, is a fault at its line, and
// is opened all the same, so its end closes it.
func (reading *sequenceReading) openBox(line mermaidLine, written string) {
	candidate := colourCandidate(written)
	dropsTransparent := strings.EqualFold(candidate, transparentColour)
	name := written
	if dropsTransparent {
		name = strings.TrimSpace(written[len(candidate):])
	}
	switch {
	case name == "":
		reading.faults.add(line.offset, FaultEmpty, namelessBoxProblem, line.words)
	case !dropsTransparent && readsAsColour(written, candidate):
		reading.faults.add(line.offset, FaultMermaidKeyword, boxColourProblem, line.words, candidate)
	}
	reading.inBox = &boxReading{line: line, box: Box{Name: name, First: "", Last: ""}}
}

// colourCandidate is the word mermaid asks the browser whether it is a colour: the leading run of a box's words of
// ASCII letters, digits and the joiner.
func colourCandidate(words string) string {
	end := strings.IndexFunc(words, func(letter rune) bool { return !isColourLetter(letter) })
	if end < 0 {
		return words
	}
	return words[:end]
}

// isColourLetter is whether a character may stand in the word mermaid asks the browser whether it is a colour.
func isColourLetter(letter rune) bool {
	return letter <= unicode.MaxASCII && (unicode.IsLetter(letter) || unicode.IsDigit(letter) || letter == wordJoiner)
}

// readsAsColour is whether mermaid reads a box's words as opening with a colour: their candidate word one the browser
// reads as a colour, or the words opening with a colour function, in any case, as the browser reads either.
func readsAsColour(words, candidate string) bool {
	lowered := strings.ToLower(words)
	return slices.Contains(browserColours(), strings.ToLower(candidate)) ||
		slices.ContainsFunc(colourFunctions(), func(function string) bool { return strings.HasPrefix(lowered, function+argumentsOpening) })
}

// closeBox closes the box open, taking it into the diagram: an end with none open is a fault at its line, and a box
// that holds no participant one at the line that opened it.
func (reading *sequenceReading) closeBox(line mermaidLine) {
	switch {
	case reading.inBox == nil:
		reading.faults.add(line.offset, FaultUnmatchedBox, strayEndProblem, line.words)
	case reading.inBox.box.First == "":
		reading.faults.add(reading.inBox.line.offset, FaultEmpty, emptyBoxProblem, reading.inBox.box.Name)
	default:
		reading.diagram.Boxes = append(reading.diagram.Boxes, reading.inBox.box)
	}
	reading.inBox = nil
}

// declare takes a participant into the diagram in its place across, by its id and the name it is drawn by, the id
// where it gives none, and into the box its line stands in. An id that a name follows is one word, as mermaid reads
// it; a participant a line or a message declared already is a fault.
func (reading *sequenceReading) declare(line mermaidLine, declared string, ours bool) {
	id, name, isNamed := strings.Cut(declared, nameJoint)
	id, name = strings.TrimSpace(id), strings.TrimSpace(name)
	if !isNamed {
		name = id
	}
	switch {
	case reading.refusesMarks(line, id, idMarks), reading.refusesKeyword(line, id):
	case isNamed && strings.ContainsFunc(id, unicode.IsSpace):
		reading.faults.add(line.offset, FaultMermaidCharacter, participantWordsProblem, line.words)
	case !isParticipantID(id) || name == "":
		reading.faults.add(line.offset, FaultUnknownDiagramLine, diagramLineProblem, line.words)
	case reading.known[id]:
		reading.faults.add(line.offset, FaultNamedTwice, participantTwiceProblem, id)
	default:
		reading.addParticipant(Participant{ID: id, Name: name, Ours: ours})
		if reading.inBox != nil {
			reading.inBox.hold(id)
		}
	}
}

// readMessage reads a line as a message, from one participant to another or to itself, by the one arrow the site
// draws, its label after the colon: a participant it names first is declared by it, as mermaid does. The directives
// that marked its line are the ones taken, by their word.
func (reading *sequenceReading) readMessage(line mermaidLine, marked map[string]bool) {
	head, label, isLabelled := strings.Cut(line.words, labelMark)
	from, to, isDrawn := strings.Cut(head, drawnArrow)
	from, to = strings.TrimSpace(from), strings.TrimSpace(to)
	switch {
	case isLabelled && isOtherArrow(head):
		reading.faults.add(line.offset, FaultOtherArrow, diagramArrowProblem, line.words)
	case reading.refusesMarks(line, from, idMarks), reading.refusesMarks(line, to, idMarks):
	case !isDrawn || !isLabelled || !isParticipantID(from) || !isParticipantID(to):
		reading.faults.add(line.offset, FaultUnknownDiagramLine, diagramLineProblem, line.words)
	case reading.refusesKeyword(line, from), reading.refusesKeyword(line, to):
	default:
		reading.declareByUse(from)
		reading.declareByUse(to)
		reading.diagram.Messages = append(reading.diagram.Messages, Message{From: from, To: to, Label: strings.TrimSpace(label), New: marked[newDirective], Refused: marked[refusedDirective]})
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
// place across and in no box, since a message stands outside any.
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
