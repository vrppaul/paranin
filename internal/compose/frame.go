package compose

import (
	"strconv"
	"strings"
	"time"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/routes"
)

// What parts a command's program from the words after it
const programEnd = " "

// OpenedPage is a page :e opens by a name, as a place of the command line, and whether Tab offers it.
type OpenedPage struct {
	Place   document.Place
	Offered bool
}

// Frame is what a face lays round the documents it draws in one language, on every page alike, in the site's words in
// it: the site's name, the language's tag, the language its pages are translated into, the name of the theme button,
// which is pressed while the page is dark, the locale Open Graph marks a page in, the words of the button that copies a
// command or a block of code, the way a terminal reaches the site over ssh, and the host it reaches, which a page's own
// ssh way names too (SSHWayTo), with what it gives of a post and of the blog, the blog's name, what reading a page in
// a terminal gives, whose command a face writes with the page's address, the words of the button that writes to the
// author, the word that plays a project's clip, the words of the line that folds a role's description, the page of each
// project that has one, in the profile's order, a place of every page's command line by its slug, and every page :e
// opens, in every language, by each name it reads, the projects' among them, the site's sessions, the labels of a
// post's facts, the words of its series and of the panes at its foot, the name of its outline, the words of the blog's
// list, how a day is written, the manual's own words, and the word in a widget's edge that says it runs.
type Frame struct {
	// SiteName is the name a search engine and a link preview show for the site: its person's, as plain text
	SiteName string
	// Language is the tag of the language of the frame's words, as BCP 47 writes it: "en"
	Language string
	// Translation is the language the frame's pages are translated into, as a page names it (document.Page), which a
	// host keys a frame by; document.Untranslated in the site's own
	Translation string
	DarkTheme   string
	// Locale is the locale Open Graph marks a page in, language_TERRITORY, as the language's words write it
	Locale       string
	CopyWords    CopyWords
	SSH          Way
	sshHost      string
	sshPostGives string
	sshBlogGives string
	BlogName     string
	ReadingGives string
	WriteTo      string
	// Play is the word on a project's clip that plays it
	Play string
	// Fold is the words of the line that folds a role's description away on the page
	Fold FoldWords
	// CheckAddress is the site's line on the page of an address of no page, the words round the host a face links to
	// the start
	CheckAddress document.Around
	Projects     []document.Place
	// Pages are every page :e opens, in every language, each once, so a face's :e opens the same pages whichever
	// language its page is in
	Pages        []OpenedPage
	Sessions     []Session
	PostLabels   PostLabels
	VersionWords VersionWords
	SeriesWords  SeriesWords
	PaneWords    PaneWords
	Contents     string
	ListWords    ListWords
	Days         DayWords
	Manual       ManualWords
	LiveWord     string
}

// DayWords write a day as a reader of their language reads it (DESIGN.md, Content): its number, its month's name as the
// language's words write it in a day, and its year, 21 Nov 2026.
type DayWords struct {
	words content.Words
}

// What parts a day's number, its month and its year
const dayJoint = " "

// Of is a day as its language writes it, in the zone the moment holds.
func (dayWords DayWords) Of(day time.Time) string {
	return strconv.Itoa(day.Day()) + dayJoint + dayWords.words.Month(day.Month()) + dayJoint + strconv.Itoa(day.Year())
}

// FoldWords are the words of the line under a role's points that folds its description away (DESIGN.md, Position).
type FoldWords struct {
	// Open is what the line says while the description stands open
	Open  string
	words content.Words
}

// Shut is what the line says while the description is folded away, naming the role's company.
func (foldWords FoldWords) Shut(company string) string {
	return foldWords.words.Phrase(content.PhraseReadMore, company)
}

