package compose

import (
	"strconv"
	"strings"
	"time"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/routes"
	"github.com/vrppaul/paranin/internal/words"
)

// What parts a command's program from the words after it
const programEnd = " "

// OpenedPage is a page :e opens by a name, as a place of the command line, and whether Tab offers it.
type OpenedPage struct {
	Place   document.Place
	Offered bool
}

// Frame is what a face lays round the documents it draws in one language, on every page alike: the site's name, the
// site's words in the language, which a face reads by their names, the host a terminal reaches the site at over ssh,
// the page of each project that has one, in the profile's order, every page :e opens, in every language, by each name
// it reads, the projects' among them, the site's sessions and the form it asks a hirer. Its methods put the words and
// the site together where every face does alike: a command's button, the way a terminal reaches a page, a day, the
// list's groupings.
type Frame struct {
	// SiteName is the name a search engine and a link preview show for the site: its person's, as plain text
	SiteName string
	// Words are the site's words in the frame's language, the language its pages are translated into among them
	Words   words.Words
	sshHost string
	// Projects are the pages of the projects that have one, each a place by its slug
	Projects []document.Place
	// Pages are every page :e opens, in every language, each once, so a face's :e opens the same pages whichever
	// language its page is in
	Pages    []OpenedPage
	Sessions []Session
	// Form is what a face asks of a hirer, in the frame's language
	Form Form
}

// What parts a day's number, its month and its year
const dayJoint = " "

// Day is a day as the frame's language writes it (DESIGN.md, Content), in the zone the moment holds: its number, its
// month's name as the language's words write it in a day, and its year, 21 Nov 2026.
func (frame Frame) Day(day time.Time) string {
	return strconv.Itoa(day.Day()) + dayJoint + frame.Words.Months.Of(day.Month()) + dayJoint + strconv.Itoa(day.Year())
}

// Session is one of the site's sessions, as a face's foot line names them after tmux's (DESIGN.md, FootLine): its
// name, and the page it begins at, which its name leads to.
type Session struct {
	Name  string
	Start document.Page
}

// Holds is whether a page belongs to the session: a page of the blog to the blog's, any other to the site's.
func (session Session) Holds(page document.Page) bool {
	return session.Start.InBlog() == page.InBlog()
}

// Grouping is a way the blog's list groups its posts, as its head's Switch offers it: its word, and the list grouped
// so.
type Grouping struct {
	Words string
	List  document.Page
}

// Name is the name the list of a grouping goes by where a page's title or the site's index names it, in a language's
// words: the blog's name as a title writes it for the list by year, the blog's own list, and for any other named with
// its grouping, "Blog by series", so no two lists share one.
func (grouping Grouping) Name(siteWords words.Words) string {
	if grouping.List.Kind == document.PageBlog {
		return siteWords.BlogTitle
	}
	return siteWords.GroupedList.Fill(siteWords.BlogTitle, grouping.Words)
}

// Window is a window of the blog's session, as a face's foot line names it after tmux's: its name, and the page it
// shows.
type Window struct {
	Name string
	Page document.Page
}

// PostFoot is the words of the panes at a post's foot, by where the post stands: the heading over them and each
// side's.
type PostFoot struct {
	Heading string
	Sides   PaneSides
}

// PaneSides are the words of the two sides of a post's foot, the posts before it and after it.
type PaneSides struct {
	Before SideWords
	After  SideWords
}

// SideWords are the words of one side of a post's foot: its name, where no part's number names it, and what it says
// where it holds no post.
type SideWords struct {
	Name string
	None string
}

// CopyButton is the words of a button that copies text whole, a command or a post's block of code: the word on the
// button, the word it turns to once it has, its name, which names what it copies, since a page may hold more than
// one, and what the toast says once it has copied.
type CopyButton struct {
	Copy     string
	Copied   string
	CopyName string
	Toast    string
}

// Copyable is a command the reader can run, with the button that copies it.
type Copyable struct {
	Text   string
	Button CopyButton
}

