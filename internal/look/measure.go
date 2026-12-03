package look

import "github.com/clipperhouse/displaywidth"

// CellsOf is how many cells of a monospace grid a text takes, a wide glyph two: a terminal's measure, as the TUI's
// terminal library takes it, displaywidth's with its default options. It measures plain text: a text holding escapes,
// or measured where RUNEWIDTH_EASTASIAN counts ambiguous letters wide, is not its case.
//
//wrapper:the one place a text is measured in cells outside the TUI, so a diagram's layout and its drawing agree
func CellsOf(text string) int {
	return displaywidth.String(text)
}
