package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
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
// the menu shows as the place of the window of keys: what it is, as the witness is told; the names it goes by; whether
// it takes an argument, which it needs then; and what it does with the argument.
type command struct {
	kind          CommandKind
	names         []string
	takesArgument bool
	act           commandAction
}

// commandAction is what a command does, with the argument typed after it, or nothing where it takes none.
type commandAction func(model Model, argument string) (Model, tea.Cmd)

// commands are the commands the command line runs: Neovim's ways to close a window, as q closes it, and to quit, as
// Ctrl+C does, its way to open a file, here a project's page by its slug, and its :help, here the window of keys; and
// :hire, which opens the form, as the primary button does.
func commands() []command {
	return []command{
		{kind: CommandQuit, names: []string{"q", "quit", "q!"}, takesArgument: false, act: func(model Model, _ string) (Model, tea.Cmd) { return model.closed() }},
		{kind: CommandQuitAll, names: []string{"qa"}, takesArgument: false, act: func(model Model, _ string) (Model, tea.Cmd) { return model.quit() }},
		{kind: CommandEdit, names: []string{editCommand, "edit"}, takesArgument: true, act: Model.edit},
		{kind: CommandHelp, names: []string{keysPlace}, takesArgument: false, act: func(model Model, _ string) (Model, tea.Cmd) { return model.openKeys() }},
		{kind: CommandHire, names: []string{hireCommand}, takesArgument: false, act: func(model Model, _ string) (Model, tea.Cmd) { return model.formOpened(), nil }},
	}
}

// offers are what the command line goes round and runs from the tab chosen, the menu over it as tall as the page.
func (model Model) offers() offers {
	return offers{tabOffers: model.screen.tabOffers(), pages: model.held.pages, commands: model.held.commands}
}

// commandLineOpened is the model with the command line open, empty, as a colon opens it.
func (model Model) commandLineOpened() (Model, tea.Cmd) {
	model.mode = openedCommandLine(model.offers())
	return model, nil
}

// commandLineCompleted is the model with the command line open, as Tab or Shift+Tab opens it in normal mode, the item a
// step on chosen.
func (model Model) commandLineCompleted(step int) Model {
	offered := model.offers()
	model.mode = openedCommandLine(offered).completed(step, offered.menuRows)
	return model
}

// typedInCommand is the model after a key while the reader types a place or a command: Enter goes there or runs it;
// any other key edits the line, or leaves it unrun.
func (model Model) typedInCommand(typing commandMode, key tea.KeyPressMsg) (Model, tea.Cmd) {
	typing, edit := typing.key(key, model.offers())
	switch edit {
	case lineChanged:
		model.mode = typing
	case lineLeft:
		model.mode = backToNormal()
	case lineEntered:
		return model.ranCommand(typing)
	case lineKept:
	}
	return model, nil
}

// ranCommand goes to the place Tab chose, where the line is what it wrote; or runs the command typed, as Neovim does,
// the one named by the first word, with what follows it, so a place named like a command is reached only by Tab; or
// goes to the first place typed; or the command line says it knows no such command. The keys go back to normal mode
// either way, and nothing typed runs nothing. The witness is told what the line ran, never what was typed.
func (model Model) ranCommand(typing commandMode) (Model, tea.Cmd) {
	model.mode = backToNormal()
	typed := strings.TrimSpace(typing.typed)
	if typed == "" {
		return model, nil
	}
	if chosen := typing.completion.chosenOn(typed); chosen != nil {
		model.witness.Saw(CommandRan{Command: CommandPlace})
		return model.atPlace(chosen.leads)
	}
	name, argument, _ := commandParts(typed)
	if known, found := commandNamed(model.held.commands, name); found {
		model.witness.Saw(CommandRan{Command: known.kind})
		return model.ranWith(known, strings.TrimSpace(argument))
	}
	if known := model.screen.placeNamed(typed); known != nil {
		model.witness.Saw(CommandRan{Command: CommandPlace})
		return model.atPlace(known.leads)
	}
	model.witness.Saw(CommandRan{Command: CommandUnknown})
	model.said = commandMessage{text: unknownCommand + typed, failed: true}
	return model, nil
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
