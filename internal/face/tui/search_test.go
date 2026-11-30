package tui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// The keys that reach the experience tab, which opens with its line, the technologies it puts forward beside it
func toExperience() []string {
	return []string{"l"}
}

// The experience tab of the fixture on a short screen: a word of its first line, which a page opened on the tab shows
// at its top; how many stops the keys go on to its first fold, past the head's Go and Northwind's three technologies,
// the fold's line after the first "kept", holding the second "Northwind" and before the second "kept"; and the ruler's
// word for a page at its end
const (
	experienceTop  = "Ships"
	stopsToTheFold = 4
	atTheEnd       = "Bot"
)

// toTheFold are the keys that take the experience tab's keys and page to its first fold.
func toTheFold() []string {
	return slices.Repeat([]string{"j"}, stopsToTheFold)
}

// A project's page of the fixture, a tab of no link, as a test scrolls it a line at a time on a short screen: a word
// of its first line, which the page opened shows at its top; one of the line under it, which a line down brings to the
// top; and the rule over its mail, on the line before its last page
const (
	projectPageTop    = "Tidies files."
	projectPageSecond = "A tool that tidies"
	projectBeforeEnd  = frameAcross
)

// toProjectPage is a session on the fixture content on a screen of a size, showing a project's page, a tab of no link.
//
//wrapper:names the tab of no link the scrolling keys and the search are tested on
func toProjectPage(test *testing.T, width, height int) Model {
	return commanded(test, fixtureModel(test, width, height), "e tidy-tool")
}

// Words of the first line of the fixture's projects tab, the projects' line, which no other tab holds
const projectsTop = "Small tools"

// A search finds its text in the tab, whatever its case, scrolls to the first line holding it at or after where
// the page stood, and says which match of how many it shows.
func TestASearchScrollsToItsFirstMatch(test *testing.T) {
	cases := []struct {
		name  string
		query string
		holds []string
		lacks string
	}{
		{name: "a word of one line", query: "parser", holds: []string{"Wrote the first parser", "/parser [1/1]"}, lacks: "Northwind"},
		{name: "a word in another case", query: "PARSER", holds: []string{"Wrote the first parser", "/PARSER [1/1]"}, lacks: "Northwind"},
		{name: "a word of two lines", query: "kept", holds: []string{"Kept the queue moving", "/kept [1/2]"}, lacks: "Northwind"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, fixtureModel(test, commonWidth, shortHeight), append(toExperience(), "/")...)
			screen := screenOf(test, pressed(test, typed(test, model, testCase.query), "enter"))
			for _, want := range testCase.holds {
				if !strings.Contains(screen, want) {
					test.Errorf("after searching %q the screen =\n%s\nwant it to hold %q", testCase.query, screen, want)
				}
			}
			if strings.Contains(screen, testCase.lacks) {
				test.Errorf("after searching %q the screen =\n%s\nwant it scrolled past %q", testCase.query, screen, testCase.lacks)
			}
		})
	}
}

// n and N show the next match and the one before, round from the last to the first, each match a step of its own.
// The experience tab holds "the" seven times, the last two on one line.
func TestTheMatchKeysGoRoundTheMatches(test *testing.T) {
	// the steps from the first match to the last
	const toTheLast = 6
	cases := []struct {
		name  string
		keys  []string
		holds string
	}{
		{name: "n shows the next match", keys: []string{"n"}, holds: "/the [2/7]"},
		{name: "two matches of one line are two steps", keys: slices.Repeat([]string{"n"}, toTheLast), holds: "/the [7/7]"},
		{name: "n goes round to the first", keys: slices.Repeat([]string{"n"}, toTheLast+1), holds: "/the [1/7]"},
		{name: "N goes round to the last", keys: []string{"N"}, holds: "/the [7/7]"},
		{name: "N goes back", keys: []string{"n", "n", "N"}, holds: "/the [2/7]"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, fixtureModel(test, commonWidth, shortHeight), append(toExperience(), "/")...)
			model = pressed(test, pressed(test, typed(test, model, "the"), "enter"), testCase.keys...)
			if screen := screenOf(test, model); !strings.Contains(screen, testCase.holds) {
				test.Errorf("after %q the screen =\n%s\nwant it to hold %q", testCase.keys, screen, testCase.holds)
			}
		})
	}
}

