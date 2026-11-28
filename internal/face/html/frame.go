package html

import (
	"path"
	"slices"
	"strconv"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/routes"
)

// The number of the foot line's first window, as the TUI's keys choose its tabs from one; and of the command line's
// first place, as a reader counts them
const (
	firstWindowNumber = 1
	firstPlaceNumber  = 1
)

// How a hint is known: its window's name, the way's program after the opening, and its title's, the window's name
// before the ending; each an id of the page's own (ownID)
const (
	hintIDOpening   = "hint-"
	hintTitleEnding = "-title"
)

// frame is what every page of a site lays round its main part, worked out once for the site (DESIGN.md, FootLine):
// what each page includes to run the site's script, so it is seen in the theme the reader chose; the site, which
// writes a page's addresses whole and names the site, and where it begins, which the page of no address leads to; the
// name a search engine and a link preview show for the site; the theme button's name; the locale Open Graph marks a
// page in; the words of the button that copies a command or a block of code; the way a terminal reaches the site over
// ssh, whose command the first screen offers as a chip too, and the way it reaches each page, which compose writes
// (sshWays); what reading a page in a terminal gives; the words of the first screen's button that writes to the
// author, of a project's clip and of the line that folds a role's description; the projects' pages, places of every
// page's command line, the pages its :e opens in every language, and the blog's folder in each, where :e opens a post
// a page does not list; the site's sessions, which the foot line names; the labels of a post's facts, the words of its
// versions, of its series and of the panes at its foot, the name of its outline, the words round the blog's list, the
// list and its groupings, how a day is written, and the word in a widget's edge that says it runs. Each is in the
// language of the pages it frames.
type frame struct {
	included     assets.Included
	site         routes.Site
	start        string
	siteName     string
	darkTheme    string
	locale       string
	copyWords    compose.CopyWords
	ssh          compose.Way
	sshWays      sshWays
	readingGives string
	writeTo      string
	play         string
	fold         compose.FoldWords
	projects     []document.Place
	pages        []compose.OpenedPage
	folders      []folder
	sessions     []compose.Session
	postLabels   compose.PostLabels
	versionWords compose.VersionWords
	seriesWords  compose.SeriesWords
	paneWords    compose.PaneWords
	contents     string
	listWords    compose.ListWords
	blogList     document.Page
	groupings    []compose.Grouping
	days         compose.DayWords
	liveWord     string
}

// sshWays writes the way a terminal reaches a page over ssh, the one rule compose keeps for every face (the cards read
// it too), so the face holds the rule's frame no wider than that.
type sshWays interface {
	SSHWayTo(head document.Head) compose.Way
}

// folder is a folder of the blog, in a language, where :e opens a post by its name though the menu lists none: the
// name a terminal writes for it, and its address.
type folder struct {
	name    string
	address string
}

// footLine is a page's foot line (DESIGN.md, FootLine), as tmux's status line: the sessions, the document's tabs as
// windows, the hints of the ways a terminal reaches the page, the path of the page's markdown and its file's name; and
// the places the command line over it goes to.
type footLine struct {
	frame        frame
	sessions     []session
	windows      []window
	hints        []hint
	markdown     string
	markdownName string
	places       []place
}

// hint is a way a terminal reaches the page, as the foot line offers it (DESIGN.md, Hint): its chip opens a window that
// holds its command, which the chip and the window's close button name by its id, and whose title names it.
type hint struct {
	way     compose.Way
	id      string
	titleID string
}

// place is somewhere the command line goes, as the TUI's does: its name, what it is, the address it leads to, whether
// it is the page shown, and whether :e opens it, where a name alone does not.
type place struct {
	name    string
	kind    document.PlaceKind
	address string
	current bool
	edited  bool
}

// session is a part of the site as the foot line shows it, as tmux shows a session: its name, the address it leads to,
// and whether the page shown belongs to it.
type session struct {
	name    string
	address string
	current bool
}

// window is a tab of the document as the foot line shows it, as tmux shows a window: its number, its name, the
// address it is shown at, and whether it is the one shown.
type window struct {
	number  string
	name    string
	address string
	current bool
}

// frameOf is the frame of a site's pages, drawn in a build's stylesheet and running its script.
func frameOf(site routes.Site, build *assets.Build, composed compose.Frame) frame {
	return frame{
		included:     build.Includes(assets.Site),
		site:         site,
		start:        routes.Reference(document.PageOf(document.PageResume), routes.FormatChosen),
		siteName:     composed.SiteName,
		darkTheme:    composed.DarkTheme,
		locale:       composed.Locale,
		copyWords:    composed.CopyWords,
		ssh:          composed.SSH,
		sshWays:      composed,
		readingGives: composed.ReadingGives,
		writeTo:      composed.WriteTo,
		play:         composed.Play,
		fold:         composed.Fold,
		projects:     composed.Projects,
		pages:        composed.Pages,
		folders:      foldersOf(site),
		sessions:     composed.Sessions,
		postLabels:   composed.PostLabels,
		versionWords: composed.VersionWords,
		seriesWords:  composed.SeriesWords,
		paneWords:    composed.PaneWords,
		contents:     composed.Contents,
		listWords:    composed.ListWords,
		blogList:     document.PageOf(document.PageBlog).InLanguage(composed.Translation),
		groupings:    composed.ListWords.Groupings(composed.Translation),
		days:         composed.Days,
		liveWord:     composed.LiveWord,
	}
}

