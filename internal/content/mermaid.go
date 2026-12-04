package content

import (
	"bytes"
	"slices"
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
// the one before, or as a refusal; a diagram's participant or a chart's part as the post's author's own
const (
	newDirective     = "new"
	refusedDirective = "refused"
	oursDirective    = "ours"
	// noDirective is what a line no directive marks takes
	noDirective = ""
)

// What mermaid reads as a mark of its own wherever a line holds it: a semicolon ends the line, a hash opens a comment
// or a character's code
const lineMarks = ";#"

// mermaidKeywords are the words mermaid reads as its own where an id stands, so an id of one breaks its drawing: the
// end of a block, a group's opening, a style, a class, a click's action and a direction.
func mermaidKeywords() []string {
	return []string{"end", "subgraph", "style", "linkStyle", "classDef", "class", "click", "direction"}
}

// browserColours are the words a browser reads as a colour, in small letters, which mermaid asks it of the word that
// stands first after a box's keyword (CSS.supports('color', word)) and reads as the box's colour where it is one: CSS
// Color Level 4's 148 named colours, transparent and currentcolor, the keywords every CSS property takes, and its
// system colours, the deprecated ones among them.
func browserColours() []string {
	return []string{
		"transparent", "currentcolor",
		"initial", "inherit", "unset", "revert", "revert-layer",
		"accentcolor", "accentcolortext", "activetext", "buttonborder", "buttonface", "buttontext", "canvas", "canvastext",
		"field", "fieldtext", "graytext", "highlight", "highlighttext", "linktext", "mark", "marktext", "selecteditem",
		"selecteditemtext", "visitedtext",
		"activeborder", "activecaption", "appworkspace", "background", "buttonhighlight", "buttonshadow", "captiontext",
		"inactiveborder", "inactivecaption", "inactivecaptiontext", "infobackground", "infotext", "menu", "menutext",
		"scrollbar", "threeddarkshadow", "threedface", "threedhighlight", "threedlightshadow", "threedshadow", "window",
		"windowframe", "windowtext",
		"aliceblue", "antiquewhite", "aqua", "aquamarine", "azure", "beige", "bisque", "black", "blanchedalmond", "blue",
		"blueviolet", "brown", "burlywood", "cadetblue", "chartreuse", "chocolate", "coral", "cornflowerblue", "cornsilk",
		"crimson", "cyan", "darkblue", "darkcyan", "darkgoldenrod", "darkgray", "darkgreen", "darkgrey", "darkkhaki",
		"darkmagenta", "darkolivegreen", "darkorange", "darkorchid", "darkred", "darksalmon", "darkseagreen",
		"darkslateblue", "darkslategray", "darkslategrey", "darkturquoise", "darkviolet", "deeppink", "deepskyblue",
		"dimgray", "dimgrey", "dodgerblue", "firebrick", "floralwhite", "forestgreen", "fuchsia", "gainsboro",
		"ghostwhite", "gold", "goldenrod", "gray", "green", "greenyellow", "grey", "honeydew", "hotpink", "indianred",
		"indigo", "ivory", "khaki", "lavender", "lavenderblush", "lawngreen", "lemonchiffon", "lightblue", "lightcoral",
		"lightcyan", "lightgoldenrodyellow", "lightgray", "lightgreen", "lightgrey", "lightpink", "lightsalmon",
		"lightseagreen", "lightskyblue", "lightslategray", "lightslategrey", "lightsteelblue", "lightyellow", "lime",
		"limegreen", "linen", "magenta", "maroon", "mediumaquamarine", "mediumblue", "mediumorchid", "mediumpurple",
		"mediumseagreen", "mediumslateblue", "mediumspringgreen", "mediumturquoise", "mediumvioletred", "midnightblue",
		"mintcream", "mistyrose", "moccasin", "navajowhite", "navy", "oldlace", "olive", "olivedrab", "orange",
		"orangered", "orchid", "palegoldenrod", "palegreen", "paleturquoise", "palevioletred", "papayawhip", "peachpuff",
		"peru", "pink", "plum", "powderblue", "purple", "rebeccapurple", "red", "rosybrown", "royalblue", "saddlebrown",
		"salmon", "sandybrown", "seagreen", "seashell", "sienna", "silver", "skyblue", "slateblue", "slategray",
		"slategrey", "snow", "springgreen", "steelblue", "tan", "teal", "thistle", "tomato", "turquoise", "violet",
		"wheat", "white", "whitesmoke", "yellow", "yellowgreen",
	}
}

// colourFunctions are the names of the colour functions mermaid reads as a box's colour where its words open with one,
// in small letters, each opening its arguments with argumentsOpening.
func colourFunctions() []string {
	return []string{"rgb", "rgba", "hsl", "hsla"}
}

// The bracket a function's arguments open with, after its name
const argumentsOpening = "("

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

// mermaidLine is a line of a mermaid body that says something: its line counted from the block's fence, and its
// words, trimmed of the indent mermaid lets a line take.
type mermaidLine struct {
	offset int
	words  string
}

// directiveMark is a directive waiting for the line it marks: the comment's line, and the directive it writes.
type directiveMark struct {
	line      mermaidLine
	directive string
}

// mermaidLines is what reading a mermaid body holds, whatever its kind: the word a fault names it by, whether it has
// opened, the keywords of the alt text and the caption written already, each of which it writes once, the directives
// waiting for the line they mark, the fault of one that marks nothing, and the faults found.
type mermaidLines struct {
	noun        string
	headed      bool
	written     map[string]bool
	marks       []directiveMark
	idleProblem string
	faults      readingFaults
}

// newMermaidLines is a reading of a body a fault names by the word given, whose idle directives are faulted by the
// problem given, that has read nothing yet.
func newMermaidLines(noun, idleProblem string) mermaidLines {
	return mermaidLines{noun: noun, headed: false, written: map[string]bool{}, marks: nil, idleProblem: idleProblem, faults: nil}
}

// readLines reads a mermaid body: a comment wherever it stands, mermaid's configuration refused; the header before any
// other line; then each line, handed to the reader of the body's kind. Every directive left waiting at the end marks
// nothing. It is the line the body opens with, and whether that is no header, where the body is read no further, being
// some other kind.
func (reading *mermaidLines) readLines(body []byte, header string, readStatement func(mermaidLine)) (mermaidLine, bool) {
	for _, line := range saidLines(body) {
		switch {
		case strings.HasPrefix(line.words, configMark):
			reading.faults.add(line.offset, FaultUnknownDiagramLine, diagramConfigProblem, line.words)
		case strings.HasPrefix(line.words, commentMark):
			reading.readComment(line)
		case !reading.headed && line.words != header:
			return line, true
		case !reading.headed:
			reading.takeMarks(noDirective)
			reading.headed = true
		default:
			readStatement(line)
		}
	}
	reading.takeMarks(noDirective)
	return mermaidLine{offset: fenceOffset, words: ""}, false
}

// saidLines are the lines of a mermaid body that say something, each trimmed, a blank line left out.
func saidLines(body []byte) []mermaidLine {
	lines := []mermaidLine{}
	offset := fenceOffset
	for written := range bytes.Lines(body) {
		offset++
		if words := strings.TrimSpace(string(written)); words != "" {
			lines = append(lines, mermaidLine{offset: offset, words: words})
		}
	}
	return lines
}

// readComment keeps a directive waiting for the line it marks; any other comment says nothing to the site.
func (reading *mermaidLines) readComment(line mermaidLine) {
	directive := strings.TrimSpace(strings.TrimPrefix(line.words, commentMark))
	if slices.Contains([]string{newDirective, refusedDirective, oursDirective}, directive) {
		reading.marks = append(reading.marks, directiveMark{line: line, directive: directive})
	}
}

// refusesMarks is whether words of a line hold one of the marks mermaid reads as its own, and writes the fault of the
// first where they do.
func (reading *mermaidLines) refusesMarks(line mermaidLine, words, marks string) bool {
	at := strings.IndexAny(words, marks)
	if at < 0 {
		return false
	}
	reading.faults.add(line.offset, FaultMermaidCharacter, diagramCharacterProblem, line.words, words[at:at+1])
	return true
}

// refusesKeyword is whether an id of a line is a word mermaid reads as its own, and writes its fault where it is.
func (reading *mermaidLines) refusesKeyword(line mermaidLine, id string) bool {
	if !slices.Contains(mermaidKeywords(), id) {
		return false
	}
	reading.faults.add(line.offset, FaultMermaidKeyword, mermaidKeywordProblem, line.words, id)
	return true
}

// takeMarks takes the directives waiting for a line, and says which of them are among the directives a line of its kind
// accepts; each other, a second of one directive among them, marks nothing, a fault at its own line.
func (reading *mermaidLines) takeMarks(accepted ...string) map[string]bool {
	taken := map[string]bool{}
	for _, mark := range reading.marks {
		if slices.Contains(accepted, mark.directive) && !taken[mark.directive] {
			taken[mark.directive] = true
			continue
		}
		reading.faults.add(mark.line.offset, FaultIdleMark, reading.idleProblem, mark.line.words)
	}
	reading.marks = nil
	return taken
}

// keywordLine is the words a line of the alt text or the caption writes after its keyword, held to a colon and one line
// of words, written once.
func (reading *mermaidLines) keywordLine(offset int, keyword, afterKeyword string) string {
	words, isOneLine := strings.CutPrefix(strings.TrimSpace(afterKeyword), labelMark)
	words = strings.TrimSpace(words)
	switch {
	case !isOneLine || words == "":
		reading.faults.add(offset, FaultNotOneLine, mermaidOneLineProblem, reading.noun, keyword)
	case reading.written[keyword]:
		reading.faults.add(offset, FaultNamedTwice, mermaidWrittenTwiceProblem, reading.noun, keyword)
	}
	reading.written[keyword] = true
	return words
}

// requireAlt holds a body that opened as its kind to its alt text, a fault at its fence where it has none.
func (reading *mermaidLines) requireAlt() {
	if reading.headed && !reading.written[altKeyword] {
		reading.faults.add(fenceOffset, FaultNoAlt, mermaidAltProblem, reading.noun)
	}
}
