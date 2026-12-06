package html

import (
	"html"
	"slices"
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
	"github.com/vrppaul/paranin/internal/routes"
)

// The tags a test finds a page's parts by: its main part, its title in the head, a heading's first level, a link, a
// paragraph, a drawing and a script
const (
	mainTag      = "main"
	headTag      = "head"
	titleTag     = "title"
	topLevelTag  = "h1"
	linkTag      = "a"
	paragraphTag = "p"
	drawingTag   = "svg"
	scriptTag    = "script"
)

// The robots' line of a page no search engine indexes, the meta property that names its preview, and the relation
// of the address it is known by
const (
	robotsName        = "robots"
	noIndex           = "noindex"
	previewProperty   = "og:image"
	canonicalRelation = "canonical"
)

// The technology the fixture's experience is filtered by, the filtered tab's markdown, the tab it filters and its whole
// address
const (
	filteringTechnology = "docker"
	filteredMarkdown    = "/experience.md?technology=docker"
	experienceSlug      = "experience"
	experienceAddress   = "/experience"
)

// A filtered tab has no address of its own and no record, so no search engine indexes it nor any preview shows it;
// its markdown is the filtered tab's own.
func TestAFilteredTabIsIndexedByNone(test *testing.T) {
	root := parsedPage(test, filteredExperience(test))
	if robots := metaContentsOf(root, metaNameAttribute, robotsName); !slices.Equal(robots, []string{noIndex}) {
		test.Errorf("the filtered tab's robots' line says %q, want %q", robots, []string{noIndex})
	}
	if canonical := linkedFilesOf(root, canonicalRelation); len(canonical) != 0 {
		test.Errorf("the filtered tab is known by %q, want no address", canonical)
	}
	if previews := metaContentsOf(root, metaPropertyAttribute, previewProperty); len(previews) != 0 {
		test.Errorf("the filtered tab shows the previews %q, want none", previews)
	}
	if records := elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == scriptTag && attributeOf(node, typeAttribute) == linkedDataType
	}); len(records) != 0 {
		test.Errorf("the filtered tab carries %d records, want none", len(records))
	}
	want := []string{filteredMarkdown}
	if markdown := alternateAddressesOf(root, routes.MarkdownType); !slices.Equal(markdown, want) {
		test.Errorf("the filtered tab's markdown is %q, want %q", markdown, want)
	}
}

// A tab filtered by a technology marks that technology as the page shown wherever it names it, and no other, and
// leads back to the tab whole, every role on it.
func TestAFilteredTabMarksItsTechnologyAndLeadsBackToEveryRole(test *testing.T) {
	root := parsedPage(test, filteredExperience(test))
	filtering := elementsWhere(root, func(node *xhtml.Node) bool {
		return attributeOf(node, partAttribute) == technologyPart && attributeOf(node, technologyAttribute) == filteringTechnology
	})
	marked := elementsWhere(root, func(node *xhtml.Node) bool {
		return attributeOf(node, partAttribute) == technologyPart && attributeOf(node, currentAttribute) == currentPage
	})
	if len(filtering) == 0 || !slices.Equal(marked, filtering) {
		test.Errorf("the tab filtered by %q marks %q as shown, want each of its %d links to %q alone",
			filteringTechnology, attributesOf(marked, technologyAttribute), len(filtering), filteringTechnology)
	}
	if links := addressesOf(soleElement(test, elementsNamed(root, mainTag), mainTag)); !slices.Contains(links, experienceAddress) {
		test.Errorf("the filtered tab leads to %q, want %q among them", links, experienceAddress)
	}
}

// filteredExperience is the fixture's experience tab filtered by a technology, as the HTML face writes it.
func filteredExperience(test *testing.T) string {
	resume := composedOf(test, siteOnTheDay(fixtures.LoadedContent(test)).Pages, document.PageOf(document.PageResume))
	experience := document.PageOf(document.PageResume).InTab(experienceSlug)
	view := fixtures.DocumentOf(test, resume.Views, experience.FilteredBy(filteringTechnology))
	return fixtureWriter(test).View(resume.Document, view)
}

