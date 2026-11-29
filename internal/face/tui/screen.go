package tui

import (
	"image/color"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
	"github.com/vrppaul/paranin/internal/routes"
)

// How wide the page stands at most: the site's at a text's measure, the blog's as wide as a post's columns, its
// Outline, its paragraphs' numbers, its text and its sources beside it (DESIGN.md, The TUI)
const (
	widestPage     = 100
	widestBlogPage = outlineFrom
)

// How the page sits on the screen: no wider than the session shown has it (widestPageOf), standing in from each
// side by at least this much; narrower than the least, the page takes the whole width and the crosses go
const (
	pageMargins   = 8
	narrowestPage = 24
	crossRoom     = 2
	sides         = 2
)

// The footer, one line at the screen's foot, under the page always; and over it the row the command line stands on,
// which the page never takes, so what the command line says never hides a line of the page
const (
	footerRows      = 1
	commandLineRows = 1
)

// A screen with room for a few lines of the page keeps a row of nothing above it, and fades the page's last two rows
// where more lies below; a row of crosses stands above the page where the screen has a row more for it, and the
// command line's row holds the crosses under the page
const (
	rowsAbovePage = 1
	roomyPageRows = 4
	topCrossRows  = 1
)

// The scrollbar stands this many columns in from the screen's right edge, where the page leaves it room
const scrollbarInset = 2

// The page's rows faded where more of the tab lies below, counted up from the page's last: the last the most, and the
// one above it the less
const (
	fadedMostFromBottom = 1
	fadedLessFromBottom = 2
)

// The marks of the frame: a corner cross; and the scrollbar's track and its thumb
const (
	crossMark = "+"
	trackMark = "│"
	thumbMark = "┃"
)

// The words of the ruler, as Neovim's writes them
const (
	wholeShown   = "All"
	startShown   = "Top"
	endShown     = "Bot"
	percentMark  = "%"
	wholePercent = 100
)

// screen is the reader's screen: the terminal, the windows of the session shown laid out for its size and painted for
// its colours and the search, and where the reader stands in them.
type screen struct {
	terminal terminal
	// frame and laid are where the page sits and each tab laid out in it, worked out again when the terminal's size
	// changes; paint and drawn are how it looks and each tab painted, worked out again when its size, its background or
	// its colours change. Never for a key
	frame frame
	tabs  []tab
	laid  []laidTab
	paint paint
	drawn drawnScreen
	// chosen is the tab shown, and positions where the reader stands in each tab, by the tab's place
	chosen    int
	positions []tabPosition
	// places are where the command line goes from the tabs shown
	places shownPlaces
	marks  searchMarks
}

// terminal is what the session knows of the reader's terminal: its size, its background, the colours it shows.
type terminal struct {
	width   int
	height  int
	theme   look.Theme
	profile colorprofile.Profile
}

// screenInputs are what the screen lays out and paints by beyond itself, which the rest of the session owns: the root
// hands them down to each call that lays out or paints.
type screenInputs struct {
	site     routes.Site
	frames   map[string]compose.Frame
	today    time.Time
	unfolded map[document.Page]roleSet
	widest   int
	sessions []compose.Session
	typing   incsearch
}

// openingScreen is the screen of a terminal of a size, a dark one of full colour until it says what it is, nothing
// yet shown on it.
func openingScreen(width, height int) screen {
	return screen{
		terminal: terminal{width: width, height: height, theme: look.ThemeDark, profile: colorprofile.TrueColor},
		frame:    frame{width: 0, height: 0, left: 0, inner: 0, above: 0, rows: 0, under: 0, crosses: false},
		tabs:     nil,
		laid:     nil,
		paint:    paint{kinds: nil, parts: nil, gradient: nil, fadedLess: nil, fadedMost: nil, highlightGround: nil, highlightText: nil, pointedGround: nil, pointedUnderline: nil, matchGround: nil, matchText: nil, matchUnderline: nil, cursorColour: nil, fewColours: false, noColours: false},
		drawn: drawnScreen{
			tabs: nil, crossRow: "", blankRow: "", track: "", thumb: "",
			footer: paintedFooter{place: footerPlace{margin: 0, keysShown: false, room: 0}, gutter: "", keys: footerBar{painted: paintedBar{text: "", width: 0}, spots: nil}},
		},
		chosen:    0,
		positions: nil,
		places:    shownPlaces{tabs: nil, own: nil, site: nil, named: nil},
		marks:     searchMarks{query: "", shown: nil},
	}
}

