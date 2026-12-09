package html

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	xhtml "golang.org/x/net/html"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
	"github.com/vrppaul/paranin/internal/routes"
)

// The tags a test finds a post's parts by: the page's root, a link of its head to another file, a post's head and its
// panes' foot, a button, a section of its article and the heading's level that opens one at its top, a list of points,
// the aside beside a line that holds its notes, a raised note's number, and a picture
const (
	postRootTag       = "html"
	postFileLinkTag   = "link"
	postHeadTag       = "header"
	postFootTag       = "footer"
	postButtonTag     = "button"
	postSectionTag    = "section"
	postTopHeadingTag = "h2"
	postPointsTag     = "ul"
	postAsideTag      = "aside"
	postCitationTag   = "sup"
	postPictureTag    = "img"
	postLinkTag       = "a"
)

// The attributes a test reads a post by beyond the page's: the words a picture stands for, the language a link leads
// to the page in, and what a button does to the window it names, with the action that only closes it
const (
	postAltAttribute          = "alt"
	postHrefAttribute         = "href"
	postLanguageAttribute     = "hreflang"
	postWindowActionAttribute = "popovertargetaction"
	postClosingAction         = "hide"
)

// The role a post's list reads as to a screen reader, whatever its stylesheet draws
const postListRole = "list"

// The days of the fixture post's versions, the current one and the older, as a page's moment writes them
const (
	postCurrentDay = "2026-11-12"
	postOlderDay   = "2026-11-10"
)

// The fixture post's slug, its address, its older version's and its translation's
const (
	postSlug               = "reading-slowly"
	postAddress            = "/blog/reading-slowly"
	postOlderAddress       = "/blog/reading-slowly/2026-11-10"
	postTranslationAddress = "/ru/blog/reading-slowly"
)

// The language the fixture's blog is translated into, its one translation
const postTranslationLanguage = "ru"

// The schema.org kind of a post's record, as a crawler reads it
const postRecordKind = "BlogPosting"

// postWritten is a page of a post the HTML face writes, named for a test's case, with the document it is written from.
type postWritten struct {
	name     string
	composed document.Document
	markup   string
}

// postTranslated is the fixture's blog in its one translation and the writer of its pages, in its frame.
type postTranslated struct {
	blog   compose.Blog
	writer PageWriter
}

// postTranslatedBlog is the fixture's blog translated, as the HTML face writes it in the translation's frame.
func postTranslatedBlog(test *testing.T) postTranslated {
	snapshot := fixtures.LoadedContent(test)
	// the fixture is translated into Russian alone
	blog := siteOnTheDay(snapshot).Translations[0]
	writer := NewPageWriter(fixtures.Site(snapshot), fixtures.LoadedBuild(test), fixtures.LoadedDrawn(test), blog.Frame, fixturesite.Day())
	return postTranslated{blog: blog, writer: writer}
}

// postOlderVersion is the fixture post's older version as compose makes it.
func postOlderVersion(test *testing.T) document.Document {
	versions := siteOnTheDay(fixtures.LoadedContent(test)).Own.Versions
	return fixtures.DocumentOf(test, compose.DocumentsOf(versions), document.PostPage(postSlug).OlderVersion(postOlderDay))
}

// postTranslation is the fixture post's translation as its blog's writer writes it, with its document.
func postTranslation(test *testing.T) postWritten {
	translated := postTranslatedBlog(test)
	post := composedPostOf(test, translated.blog.Posts, document.PostPage(postSlug).InLanguage(postTranslationLanguage))
	return postWritten{name: "its translation", composed: post.Document, markup: translated.writer.Post(post.Document, post.Post, post.Record)}
}

// postWrittenForms are a post in every form the HTML face writes one: the fixture's post, its older version, its
// translation, and a part of a series a test builds by hand.
func postWrittenForms(test *testing.T) []postWritten {
	writer := fixtureWriter(test)
	post, older, part := fixturePost(test), postOlderVersion(test), seriesPost(emptySection("More"))
	return []postWritten{
		{name: "the post", composed: post.Document, markup: postOf(test, writer, post.Document, post.Record)},
		{name: "its older version", composed: older, markup: postOf(test, writer, older, nil)},
		postTranslation(test),
		{name: "a part of a series", composed: part, markup: postOf(test, writer, part, nil)},
	}
}

// A post's page, in every form, is headed by one h1 named by the post's own title, the title its page is called by.
func TestAPostsPageIsHeadedByItsOwnTitle(test *testing.T) {
	for _, written := range postWrittenForms(test) {
		test.Run(written.name, func(test *testing.T) {
			root := parsedPage(test, written.markup)
			want := document.PlainText(written.composed.Head.Title)
			if name := accessibleNameOf(soleElement(test, elementsNamed(root, topLevelTag), topLevelTag)); name != want {
				test.Errorf("the post's h1 is named %q, want %q", name, want)
			}
			if title := pageTitle(test, root); !strings.Contains(title, want) {
				test.Errorf("the post's page is called %q, want %q in it", title, want)
			}
		})
	}
}

// Every phrase of a post, in every form, reaches what its page gives a reader, its text and its pictures' words: the
// facts a browser shows are the post's whole.
func TestEveryPhraseOfAPostReachesItsPage(test *testing.T) {
	for _, written := range postWrittenForms(test) {
		test.Run(written.name, func(test *testing.T) {
			read := postReadOf(parsedPage(test, written.markup))
			for _, phrase := range document.Phrases(written.composed) {
				if !strings.Contains(read, phrase) {
					test.Errorf("the page of %+v gives a reader no %q", written.composed.Head.Page, phrase)
				}
			}
		})
	}
}

