// Package tui draws the site's documents for a reader who comes over SSH, as a Bubble Tea program that reads as
// Neovim inside tmux (docs/ARCHITECTURE.md, ADR-0003): each tab of a page a screen of its own, one line of tmux at
// the foot naming the tabs as windows, and over it Neovim's command line while the reader types after a colon or a
// slash, or a key said something. A tab is laid out once for a size and painted once for a theme, so a key press only
// chooses which painted lines show (.claude/rules/tui.md).
package tui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
	"github.com/vrppaul/paranin/internal/routes"
)

// The size a terminal is taken to be until it says its own
const (
	assumedWidth  = 80
	assumedHeight = 24
)

// Drawing is what a host draws of a release, which HoldingsOf works out once for every session of it: the documents,
// in every language; the site's words of the frame round them in each language, by the translation its pages are in
// (compose.Site's Frames); and the site that writes their addresses.
type Drawing struct {
	Documents []document.Document
	Frames    map[string]compose.Frame
	Site      routes.Site
}

// Holdings are what a drawing gives every session of a release, worked out once as the release is drawn and never
// written after, so its sessions share them, and each model holds them by pointer however often it is copied.
type Holdings struct {
	// buffers are the tabs of each page the session holds, in every language
	buffers map[document.Page][]tab
	// viewTabs are each view of a page's tab as it stands in the tab's window, by the view's page
	viewTabs map[document.Page]tab
	// pagePlaces are each page's own places (document.PlacesOf), and sitePlaces those every page's command line goes
	// to after them, the projects' pages and the window of keys
	pagePlaces map[document.Page][]document.Place
	sitePlaces []place
	// opened are the pages :e opens in every language by every name it reads, as compose names them, an SSH user name
	// among them
	opened map[string]document.Page
	// frames are the site's words of the frame in each language, by the language a page is translated into
	// (document.Page.Translation), and site writes the addresses links lead to
	frames map[string]compose.Frame
	site   routes.Site
	// actions are what each key does in normal mode, and commands what the command line runs
	actions  map[string]action
	commands []command
}

// HoldingsOf are what a drawing gives every session of its release.
func HoldingsOf(drawing Drawing) *Holdings {
	buffers, own := buffersOf(drawing.Documents), drawing.Frames[document.Untranslated]
	return &Holdings{
		buffers:    buffers,
		viewTabs:   viewTabsOf(drawing.Documents, buffers),
		pagePlaces: pagePlacesOf(drawing.Documents),
		sitePlaces: sitePlaces(own.Projects),
		opened:     openedPages(own.Pages),
		frames:     drawing.Frames,
		site:       drawing.Site,
		actions:    normalActions(),
		commands:   commands(),
	}
}

// Model is one reader's session: what its drawing holds, what the reader reads, the screen it is drawn on, what the
// keys do, and what the command line says after the last key.
type Model struct {
	held    *Holdings
	reading reading
	screen  screen
	mode    mode
	said    commandMessage
}

// New is a session on what a host's release holds, the résumé among its documents, opened on the page the name it is
// reached by names, an SSH session's user's (D26): a page of the blog in any language; that language's list, saying it
// finds no page, where the name is under its blog's but names none; the résumé where it names nothing of a blog. In a
// terminal of a size, a dark one of full colour until it says what it is, on a day, which a role still held runs to on
// the career's line. A size of nothing is taken for a common terminal's.
func New(held *Holdings, reachedBy string, width, height int, today time.Time) Model {
	if width <= 0 || height <= 0 {
		width, height = assumedWidth, assumedHeight
	}
	model := Model{
		held:    held,
		reading: openingReading(),
		screen:  openingScreen(width, height, today),
		mode:    normalMode{topPending: false},
		said:    commandMessage{text: "", failed: false},
	}
	return model.reached(reachedBy)
}

// Init asks the terminal for its background, so the theme follows it.
func (model Model) Init() tea.Cmd {
	return tea.RequestBackgroundColor
}