// Every phrase of a document's tabs as written, all but a fact or a point that is only a gap, reaches one of its pages,
// its opening's or a tab's, as HTML writes text: the facts a browser shows are the facts the written tabs hold.
func TestEveryPhraseReachesThePage(test *testing.T) {
	for _, composed := range siteOnTheDay(fixtures.LoadedContent(test)).Pages {
		pages := fixtureWriter(test).Page(composed.Document, composed.Record, "")
		for _, tab := range document.TabsOf(composed.Document).Rest {
			pages += fixtureWriter(test).Page(composed.Document, composed.Record, tab.Slug)
		}
		written := document.Document{Head: composed.Document.Head, Blocks: document.WrittenBlocks(composed.Document.Blocks)}
		for _, phrase := range fixtures.TabPhrases(written) {
			if !strings.Contains(pages, html.EscapeString(phrase)) {
				test.Errorf("the pages of %+v hold no %q", composed.Document.Head.Page, phrase)
			}
		}
	}
}

// A page shows one tab of its document, as the TUI does: at its own address its opening, the résumé's first screen
// alone, another page's head and the blocks before its first section; at a tab's address that tab alone, titled by
// its title and its page's, the address it is known by and its markdown the tab's own.
func TestAPageShowsOneTabOfItsDocument(test *testing.T) {
	pages := siteOnTheDay(fixtures.LoadedContent(test)).Pages
	resume := composedOf(test, pages, document.PageOf(document.PageResume))
	project := composedOf(test, pages, projectPage("tidy-tool"))
	writer := fixtureWriter(test)
	const (
		// the fixture's person, the line of the résumé's first screen, of its first section, which stands on no page,
		// and of its experience
		person     = "Mira Example"
		headline   = "Builds small tools that last."
		summary    = "Writes software for people who read it."
		experience = "Wrote the first parser"
		// the fixture's project, a line of what gets it, and of its section Why
		projectName = "tidy-tool"
		details     = "go install example.test/tidy@latest"
		why         = "Files were untidy."
	)
	cases := []struct {
		name     string
		page     string
		title    []string
		known    []string
		markdown []string
		holds    []string
		lacks    []string
	}{
		{
			name: "the résumé's opening", page: writer.Page(resume.Document, resume.Record, ""), title: []string{person},
			known: []string{"https://example.test/"}, markdown: []string{"/index.md"},
			holds: []string{headline}, lacks: []string{summary, experience},
		},
		{
			name: "a tab of the résumé", page: writer.Page(resume.Document, resume.Record, experienceSlug),
			title: []string{"Experience", person}, known: []string{"https://example.test/experience"},
			markdown: []string{"/experience.md"}, holds: []string{experience}, lacks: []string{headline, summary},
		},
		{
			name: "a project's page, its sections on it", page: writer.Page(project.Document, project.Record, ""),
			title: []string{projectName}, known: []string{"https://example.test/projects/tidy-tool"},
			markdown: []string{"/projects/tidy-tool.md"}, holds: []string{details, why}, lacks: nil,
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			root := parsedPage(test, testCase.page)
			title := pageTitle(test, root)
			for _, named := range testCase.title {
				if !strings.Contains(title, named) {
					test.Errorf("the page is titled %q, want %q in it", title, named)
				}
			}
			if known := linkedFilesOf(root, canonicalRelation); !slices.Equal(known, testCase.known) {
				test.Errorf("the page is known by %q, want %q", known, testCase.known)
			}
			if markdown := alternateAddressesOf(root, routes.MarkdownType); !slices.Equal(markdown, testCase.markdown) {
				test.Errorf("the page's markdown is %q, want %q", markdown, testCase.markdown)
			}
			shown := textContent(soleElement(test, elementsNamed(root, mainTag), mainTag))
			for _, want := range testCase.holds {
				if !strings.Contains(shown, want) {
					test.Errorf("the page shows %q, want %q in it", shown, want)
				}
			}
			for _, unwanted := range testCase.lacks {
				if strings.Contains(shown, unwanted) {
					test.Errorf("the page shows %q, want no %q in it", shown, unwanted)
				}
			}
		})
	}
}

// The level before a page's title, where a page's headings start from, and the most an outline steps down at a time
const (
	levelAboveTitle = 0
	levelStep       = 1
)

// outlineLevels are the heading elements' tags with their levels, as a screen reader lists them.
func outlineLevels() map[string]int {
	return map[string]int{"h1": 1, "h2": 2, "h3": 3, "h4": 4, "h5": 5, "h6": 6}
}

// A page reads as an outline, as a screen reader lists its headings: its title the h1, and each heading after it at
// most one level below the one before it. Every page the face writes for the fixture's site is held to it.
func TestEveryPageStepsDownItsHeadingsOneLevelAtATime(test *testing.T) {
	levels := outlineLevels()
	for _, page := range everyWrittenPage(test) {
		test.Run(page.name, func(test *testing.T) {
			run := []string{}
			previous := levelAboveTitle
			for _, heading := range elementsWhere(parsedPage(test, page.markup), func(node *xhtml.Node) bool {
				return levels[node.Data] > levelAboveTitle
			}) {
				level := levels[heading.Data]
				run = append(run, heading.Data)
				if level > previous+levelStep {
					test.Errorf("the headings run %q: an h%d after an h%d, want at most an h%d", run, level, previous, previous+levelStep)
				}
				previous = level
			}
		})
	}
}