// What parts a page's text from each of its pictures' words, so no phrase is found across the two
const postReadSeparator = "\n"

// postReadOf is what a page gives a reader: the text it holds, then the words each of its pictures stands for.
func postReadOf(root *xhtml.Node) string {
	return strings.Join(append([]string{textContent(root)}, attributesOf(elementsNamed(root, postPictureTag), postAltAttribute)...), postReadSeparator)
}

// postLanguageLink is a link to a page in a language, as a page names it among its alternates.
type postLanguageLink struct {
	language string
	address  string
}

// postLanguageLinksOf are the alternates a page names in each of its languages, in document order.
func postLanguageLinksOf(root *xhtml.Node) []postLanguageLink {
	links := []postLanguageLink{}
	for _, link := range elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == postFileLinkTag && hasAttribute(node, postLanguageAttribute)
	}) {
		links = append(links, postLanguageLink{language: attributeOf(link, postLanguageAttribute), address: attributeOf(link, hrefAttribute)})
	}
	return links
}

// postInsideWindow is whether an element stands inside a window a button opens, which a reader sees only once open.
func postInsideWindow(element *xhtml.Node) bool {
	for parent := element.Parent; parent != nil; parent = parent.Parent {
		if hasAttribute(parent, popoverAttribute) {
			return true
		}
	}
	return false
}

// postLinksAtRestTo are the links of a tree to an address that a reader sees with no window open.
func postLinksAtRestTo(root *xhtml.Node, address string) []*xhtml.Node {
	return elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == linkTag && attributeOf(node, hrefAttribute) == address && !postInsideWindow(node)
	})
}

// An older version of a post tells a search engine not to index it and names no address it is known by and no
// language it is read in, while its head leads, with no window open, to the newer version: by its note under its day,
// the one way there, since its language's switch leads to the older version itself.
func TestAnOlderVersionIsIndexedByNoneAndLeadsToTheNewer(test *testing.T) {
	root := parsedPage(test, postOf(test, fixtureWriter(test), postOlderVersion(test), nil))
	head := soleElement(test, elementsNamed(root, postHeadTag), postHeadTag)
	if robots := metaContentsOf(root, metaNameAttribute, robotsName); !slices.Equal(robots, []string{noIndex}) {
		test.Errorf("the older version's robots' line says %q, want %q", robots, []string{noIndex})
	}
	if known := linkedFilesOf(root, canonicalRelation); len(known) != 0 {
		test.Errorf("the older version is known by %q, want no address", known)
	}
	if languages := postLanguageLinksOf(root); len(languages) != 0 {
		test.Errorf("the older version names the languages %+v, want none", languages)
	}
	if ways := postLinksAtRestTo(head, postAddress); len(ways) != 1 {
		test.Errorf("the older version's head leads to the newer at %q by %d links at rest, want one", postAddress, len(ways))
	}
}

// A translation's page and its list's stand in the translation's language and are known at their own addresses, each
// with its markdown; the post names its every language's address, the original's the default, and its head leads, with
// no window open, to its original twice: by its note saying the original changed since, and by its languages' switch.
func TestATranslationReadsInItsLanguage(test *testing.T) {
	translated := postTranslatedBlog(test)
	list := fixtures.DocumentOf(test, compose.DocumentsOf(translated.blog.Lists), document.PageOf(document.PageBlog).InLanguage(postTranslationLanguage))
	const (
		// the ways the translation's head leads to its original at rest: its note and its switch
		waysToTheOriginal = 2
		siteAddress       = "https://example.test"
	)
	cases := []struct {
		name      string
		page      string
		known     []string
		markdown  []string
		languages []postLanguageLink
		original  int
	}{
		{
			name: "the post", page: postTranslation(test).markup, known: []string{siteAddress + postTranslationAddress},
			markdown: []string{postTranslationAddress + ".md"},
			languages: []postLanguageLink{
				{language: "en", address: siteAddress + postAddress},
				{language: postTranslationLanguage, address: siteAddress + postTranslationAddress},
				{language: "x-default", address: siteAddress + postAddress},
			},
			original: waysToTheOriginal,
		},
		{
			name: "its list", page: listOf(test, translated.writer, list), known: []string{siteAddress + "/ru/blog"},
			markdown: []string{"/ru/blog.md"}, languages: []postLanguageLink{}, original: 0,
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			root := parsedPage(test, testCase.page)
			if language := attributeOf(soleElement(test, elementsNamed(root, postRootTag), postRootTag), languageAttribute); language != postTranslationLanguage {
				test.Errorf("the page stands in %q, want %q", language, postTranslationLanguage)
			}
			if known := linkedFilesOf(root, canonicalRelation); !slices.Equal(known, testCase.known) {
				test.Errorf("the page is known by %q, want %q", known, testCase.known)
			}
			if markdown := alternateAddressesOf(root, routes.MarkdownType); !slices.Equal(markdown, testCase.markdown) {
				test.Errorf("the page's markdown is %q, want %q", markdown, testCase.markdown)
			}
			if languages := postLanguageLinksOf(root); !slices.Equal(languages, testCase.languages) {
				test.Errorf("the page names the languages %+v, want %+v", languages, testCase.languages)
			}
			ways := []*xhtml.Node{}
			for _, head := range elementsNamed(root, postHeadTag) {
				ways = append(ways, postLinksAtRestTo(head, postAddress)...)
			}
			if len(ways) != testCase.original {
				test.Errorf("the page's head leads to the original at %q by %d links at rest, want %d", postAddress, len(ways), testCase.original)
			}
		})
	}
}

