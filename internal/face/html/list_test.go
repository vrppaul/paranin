package html

import (
	"encoding/json"
	"html"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	xhtml "golang.org/x/net/html"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
)

// The tags a test finds the list's parts by, past the lists and items a group's tiles and a head's filters stand in: a
// group, its name's heading, the list a head's filters stand in, and a link of a page's head to another file
const (
	listGroupTag        = "section"
	listGroupHeadingTag = "h2"
	listFiltersTag      = "ul"
	listHeadLinkTag     = "link"
)

// The attribute naming the language of a page's translation, and what Open Graph and X read a page's address and card
// by
const (
	listTranslationAttribute = "hreflang"
	listAddressProperty      = "og:url"
	listCardAltProperty      = "og:image:alt"
	listCardTypeProperty     = "og:image:type"
	listCardWidthProperty    = "og:image:width"
	listCardHeightProperty   = "og:image:height"
	listTwitterCardName      = "twitter:card"
)

// The cards X shows a page by, the small one and the large, and the robots' rule letting a search engine show a card
// large
const (
	listSmallCard        = "summary"
	listLargeCard        = "summary_large_image"
	listLargePreviewRule = "max-image-preview:large"
)

// The addresses of the résumé's card and of every other page's in the cards' fixture
const (
	resumeCardAddress = "https://example.test/cards/resume-fixture.png"
	pageCardAddress   = "https://example.test/cards/page-fixture.png"
)

// The fixture blog's name, the tag its list is filtered by, its series' anchor on the list by series, the addresses of
// its post and of its series' group, and its post's whole addresses in its language and in its translation's
const (
	listBlogName       = "blog"
	listFilteringTag   = "reading"
	listSeriesAnchor   = "reading"
	listPostAddress    = "/blog/reading-slowly"
	listSeriesAddress  = "/blog/series#" + listSeriesAnchor
	listPublishedPage  = "https://example.test/blog/reading-slowly"
	listTranslatedPage = "https://example.test/ru/blog/reading-slowly"
)

// listShownGroup is a group of the list as a reader meets it: the words of its heading, the anchor a link reaches it
// by, how many tiles it holds, and the addresses its links lead to, in order.
type listShownGroup struct {
	title     string
	anchor    string
	tiles     int
	addresses []string
}

// equals is whether two groups a reader meets are the same.
func (group listShownGroup) equals(other listShownGroup) bool {
	return group.title == other.title && group.anchor == other.anchor && group.tiles == other.tiles && slices.Equal(group.addresses, other.addresses)
}

// listGroupsOf are the groups a list's main part shows, in order.
func listGroupsOf(test *testing.T, main *xhtml.Node) []listShownGroup {
	test.Helper()
	groups := []listShownGroup{}
	for _, section := range elementsNamed(main, listGroupTag) {
		tiles := soleElement(test, elementsNamed(section, orderedListTag), orderedListTag)
		groups = append(groups, listShownGroup{
			title:     textContent(soleElement(test, elementsNamed(section, listGroupHeadingTag), listGroupHeadingTag)),
			anchor:    attributeOf(section, idAttribute),
			tiles:     len(listChildrenNamed(tiles, listItemTag)),
			addresses: addressesOf(section),
		})
	}
	return groups
}

// listChildrenNamed are an element's children with a tag, in order, none of their own descendants.
func listChildrenNamed(parent *xhtml.Node, tag string) []*xhtml.Node {
	children := []*xhtml.Node{}
	for child := range parent.ChildNodes() {
		if child.Type == xhtml.ElementNode && child.Data == tag {
			children = append(children, child)
		}
	}
	return children
}

