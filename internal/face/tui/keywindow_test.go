package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// The fewest rows a terminal has that shows the window of keys whole: its nineteen rows, the row above the page and
// the footer
const keyWindowHeight = 21

// Esc, the question mark and the space close the window and do nothing else; any other key closes it and does what
// it does in normal mode.
func TestAKeyClosesTheWindowOfKeys(test *testing.T) {
	cases := []struct {
		name string
		key  string
		// the keys that leave the page as the window leaves it once closed
		without []string
	}{
		{name: "Esc", key: "esc", without: nil},
		{name: "the question mark", key: "?", without: nil},
		{name: "the space", key: "space", without: nil},
		{name: "a key of normal mode", key: "l", without: []string{"l"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := fixtureModel(test, commonWidth, commonHeight)
			got := screenOf(test, pressed(test, model, "?", testCase.key))
			if want := screenOf(test, pressed(test, model, testCase.without...)); got != want {
				test.Errorf("after ? and %s the screen =\n%s\nwant the page as it stands without the window =\n%s", testCase.key, got, want)
			}
		})
	}
}

// The window of keys opens only where it shows whole: there Esc closes the window alone, so the search stays and n
// goes on through it; where the window would stand taller or wider than the screen, the question mark opens nothing,
// the command line says there is no room, as Neovim does, the keys stay in normal mode, and Esc takes the search
// away. A phone's width is the window's own. So on a post beside the blog's list, whose window is eighteen rows tall,
// with the rows for the links it follows and copies and the fold it holds.
func TestTheWindowOfKeysOpensOnlyWhole(test *testing.T) {
	// what the search line says once n goes on to the second match of "the"
	const secondMatch = "/the [2/"
	cases := []struct {
		name   string
		width  int
		height int
		opened bool
	}{
		{name: "a common terminal", width: commonWidth, height: commonHeight, opened: true},
		{name: "a phone", width: phoneWidth, height: tallHeight, opened: true},
		{name: "one as short as the window fits", width: commonWidth, height: keyWindowHeight, opened: true},
		{name: "one a row too short", width: commonWidth, height: keyWindowHeight - 1, opened: false},
		{name: "one a column narrower than the window", width: phoneWidth - 1, height: tallHeight, opened: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, openedModel(test, "blog/1", testCase.width, testCase.height), "/")
			model = pressed(test, typed(test, model, "the"), "enter", "?")
			if below := atTheFoot(screenOf(test, model)); strings.Contains(below, "E36") == testCase.opened {
				test.Errorf("at %dx%d after a search and ? the footer = %q, want no room said: %t",
					testCase.width, testCase.height, below, !testCase.opened)
			}
			model = pressed(test, model, "esc", "n")
			if below := atTheFoot(screenOf(test, model)); strings.Contains(below, secondMatch) != testCase.opened {
				test.Errorf("at %dx%d after a search, ?, Esc and n the footer = %q, want the window opened: %t",
					testCase.width, testCase.height, below, testCase.opened)
			}
		})
	}
}

// A resize that leaves the open window of keys no room closes it, so the keys are back in normal mode, where Esc
// takes the search away.
func TestAResizeClosesAWindowOfKeysLeftNoRoom(test *testing.T) {
	model := pressed(test, fixtureModel(test, commonWidth, commonHeight), append(toExperience(), "/")...)
	model = pressed(test, typed(test, model, "the"), "enter", "?")
	resized, _ := model.Update(tea.WindowSizeMsg{Width: commonWidth, Height: shortHeight})
	if below := atTheFoot(screenOf(test, pressed(test, as[Model](test, resized), "esc", "n"))); strings.Contains(below, "/the") {
		test.Errorf("after a search, ?, a resize too short for the window, Esc and n the footer = %q, want the search gone", below)
	}
}