// layoutOf is how the tabs shown of a page are laid out: in the site's words in the language the page is translated
// into, for the terminal's size as the frame has it, the roles the reader opened on it open.
func (screen screen) layoutOf(page document.Page, given screenInputs) layout {
	return layout{
		site: given.site, siteFrame: given.frames[page.Translation], width: screen.frame.inner, pageRows: screen.frame.rows, today: given.today,
		unfolded: given.unfolded[page],
	}
}

// relaid is the screen with every tab laid out again for the terminal's size, then painted, each tab with links
// scrolled to keep the link the keys stand on in sight (withLinksInSight).
func (screen screen) relaid(given screenInputs) screen {
	screen.frame = frameOf(screen.terminal.width, screen.terminal.height, given.widest)
	// fresh slices: no tab has shown a match, and each tab is laid out straight into its place
	screen.laid, screen.marks.shown = make([]laidTab, len(screen.tabs)), make([]shownMatch, len(screen.tabs))
	for place, shown := range screen.tabs {
		screen.laid[place] = screen.layoutOf(shown.page, given).tab(shown)
	}
	return screen.clamped().withLinksPlaced().repainted(given).withLinksInSight()
}

// withTabLaidOut is the screen with a tab laid out anew as the session holds its page now, the matches it showed
// forgotten, which were places among the matches of the layout gone.
func (screen screen) withTabLaidOut(place int, given screenInputs) screen {
	shown := screen.tabs[place]
	screen.laid, screen.marks.shown = slices.Clone(screen.laid), slices.Clone(screen.marks.shown)
	screen.laid[place] = screen.layoutOf(shown.page, given).tab(shown)
	screen.marks.shown[place] = shownMatch{place: 0, scroll: 0, shown: false}
	return screen
}

// showing is the screen showing tabs, one of them chosen, the reader standing in each where a position says, the
// command line going to places from them. A tab shown already keeps its layout and its paint, so only a tab newly
// shown is laid out and painted; the frame round them is painted again, and all of it is laid out again where the
// session shown stands its page at another width.
func (screen screen) showing(tabs []tab, chosen int, positions []tabPosition, places shownPlaces, given screenInputs) screen {
	before := screen
	screen.tabs, screen.chosen, screen.positions, screen.places = tabs, chosen, positions, places
	if frameOf(screen.terminal.width, screen.terminal.height, given.widest) != screen.frame {
		return screen.relaid(given)
	}
	screen.laid, screen.marks.shown = make([]laidTab, 0, len(tabs)), make([]shownMatch, 0, len(tabs))
	reused := map[int]paintedTab{}
	for place, shown := range tabs {
		if old := before.placeOf(shown); old != noPlace {
			screen.laid, screen.marks.shown = append(screen.laid, before.laid[old]), append(screen.marks.shown, before.marks.shown[old])
			reused[place] = before.drawn.tabs[old].paintedTab
			continue
		}
		laid := screen.layoutOf(shown.page, given).tab(shown)
		screen.laid, screen.marks.shown = append(screen.laid, laid), append(screen.marks.shown, shownMatch{place: 0, scroll: 0, shown: false})
	}
	// a tab laid out anew, for a size other than the one its reader left it at, holds their link at another place or
	// not at all
	screen = screen.clamped().withLinksPlaced()
	painted := make([]paintedTab, 0, len(tabs))
	for place := range tabs {
		kept, isReused := reused[place]
		if !isReused {
			kept = screen.paintedTab(place, given.typing)
		}
		painted = append(painted, kept)
	}
	screen.drawn = screen.drawnScreen(painted, given.sessions)
	return screen.clamped()
}

