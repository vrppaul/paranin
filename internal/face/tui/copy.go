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
// showed stands in for the cursor this TUI has not. The value goes to the reader's clipboard over OSC 52, which the
// terminal at their end takes.
func (model Model) copiedValue() (Model, tea.Cmd) {
	value, found := model.screen.valueFound()
	if !found {
		model.said = commandMessage{text: nothingToCopyOpening + searchKey + nothingToCopyClosing, failed: true}
		return model, nil
	}
	// the command line is one line, so each run of spaces, tabs and line ends in a value, as a post's code holds, is
	// said as one space
	model.said = commandMessage{text: copiedOpening + strings.Join(strings.Fields(value), space), failed: false}
	return model, tea.SetClipboard(value)
}

// valueFound is the value of the fact on the line of the match standing on the chosen tab, and whether that line
// holds one.
func (screen screen) valueFound() (string, bool) {
	shown, standing := screen.standingMatch()
	if !standing {
		return "", false
	}
	found := screen.laid[screen.chosen].lines[screen.drawn.tabs[screen.chosen].matches[shown.place]]
	for _, piece := range found {
		if piece.copied != "" {
			return piece.copied, true
		}
	}
	return "", false
}