// postPickRow is a row of a pick's window as a reader meets it: whether it is the page read, the links it holds, the
// days it names and its words.
type postPickRow struct {
	read  bool
	links []string
	days  []string
	words string
}

// postPickChipOf is the one button of a page that opens a pick's window, by the window's id, beside the one that only
// closes it.
func postPickChipOf(test *testing.T, root *xhtml.Node, window string) *xhtml.Node {
	test.Helper()
	return soleElement(test, elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == postButtonTag && attributeOf(node, opensAttribute) == window && attributeOf(node, postWindowActionAttribute) != postClosingAction
	}), "a button opening "+window)
}

// postPickWindowOf is the one window of a page a button opens, by its id.
func postPickWindowOf(test *testing.T, root *xhtml.Node, window string) *xhtml.Node {
	test.Helper()
	return soleElement(test, elementsWhere(root, func(node *xhtml.Node) bool {
		return attributeOf(node, idAttribute) == window && hasAttribute(node, popoverAttribute)
	}), "a window "+window)
}

// postPickRowsOf are the rows a pick's window lists, in their order.
func postPickRowsOf(window *xhtml.Node) []postPickRow {
	rows := []postPickRow{}
	for _, item := range elementsNamed(window, listItemTag) {
		rows = append(rows, postPickRow{
			read:  attributeOf(item, currentAttribute) == currentPage,
			links: addressesOf(item),
			days:  attributesOf(elementsNamed(item, momentTag), momentAttribute),
			words: textContent(item),
		})
	}
	return rows
}

// postRowsMatch is whether a row of a pick stands as one wanted: the page read or not, its links and its days the
// wanted, its words holding the wanted's.
func postRowsMatch(got, want postPickRow) bool {
	return got.read == want.read && slices.Equal(got.links, want.links) && slices.Equal(got.days, want.days) && strings.Contains(got.words, want.words)
}

// The versions' pick lists every version of a post newest first, each by its day and where it stands, its chip naming
// the day of the version read: the version read the current page and no link, any other a link to its page; a post of
// one version alone lists that one.
func TestTheVersionsPickListsEveryVersionAndWhereEachStands(test *testing.T) {
	post := fixturePost(test)
	writer := fixtureWriter(test)
	current := postPickRow{read: false, links: []string{postAddress}, days: []string{postCurrentDay}, words: ""}
	older := postPickRow{read: false, links: []string{postOlderAddress}, days: []string{postOlderDay}, words: ""}
	cases := []struct {
		name string
		page string
		chip string
		rows []postPickRow
	}{
		{
			name: "the current version read", page: postOf(test, writer, post.Document, post.Record), chip: postCurrentDay,
			rows: []postPickRow{{read: true, links: []string{}, days: current.days, words: ""}, older},
		},
		{
			name: "an older version read", page: postOf(test, writer, postOlderVersion(test), nil), chip: postOlderDay,
			rows: []postPickRow{current, {read: true, links: []string{}, days: older.days, words: ""}},
		},
		{
			name: "a post of one version", page: postOf(test, writer, oneVersionPost(test), nil), chip: postCurrentDay,
			rows: []postPickRow{{read: true, links: []string{}, days: current.days, words: ""}},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			root := parsedPage(test, testCase.page)
			window := postPickWindowOf(test, root, ownID(versionsPickID))
			chip := postPickChipOf(test, root, ownID(versionsPickID))
			if days := attributesOf(elementsNamed(chip, momentTag), momentAttribute); !slices.Equal(days, []string{testCase.chip}) {
				test.Errorf("the versions' chip names the days %q, want %q", days, []string{testCase.chip})
			}
			if rows := postPickRowsOf(window); !slices.EqualFunc(rows, testCase.rows, postRowsMatch) {
				test.Errorf("the versions' window lists %+v, want %+v", rows, testCase.rows)
			}
		})
	}
}

// oneVersionPost is a post a test builds by hand, out on the fixture's current day with no older version.
func oneVersionPost(test *testing.T) document.Document {
	day, err := time.Parse(time.DateOnly, postCurrentDay)
	if err != nil {
		test.Fatalf("read the day %q: %v", postCurrentDay, err)
	}
	head := fixtures.HeadOf(document.PostPage("alone"), textOf("Alone"))
	post := fixtures.EmptyPost()
	post.Version = document.VersionOut{Day: day, Versions: []document.PostVersion{{Page: document.PostPage("alone"), Day: day, Name: postCurrentDay, Current: true, Read: true}}}
	head.Kind = post
	return document.Document{Head: head, Blocks: nil}
}

// postRecordedDays is a post's record as a page writes it in linked data, read for its kind and the days it names,
// nothing where it names none.
type postRecordedDays struct {
	Kind      string          `json:"@type"`
	Published json.RawMessage `json:"datePublished"`
	Modified  json.RawMessage `json:"dateModified"`
}

// The Open Graph properties of a post's author and of the days it came out and changed
const (
	postAuthorProperty    = "article:author"
	postPublishedProperty = "article:published_time"
	postModifiedProperty  = "article:modified_time"
)