// Way is a way a terminal reaches the site: the program it runs, which names it, its command whole to copy, and what
// a reader gets by it.
type Way struct {
	Program string
	Command Copyable
	Gives   string
}

// frameOf is the frame of a site's pages in a blog's language, with the pages :e opens in every language and its form
// leading to the privacy notice in the blog's language.
func frameOf(snapshot *content.Snapshot, read blog, edited []OpenedPage, privacy document.Link) Frame {
	siteWords := read.words
	return Frame{
		SiteName: plainText(snapshot.Profile.Person.Name),
		Words:    siteWords,
		sshHost:  snapshot.Profile.Site.SSHHost,
		Projects: projectPlaces(snapshot.Profile.Projects.List),
		Pages:    edited,
		Form:     formOf(snapshot.Profile, siteWords, privacy),
		Sessions: []Session{
			{Name: snapshot.Profile.Site.BaseURL.Host(), Start: document.PageOf(document.PageResume)},
			{Name: siteWords.Blog, Start: document.PageOf(document.PageBlog).InLanguage(siteWords.Translation())},
		},
	}
}

// Groupings are the ways the blog's list groups its posts in a language's words: by year, then by series.
func Groupings(siteWords words.Words) []Grouping {
	translation := siteWords.Translation()
	byYear, bySeries := document.PageOf(document.PageBlog).InLanguage(translation), document.PageOf(document.PageBlogSeries).InLanguage(translation)
	return []Grouping{{Words: siteWords.Years, List: byYear}, {Words: siteWords.SeriesGrouping, List: bySeries}}
}

// BlogWindows are the windows of the blog's session showing a list, and a post read beside it, PageNone where none
// is: the list first, by the site's word for its window, then the post by its slug.
func (frame Frame) BlogWindows(list, post document.Page) []Window {
	windows := []Window{{Name: frame.Words.ListWindow, Page: list}}
	if post.Kind == document.PageNone {
		return windows
	}
	return append(windows, Window{Name: post.Slug, Page: post})
}

// VersionState is where a version stands for its reader, as a face writes it beside the version's day, in the site's
// words of a language: the current version, read or not; an older one read; nothing for any other.
func VersionState(siteWords words.Words, version document.PostVersion) string {
	switch {
	case version.Current:
		return siteWords.Current
	case version.Read:
		return siteWords.VersionRead
	}
	return ""
}

// FootOf are the words of the panes at a post's foot, in the site's words of a language: in a series, under the
// heading of the series' other parts, each side the part before or after; outside one, under the heading of the blog's
// other posts, each side the post older or newer.
func FootOf(siteWords words.Words, place document.PostPlace) PostFoot {
	if series := place.Series; series != nil {
		return PostFoot{
			Heading: siteWords.OtherParts.Fill(document.PlainText(series.Title)),
			Sides: PaneSides{
				Before: SideWords{Name: siteWords.Previous, None: siteWords.FirstPart},
				After:  SideWords{Name: siteWords.Next, None: siteWords.LastPart},
			},
		}
	}
	return PostFoot{
		Heading: siteWords.OtherPosts,
		Sides: PaneSides{
			Before: SideWords{Name: siteWords.Older, None: siteWords.FirstPost},
			After:  SideWords{Name: siteWords.Newer, None: siteWords.NewestPost},
		},
	}
}

// PartOf is a part's place in its series, by its number and the count of the series' parts: "1 of 11".
func (frame Frame) PartOf(number, parts int) string {
	return frame.Words.PartOf.Fill(strconv.Itoa(number), strconv.Itoa(parts))
}

// PaneName is the name set into the top edge of a side of a post's foot holding a neighbour: the neighbour's part,
// where it is one of a series, "part 4"; else the side's own name, "older".
func PaneName(siteWords words.Words, side SideWords, neighbour *document.Neighbour) string {
	if neighbour != nil && neighbour.Part > 0 {
		return siteWords.Part.Fill(strconv.Itoa(neighbour.Part))
	}
	return side.Name
}

