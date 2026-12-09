package compose

import (
	"slices"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// A page of the blog is reached over ssh as the user the session opens it for (D26): a post by its slug, in its
// language's folder, a list by its path; any other page by the site's own command, which opens the résumé.
func TestAPageIsReachedOverSSHByTheNameItsSessionOpens(test *testing.T) {
	site := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay())
	cases := []struct {
		name string
		page document.Page
		want string
	}{
		{name: "the résumé", page: document.PageOf(document.PageResume), want: "ssh example.test"},
		{name: "a project", page: document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: "", Revision: "", Translation: ""}, want: "ssh example.test"},
		{name: "the list", page: document.PageOf(document.PageBlog), want: "ssh blog@example.test"},
		{name: "the list by series", page: document.PageOf(document.PageBlogSeries), want: "ssh blog/series@example.test"},
		{name: "the list filtered by a tag", page: document.PageOf(document.PageBlog).FilteredBy("reading"), want: "ssh blog@example.test"},
		{name: "a post", page: document.PostPage(fixturePostSlug), want: "ssh blog/reading-slowly@example.test"},
		{name: "a translation", page: document.PostPage(fixturePostSlug).InLanguage("ru"), want: "ssh ru/blog/reading-slowly@example.test"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			head := fixtures.DocumentOf(test, site.served, testCase.page).Head
			frame := site.Frames()[testCase.page.Translation]
			if got := frame.SSHWayTo(head).Command.Text; got != testCase.want {
				test.Errorf("the ssh way to %+v = %q, want %q", testCase.page, got, testCase.want)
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

// A version stands in the frame's word for where it stands for its reader: the current one, an older one read, and no
// word for any other.
func TestAVersionIsStatedByItsStandForItsReader(test *testing.T) {
	frame := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Frames()[""]
	cases := []struct {
		name    string
		version document.PostVersion
		want    string
	}{
		{name: "the current version", version: document.PostVersion{Current: true, Read: true}, want: frame.Words.Current},
		{name: "an older version read", version: document.PostVersion{Current: false, Read: true}, want: frame.Words.VersionRead},
		{name: "an older version not read", version: document.PostVersion{Current: false, Read: false}, want: ""},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := VersionState(frame.Words, testCase.version); got != testCase.want {
				test.Errorf("the state of %s = %q, want %q", testCase.name, got, testCase.want)
			}
		})
	}
}

// A part stands in the frame's word for where it stands for the reader of the part read: read now, to read next, to
// come, and no word for any other part out.
func TestAPartIsStatedByItsStandForItsReader(test *testing.T) {
	frame := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Frames()[""]
	cases := []struct {
		name  string
		state document.PartState
		want  string
	}{
		{name: "the part read", state: document.PartReading, want: frame.Words.Reading},
		{name: "the part to read next", state: document.PartNext, want: frame.Words.Next},
		{name: "a part to come", state: document.PartToCome, want: frame.Words.Soon},
		{name: "any other part out", state: document.PartOut, want: ""},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := PartState(frame.Words, testCase.state); got != testCase.want {
				test.Errorf("the state of %s = %q, want %q", testCase.name, got, testCase.want)
			}
		})
	}
}

// A side of a post's foot is named by the part its neighbour is where the neighbour is one of a series, and by the
// side's own name otherwise.
func TestASideOfAPostsFootIsNamedByItsPart(test *testing.T) {
	frame := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Frames()[""]
	side := SideWords{Name: "older", None: "the first"}
	cases := []struct {
		name      string
		neighbour *document.Neighbour
		want      string
	}{
		{name: "a part of a series", neighbour: &document.Neighbour{Part: 4}, want: frame.Words.Part.Fill("4")},
		{name: "a post outside a series", neighbour: &document.Neighbour{Part: 0}, want: side.Name},
		{name: "no neighbour", neighbour: nil, want: side.Name},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := PaneName(frame.Words, side, testCase.neighbour); got != testCase.want {
				test.Errorf("the name of the side holding %s = %q, want %q", testCase.name, got, testCase.want)
			}
		})
	}
}

// The blog's windows are its list and, where a post is read beside it, that post by its slug.
func TestTheBlogsWindowsAreTheListAndThePostBeside(test *testing.T) {
	frame := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Frames()[""]
	list, post := document.PageOf(document.PageBlog), document.PostPage(fixturePostSlug)
	cases := []struct {
		name string
		post document.Page
		want []Window
	}{
		{name: "a list alone", post: document.PageOf(document.PageNone), want: []Window{{Name: frame.Words.ListWindow, Page: list}}},
		{name: "a post beside the list", post: post, want: []Window{{Name: frame.Words.ListWindow, Page: list}, {Name: fixturePostSlug, Page: post}}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := frame.BlogWindows(list, testCase.post); !slices.Equal(got, testCase.want) {
				test.Errorf("the windows of %s = %+v, want %+v", testCase.name, got, testCase.want)
			}
		})
	}
}

// A session holds the pages of its part of the site: the blog's those of the blog, the site's any other.
func TestASessionHoldsThePagesOfItsPartOfTheSite(test *testing.T) {
	frame := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Frames()[""]
	cases := []struct {
		name string
		page document.Page
		want []bool
	}{
		{name: "a post", page: document.PostPage(fixturePostSlug), want: []bool{false, true}},
		{name: "the blog's list", page: document.PageOf(document.PageBlog), want: []bool{false, true}},
		{name: "the résumé", page: document.PageOf(document.PageResume), want: []bool{true, false}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			got := []bool{}
			for _, session := range frame.Sessions {
				got = append(got, session.Holds(testCase.page))
			}
			if !slices.Equal(got, testCase.want) {
				test.Errorf("the sessions holding %s = %v, want %v", testCase.name, got, testCase.want)
			}
		})
	}
}