// placeOf is the place among the tabs shown of a tab of a page, the same view of it, noPlace where none of them is.
func (screen screen) placeOf(wanted tab) int {
	return slices.IndexFunc(screen.tabs, func(shown tab) bool {
		return shown.page == wanted.page && shown.place == wanted.place && shown.view == wanted.view
	})
}

// withChosenRelaid is the screen with the chosen tab laid out and painted anew, as a role's fold opened or shut
// leaves it, the keys on the link they stood on, held as a link a key stood on.
func (screen screen) withChosenRelaid(given screenInputs) screen {
	position := screen.positions[screen.chosen]
	position.link = chosenLinkOf(screen.laid[screen.chosen].links, position.linkPlace)
	screen = screen.withTabLaidOut(screen.chosen, given).withPosition(screen.chosen, position)
	screen = screen.withLinksPlaced().clamped()
	drawn := screen.drawn.tabs[screen.chosen]
	drawn.paintedTab = screen.paintedTab(screen.chosen, given.typing)
	return screen.withDrawnTab(screen.chosen, drawn)
}

// repainted is the screen with every tab and the frame around it painted again, for the terminal's background and
// colours.
func (screen screen) repainted(given screenInputs) screen {
	screen.paint = paintFor(screen.terminal.theme, screen.terminal.profile)
	painted := make([]paintedTab, 0, len(screen.tabs))
	for place := range screen.tabs {
		painted = append(painted, screen.paintedTab(place, given.typing))
	}
	screen.drawn = screen.drawnScreen(painted, given.sessions)
	return screen.clamped()
}

// repaintedChosen is the screen with the chosen tab's page painted again, for the search it marks.
func (screen screen) repaintedChosen(typing incsearch) screen {
	drawn := screen.drawn.tabs[screen.chosen]
	drawn.paintedPage = screen.paintedPage(screen.chosen, typing)
	return screen.withDrawnTab(screen.chosen, drawn)
}

// repaintedPages is the screen with every tab's page painted again, for the search they mark.
func (screen screen) repaintedPages(typing incsearch) screen {
	screen.drawn.tabs = slices.Clone(screen.drawn.tabs)
	for place := range screen.drawn.tabs {
		screen.drawn.tabs[place].paintedPage = screen.paintedPage(place, typing)
	}
	return screen.clamped()
}

// clamped is the screen with each tab scrolled within it, as the tab is laid out now.
func (screen screen) clamped() screen {
	positions := slices.Clone(screen.positions)
	for place := range positions {
		positions[place].scroll = screen.scrollWithin(place, positions[place].scroll)
	}
	screen.positions = positions
	return screen
}

// scrollWithin is a scroll of a tab held between its start and the last line that fills the page, as the tab is laid
// out now.
func (screen screen) scrollWithin(place, scroll int) int {
	return min(max(scroll, 0), max(len(screen.laid[place].lines)-screen.frame.rows, 0))
}

// withPosition is the screen with the reader standing in a tab, by its place, where a position says.
func (screen screen) withPosition(place int, position tabPosition) screen {
	screen.positions = slices.Clone(screen.positions)
	screen.positions[place] = position
	return screen
}

// withDrawnTab is the screen with a tab, by its place, painted as a drawn tab has it.
func (screen screen) withDrawnTab(place int, drawn drawnTab) screen {
	screen.drawn.tabs = slices.Clone(screen.drawn.tabs)
	screen.drawn.tabs[place] = drawn
	return screen
}

// chosenTab is the tab the reader stands at.
func (screen screen) chosenTab() tab {
	return screen.tabs[screen.chosen]
}

// choose shows a tab by its place, round from the last to the first and back.
func (screen screen) choose(place int) screen {
	screen.chosen = wrapped(place, len(screen.tabs))
	return screen
}

// numbered chooses the tab of a digit's number at once, as tmux's prefix and a digit chooses a window; a digit no tab
// is numbered by, zero among them, chooses none.
func (screen screen) numbered(digit int) screen {
	place := digit - firstTabNumber
	if place < 0 || place >= len(screen.tabs) {
		return screen
	}
	return screen.choose(place)
}