// A search starts from where the page stands: its first match is the first at or after the page's top line, the
// top line itself among them, counted so while the reader types as once they search.
func TestASearchStartsWhereThePageStands(test *testing.T) {
	cases := []struct {
		name  string
		keys  []string
		query string
		after []string
		holds string
	}{
		{name: "a match after the top line", keys: toTheFold(), query: "kept", after: []string{"enter"}, holds: "/kept [2/2]"},
		{name: "a match on the top line", keys: toTheFold(), query: "northwind", after: []string{"enter"}, holds: "/northwind [2/2]"},
		{name: "the count while the reader types", keys: toTheFold(), query: "kept", after: nil, holds: "[2/2]"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, fixtureModel(test, commonWidth, shortHeight), append(append(toExperience(), testCase.keys...), "/")...)
			if screen := screenOf(test, pressed(test, typed(test, model, testCase.query), testCase.after...)); !strings.Contains(screen, testCase.holds) {
				test.Errorf("after %q, searching %q and %q the screen =\n%s\nwant it to hold %q", testCase.keys, testCase.query, testCase.after, screen, testCase.holds)
			}
		})
	}
}

// n and N go on from the match shown even where the page can scroll no further, so no match is skipped; each tab
// keeps the match it showed while the reader looks at another; and a tab that has shown none starts at its top line,
// as Enter does, and N there goes to the match before it. The experience tab holds an e 71 times, four of them on its
// top line, and the first tab, which opens at its top, 45 times, its top line among them.
func TestTheMatchShownIsWhereTheNextGoesOnFrom(test *testing.T) {
	cases := []struct {
		name  string
		keys  []string
		holds string
	}{
		{name: "back over the last page", keys: []string{"N", "N"}, holds: "/e [70/71]"},
		{name: "back to a tab left", keys: []string{"n", "n", "n", "l", "h", "n"}, holds: "/e [5/71]"},
		{name: "on a tab with no match shown", keys: []string{"h", "n"}, holds: "/e [1/45]"},
		{name: "back from a tab's top line with no match shown", keys: []string{"h", "N"}, holds: "/e [45/45]"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, fixtureModel(test, commonWidth, shortHeight), append(toExperience(), "/")...)
			model = pressed(test, pressed(test, typed(test, model, "e"), "enter"), testCase.keys...)
			if screen := screenOf(test, model); !strings.Contains(screen, testCase.holds) {
				test.Errorf("after %q the screen =\n%s\nwant it to hold %q", testCase.keys, screen, testCase.holds)
			}
		})
	}
}

// A search that finds nothing says so, as Neovim does, and leaves the page where it was.
func TestASearchThatFindsNothingTellsTheReader(test *testing.T) {
	model := pressed(test, fixtureModel(test, commonWidth, shortHeight), append(toExperience(), "/")...)
	screen := screenOf(test, pressed(test, typed(test, model, "zebra"), "enter"))
	if !strings.Contains(screen, "E486") || !strings.Contains(screen, "zebra") || !strings.Contains(screen, experienceTop) {
		test.Errorf("after searching what is not there the screen =\n%s\nwant E486 and the page where it was", screen)
	}
}

// What the reader types is shown after the slash as they type it, with which of how many matches the page shows: a
// backspace takes the last letter back, one on nothing ends the search, and Esc ends it unsought.
func TestTheSearchLineFollowsTheTyping(test *testing.T) {
	cases := []struct {
		name  string
		text  string
		keys  []string
		holds string
		lacks string
	}{
		{name: "typing shows after the slash", text: "pars", keys: nil, holds: "/pars", lacks: "tab next"},
		{name: "the matches are counted as the reader types", text: "the", keys: nil, holds: "[1/7]", lacks: "E486"},
		{name: "a backspace takes a letter back", text: "parserx", keys: []string{"backspace", "enter"}, holds: "/parser [1/1]", lacks: "parserx"},
		{name: "a backspace takes a letter of two code points back whole", text: "parser" + accentedLetter, keys: []string{"backspace", "enter"}, holds: "/parser [1/1]", lacks: "E486"},
		{name: "a backspace on nothing ends the search", text: "", keys: []string{"backspace"}, holds: experienceTop, lacks: "esc cancel"},
		{name: "Esc ends the search unsought", text: "parser", keys: []string{"esc"}, holds: experienceTop, lacks: "/parser"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, fixtureModel(test, commonWidth, shortHeight), append(toExperience(), "/")...)
			screen := screenOf(test, pressed(test, typed(test, model, testCase.text), testCase.keys...))
			if !strings.Contains(screen, testCase.holds) || strings.Contains(atTheFoot(screen), testCase.lacks) {
				test.Errorf("after typing %q and %q the screen =\n%s\nwant it to hold %q, below its page not %q", testCase.text,
					testCase.keys, screen, testCase.holds, testCase.lacks)
			}
		})
	}
}