// Update takes what the terminal says: its size, its background, its colours, a key, a click or a step of the wheel.
func (model Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch typed := message.(type) {
	case tea.WindowSizeMsg:
		if typed.Width > 0 && typed.Height > 0 {
			model.screen.terminal.width, model.screen.terminal.height = typed.Width, typed.Height
			return model.relaid(), nil
		}
	case tea.BackgroundColorMsg:
		model.screen.terminal.theme = themeOf(typed.IsDark())
		return model.withScreen(model.screen.repainted(model.screenInputs())), nil
	case tea.ColorProfileMsg:
		model.screen.terminal.profile = typed.Profile
		return model.withScreen(model.screen.repainted(model.screenInputs())), nil
	case tea.KeyPressMsg:
		return model.pressed(typed)
	case tea.MouseClickMsg:
		return model.clicked(tea.Mouse(typed))
	case tea.MouseWheelMsg:
		return model.wheeled(tea.Mouse(typed))
	}
	return model, nil
}

// View is the screen as the reader sees it, over the whole terminal: the page and the footer, the command line over
// the footer where it shows, and over the page its menu, or the window of keys where it is open; and the cursor, where
// the reader types.
func (model Model) View() tea.View {
	shown := model.screen
	rows, command := shown.rows(), model.commandRow()
	if row, onScreen := shown.frame.commandRow(); onScreen && command.row != "" {
		rows[row] = command.row
	}
	switch typing := model.mode.(type) {
	case commandMode:
		rows = typing.completion.withMenu(rows, command, shown.frame, shown.paint)
	case keysMode:
		rows = shown.withKeys(rows)
	case normalMode, searchMode:
	}
	view := tea.NewView(strings.Join(rows, lineEnd))
	view.AltScreen = true
	view.Cursor = command.cursor
	// clicks and the wheel; all motion would report each move of the pointer, which nothing here draws
	view.MouseMode = tea.MouseModeCellMotion
	return view
}

func themeOf(dark bool) look.Theme {
	if dark {
		return look.ThemeDark
	}
	return look.ThemeLight
}

// screenInputs are what the screen lays out and paints by as the session stands now.
func (model Model) screenInputs() screenInputs {
	return screenInputs{
		site: model.held.site, frames: model.held.frames, unfolded: model.reading.unfolded,
		widest: widestPageOf(model.reading.inBlog), sessions: model.sessionFrame().Sessions, typing: model.incsearch(),
	}
}

// withScreen is the model drawn on a screen, as a part of it changed it.
func (model Model) withScreen(changed screen) Model {
	model.screen = changed
	return model
}

// relaid is the model with every tab laid out again for the terminal's size, then painted, and the mode held to it.
func (model Model) relaid() Model {
	model.screen = model.screen.relaid(model.screenInputs())
	return model.modeSettled()
}

// modeSettled is the model with its mode held to the screen as it is laid out now: the line a search began at held
// within the chosen tab, as every scroll is; the menu over the command line keeping the item chosen in sight, full in
// the rows the page has; and an open window of keys closed where the screen cannot show the chosen tab's whole, so no
// mode stays open unseen.
func (model Model) modeSettled() Model {
	shown := model.screen
	switch typing := model.mode.(type) {
	case searchMode:
		typing.begunAt = shown.scrollWithin(shown.chosen, typing.begunAt)
		model.mode = typing
	case commandMode:
		completion := typing.completion
		typing.completion.first = firstInSight(completion.first, completion.chosen, shown.frame.rows, len(completion.listed))
		model.mode = typing
	case keysMode:
		if !shown.showsKeys() {
			model.mode = normalMode{topPending: false}
		}
	case normalMode:
	}
	return model
}

// toggled is the model with a role's description on the chosen tab opened where it stood folded and folded where it
// stood open.
func (model Model) toggled(role roleKey) Model {
	page := model.screen.chosenTab().page
	model.reading = model.reading.withUnfolded(page, model.reading.unfolded[page].toggled(role))
	return model.withScreen(model.screen.withChosenRelaid(model.screenInputs()))
}

// wrapped is a place among a count of them, round from the last to the first and back.
func wrapped(place, count int) int {
	return (place%count + count) % count
}
