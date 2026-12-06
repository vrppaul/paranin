package tui

import (
	"iter"
	"slices"
	"strings"

	"github.com/vrppaul/paranin/internal/compose"
)

// completion is a place or a page Tab goes round on the command line: what it writes there where it chooses it, the
// name and the kind the menu over the command line names it by, and where a place goes.
type completion struct {
	written string
	name    string
	kind    string
	// leads is where Enter goes where Tab chose the completion, so a place among those a name names goes where it was
	// chosen
	leads placeLead
}

// completionState is what Tab goes round on the command line: what the reader typed, the completions for it, what of
// each one's name is typed and the widest name and kind among them, all worked out each time they edit the line; the
// place of the one Tab or Shift+Tab has chosen, and of the first the menu over the command line shows, which stays
// while the one chosen is in sight, as Neovim's popup menu stays.
type completionState struct {
	typed   string
	listed  []completion
	matched string
	widest  menuWidths
	chosen  int
	first   int
}

// The place of the item chosen where none is, the line holding what the reader typed; the places what was typed
// takes in the round Tab goes, its first, the items after it; and a step on and a step back, which Tab and Shift+Tab
// take through that round, and j and k through a tab's lines or the blog's links
const (
	noneChosen   = -1
	typedPlaces  = 1
	forwardStep  = 1
	backwardStep = -1
)

// offers are what the command line goes round and runs from where the reader stands, handed to it with each key: what
// the screen offers from the tab chosen, the pages :e opens and the commands the line runs.
type offers struct {
	tabOffers
	pages    []compose.OpenedPage
	commands []command
}

// tabOffers are what the screen offers the command line from the tab chosen: the places it goes to, in the order Tab
// goes round them; that tab's place, which Tab never offers, the reader being there; and how many items the menu over
// the command line shows at once.
type tabOffers struct {
	places    iter.Seq[place]
	chosenTab int
	menuRows  int
}

// completionsOf is what Tab goes round for what the reader typed, none of it chosen: before a space, the places whose
// names start with it; after a command and a space, the pages whose names start with what follows, where the command
// takes an argument, which only a page is.
func completionsOf(typed string, offered offers) completionState {
	name, argument, argued := commandParts(typed)
	listed, matched := offered.placesFor(name), name
	if argued {
		listed, matched = offered.pagesFor(name, argument), argument
	}
	return completionState{typed: typed, listed: listed, matched: matched, widest: menuWidthsOf(listed), chosen: noneChosen, first: 0}
}

// commandParts are what the command line holds, read as Neovim reads its own: a command's name, then, after a
// space, its argument, spaces before either left out; and whether a space came after the name.
func commandParts(typed string) (name, argument string, argued bool) {
	name, argument, argued = strings.Cut(strings.TrimLeft(typed, space), space)
	return name, strings.TrimLeft(argument, space), argued
}

// placesFor are the places Tab goes round for what is typed, as completions: before anything is typed, those offered
// idle; after, every place whose name starts with what is typed; never the tab chosen, where the reader already is.
func (offered offers) placesFor(typed string) []completion {
	listed := []completion{}
	for known := range offered.places {
		if known.tab == offered.chosenTab || !strings.HasPrefix(known.name, typed) || typed == "" && !known.offeredIdle {
			continue
		}
		listed = append(listed, completion{written: known.name, name: known.name, kind: known.kind, leads: known.leads})
	}
	return listed
}

// pagesFor are the pages :e opens that Tab goes round after a command named and a space, by name, where the command
// takes an argument: those Tab offers whose names start with what is typed, each written after the command's name.
func (offered offers) pagesFor(name, typed string) []completion {
	listed := []completion{}
	if known, found := commandNamed(offered.commands, name); !found || !known.takesArgument {
		return listed
	}
	for _, page := range offered.pages {
		if page.Offered && strings.HasPrefix(page.Place.Name, typed) {
			lead := pageLead{name: page.Place.Name, page: page.Place.Page}
			listed = append(listed, completion{written: name + space + page.Place.Name, name: page.Place.Name, kind: string(page.Place.Kind), leads: lead})
		}
	}
	return listed
}

// commandNamed is the command of a name among commands, and whether there is one.
func commandNamed(commands []command, name string) (command, bool) {
	for _, known := range commands {
		if slices.Contains(known.names, name) {
			return known, true
		}
	}
	return command{kind: CommandUnknown, names: nil, takesArgument: false, act: nil}, false
}

// chosenOn is the completion Tab chose, where the line is still what Tab wrote for it, so among places a name two
// share Enter goes to the one chosen; nil where nothing chosen stands on the line.
func (state completionState) chosenOn(line string) *completion {
	if state.chosen == noneChosen || state.listed[state.chosen].written != line {
		return nil
	}
	return &state.listed[state.chosen]
}

// hints are what the command line names at its right while the reader types a place or a command: Tab where there
// are places to go round, then what Enter and Esc do.
func (state completionState) hints() []piece {
	hints := []hint{{key: enterMark, does: goHint}, {key: escapeKey, does: cancelHint}}
	if len(state.listed) > 0 {
		hints = append([]hint{{key: tabKey, does: nextHint}}, hints...)
	}
	return hintPieces(hints)
}
