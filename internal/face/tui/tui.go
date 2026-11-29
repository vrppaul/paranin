// Package tui draws the site's documents for a reader who comes over SSH, as a Bubble Tea program that reads as
// Neovim inside tmux (docs/ARCHITECTURE.md, ADR-0003): each tab of a page a screen of its own, one line of tmux at
// the foot naming the tabs as windows, and over it Neovim's command line while the reader types after a colon or a
// slash, or a key said something. A tab is laid out once for a size and painted once for a theme, so a key press only
// chooses which painted lines show (.claude/rules/tui.md).
package tui

import (
	"slices"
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

// Drawing is what a session draws, as its host hands it: the documents it holds, in every language; the site's words of
// the frame round them in each language, by the translation its pages are in (compose.Site's Frames); and the site
// that writes their addresses.
type Drawing struct {
	Documents []document.Document
	Frames    map[string]compose.Frame
	Site      routes.Site
}

// holdings are what a drawing gives a session, worked out once as it opens and never written after, so the model
// shares them by pointer however often it is copied.
type holdings struct {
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
	// today is the day the session opened, which a role still held runs to on the career's line
	today time.Time
	// actions are what each key does in normal mode, and commands what the command line runs
	actions  map[string]action
	commands []command
}

// holdingsOf are what a drawing gives a session opened on a day.
func holdingsOf(drawing Drawing, today time.Time) *holdings {
	buffers, own := buffersOf(drawing.Documents), drawing.Frames[document.Untranslated]
	return &holdings{
		buffers:    buffers,
		viewTabs:   viewTabsOf(drawing.Documents, buffers),
		pagePlaces: pagePlacesOf(drawing.Documents),
		sitePlaces: sitePlaces(own.Projects),
		opened:     openedPages(own.Pages),
		frames:     drawing.Frames,
		site:       drawing.Site,
		today:      today,
		actions:    normalActions(),
		commands:   commands(),
	}
}

// Model is one reader's session: what its drawing holds, what the reader reads, the screen it is drawn on, what the
// keys do, and what the command line says after the last key.
type Model struct {
	held    *holdings
	reading reading
	screen
	mode mode
	said commandMessage
}

// New is a session that draws what a host hands it, the résumé among its documents, opened on the page the name it is
// reached by names, an SSH session's user's (D26): a page of the blog in any language; that language's list, saying it
// finds no page, where the name is under its blog's but names none; the résumé where it names nothing of a blog. In a
// terminal of a size, a dark one of full colour until it says what it is, on a day, which a role still held runs to on
// the career's line. A size of nothing is taken for a common terminal's.
func New(drawing Drawing, reachedBy string, width, height int, today time.Time) Model {
	if width <= 0 || height <= 0 {
		width, height = assumedWidth, assumedHeight
	}
	held := holdingsOf(drawing, today)
	model := Model{
		held:    held,
		reading: readingOf(held.buffers),
		screen:  openingScreen(width, height),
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
			model.terminal.width, model.terminal.height = typed.Width, typed.Height
			return model.relaid(), nil
		}
	case tea.BackgroundColorMsg:
		model.terminal.theme = themeOf(typed.IsDark())
		model.screen = model.repainted(model.screenInputs())
		return model, nil
	case tea.ColorProfileMsg:
		model.terminal.profile = typed.Profile
		model.screen = model.repainted(model.screenInputs())
		return model, nil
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
	rows, command := model.rows(), model.commandRow()
	if row, shown := model.frame.commandRow(); shown && command.row != "" {
		rows[row] = command.row
	}
	switch typing := model.mode.(type) {
	case commandMode:
		rows = typing.completion.withMenu(rows, command, model.frame, model.paint)
	case keysMode:
		rows = model.withKeys(rows)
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
		site: model.held.site, frames: model.held.frames, today: model.held.today, unfolded: model.reading.unfolded,
		widest: widestPageOf(model.reading.inBlog), sessions: model.sessionFrame().Sessions, typing: model.incsearch(),
	}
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
	switch typing := model.mode.(type) {
	case searchMode:
		typing.begunAt = model.scrollWithin(model.chosen, typing.begunAt)
		model.mode = typing
	case commandMode:
		completion := typing.completion
		typing.completion.first = firstInSight(completion.first, completion.chosen, model.frame.rows, len(completion.listed))
		model.mode = typing
	case keysMode:
		if !model.shows(model.drawn.tabs[model.chosen].keyWindow) {
			model.mode = normalMode{topPending: false}
		}
	case normalMode:
	}
	return model
}

// toggled is the model with a role's description on the chosen tab opened where it stood folded and folded where it
// stood open, the keys on that fold, held as a link a key stood on.
func (model Model) toggled(role roleKey) Model {
	page := model.tabs[model.chosen].page
	stoodOn := chosenLinkOf(model.laid[model.chosen].links, model.linkStoodOn(model.chosen))
	model.reading = model.reading.withUnfolded(page, model.reading.unfolded[page].toggled(role))
	model.screen = model.withChosenRelaid(stoodOn, model.screenInputs())
	return model
}

// choose shows a tab by its place, round from the last to the first and back.
func (model Model) choose(place int) Model {
	model.chosen = wrapped(place, len(model.tabs))
	return model
}

// wrapped is a place among a count of them, round from the last to the first and back.
func wrapped(place, count int) int {
	return (place%count + count) % count
}

// scrolledTo is the chosen tab scrolled to a line; on a tab with links, where the link the keys stand on goes out of
// sight, they stand on the link in sight nearest the line, the later of a row going down and the earlier going up.
func (model Model) scrolledTo(line int) Model {
	column := 0
	if line > model.positions[model.chosen].scroll {
		column = model.frame.inner
	}
	return model.scrolledToward(line, spot{line: line, column: column})
}

// scrolledToward is the chosen tab scrolled to a line; on a tab with links, where the link the keys stand on goes out
// of sight, they stand on the link in sight nearest a spot the move went to.
func (model Model) scrolledToward(line int, near spot) Model {
	model.positions = slices.Clone(model.positions)
	model.positions[model.chosen].scroll = line
	model.screen = model.clamped()
	return model.withChosenLinkNear(near)
}
