// Package tui draws the site's documents for a reader who comes over SSH, as a Bubble Tea program that reads as
// Neovim inside tmux (docs/ARCHITECTURE.md, ADR-0003): each tab of a page a screen of its own, one line of tmux at
// the foot naming the tabs as windows, and over it Neovim's command line while the reader types after a colon or a
// slash, or a key said something. A tab is laid out once for a size and painted once for a theme, so a key press only
// chooses which painted lines show (.claude/rules/tui.md).
package tui

import (
	"context"
	"net/netip"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/letter"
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
	// pages are the pages :e opens in every language by every name it reads, as compose names them, an SSH user name
	// among them, read off the site's own frame, since every frame holds the one list; opened finds one by its name
	pages  []compose.OpenedPage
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
		sitePlaces: sitePlaces(own),
		pages:      own.Pages,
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
	// letters is where a letter written in the form goes, client the address it comes from, and sendings how many
	// letters the session has sent, which numbers each sending
	letters  LetterTaker
	client   netip.Addr
	sendings int
	// witness is told what the reader does
	witness Witness
}

// LetterTaker reads a letter written in the form against the offer and takes it from the client it came from, saying
// what came of it. The inbox is one.
type LetterTaker interface {
	Receive(ctx context.Context, fields letter.Fields, offer letter.Offer, client netip.Addr) letter.Outcome
}

// Session is a reader's session as a host opens it: the name it is reached by, an SSH session's user's (D26); its
// terminal's size; the day it opens, which a role still held runs to on the career's line; and where a letter written
// in its form goes, from the client's address; and who is told what the reader does.
type Session struct {
	ReachedBy string
	Width     int
	Height    int
	Today     time.Time
	Letters   LetterTaker
	Client    netip.Addr
	Witness   Witness
}

// New is a session on what a host's release holds, the résumé among its documents, opened on the page the name it is
// reached by names: a page of the blog in any language; that language's list, saying it finds no page, where the name
// is under its blog's but names none; the résumé where it names nothing of a blog. In a terminal of its size, a dark
// one of full colour until it says what it is. A size of nothing is taken for a common terminal's. The witness is told
// the page it opens on.
func New(held *Holdings, session Session) Model {
	width, height := session.Width, session.Height
	if width <= 0 || height <= 0 {
		width, height = assumedWidth, assumedHeight
	}
	model := Model{
		held:     held,
		reading:  openingReading(session.Today),
		screen:   openingScreen(width, height),
		mode:     backToNormal(),
		said:     commandMessage{text: "", failed: false},
		letters:  session.Letters,
		client:   session.Client,
		sendings: 0,
		witness:  session.Witness,
	}
	model = model.reached(session.ReachedBy)
	model.witness.Saw(PageShown{Page: model.screen.chosenTab().shownPage()})
	return model
}

// Init asks the terminal for its background, so the theme follows it.
func (model Model) Init() tea.Cmd {
	return tea.RequestBackgroundColor
}

// Update takes what the terminal says: its size, its background, its colours, a key, a paste, a click or a step of the
// wheel; and what came of a letter the form sent. The witness is told where the page shown changed.
func (model Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	next, command := model.updated(message)
	return next.witnessedPage(model), command
}

// updated is the model after what the terminal said.
func (model Model) updated(message tea.Msg) (Model, tea.Cmd) {
	switch typed := message.(type) {
	case tea.WindowSizeMsg:
		if typed.Width > 0 && typed.Height > 0 {
			return model.withScreen(model.screen.resized(typed.Width, typed.Height, model.screenInputs())).modeSettled(), nil
		}
	case tea.BackgroundColorMsg:
		theme := themeOf(typed.IsDark())
		model.witness.Saw(ThemeSet{Theme: theme})
		return model.withScreen(model.screen.themed(theme, model.screenInputs())).modeSettled(), nil
	case tea.ColorProfileMsg:
		return model.withScreen(model.screen.coloured(typed.Profile, model.screenInputs())).modeSettled(), nil
	case tea.KeyPressMsg:
		return model.pressed(typed)
	case tea.PasteMsg:
		return model.pasted(typed.Content)
	case tea.MouseClickMsg:
		return model.clicked(tea.Mouse(typed))
	case tea.MouseWheelMsg:
		return model.wheeled(tea.Mouse(typed))
	case letterAnswered:
		return model.answered(typed), nil
	}
	return model, nil
}

// View is the screen as the reader sees it, over the whole terminal: the page and the footer, the command line over
// the footer where it shows, and over the page its menu, the window of keys or the form's where it is open; and the
// cursor, where the reader types.
func (model Model) View() tea.View {
	command := model.commandLine()
	rows := model.screen.rows(command)
	cursor := command.cursor
	switch typing := model.mode.(type) {
	case commandMode:
		rows = model.screen.withMenu(rows, command, typing.completion)
	case keysMode:
		rows = model.screen.withWindow(rows, model.screen.drawn.tabs[model.screen.chosen].keyWindow)
	case formMode:
		rows, cursor = model.screen.withWindow(rows, typing.window.window), model.screen.formCursor(typing.window)
	case normalMode, searchMode:
	}
	view := tea.NewView(strings.Join(rows, lineEnd))
	view.AltScreen = true
	view.Cursor = cursor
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
		site: model.held.site, frames: model.held.frames, today: model.reading.today, unfolded: model.reading.unfolded,
		widest: widestPageOf(model.reading.inBlog), sessions: model.sessionFrame().Sessions, switchable: model.switchable(), typing: model.incsearch(),
	}
}

// withScreen is the model drawn on a changed screen.
func (model Model) withScreen(changed screen) Model {
	model.screen = changed
	return model
}

// modeSettled is the model with its mode held to the screen as it is laid out now: the line a search began at held
// within the chosen tab, as every scroll is; the menu over the command line keeping the item chosen in sight, full in
// the rows the page has; an open window of keys closed where the screen cannot show the chosen tab's whole, as it
// holds nothing to keep; and the form's window laid out and painted for the screen, the form kept open where the
// screen cannot show it whole, unseen and taking no key but Esc, so its draft waits for the room.
func (model Model) modeSettled() Model {
	shown := model.screen
	switch typing := model.mode.(type) {
	case searchMode:
		typing.begunAt = shown.chosenScrollWithin(typing.begunAt)
		model.mode = typing
	case commandMode:
		completion := typing.completion
		typing.completion.first = firstInSight(completion.first, completion.chosen, shown.menuRows(), len(completion.listed))
		model.mode = typing
	case keysMode:
		if !shown.showsKeys() {
			model.mode = backToNormal()
		}
	case formMode:
		model = model.withForm(typing.form)
	case normalMode:
	}
	return model
}

// toggled is the model with a fold on the chosen tab, a role's description or a quote's rest, opened where it stood
// folded and folded where it stood open.
func (model Model) toggled(fold foldKey) Model {
	page := model.screen.chosenTab().page
	model.reading = model.reading.withUnfolded(page, model.reading.unfolded[page].toggled(fold))
	return model.withScreen(model.screen.withChosenRelaid(model.screenInputs()))
}

// wrapped is a place among a count of them, round from the last to the first and back.
func wrapped(place, count int) int {
	return (place%count + count) % count
}
