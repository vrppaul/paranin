package compose

import (
	"maps"
	"slices"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// A page of the blog is reached over ssh as the user the session opens it for (D26): a post by its number, in its
// language's folder, a list by its path; any other page by the site's own command, which opens the résumé. The way
// says what it gives in the page's own words, in its language: a post, the blog or the résumé.
func TestAPageIsReachedOverSSHByTheNameItsSessionOpens(test *testing.T) {
	site := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay())
	cases := []struct {
		name  string
		page  document.Page
		want  string
		gives string
	}{
		{name: "the résumé", page: document.PageOf(document.PageResume), want: "ssh example.test", gives: "The résumé as an app in a terminal."},
		{name: "a project", page: document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: "", Revision: "", Translation: ""}, want: "ssh example.test", gives: "The résumé as an app in a terminal."},
		{name: "the list", page: document.PageOf(document.PageBlog), want: "ssh blog@example.test", gives: "The blog in a terminal."},
		{name: "the list by series", page: document.PageOf(document.PageBlogSeries), want: "ssh blog/series@example.test", gives: "The blog in a terminal."},
		{name: "the list filtered by a tag", page: document.PageOf(document.PageBlog).FilteredBy("reading"), want: "ssh blog@example.test", gives: "The blog in a terminal."},
		{name: "a post", page: document.PostPage(fixturePostSlug), want: "ssh blog/1@example.test", gives: "This post in a terminal."},
		{name: "a translation", page: document.PostPage(fixturePostSlug).InLanguage("ru"), want: "ssh ru/blog/1@example.test", gives: "Этот пост в терминале."},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			head := fixtures.DocumentOf(test, site.served, testCase.page).Head
			frame := site.Frames()[testCase.page.Translation]
			way := frame.SSHWayTo(head)
			if way.Command.Text != testCase.want || way.Gives != testCase.gives {
				test.Errorf("the ssh way to %+v = %q giving %q, want %q giving %q", testCase.page, way.Command.Text, way.Gives, testCase.want, testCase.gives)
			}
		})
	}
}

// A session is opened over ssh where it starts, as the page it starts at is reached: the blog's as the user its list
// is, the site's own by the site's command, in each language's frame.
func TestASessionIsOpenedOverSSHAtItsStart(test *testing.T) {
	cases := []struct {
		name     string
		language string
		want     []string
	}{
		{name: "the site's own language", language: "", want: []string{"ssh example.test", "ssh blog@example.test"}},
		{name: "a translation", language: "ru", want: []string{"ssh example.test", "ssh ru/blog@example.test"}},
	}
	site := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay())
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			frame := site.Frames()[testCase.language]
			got := []string{}
			for _, session := range frame.Sessions {
				got = append(got, frame.SSHWayToSession(session).Command.Text)
			}
			if !slices.Equal(got, testCase.want) {
				test.Errorf("the sessions' ssh commands = %q, want %q", got, testCase.want)
			}
		})
	}
}

// The site is named after its person, as the profile writes the name, its marks read and gone, in every language's
// frame alike.
func TestTheSiteIsNamedAfterItsPerson(test *testing.T) {
	marked := *fixtures.LoadedContent(test)
	marked.Profile.Person.Name = "==Mira== Example"
	for _, composed := range SiteOf(Prepare(&marked), publicOnTheDay()).Blogs() {
		if got, want := composed.Frame.SiteName, "Mira Example"; got != want {
			test.Errorf("the site's name in the frame of %q = %q, want %q", composed.Frame.Words.Tag(), got, want)
		}
	}
}

// A moment before the fixture's post comes out, when no post is out yet
const beforeThePost = "2026-01-01T00:00+00:00"

// The blog's session holds nothing until a post is out, and the site's always holds the résumé: each session by where
// it starts.
func TestTheBlogsSessionHoldsNothingUntilAPostIsOut(test *testing.T) {
	resume, blog := document.PageOf(document.PageResume), document.PageOf(document.PageBlog)
	cases := []struct {
		name   string
		reader Audience
		want   map[document.Page]bool
	}{
		{name: "a post out", reader: publicOnTheDay(), want: map[document.Page]bool{resume: false, blog: false}},
		{name: "no post out", reader: Audience{At: fixtures.MomentOf(test, beforeThePost), Drafts: false}, want: map[document.Page]bool{resume: false, blog: true}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			got := map[document.Page]bool{}
			for _, session := range SiteOf(Prepare(fixtures.LoadedContent(test)), testCase.reader).Own.Frame.Sessions {
				got[session.Start] = session.Empty
			}
			if !maps.Equal(got, testCase.want) {
				test.Errorf("the sessions, empty by where they start = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