// A draft not yet dated, whose record knows no moment it came out and no day of its version, names neither, in its
// linked data or its Open Graph, rather than a day that never was; its author and its kind it still names.
func TestAnUndatedDraftsPageNamesNoDay(test *testing.T) {
	page := document.PostPage("undated")
	written := postOf(test, fixtureWriter(test), document.Document{Head: fixtures.HeadOf(page, textOf("Undated")), Blocks: nil}, undatedRecord(page))
	root := parsedPage(test, written)
	script := soleElement(test, elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == scriptTag && attributeOf(node, typeAttribute) == linkedDataType
	}), "a record")
	var record postRecordedDays
	if err := json.Unmarshal([]byte(textContent(script)), &record); err != nil {
		test.Fatalf("read the record %q: %v", textContent(script), err)
	}
	if record.Kind != postRecordKind {
		test.Errorf("the undated draft's record is of the kind %q, want %q", record.Kind, postRecordKind)
	}
	if len(record.Published) != 0 || len(record.Modified) != 0 {
		test.Errorf("the undated draft's record names the days %q and %q, want none", string(record.Published), string(record.Modified))
	}
	// the author's page, the fixture's résumé
	author := []string{"https://example.test/"}
	if authors := metaContentsOf(root, metaPropertyAttribute, postAuthorProperty); !slices.Equal(authors, author) {
		test.Errorf("the undated draft names the authors %q, want %q", authors, author)
	}
	for _, property := range []string{postPublishedProperty, postModifiedProperty} {
		if days := metaContentsOf(root, metaPropertyAttribute, property); len(days) != 0 {
			test.Errorf("the undated draft names %q as %q, want none", days, property)
		}
	}
}

// A dated post names the day it came out and the day of its current version, in its record and in its Open Graph.
func TestADatedPostsPageNamesItsDays(test *testing.T) {
	post := fixturePost(test)
	root := parsedPage(test, postOf(test, fixtureWriter(test), post.Document, post.Record))
	script := soleElement(test, elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == scriptTag && attributeOf(node, typeAttribute) == linkedDataType
	}), "a record")
	var record struct {
		Published string `json:"datePublished"`
		Modified  string `json:"dateModified"`
	}
	if err := json.Unmarshal([]byte(textContent(script)), &record); err != nil {
		test.Fatalf("read the record %q: %v", textContent(script), err)
	}
	if !strings.HasPrefix(record.Published, postOlderDay) || !strings.HasPrefix(record.Modified, postCurrentDay) {
		test.Errorf("the record names the days %q and %q, want those of %q and %q", record.Published, record.Modified, postOlderDay, postCurrentDay)
	}
	published := metaContentsOf(root, metaPropertyAttribute, postPublishedProperty)
	modified := metaContentsOf(root, metaPropertyAttribute, postModifiedProperty)
	if len(published) != 1 || !strings.HasPrefix(published[0], postOlderDay) || len(modified) != 1 || !strings.HasPrefix(modified[0], postCurrentDay) {
		test.Errorf("the Open Graph names the days %q and %q, want those of %q and %q", published, modified, postOlderDay, postCurrentDay)
	}
}

// A picture of a post arrives with its address, its words for a reader who cannot see it, and its size, in a link to
// its file, which opens it where the site's script does not run.
func TestAPostsPictureArrivesWithItsAddressWordsAndSize(test *testing.T) {
	const (
		address = "/blog/reading-slowly/margin.png"
		alt     = "A noted margin"
		width   = "16"
		height  = "8"
	)
	post := fixturePost(test)
	root := parsedPage(test, postOf(test, fixtureWriter(test), post.Document, post.Record))
	opener := soleElement(test, partsNamed(root, pictureOpenPart), pictureOpenPart)
	if opener.Data != postLinkTag || attributeOf(opener, postHrefAttribute) != address {
		test.Errorf("the picture opens by <%s href=%q>, want <%s href=%q>", opener.Data, attributeOf(opener, postHrefAttribute), postLinkTag, address)
	}
	picture := soleElement(test, elementsNamed(opener, postPictureTag), address)
	for attribute, want := range map[string]string{"src": address, postAltAttribute: alt, "width": width, "height": height} {
		if got := attributeOf(picture, attribute); got != want {
			test.Errorf("the picture's %s is %q, want %q", attribute, got, want)
		}
	}
}

// A picture opens as itself in a window that a form closes by its own method, the picture's words kept on it and the
// close named for a screen reader, its file shown at the scale the post's shots are taken at.
func TestAPostsPictureOpensInAWindowItsOwnButtonCloses(test *testing.T) {
	const (
		address = "/blog/reading-slowly/margin.png"
		alt     = "A noted margin"
		dense   = address + " 2x"
	)
	post := fixturePost(test)
	root := parsedPage(test, postOf(test, fixtureWriter(test), post.Document, post.Record))
	window := soleElement(test, partsNamed(root, pictureViewPart), pictureViewPart)
	form := soleElement(test, elementsNamed(window, formTag), formTag)
	if method := attributeOf(form, methodAttribute); method != dialogTag {
		test.Errorf("the window's form closes it by method %q, want %q", method, dialogTag)
	}
	if attributeOf(window, labelAttribute) != alt {
		test.Errorf("the window is named %q, want the picture's words %q", attributeOf(window, labelAttribute), alt)
	}
	closer := soleElement(test, elementsNamed(form, postButtonTag), postButtonTag)
	if attributeOf(closer, labelAttribute) == "" {
		test.Error("the button that closes the window has no name for a screen reader")
	}
	picture := soleElement(test, elementsNamed(closer, postPictureTag), address)
	for attribute, want := range map[string]string{"src": address, postAltAttribute: alt, "srcset": dense} {
		if got := attributeOf(picture, attribute); got != want {
			test.Errorf("the open picture's %s is %q, want %q", attribute, got, want)
		}
	}
}

