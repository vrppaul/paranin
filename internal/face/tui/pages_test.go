package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/vrppaul/paranin/internal/fixtures"
)

// What the fixture's résumé says under the name, and what the page of its project tidy-tool says under its own
const (
	resumeHeadline = "Builds small tools that last."
	projectTagline = "Tidies files."
)

// :e or :edit and a project's slug, spaces between or not, opens the project's own page in place of the résumé.
func TestEditOpensAProjectsPage(test *testing.T) {
	for _, text := range []string{"e tidy-tool", "edit tidy-tool", "e   tidy-tool "} {
		test.Run(text, func(test *testing.T) {
			screen := screenOf(test, commanded(test, fixtureModel(test, commonWidth, commonHeight), text))
			if !strings.Contains(screen, projectTagline) || strings.Contains(screen, resumeHeadline) {
				test.Errorf("after :%s the screen =\n%s\nwant the project's page, not the résumé", text, screen)
			}
		})
	}
}

// A project's head names where its code lives as the page does: the owner and the name its repository's address
// gives, a link to the repository; where the address has no path to read them from, the address as written.
func TestAProjectsPageNamesTheOwnerAndNameOfItsRepository(test *testing.T) {
	const address = "https://github.test/mira/tidy"
	cases := []struct {
		name    string
		address string
		want    []string
	}{
		{name: "an address with a path", address: address, want: []string{"mira", "tidy"}},
		{name: "an address of a host alone", address: "https://tidy.test", want: []string{"https://tidy.test"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := commanded(test, projectModel(test, testCase.address), "e tidy-tool")
			view := model.View().Content
			page := aboveTheFooter(screenOf(test, model))
			if slices.ContainsFunc(testCase.want, func(words string) bool { return !strings.Contains(page, words) }) || !strings.Contains(view, ansi.SetHyperlink(testCase.address)) {
				test.Errorf("the project's page =\n%s\nwant %q on it, a link to %q", page, testCase.want, testCase.address)
			}
		})
	}
}

// The footer's first windows of the two projects' pages, which it names by the projects' names
const (
	tidyToolOpened = "1:tidy-tool*"
	tameToolOpened = "1:tame-tool*"
)

// On the projects tab j and k go from featured tile to featured tile in the profile's order, staying on the first and
// the last and never standing on an auxiliary tile, which leads out of the TUI; the tab opens on the first. Enter
// opens the project the keys stand on, as :e does. So on the least terminal, its featured tiles two in a row, and a
// roomy one.
func TestTheProjectsTabsKeysGoFromFeaturedTileToTile(test *testing.T) {
	terminals := []struct {
		name   string
		width  int
		height int
	}{
		{name: "the least", width: leastWidth, height: leastHeight},
		{name: "a roomy one", width: roomyWidth, height: roomyHeight},
	}
	cases := []struct {
		name   string
		keys   []string
		footer string
	}{
		{name: "Enter on the first, where the tab opens", keys: []string{"enter"}, footer: tidyToolOpened},
		{name: "j to the second", keys: []string{"j", "enter"}, footer: tameToolOpened},
		{name: "j past the last stays on it", keys: []string{"j", "j", "enter"}, footer: tameToolOpened},
		{name: "k past the first stays on it", keys: []string{"k", "enter"}, footer: tidyToolOpened},
		{name: "j and k back", keys: []string{"j", "k", "enter"}, footer: tidyToolOpened},
	}
	for _, terminal := range terminals {
		for _, testCase := range cases {
			test.Run(terminal.name+"/"+testCase.name, func(test *testing.T) {
				projects := pressed(test, sessionModel(fixtures.WithTwoProjectPages(test), terminal.width, terminal.height), "3")
				if footer := footerOf(screenOf(test, pressed(test, projects, testCase.keys...))); !strings.Contains(footer, testCase.footer) {
					test.Errorf("on the projects tab after %q the footer = %q, want %q", testCase.keys, footer, testCase.footer)
				}
			})
		}
	}
}

// projectModel is a session on the fixture content, the code of each of its projects living at an address, on a screen
// tall enough for a project's whole page, so no scrollbar stands beside its rows.
func projectModel(test *testing.T, address string) Model {
	snapshot := *fixtures.LoadedContent(test)
	snapshot.Profile.Projects.List = slices.Clone(snapshot.Profile.Projects.List)
	for index := range snapshot.Profile.Projects.List {
		snapshot.Profile.Projects.List[index].Repo = address
	}
	return sessionModel(&snapshot, commonWidth, tallHeight)
}

// A page whose head gives its opening no title of its own titles its first tab by the head's title: a project's page
// by the project's name, which the footer names it by.
func TestAFirstTabWithNoTitleOfItsOwnTakesTheHeads(test *testing.T) {
	screen := screenOf(test, commanded(test, fixtureModel(test, commonWidth, commonHeight), "e tidy-tool"))
	if footer := footerOf(screen); !strings.Contains(footer, "1:tidy-tool*") {
		test.Errorf("after :e tidy-tool the footer = %q, want the first tab named %q", footer, "1:tidy-tool*")
	}
}