// The blog's list shows each group of the posts it lists, its grouping's or its filter's, as the list's document
// holds it: under its name, an h2, at the anchor a series' group is reached by, its tiles in order, each post out a
// link to its post, then to its series' group where its group is no series' own, a part to come no link. The blog's
// name is the page's one h1.
func TestTheListLeadsToEachPostUnderItsGroup(test *testing.T) {
	site := siteOnTheDay(fixtures.LoadedContent(test))
	lists := slices.Concat(site.Own.Lists, site.Own.Filtered)
	byYear := []listShownGroup{{title: "2026", anchor: "", tiles: 1, addresses: []string{listPostAddress, listSeriesAddress}}}
	cases := []struct {
		name   string
		page   document.Page
		groups []listShownGroup
	}{
		{name: "by year", page: document.PageOf(document.PageBlog), groups: byYear},
		{
			name: "by series", page: document.PageOf(document.PageBlogSeries),
			groups: []listShownGroup{{title: "Reading", anchor: listSeriesAnchor, tiles: 2, addresses: []string{listPostAddress}}},
		},
		{name: "filtered by a tag", page: document.PageOf(document.PageBlog).FilteredBy(listFilteringTag), groups: byYear},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			main := mainOf(test, listOf(test, fixtureWriter(test), fixtures.DocumentOf(test, compose.DocumentsOf(lists), testCase.page)))
			if name := accessibleNameOf(soleElement(test, elementsNamed(main, topLevelTag), topLevelTag)); name != listBlogName {
				test.Errorf("the list's h1 is named %q, want %q", name, listBlogName)
			}
			if groups := listGroupsOf(test, main); !slices.EqualFunc(groups, testCase.groups, listShownGroup.equals) {
				test.Errorf("the list shows the groups %+v, want %+v", groups, testCase.groups)
			}
		})
	}
}

// A page no search engine may index tells it so and names no address it is known by, no record and no translations:
// a filtered list, a view of the list and no page of its own, with no preview either, since a part of the list is no
// copy of it; an unlisted post, which keeps its preview at its own address. The list, the list by series and a post
// published are indexed and known at their own addresses, a post in each language it is read in. A draft, which its
// author alone reads, shows no preview.
func TestAPageNotIndexedNamesNoAddress(test *testing.T) {
	site := siteOnTheDay(fixtures.LoadedContent(test))
	lists := slices.Concat(site.Own.Lists, site.Own.Filtered)
	writer := fixtureWriter(test)
	unlisted, published := unlistedPost(test), fixturePost(test)
	draftsSite := compose.SiteOf(compose.Prepare(fixtures.LoadedContent(test)), compose.Audience{At: fixturesite.Day(), Drafts: true})
	draft := composedPostOf(test, draftsSite.Own.Posts, document.PostPage("notes-on-tools"))
	const (
		listAddress   = "https://example.test/blog"
		seriesAddress = "https://example.test/blog/series"
	)
	cases := []struct {
		name         string
		page         string
		noIndex      bool
		known        []string
		previewed    []string
		records      int
		translations []string
	}{
		{
			name: "filtered by a tag", page: listOf(test, writer, fixtures.DocumentOf(test, compose.DocumentsOf(lists), document.PageOf(document.PageBlog).FilteredBy(listFilteringTag))),
			noIndex: true, known: []string{}, previewed: []string{}, records: 0, translations: []string{},
		},
		{
			name: "the list", page: listOf(test, writer, fixtures.DocumentOf(test, compose.DocumentsOf(lists), document.PageOf(document.PageBlog))),
			noIndex: false, known: []string{listAddress}, previewed: []string{listAddress}, records: 0, translations: []string{},
		},
		{
			name: "the list by series", page: listOf(test, writer, fixtures.DocumentOf(test, compose.DocumentsOf(lists), document.PageOf(document.PageBlogSeries))),
			noIndex: false, known: []string{seriesAddress}, previewed: []string{seriesAddress}, records: 0, translations: []string{},
		},
		{
			name: "an unlisted post", page: postOf(test, writer, unlisted.Document, unlisted.Record),
			noIndex: true, known: []string{}, previewed: []string{listPublishedPage}, records: 0, translations: []string{},
		},
		{
			name: "a draft", page: postOf(test, writer, draft.Document, draft.Record),
			noIndex: true, known: []string{}, previewed: []string{}, records: 0, translations: []string{},
		},
		{
			name: "a post published", page: postOf(test, writer, published.Document, published.Record),
			noIndex: false, known: []string{listPublishedPage}, previewed: []string{listPublishedPage}, records: 1,
			// each language it is read in, then its own again as the default
			translations: []string{listPublishedPage, listTranslatedPage, listPublishedPage},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			root := parsedPage(test, testCase.page)
			if robots := metaContentsOf(root, metaNameAttribute, robotsName); slices.Contains(robots, noIndex) != testCase.noIndex {
				test.Errorf("the page's robots' lines say %q, want %q among them: %t", robots, noIndex, testCase.noIndex)
			}
			if known := linkedFilesOf(root, canonicalRelation); !slices.Equal(known, testCase.known) {
				test.Errorf("the page is known by %q, want %q", known, testCase.known)
			}
			if previewed := metaContentsOf(root, metaPropertyAttribute, listAddressProperty); !slices.Equal(previewed, testCase.previewed) {
				test.Errorf("the page's preview names the addresses %q, want %q", previewed, testCase.previewed)
			}
			if records := listRecordsOf(root); len(records) != testCase.records {
				test.Errorf("the page carries %d records, want %d", len(records), testCase.records)
			}
			translations := attributesOf(elementsWhere(root, func(node *xhtml.Node) bool {
				return node.Data == listHeadLinkTag && hasAttribute(node, listTranslationAttribute)
			}), hrefAttribute)
			if !slices.Equal(translations, testCase.translations) {
				test.Errorf("the page names its translations at %q, want %q", translations, testCase.translations)
			}
		})
	}
}

