package card

import (
	"slices"
	"testing"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
)

// The fixture's post, its folder and its file, and where it says it is published
const (
	fixturePostSlug = "reading-slowly"
	fixturePostFile = "posts/reading-slowly/post.en.md"
	publishedStatus = "status: published"
	unlistedStatus  = "status: unlisted"
	fixtureDraft    = "notes-on-tools"
	olderVersion    = "2026-11-10"
	russian         = "ru"
)

// The cards' mark in the fixture, the blog's name in the site's own language, and the commands that reach its pages
// over ssh: the site's own, the list's, the post's by its number and its translation's
const (
	fixtureMark   = "blog"
	fixtureWayIn  = "ssh example.test"
	listWay       = "ssh blog@example.test"
	postWay       = "ssh blog/1@example.test"
	translatedWay = "ssh ru/blog/1@example.test"
)

// Each page a preview shows has the facts of its card, read off its document, the command that reaches it over ssh its
// way in: the résumé, a project, the blog's list by year and by series, a post, its series the one its page shows, an
// unlisted post, which a preview shows too, and a translation. A tab has none of its own: its page's card stands for
// it.
func TestEachPageAPreviewShowsHasTheFactsOfItsCard(test *testing.T) {
	site := siteOf(fixtures.LoadedContent(test), false)
	unlisted := siteOf(fixtures.LoadedFrom(test, unlistedCopy(test)), false)
	post := Post{
		Mark: fixtureMark, Day: "10 Nov 2026", Series: "Reading", Title: "Reading slowly", Lead: "Why a page read twice is read once.",
		WayIn: postWay,
	}
	list := List{Mark: fixtureMark, Line: "What the writer reads, and how.", WayIn: listWay}
	cases := []struct {
		name string
		site compose.Site
		page document.Page
		want Facts
	}{
		{
			name: "the résumé", site: site, page: document.PageOf(document.PageResume),
			want: Resume{Name: "Mira Example", Line: "Software Engineer", WayIn: fixtureWayIn},
		},
		{
			name: "a project", site: site, page: projectPage("tidy-tool"),
			want: Project{Name: "tidy-tool", Line: "Tidies files.", WayIn: fixtureWayIn},
		},
		{name: "the list by year", site: site, page: document.PageOf(document.PageBlog), want: list},
		{
			name: "the list by series", site: site, page: document.PageOf(document.PageBlogSeries),
			want: List{Mark: fixtureMark, Line: list.Line, WayIn: "ssh blog/series@example.test"},
		},
		{name: "a post", site: site, page: document.PostPage(fixturePostSlug), want: post},
		{
			name: "an unlisted post, whose page shows no series", site: unlisted, page: document.PostPage(fixturePostSlug),
			want: Post{Mark: fixtureMark, Day: post.Day, Series: "", Title: post.Title, Lead: post.Lead, WayIn: postWay},
		},
		{
			name: "a translation", site: site, page: document.PostPage(fixturePostSlug).InLanguage(russian),
			want: Post{
				Mark: fixtureMark, Day: "15 нояб. 2026", Series: "Чтение", Title: "Медленное чтение",
				Lead: "Почему страницу, прочитанную дважды, читают один раз.", WayIn: translatedWay,
			},
		},
		{
			name: "the list in a translation", site: site, page: document.PageOf(document.PageBlog).InLanguage(russian),
			want: List{Mark: fixtureMark, Line: "Что читает автор, и как.", WayIn: "ssh ru/blog@example.test"},
		},
		{name: "a tab of the résumé", site: site, page: resumeTab("experience"), want: nil},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			composed := fixtures.DocumentOf(test, testCase.site.Served(), testCase.page)
			got, _ := NewWriter(testCase.site).FactsOf(composed)
			if unmarked(got) != unmarked(testCase.want) {
				test.Errorf("the facts of %+v = %+v, want %+v", testCase.page, got, testCase.want)
			}
		})
	}
}

// unmarked are the facts of a card without the cards' mark, the blog's name in the site's own words.
func unmarked(facts Facts) Facts {
	switch typed := facts.(type) {
	case List:
		typed.Mark = ""
		return typed
	case Post:
		typed.Mark = ""
		return typed
	}
	return facts
}

// A page shows its own card, a tab its page's; a page no preview shows shows none: an older version of a post, which a
// newer stands over, a filtered list, a view of the list, and a draft, which its author alone reads.
func TestAPageShowsItsOwnCardOrItsPagesOrNone(test *testing.T) {
	site := siteOf(fixtures.LoadedContent(test), false)
	drafts := siteOf(fixtures.LoadedContent(test), true)
	none := document.PageOf(document.PageNone)
	cases := []struct {
		name string
		site compose.Site
		page document.Page
		want document.Page
	}{
		{name: "the résumé", site: site, page: document.PageOf(document.PageResume), want: document.PageOf(document.PageResume)},
		{name: "a tab of the résumé", site: site, page: resumeTab("experience"), want: document.PageOf(document.PageResume)},
		{name: "a post", site: site, page: document.PostPage(fixturePostSlug), want: document.PostPage(fixturePostSlug)},
		{name: "an older version", site: site, page: document.PostPage(fixturePostSlug).OlderVersion(olderVersion), want: none},
		{name: "a filtered list", site: site, page: document.PageOf(document.PageBlog).FilteredBy("reading"), want: none},
		{name: "a draft", site: drafts, page: document.PostPage(fixtureDraft), want: none},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := fixtures.DocumentOf(test, testCase.site.Served(), testCase.page).Head.CardPage(); got != testCase.want {
				test.Errorf("the card %+v shows = %+v, want %+v", testCase.page, got, testCase.want)
			}
		})
	}
}

// A site's cards are one for each page a preview shows, by the path the page is served at, in each language: a tab
// shares its page's, and a draft, which its author alone reads, an older version and a filtered list have none.
func TestASiteHasACardForEachPageAPreviewShows(test *testing.T) {
	want := []string{
		"/", "/p/tidy-tool", "/blog", "/blog/series", "/blog/reading-slowly", "/ru/blog", "/ru/blog/series", "/ru/blog/reading-slowly",
	}
	cases := []struct {
		name   string
		drafts bool
	}{
		{name: "the public's site", drafts: false},
		{name: "the author's site, with the drafts", drafts: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			got := []string{}
			for _, drawn := range CardsOf(siteOf(fixtures.LoadedContent(test), testCase.drafts)) {
				got = append(got, drawn.Path)
			}
			if !slices.Equal(got, want) {
				test.Errorf("the cards' paths = %q, want %q", got, want)
			}
		})
	}
}

// siteOf is the site of a snapshot as it is read on the tests' day, by the public, or by its author with the drafts.
func siteOf(snapshot *content.Snapshot, drafts bool) compose.Site {
	return compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: drafts})
}

// unlistedCopy is a copy of the fixture content whose post is unlisted.
func unlistedCopy(test *testing.T) string {
	test.Helper()
	folder := fixtures.Copy(test, fixtures.ContentFolder(test))
	fixtures.ReplaceIn(test, folder, fixturePostFile, publishedStatus, unlistedStatus)
	return folder
}

// resumeTab is a tab of the résumé, by its name.
func resumeTab(tab string) document.Page {
	return document.Page{Kind: document.PageResume, Slug: "", Tab: tab, Revision: "", Translation: document.Untranslated}
}

// projectPage is a project's page.
func projectPage(slug string) document.Page {
	return document.Page{Kind: document.PageProject, Slug: slug, Tab: "", Revision: "", Translation: document.Untranslated}
}