// writtenPage is a page the HTML face writes, named by its path.
type writtenPage struct {
	name   string
	markup string
}

// everyWrittenPage is every page the HTML face writes for the fixture's site: the résumé's and each project's opening
// and tabs, the contact page with its form asked, and in each language the privacy page, the blog's posts, their older
// versions, its lists, filtered or not, and the page of an address the site has none at.
func everyWrittenPage(test *testing.T) []writtenPage {
	snapshot := fixtures.LoadedContent(test)
	site := siteOnTheDay(snapshot)
	writer := fixtureWriter(test)
	pages := []writtenPage{}
	for _, composed := range site.Pages {
		opening := composed.Document.Head.Page
		pages = append(pages, writtenPage{name: routes.Path(opening, routes.FormatChosen), markup: writer.Page(composed.Document, composed.Record, "")})
		for _, tab := range document.TabsOf(composed.Document).Rest {
			shown := opening
			shown.Tab = tab.Slug
			pages = append(pages, writtenPage{name: routes.Path(shown, routes.FormatChosen), markup: writer.Page(composed.Document, composed.Record, tab.Slug)})
		}
	}
	contact := site.Contact.Document.Head.Page
	pages = append(pages, writtenPage{name: routes.Path(contact, routes.FormatChosen), markup: writer.ContactPage(site.Contact).For(FormAsked{})})
	for _, blog := range slices.Concat([]compose.Blog{site.Own}, site.Translations) {
		pages = append(pages, languagePages(test, snapshot, blog, site.Privacy[blog.Frame.Words.Translation()].Document)...)
	}
	return pages
}

// The path asked for where the site has no page, and the status its page names
const (
	missingPath   = "/nothing"
	missingStatus = "404 Not Found"
)

// languagePages are the pages the HTML face writes in one language, in the blog's frame: the privacy page, the blog's
// posts, their older versions, its lists, filtered or not, and the page of an address the site has none at.
func languagePages(test *testing.T, snapshot *content.Snapshot, blog compose.Blog, privacy document.Document) []writtenPage {
	build := fixtures.LoadedBuild(test)
	writer := NewPageWriter(fixtures.Site(snapshot), build, fixtures.LoadedDrawn(test), blog.Frame, fixturesite.Day())
	pages := []writtenPage{{name: routes.Path(privacy.Head.Page, routes.FormatChosen), markup: writer.Notice(privacy)}}
	for _, post := range blog.Posts {
		pages = append(pages, writtenPage{name: routes.Path(post.Document.Head.Page, routes.FormatChosen), markup: writer.Post(post.Document, post.Post, post.Record)})
	}
	for _, older := range blog.Versions {
		pages = append(pages, writtenPage{name: routes.Path(older.Document.Head.Page, routes.FormatChosen), markup: writer.Post(older.Document, older.Kind, nil)})
	}
	for _, list := range slices.Concat(blog.Lists, blog.Filtered) {
		pages = append(pages, writtenPage{name: routes.Path(list.Document.Head.Page, routes.FormatChosen), markup: writer.List(list.Document, list.Kind)})
	}
	missing := NewNotFound(fixtures.Site(snapshot), missingStatus, build, blog.Frame).For(missingPath)
	return append(pages, writtenPage{name: missingStatus + " in " + blog.Frame.Words.Tag(), markup: missing})
}

