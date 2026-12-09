package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// What the command line says after y: the value copied, written after these words for a terminal that takes no
// OSC 52, as the first version wrote it; or that no line found holds a value, around the key that finds one
const (
	copiedOpening        = "copied: "
	nothingToCopyOpening = "nothing to copy: find a value with "
	nothingToCopyClosing = " first"
)

// copiedValue copies the value on the line the search found, as Neovim's yy yanks a line: the match a search or n
// showed stands in for the cursor this TUI has not. The witness is told whether it found one.
func (model Model) copiedValue() (Model, tea.Cmd) {
	value, found := model.screen.valueFound()
	model.witness.Saw(Copied{Found: found})
	if !found {
		model.said = commandMessage{text: nothingToCopyOpening + searchKey + nothingToCopyClosing, failed: true}
		return model, nil
	}
	return model.copied(textCopy(value))
}

// copied is the model after a text went to the reader's clipboard over OSC 52, which the terminal at their end takes,
// the command line saying what went, as the copy names it: y's value found, or what a post's link or code Enter or a
// click took.
func (model Model) copied(copying copyingText) (Model, tea.Cmd) {
	model.said = commandMessage{text: copiedOpening + copying.named, failed: false}
	return model, tea.SetClipboard(copying.text)
}

// textCopy is the copy of a text the command line names by the text itself: the command line is one line, so each run
// of spaces, tabs and line ends in it, as a post's code holds, is said as one space.
func textCopy(text string) copyingText {
	return copyingText{text: text, named: strings.Join(strings.Fields(text), space)}
}

// valueFound is the first value the line of the match standing on the chosen tab carries from where the match starts
// on, a fact's or a link's, so a label found gives the value after it and a link found its own; and whether the line
// carries one there.
func (screen screen) valueFound() (string, bool) {
	shown, standing := screen.standingMatch()
	if !standing {
		return "", false
	}
	drawn := screen.drawn.tabs[screen.chosen]
	at := drawn.spotOf(namedAt(drawn.matches, shown.place))
	column := 0
	for _, piece := range screen.laid[screen.chosen].lines[at.line] {
		column += textWidth(piece.text)
		if piece.copied != "" && column > at.column {
			return piece.copied, true
		}
	}
	return "", false
}