// ManualWords are the manual's own words in a language: the section of the manual its pages stand in, and the names of
// the sections every page opens with and of the notes it ends with where it cites any, as man-pages(7) names them.
type ManualWords struct {
	Section     string
	Name        string
	Description string
	Notes       string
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

// Window is a window of the blog's session, as a face's foot line names it after tmux's: its name, and the page it
// shows.
type Window struct {
	Name string
	Page document.Page
}

// ListWords are the site's words a face lays round the blog's list in their language: its window, the way to it beside
// a post's other posts, the word before how it groups its posts, and the name of each grouping, by year and by series.
type ListWords struct {
	Window   string
	AllPosts string
	By       string
	Years    string
	Series   string
}

// PostLabels are the site's words a face labels a post's facts with: the version a reader reads, its series, the
// language it is read in, and its tags.
type PostLabels struct {
	Version  string
	Series   string
	Language string
	Tags     string
}

// VersionWords are the site's words of a post's versions as a face lists them (DESIGN.md, Pick): the title of the
// window that lists them, and what marks the current version and the version read.
type VersionWords struct {
	Title   string
	Current string
	Reading string
}

// State is where a version stands for its reader, as a face writes it beside the version's day: the current version,
// read or not; an older one read; nothing for any other.
func (versionWords VersionWords) State(version document.PostVersion) string {
	switch {
	case version.Current:
		return versionWords.Current
	case version.Read:
		return versionWords.Reading
	}
	return ""
}

// SeriesWords are the site's words a face writes a post's series in, each with the values the series gives it.
type SeriesWords struct {
	words content.Words
}

// PaneWords are the site's words of the panes at a post's foot: each side's in a series and outside one, the panes'
// heading outside a series, and the word before where the post is discussed.
type PaneWords struct {
	Parts      PaneSides
	Posts      PaneSides
	OtherPosts string
	Discuss    string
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

// CopyWords are the site's words for the button that copies a command or a block of code, which a face lays beside
// each it draws to copy.
type CopyWords struct {
	words content.Words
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

// frameOf is the frame of a site's pages in a blog's language, with the pages :e opens in every language.
func frameOf(snapshot *content.Snapshot, read blog, edited []OpenedPage) Frame {
	words := read.words
	copyWords := CopyWords{words: words}
	beforeHost, afterHost := words.Around(content.PhraseCheckAddress)
	return Frame{
		SiteName:     plainText(snapshot.Profile.Person.Name),
		Language:     words.Language(),
		Translation:  words.Translation(),
		DarkTheme:    words.Text(content.WordDarkTheme),
		Locale:       words.Text(content.WordLocale),
		CopyWords:    copyWords,
		SSH:          copyWords.Way(sshCommand(snapshot.Profile.Site.SSHHost, anyUser), words.Text(content.WordSSHGives)),
		sshHost:      snapshot.Profile.Site.SSHHost,
		sshPostGives: words.Text(content.WordSSHPostGives),
		sshBlogGives: words.Text(content.WordSSHBlogGives),
		BlogName:     words.Text(content.WordBlog),
		ReadingGives: words.Text(content.WordReadingGives),
		WriteTo:      words.Text(content.WordWriteTo),
		Play:         words.Text(content.WordPlay),
		Fold:         FoldWords{Open: words.Text(content.WordHide), words: words},
		CheckAddress: document.Around{Before: beforeHost, After: afterHost},
		Projects:     projectPlaces(snapshot.Profile.Projects.List),
		Pages:        edited,
		Sessions: []Session{
			{Name: snapshot.Profile.Site.BaseURL.Host(), Start: document.PageOf(document.PageResume)},
			{Name: words.Text(content.WordBlog), Start: document.PageOf(document.PageBlog).InLanguage(words.Translation())},
		},
		PostLabels: PostLabels{
			Version: words.Text(content.WordVersion), Series: words.Text(content.WordSeries), Language: words.Text(content.WordLanguage),
			Tags: words.Text(content.WordTags),
		},
		VersionWords: VersionWords{
			Title: words.Text(content.WordVersions), Current: words.Text(content.WordCurrent), Reading: words.Text(content.WordVersionRead),
		},
		SeriesWords: SeriesWords{words: words},
		PaneWords:   paneWords(words),
		Contents:    words.Text(content.WordContents),
		ListWords:   read.listWords(),
		Days:        DayWords{words: words},
		Manual: ManualWords{
			Section: words.Text(content.WordManualSection), Name: words.Text(content.WordManualName),
			Description: words.Text(content.WordManualDescription), Notes: words.Text(content.WordManualNotes),
		},
		LiveWord: words.Text(content.WordLive),
	}
}

// listWords are the site's words of the blog's list in the blog's language.
func (read blog) listWords() ListWords {
	words := read.words
	return ListWords{
		Window:   words.Text(content.WordListWindow),
		AllPosts: words.Text(content.WordAllPosts),
		By:       words.Text(content.WordBy),
		Years:    words.Text(content.WordYears),
		Series:   words.Text(content.WordSeriesGrouping),
	}
}

// Groupings are the ways the blog's list groups its posts in the words' language, by the language a page is translated
// into: by year, then by series.
func (listWords ListWords) Groupings(translation string) []Grouping {
	byYear, bySeries := document.PageOf(document.PageBlog).InLanguage(translation), document.PageOf(document.PageBlogSeries).InLanguage(translation)
	return []Grouping{{Words: listWords.Years, List: byYear}, {Words: listWords.Series, List: bySeries}}
}

// BlogWindows are the windows of the blog's session showing a list, and a post read beside it, PageNone where none
// is: the list first, by the site's word for its window, then the post by its slug.
func (listWords ListWords) BlogWindows(list, post document.Page) []Window {
	windows := []Window{{Name: listWords.Window, Page: list}}
	if post.Kind == document.PageNone {
		return windows
	}
	return append(windows, Window{Name: post.Slug, Page: post})
}

// paneWords are the words of the panes at a post's foot, in a language.
func paneWords(words content.Words) PaneWords {
	return PaneWords{
		Parts: PaneSides{
			Before: SideWords{Name: words.Text(content.WordPrevious), None: words.Text(content.WordFirstPart)},
			After:  SideWords{Name: words.Text(content.WordNext), None: words.Text(content.WordLastPart)},
		},
		Posts: PaneSides{
			Before: SideWords{Name: words.Text(content.WordOlder), None: words.Text(content.WordFirstPost)},
			After:  SideWords{Name: words.Text(content.WordNewer), None: words.Text(content.WordNewestPost)},
		},
		OtherPosts: words.Text(content.WordOtherPosts),
		Discuss:    words.Text(content.WordDiscuss),
	}
}

// PartOf is a part's place in its series, by its number and the count of the series' parts: "1 of 11".
func (seriesWords SeriesWords) PartOf(number, parts int) string {
	return seriesWords.words.Phrase(content.PhrasePartOf, strconv.Itoa(number), strconv.Itoa(parts))
}

// OtherParts is the heading of the panes at the foot of a part of a series, by the series' title.
func (seriesWords SeriesWords) OtherParts(title string) string {
	return seriesWords.words.Phrase(content.PhraseOtherParts, title)
}

// AllParts is the pick that lists every part of a series, by their count.
func (seriesWords SeriesWords) AllParts(parts int) string {
	return seriesWords.words.Count(content.CountAllParts, parts)
}

// Part is a part of a series by its number: "part 4".
func (seriesWords SeriesWords) Part(number int) string {
	return seriesWords.words.Phrase(content.PhrasePart, strconv.Itoa(number))
}

// PaneName is the name set into the top edge of a side of a post's foot holding a neighbour: the neighbour's part,
// where it is one of a series, "part 4"; else the side's own name, "older".
func (seriesWords SeriesWords) PaneName(side SideWords, neighbour *document.Neighbour) string {
	if neighbour != nil && neighbour.Part > 0 {
		return seriesWords.Part(neighbour.Part)
	}
	return side.Name
}

// State is where a part stands for the reader of the part read, as a face writes it beside the part's title: the part
// read, the part to read next, a part to come, and nothing for any other part out. exhaustive holds the switch to
// every state.
func (seriesWords SeriesWords) State(state document.PartState) string {
	switch state {
	case document.PartReading:
		return seriesWords.words.Text(content.WordReading)
	case document.PartNext:
		return seriesWords.words.Text(content.WordNext)
	case document.PartToCome:
		return seriesWords.words.Text(content.WordSoon)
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

// editedPages are the pages :e opens in every language, each once: each project's page, then each blog's pages, the
// site's own language's first.
func editedPages(snapshot *content.Snapshot, blogs []blog) []OpenedPage {
	pages := projectPages(projectPlaces(snapshot.Profile.Projects.List))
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
	for _, grouping := range read.listWords().Groupings(read.words.Translation()) {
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

// Of is a command with the words of the button that copies it: the word on it and the word it turns to, then its name
// and what the toast says, which both name the command.
func (copyWords CopyWords) Of(command string) Copyable {
	return Copyable{
		Text: command,
		Button: CopyButton{
			Copy:     copyWords.words.Text(content.WordCopy),
			Copied:   copyWords.words.Text(content.WordCopied),
			CopyName: copyWords.words.Phrase(content.PhraseCopyCommand, command),
			Toast:    copyWords.words.Phrase(content.PhraseCopiedCommand, command),
		},
	}
}

// CodeButton is the button that copies a block of code: the word on it and the word it turns to, as a command's; its
// name, which names the block by its number among a page's, counted from one, so a screen reader tells two apart; and
// what the toast says, which names the code by what it is, not by its lines.
func (copyWords CopyWords) CodeButton(number int) CopyButton {
	return CopyButton{
		Copy:     copyWords.words.Text(content.WordCopy),
		Copied:   copyWords.words.Text(content.WordCopied),
		CopyName: copyWords.words.Phrase(content.PhraseCopyCode, strconv.Itoa(number)),
		Toast:    copyWords.words.Text(content.WordCopiedCode),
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

// SSHCommandTo is the command a terminal reaches a page by over ssh. A page of the blog is reached as the user the
// session opens it for (D26), the name :e opens it by too (blogPages): a post's current version by its number, any
// other page of the blog by its path, each in its language's folder; a filtered list, which has no name of its own,
// by the list it filters. Any other page is reached by the site's own command, which opens the résumé.
func (frame Frame) SSHCommandTo(head document.Head) string {
	page := head.Page
	if !page.InBlog() {
		return sshCommand(frame.sshHost, anyUser)
	}
	page, _ = page.Unfiltered()
	path := routes.Path(page, routes.FormatChosen)
	if page.Kind == document.PagePost && page.Revision == "" {
		path = routes.NumberPath(page.Translation, head.Number)
	}
	return sshCommand(frame.sshHost, routes.TerminalName(path))
}

// SSHWayTo is the way a terminal reaches a page over ssh, by SSHCommandTo's command, giving what the page is: a post,
// the blog or, as the site's own command opens it, the résumé. exhaustive holds the switch to every kind of page.
func (frame Frame) SSHWayTo(head document.Head) Way {
	gives := frame.SSH.Gives
	switch head.Page.Kind {
	case document.PagePost:
		gives = frame.sshPostGives
	case document.PageBlog, document.PageBlogSeries:
		gives = frame.sshBlogGives
	case document.PageNone, document.PageResume, document.PageProject, document.PageIndex, document.PageHealth, document.PageSkills:
	}
	return frame.CopyWords.Way(frame.SSHCommandTo(head), gives)
}

// Way is the way a command reaches the site, giving what the words say: named by its program, the command's first
// word.
func (copyWords CopyWords) Way(command, gives string) Way {
	program, _, _ := strings.Cut(command, programEnd)
	return Way{Program: program, Command: copyWords.Of(command), Gives: gives}
}
