package tui

import (
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/look"
)

// Witness is told what a reader does in a session as it happens, never what they typed: a host hands one in, to make
// of it what it will. It must not make the session wait.
type Witness interface {
	Saw(happening Happening)
}

// Happening is a thing a reader did in a session.
//
//sumtype:decl
type Happening interface {
	happening()
}

// PageShown is a page or a tab shown, as the session opens on it, a key or a link goes to it, or the command line.
type PageShown struct {
	Page document.Page
}

// CommandRan is the command line run, by what it ran, never what was typed.
type CommandRan struct {
	Command CommandKind
}

// CommandKind is what a line of the command line ran: a command, a place gone to, or nothing it knows.
type CommandKind int

const (
	CommandQuit CommandKind = iota
	CommandQuitAll
	CommandEdit
	CommandHelp
	CommandHire
	CommandPlace
	CommandUnknown
)

// SearchRan is a search confirmed, by how many matches it found on the page's tabs, never what it searched for.
type SearchRan struct {
	Found int
}

// FormStepped is a step of the form: opened, a question asked by its field, sent on its way, or closed.
type FormStepped struct {
	Step  FormStep
	Field letter.Field
}

// FormStep is a step of the form.
type FormStep int

const (
	FormOpened FormStep = iota
	FormAsked
	FormSending
	FormClosed
)

// Copied is y pressed, whether it found a value to copy, never the value.
type Copied struct {
	Found bool
}

// ThemeSet is the theme the terminal said it shows.
type ThemeSet struct {
	Theme look.Theme
}

// LetterSent is a letter the form sent that the inbox took.
type LetterSent struct{}

func (PageShown) happening()   {}
func (CommandRan) happening()  {}
func (SearchRan) happening()   {}
func (FormStepped) happening() {}
func (Copied) happening()      {}
func (ThemeSet) happening()    {}
func (LetterSent) happening()  {}

// shownPage is the page a tab shows, as an address names it: the view of the tab it shows, the page itself on its
// first tab, else the page's tab.
func (shown tab) shownPage() document.Page {
	switch {
	case shown.view.Kind != document.PageNone:
		return shown.view
	case shown.place == 0:
		return shown.page
	default:
		return shown.page.InTab(shown.slug)
	}
}

// witnessedPage is the model after a change, the witness told where the change shows another page than the model
// before it did.
func (model Model) witnessedPage(before Model) Model {
	if shown := model.screen.chosenTab().shownPage(); shown != before.screen.chosenTab().shownPage() {
		model.witness.Saw(PageShown{Page: shown})
	}
	return model
}

// foundOn is how many matches a search marks on the tabs of the screen.
func (screen screen) foundOn() int {
	found := 0
	for _, drawn := range screen.drawn.tabs {
		found += len(drawn.matches)
	}
	return found
}