// postHeading is a heading of a post's article as a reader links to it: its level's tag and its anchor.
type postHeading struct {
	tag    string
	anchor string
}

// postLinkedParagraphsOf are the anchors of a tree's paragraphs that a link of the tree leads to, in document order.
func postLinkedParagraphsOf(root *xhtml.Node) []string {
	addresses := addressesOf(root)
	return attributesOf(elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == paragraphTag && hasAttribute(node, idAttribute) && slices.Contains(addresses, fragmentMark+attributeOf(node, idAttribute))
	}), idAttribute)
}

// postSectionHeadingsOf are the headings that open the sections of a tree, in document order.
func postSectionHeadingsOf(root *xhtml.Node) []postHeading {
	levels := outlineLevels()
	headings := []postHeading{}
	for _, heading := range elementsWhere(root, func(node *xhtml.Node) bool {
		return levels[node.Data] > levelAboveTitle && node.Parent.Data == postSectionTag
	}) {
		headings = append(headings, postHeading{tag: heading.Data, anchor: attributeOf(heading, idAttribute)})
	}
	return headings
}

// The page of a post, read as a reader moves through it: each heading opens its section at its level, named by its
// anchor.
func TestAPostsHeadingsOpenItsSectionsByAnchor(test *testing.T) {
	post := fixturePost(test)
	main := mainOf(test, postOf(test, fixtureWriter(test), post.Document, post.Record))
	headings := []postHeading{{tag: "h2", anchor: "what-a-reader-keeps"}, {tag: "h3", anchor: "in-a-terminal"}, {tag: "h2", anchor: "afterwards"}}
	if got := postSectionHeadingsOf(main); !slices.Equal(got, headings) {
		test.Errorf("the post's sections open with the headings %+v, want %+v", got, headings)
	}
}

// Every paragraph at the top of a post's body or of a section is numbered by a link to it.
func TestAPostsParagraphsAreNumberedByLinks(test *testing.T) {
	post := fixturePost(test)
	main := mainOf(test, postOf(test, fixtureWriter(test), post.Document, post.Record))
	paragraphs := []string{"_p1", "_p2", "_p3", "_p4"}
	if got := postLinkedParagraphsOf(main); !slices.Equal(got, paragraphs) {
		test.Errorf("the post's numbered paragraphs are %q, want %q", got, paragraphs)
	}
}

// A note's number is raised where a line cites it, and each note's words arrive on the page.
func TestAPostsNotesAreCitedAndArrive(test *testing.T) {
	post := fixturePost(test)
	main := mainOf(test, postOf(test, fixtureWriter(test), post.Document, post.Record))
	// the first paragraph cites the first note, the list the second, and a paragraph under it the first again
	citations := []string{"1", "2", "1"}
	if got := textsOf(elementsNamed(main, postCitationTag)); !slices.Equal(got, citations) {
		test.Errorf("the post raises the notes' numbers %q, want %q", got, citations)
	}
	// the fixture's two notes' words
	notes := textContent(main)
	for _, words := range []string{"Mira Example, on her own reading.", "A soft one, which rubs out."} {
		if !strings.Contains(notes, words) {
			test.Errorf("the post's page holds %q, want the note %q among its words", notes, words)
		}
	}
}

// A heading's anchor is its name, whatever its words, and no other part of its page takes it: a heading named as a
// paragraph, the command line's menu, one of its places, a hint, the series' pick or the panes' heading keeps its name,
// once on the page, since every id of the page's own stands in a form no anchor takes.
func TestAHeadingsAnchorIsItsName(test *testing.T) {
	post := seriesPost(emptySection("P1"), emptySection("Places"), emptySection("Place 1"), emptySection("Hint ssh"),
		emptySection("Parts"), emptySection("More"), document.Paragraph{Spans: textOf("First.")})
	root := parsedPage(test, postOf(test, fixtureWriter(test), post, nil))
	for _, anchor := range []string{"p1", "places", "place-1", "hint-ssh", "parts", "more"} {
		test.Run(anchor, func(test *testing.T) {
			named := elementsWhere(root, func(node *xhtml.Node) bool { return attributeOf(node, idAttribute) == anchor })
			if tags := postTagsOf(named); !slices.Equal(tags, []string{postTopHeadingTag}) {
				test.Errorf("the anchor %q names the elements %q, want %q alone", anchor, tags, postTopHeadingTag)
			}
		})
	}
}

// postTagsOf are the tags of elements, in their order.
func postTagsOf(elements []*xhtml.Node) []string {
	tags := []string{}
	for _, element := range elements {
		tags = append(tags, element.Data)
	}
	return tags
}

// Another part of a post's series is a place the post's command line leads to, at its page.
func TestASeriesPartIsAPlaceOfThePostsCommandLine(test *testing.T) {
	post := parsedPage(test, postOf(test, fixtureWriter(test), seriesPost(emptySection("More")), nil))
	part := offeredPlace{kind: document.PlacePart, name: "first", address: "/blog/first", current: false, edited: false}
	if places := offeredPlacesOf(post); !slices.Contains(places, part) {
		test.Errorf("the post's command line goes to %+v, want %+v among them", places, part)
	}
}