// Every page is titled by one rule, its name then the person's, the site's mark between them: the résumé by the
// person's name and the job their title names first, a tab of the résumé, a project and a post by their own names, the
// blog's lists by the blog's name in a title, grouped or filtered, in the list's language, and the contact page by its
// name in a title, each name as the content and its catalogues write it.
func TestEveryPageIsTitledByOneRule(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	own, translated := snapshot.Own.Words, snapshot.Translations[0]
	person := snapshot.Profile.Person.Name
	const (
		project = "tidy-tool"
		post    = "reading-slowly"
		tag     = "reading"
	)
	names := map[string]string{
		"/experience":          own.Experience,
		"/projects/" + project: projectNamed(test, snapshot.Profile.Projects.List, project),
		"/blog/" + post:        postTitled(test, snapshot.Own.Posts, post),
		"/ru/blog/" + post:     postTitled(test, translated.Posts, post),
		"/blog":                own.BlogTitle,
		"/blog/series":         own.GroupedList.Fill(own.BlogTitle, own.SeriesGrouping),
		"/ru/blog":             translated.Words.BlogTitle,
		"/blog?tag=" + tag:     own.BlogTitle + document.PartMark + own.TagFilter.Fill(tag),
		"/contact":             own.ContactPageTitle,
	}
	want := map[string]string{"/": person + document.PartMark + snapshot.Profile.Person.Title[0]}
	for path, name := range names {
		want[path] = name + document.PartMark + person
	}
	titled := map[string]string{}
	for _, page := range everyWrittenPage(test) {
		titled[page.name] = pageTitle(test, parsedPage(test, page.markup))
	}
	for path, title := range want {
		if titled[path] != title {
			test.Errorf("the page %s is titled %q, want %q", path, titled[path], title)
		}
	}
}

// projectNamed is the name of the project of a slug among projects; the test stops where none has it.
func projectNamed(test *testing.T, projects []content.Project, slug string) string {
	test.Helper()
	index := slices.IndexFunc(projects, func(project content.Project) bool { return project.Slug == slug })
	if index < 0 {
		test.Fatalf("no project is named by the slug %q", slug)
	}
	return projects[index].Name
}

// postTitled is the title of the post of a slug among posts; the test stops where none has it.
func postTitled(test *testing.T, posts []content.Post, slug string) string {
	test.Helper()
	index := slices.IndexFunc(posts, func(post content.Post) bool { return post.Slug == slug })
	if index < 0 {
		test.Fatalf("no post is named by the slug %q", slug)
	}
	return posts[index].Title
}

// A link whose target has no address, as one to no page has none, reads as its words, never as a link to nowhere.
func TestALinkWithNoAddressReadsAsItsWords(test *testing.T) {
	const words = "the page"
	nowhere := document.Link{Target: document.PageOf(document.PageNone), Spans: textOf(words)}
	composed := document.Document{
		Head:   fixtures.HeadOf(document.PageOf(document.PageNone), nil),
		Blocks: []document.Block{document.Paragraph{Spans: []document.Span{nowhere}}},
	}
	root := parsedPage(test, fixtureWriter(test).Page(composed, blankPerson(), ""))
	paragraph := soleElement(test, elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == paragraphTag && textContent(node) == words
	}), "a paragraph of "+words)
	if links := elementsNamed(paragraph, linkTag); len(links) != 0 {
		test.Errorf("the words %q stand as %d links, want none", words, len(links))
	}
}

// A page is headed by one h1, named by the words of its title, the tab's where it shows a tab, on the résumé as on any
// other page, whether its title stands in block letters, a drawing a screen reader skips, or as its words.
func TestAPageIsHeadedByItsTitleNamedByItsWords(test *testing.T) {
	resume := document.PageOf(document.PageResume)
	cases := []struct {
		name   string
		page   document.Page
		title  []document.Span
		blocks []document.Block
		shown  string
		want   string
	}{
		{name: "the résumé's name", page: resume, title: textOf("Ada Lovelace"), blocks: nil, shown: "", want: "Ada Lovelace"},
		{
			name: "a project's name", page: projectPage("tidy"),
			title: textOf("Tidy"), blocks: nil, shown: "", want: "Tidy",
		},
		{
			name: "a title of a letter no font draws", page: projectPage("cafe"),
			title: textOf("Café"), blocks: nil, shown: "", want: "Café",
		},
		{
			name: "a tab of the résumé", page: resume, title: nil,
			blocks: []document.Block{emptySection("Work")}, shown: document.SlugOf("Work"), want: "Work",
		},
		{
			name: "a tab of another page", page: document.PageOf(document.PageIndex), title: nil,
			blocks: []document.Block{emptySection("Usage")}, shown: document.SlugOf("Usage"), want: "Usage",
		},
		{
			name: "a tab of a letter no font draws", page: document.PageOf(document.PageIndex), title: nil,
			blocks: []document.Block{emptySection("Café")}, shown: document.SlugOf("Café"), want: "Café",
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			composed := document.Document{Head: fixtures.HeadOf(testCase.page, testCase.title), Blocks: testCase.blocks}
			root := parsedPage(test, fixtureWriter(test).Page(composed, blankPerson(), testCase.shown))
			heading := soleElement(test, elementsNamed(root, topLevelTag), topLevelTag)
			if name := accessibleNameOf(heading); name != testCase.want {
				test.Errorf("the page's h1 is named %q, want %q", name, testCase.want)
			}
			// the words are the heading's own text, which a search engine reads as it reads no label
			if label := attributeOf(heading, labelAttribute); label != "" || !strings.Contains(textContent(heading), testCase.want) {
				test.Errorf("the page's h1 is labelled %q and holds the text %q, want no label and its words %q as text", label,
					textContent(heading), testCase.want)
			}
			if read := elementsWhere(heading, func(node *xhtml.Node) bool {
				return node.Data == drawingTag && attributeOf(node, hiddenAttribute) != hiddenToReader
			}); len(read) != 0 {
				test.Errorf("the h1 named %q holds %d drawings a screen reader reads, want none", testCase.want, len(read))
			}
		})
	}
}

