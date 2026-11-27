package tui

import (
	"image/color"
	"strings"
)

// The bar that hangs out in the page's margin beside what it marks, as the page hangs it (DESIGN.md, Outline and The
// TUI): before the Outline's heading read, and beside each role of the experience on its career; and the room it
// hangs in before the column it marks
const (
	barMark    = "▌"
	marginHang = 2
)

// marginMark is a mark lines hang in the page's margin beside each of them, out of the page's columns, as the
// career's bar beside a role (DESIGN.md, The TUI): the lines, from the first to the one past the last, and its text
// and kind. The layout says what it is; the paint stands it in the margin, where the margin has room for it.
type marginMark struct {
	lines lineSpan
	text  string
	kind  kind
}

// noMarginMark is the mark of a line that hangs none.
func noMarginMark() marginMark {
	return marginMark{lines: lineSpan{first: 0, end: 0}, text: "", kind: kindText}
}

// shiftedMarks are marks in the margin each beside lines a number of lines lower.
func shiftedMarks(marks []marginMark, lines int) []marginMark {
	shifted := make([]marginMark, 0, len(marks))
	for _, mark := range marks {
		mark.lines = lineSpan{first: mark.lines.first + lines, end: mark.lines.end + lines}
		shifted = append(shifted, mark)
	}
	return shifted
}

// marginOf paints the page's margin before a line, as wide as the frame leaves it: the mark the line hangs there
// standing out from the page by the room it hangs in, its text in a faded colour where one is given; blank where the
// line hangs none, or the margin is narrower than that room, where no mark shows.
func (paint paint) marginOf(mark marginMark, frame frame, faded color.Color) string {
	if frame.left < marginHang {
		return strings.Repeat(space, frame.left)
	}
	unmarked := lineMarks{named: noMatch, pointed: columnSpan{start: 0, end: 0}, split: 0, margin: noMarginMark()}
	painted, width := paint.line([]matchedRun{{run: plainRun(mark.text, mark.kind), occurrence: noMatch}}, 0, marginHang, faded, unmarked)
	return strings.Repeat(space, frame.left-marginHang) + painted + strings.Repeat(space, marginHang-width)
}