// What the command line says lasts one key, and the search lasts until it is taken away: Esc in normal mode takes
// it, so n finds nothing to go to; a second slash opens on nothing typed.
func TestTheSearchAndWhatTheCommandLineSaidEnd(test *testing.T) {
	cases := []struct {
		name  string
		keys  []string
		lacks string
	}{
		{name: "a key wipes what the command line said", keys: []string{"j"}, lacks: "[1/7]"},
		{name: "Esc takes the search away", keys: []string{"esc", "n"}, lacks: "/the"},
		{name: "a second slash opens on nothing typed", keys: []string{"/"}, lacks: "the"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, fixtureModel(test, commonWidth, shortHeight), append(toExperience(), "/")...)
			confirmed := pressed(test, typed(test, model, "the"), "enter")
			if said := atTheFoot(screenOf(test, confirmed)); !strings.Contains(said, "/the [1/7]") {
				test.Fatalf("after a search for the, confirmed, the footer = %q, want the match shown", said)
			}
			model = pressed(test, confirmed, testCase.keys...)
			if below := atTheFoot(screenOf(test, model)); strings.Contains(below, testCase.lacks) {
				test.Errorf("after %q the footer = %q, want no %q", testCase.keys, below, testCase.lacks)
			}
		})
	}
}

// A match the search scrolls to stays in sight under what the command line says of it, on a screen with no row of
// crosses for the command line to stand on as on one with them: here the experience tab's last line.
func TestAMatchShowsBesideWhatTheCommandLineSays(test *testing.T) {
	// a screen shorter than the experience tab, at a phone's width as at a common one
	const shorterThanTheTab = 10
	cases := []struct {
		name  string
		width int
	}{
		{name: "a phone's screen, with no crosses", width: phoneWidth},
		{name: "a common screen, with crosses", width: commonWidth},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, fixtureModel(test, testCase.width, shorterThanTheTab), append(toExperience(), "/")...)
			screen := screenOf(test, pressed(test, typed(test, model, "outages"), "enter"))
			if page := aboveTheCommandLine(screen); !strings.Contains(page, "outages") || !strings.Contains(commandLineOf(screen), "/outages") {
				test.Errorf("after searching the last line the screen =\n%s\nwant the match on the page over the command line", screen)
			}
		})
	}
}

// n goes on from the page as the reader left it: from the match it showed while the page stays, from the page's
// top once they scroll it.
func TestTheNextMatchFollowsThePage(test *testing.T) {
	cases := []struct {
		name  string
		keys  []string
		holds string
	}{
		{name: "from the match shown", keys: []string{"n"}, holds: "/the [2/7]"},
		{name: "from the top line after a scroll to the fold", keys: []string{"j", "j", "n"}, holds: "/the [3/7]"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, fixtureModel(test, commonWidth, shortHeight), append(toExperience(), "/")...)
			model = pressed(test, pressed(test, typed(test, model, "the"), "enter"), testCase.keys...)
			if screen := screenOf(test, model); !strings.Contains(screen, testCase.holds) {
				test.Errorf("after %q the screen =\n%s\nwant it to hold %q", testCase.keys, screen, testCase.holds)
			}
		})
	}
}

// A new search forgets the matches the old one showed: back on a tab, n starts by the page's top again. The fourth
// match of "the" leaves the experience tab with the line of the second "kept" in sight, where the old match would send
// n round to the first match of "kept" rather than on to the second.
func TestANewSearchForgetsTheMatchesShown(test *testing.T) {
	model := pressed(test, fixtureModel(test, commonWidth, shortHeight), append(toExperience(), "/")...)
	model = pressed(test, typed(test, model, "the"), "enter", "n", "n", "n", "l", "/")
	model = pressed(test, typed(test, model, "kept"), "enter", "h", "n")
	if screen := screenOf(test, model); !strings.Contains(screen, "/kept [2/2]") {
		test.Errorf("after a new search and back on the tab the screen =\n%s\nwant the second line holding kept", screen)
	}
}

// A resize forgets the matches shown, which were lines of the layout gone: n starts by the page's top again. A
// project's page holds an e 55 times, two of them on its top line.
func TestAResizeForgetsTheMatchesShown(test *testing.T) {
	model := pressed(test, toProjectPage(test, commonWidth, shortHeight), "/")
	resized, _ := pressed(test, typed(test, model, "e"), "enter").Update(tea.WindowSizeMsg{Width: commonWidth, Height: shortHeight})
	if screen := screenOf(test, pressed(test, as[Model](test, resized), "n")); !strings.Contains(screen, "/e [1/55]") {
		test.Errorf("after a resize and n the screen =\n%s\nwant the match on the top line", screen)
	}
}

