package feed

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
	"github.com/vrppaul/paranin/internal/routes"
)

// Atom's namespace, which a feed's every element is in; the relations a feed's links name, its own address and the
// page a person reads; what a test's body writes round a post's slug; and how many of an element RFC 4287 asks for
const (
	atomSpace           = "http://www.w3.org/2005/Atom"
	toItself            = "self"
	toItsPage           = "alternate"
	bodyOpening         = "<p>The body of "
	bodyClosing         = ", with <b>markup</b> & all.</p>"
	expectedSingleValue = 1
)

// What a case moves: the site's address, and the fixture post's folder, with the series naming it
const (
	profileFile       = "profile.yaml"
	fixtureBase       = "base_url: https://example.test"
	movedBase         = "base_url: https://moved.example.test"
	postsFolder       = "posts"
	fixturePostSlug   = "reading-slowly"
	movedSlug         = "read-slowly"
	fixtureSeriesFile = "series/reading.yaml"
)

// bodyStub writes a post's body as a test reads it: its slug among markup, which the feed must carry as text.
type bodyStub struct{}

func (bodyStub) Body(post document.Document) string {
	return bodyOpening + post.Head.Page.Slug + bodyClosing
}

// readFeed is a feed as RFC 4287 reads it, each element a list so a test counts how many there are.
type readFeed struct {
	XMLName  xml.Name     `xml:"feed"`
	IDs      []string     `xml:"id"`
	Titles   []string     `xml:"title"`
	Updates  []string     `xml:"updated"`
	Authors  []readPerson `xml:"author"`
	Links    []readLink   `xml:"link"`
	Entries  []readEntry  `xml:"entry"`
	Language string       `xml:"http://www.w3.org/XML/1998/namespace lang,attr"`
}

// readPerson is a feed's author as RFC 4287 reads one: a name.
type readPerson struct {
	Names []string `xml:"name"`
}

// readLink is a link of a feed or an entry: its relation and its address.
type readLink struct {
	Relation string `xml:"rel,attr"`
	Address  string `xml:"href,attr"`
}

// readEntry is an entry as RFC 4287 reads it.
type readEntry struct {
	IDs     []string   `xml:"id"`
	Titles  []string   `xml:"title"`
	Updates []string   `xml:"updated"`
	Links   []readLink `xml:"link"`
	Content string     `xml:"content"`
}

// A feed holds the posts it is made of, in their order, each an entry with its title, its page's whole address and its
// body, which the feed carries as text, markup and all; and links to itself and to the page it is of.
func TestEveryFeedHoldsItsPostsInOrderEachLinkedToItsPage(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	site := fixtures.Site(snapshot)
	for _, feed := range feedsOf(snapshot) {
		test.Run(routes.FeedPath(feed.Target), func(test *testing.T) {
			read := readAtom(test, Atom(feed, site, bodyStub{}))
			want := []readEntry{}
			for _, post := range feed.Posts {
				head := post.Document.Head
				want = append(want, readEntry{
					Titles:  []string{document.PlainText(head.Title)},
					Links:   []readLink{{Relation: toItsPage, Address: site.Address(head.Page, routes.FormatChosen)}},
					Content: bodyOpening + head.Page.Slug + bodyClosing,
				})
			}
			got := []readEntry{}
			for _, entry := range read.Entries {
				got = append(got, readEntry{Titles: entry.Titles, Links: entry.Links, Content: entry.Content})
			}
			if !reflect.DeepEqual(got, want) {
				test.Errorf("the feed's entries = %+v, want %+v", got, want)
			}
			links := []readLink{
				{Relation: toItself, Address: site.Address(feed.Target, routes.FormatChosen)},
				{Relation: toItsPage, Address: site.Address(feed.Shown, routes.FormatChosen)},
			}
			if !reflect.DeepEqual(read.Links, links) {
				test.Errorf("the feed's links = %+v, want %+v", read.Links, links)
			}
		})
	}
}

// Every feed keeps to what RFC 4287 requires of one, as a validator would hold it: its root a feed in Atom's
// namespace, in a language; one id, one title and one moment it was updated, an author named, and a link to itself;
// and in each entry one id, one title and one moment, and a link to the page a person reads it on.
func TestEveryFeedKeepsToAtom(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	for _, feed := range feedsOf(snapshot) {
		test.Run(routes.FeedPath(feed.Target), func(test *testing.T) {
			read := readAtom(test, Atom(feed, fixtures.Site(snapshot), bodyStub{}))
			if read.XMLName.Space != atomSpace || read.Language == "" || len(read.IDs) != expectedSingleValue ||
				len(read.Titles) != expectedSingleValue || !oneMoment(read.Updates) || len(read.Authors) == 0 || len(read.Authors[0].Names) != expectedSingleValue ||
				!linksTo(read.Links, toItself) {
				test.Errorf("the feed reads as %+v, want a feed in Atom's namespace, in a language, of one id, title and moment, a named author and a link to itself", read)
			}
			for _, entry := range read.Entries {
				if len(entry.IDs) != expectedSingleValue || len(entry.Titles) != expectedSingleValue || !oneMoment(entry.Updates) || !linksTo(entry.Links, toItsPage) {
					test.Errorf("an entry reads as %+v, want one id, title and moment, and a link to its page", entry)
				}
			}
		})
	}
}

