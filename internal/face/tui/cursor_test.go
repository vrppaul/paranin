package tui

import (
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

// A terminal narrower than the command line's mark and its margins
const narrowerThanTheMark = 1

// An e and a combining acute accent: one letter on the screen, two code points
const accentedLetter = "e\U00000301"

// While the reader types on the command line, the terminal's own cursor stands on the row of what they typed, right
// after it, on a screen too short to spare rows for nothing too.
func TestTheCursorStandsAfterWhatIsTyped(test *testing.T) {
	cases := []struct {
		name    string
		height  int
		opening string
		text    string
		after   string
	}{
		{name: "a search", height: commonHeight, opening: "/", text: "pa", after: "/pa"},
		{name: "a place or a command", height: commonHeight, opening: ":", text: "", after: ":"},
		{name: "a search on a screen of the fewest rows", height: smallestHeight, opening: "/", text: "pa", after: "/pa"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := typed(test, pressed(test, fixtureModel(test, commonWidth, testCase.height), testCase.opening), testCase.text)
			cursor := model.View().Cursor
			if cursor == nil {
				test.Fatalf("after %s%s no cursor shows, want one", testCase.opening, testCase.text)
			}
			row := strings.Split(screenOf(test, model), lineEnd)[cursor.Position.Y]
			end := strings.Index(row, testCase.after)
			if end < 0 || cursor.Position.X != textWidth(row[:end+len(testCase.after)]) {
				test.Errorf("after %s%s the cursor stands at %+v on the row %q, want it right after %q", testCase.opening, testCase.text,
					cursor.Position, row, testCase.after)
			}
		})
	}
}

// The line typed after a slash or a colon holds as many code points as its limit, of however many bytes, and a key
// past them is passed over whole: a letter of two code points with room for one of them is not cut in half.
func TestAKeyPastTheLimitIsPassedOver(test *testing.T) {
	// the letters typed before the key end in this one, so the line's end tells it from those the key would add
	const lastKept = "b"
	cases := []struct {
		name    string
		opening string
		filler  string
		typed   int
		key     string
	}{
		{name: "a search, a letter past", opening: "/", filler: "a", typed: typedLimit, key: "c"},
		{name: "a place or a command, a letter past", opening: ":", filler: "a", typed: typedLimit, key: "c"},
		{name: "letters of two bytes, a letter past", opening: ":", filler: "ж", typed: typedLimit, key: "c"},
		{name: "a letter of two code points, room for one", opening: ":", filler: "a", typed: typedLimit - 1, key: accentedLetter},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			filled := typed(test, pressed(test, fixtureModel(test, smallestWidth, commonHeight), testCase.opening),
				strings.Repeat(testCase.filler, testCase.typed-utf8.RuneCountInString(lastKept))+lastKept)
			key, _ := utf8.DecodeRuneInString(testCase.key)
			next, _ := filled.Update(tea.KeyPressMsg{Code: key, Text: testCase.key})
			if line := commandLineOf(screenOf(test, as[Model](test, next))); !strings.HasSuffix(line, lastKept) {
				test.Errorf("after %s, %d code points ending in %q and then %q, the command line = %q, want it to end in %q",
					testCase.opening, testCase.typed, lastKept, testCase.key, line, lastKept)
			}
		})
	}
}

// A screen of one row has no row over the footer for the command line: a search typed there leaves the footer in
// sight and shows no cursor.
func TestAScreenOfOneRowKeepsTheFooter(test *testing.T) {
	const oneRow = 1
	model := typed(test, pressed(test, fixtureModel(test, commonWidth, oneRow), "/"), "pa")
	if screen := screenOf(test, model); !strings.Contains(screen, "[example.test]") || model.View().Cursor != nil {
		test.Errorf("on a screen of one row after /pa the screen = %q and the cursor %+v, want the footer and no cursor", screen, model.View().Cursor)
	}
}

// Where the reader types nothing, in normal mode and in the window of keys, no cursor shows: none before a key,
// and none once the search or the command line is left.
func TestNoCursorShowsWhereNothingIsTyped(test *testing.T) {
	cases := []struct {
		name string
		keys []string
	}{
		{name: "normal mode", keys: nil},
		{name: "the window of keys", keys: []string{"?"}},
		{name: "a search left by Esc", keys: []string{"/", "esc"}},
		{name: "a search left by a backspace on nothing", keys: []string{"/", "backspace"}},
		{name: "the command line left by Esc", keys: []string{":", "esc"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if cursor := pressed(test, fixtureModel(test, commonWidth, commonHeight), testCase.keys...).View().Cursor; cursor != nil {
				test.Errorf("after %q a cursor shows at %+v, want none", testCase.keys, *cursor)
			}
		})
	}
}

// On a screen too narrow for what is typed, or for the command line's mark, the cursor stays on the screen, on the row
// over the footer, where the next letter typed goes.
func TestTheCursorStaysOnTheScreen(test *testing.T) {
	// the command line stands on the row over the footer, the screen's last
	const commandLineRow = commonHeight - 2
	cases := []struct {
		name  string
		width int
		text  string
	}{
		{name: "a line too narrow", width: smallestWidth, text: "parser parser"},
		{name: "a line narrower than the mark", width: narrowerThanTheMark, text: "pa"},
		{name: "letters two columns wide", width: smallestWidth, text: "あいうえa"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := typed(test, pressed(test, fixtureModel(test, testCase.width, commonHeight), "/"), testCase.text)
			cursor := model.View().Cursor
			if cursor == nil {
				test.Fatalf("at %d columns after /%s no cursor shows, want one", testCase.width, testCase.text)
			}
			if position := cursor.Position; position.Y != commandLineRow || position.X < 0 || position.X >= testCase.width {
				test.Errorf("at %d columns after /%s the cursor stands at %+v, want it on row %d and on the screen", testCase.width, testCase.text,
					position, commandLineRow)
			}
		})
	}
}