// No two of the blog's lists share a title, the list by each grouping and by each filter.
func TestNoTwoListsShareATitle(test *testing.T) {
	site := siteOnTheDay(fixtures.LoadedContent(test))
	titled := map[string]document.Page{}
	for _, list := range slices.Concat(site.Own.Lists, site.Own.Filtered) {
		root := parsedPage(test, fixtureWriter(test).List(list.Document, list.Kind))
		title := textContent(soleElement(test, elementsNamed(root, titleTag), titleTag))
		if other, taken := titled[title]; taken {
			test.Errorf("the lists %+v and %+v share the title %q, want one each", other, list.Document.Head.Page, title)
		}
		titled[title] = list.Document.Head.Page
	}
}

// listRecordsOf are the records a page's linked data carries, in document order.
func listRecordsOf(root *xhtml.Node) []*xhtml.Node {
	return elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == scriptTag && attributeOf(node, typeAttribute) == linkedDataType
	})
}

// listRecord is what a test reads of a page's record: the image it names, none where it names none.
type listRecord struct {
	Image string `json:"image"`
}

// listRecordImagesOf are the images a page's records name, in document order, none for a record that names none.
func listRecordImagesOf(test *testing.T, root *xhtml.Node) []string {
	test.Helper()
	images := []string{}
	for _, script := range listRecordsOf(root) {
		var record listRecord
		if err := json.Unmarshal([]byte(textContent(script)), &record); err != nil {
			test.Fatalf("read the record %q: %v", textContent(script), err)
		}
		images = append(images, record.Image)
	}
	return images
}

// listCardFact is a property of a page's card in Open Graph and the value each card of a page must give it.
type listCardFact struct {
	property string
	value    string
}