// A post of a series picks any part of it, from its head and from its foot: each chip opens a window, titled by the
// series, listing every part by its title, where it stands for the reader beside it: the part read the current page and
// no link, a part out a link to it, a part to come no link.
func TestTheSeriesPickListsEveryPartAndWhereEachStands(test *testing.T) {
	const seriesTitle = "Stint"
	head := fixtures.HeadOf(document.PostPage("two"), textOf("Two"))
	series := &document.Series{Title: textOf(seriesTitle), Parts: []document.Part{
		{Number: 1, Title: textOf("One"), State: document.PartOut, Page: document.PostPage("one")},
		{Number: 2, Title: textOf("Two"), State: document.PartReading, Page: document.PostPage("two")},
		{Number: 3, Title: textOf("Three"), State: document.PartNext, Page: document.PostPage("three")},
		{Number: 4, Title: textOf("Four"), State: document.PartToCome, Page: document.Page{Kind: document.PageNone, Slug: "", Tab: ""}},
	}}
	post := fixtures.EmptyPost()
	post.Place = document.PostPlace{Series: series, Neighbours: document.Neighbours{Before: nil, After: nil}, Discussions: nil, Listed: true}
	head.Kind = post
	root := parsedPage(test, postOf(test, fixtureWriter(test), document.Document{Head: head, Blocks: nil}, nil))
	rows := []postPickRow{
		{read: false, links: []string{"/blog/one"}, days: []string{}, words: "One"},
		{read: true, links: []string{}, days: []string{}, words: "Two"},
		{read: false, links: []string{"/blog/three"}, days: []string{}, words: "Three"},
		{read: false, links: []string{}, days: []string{}, words: "Four"},
	}
	for _, window := range []string{ownID(headPickID), ownID(footPickID)} {
		test.Run(window, func(test *testing.T) {
			postPickChipOf(test, root, window)
			opened := postPickWindowOf(test, root, window)
			if title := labelledNameOf(root, opened); title != seriesTitle {
				test.Errorf("the window %q is titled %q, want %q", window, title, seriesTitle)
			}
			if got := postPickRowsOf(opened); !slices.EqualFunc(got, rows, postRowsMatch) {
				test.Errorf("the window %q lists %+v, want %+v", window, got, rows)
			}
		})
	}
}

// A post's outline lists the headings of its top level, each a link to its heading, which the site's script finds to
// mark the one read; a heading under them is no place of the outline, and a post of no headings has no outline.
func TestTheOutlineListsThePostsHeadings(test *testing.T) {
	headed := document.Document{
		Head: fixtures.HeadOf(document.PostPage("headed"), nil),
		Blocks: []document.Block{
			document.Section{Title: textOf("One"), Name: "one", Blocks: []document.Block{emptySection("Inner")}},
			emptySection("Two"),
		},
	}
	unheaded := document.Document{Head: fixtures.HeadOf(document.PostPage("unheaded"), nil), Blocks: []document.Block{document.Paragraph{Spans: textOf("Words.")}}}
	cases := []struct {
		name     string
		composed document.Document
		outlines int
		links    []string
		headings []string
	}{
		{name: "a post of headings", composed: headed, outlines: 1, links: []string{"#one", "#two"}, headings: []string{"one", "two"}},
		{name: "a post of no headings", composed: unheaded, outlines: 0, links: []string{}, headings: []string{}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			root := parsedPage(test, postOf(test, fixtureWriter(test), testCase.composed, nil))
			if outlines := partsNamed(root, outlinePart); len(outlines) != testCase.outlines {
				test.Errorf("the post holds %d outlines, want %d", len(outlines), testCase.outlines)
			}
			if links := attributesOf(partsNamed(root, outlineLinkPart), hrefAttribute); !slices.Equal(links, testCase.links) {
				test.Errorf("the outline leads to %q, want %q", links, testCase.links)
			}
			if headings := attributesOf(partsNamed(root, outlineHeadingPart), idAttribute); !slices.Equal(headings, testCase.headings) {
				test.Errorf("the script finds the headings %q, want %q", headings, testCase.headings)
			}
		})
	}
}

// A post's list reads as a list to a screen reader, whatever its stylesheet draws: a list in order reads each item's
// number, since its own count of the items starts at one, and a list of points skips each item's dash.
func TestAPostsListReadsItsNumbersAndSkipsItsDashes(test *testing.T) {
	items := []document.Item{{Blocks: []document.Block{document.Paragraph{Spans: textOf("One.")}}}, {Blocks: []document.Block{document.Paragraph{Spans: textOf("Two.")}}}}
	cases := []struct {
		name    string
		ordered bool
		tag     string
		hidden  int
	}{
		{name: "a list in order", ordered: true, tag: orderedListTag, hidden: 0},
		{name: "a list of points", ordered: false, tag: postPointsTag, hidden: len(items)},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			list := document.List{Ordered: testCase.ordered, Start: 1, Tight: true, Items: items}
			main := mainOf(test, postOf(test, fixtureWriter(test), document.Document{Head: fixtures.HeadOf(document.PostPage("listed"), nil), Blocks: []document.Block{list}}, nil))
			shown := soleElement(test, elementsNamed(main, testCase.tag), testCase.tag)
			if role := attributeOf(shown, roleAttribute); role != postListRole {
				test.Errorf("the post's list reads as %q, want %q", role, postListRole)
			}
			skipped := elementsWhere(shown, func(node *xhtml.Node) bool { return attributeOf(node, hiddenAttribute) == hiddenToReader })
			if len(skipped) != testCase.hidden {
				test.Errorf("a screen reader skips %d parts of the list's items %q, want %d", len(skipped), textsOf(skipped), testCase.hidden)
			}
		})
	}
}