// A feed and its posts keep their names wherever they move, the site's address and a post's folder, so a reader never
// shows a post as new: the blog's feed of the site moved names itself and its posts as the fixture's does.
func TestAFeedAndItsPostsKeepTheirNamesWhereverTheyMove(test *testing.T) {
	folder := fixtures.Copy(test, fixtures.ContentFolder(test))
	fixtures.ReplaceIn(test, folder, profileFile, fixtureBase, movedBase)
	if err := os.Rename(filepath.Join(folder, postsFolder, fixturePostSlug), filepath.Join(folder, postsFolder, movedSlug)); err != nil {
		test.Fatalf("rename the fixture post's folder: %v", err)
	}
	fixtures.ReplaceIn(test, folder, fixtureSeriesFile, fixturePostSlug, movedSlug)
	want, got := namesOf(test, fixtures.LoadedContent(test)), namesOf(test, fixtures.LoadedFrom(test, folder))
	if !reflect.DeepEqual(got, want) {
		test.Errorf("moved, the blog's feed and its posts are named %q, want %q", got, want)
	}
}

// feedsOf are the feeds of a snapshot's site as the public reads it on the tests' day: the blog's, and its series'.
func feedsOf(snapshot *content.Snapshot) []compose.Feed {
	return compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: false}).Own.Feeds
}

// namesOf are the ids of the blog's feed of a snapshot's site, its own and then its posts'.
func namesOf(test *testing.T, snapshot *content.Snapshot) []string {
	read := readAtom(test, Atom(feedsOf(snapshot)[0], fixtures.Site(snapshot), bodyStub{}))
	names := read.IDs
	for _, entry := range read.Entries {
		names = append(names, entry.IDs...)
	}
	return names
}

// readAtom is a feed's text as RFC 4287 reads it.
func readAtom(test *testing.T, written string) readFeed {
	test.Helper()
	var read readFeed
	if err := xml.Unmarshal([]byte(written), &read); err != nil {
		test.Fatalf("the feed reads as no XML: %v", err)
	}
	return read
}

// oneMoment is whether a list holds one moment, as RFC 3339 writes it.
func oneMoment(moments []string) bool {
	if len(moments) != expectedSingleValue {
		return false
	}
	_, err := time.Parse(time.RFC3339, moments[0])
	return err == nil
}

// linksTo is whether links hold one of a relation, to an address.
func linksTo(links []readLink, relation string) bool {
	for _, link := range links {
		if link.Relation == relation && link.Address != "" {
			return true
		}
	}
	return false
}

// readSitemap is a sitemap as sitemaps.org reads one: each page's whole address and the day its text changed.
type readSitemap struct {
	Pages []struct {
		Address string `xml:"loc"`
		Changed string `xml:"lastmod"`
	} `xml:"url"`
}

// A sitemap lists the pages a search engine may index, each by its whole address and the day its text changed, and no
// page it may not: not an older version of a post, nor a list filtered by a tag.
func TestTheSitemapListsTheIndexedPagesAlone(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	site := fixtures.Site(snapshot)
	composed := compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: false})
	var read readSitemap
	if err := xml.Unmarshal([]byte(Sitemap(composed.IndexedPages(), site)), &read); err != nil {
		test.Fatalf("the sitemap reads as no XML: %v", err)
	}
	listed, days := []string{}, []string{}
	for _, page := range read.Pages {
		listed = append(listed, page.Address)
		days = append(days, page.Changed)
	}
	wanted := []string{}
	for _, indexed := range composed.IndexedPages() {
		wanted = append(wanted, site.Address(indexed.Page, routes.FormatChosen))
	}
	if !slices.Equal(listed, wanted) || len(listed) == 0 {
		test.Errorf("the sitemap lists %q, want the indexed pages, %q", listed, wanted)
	}
	for _, day := range days {
		if _, err := time.Parse(time.DateOnly, day); day != "" && err != nil {
			test.Errorf("the sitemap gives %q as the day a page changed, want a day or none", day)
		}
	}
	notIndexed := []document.Page{}
	for _, older := range composed.Own.Versions {
		notIndexed = append(notIndexed, older.Document.Head.Page)
	}
	for _, filtered := range composed.Own.Filtered {
		notIndexed = append(notIndexed, filtered.Document.Head.Page)
	}
	for _, page := range notIndexed {
		if address := site.Address(page, routes.FormatChosen); slices.Contains(listed, address) {
			test.Errorf("the sitemap lists %q, which a search engine may not index", address)
		}
	}
}

// robots.txt names the sitemap, by its whole address, and the index for a language model, by its whole address.
func TestRobotsNamesTheSitemapAndTheIndex(test *testing.T) {
	site := fixtures.Site(fixtures.LoadedContent(test))
	written := Robots(site)
	for _, address := range []string{site.CrawlerAddress(routes.CrawlerSitemap), site.Address(document.PageOf(document.PageIndex), routes.FormatMarkdown)} {
		if !strings.Contains(written, address) {
			test.Errorf("robots.txt = %q, want it to name %q", written, address)
		}
	}
}