// Esc typed just before a key reaches the program glued to it, as the key with Alt: it is read as Esc, then the
// key, so the search typed ends and n goes on.
func TestEscapeGluedToAKeyIsReadAsBoth(test *testing.T) {
	model := pressed(test, fixtureModel(test, commonWidth, shortHeight), append(toExperience(), "/")...)
	model = pressed(test, pressed(test, typed(test, model, "the"), "enter"), "/")
	next, _ := model.Update(tea.KeyPressMsg{Code: 'n', Mod: tea.ModAlt})
	if screen := screenOf(test, as[Model](test, next)); !strings.Contains(screen, "/the [2/7]") {
		test.Errorf("after Esc glued to n the screen =\n%s\nwant the search ended and the next match", screen)
	}
}

// While the reader types a search, the page goes to its first match at or after where the page stood, as
// Neovim's incsearch does, and back there while what is typed matches nothing, or once the reader leaves it
// unsought.
func TestThePageFollowsTheSearchTyped(test *testing.T) {
	cases := []struct {
		name   string
		before []string
		text   string
		keys   []string
		holds  string
		lacks  string
	}{
		{name: "typing goes to the first match", before: nil, text: "parser", keys: nil, holds: "Wrote the first parser", lacks: "Northwind"},
		{name: "typing goes to the first match after the page", before: toTheFold(), text: "kept", keys: nil, holds: "Kept the build", lacks: "Kept the queue"},
		{name: "typing what matches nothing goes back", before: nil, text: "parserz", keys: nil, holds: experienceTop, lacks: "Wrote the first parser"},
		{name: "a backspace goes to the match again", before: nil, text: "parserz", keys: []string{"backspace"}, holds: "Wrote the first parser", lacks: "Northwind"},
		{name: "a backspace seeks from where the search began", before: nil, text: "kept the b", keys: []string{"backspace"}, holds: "Kept the queue", lacks: "Kept the build"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, fixtureModel(test, commonWidth, shortHeight), append(append(toExperience(), testCase.before...), "/")...)
			screen := screenOf(test, pressed(test, typed(test, model, testCase.text), testCase.keys...))
			if !strings.Contains(screen, testCase.holds) || strings.Contains(screen, testCase.lacks) {
				test.Errorf("after typing %q and %q the screen =\n%s\nwant it to hold %q and not %q", testCase.text, testCase.keys,
					screen, testCase.holds, testCase.lacks)
			}
		})
	}
}

// A search typed and left unconfirmed leaves the search before it as it was: n goes on through its matches from the
// one shown. Esc and Ctrl+C leave it, as do a backspace on nothing and Enter on nothing.
func TestASearchLeftKeepsTheOneBefore(test *testing.T) {
	cases := []struct {
		name string
		text string
		keys []string
	}{
		{name: "Esc", text: "parser", keys: []string{"esc"}},
		{name: "Ctrl+C", text: "parser", keys: []string{"ctrl+c"}},
		{name: "a backspace on nothing", text: "p", keys: []string{"backspace", "backspace"}},
		{name: "Enter on nothing", text: "p", keys: []string{"backspace", "enter"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, fixtureModel(test, commonWidth, shortHeight), append(toExperience(), "/")...)
			model = pressed(test, typed(test, pressed(test, typed(test, model, "the"), "enter", "/"), testCase.text), testCase.keys...)
			if screen := screenOf(test, pressed(test, model, "n")); !strings.Contains(screen, "/the [2/7]") {
				test.Errorf("after typing %q, %q and n the screen =\n%s\nwant the second match of the search before", testCase.text,
					testCase.keys, screen)
			}
		})
	}
}

// A resize while the reader types a search paints every tab again, each with the search it marks: the tab typed on
// marks what is typed, the rest the search before. Left unsought, the search before goes on in another tab, where
// "the" stands once.
func TestAResizeWhileTypingKeepsTheSearchBefore(test *testing.T) {
	model := pressed(test, fixtureModel(test, commonWidth, shortHeight), append(toExperience(), "/")...)
	model = typed(test, pressed(test, typed(test, model, "the"), "enter", "/"), "parser")
	resized, _ := model.Update(tea.WindowSizeMsg{Width: commonWidth, Height: shortHeight})
	if screen := screenOf(test, pressed(test, as[Model](test, resized), "esc", "l", "n")); !strings.Contains(screen, "/the [1/1]") {
		test.Errorf("after a resize while typing, Esc, the next tab and n the screen =\n%s\nwant the search before", screen)
	}
}

