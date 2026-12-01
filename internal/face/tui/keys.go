package tui

import (
	"strconv"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

// The keys a reader presses, as Bubble Tea names them
const (
	quitKey          = "q"
	interruptKey     = "ctrl+c"
	downKey          = "j"
	downArrow        = "down"
	upKey            = "k"
	upArrow          = "up"
	topKey           = "g"
	homeKey          = "home"
	bottomKey        = "G"
	endKey           = "end"
	nextKey          = "l"
	rightArrow       = "right"
	tabKey           = "tab"
	previousKey      = "h"
	leftArrow        = "left"
	backwardTabKey   = "shift+tab"
	searchKey        = "/"
	commandKey       = ":"
	keyWindowKey     = "?"
	spaceKey         = "space"
	nextMatchKey     = "n"
	previousMatchKey = "N"
	copyKey          = "y"
	sessionKey       = "s"
	escapeKey        = "esc"
	enterKey         = "enter"
	backspaceKey     = "backspace"
	deleteKey        = "delete"
	// sendKey sends the letter from the form's message, as Ctrl+D ends a letter in mail(1), since a terminal tells no
	// Ctrl+Enter from Enter
	sendKey = "ctrl+d"
)

// action is what a key does in normal mode. No number before a key counts it, as the page's vim keys take none.
type action func(model Model) (Model, tea.Cmd)

// normalActions are what each key does in normal mode; gg, the second g's, goes to the top as Home does.
func normalActions() map[string]action {
	actions := map[string]action{
		quitKey:      Model.closed,
		interruptKey: Model.quit,
		downKey:      Model.downward,
		downArrow:    Model.downward,
		upKey:        Model.upward,
		upArrow:      Model.upward,
		enterKey:     Model.followLink,
		topKey:       Model.home,
		homeKey:      Model.home,
		bottomKey:    Model.end,
		endKey:       Model.end,
		nextKey:      Model.nextTab,
		rightArrow:   Model.nextTab,
		tabKey: func(model Model) (Model, tea.Cmd) {
			return model.commandLineCompleted(forwardStep), nil
		},
		previousKey: Model.previousTab,
		leftArrow:   Model.previousTab,
		backwardTabKey: func(model Model) (Model, tea.Cmd) {
			return model.commandLineCompleted(backwardStep), nil
		},
		searchKey:        Model.startSearch,
		commandKey:       Model.commandLineOpened,
		nextMatchKey:     Model.nextMatch,
		previousMatchKey: Model.previousMatch,
		copyKey:          Model.copiedValue,
		sessionKey:       Model.sessionSwitched,
		escapeKey:        Model.endSearch,
	}
	for _, key := range windowKeys() {
		actions[key] = Model.openKeys
	}
	return actions
}

// pressed is the model after a key, as the mode it is in takes it. Esc typed just before a key reaches a terminal
// program glued to it, as the key with Alt, so such a key is read as Esc and then the key.
func (model Model) pressed(key tea.KeyPressMsg) (Model, tea.Cmd) {
	if key.Mod&tea.ModAlt != 0 {
		escaped, _ := model.pressed(tea.KeyPressMsg{Code: tea.KeyEscape})
		key.Mod &^= tea.ModAlt
		return escaped.pressed(key)
	}
	switch typing := model.mode.(type) {
	case searchMode:
		return model.typedInSearch(typing, key), nil
	case commandMode:
		return model.typedInCommand(typing, key)
	case keysMode:
		return model.keyInWindow(key.String())
	case formMode:
		return model.keyInForm(typing, key)
	case normalMode:
		return model.normalKey(typing, key.String())
	}
	return model, nil
}

// normalKey is the model after a key in normal mode: a digit choosing its tab, a first g, or a key's action.
func (model Model) normalKey(normal normalMode, key string) (Model, tea.Cmd) {
	model = model.pendingAndSaidCleared()
	if digit, isDigit := digitOf(key); isDigit {
		return model.withScreen(model.screen.numbered(digit)), nil
	}
	if key == topKey && !normal.topPending {
		model.mode = normalMode{topPending: true}
		return model, nil
	}
	act, known := model.held.actions[key]
	if !known {
		return model, nil
	}
	return act(model)
}

// pendingAndSaidCleared is the model as any input in normal mode leaves it, a key, a click or the wheel: a first g
// dropped, and what the command line said cleared.
func (model Model) pendingAndSaidCleared() Model {
	model.said = commandMessage{text: "", failed: false}
	model.mode = backToNormal()
	return model
}

// digitOf is the digit a key names, where it names one.
func digitOf(key string) (int, bool) {
	digit, err := strconv.Atoi(key)
	return digit, err == nil
}

func (model Model) quit() (Model, tea.Cmd) {
	return model, tea.Quit
}

// downward is j's and the down arrow's: on a tab with links a link on, else a line down.
func (model Model) downward() (Model, tea.Cmd) {
	return model.withScreen(model.screen.movedBy(forwardStep)), nil
}

// upward is k's and the up arrow's: on a tab with links a link back, else a line up.
func (model Model) upward() (Model, tea.Cmd) {
	return model.withScreen(model.screen.movedBy(backwardStep)), nil
}

func (model Model) home() (Model, tea.Cmd) {
	return model.withScreen(model.screen.scrolledTo(0)), nil
}

func (model Model) end() (Model, tea.Cmd) {
	return model.withScreen(model.screen.scrolledToEnd()), nil
}

func (model Model) nextTab() (Model, tea.Cmd) {
	return model.withScreen(model.screen.tabStepped(forwardStep)), nil
}

func (model Model) previousTab() (Model, tea.Cmd) {
	return model.withScreen(model.screen.tabStepped(backwardStep)), nil
}

// shownLetter is a letter of a text from outside as strings.Map keeps it: a letter a terminal shows as it is, any
// other, a control character among them, left out, so the text reaches the screen only as letters, as what the reader
// types does.
func shownLetter(letter rune) rune {
	if unicode.IsPrint(letter) {
		return letter
	}
	return leftOut
}

// What strings.Map leaves a letter out for
const leftOut = -1

// A tab, which a message keeps, and the space a line of one takes it as
const (
	tabRune   = '\t'
	spaceRune = ' '
)

// shownLetterOrTab is a letter of a text from outside as a message keeps it: a tab, and every letter shownLetter
// keeps.
func shownLetterOrTab(letter rune) rune {
	if letter == tabRune {
		return letter
	}
	return shownLetter(letter)
}

// shownLetterTabAsSpace is a letter of a text from outside as a line of one keeps it: a tab as a space, and every
// letter shownLetter keeps.
func shownLetterTabAsSpace(letter rune) rune {
	if letter == tabRune {
		return spaceRune
	}
	return shownLetter(letter)
}

// printable is whether typed text is letters a terminal shows as they are, with no control character among them.
func printable(text string) bool {
	for _, letter := range text {
		if !unicode.IsPrint(letter) {
			return false
		}
	}
	return text != ""
}