// tabShowing is the place among the tabs shown of the tab a page shows alone, by its name, noPlace where the page
// shows none alone or none of them is it.
func (screen screen) tabShowing(page document.Page) int {
	whole, inTab := page.Whole()
	if !inTab {
		return noPlace
	}
	return slices.IndexFunc(screen.tabs, func(shown tab) bool { return shown.page == whole && shown.slug == page.Tab })
}

// scrolledTo is the chosen tab scrolled to a line; on a tab with links, where the link the keys stand on goes out of
// sight, they stand on the link in sight nearest the line, the later of a row going down and the earlier going up.
func (screen screen) scrolledTo(line int) screen {
	column := 0
	if line > screen.positions[screen.chosen].scroll {
		column = screen.frame.inner
	}
	return screen.scrolledToward(line, spot{line: line, column: column})
}

// scrolledToEnd is the chosen tab scrolled to its last line.
func (screen screen) scrolledToEnd() screen {
	return screen.scrolledTo(len(screen.drawn.tabs[screen.chosen].lines))
}

// scrolledToward is the chosen tab scrolled to a line; on a tab with links, where the link the keys stand on goes out
// of sight, they stand on the link in sight nearest a spot the move went to.
func (screen screen) scrolledToward(line int, near spot) screen {
	position := screen.positions[screen.chosen]
	position.scroll = line
	return screen.withPosition(screen.chosen, position).clamped().withChosenLinkNear(near)
}

// wentToSection is the chosen tab scrolled to a section, by its anchor, where it lays one out, which it keeps as the
// section gone to; on the blog's list the keys on the section's first tile.
func (screen screen) wentToSection(section string) screen {
	line, laid := screen.laid[screen.chosen].sections[section]
	if !laid {
		return screen
	}
	position := screen.positions[screen.chosen]
	position.goneTo = section
	return screen.withPosition(screen.chosen, position).scrolledTo(line).withFirstLinkFrom(line)
}

// showsKeys is whether the screen shows the chosen tab's window of keys whole.
func (screen screen) showsKeys() bool {
	return screen.shows(screen.drawn.tabs[screen.chosen].keyWindow)
}

// resized is the screen of a terminal of another size, every tab laid out and painted again for it.
func (screen screen) resized(width, height int, given screenInputs) screen {
	screen.terminal.width, screen.terminal.height = width, height
	return screen.relaid(given)
}

// themed is the screen of a terminal of another background, every tab painted again for it.
func (screen screen) themed(theme look.Theme, given screenInputs) screen {
	screen.terminal.theme = theme
	return screen.repainted(given)
}

// coloured is the screen of a terminal that shows other colours, every tab painted again for them.
func (screen screen) coloured(profile colorprofile.Profile, given screenInputs) screen {
	screen.terminal.profile = profile
	return screen.repainted(given)
}

// chosenScroll is how far down the chosen tab the page shows.
func (screen screen) chosenScroll() int {
	return screen.positions[screen.chosen].scroll
}

// chosenScrollWithin is a scroll of the chosen tab held between its start and the last line that fills the page.
//
//wrapper:names the tab chosen, which the root holds a scroll to without reading the screen's fields
func (screen screen) chosenScrollWithin(scroll int) int {
	return screen.scrollWithin(screen.chosen, scroll)
}

// scrolledBy is the chosen tab scrolled a number of lines down, or up where the number is below nothing.
func (screen screen) scrolledBy(lines int) screen {
	return screen.scrolledTo(screen.chosenScroll() + lines)
}

// tabStepped is the screen showing the tab a step after the chosen one, or before it, round from the last to the
// first and back.
func (screen screen) tabStepped(step int) screen {
	return screen.choose(screen.chosen + step)
}

// menuRows are how many items the menu over the command line shows at once: as many as the page has rows.
func (screen screen) menuRows() int {
	return screen.frame.rows
}

// tabOffers are what the screen offers the command line from the tab chosen.
func (screen screen) tabOffers() tabOffers {
	return tabOffers{places: screen.places.from(screen.chosen), chosenTab: screen.chosen, menuRows: screen.menuRows()}
}