// Matches never overlap, as Neovim's do not: the next is sought after the end of the one before, so "aaa" holds
// one match of "aa", and "aa" a second.
func TestMatchesNeverOverlap(test *testing.T) {
	composed := document.Document{
		Head:   fixtures.HeadOf(document.Page{Kind: document.PageResume, Slug: "", Tab: ""}, nil),
		Blocks: []document.Block{document.Paragraph{Spans: []document.Span{document.Text{Text: "aaa aa"}}}},
	}
	model := pressed(test, handModel(test, commonWidth, commonHeight, composed), "/")
	if screen := screenOf(test, pressed(test, typed(test, model, "aa"), "enter")); !strings.Contains(screen, "/aa [1/2]") {
		test.Errorf("after searching %q in %q the screen =\n%s\nwant two matches", "aa", "aaa aa", screen)
	}
}

// A resize while the reader types a search keeps the page where it stands: a letter typed after it, and Enter, go
// from there, never from a line the new layout lacks. On a wide terminal the last page of four rows of a project's
// page, a tab of no link, holds the author's mail, an e and an "ex" in it.
func TestTypingAfterAResizeKeepsThePage(test *testing.T) {
	// a screen whose page shows four rows
	const fourPageRows = 6
	cases := []struct {
		name string
		text string
		keys []string
	}{
		{name: "Enter", text: "", keys: []string{"enter"}},
		{name: "a letter", text: "x", keys: nil},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := typed(test, pressed(test, toProjectPage(test, narrowWidth, fourPageRows), "G", "/"), "e")
			resized, _ := model.Update(tea.WindowSizeMsg{Width: commonWidth, Height: fourPageRows})
			screen := screenOf(test, pressed(test, typed(test, as[Model](test, resized), testCase.text), testCase.keys...))
			if below := atTheFoot(screen); !strings.Contains(below, "Bot") {
				test.Errorf("after a resize while typing, %q and %q the footer = %q, want the page still at its end",
					testCase.text, testCase.keys, below)
			}
		})
	}
}

// The rows at a screen's foot: the command line's, where it shows, and the footer under it
const footRows = 2

// What parts the command line's left, the mark and what is typed or what a key said, from the keys it names at its
// right: a gap wider than any typed in a test
const commandLineGap = "   "

// atTheFoot is the last rows of a screen: the command line's row, where it shows, and the footer.
func atTheFoot(screen string) string {
	rows := strings.Split(screen, lineEnd)
	return strings.Join(rows[max(len(rows)-footRows, 0):], lineEnd)
}

// aboveTheCommandLine is a screen but for its foot: the command line's row and the footer.
func aboveTheCommandLine(screen string) string {
	rows := strings.Split(screen, lineEnd)
	return strings.Join(rows[:max(len(rows)-footRows, 0)], lineEnd)
}

// aboveTheFooter is a screen but for its footer.
func aboveTheFooter(screen string) string {
	rows := strings.Split(screen, lineEnd)
	return strings.Join(rows[:len(rows)-1], lineEnd)
}

// footerOf is the footer of a screen, its last row, without the blanks around it.
func footerOf(screen string) string {
	rows := strings.Split(screen, lineEnd)
	return strings.TrimSpace(rows[len(rows)-1])
}

// commandLineOf is what the command line of a screen holds at its left, the mark and what is typed or what a key
// said, without the keys it names at its right.
func commandLineOf(screen string) string {
	rows := strings.Split(screen, lineEnd)
	left, _, _ := strings.Cut(strings.TrimSpace(rows[max(len(rows)-footRows, 0)]), commandLineGap)
	return left
}

// A control character sent as typing never reaches the reader's terminal: the command line, a search or a place typed
// on it, shows letters alone.
func TestAControlCharacterTypedNeverReachesTheScreen(test *testing.T) {
	for _, opening := range []string{"/", ":"} {
		test.Run(opening, func(test *testing.T) {
			model := pressed(test, fixtureModel(test, commonWidth, shortHeight), opening)
			next, _ := model.Update(tea.KeyPressMsg{Code: 'x', Text: "\x1b[2J"})
			if view := as[Model](test, next).View().Content; strings.Contains(view, "[2J") {
				test.Errorf("after %q the screen holds the control sequence typed: %q", opening, view)
			}
		})
	}
}