// foldersOf are the blog's folders of a site, in its own language and each it is translated into.
func foldersOf(site routes.Site) []folder {
	folders := []folder{}
	for _, path := range site.BlogFolders() {
		folders = append(folders, folder{name: routes.TerminalName(path), address: path})
	}
	return folders
}

// sessionsOf are the foot line's sessions on a page, each leading to where it begins, the one the page belongs to
// current.
func (around frame) sessionsOf(page document.Page) []session {
	sessions := make([]session, 0, len(around.sessions))
	for _, held := range around.sessions {
		sessions = append(sessions, session{name: held.Name, address: routes.Reference(held.Start, routes.FormatChosen), current: held.Holds(page)})
	}
	return sessions
}

// footOf is the foot line of a page showing one of its document's tabs, or a view of one, in the tab's window: every
// tab a window, the opening at the page's own address, the page whole to read in a terminal and as markdown, and its
// command line going to the page's own places too.
func (writer PageWriter) footOf(head document.Head, shown document.Page, tabs document.Tabs, own []document.Place) footLine {
	shownTab, _ := shown.Unfiltered()
	whole := document.Page{Kind: shown.Kind, Slug: shown.Slug, Tab: "", Filter: "", Revision: "", Translation: shown.Translation}
	around := writer.frame
	windows := []window{around.windowOf(firstWindowNumber, tabs.Opening.Slug, whole, shownTab)}
	for _, tab := range tabs.Rest {
		windows = append(windows, around.windowOf(firstWindowNumber+len(windows), tab.Slug, whole.InTab(tab.Slug), shownTab))
	}
	return footLineOf(around, around.sshWays.SSHWayTo(head), around.sessionsOf(whole), windows, whole, own)
}

// blogWindowsOf are the blog session's windows as the foot line shows them, numbered in their order, the one showing
// the page shown current.
func (around frame) blogWindowsOf(windows []compose.Window, shown document.Page) []window {
	shownWindows := make([]window, 0, len(windows))
	for _, held := range windows {
		shownWindows = append(shownWindows, around.windowOf(firstWindowNumber+len(shownWindows), held.Name, held.Page, shown))
	}
	return shownWindows
}

// footLineOf is a frame's foot line with sessions and windows, offering a page of the site to read: over ssh, by the
// way given, by curl at its address, and as markdown; its command line going to the page's own places too.
func footLineOf(around frame, ssh compose.Way, sessions []session, windows []window, page document.Page, own []document.Place) footLine {
	markdown := routes.Reference(page, routes.FormatMarkdown)
	reading := around.copyWords.Way(around.site.ReadCommand(page), around.readingGives)
	return footLine{
		frame:        around,
		sessions:     sessions,
		windows:      windows,
		hints:        []hint{hintOf(ssh), hintOf(reading)},
		markdown:     markdown,
		markdownName: path.Base(markdown),
		places:       placesOf(windows, own, around, page),
	}
}

// placeID is the id of the place of the command line's menu at an index, counted from one, which the field names as
// the one chosen.
func placeID(index int) string {
	return ownID(placeIDOpening + strconv.Itoa(index+firstPlaceNumber))
}

// hintOf is a way's hint, known by the program it runs.
func hintOf(way compose.Way) hint {
	id := ownID(hintIDOpening + way.Program)
	return hint{way: way, id: id, titleID: id + hintTitleEnding}
}

// placesOf are the places of a page's command line: each window, then each of the page's own places, then each
// project's page, each by its name; then each page Tab offers after :e on the page shown (pageOffered). A project's
// page is a place even where a window takes its name, since :e opens it by its slug, as the TUI's does; the page's
// script leaves a name to the first place that has it.
func placesOf(windows []window, own []document.Place, around frame, shown document.Page) []place {
	places := make([]place, 0, len(windows)+len(own)+len(around.projects)+len(around.pages))
	for _, window := range windows {
		places = append(places, place{name: window.name, kind: document.PlaceTab, address: window.address, current: window.current, edited: false})
	}
	for _, named := range slices.Concat(own, around.projects) {
		places = append(places, around.placeOf(named, windows, false))
	}
	for _, opened := range around.pages {
		if pageOffered(opened, shown) {
			places = append(places, around.placeOf(opened.Place, windows, true))
		}
	}
	return places
}

// pageOffered is whether Tab offers a page :e opens on the page shown: every page it offers anywhere, but a post on the
// blog's own pages alone, so the blog's posts weigh on no other page, where :e opens them by the blog's folder (the
// command line's data-folder).
func pageOffered(opened compose.OpenedPage, shown document.Page) bool {
	return opened.Offered && (opened.Place.Kind != document.PlacePost || shown.InBlog())
}

// placeOf is a place of a page as the command line offers it, by its name or by :e: at its address, inside its page
// at its section's anchor where it names one; the page shown where a window at that address is.
func (around frame) placeOf(offered document.Place, windows []window, edited bool) place {
	address := routes.Reference(offered.Page, routes.FormatChosen)
	if offered.Section != "" {
		address += fragmentMark + offered.Section
	}
	current := slices.ContainsFunc(windows, func(shown window) bool { return shown.current && shown.address == address })
	return place{name: offered.Name, kind: offered.Kind, address: address, current: current, edited: edited}
}

// windowOf is a tab as a window by its number and name, leading to the page that shows it, current where that page is
// the one shown.
func (around frame) windowOf(number int, name string, page, shown document.Page) window {
	return window{
		number:  strconv.Itoa(number),
		name:    name,
		address: routes.Reference(page, routes.FormatChosen),
		current: page == shown,
	}
}