// PartState is where a part stands for the reader of the part read, as a face writes it beside the part's title: the
// part read, the part to read next, a part to come, and nothing for any other part out. exhaustive holds the switch to
// every state.
func PartState(siteWords words.Words, state document.PartState) string {
	switch state {
	case document.PartReading:
		return siteWords.Reading
	case document.PartNext:
		return siteWords.Next
	case document.PartToCome:
		return siteWords.Soon
	case document.PartOut:
	}
	return ""
}

// projectPlaces are the pages of the projects that have one, each a place by its slug.
func projectPlaces(projects []content.Project) []document.Place {
	places := []document.Place{}
	for _, project := range projectsWithPages(projects) {
		places = append(places, document.Place{Name: project.Slug, Kind: document.PlaceProject, Page: projectPage(project), Section: ""})
	}
	return places
}

// projectPages are the projects' places as pages :e opens by their slugs, each one Tab offers.
func projectPages(projects []document.Place) []OpenedPage {
	pages := make([]OpenedPage, 0, len(projects))
	for _, project := range projects {
		pages = append(pages, OpenedPage{Place: project, Offered: true})
	}
	return pages
}

// editedPages are the pages :e opens in every language, each once: each project's page, then each notice in each
// language, by the name a terminal reaches its path by, which Tab offers, then each blog's pages, the site's own
// language's first.
func editedPages(snapshot *content.Snapshot, blogs []blog) []OpenedPage {
	pages := projectPages(projectPlaces(snapshot.Profile.Projects.List))
	for _, edition := range snapshot.Editions() {
		for _, notice := range edition.Notices {
			page := noticeAt(notice.Name, edition.Words)
			pages = append(pages, openedPage(page, routes.Path(page, routes.FormatChosen), document.PlaceNotice, true))
		}
	}
	for _, read := range blogs {
		pages = append(pages, blogPages(read)...)
	}
	return pages
}

// blogPages are the blog's pages :e opens by the names a terminal reaches them by (D26): its list in each grouping and
// each post the list names, newest first, which Tab offers; then each post served and no list names, by its slug, every
// post served by its number, each older version of a post served, by its address, and the list by each of its
// filters, which :e opens though Tab offers none.
func blogPages(read blog) []OpenedPage {
	pages := []OpenedPage{}
	for _, grouping := range Groupings(read.words) {
		pages = append(pages, openedPage(grouping.List, routes.Path(grouping.List, routes.FormatChosen), document.PlaceList, true))
	}
	for _, post := range read.newest {
		pages = append(pages, openedPage(postPage(post), routes.Path(postPage(post), routes.FormatChosen), document.PlacePost, true))
	}
	for _, post := range read.served {
		if !read.audience.lists(post) {
			pages = append(pages, openedPage(postPage(post), routes.Path(postPage(post), routes.FormatChosen), document.PlacePost, false))
		}
	}
	for _, post := range read.served {
		pages = append(pages, openedPage(postPage(post), routes.NumberPath(post.Translation, post.ID), document.PlacePost, false))
	}
	for _, post := range read.served {
		for _, version := range read.olderVersionsOf(post) {
			pages = append(pages, openedPage(version.page, routes.Path(version.page, routes.FormatChosen), document.PlaceVersion, false))
		}
	}
	for _, filter := range read.filters {
		pages = append(pages, openedPage(filter.page, routes.Path(filter.page, routes.FormatChosen), document.PlaceList, false))
	}
	return pages
}

// openedPage is a page :e opens as a place of a kind, by the name a terminal reaches its path by, and whether Tab
// offers it.
func openedPage(page document.Page, path string, kind document.PlaceKind, offered bool) OpenedPage {
	return OpenedPage{Place: document.Place{Name: routes.TerminalName(path), Kind: kind, Page: page, Section: ""}, Offered: offered}
}

