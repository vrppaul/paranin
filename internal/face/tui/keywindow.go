package tui

import (
	"slices"
	"strconv"

	tea "charm.land/bubbletea/v2"
)

// The title of the window of keys, and the word for what Esc does there, which the window says of q on any page but
// the résumé
const (
	keysTitle = "keys"
	closeHint = "close"
)

// The name the window of keys goes by on every page's command line, as Neovim's :help opens its own: the command's,
// and its place's, which is how the menu shows the command
const keysPlace = "help"

// The mark between the first tab's number and the last's
const keyRangeMark = "-"

// What the window of keys says Enter does on a link to a page
const followingNote = "follow the link"

// What the command line says where the window of keys has no room on the screen, as Neovim says it of a window
const notEnoughRoom = "E36: Not enough room"

// windowKeys are the keys that open the window of keys and, while it is open, close it.
func windowKeys() []string {
	return []string{keyWindowKey, spaceKey}
}

// keyNotes are the rows of the window of keys on a tab, the keys of normal mode in the order a reader learns them: how
// j, k and Enter go over the tab's links (movingNotes); the keys between tabs only where more than one tab shows; the
// key that switches the session only where there is a session to switch to; and what q does on the tab's page. The
// arrows, Home, End, Shift+Tab and Ctrl+C, which only stand in for keys the window names, are left out.
func (screen screen) keyNotes(place int, switchable bool) []hint {
	notes := append(screen.movingNotes(place), hint{key: topKey + topKey + space + bottomKey, does: "top / bottom"})
	if lastTab := len(screen.tabs) - 1 + firstTabNumber; lastTab > firstTabNumber {
		notes = append(notes,
			hint{key: previousKey + space + nextKey, does: "tab before / after"},
			hint{key: strconv.Itoa(firstTabNumber) + keyRangeMark + strconv.Itoa(lastTab), does: "go to a tab"},
		)
	}
	if switchable {
		notes = append(notes, hint{key: sessionKey, does: "switch session"})
	}
	return append(notes,
		hint{key: commandKey, does: "type a place to go"},
		hint{key: tabKey, does: "complete a place"},
		hint{key: searchKey, does: "find in the tab"},
		hint{key: nextMatchKey + space + previousMatchKey, does: "next / prior match"},
		hint{key: copyKey, does: "copy a found value"},
		hint{key: escapeKey, does: "end the search"},
		hint{key: quitKey, does: closingHint(screen.tabs[place].page)},
	)
}

// movingNotes are the rows of the window of keys that say how j, k and Enter go on a tab: on a tab with no link they
// scroll; on one whose keys stand on a link always, as the list's ways, tags and posts, j and k go from link to link
// and Enter follows one; on one whose links are chosen in sight, a post's, j and k choose a link in sight or scroll,
// and Enter copies a link's address and opens or shuts a fold, each where the tab holds one.
func (screen screen) movingNotes(place int) []hint {
	movingKeys, laid := downKey+space+upKey, screen.laid[place]
	if len(laid.links) == 0 {
		return []hint{{key: movingKeys, does: "line down / up"}}
	}
	switch laid.walk {
	case linkToLink:
		return []hint{{key: movingKeys, does: "link after / before"}, {key: enterMark, does: followingNote}}
	case linkInSight:
		return inSightNotes(laid.links, movingKeys)
	}
	return nil
}

// inSightNotes are the rows of the window of keys on a tab whose links are chosen in sight, a post's: j and k, the keys
// that move given, choose a link in sight or scroll; Enter follows a link, copies a link's address or code, and opens
// or shuts a fold, each where the links hold one.
func inSightNotes(links []laidLink, movingKeys string) []hint {
	notes := []hint{{key: movingKeys, does: "link, else a line"}}
	if slices.ContainsFunc(links, leadsInSite) {
		notes = append(notes, hint{key: enterMark, does: followingNote})
	}
	if slices.ContainsFunc(links, copiesText) {
		notes = append(notes, hint{key: enterMark, does: "copy link or code"})
	}
	if slices.ContainsFunc(links, togglesFold) {
		notes = append(notes, hint{key: enterMark, does: "open / shut a fold"})
	}
	return notes
}

// openKeys opens the window of keys where it shows whole on the screen; where it does not, the keys stay in normal
// mode, so no mode opens unseen, and the command line says there is no room, as Neovim does.
func (model Model) openKeys() (Model, tea.Cmd) {
	if !model.screen.showsKeys() {
		model.said = commandMessage{text: notEnoughRoom, failed: true}
		return model, nil
	}
	model.mode = keysMode{}
	return model, nil
}

// keyInWindow is the model after a key while the window of keys is open: the key closes it, and does what it does
// in normal mode, but for Esc and the keys that open the window, which do nothing more.
func (model Model) keyInWindow(key string) (Model, tea.Cmd) {
	normal := backToNormal()
	model.mode = normal
	if key == escapeKey || slices.Contains(windowKeys(), key) {
		return model, nil
	}
	return model.normalKey(normal, key)
}

// keyWindow paints the window of keys: its title, and how it closes, at the right; a rule; then each row, its keys
// in a column as wide as the widest and what they do after it.
func (paint paint) keyWindow(notes []hint) paintedWindow {
	keysWidth, doesWidth := 0, 0
	for _, note := range notes {
		keysWidth, doesWidth = max(keysWidth, textWidth(note.key)), max(doesWidth, textWidth(note.does))
	}
	inner := spaceWidth + keysWidth + itemGap + doesWidth + spaceWidth
	rows := []string{}
	for _, note := range notes {
		pieces := []piece{{text: space + padded(note.key, keysWidth+itemGap), part: partWindowName}, {text: padded(note.does, doesWidth+spaceWidth), part: partWindowNote}}
		rows = append(rows, paint.cut(pieces, inner).text)
	}
	return paint.framed(paint.windowHeading(keysTitle, inner), rows, inner)
}
