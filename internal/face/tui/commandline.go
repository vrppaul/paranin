package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// The command line's words for the keys it names: what Enter does on a place or a command, and on a search; what Tab
// does; what Esc does
const (
	enterMark  = "↵"
	goHint     = "go"
	findHint   = "find"
	nextHint   = "next"
	cancelHint = "cancel"
)

// The room between two keys the command line names, and between the count of the matches and the first of them
const (
	hintGap  = 3
	countGap = 4
)

// The columns the terminal's cursor takes on the command line, after what is typed
const cursorWidth = 1

// commandLine is the command line as the keys leave it, over the footer as Neovim's stands with no row of its own:
// the row painted, nothing where it does not show; and where the reader types on it, the column what is typed ends
// at, which the menu over it stands by, and the terminal's cursor.
type commandLine struct {
	row      string
	typedEnd int
	cursor   *tea.Cursor
}

// commandLine is the command line while the reader types after a slash or a colon; or, where they type nothing, what
// the last key said.
func (model Model) commandLine() commandLine {
	shown := model.screen
	switch typing := model.mode.(type) {
	case searchMode:
		return shown.typedLine(searchMark, typing.typed, shown.searchHints())
	case commandMode:
		return shown.typedLine(commandKey, typing.typed, typing.completion.hints())
	case normalMode, keysMode, formMode:
	}
	return shown.saidLine(model.said)
}

// saidLine is the command line saying what a key said, alone on the row, so it has the row's whole width; or nothing.
func (screen screen) saidLine(message commandMessage) commandLine {
	margin := screen.drawn.footer.place.margin
	// what is said longer than the row, a long value copied, is cut at its right margin with the mark that says so
	said := piece{text: ansi.Truncate(message.text, screen.frame.width-sides*margin, cutMark), part: partSaid}
	if message.failed {
		said.part = partFailure
	}
	if said.text == "" {
		return commandLine{row: "", typedEnd: 0, cursor: nil}
	}
	return commandLine{row: screen.paint.panelLine([]piece{said}, nil, margin, screen.frame.width), typedEnd: 0, cursor: nil}
}

// searchHints are what the command line names at its right while the reader types a search: which of how many
// matches the page shows, where what is typed matches, as the chosen tab marks it, then what Enter and Esc do.
func (screen screen) searchHints() []piece {
	hints := hintPieces([]hint{{key: enterMark, does: findHint}, {key: escapeKey, does: cancelHint}})
	drawn := screen.drawn.tabs[screen.chosen]
	if drawn.marks.named.occurrence == noMatch {
		return hints
	}
	count := matchCount(drawn.marks.named.place, len(drawn.matches))
	return append([]piece{{text: count, part: partCount}, {text: strings.Repeat(space, countGap), part: partPanel}}, hints...)
}

// typedLine is the command line as the reader types on it after a mark, the keys it names at its right where they
// fit beside what is typed, and the terminal's own cursor after what they typed, held within the screen: a bar the
// terminal blinks, so the program writes nothing to blink it and an idle session's timeout still runs out, in the
// accent where the terminal shows many colours; none where the screen has no row for it.
func (screen screen) typedLine(mark, typed string, hints []piece) commandLine {
	margin := screen.drawn.footer.place.margin
	opening := []piece{{text: mark, part: partCommandMark}}
	room := screen.frame.width - sides*margin - piecesWidth(opening) - cursorWidth
	shown, shownWidth := shownTyping(typed, room)
	if shownWidth+hintGap+piecesWidth(hints) > room {
		hints = nil
	}
	row := screen.paint.panelLine(append(opening, piece{text: shown, part: partTyped}), hints, margin, screen.frame.width)
	end := margin + piecesWidth(opening) + shownWidth
	line, lineShown := screen.frame.commandRow()
	if !lineShown {
		return commandLine{row: row, typedEnd: end, cursor: nil}
	}
	position := tea.Position{X: max(min(end, screen.frame.width-cursorWidth), 0), Y: line}
	return commandLine{row: row, typedEnd: end, cursor: screen.paint.cursorAt(position)}
}

// cursorAt is the terminal's own cursor at a place of the screen, where the reader types: a bar the terminal blinks,
// in the accent where the terminal shows many colours.
func (paint paint) cursorAt(position tea.Position) *tea.Cursor {
	return &tea.Cursor{Position: position, Color: paint.cursorColour, Shape: tea.CursorBar, Blink: true}
}

// shownTyping is the end of what is typed that fits in the room, from a whole letter, and how wide it is.
func shownTyping(typed string, room int) (shown string, shownWidth int) {
	shown, shownWidth = typed, textWidth(typed)
	for shown != "" && shownWidth > room {
		letter, _ := ansi.FirstGraphemeCluster(shown, ansi.GraphemeWidth)
		shown, shownWidth = shown[len(letter):], shownWidth-textWidth(letter)
	}
	return shown, shownWidth
}

// hintPieces are keys and what each does, a gap between each two.
func hintPieces(hints []hint) []piece {
	gap := piece{text: strings.Repeat(space, hintGap), part: partPanel}
	pieces := []piece{}
	for index, named := range hints {
		if index > 0 {
			pieces = append(pieces, gap)
		}
		pieces = append(pieces, piece{text: named.key, part: partPanelKey}, piece{text: space + named.does, part: partPanelNote})
	}
	return pieces
}

// panelLine paints a row of the panel of a width: pieces from a margin in at its left, which have the row to its
// edge where none stand at its right, as what a key says has; pieces ending a margin in from its right, cut at the
// room left; and the panel's ground between and around them.
func (paint paint) panelLine(left, right []piece, margin, width int) string {
	ground := paint.parts[partPanel]
	opening := paint.cut(left, width-margin)
	ending := paint.cut(right, width-sides*margin-opening.width)
	endMargin := 0
	if ending.width > 0 {
		endMargin = margin
	}
	fill := strings.Repeat(space, max(width-margin-opening.width-ending.width-endMargin, 0))
	return ground.Render(strings.Repeat(space, margin)) + opening.text + ground.Render(fill) + ending.text + ground.Render(strings.Repeat(space, endMargin))
}