// offeredPlace is a place the command line goes to, as the page offers it to the script: what it is, its name, the
// address it leads to, whether it is the page shown, and whether :e opens it.
type offeredPlace struct {
	kind    document.PlaceKind
	name    string
	address string
	current bool
	edited  bool
}

// offeredPlacesOf are the places a page's command line goes to, in the order it offers them.
func offeredPlacesOf(root *xhtml.Node) []offeredPlace {
	places := []offeredPlace{}
	for _, element := range partsNamed(root, placePart) {
		places = append(places, offeredPlace{
			kind:    document.PlaceKind(attributeOf(element, placeAttribute)),
			name:    attributeOf(element, nameAttribute),
			address: attributeOf(element, placeAddressAttribute),
			current: hasAttribute(element, placeCurrentAttribute),
			edited:  hasAttribute(element, placeEditedAttribute),
		})
	}
	return places
}

// offeredFolder is a blog's folder :e opens a post of by its name, as the page offers it to the script.
type offeredFolder struct {
	name    string
	address string
}

// offeredFoldersOf are the folders a page's command line opens a post in, in the order it offers them.
func offeredFoldersOf(root *xhtml.Node) []offeredFolder {
	folders := []offeredFolder{}
	for _, element := range partsNamed(root, folderPart) {
		folders = append(folders, offeredFolder{name: attributeOf(element, nameAttribute), address: attributeOf(element, placeAddressAttribute)})
	}
	return folders
}

// blogFolders are the fixture blog's folders in each of its languages, which every page's command line opens.
func blogFolders() []offeredFolder {
	return []offeredFolder{{name: "blog/", address: "/blog/"}, {name: "ru/blog/", address: "/ru/blog/"}}
}

// footParts are the parts of the foot line the site's script runs on every page: the switch of the vim keys, the
// command line they open and the theme button.
func footParts() []string {
	return []string{vimKeysPart, commandLinePart, themePart}
}

// framedPages are pages of every kind the foot line ends, as the HTML face writes them for the fixture's site.
type framedPages struct {
	resumeOpening string
	resumeTab     string
	filteredTab   string
	project       string
	contact       string
	privacy       string
	missing       string
	post          string
	blogByYear    string
	blogBySeries  string
}

// framedPagesOf writes a page of every kind the foot line ends, of the fixture's site.
func framedPagesOf(test *testing.T) framedPages {
	snapshot := fixtures.LoadedContent(test)
	site := siteOnTheDay(snapshot)
	writer := fixtureWriter(test)
	resume := composedOf(test, site.Pages, document.PageOf(document.PageResume))
	project := composedOf(test, site.Pages, projectPage("tidy-tool"))
	post := fixturePost(test)
	lists := site.Own.Lists
	return framedPages{
		resumeOpening: writer.Page(resume.Document, resume.Record, ""),
		resumeTab:     writer.Page(resume.Document, resume.Record, experienceSlug),
		filteredTab:   filteredExperience(test),
		project:       writer.Page(project.Document, project.Record, ""),
		contact:       writer.ContactPage(site.Contact).For(FormAsked{}),
		privacy:       writer.Notice(site.Privacy[document.Untranslated].Document),
		missing:       NewNotFound(fixtures.Site(snapshot), missingStatus, fixtures.LoadedBuild(test), site.Own.Frame).For(missingPath),
		post:          writer.Post(post.Document, post.Post, post.Record),
		blogByYear:    listOf(test, writer, fixtures.DocumentOf(test, compose.DocumentsOf(lists), document.PageOf(document.PageBlog))),
		blogBySeries:  listOf(test, writer, fixtures.DocumentOf(test, compose.DocumentsOf(lists), document.PageOf(document.PageBlogSeries))),
	}
}

