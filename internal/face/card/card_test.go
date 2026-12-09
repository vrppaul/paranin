package card

import (
	"reflect"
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
	russian         = "ru"
)

// The commands that reach the fixture's pages over ssh: the site's own, the list's, the post's by its number and its
// translation's
const (
	fixtureWayIn  = "ssh example.test"
	listWay       = "ssh blog@example.test"
	postWay       = "ssh blog/reading-slowly@example.test"
	translatedWay = "ssh ru/blog/reading-slowly@example.test"
)

// Each page a preview shows has the facts of its card, read off its document, the command that reaches it over ssh its
// way in: the résumé, a project, the blog's list by year and by series, a post, its series the one its page shows, an
// unlisted post, which a preview shows too, and a translation. A tab has none of its own: its page's card stands for
// it.
func TestEachPageAPreviewShowsHasTheFactsOfItsCard(test *testing.T) {
	site := siteOf(fixtures.LoadedContent(test), false)
	unlisted := siteOf(fixtures.LoadedFrom(test, unlistedCopy(test)), false)
	// the cards' mark is the blog's name in the site's own words, which the same site gives the facts
	mark := site.Own.Frame.Words.Blog
	post := Post{
		Mark: mark, Day: "10 Nov 2026", Series: "Reading", Title: "Reading slowly", Lead: "Why a page read twice is read once.",
		WayIn: postWay,
	}
	list := List{Mark: mark, Line: "What the writer reads, and how.", WayIn: listWay}
	cases := []struct {
		name string
		site compose.Site
		page document.Page
		want Facts
	}{
		{
			name: "the résumé", site: site, page: document.PageOf(document.PageResume),
			want: Resume{Name: "Mira Example", Role: []string{"Software Engineer", "Go"}, WayIn: fixtureWayIn},
		},
		{
			name: "a project", site: site, page: projectPage("tidy-tool"),
			want: Project{Name: "tidy-tool", Line: "Tidies files.", WayIn: fixtureWayIn},
		},
		{name: "the list by year", site: site, page: document.PageOf(document.PageBlog), want: list},
		{
			name: "the list by series", site: site, page: document.PageOf(document.PageBlogSeries),
			want: List{Mark: mark, Line: list.Line, WayIn: "ssh blog/series@example.test"},
		},
		{name: "a post", site: site, page: document.PostPage(fixturePostSlug), want: post},
		{
			name: "an unlisted post, whose page shows no series", site: unlisted, page: document.PostPage(fixturePostSlug),
			want: Post{Mark: mark, Day: post.Day, Series: "", Title: post.Title, Lead: post.Lead, WayIn: postWay},
		},
		{
			name: "a translation", site: site, page: document.PostPage(fixturePostSlug).InLanguage(russian),
			want: Post{
				Mark: mark, Day: "15 нояб. 2026", Series: "Чтение", Title: "Медленное чтение",
				Lead: "Почему страницу, прочитанную дважды, читают один раз.", WayIn: translatedWay,
			},
		},
		{
			name: "the list in a translation", site: site, page: document.PageOf(document.PageBlog).InLanguage(russian),
			want: List{Mark: mark, Line: "Что читает автор, и как.", WayIn: "ssh ru/blog@example.test"},
		},
		{name: "a tab of the résumé", site: site, page: resumeTab("experience"), want: nil},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			composed := fixtures.DocumentOf(test, testCase.site.Served(), testCase.page)
			got, _ := NewWriter(testCase.site).FactsOf(composed)
			if !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("the facts of %+v = %+v, want %+v", testCase.page, got, testCase.want)
			}
		})
	}
}

// A tab of the résumé shows its page's card; the pages with none of their own are held by the site's cards below.
func TestATabShowsItsPagesCard(test *testing.T) {
	site := siteOf(fixtures.LoadedContent(test), false)
	want := document.PageOf(document.PageResume)
	if got := fixtures.DocumentOf(test, site.Served(), resumeTab("experience")).Head.CardPage(); got != want {
		test.Errorf("the card a tab shows = %+v, want its page's %+v", got, want)
	}
}

// A site's cards are one for each page a preview shows, by the path the page is served at, in each language: a tab
// shares its page's, and a draft, which its author alone reads, an older version and a filtered list have none.
func TestASiteHasACardForEachPageAPreviewShows(test *testing.T) {
	want := []string{
		"/", "/projects/tidy-tool", "/blog", "/blog/series", "/blog/reading-slowly", "/ru/blog", "/ru/blog/series", "/ru/blog/reading-slowly",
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
