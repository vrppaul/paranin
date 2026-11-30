package tui

import (
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// typedLine is text the reader types, and the caret in it: the byte the next letter typed goes before, always at the
// start of a letter. The command line and the search type at their end; the form's answers anywhere.
type typedLine struct {
	text  string
	caret int
}

// typedAtEnd is a text typed so far with the caret after it, as the command line and the search hold what is typed.
func typedAtEnd(text string) typedLine {
	return typedLine{text: text, caret: len(text)}
}

// edited is the line after a key, and what the key did to it: Enter enters it; Esc, Ctrl+C, as in Neovim, or a
// backspace on nothing leaves it; a backspace takes back the letter before the caret and Delete the one after it, each
// whole as the terminal shows it; a letter a terminal shows as it is goes in at the caret, while the line holds no
// more code points than its limit. Anything else, a control character among it, is passed over, so it never reaches
// the screen.
func (typing typedLine) edited(key tea.KeyPressMsg, limit int) (typedLine, lineEdit) {
	switch key.String() {
	case enterKey:
		return typing, lineEntered
	case escapeKey, interruptKey:
		return typing, lineLeft
	case backspaceKey:
		if typing.text == "" {
			return typing, lineLeft
		}
		return typing.cut(letterBefore(typing.text, typing.caret), typing.caret)
	case deleteKey:
		return typing.cut(typing.caret, letterAfter(typing.text, typing.caret))
	}
	if !printable(key.Text) {
		return typing, lineKept
	}
	inserted, whole := typing.inserted(key.Text, limit)
	if !whole {
		return typing, lineKept
	}
	return inserted, lineChanged
}

// cut is the line with the bytes from a start to an end taken out, the caret at the start; kept where there are none.
func (typing typedLine) cut(start, end int) (typedLine, lineEdit) {
	if start == end {
		return typing, lineKept
	}
	return typedLine{text: typing.text[:start] + typing.text[end:], caret: start}, lineChanged
}

// inserted is the line with as much of a text in at the caret as its limit of code points leaves room for, whole
// letters, as a browser's maxlength takes a paste, the caret after it; and whether the text went in whole.
func (typing typedLine) inserted(text string, limit int) (typedLine, bool) {
	room, fitting := limit-utf8.RuneCountInString(typing.text), 0
	for fitting < len(text) {
		next := letterAfter(text, fitting)
		room -= utf8.RuneCountInString(text[fitting:next])
		if room < 0 {
			break
		}
		fitting = next
	}
	return typedLine{text: typing.text[:typing.caret] + text[:fitting] + typing.text[typing.caret:], caret: typing.caret + fitting}, fitting == len(text)
}

// moved is the line with its caret moved by a key, and whether the key moves it: ← and → a letter back and on, Home and
// End to the start and the end of the caret's line among the text's lines.
func (typing typedLine) moved(key tea.KeyPressMsg) (typedLine, bool) {
	text, caret := typing.text, typing.caret
	switch key.String() {
	case leftArrow:
		caret = letterBefore(text, caret)
	case rightArrow:
		caret = letterAfter(text, caret)
	case homeKey:
		caret = strings.LastIndex(text[:caret], lineEnd) + len(lineEnd)
	case endKey:
		if after := strings.Index(text[caret:], lineEnd); after >= 0 {
			caret += after
		} else {
			caret = len(text)
		}
	default:
		return typing, false
	}
	return typedLine{text: text, caret: caret}, true
}

// letterBefore is where the letter before a place in a text starts, a grapheme cluster of one code point or more; the
// place itself at the text's start.
func letterBefore(text string, place int) int {
	start := 0
	for rest := text[:place]; rest != ""; {
		cluster, _ := ansi.FirstGraphemeCluster(rest, ansi.GraphemeWidth)
		start, rest = place-len(rest), rest[len(cluster):]
	}
	return start
}

// letterAfter is where the letter after a place in a text ends; the place itself at the text's end.
func letterAfter(text string, place int) int {
	cluster, _ := ansi.FirstGraphemeCluster(text[place:], ansi.GraphemeWidth)
	return place + len(cluster)
}

// shownAround is as much of a text as a room shows with the caret in sight, from a whole letter: the whole text where
// it fits, else from the first letter that leaves what stands before the caret inside the room; and the column the
// caret stands at in it. The room leaves the cursor its cell after the text.
func shownAround(text string, caret, room int) (shown string, caretColumn int) {
	start := 0
	for start < caret && textWidth(text[start:caret]) > room {
		start = letterAfter(text, start)
	}
	end := start
	for end < len(text) && textWidth(text[start:letterAfter(text, end)]) <= room {
		end = letterAfter(text, end)
	}
	return text[start:end], textWidth(text[start:caret])
}
