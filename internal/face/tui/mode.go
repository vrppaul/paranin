package tui

import (
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// The most code points the line typed after a slash or a colon holds: far past any place, command or search here,
// and few enough that the work each key does on the line stays small however long a session types.
const typedLimit = 256

// mode is what the keys do, with what the keys pressed so far leave pending in it: move through the page, type a
// search, type a command, close the window of keys, or write in the form.
//
//sumtype:decl
type mode interface {
	mode()
}

// normalMode moves through the page and between tabs; topPending is whether a first g waits for its second.
type normalMode struct {
	topPending bool
}

// backToNormal is normal mode as the keys come back to it, nothing pending.
func backToNormal() normalMode {
	return normalMode{topPending: false}
}

// searchMode types a search after the slash: what is typed, and the line the chosen tab's page stood at when the
// reader typed the slash, which what they type seeks its first match from, and the page goes back to while what is
// typed matches nothing and once the reader leaves the search line unconfirmed.
type searchMode struct {
	typed   string
	begunAt int
}

// commandMode types a place to go to, or a command, after the colon: the line as it stands, and what Tab goes round
// for it.
type commandMode struct {
	typed      string
	completion completionState
}

// keysMode shows the window of keys, which the next key closes.
type keysMode struct{}

// formMode shows the form's window, where the keys write a letter to the author: the form, and its window as the
// form stands, laid out and painted again for each key that changes it, the page under it kept.
type formMode struct {
	form   letterForm
	window paintedForm
}

func (normalMode) mode()  {}
func (searchMode) mode()  {}
func (commandMode) mode() {}
func (keysMode) mode()    {}
func (formMode) mode()    {}

// lineEdit is what a key does to the line the reader types: nothing, a change to it, leaving it, or Enter on it.
type lineEdit int

const (
	lineKept lineEdit = iota
	lineChanged
	lineLeft
	lineEntered
)

// key is the search line after a key, and what the key did to it.
func (typing searchMode) key(key tea.KeyPressMsg) (searchMode, lineEdit) {
	typed, edit := edited(typing.typed, key)
	typing.typed = typed
	return typing, edit
}

// key is the command line after a key, and what the key did to it: Tab and Shift+Tab go round the completions, as a
// change to the line; any other key edits the line, and the completions are worked out anew from what it offers.
func (typing commandMode) key(key tea.KeyPressMsg, offered offers) (commandMode, lineEdit) {
	switch key.String() {
	case tabKey:
		return typing.completed(forwardStep, offered.menuRows), lineChanged
	case backwardTabKey:
		return typing.completed(backwardStep, offered.menuRows), lineChanged
	}
	typed, edit := edited(typing.typed, key)
	if edit != lineChanged {
		return typing, edit
	}
	return commandMode{typed: typed, completion: completionsOf(typed, offered)}, edit
}

// openedCommandLine is the command line as a colon opens it, empty; Tab goes round the places offered before anything
// is typed.
func openedCommandLine(offered offers) commandMode {
	return commandMode{typed: "", completion: completionsOf("", offered)}
}

// completed is the command line with the item a step on chosen and written on it, as Neovim's wildmenu goes round,
// the menu over it showing so many rows: what the reader typed is a place in the round, before the first and after
// the last, so Tab from it chooses the first, Shift+Tab the last, and a step past either end writes what they typed
// again.
func (typing commandMode) completed(step, menuRows int) commandMode {
	completion := typing.completion
	listed := completion.listed
	if len(listed) == 0 {
		return typing
	}
	next := wrapped(completion.chosen+typedPlaces+step, len(listed)+typedPlaces) - typedPlaces
	typing.typed, typing.completion.chosen = completion.typed, next
	typing.completion.first = firstInSight(completion.first, next, menuRows, len(listed))
	if next != noneChosen {
		typing.typed = listed[next].written
	}
	return typing
}

// edited is the line the reader types after a key, and what the key did to it: Enter enters it; a letter a terminal
// shows as it is adds itself, up to the line's limit, a backspace takes the last letter back, whole as the terminal
// shows it, and Esc, Ctrl+C, as in Neovim, or a backspace on nothing leaves the line. Anything else, a control
// character among it, is passed over, so it never reaches the screen.
func edited(typing string, key tea.KeyPressMsg) (string, lineEdit) {
	switch key.String() {
	case enterKey:
		return typing, lineEntered
	case escapeKey, interruptKey:
		return typing, lineLeft
	case backspaceKey:
		if typing == "" {
			return typing, lineLeft
		}
		return withoutLastLetter(typing), lineChanged
	}
	if !printable(key.Text) || utf8.RuneCountInString(typing)+utf8.RuneCountInString(key.Text) > typedLimit {
		return typing, lineKept
	}
	return typing + key.Text, lineChanged
}

// withoutLastLetter is a text with its last letter, a grapheme cluster of one code point or more, taken off.
func withoutLastLetter(text string) string {
	lastStart := 0
	for rest := text; rest != ""; {
		letter, _ := ansi.FirstGraphemeCluster(rest, ansi.GraphemeWidth)
		lastStart, rest = len(text)-len(rest), rest[len(letter):]
	}
	return text[:lastStart]
}