// A post's foot leads to the posts beside it: in a series to its other parts out, a part to come by its title and no
// link, and no way to the blog's list; outside a series to the blog's list and its other posts, each with the day it
// came out; and under them to where the post is discussed. Each post there by its title and its lead.
func TestThePanesLeadToThePostsBesideThePost(test *testing.T) {
	const newerDay = "2026-11-20"
	newer, err := time.Parse(time.DateOnly, newerDay)
	if err != nil {
		test.Fatalf("read the day %q: %v", newerDay, err)
	}
	series := &document.Series{Title: textOf("Stint"), Parts: nil}
	toCome := document.Page{Kind: document.PageNone, Slug: "", Tab: ""}
	cases := []struct {
		name        string
		series      *document.Series
		neighbours  document.Neighbours
		discussions []document.Link
		links       []string
		days        []string
		shows       []string
	}{
		{
			name:   "a part of a series between a part out and a part to come",
			series: series,
			neighbours: document.Neighbours{
				Before: &document.Neighbour{Part: 1, Title: textOf("One"), Lead: textOf("About one."), Page: document.PostPage("one"), Published: time.Time{}},
				After:  &document.Neighbour{Part: 3, Title: textOf("Three"), Lead: nil, Page: toCome, Published: time.Time{}},
			},
			discussions: nil, links: []string{"/blog/one"}, days: []string{}, shows: []string{"One", "About one.", "Three"},
		},
		{
			name: "the last part of a series", series: series, neighbours: document.Neighbours{Before: nil, After: nil},
			discussions: nil, links: []string{}, days: []string{}, shows: []string{},
		},
		{
			name: "the first post outside a series, a newer one beside it", series: nil,
			neighbours: document.Neighbours{
				Before: nil,
				After:  &document.Neighbour{Part: 0, Title: textOf("Newer"), Lead: textOf("About newer."), Page: document.PostPage("newer"), Published: newer},
			},
			discussions: nil, links: []string{"/blog", "/blog/newer"}, days: []string{newerDay}, shows: []string{"Newer", "About newer."},
		},
		{
			name: "the newest post, discussed in two places", series: nil,
			neighbours: document.Neighbours{Before: nil, After: nil},
			discussions: []document.Link{
				{Target: document.Address{URL: "https://news.example.test/1"}, Spans: textOf("Hacker News")},
				{Target: document.Address{URL: "https://lobsters.example.test/1"}, Spans: textOf("Lobsters")},
			},
			links: []string{"/blog", "https://news.example.test/1", "https://lobsters.example.test/1"}, days: []string{},
			shows: []string{"Hacker News", "Lobsters"},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			head := fixtures.HeadOf(document.PostPage("two"), textOf("Two"))
			post := fixtures.EmptyPost()
			post.Place = document.PostPlace{Series: testCase.series, Neighbours: testCase.neighbours, Discussions: testCase.discussions, Listed: true}
			head.Kind = post
			main := mainOf(test, postOf(test, fixtureWriter(test), document.Document{Head: head, Blocks: nil}, nil))
			foot := soleElement(test, elementsNamed(main, postFootTag), postFootTag)
			if links := addressesOf(foot); !slices.Equal(links, testCase.links) {
				test.Errorf("the post's foot leads to %q, want %q", links, testCase.links)
			}
			if days := attributesOf(elementsNamed(foot, momentTag), momentAttribute); !slices.Equal(days, testCase.days) {
				test.Errorf("the post's foot names the days %q, want %q", days, testCase.days)
			}
			shown := textContent(foot)
			for _, want := range testCase.shows {
				if !strings.Contains(shown, want) {
					test.Errorf("the post's foot shows %q, want %q in it", shown, want)
				}
			}
		})
	}
}

// postCardOf is an approval card of the post's body with the fields the cases of a test share, its foot what the case
// gives.
func postCardOf(signature document.SignatureState, registry document.RegistryState, tick string, foot document.CardFoot) document.Card {
	return document.Card{
		Domain: "shop.example", Signature: signature, Registry: registry, Item: "A year", Amount: "4.00 USD", Payee: "Shop Ltd", Note: "new",
		Tick: tick, Ticked: tick != "", Foot: foot, Alt: "A card.", Caption: "", Live: document.Anchor{Page: document.PostPage("carded"), Name: "card"},
	}
}