// Where an address of another site begins: every address of the site's own is a path, a mailbox's begins with its
// scheme
const anotherSitePrefix = "https://"

// addressesWhere are the addresses of the links that hold.
func addressesWhere(links []*xhtml.Node, holds func(*xhtml.Node) bool) []string {
	addresses := []string{}
	for _, link := range links {
		if holds(link) {
			addresses = append(addresses, attributeOf(link, hrefAttribute))
		}
	}
	return addresses
}

// A link to another site opens in a new tab with no handle on the page, and no other link does.
func TestOnlyALinkToAnotherSiteOpensInANewTab(test *testing.T) {
	pages := framedPagesOf(test)
	cases := []struct {
		name string
		page string
	}{
		{name: "the résumé", page: pages.resumeOpening},
		{name: "a project", page: pages.project},
		{name: "the contact page", page: pages.contact},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			links := elementsNamed(parsedPage(test, testCase.page), linkTag)
			external := addressesWhere(links, func(link *xhtml.Node) bool {
				return strings.HasPrefix(attributeOf(link, hrefAttribute), anotherSitePrefix)
			})
			newTab := addressesWhere(links, func(link *xhtml.Node) bool { return attributeOf(link, targetAttribute) == newTabTarget })
			noOpener := addressesWhere(links, func(link *xhtml.Node) bool {
				return slices.Contains(strings.Fields(attributeOf(link, relationAttribute)), noOpenerRelation)
			})
			if !slices.Equal(newTab, external) || !slices.Equal(noOpener, external) {
				test.Errorf("the links to another site are %q, those opened in a new tab %q, those with no opener %q", external, newTab, noOpener)
			}
		})
	}
}

// A project's clip is its still and the words under it, both leading to where the recording plays.
func TestAProjectsClipLeadsToWhereTheRecordingPlays(test *testing.T) {
	const readme = "https://github.test/mira/tidy#readme"
	page := parsedPage(test, framedPagesOf(test).project)
	led := addressesWhere(elementsNamed(page, linkTag), func(link *xhtml.Node) bool { return attributeOf(link, hrefAttribute) == readme })
	if want := []string{readme, readme}; !slices.Equal(led, want) {
		test.Errorf("the project's page leads to %q by %d links, want the still's and the words'", readme, len(led))
	}
}