// Copy is a command with the words of the button that copies it: the word on it and the word it turns to, then its
// name and what the toast says, which both name the command.
func (frame Frame) Copy(command string) Copyable {
	return Copyable{
		Text: command,
		Button: CopyButton{
			Copy:     frame.Words.Copy,
			Copied:   frame.Words.Copied,
			CopyName: frame.Words.CopyCommand.Fill(command),
			Toast:    frame.Words.CopiedCommand.Fill(command),
		},
	}
}

// CodeButton is the button that copies a block of code: the word on it and the word it turns to, as a command's; its
// name, which names the block by its number among a page's, counted from one, so a screen reader tells two apart; and
// what the toast says, which names the code by what it is, not by its lines.
func (frame Frame) CodeButton(number int) CopyButton {
	return CopyButton{
		Copy:     frame.Words.Copy,
		Copied:   frame.Words.Copied,
		CopyName: frame.Words.CopyCode.Fill(strconv.Itoa(number)),
		Toast:    frame.Words.CopiedCode,
	}
}

// The program a terminal reaches the site by over ssh; what stands between the user it reaches the site as and the
// host; and the user of the site's own command, any, which the session opens at the résumé
const (
	sshProgram = "ssh"
	sshUserEnd = "@"
	anyUser    = ""
)

// sshCommand is the ssh command that reaches a host as a user, any where it names none.
func sshCommand(host, user string) string {
	if user == anyUser {
		return sshProgram + programEnd + host
	}
	return sshProgram + programEnd + user + sshUserEnd + host
}

// SSH is the site's own way a terminal reaches it over ssh, which opens the résumé.
func (frame Frame) SSH() Way {
	return frame.Way(sshCommand(frame.sshHost, anyUser), frame.Words.SSHGives)
}

// SSHWayTo is the way a terminal reaches a page over ssh, giving what the page is. A page of the blog is reached as the
// user the session opens it for (D26), the name :e opens it by too (blogPages): a post by its slug, any other page of
// the blog by its path, each in its language's folder; a filtered list, which has no name of its own, by the list it
// filters. Any other page is reached by the site's own command, which opens the résumé.
func (frame Frame) SSHWayTo(head document.Head) Way {
	page := head.Page
	switch head.Kind.(type) {
	case document.HeadPost:
		path := routes.Path(page, routes.FormatChosen)
		return frame.Way(sshCommand(frame.sshHost, routes.TerminalName(path)), frame.Words.SSHPostGives)
	case document.HeadList:
		unfiltered, _ := page.Unfiltered()
		return frame.listWay(unfiltered)
	case document.HeadResume, document.HeadProject, document.HeadContact, document.HeadNotice, document.HeadIndex, document.HeadCV,
		document.HeadTab, document.HeadView:
	}
	return frame.SSH()
}

// SSHWayToPostByNumber is the way a terminal reaches a post over ssh by its number, which a card carries since a reader
// types it from an image, where a slug runs past the card's edge.
func (frame Frame) SSHWayToPostByNumber(post document.HeadPost, translation string) Way {
	path := routes.NumberPath(translation, post.Number)
	return frame.Way(sshCommand(frame.sshHost, routes.TerminalName(path)), frame.Words.SSHPostGives)
}

// SSHWayToSession is the way a terminal opens a session over ssh where it starts, as a foot line that names each
// session with its command gives it: the blog's as the user its list is reached as, the site's own by its command.
func (frame Frame) SSHWayToSession(session Session) Way {
	if session.Start.InBlog() {
		return frame.listWay(session.Start)
	}
	return frame.SSH()
}

// listWay is the way a terminal reaches a list of the blog over ssh: as the user its path names.
func (frame Frame) listWay(list document.Page) Way {
	path := routes.Path(list, routes.FormatChosen)
	return frame.Way(sshCommand(frame.sshHost, routes.TerminalName(path)), frame.Words.SSHBlogGives)
}

// Way is the way a command reaches the site, giving what the words say: named by its program, the command's first
// word.
func (frame Frame) Way(command, gives string) Way {
	program, _, _ := strings.Cut(command, programEnd)
	return Way{Program: program, Command: frame.Copy(command), Gives: gives}
}
