package compose

import (
	"strings"

	"github.com/vrppaul/paranin/internal/look"
)

// The words of a text are held by one space on a line
const wordSeparator = " "

// wrapping is a drawing whose names and labels wrap to a room, a diagram's or a chart's: its texts, as pointers into
// it, so that a step changes the one it picks in place, and the cells it takes across as they are wrapped.
type wrapping interface {
	texts() []*wrappedText
	width() int
}

// wrapToRoom wraps a drawing's texts as little as the room asks: texts are narrowed, the widest first, while the
// drawing is wider than the room or until none can be; then every text takes back the lines that leave the drawing
// within the room, or, where no wrapping brought it there, no wider than the narrowest width reached, so a text that
// does not hold that width stands on one line.
func wrapToRoom(drawing wrapping, room int) {
	for drawing.width() > room {
		if !narrowOne(drawing.texts()) {
			break
		}
	}
	relax(drawing, max(room, drawing.width()))
}

// narrowOne narrows the widest text that can narrow by one step, the first in order where two are as wide, and is
// whether there was one. It ends: a text narrows only as far as its longest piece.
func narrowOne(texts []*wrappedText) bool {
	var widest *wrappedText
	for _, text := range texts {
		if text.canNarrow() && (widest == nil || widestCells(text.lines) > widestCells(widest.lines)) {
			widest = text
		}
	}
	if widest == nil {
		return false
	}
	*widest = widest.narrowed()
	return true
}

// relax gives each wrapped text of a drawing back one line at a time while the drawing stays within a bound of cells,
// until none can take one.
func relax(drawing wrapping, bound int) {
	for changed := true; changed; {
		changed = false
		for _, text := range drawing.texts() {
			changed = takeBackLine(drawing, text, bound) || changed
		}
	}
}

// takeBackLine wraps a text of a drawing to fewer lines and is whether it did, where the drawing stays within a bound
// of cells.
func takeBackLine(drawing wrapping, text *wrappedText, bound int) bool {
	previous := *text
	for lineCount := len(previous.lines) - 1; lineCount >= 1; lineCount-- {
		lines := wrapPieces(previous.pieces, lineCount)
		if len(lines) >= len(previous.lines) {
			continue
		}
		text.lines = lines
		if drawing.width() <= bound {
			return true
		}
		*text = previous
		return false
	}
	return false
}

// ceilingQuotient is a count of cells shared among parts, each part's share rounded up.
func ceilingQuotient(cells, parts int) int {
	return (cells + parts - 1) / parts
}

// wrappedText is a name or a label: its pieces, and the lines they are wrapped to, one at least.
type wrappedText struct {
	pieces []piece
	lines  []string
}

// unwrapped is a text on one line.
func unwrapped(words string) wrappedText {
	return wrappedText{pieces: piecesOf(words), lines: []string{words}}
}

// canNarrow is whether its widest line is wider than its longest piece, so that wrapping it to more lines makes it
// narrower; a line of one piece, or a tie of it with a line of several, cannot.
func (text wrappedText) canNarrow() bool {
	return widestCells(text.lines) > longestPieceCells(text.pieces)
}

// narrowed is the text wrapped to as few more lines as make its widest line narrower. It ends: with a line for each
// cell of the words the balanced width is one cell, the target is the longest piece's, every line is that wide at most,
// and a text that can narrow is wider than that.
func (text wrappedText) narrowed() wrappedText {
	widest := widestCells(text.lines)
	for lineCount := len(text.lines) + 1; ; lineCount++ {
		lines := wrapPieces(text.pieces, lineCount)
		if widestCells(lines) < widest {
			return wrappedText{pieces: text.pieces, lines: lines}
		}
	}
}

// piece is a part of a text that wrapping may put on a line of its own, and never breaks.
type piece struct {
	text  string
	cells int
	// separator is what stands before it when it follows another piece on a line: a space between words, nothing
	// between the parts of a path, nothing before the first piece of a text
	separator      string
	separatorCells int
}

// piecesOf are the pieces of a text: each of its words, split after every run of slashes, so that a path breaks as
// print breaks it. A run stays with the piece before it and a leading run with the piece after it, so no piece is a
// bare run of slashes unless a word is one.
func piecesOf(words string) []piece {
	pieces := []piece{}
	for field := range strings.FieldsSeq(words) {
		separator := wordSeparator
		if len(pieces) == 0 {
			separator = ""
		}
		for _, part := range SplitAfterSlashes(field) {
			pieces = append(pieces, piece{text: part, cells: look.CellsOf(part), separator: separator, separatorCells: look.CellsOf(separator)})
			separator = ""
		}
	}
	return pieces
}

// SplitAfterSlashes splits a word after each run of slashes that has something before it and something after it: where
// a path breaks as print breaks it, in a drawing's label and in a row of code alike.
func SplitAfterSlashes(word string) []string {
	parts, start := []string{}, 0
	for index := range len(word) - 1 {
		endsRun := word[index] == '/' && word[index+1] != '/'
		if endsRun && strings.Trim(word[start:index+1], "/") != "" {
			parts = append(parts, word[start:index+1])
			start = index + 1
		}
	}
	return append(parts, word[start:])
}

// wrapPieces wraps pieces to lines of a balanced width, the cells of the whole shared among the lines asked for,
// widened to the longest piece where a piece is wider; each line takes as many pieces as fit, and none is broken.
func wrapPieces(pieces []piece, lineCount int) []string {
	whole := 0
	for _, next := range pieces {
		whole += next.separatorCells + next.cells
	}
	target := max(ceilingQuotient(whole, lineCount), longestPieceCells(pieces))
	lines, line, lineCells := []string{}, "", 0
	for _, next := range pieces {
		switch {
		case line == "":
			line, lineCells = next.text, next.cells
		case lineCells+next.separatorCells+next.cells <= target:
			line, lineCells = line+next.separator+next.text, lineCells+next.separatorCells+next.cells
		default:
			lines = append(lines, line)
			line, lineCells = next.text, next.cells
		}
	}
	return append(lines, line)
}

// longestPieceCells is how many cells the widest of pieces takes.
func longestPieceCells(pieces []piece) int {
	longest := 0
	for _, next := range pieces {
		longest = max(longest, next.cells)
	}
	return longest
}

// widestCells is how many cells the widest of lines takes.
func widestCells(lines []string) int {
	widest := 0
	for _, line := range lines {
		widest = max(widest, look.CellsOf(line))
	}
	return widest
}