// onFooter is whether a row of the screen is the footer's.
func (screen screen) onFooter(row int) bool {
	return row == screen.frame.footerAt()
}

// placesLeft are where the reader stands in each page shown, as the pages leave the screen, the tab chosen among a
// page's where it is the one they stand at; a buffer says how many tabs each page has.
func (screen screen) placesLeft(buffers map[document.Page][]tab) map[document.Page]readerPlace {
	left := map[document.Page]readerPlace{}
	for index, standing := range screen.tabs {
		place, gathered := left[standing.page]
		if !gathered {
			place = unreadPlace(len(buffers[standing.page]))
		}
		place.positions[standing.place] = screen.positions[index]
		if index == screen.chosen {
			place.chosen = standing.place
		}
		left[standing.page] = place
	}
	return left
}

// frame is where the page sits on a screen of a size: its left edge and width, the rows of nothing above it, the rows
// it shows and the command line's row under them, which a screen of one row has not; and whether corner crosses stand
// around it.
type frame struct {
	width   int
	height  int
	left    int
	inner   int
	above   int
	rows    int
	under   int
	crosses bool
}

// widestPageOf is how wide the page stands at most in the session shown: the blog's wider than the site's.
func widestPageOf(inBlog bool) int {
	if inBlog {
		return widestBlogPage
	}
	return widestPage
}

func frameOf(width, height, widest int) frame {
	inner := min(width-pageMargins, widest)
	if inner < narrowestPage {
		inner = width
	}
	left := (width - inner) / sides
	under := min(commandLineRows, max(height-footerRows, 0))
	above := 0
	if height >= rowsAbovePage+roomyPageRows+commandLineRows+footerRows {
		above = rowsAbovePage
	}
	crosses := above > 0 && left >= crossRoom && height >= above+topCrossRows+roomyPageRows+commandLineRows+footerRows
	rows := height - above - under - footerRows
	if crosses {
		rows -= topCrossRows
	}
	return frame{width: width, height: height, left: left, inner: inner, above: above, rows: max(rows, 0), under: under, crosses: crosses}
}

// pageTop is the row the page's first row stands on, from the screen's top: under the rows of nothing and the crosses.
func (frame frame) pageTop() int {
	if frame.crosses {
		return frame.above + topCrossRows
	}
	return frame.above
}

// footerAt is the row the footer stands on, from the screen's top: the last.
func (frame frame) footerAt() int {
	return frame.height - footerRows
}

// commandRow is the row the command line stands on, over the footer, from the screen's top, and whether the screen
// has it.
func (frame frame) commandRow() (int, bool) {
	return frame.height - footerRows - frame.under, frame.under > 0
}

// scrollbarColumn is the column the scrollbar stands in, and whether the page leaves it room there.
func (frame frame) scrollbarColumn() (int, bool) {
	column := frame.width - scrollbarInset
	return column, column >= frame.left+frame.inner
}

// Tabs are numbered from one, by the number that chooses one
const firstTabNumber = 1

// hint is a key, or keys, and what they do, as the command line and the window of keys name them.
type hint struct {
	key  string
	does string
}

// piece is a piece of the frame: its text and the part of the frame it is.
type piece struct {
	text string
	part part
}

// drawnScreen is the screen painted for the terminal as it is: each tab; the rows of the page that hold nothing but
// its crosses, or nothing at all; the scrollbar's two cells; and what the footer holds on any tab.
type drawnScreen struct {
	tabs     []drawnTab
	crossRow string
	blankRow string
	track    string
	thumb    string
	footer   paintedFooter
}

// drawnTab is one tab painted: its page and what stays in sight over its lines' left part; and while it is shown the
// footer's sessions and tabs, where a click on each part of the footer goes, and the window of keys.
type drawnTab struct {
	paintedTab
	footerTabs  paintedBar
	footerSpots []footerSpot
	keyWindow   paintedWindow
}

// paintedTab is a tab's page painted, and what stays in sight over it.
type paintedTab struct {
	paintedPage
	stuck stuckPaint
}