// A card says its own state in words, in the order a reader reads them: the signature's state, the payee's place in the
// registry where it names one, the payee's label, the tick's words, then its foot, the buttons in the author's order or
// what a human did and when.
func TestACardSaysItsStateInWords(test *testing.T) {
	writer := fixtureWriter(test)
	words := writer.frame.Words
	cases := []struct {
		name   string
		card   document.Card
		reads  []string
		unsaid []string
	}{
		{
			name:   "a signature that holds, a tick and both buttons",
			card:   postCardOf(document.SignatureOK, document.RegistryListed, "Remember", document.CardActions{Actions: []document.CardAction{document.ActionDecline, document.ActionConfirm}}),
			reads:  []string{words.CardSignature, words.CardRegistryListed, words.CardPayee, "Remember", words.CardDecline, words.CardConfirm},
			unsaid: []string{words.CardSignatureFailed, words.CardNoSignature, words.CardRegistryUnlisted, words.CardConfirmed, words.CardDeclined},
		},
		{
			name:   "a signature that fails, one button",
			card:   postCardOf(document.SignatureFailed, document.RegistryUnlisted, "", document.CardActions{Actions: []document.CardAction{document.ActionConfirm}}),
			reads:  []string{words.CardSignatureFailed, words.CardRegistryUnlisted, words.CardPayee, words.CardConfirm},
			unsaid: []string{words.CardDecline, "Remember"},
		},
		{
			name:   "a domain that signs nothing, no foot",
			card:   postCardOf(document.SignatureNone, document.RegistryNone, "", nil),
			reads:  []string{words.CardNoSignature, words.CardPayee},
			unsaid: []string{words.CardSignatureFailed, words.CardRegistryListed, words.CardConfirm, words.CardDecline},
		},
		{
			name:   "a payment let go, and when",
			card:   postCardOf(document.SignatureOK, document.RegistryNone, "Remember", document.CardOutcome{Kind: document.OutcomeConfirmed, At: "15:00"}),
			reads:  []string{words.CardPayee, "Remember", words.CardConfirmed, "15:00"},
			unsaid: []string{words.CardDeclined, words.CardDecline},
		},
		{
			name:   "a payment stopped, and when",
			card:   postCardOf(document.SignatureOK, document.RegistryNone, "", document.CardOutcome{Kind: document.OutcomeDeclined, At: "15:02"}),
			reads:  []string{words.CardPayee, words.CardDeclined, "15:02"},
			unsaid: []string{words.CardConfirmed},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			page := document.Document{Head: fixtures.HeadOf(document.PostPage("carded"), nil), Blocks: []document.Block{testCase.card}}
			read := textContent(mainOf(test, postOf(test, writer, page, nil)))
			from := 0
			for _, word := range testCase.reads {
				found := strings.Index(read[from:], word)
				if found < 0 {
					test.Fatalf("the card gives a reader no %q after %q, in %q", word, read[:from], read)
				}
				from += found + len(word)
			}
			for _, word := range testCase.unsaid {
				if strings.Contains(read, word) {
					test.Errorf("the card gives a reader %q, in %q", word, read)
				}
			}
		})
	}
}

// A quote that folds gives a reader the part it shows, then the site's word for opening the whole, then the part that
// stands in the fold, then the part shown again after it.
func TestAFoldedQuoteGivesItsShownPartTheOpeningWordAndItsFoldedPart(test *testing.T) {
	writer := fixtureWriter(test)
	quote := document.Quote{
		Blocks: []document.Block{document.Paragraph{Spans: textOf("Shown words.")}},
		Folded: []document.Block{document.Paragraph{Spans: textOf("Folded words.")}},
		Tail:   []document.Block{document.Paragraph{Spans: textOf("Who said it.")}},
	}
	page := document.Document{Head: fixtures.HeadOf(document.PostPage("quoted"), nil), Blocks: []document.Block{quote}}
	read := textContent(mainOf(test, postOf(test, writer, page, nil)))
	from := 0
	for _, word := range []string{"Shown words.", writer.frame.Words.QuoteWhole, "Folded words.", "Who said it."} {
		found := strings.Index(read[from:], word)
		if found < 0 {
			test.Fatalf("the quote gives a reader no %q after %q, in %q", word, read[:from], read)
		}
		from += found + len(word)
	}
}

// A post's code is drawn a line to an element, whatever the runs it comes in, and its text stays what a copy gives.
func TestAPostsCodeIsDrawnALineToAnElementAndCopiesWhole(test *testing.T) {
	cases := []struct {
		name  string
		runs  []document.CodeRun
		lines []string
	}{
		{
			name: "a run spanning a line end",
			runs: []document.CodeRun{
				{Kind: document.CodeKeyword, Text: "first\nsecond\n"},
				{Kind: document.CodePlain, Text: "third\n"},
			},
			lines: []string{"first\n", "second\n", "third\n"},
		},
		{
			name:  "a last line with no line end",
			runs:  []document.CodeRun{{Kind: document.CodePlain, Text: "first\nsecond"}},
			lines: []string{"first\n", "second"},
		},
		{
			name:  "an empty line",
			runs:  []document.CodeRun{{Kind: document.CodePlain, Text: "first\n\nthird\n"}},
			lines: []string{"first\n", "\n", "third\n"},
		},
		{
			name: "runs that share a line",
			runs: []document.CodeRun{
				{Kind: document.CodeKeyword, Text: "func"},
				{Kind: document.CodePlain, Text: " main()\n"},
			},
			lines: []string{"func main()\n"},
		},
		{
			name: "a comment set in a column, its mark and an address's slashes",
			runs: []document.CodeRun{
				{Kind: document.CodeFunction, Text: "known"},
				{Kind: document.CodePlain, Text: ":    https://pay.data.com/reports   "},
				{Kind: document.CodeComment, Text: "# pay without asking\n"},
				{Kind: document.CodeKeyword, Text: "GET"},
				{Kind: document.CodePlain, Text: " /reports/2026-q3\n"},
			},
			lines: []string{"known:    https://pay.data.com/reports   # pay without asking\n", "GET /reports/2026-q3\n"},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			code := document.CodeBlock{Language: "", Runs: testCase.runs}
			page := document.Document{Head: fixtures.HeadOf(document.PostPage("coded"), nil), Blocks: []document.Block{code}}
			root := mainOf(test, postOf(test, fixtureWriter(test), page, nil))
			words := soleElement(test, partsNamed(root, codeWordsPart), codeWordsPart)
			if got := textContent(words); got != code.Text() {
				test.Errorf("the code reads %q, want %q", got, code.Text())
			}
			lines := elementsWhere(words, func(node *xhtml.Node) bool { return attributeOf(node, classAttribute) == codeLineClass })
			if got := textsOf(lines); !slices.Equal(got, testCase.lines) {
				test.Errorf("the code's lines are %q, want %q", got, testCase.lines)
			}
		})
	}
}