// Every page ends with the foot line, the page of no page among them: the sessions, the site's leading to where it
// begins and the blog's to its list; the document's tabs as windows, each leading to its page, the one shown the
// current page, on the blog's pages its list the first window and a post the second; the markdown of the tab shown,
// unfiltered, the résumé's where a page has none, then the CV and the privacy page; the programs that read the site in
// a terminal, each opening its hint, which holds its command whole, the page's own over ssh and the tab's over curl,
// the résumé's where there is none; the switch of the vim keys, the command line they open and the theme button.
func TestEveryPageEndsWithTheFootLine(test *testing.T) {
	pages := framedPagesOf(test)
	const (
		resumeSSH     = "ssh example.test"
		resumeCurl    = "curl https://example.test/"
		printedCVPath = "/cv.pdf"
		privacyPath   = "/privacy"
	)
	cases := []struct {
		name     string
		page     string
		links    []string
		current  []string
		commands []string
	}{
		{
			name: "the résumé's opening", page: pages.resumeOpening,
			links: []string{"/", "/blog", "/", "/experience", "/projects", "/index.md", printedCVPath, privacyPath}, current: []string{"/"},
			commands: []string{resumeSSH, resumeCurl},
		},
		{
			name: "a tab of the résumé", page: pages.resumeTab,
			links: []string{"/", "/blog", "/", "/experience", "/projects", "/experience.md", printedCVPath, privacyPath}, current: []string{"/experience"},
			commands: []string{resumeSSH, "curl https://example.test/experience"},
		},
		{
			name: "a tab of the résumé filtered", page: pages.filteredTab,
			links: []string{"/", "/blog", "/", "/experience", "/projects", "/experience.md", printedCVPath, privacyPath}, current: []string{"/experience"},
			commands: []string{resumeSSH, "curl https://example.test/experience"},
		},
		{
			name: "a project's page", page: pages.project,
			links: []string{"/", "/blog", "/projects/tidy-tool", "/projects/tidy-tool.md", printedCVPath, privacyPath}, current: []string{"/projects/tidy-tool"},
			commands: []string{resumeSSH, "curl https://example.test/projects/tidy-tool"},
		},
		{
			name: "the contact page", page: pages.contact,
			links: []string{"/", "/blog", "/contact", "/contact.md", printedCVPath, privacyPath}, current: []string{"/contact"},
			commands: []string{resumeSSH, "curl https://example.test/contact"},
		},
		{
			name: "the privacy page", page: pages.privacy,
			links: []string{"/", "/blog", privacyPath, "/privacy.md", printedCVPath, privacyPath}, current: []string{privacyPath},
			commands: []string{resumeSSH, "curl https://example.test/privacy"},
		},
		{
			name: "the page of no page", page: pages.missing,
			links: []string{"/", "/blog", "/index.md", printedCVPath, privacyPath}, current: []string{}, commands: []string{resumeSSH, resumeCurl},
		},
		{
			name: "a post's page", page: pages.post,
			links:    []string{"/", "/blog", "/blog", "/blog/reading-slowly", "/blog/reading-slowly.md", printedCVPath, privacyPath},
			current:  []string{"/blog/reading-slowly"},
			commands: []string{"ssh blog/1@example.test", "curl https://example.test/blog/reading-slowly"},
		},
		{
			name: "the blog's list by year", page: pages.blogByYear,
			links: []string{"/", "/blog", "/blog", "/blog.md", printedCVPath, privacyPath}, current: []string{"/blog"},
			commands: []string{"ssh blog@example.test", "curl https://example.test/blog"},
		},
		{
			name: "the blog's list by series", page: pages.blogBySeries,
			links: []string{"/", "/blog", "/blog/series", "/blog/series.md", printedCVPath, privacyPath}, current: []string{"/blog/series"},
			commands: []string{"ssh blog/series@example.test", "curl https://example.test/blog/series"},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			root := parsedPage(test, testCase.page)
			foot := soleElement(test, partsNamed(root, footPart), footPart)
			if links := addressesOf(foot); !slices.Equal(links, testCase.links) {
				test.Errorf("the foot line leads to %q, want %q", links, testCase.links)
			}
			current := attributesOf(elementsWhere(foot, func(node *xhtml.Node) bool {
				return node.Data == linkTag && attributeOf(node, currentAttribute) == currentPage
			}), hrefAttribute)
			if !slices.Equal(current, testCase.current) {
				test.Errorf("the foot line marks %q as the page shown, want %q", current, testCase.current)
			}
			commands := []string{}
			for _, words := range partsNamed(foot, commandWordsPart) {
				commands = append(commands, textContent(words))
			}
			if !slices.Equal(commands, testCase.commands) {
				test.Errorf("the foot line's hints hold the commands %q, want %q", commands, testCase.commands)
			}
			for _, opener := range elementsWhere(foot, func(node *xhtml.Node) bool { return hasAttribute(node, opensAttribute) }) {
				target := attributeOf(opener, opensAttribute)
				if opened := elementsWhere(root, func(node *xhtml.Node) bool {
					return attributeOf(node, idAttribute) == target && hasAttribute(node, popoverAttribute)
				}); len(opened) != 1 {
					test.Errorf("a button of the foot line opens %q, which %d popovers are, want one", target, len(opened))
				}
			}
			for _, part := range footParts() {
				if found := partsNamed(foot, part); len(found) != 1 {
					test.Errorf("the foot line holds %d of the part %q, want one", len(found), part)
				}
			}
		})
	}
}