// paintedPage is a tab's lines painted with the search it marks, and marked, unpainted, for the two rows a key fades;
// the line of each match, in order: a line holding two matches is there twice; and what sets runs of its lines apart,
// the match its count names and the link the keys stand on.
type paintedPage struct {
	lines   []paintedLine
	marked  []markedLine
	matches []int
	marks   pageMarks
}

// stuckPaint is what stays in sight over a tab's lines' left part, painted alone, which hangs on its layout, the
// paint and the frame and never on the search: the names of the blog's list's groups, and a post's Outline.
type stuckPaint struct {
	groups  []paintedGroup
	outline paintedOutline
}

// paintedLine is a line of a page painted from the screen's left edge to its own end: its part up to the column what
// stays in sight over it may end at, the margin with it, and its part after that column, painted apart, which what
// stays in sight stands beside; a line nothing may stand over is its first part whole.
type paintedLine struct {
	left  paintedBar
	right paintedBar
}

// paintedBar is pieces of a bar painted, and the columns they take.
type paintedBar struct {
	text  string
	width int
}

// keysPainted is a window of keys painted, and the keys it names.
type keysPainted struct {
	notes  []hint
	window paintedWindow
}

// drawnScreen paints the frame around the tabs' pages, painted already, the footer naming sessions, all but what a
// key moves: the ruler, the scrollbar's place and the command line.
func (screen screen) drawnScreen(painted []paintedTab, sessions []compose.Session) drawnScreen {
	footer := screen.paintedFooter(sessions)
	tabs, windows := make([]drawnTab, 0, len(painted)), []keysPainted{}
	for place, page := range painted {
		notes := screen.keyNotes(place)
		// tabs that name the same keys share one window of them, painted once
		found := slices.IndexFunc(windows, func(painted keysPainted) bool { return slices.Equal(painted.notes, notes) })
		if found < 0 {
			found, windows = len(windows), append(windows, keysPainted{notes: notes, window: screen.paint.keyWindow(notes)})
		}
		footerTabs := screen.footerTabs(place, footer.place, sessions)
		tabs = append(tabs, drawnTab{
			paintedTab: page, footerTabs: footerTabs.painted, footerSpots: slices.Concat(footerTabs.spots, footer.keys.spots),
			keyWindow: windows[found].window,
		})
	}
	crossRow := ""
	if screen.frame.crosses {
		crossRow = screen.paint.crossRow(screen.frame)
	}
	return drawnScreen{
		tabs:     tabs,
		crossRow: crossRow,
		blankRow: strings.Repeat(space, screen.frame.width),
		track:    screen.paint.parts[partTrack].Render(trackMark),
		thumb:    screen.paint.parts[partThumb].Render(thumbMark),
		footer:   footer,
	}
}

// paintedTab paints a tab's page, as the search typed marks it, and what stays in sight over it.
func (screen screen) paintedTab(place int, typing incsearch) paintedTab {
	return paintedTab{paintedPage: screen.paintedPage(place, typing), stuck: screen.stuckPaint(place)}
}

// paintedPage paints a tab's lines, each match of the search it marks marked, the one its count names apart, and on
// a tab with links the link the keys stand on.
func (screen screen) paintedPage(place int, typing incsearch) paintedPage {
	laid := screen.laid[place]
	marked := markedLines(laid.lines, screen.markedQuery(place, typing))
	matches := matchLines(marked)
	marks := pageMarks{named: screen.namedMatchOf(place, matches, typing), pointed: screen.pointedLink(place), split: laid.split, overLines: laid.overLines(), margin: laid.margin}
	return paintedPage{lines: screen.paint.tab(marked, screen.frame, marks), marked: marked, matches: matches, marks: marks}
}

// stuckPaint paints what stays in sight over a tab's lines' left part: the names of the blog's list's groups and a
// post's Outline.
func (screen screen) stuckPaint(place int) stuckPaint {
	laid := screen.laid[place]
	return stuckPaint{groups: screen.paint.groupNames(laid.groups, laid.split, screen.frame), outline: screen.paint.outline(laid.outline, laid.split, screen.frame)}
}