// A page a preview shows names its card, the drawn folder's manifest's for its page, a tab's its page's: the card's
// whole address, its type, its size and the page's title as its alt, and X's large card where the card is named, the
// small one where it is not. An indexed page lets a search engine show the card large, a page not indexed does not, a
// post's record names the card as its image, and a page no preview shows names no card.
func TestAPageThatShowsAPreviewNamesItsCard(test *testing.T) {
	site := siteOnTheDay(fixtures.LoadedContent(test))
	lists := slices.Concat(site.Own.Lists, site.Own.Filtered)
	writer := fixtureWriter(test)
	resume := composedOf(test, site.Pages, document.PageOf(document.PageResume))
	published, unlisted := fixturePost(test), unlistedPost(test)
	undated := document.Document{Head: fixtures.HeadOf(document.PostPage("undated"), textOf("Undated")), Blocks: nil}
	draftsSite := compose.SiteOf(compose.Prepare(fixtures.LoadedContent(test)), compose.Audience{At: fixturesite.Day(), Drafts: true})
	draft := composedPostOf(test, draftsSite.Own.Posts, document.PostPage("notes-on-tools"))
	cases := []struct {
		name         string
		page         string
		cards        []string
		twitterCards []string
		largePreview bool
		recordImages []string
	}{
		{
			name: "the résumé", page: writer.Page(resume.Document, resume.Record, ""),
			cards: []string{resumeCardAddress}, twitterCards: []string{listLargeCard}, largePreview: true, recordImages: []string{"", ""},
		},
		{
			name: "a tab of the résumé shows its page's card", page: writer.Page(resume.Document, resume.Record, experienceSlug),
			cards: []string{resumeCardAddress}, twitterCards: []string{listLargeCard}, largePreview: true, recordImages: []string{""},
		},
		{
			name: "the list", page: listOf(test, writer, fixtures.DocumentOf(test, compose.DocumentsOf(lists), document.PageOf(document.PageBlog))),
			cards: []string{pageCardAddress}, twitterCards: []string{listLargeCard}, largePreview: true, recordImages: []string{},
		},
		{
			name: "a post published", page: postOf(test, writer, published.Document, published.Record),
			cards: []string{pageCardAddress}, twitterCards: []string{listLargeCard}, largePreview: true, recordImages: []string{pageCardAddress},
		},
		{
			name: "an unlisted post", page: postOf(test, writer, unlisted.Document, unlisted.Record),
			cards: []string{pageCardAddress}, twitterCards: []string{listLargeCard}, largePreview: false, recordImages: []string{},
		},
		{
			name: "a post whose card the manifest does not name", page: postOf(test, writer, undated, undatedRecord(undated.Head.Page)),
			cards: []string{}, twitterCards: []string{listSmallCard}, largePreview: false, recordImages: []string{""},
		},
		{
			name: "a filtered list", page: listOf(test, writer, fixtures.DocumentOf(test, compose.DocumentsOf(lists), document.PageOf(document.PageBlog).FilteredBy(listFilteringTag))),
			cards: []string{}, twitterCards: []string{}, largePreview: false, recordImages: []string{},
		},
		{
			name: "a draft", page: postOf(test, writer, draft.Document, draft.Record),
			cards: []string{}, twitterCards: []string{}, largePreview: false, recordImages: []string{},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			root := parsedPage(test, testCase.page)
			if cards := metaContentsOf(root, metaPropertyAttribute, previewProperty); !slices.Equal(cards, testCase.cards) {
				test.Errorf("the page names the cards %q, want %q", cards, testCase.cards)
			}
			title := textContent(soleElement(test, elementsNamed(root, titleTag), titleTag))
			for _, fact := range []listCardFact{
				{property: listCardAltProperty, value: title},
				{property: listCardTypeProperty, value: assets.CardType},
				{property: listCardWidthProperty, value: strconv.Itoa(assets.CardWidth)},
				{property: listCardHeightProperty, value: strconv.Itoa(assets.CardHeight)},
			} {
				want := slices.Repeat([]string{fact.value}, len(testCase.cards))
				if said := metaContentsOf(root, metaPropertyAttribute, fact.property); !slices.Equal(said, want) {
					test.Errorf("the page's %q is %q, want %q", fact.property, said, want)
				}
			}
			if twitterCards := metaContentsOf(root, metaNameAttribute, listTwitterCardName); !slices.Equal(twitterCards, testCase.twitterCards) {
				test.Errorf("the page asks X for the cards %q, want %q", twitterCards, testCase.twitterCards)
			}
			if robots := metaContentsOf(root, metaNameAttribute, robotsName); slices.Contains(robots, listLargePreviewRule) != testCase.largePreview {
				test.Errorf("the page's robots' lines say %q, want %q among them: %t", robots, listLargePreviewRule, testCase.largePreview)
			}
			if images := listRecordImagesOf(test, root); !slices.Equal(images, testCase.recordImages) {
				test.Errorf("the page's records name the images %q, want %q", images, testCase.recordImages)
			}
		})
	}
}