// What the window of keys says q does follows the page shown: on a project's page q closes it, on the résumé q
// quits.
func TestTheFrameSaysWhatTheQuitKeyDoesOnThePageShown(test *testing.T) {
	cases := []struct {
		name   string
		opened string
		want   string
	}{
		{name: "on the résumé", opened: "", want: "quit"},
		{name: "on a project's page", opened: "e tidy-tool", want: "close"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, commanded(test, fixtureModel(test, commonWidth, commonHeight), testCase.opened), "?")
			if screen := screenOf(test, model); !strings.Contains(screen, testCase.want) {
				test.Errorf("after :%s and ? the screen =\n%s\nwant %q", testCase.opened, screen, testCase.want)
			}
		})
	}
}

// Each page keeps where its reader stood, its tab and how far down it they scrolled: q on a project's page goes back
// to the résumé as it was left, and :e opens the project's page again as it was left.
func TestEachPageKeepsWhereItsReaderStood(test *testing.T) {
	resume := pressed(test, fixtureModel(test, commonWidth, shortHeight), append(toExperience(), "j", "j")...)
	project := pressed(test, commanded(test, resume, "e tidy-tool"), "j")
	if back := pressed(test, project, "q"); screenOf(test, back) != screenOf(test, resume) {
		test.Errorf("after a tab, a scroll, :e tidy-tool and q the screen =\n%s\nwant the résumé as it was left:\n%s",
			screenOf(test, back), screenOf(test, resume))
	}
	again := commanded(test, pressed(test, project, "q"), "e tidy-tool")
	if screenOf(test, again) != screenOf(test, project) {
		test.Errorf("after :e tidy-tool, a scroll, q and :e tidy-tool again the screen =\n%s\nwant the page as it was left:\n%s",
			screenOf(test, again), screenOf(test, project))
	}
}

// On a project's page, q and the commands that close a window go back to
// the résumé, and the session goes on.
func TestClosingAPageGoesBackToTheResume(test *testing.T) {
	cases := []struct {
		name    string
		opening string
		typing  string
		last    string
	}{
		{name: "q", opening: "e tidy-tool", typing: "", last: "q"},
		{name: ":q", opening: "e tidy-tool", typing: ":q", last: "enter"},
		{name: ":quit", opening: "e tidy-tool", typing: ":quit", last: "enter"},
		{name: ":q!", opening: "e tidy-tool", typing: ":q!", last: "enter"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			opened := typed(test, commanded(test, fixtureModel(test, commonWidth, commonHeight), testCase.opening), testCase.typing)
			next, command := opened.Update(keyPress(test, testCase.last))
			if command != nil {
				test.Fatalf("after :%s and %s a command came, want the session going on", testCase.opening, testCase.name)
			}
			if screen := screenOf(test, as[Model](test, next)); !strings.Contains(screen, resumeHeadline) {
				test.Errorf("after :%s and %s the screen =\n%s\nwant the résumé", testCase.opening, testCase.name, screen)
			}
		})
	}
}

// :e finds only a project with a page of its own, and refuses what it does not find with Neovim's error code, the
// résumé still shown.
func TestEditFindsOnlyAProjectsPage(test *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{name: "no such page", text: "e nope", want: "nope"},
		{name: "a project of no page", text: "e other-tool", want: "other-tool"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			screen := screenOf(test, commanded(test, fixtureModel(test, commonWidth, commonHeight), testCase.text))
			if below := atTheFoot(screen); !strings.Contains(below, "E447") || !strings.Contains(below, testCase.want) || !strings.Contains(screen, resumeHeadline) {
				test.Errorf("after :%s the screen =\n%s\nwant the code E447 and %q, and the résumé still shown", testCase.text, screen, testCase.want)
			}
		})
	}
}

// Tab goes round the projects' pages in the profile's order: after :e and a space those whose slugs start with what
// follows, and among the places a start typed with no command names; after a command that takes no argument it leaves
// the line as typed.
func TestTabGoesRoundTheProjectsPagesInTheProfilesOrder(test *testing.T) {
	cases := []struct {
		name string
		text string
		keys []string
		line string
	}{
		{name: "the first page after :e", text: "e ", keys: []string{"tab"}, line: ":e tidy-tool"},
		{name: "the second page after it", text: "e ", keys: []string{"tab", "tab"}, line: ":e tame-tool"},
		{name: "the pages a start names", text: "e ti", keys: []string{"tab"}, line: ":e tidy-tool"},
		{name: "what was typed after the one page a start names", text: "e ti", keys: []string{"tab", "tab"}, line: ":e ti"},
		{name: "spaces around", text: " e  ti", keys: []string{"tab"}, line: ":e tidy-tool"},
		{name: "the second place a start names", text: "t", keys: []string{"tab", "tab"}, line: ":tame-tool"},
		{name: "a project of no page", text: "e other", keys: []string{"tab"}, line: ":e other"},
		{name: "none after :q", text: "q ", keys: []string{"tab"}, line: ":q"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := typed(test, pressed(test, twoPagesModel(test), ":"), testCase.text)
			if line := commandLineOf(screenOf(test, pressed(test, model, testCase.keys...))); line != testCase.line {
				test.Errorf("after :%s and %q the command line = %q, want %q", testCase.text, testCase.keys, line, testCase.line)
			}
		})
	}
}

// twoPagesModel is a session on the fixture's content with a second project of a page (fixtures.WithTwoProjectPages).
func twoPagesModel(test *testing.T) Model {
	return sessionModel(fixtures.WithTwoProjectPages(test), commonWidth, commonHeight)
}

// commanded is a model after a place or a command typed on the command line and run.
func commanded(test *testing.T, model Model, text string) Model {
	return pressed(test, typed(test, pressed(test, model, ":"), text), "enter")
}