// rows are the rows of the whole screen but the windows over the page: the page between its crosses, the footer under
// it and the command line over the footer where it shows, all of it painted already but what a key moves.
func (screen screen) rows(command commandLine) []string {
	frame, drawn := screen.frame, screen.drawn.tabs[screen.chosen]
	rows := slices.Repeat([]string{screen.drawn.blankRow}, frame.above)
	if frame.crosses {
		rows = append(rows, screen.drawn.crossRow)
	}
	rows = append(rows, screen.pageRows(drawn)...)
	under := screen.drawn.blankRow
	if frame.crosses {
		under = screen.drawn.crossRow
	}
	rows = append(rows, slices.Repeat([]string{under}, frame.under)...)
	rows = append(rows, screen.footerRow(drawn))
	if row, shown := frame.commandRow(); shown && command.row != "" {
		rows[row] = command.row
	}
	return rows
}

// pageRows are the rows of the page the chosen tab shows at its scroll: its lines, the last two faded where more
// lies below, the page shows a few lines more than those and the terminal shows the colours to fade in; what stays in
// sight, a group's name on the blog's list or a post's Outline, painted already, beside the rest of its rows; and the
// scrollbar at the right where the tab is taller than the page and there is room; rows of nothing past its end.
func (screen screen) pageRows(drawn drawnTab) []string {
	frame, scroll := screen.frame, screen.positions[screen.chosen].scroll
	fading, bar := frame.rows >= roomyPageRows && screen.linesBelow() > 0 && !screen.paint.fewColours, screen.scrollbar()
	stuck := stuckRows(drawn.stuck, readerView{scroll: scroll, rows: frame.rows, lines: len(drawn.lines), goneTo: screen.goneToLine()})
	rows := make([]string, 0, frame.rows)
	for row := range frame.rows {
		if scroll+row >= len(drawn.lines) {
			rows = append(rows, screen.drawn.blankRow)
			continue
		}
		shown, faded := drawn.lines[scroll+row], screen.fadedAt(row, fading)
		if faded != nil {
			shown = screen.paint.pageLine(drawn.marked[scroll+row], frame, faded, drawn.marks.on(scroll+row))
		}
		left := screen.leftOf(shown, stuck[row], faded, drawn.marks.split)
		rows = append(rows, left.text+shown.right.text+bar.rest(left.width+shown.right.width, row))
	}
	return rows
}

// leftOf is a row's part up to the column what stays in sight ends at, a split of the page's lines: the line's own,
// or what stays in sight over it where anything does, faded as the row fades.
func (screen screen) leftOf(shown paintedLine, over stuckLine, faded color.Color, split int) paintedBar {
	switch {
	case over.painted == "":
		return shown.left
	case faded != nil:
		return paintedBar{text: screen.paint.stuckRow(over.marked, over.hang, split, screen.frame, faded), width: screen.frame.left + split}
	}
	return paintedBar{text: over.painted, width: screen.frame.left + split}
}

// fadedAt is the colour a row of the page fades its text to where the page fades its last two, none on any other.
func (screen screen) fadedAt(row int, fading bool) color.Color {
	switch {
	case fading && screen.frame.rows-row == fadedMostFromBottom:
		return screen.paint.fadedMost
	case fading && screen.frame.rows-row == fadedLessFromBottom:
		return screen.paint.fadedLess
	}
	return nil
}

// linesBelow is how many lines of the chosen tab lie below the page.
func (screen screen) linesBelow() int {
	return max(len(screen.drawn.tabs[screen.chosen].lines)-screen.positions[screen.chosen].scroll-screen.frame.rows, 0)
}

// scrollbar is the scrollbar as the chosen tab stands: whether it shows, where the tab is taller than the page and
// the page leaves it room; the column it stands in; the rows its thumb takes; the screen's width it ends each row at;
// and its two cells painted.
type scrollbar struct {
	shown     bool
	column    int
	thumbRows thumbSpan
	width     int
	track     string
	thumb     string
}