// undatedRecord is the record of a post of a page that has no day.
func undatedRecord(page document.Page) compose.PostRecord {
	return compose.PostRecord{
		Title: "Undated", Description: "", Page: page, Published: time.Time{}, VersionOut: time.Time{},
		Author: compose.Author{Name: "Mira Example", Page: document.PageOf(document.PageResume)}, Language: "en", Tags: nil, Series: nil,
	}
}

// listWay is a link of a list's head as a reader takes it: where it leads, what aria-current says of it, and what it
// is named by to a screen reader in place of its words, none where its words name it.
type listWay struct {
	address string
	current string
	label   string
}

// listWaysOf are the links of a tree, in document order, each as a reader takes it.
func listWaysOf(root *xhtml.Node) []listWay {
	ways := []listWay{}
	for _, link := range elementsNamed(root, linkTag) {
		ways = append(ways, listWay{
			address: attributeOf(link, hrefAttribute), current: attributeOf(link, currentAttribute), label: attributeOf(link, labelAttribute),
		})
	}
	return ways
}

// listReadText is the text an element holds as a screen reader reads it: all but what it is told to skip.
func listReadText(element *xhtml.Node) string {
	var text strings.Builder
	for node := range element.Descendants() {
		if node.Type == xhtml.TextNode && !listSkippedByReader(node) {
			text.WriteString(node.Data)
		}
	}
	return text.String()
}

// listSkippedByReader is whether a screen reader skips a node, as it does all an element hidden from it holds.
func listSkippedByReader(node *xhtml.Node) bool {
	for ancestor := range node.Ancestors() {
		if attributeOf(ancestor, hiddenAttribute) == hiddenToReader {
			return true
		}
	}
	return false
}

// A head's filters stand in their order, the list's and a post's alike, each read by a screen reader as its tag's word
// alone: each a link to where it leads; the filter shown current, named to a screen reader as the way to the whole
// list; and a filter that leads nowhere, as a tag of a post the lists name nowhere, as words.
func TestAHeadsFiltersLeadWhereTheyLead(test *testing.T) {
	whole, nowhere := document.PageOf(document.PageBlog), document.PageOf(document.PageNone)
	const wayOut = "the way to the whole list"
	cases := []struct {
		name    string
		page    document.Page
		filters []document.Filter
		ways    []listWay
		read    []string
	}{
		{
			name: "a list's tags", page: whole,
			filters: []document.Filter{tagFilter("go", whole.FilteredBy("go")), tagFilter("rust", whole.FilteredBy("rust"))},
			ways:    []listWay{{address: "/blog?tag=go", current: "", label: ""}, {address: "/blog?tag=rust", current: "", label: ""}},
			read:    []string{"go", "rust"},
		},
		{
			name: "the tag shown, the way to the whole list", page: whole.FilteredBy("go"),
			filters: []document.Filter{{Tag: "go", Page: whole, Current: true, WayOut: wayOut}},
			ways:    []listWay{{address: "/blog", current: currentWay, label: wayOut}},
			read:    []string{"go"},
		},
		{
			name: "a tag that leads nowhere", page: document.PostPage("one"),
			filters: []document.Filter{tagFilter("go", nowhere)}, ways: []listWay{}, read: []string{"go"},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			head := fixtures.HeadOf(testCase.page, textOf(listBlogName))
			list := fixtures.EmptyList()
			list.Filters = testCase.filters
			head.Kind = list
			main := mainOf(test, listOf(test, fixtureWriter(test), document.Document{Head: head, Blocks: nil}))
			filters := soleElement(test, elementsNamed(main, listFiltersTag), listFiltersTag)
			if ways := listWaysOf(filters); !slices.Equal(ways, testCase.ways) {
				test.Errorf("the filters lead to %+v, want %+v", ways, testCase.ways)
			}
			read := []string{}
			for _, filter := range listChildrenNamed(filters, listItemTag) {
				read = append(read, listReadText(filter))
			}
			if !slices.Equal(read, testCase.read) {
				test.Errorf("a screen reader reads the filters as %q, want %q", read, testCase.read)
			}
		})
	}
}

