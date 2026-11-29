package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/vrppaul/paranin/internal/document"
)

// What the command line says, as Neovim's says it, of a command it does not know, of a command that needs an
// argument and was given none, and of one that takes none and was given one
const (
	unknownCommand     = "E492: Not an editor command: "
	argumentRequired   = "E471: Argument required"
	trailingCharacters = "E488: Trailing characters: "
)

// What the window of keys says q does on the résumé
const quitHint = "quit"

// The command that opens a project's page, as Neovim's opens a file
const editCommand = "e"

// command is a command the command line runs, as Neovim's does, though Tab goes round none of them but :help, which
// the menu shows as the place of the window of keys: the names it goes by; whether it takes an argument, which it needs
// then; and what it does with the argument.
type command struct {
	names         []string
	takesArgument bool
	act           commandAction
}

// commandAction is what a command does, with the argument typed after it, or nothing where it takes none.
type commandAction func(model Model, argument string) (Model, tea.Cmd)

// commands are the commands the command line runs: Neovim's ways to close a window, as q closes it, and to quit, as
// Ctrl+C does, its way to open a file, here a project's page by its slug, and its :help, here the window of keys.
func commands() []command {
	return []command{
		{names: []string{"q", "quit", "q!"}, takesArgument: false, act: func(model Model, _ string) (Model, tea.Cmd) { return model.closed() }},
		{names: []string{"qa"}, takesArgument: false, act: func(model Model, _ string) (Model, tea.Cmd) { return model.quit() }},
		{names: []string{editCommand, "edit"}, takesArgument: true, act: Model.edit},
		{names: []string{keysPlace}, takesArgument: false, act: func(model Model, _ string) (Model, tea.Cmd) { return model.openKeys() }},
	}
}