// The command line over the foot line goes to places by name: the document's tabs, the one shown among them, then the
// page's own places, a post's headings and the posts and series of the blog's list, then the page of each project
// that has one, by its slug, shown where its opening is; and the pages its :e opens, the projects' and the blog's
// lists in every language, the one shown among them, the blog's posts on its own pages alone, and the blog's folder
// in each language, where :e opens any other. A screen reader reads its field as a box that offers a list.
func TestTheCommandLineGoesToThePagesPlaces(test *testing.T) {
	pages := framedPagesOf(test)
	const (
		// the field's role, a box that offers a list
		comboBox = "combobox"
		// the project with no page, the post, and sections of the résumé's opening, none of which is a place of it
		noPageProject = "other-tool"
		blogPost      = "blog/reading-slowly"
		skills        = "skills"
		contact       = "contact"
	)
	tidyTool := offeredPlace{kind: document.PlaceProject, name: "tidy-tool", address: "/projects/tidy-tool", current: false, edited: false}
	tidyToolEdited := offeredPlace{kind: document.PlaceProject, name: "tidy-tool", address: "/projects/tidy-tool", current: false, edited: true}
	seriesList := offeredPlace{kind: document.PlaceList, name: "blog/series", address: "/blog/series", current: false, edited: true}
	russianList := offeredPlace{kind: document.PlaceList, name: "ru/blog", address: "/ru/blog", current: false, edited: true}
	readingSeries := offeredPlace{kind: document.PlaceSeries, name: "reading", address: "/blog/series#reading", current: false, edited: false}
	cases := []struct {
		name   string
		page   string
		places []offeredPlace
		absent []string
	}{
		{
			name: "the résumé's opening", page: pages.resumeOpening,
			places: []offeredPlace{
				{kind: document.PlaceTab, name: "about", address: "/", current: true, edited: false},
				{kind: document.PlaceTab, name: "projects", address: "/projects", current: false, edited: false},
				tidyTool, tidyToolEdited, seriesList, russianList,
			},
			absent: []string{noPageProject, blogPost, skills, contact},
		},
		{
			name: "a tab of the résumé", page: pages.resumeTab,
			places: []offeredPlace{
				{kind: document.PlaceTab, name: "about", address: "/", current: false, edited: false},
				{kind: document.PlaceTab, name: "experience", address: "/experience", current: true, edited: false},
			},
			absent: []string{},
		},
		{
			name: "a project's page", page: pages.project,
			places: []offeredPlace{
				{kind: document.PlaceTab, name: "tidy-tool", address: "/projects/tidy-tool", current: true, edited: false},
				{kind: document.PlaceProject, name: "tidy-tool", address: "/projects/tidy-tool", current: true, edited: true},
			},
			absent: []string{},
		},
		{
			name: "the page of no page", page: pages.missing,
			places: []offeredPlace{tidyTool, seriesList, russianList}, absent: []string{"about", "experience", "projects"},
		},
		{
			name: "a post's page", page: pages.post,
			places: []offeredPlace{
				{kind: document.PlaceTab, name: "posts", address: "/blog", current: false, edited: false},
				{kind: document.PlaceTab, name: "reading-slowly", address: "/blog/reading-slowly", current: true, edited: false},
				{
					kind: document.PlaceHeading, name: "in-a-terminal", address: "/blog/reading-slowly#in-a-terminal",
					current: false, edited: false,
				},
				tidyTool, seriesList, russianList,
				{kind: document.PlacePost, name: blogPost, address: "/blog/reading-slowly", current: true, edited: true},
			},
			absent: []string{},
		},
		{
			name: "the blog's list by year", page: pages.blogByYear,
			places: []offeredPlace{
				{kind: document.PlaceTab, name: "posts", address: "/blog", current: true, edited: false},
				{kind: document.PlacePost, name: "reading-slowly", address: "/blog/reading-slowly", current: false, edited: false},
				readingSeries, tidyTool,
				{kind: document.PlaceList, name: "blog", address: "/blog", current: true, edited: true},
				{kind: document.PlacePost, name: blogPost, address: "/blog/reading-slowly", current: false, edited: true},
			},
			absent: []string{},
		},
		{
			name: "the blog's list by series", page: pages.blogBySeries,
			places: []offeredPlace{
				{kind: document.PlaceTab, name: "posts", address: "/blog/series", current: true, edited: false},
				readingSeries,
				{kind: document.PlaceList, name: "blog/series", address: "/blog/series", current: true, edited: true},
			},
			absent: []string{},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			root := parsedPage(test, testCase.page)
			places := offeredPlacesOf(root)
			for _, want := range testCase.places {
				if !slices.Contains(places, want) {
					test.Errorf("the command line goes to %+v, want %+v among them", places, want)
				}
			}
			for _, unwanted := range testCase.absent {
				if named := attributesOf(elementsWhere(root, func(node *xhtml.Node) bool {
					return hasAttribute(node, placeAttribute) && attributeOf(node, nameAttribute) == unwanted
				}), placeAttribute); len(named) != 0 {
					test.Errorf("the command line goes to %q as the places %q, want none", unwanted, named)
				}
			}
			if folders := offeredFoldersOf(root); !slices.Equal(folders, blogFolders()) {
				test.Errorf("the command line opens posts in the folders %+v, want %+v", folders, blogFolders())
			}
			roles := attributesOf(partsNamed(root, commandFieldPart), roleAttribute)
			if !slices.Equal(roles, []string{comboBox}) {
				test.Errorf("the command line's fields read as %q, want %q", roles, []string{comboBox})
			}
		})
	}
}

// projectPage is the page of a project by its slug, at its opening.
func projectPage(slug string) document.Page {
	return document.Page{Kind: document.PageProject, Slug: slug, Tab: "", Filter: "", Revision: "", Translation: document.Untranslated}
}