// tagFilter is a tag a head offers, leading to a page, not the filter shown.
func tagFilter(tag string, leads document.Page) document.Filter {
	return document.Filter{Tag: tag, Page: leads, Current: false, WayOut: ""}
}

// Every phrase of the blog's list reaches its page, as HTML writes text, in each grouping and each filter: every post
// it names is there, with where it stands and its tags, and the filter.
func TestEveryPhraseOfTheListReachesItsPage(test *testing.T) {
	site := siteOnTheDay(fixtures.LoadedContent(test))
	for _, list := range slices.Concat(site.Own.Lists, site.Own.Filtered) {
		page := fixtureWriter(test).List(list.Document, list.Kind)
		for _, phrase := range document.Phrases(list.Document) {
			if !strings.Contains(page, html.EscapeString(phrase)) {
				test.Errorf("the page of %+v holds no %q", list.Document.Head.Page, phrase)
			}
		}
	}
}

// The list's head offers both its groupings, each a link to the list grouped so, the one shown the current page; on a
// filtered list the grouping it shows, by year, current, though the list it leads to is another page.
func TestTheSwitchMarksTheGroupingShown(test *testing.T) {
	const (
		byYear   = "/blog"
		bySeries = "/blog/series"
	)
	cases := []struct {
		name string
		page document.Page
		ways []listWay
	}{
		{
			name: "by year", page: document.PageOf(document.PageBlog),
			ways: []listWay{{address: byYear, current: currentPage, label: ""}, {address: bySeries, current: "", label: ""}},
		},
		{
			name: "by series", page: document.PageOf(document.PageBlogSeries),
			ways: []listWay{{address: byYear, current: "", label: ""}, {address: bySeries, current: currentPage, label: ""}},
		},
		{
			name: "filtered", page: document.PageOf(document.PageBlog).FilteredBy("go"),
			ways: []listWay{{address: byYear, current: currentWay, label: ""}, {address: bySeries, current: "", label: ""}},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			list := document.Document{Head: fixtures.HeadOf(testCase.page, textOf(listBlogName)), Blocks: nil}
			if ways := listWaysOf(mainOf(test, listOf(test, fixtureWriter(test), list))); !slices.Equal(ways, testCase.ways) {
				test.Errorf("the list's head leads to %+v, want %+v", ways, testCase.ways)
			}
		})
	}
}

