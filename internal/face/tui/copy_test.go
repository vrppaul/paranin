package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/vrppaul/paranin/internal/document"
)

// A terminal far wider than the widest page: a long value still wraps on the page, and the command line shows what it
// says whole
const wideWidth = 160

// y copies the value of the fact on the line the search found, whole, to the reader's clipboard over OSC 52; a link in
// a fact's value gives the value, as its line shows it, any other link found its address, and a value wrapped over
// lines is copied whole from any of them; the status gives its words, without the mark before them. On a project's
// page a command in its box is copied without the box's edges and the prompt's mark, and the repository's owner and
// name give its address; a line of a post's code gives the block whole, without its frame.
func TestYankCopiesTheValueOnTheLineFound(test *testing.T) {
	resume := fixtureModel(test, wideWidth, commonHeight)
	project := commanded(test, fixtureModel(test, wideWidth, commonHeight), "e tidy-tool")
	post := openedModel(test, "blog/1", wideWidth, commonHeight)
	status := document.Fact{Label: "status", Value: []document.Span{document.StatusMark{Open: false}, document.Text{Text: "not looking"}}}
	statusBrief := handResume(test, "home", wideWidth, commonHeight, document.Section{
		Title: textOf("About"), Name: "", Blocks: []document.Block{document.Facts{Kind: document.FactsDetails, List: []document.Fact{status}}},
	})
	cases := []struct {
		name  string
		model Model
		query string
		value string
	}{
		{name: "the mail, a fact's value", model: resume, query: "mira@", value: "mira@example.test"},
		{name: "a profile's link, which gives its address", model: resume, query: "GitHub", value: "https://github.test/mira"},
		{name: "the ssh command in its box", model: resume, query: "ssh ex", value: "ssh example.test"},
		{name: "the status, its words without its mark", model: statusBrief, query: "not look", value: "not looking"},
		{
			name: "a value from its second line", model: resume, query: "next",
			value: "Small tools for people who live in the terminal, written to last and to be read by whoever comes next",
		},
		{name: "a command in its box", model: project, query: "go install", value: "go install example.test/tidy@latest"},
		{name: "a repository's owner and name", model: project, query: "mira /", value: "https://github.test/mira/tidy"},
		{
			name: "a post's code in its frame", model: post, query: "fmt.Println",
			value: "// slowly reads a page twice, aloud\nfunc slowly(page string) int {\n\tfmt.Println(\"slowly\", page)\n\treturn len(page) * 2\n}",
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, testCase.model, "/")
			model = pressed(test, typed(test, model, testCase.query), "enter")
			_, command := model.Update(keyPress(test, "y"))
			if command == nil {
				test.Fatalf("after /%s and y no command came, want the value copied", testCase.query)
			}
			if got, want := command(), tea.SetClipboard(testCase.value)(); got != want {
				test.Errorf("after /%s and y the command gave %v, want %v", testCase.query, got, want)
			}
		})
	}
}

// y copies nothing where no line holding a value is found and shown: with no search, on a found line of no value, once
// the reader scrolled the page from where the search left it, or once Esc has taken the search away.
func TestYankWithNoValueFoundCopiesNothing(test *testing.T) {
	cases := []struct {
		name  string
		query string
		keys  []string
	}{
		{name: "no search", query: "", keys: nil},
		{name: "a found line of no value", query: "Writes software", keys: nil},
		{name: "a page scrolled from the line found", query: "mira@", keys: []string{"j"}},
		{name: "the search taken away", query: "mira@", keys: []string{"esc"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := typed(test, pressed(test, fixtureModel(test, commonWidth, shortHeight), "/"), testCase.query)
			model = pressed(test, pressed(test, model, "enter"), testCase.keys...)
			if _, command := model.Update(keyPress(test, "y")); command != nil {
				test.Errorf("after /%s, %q and y a command came, want nothing copied", testCase.query, testCase.keys)
			}
		})
	}
}