// scrollbar is the scrollbar of the chosen tab at its scroll.
func (screen screen) scrollbar() scrollbar {
	rows, lines := screen.frame.rows, len(screen.drawn.tabs[screen.chosen].lines)
	column, room := screen.frame.scrollbarColumn()
	bar := scrollbar{shown: false, column: column, thumbRows: thumbSpan{start: 0, end: rows}, width: screen.frame.width, track: screen.drawn.track, thumb: screen.drawn.thumb}
	if !room || lines <= rows {
		return bar
	}
	bar.shown, bar.thumbRows = true, thumbOf(rows, lines, screen.positions[screen.chosen].scroll)
	return bar
}

// thumbSpan is the rows a scrollbar's thumb takes: from its first to the row after its last.
type thumbSpan struct {
	start int
	end   int
}

// thumbOf is the rows a scrollbar's thumb takes where rows show more lines, scrolled down so many: as many as the
// share of the lines the rows show, at least one, and as far down as the scroll is.
func thumbOf(rows, lines, scroll int) thumbSpan {
	length := max(rows*rows/lines, 1)
	start := (rows - length) * scroll / (lines - rows)
	return thumbSpan{start: start, end: start + length}
}

// covers is whether the thumb takes a row.
func (span thumbSpan) covers(row int) bool {
	return row >= span.start && row < span.end
}

// rest is the rest of a page's row after a line of a width: blanks to the screen's edge, the scrollbar's cell among
// them where it shows.
func (bar scrollbar) rest(lineWidth, row int) string {
	if !bar.shown {
		return strings.Repeat(space, max(bar.width-lineWidth, 0))
	}
	cell := bar.track
	if bar.thumbRows.covers(row) {
		cell = bar.thumb
	}
	return strings.Repeat(space, bar.column-lineWidth) + cell + strings.Repeat(space, bar.width-bar.column-textWidth(trackMark))
}

// markedLines are a tab's lines with each match of a query marked, worked out once for both the painting and the
// list of the matches.
func markedLines(lines []line, query string) []markedLine {
	marked := make([]markedLine, 0, len(lines))
	for _, shown := range lines {
		marked = append(marked, markedLineOf(shown, query))
	}
	return marked
}

// matchLines are the place of the line of each match among marked lines, in order.
func matchLines(marked []markedLine) []int {
	lines := []int{}
	for place, shown := range marked {
		for range shown.matchCount {
			lines = append(lines, place)
		}
	}
	return lines
}

// The widest the ruler ever is: one of its words, or a percentage below a hundred, which is two digits at most
const (
	percentDigits = 2
	widestRuler   = max(len(wholeShown), len(startShown), len(endShown), percentDigits+len(percentMark))
)

// position says how far down the tab the page shows, as Neovim's ruler does: all of it, its top, its bottom,
// or how far between them.
func (screen screen) position() string {
	last := len(screen.drawn.tabs[screen.chosen].lines) - screen.frame.rows
	scroll := screen.positions[screen.chosen].scroll
	switch {
	case last <= 0:
		return wholeShown
	case scroll <= 0:
		return startShown
	case scroll >= last:
		return endShown
	}
	return strconv.Itoa(scroll*wholePercent/last) + percentMark
}

// cut paints pieces of the frame cut at a width, and says how many columns they take.
func (paint paint) cut(pieces []piece, width int) paintedBar {
	var builder strings.Builder
	used := 0
	for _, shown := range pieces {
		text := ansi.Truncate(shown.text, width-used, "")
		if text == "" {
			continue
		}
		builder.WriteString(paint.parts[shown.part].Render(text))
		used += textWidth(text)
	}
	return paintedBar{text: builder.String(), width: used}
}

// crossRow is a row of nothing with a cross at each corner of the page.
func (paint paint) crossRow(frame frame) string {
	cross := paint.parts[partCross].Render(crossMark)
	between := strings.Repeat(space, frame.inner+crossRoom)
	row := strings.Repeat(space, frame.left-crossRoom) + cross + between + cross
	return row + strings.Repeat(space, max(frame.width-lipgloss.Width(row), 0))
}

func piecesWidth(pieces []piece) int {
	width := 0
	for _, shown := range pieces {
		width += textWidth(shown.text)
	}
	return width
}