// A tile is a post the list names, the whole of it leading to the post by its title's link, which a reader hears
// opening with what its top edge says: in its series' own group its part and its day there; in a group that is no
// series' own its day there, and at its foot its part, words, and its series' title, a link of its own to its series'
// group on the list by series, then its tags, as words; a part still to come its part and the word saying it comes,
// no link.
func TestATileSaysWhereItsPostStands(test *testing.T) {
	const (
		postAddress  = "/blog/one"
		groupAddress = "/blog/series#stint"
		outDay       = "2026-11-10"
	)
	out := document.PostOut{Page: document.PostPage("one"), Published: time.Date(2026, time.November, 10, 9, 0, 0, 0, time.UTC)}
	stintGroup := document.Anchor{Page: document.Page{Kind: document.PageBlogSeries, Slug: "", Tab: ""}, Name: "stint"}
	cases := []struct {
		name      string
		post      document.ListedPost
		addresses []string
		titled    []string
		moments   []string
		unlinked  []string
	}{
		{
			name:      "a part in its series' group",
			post:      document.ListedPost{Readiness: out, PostTile: document.PostTile{Title: textOf("One"), Lead: textOf("About one."), Part: textOf("part 1"), SeriesGroup: stintGroup}},
			addresses: []string{postAddress}, titled: []string{"part 1", "One"}, moments: []string{outDay}, unlinked: []string{"About one."},
		},
		{
			name: "a part in its year's group, tagged",
			post: document.ListedPost{Readiness: out, PostTile: document.PostTile{
				Title: textOf("One"), Part: textOf("part 1"), Series: textOf("Stint"), SeriesGroup: stintGroup, Tags: []string{"payments", "agents"},
			}},
			addresses: []string{postAddress, groupAddress}, titled: []string{"One"}, moments: []string{outDay},
			unlinked: []string{"part 1", "payments", "agents"},
		},
		{
			name:      "a part to come",
			post:      document.ListedPost{Readiness: document.ComingPart{Coming: textOf("soon")}, PostTile: document.PostTile{Title: textOf("Three"), Part: textOf("part 3"), SeriesGroup: stintGroup}},
			addresses: []string{}, titled: []string{}, moments: []string{}, unlinked: []string{"part 3", "soon", "Three"},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			group := document.Section{Title: textOf("Stint"), Blocks: []document.Block{document.Posts{List: []document.ListedPost{testCase.post}}}}
			list := document.Document{Head: fixtures.HeadOf(document.Page{Kind: document.PageBlogSeries, Slug: "", Tab: ""}, textOf(listBlogName)), Blocks: []document.Block{group}}
			section := soleElement(test, elementsNamed(mainOf(test, listOf(test, fixtureWriter(test), list)), listGroupTag), listGroupTag)
			tiles := soleElement(test, elementsNamed(section, orderedListTag), orderedListTag)
			tile := soleElement(test, listChildrenNamed(tiles, listItemTag), listItemTag)
			if addresses := addressesOf(tile); !slices.Equal(addresses, testCase.addresses) {
				test.Errorf("the tile leads to %q, want %q", addresses, testCase.addresses)
			}
			toPost := elementsWhere(tile, func(node *xhtml.Node) bool {
				return node.Data == linkTag && attributeOf(node, hrefAttribute) == postAddress
			})
			title := strings.Join(textsOf(toPost), "")
			for _, words := range testCase.titled {
				if !strings.Contains(title, words) {
					test.Errorf("the tile's link to its post reads %q, want %q in it", title, words)
				}
			}
			moments := []string{}
			for _, link := range toPost {
				moments = append(moments, attributesOf(elementsNamed(link, momentTag), momentAttribute)...)
			}
			if !slices.Equal(moments, testCase.moments) {
				test.Errorf("the tile's link to its post names the moments %q, want %q", moments, testCase.moments)
			}
			linked, shown := strings.Join(textsOf(elementsNamed(tile, linkTag)), ""), textContent(tile)
			for _, words := range testCase.unlinked {
				if !strings.Contains(shown, words) || strings.Contains(linked, words) {
					test.Errorf("the tile shows %q, its links %q, want %q shown as no link's", shown, linked, words)
				}
			}
		})
	}
}

// A block of the blog's list that is no group, which compose writes none of, stands as any page draws it, never left
// out: words, and posts outside a section, as tiles.
func TestABlockOfTheListThatIsNoGroupStandsAsAnyPageDraws(test *testing.T) {
	const (
		words     = "Loose words."
		postTitle = "Loose post"
	)
	post := document.ListedPost{Readiness: document.ComingPart{Coming: textOf("soon")}, PostTile: document.PostTile{Title: textOf(postTitle)}}
	blocks := []document.Block{document.Paragraph{Spans: textOf(words)}, document.Posts{List: []document.ListedPost{post}}}
	list := document.Document{Head: fixtures.HeadOf(document.Page{Kind: document.PageBlog, Slug: "", Tab: ""}, textOf(listBlogName)), Blocks: blocks}
	main := mainOf(test, listOf(test, fixtureWriter(test), list))
	shown := textContent(main)
	for _, want := range []string{words, postTitle} {
		if !strings.Contains(shown, want) {
			test.Errorf("the list shows %q, want %q in it", shown, want)
		}
	}
	if tiles := elementsNamed(main, listItemTag); len(tiles) != 1 {
		test.Errorf("the list shows %d tiles, want one", len(tiles))
	}
}