// completion is a place or a page Tab goes round on the command line: what it writes there where it chooses it, the
// name and the kind the menu over the command line names it by, and where a place goes.
type completion struct {
	written string
	name    string
	kind    string
	// goes is what Enter does where Tab chose the completion, so a place among those a name names goes where it was
	// chosen; none for a page :e opens, which the command opens by the name written
	goes action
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

// commandLineOpened is the model with the command line open, empty, as a colon opens it; Tab goes round the places
// offered before anything is typed.
func (model Model) commandLineOpened() (Model, tea.Cmd) {
	model.mode = model.openedCommandLine()
	return model, nil
}

// openedCommandLine is the command line as a colon opens it, empty.
func (model Model) openedCommandLine() commandMode {
	return commandMode{typed: "", completion: model.completionsOf("")}
}

// commandLineCompleted is the model with the command line open, as Tab or Shift+Tab opens it in normal mode, the item a
// step on chosen.
func (model Model) commandLineCompleted(step int) Model {
	model.mode = model.completed(model.openedCommandLine(), step)
	return model
}

// completionsOf is what Tab goes round for what the reader typed, none of it chosen: before a space, the places whose
// names start with it; after a command and a space, the pages whose names start with what follows, where the command
// takes an argument, which only a page is.
func (model Model) completionsOf(typed string) completionState {
	name, argument, argued := commandParts(typed)
	listed, matched := model.placesFor(model.chosen, name), name
	if argued {
		listed, matched = model.pageCompletions(name, argument), argument
	}
	return completionState{typed: typed, listed: listed, matched: matched, widest: menuWidthsOf(listed), chosen: noneChosen, first: 0}
}

// typedInCommand is the model after a key while the reader types a place or a command: Enter goes there or runs it,
// Tab and Shift+Tab go round the completions; any other key edits the line, and the completions are worked out anew,
// or leaves it unrun.
func (model Model) typedInCommand(typing commandMode, key tea.KeyPressMsg) (Model, tea.Cmd) {
	switch key.String() {
	case enterKey:
		return model.ranCommand(typing)
	case tabKey:
		model.mode = model.completed(typing, forwardStep)
		return model, nil
	case backwardTabKey:
		model.mode = model.completed(typing, backwardStep)
		return model, nil
	}
	typed, edit := edited(typing.typed, key)
	switch edit {
	case lineChanged:
		model.mode = commandMode{typed: typed, completion: model.completionsOf(typed)}
	case lineLeft:
		model.mode = normalMode{topPending: false}
	case lineKept:
	}
	return model, nil
}

// completed is the command line with the item a step on chosen and written on it, as Neovim's wildmenu goes round:
// what the reader typed is a place in the round, before the first and after the last, so Tab from it chooses the
// first, Shift+Tab the last, and a step past either end writes what they typed again.
func (model Model) completed(typing commandMode, step int) commandMode {
	completion := typing.completion
	listed := completion.listed
	if len(listed) == 0 {
		return typing
	}
	next := wrapped(completion.chosen+typedPlaces+step, len(listed)+typedPlaces) - typedPlaces
	typing.typed, typing.completion.chosen = completion.typed, next
	typing.completion.first = firstInSight(completion.first, next, model.frame.rows, len(listed))
	if next != noneChosen {
		typing.typed = listed[next].written
	}
	return typing
}

// commandParts are what the command line holds, read as Neovim reads its own: a command's name, then, after a
// space, its argument, spaces before either left out; and whether a space came after the name.
func commandParts(typed string) (name, argument string, argued bool) {
	name, argument, argued = strings.Cut(strings.TrimLeft(typed, space), space)
	return name, strings.TrimLeft(argument, space), argued
}

// pageCompletions are the pages :e opens that Tab goes round after a command named and a space, by name, where the
// command takes an argument: those Tab offers whose names start with what is typed, each written after the command's
// name; read off the site's own frame, as New reads the pages :e opens, since every frame holds the one list.
func (model Model) pageCompletions(name, typed string) []completion {
	listed := []completion{}
	if known, found := model.commandNamed(name); !found || !known.takesArgument {
		return listed
	}
	for _, page := range model.held.frames[document.Untranslated].Pages {
		if page.Offered && strings.HasPrefix(page.Place.Name, typed) {
			listed = append(listed, completion{written: name + space + page.Place.Name, name: page.Place.Name, kind: string(page.Place.Kind), goes: nil})
		}
	}
	return listed
}

// commandNamed is the command of a name, and whether there is one.
func (model Model) commandNamed(name string) (command, bool) {
	for _, known := range model.held.commands {
		if slices.Contains(known.names, name) {
			return known, true
		}
	}
	return command{names: nil, takesArgument: false, act: nil}, false
}

// ranCommand goes to the place Tab chose, where the line is what it wrote; or runs the command typed, as Neovim does,
// the one named by the first word, with what follows it, so a place named like a command is reached only by Tab; or
// goes to the first place typed; or the command line says it knows no such command. The keys go back to normal mode
// either way, and nothing typed runs nothing.
func (model Model) ranCommand(typing commandMode) (Model, tea.Cmd) {
	model.mode = normalMode{topPending: false}
	typed := strings.TrimSpace(typing.typed)
	if typed == "" {
		return model, nil
	}
	if goes, chosen := typing.completion.chosenGoing(typed); chosen {
		return goes(model)
	}
	name, argument, _ := commandParts(typed)
	if known, found := model.commandNamed(name); found {
		return model.ranWith(known, strings.TrimSpace(argument))
	}
	if known, found := model.placeNamed(typed); found {
		return known.act(model)
	}
	model.said = commandMessage{text: unknownCommand + typed, failed: true}
	return model, nil
}

// chosenGoing is where the place Tab chose goes, where the line is still what Tab wrote for it, so among places a name
// two share Enter goes to the one chosen; none where nothing is chosen, or a page :e opens is, which the command opens.
func (state completionState) chosenGoing(line string) (action, bool) {
	if state.chosen == noneChosen {
		return nil, false
	}
	chosen := state.listed[state.chosen]
	return chosen.goes, chosen.written == line && chosen.goes != nil
}

// ranWith runs a command with the argument typed after it, where the command takes that: one that takes an argument
// needs it, and one that takes none refuses any, each saying so as Neovim says it.
func (model Model) ranWith(known command, argument string) (Model, tea.Cmd) {
	switch {
	case known.takesArgument && argument == "":
		model.said = commandMessage{text: argumentRequired, failed: true}
	case !known.takesArgument && argument != "":
		model.said = commandMessage{text: trailingCharacters + argument, failed: true}
	default:
		return known.act(model, argument)
	}
	return model, nil
}
