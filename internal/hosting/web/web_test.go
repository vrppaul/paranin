package web

import (
	"bytes"
	"image"
	"image/png"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"golang.org/x/net/html"

	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/release"
)

// The build's fixture's stylesheet and script, which every page a browser reads includes
const (
	stylesheetPath = "/assets/site-fixture.css"
	scriptPath     = "/assets/site-fixture.js"
)

// The cards' fixture's card of every page but the résumé, where the site serves it
const cardPath = "/cards/page-fixture.png"

// The fixture post's slug, and its picture: its file in the content's folder, and where the site serves it
const (
	fixturePostSlug = "reading-slowly"
	pictureFile     = "posts/reading-slowly/margin.png"
	picturePath     = "/blog/reading-slowly/margin.png"
)

// Each page is served at its address in each format, the index at llms.txt as plain text, as agents read it, and
// robots.txt and the sitemap at the paths a crawler asks for them by.
func TestEveryPageIsServedAtItsAddress(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	const (
		markdown = "text/markdown; charset=utf-8"
		manual   = "text/plain; charset=utf-8"
		browsed  = "text/html; charset=utf-8"
		atom     = "application/atom+xml; charset=utf-8"
		picture  = "image/png"
	)
	cases := []struct {
		name        string
		path        string
		status      int
		contentType string
	}{
		{name: "the résumé", path: "/index.md", status: http.StatusOK, contentType: markdown},
		{name: "a project's page", path: "/projects/tidy-tool.md", status: http.StatusOK, contentType: markdown},
		{name: "the résumé as a manual", path: "/index.txt", status: http.StatusOK, contentType: manual},
		{name: "a project's page as a manual", path: "/projects/tidy-tool.txt", status: http.StatusOK, contentType: manual},
		{name: "the contact page", path: "/contact.md", status: http.StatusOK, contentType: markdown},
		{name: "the contact page as a manual", path: "/contact.txt", status: http.StatusOK, contentType: manual},
		{name: "the contact page, chosen", path: "/contact", status: http.StatusOK, contentType: browsed},
		{name: "the index", path: "/llms.txt", status: http.StatusOK, contentType: manual},
		{name: "robots.txt", path: "/robots.txt", status: http.StatusOK, contentType: manual},
		{name: "the sitemap", path: "/sitemap.xml", status: http.StatusOK, contentType: "application/xml; charset=utf-8"},
		{name: "a post", path: "/blog/reading-slowly.md", status: http.StatusOK, contentType: markdown},
		{name: "a post as a manual", path: "/blog/reading-slowly.txt", status: http.StatusOK, contentType: manual},
		{name: "an older version", path: "/blog/reading-slowly/2026-11-10.md", status: http.StatusOK, contentType: markdown},
		{name: "an older version as a manual", path: "/blog/reading-slowly/2026-11-10.txt", status: http.StatusOK, contentType: manual},
		{name: "an older version, chosen", path: "/blog/reading-slowly/2026-11-10", status: http.StatusOK, contentType: browsed},
		{name: "a post's picture beside its older version", path: "/blog/reading-slowly/margin.png", status: http.StatusOK, contentType: picture},
		{name: "the blog's list", path: "/blog.md", status: http.StatusOK, contentType: markdown},
		{name: "the blog's list as a manual", path: "/blog.txt", status: http.StatusOK, contentType: manual},
		{name: "the list by series", path: "/blog/series.md", status: http.StatusOK, contentType: markdown},
		{name: "the list by series as a manual", path: "/blog/series.txt", status: http.StatusOK, contentType: manual},
		{name: "the list filtered by a tag", path: "/blog.md?tag=terminals", status: http.StatusOK, contentType: markdown},
		{name: "the list filtered, chosen", path: "/blog?tag=reading", status: http.StatusOK, contentType: browsed},
		{name: "the experience filtered by a technology", path: "/experience.md?technology=docker", status: http.StatusOK, contentType: markdown},
		{name: "the experience filtered, chosen", path: "/experience?technology=docker", status: http.StatusOK, contentType: browsed},
		{name: "the blog's feed", path: "/blog.atom", status: http.StatusOK, contentType: atom},
		{name: "a series' feed, each post's body whole", path: "/blog/series/reading.atom", status: http.StatusOK, contentType: atom},
		{name: "the feed of no series", path: "/blog/series/aloud.atom", status: http.StatusNotFound, contentType: browsed},
		{name: "a translation", path: "/ru/blog/reading-slowly.md", status: http.StatusOK, contentType: markdown},
		{name: "a translation as a manual", path: "/ru/blog/reading-slowly.txt", status: http.StatusOK, contentType: manual},
		{name: "a translation's picture", path: "/ru/blog/reading-slowly/margin.png", status: http.StatusOK, contentType: picture},
		{name: "the list in a language", path: "/ru/blog.md", status: http.StatusOK, contentType: markdown},
		{name: "the list in a language, filtered", path: "/ru/blog.md?tag=reading", status: http.StatusOK, contentType: markdown},
		{name: "the blog's feed in a language", path: "/ru/blog.atom", status: http.StatusOK, contentType: atom},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			response := serve(server, http.MethodGet, testCase.path, "", "")
			if response.Code != testCase.status || response.Header().Get("Content-Type") != testCase.contentType {
				test.Errorf("GET %s = %d %q, want %d %q", testCase.path, response.Code, response.Header().Get("Content-Type"),
					testCase.status, testCase.contentType)
			}
		})
	}
}

// Each address serves the page of its title: what the content hands in, a title or a name, arrives in the body.
func TestEachAddressServesTheTitleOfItsPage(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	cases := []struct {
		name  string
		path  string
		holds string
	}{
		{name: "the résumé", path: "/index.md", holds: "# Mira Example"},
		{name: "a project's page", path: "/projects/tidy-tool.md", holds: "# tidy-tool"},
		{name: "a post", path: "/blog/reading-slowly.md", holds: "# Reading slowly"},
		{name: "an older version", path: "/blog/reading-slowly/2026-11-10.md", holds: "# Slow reading"},
		{name: "an older version, chosen", path: "/blog/reading-slowly/2026-11-10", holds: "Slow reading"},
		{name: "the experience filtered by a technology", path: "/experience.md?technology=docker", holds: "## Northwind"},
		{name: "a translation", path: "/ru/blog/reading-slowly.md", holds: "# Медленное чтение"},
		{name: "a translation as a manual", path: "/ru/blog/reading-slowly.txt", holds: "Медленное чтение"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if body := serve(server, http.MethodGet, testCase.path, "", "").Body.String(); !strings.Contains(body, testCase.holds) {
				test.Errorf("GET %s = %q, want it to hold %q", testCase.path, body, testCase.holds)
			}
		})
	}
}

// A tab of a page is served alone at its own address in each format, and as the reader asks at the address it is
// known by: what it holds, with none of the tabs beside it.
func TestATabIsServedAlone(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	const (
		markdown = "text/markdown; charset=utf-8"
		manual   = "text/plain; charset=utf-8"
		browsed  = "text/html; charset=utf-8"
		// a line of the résumé's opening tab
		resumeOpening = "Writes software for people who read it."
	)
	cases := []struct {
		name        string
		path        string
		accept      string
		contentType string
		holds       string
		lacks       string
	}{
		{name: "a tab of the résumé in markdown", path: "/experience.md", accept: "", contentType: markdown, holds: "# Experience\n\nShips tools a team", lacks: resumeOpening},
		{name: "a tab of the résumé as a manual", path: "/experience.txt", accept: "", contentType: manual, holds: "Northwind", lacks: resumeOpening},
		{name: "a tab of the résumé, chosen as a manual", path: "/experience", accept: "text/plain", contentType: manual, holds: "Northwind", lacks: resumeOpening},
		{name: "a tab of the résumé in a browser", path: "/experience", accept: "text/html", contentType: browsed, holds: "Northwind", lacks: resumeOpening},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			response := serve(server, http.MethodGet, testCase.path, testCase.accept, "")
			body := response.Body.String()
			if response.Code != http.StatusOK || response.Header().Get("Content-Type") != testCase.contentType ||
				!strings.Contains(body, testCase.holds) || strings.Contains(body, testCase.lacks) {
				test.Errorf("GET %s, Accept %q = %d %q %q; want %d %q holding %q and not %q", testCase.path, testCase.accept,
					response.Code, response.Header().Get("Content-Type"), body, http.StatusOK, testCase.contentType, testCase.holds, testCase.lacks)
			}
		})
	}
}

// The agents a test's request is sent by: a terminal's client, and one no list names; and the Accept a browser sends
const (
	curlAgent     = "curl/8.5.0"
	unknownAgent  = "ExampleBot/1.0 (+https://example.test/bot)"
	browserAccept = "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"
)

// What a negotiated answer says a cache keeps one copy for each of
const negotiatedVary = "Accept, User-Agent"

// At a page's own address the reader's request chooses the format: where it names none by its exact type but to refuse
// it, its agent's own, the manual for a terminal's client and HTML for anyone else; otherwise the format it ranks
// highest, one it names before one a wildcard reaches, markdown before the manual before HTML among those it names, and
// the agent's own first among those a wildcard reaches; and a cache keeps one copy for each Accept and User-Agent.
func TestTheReaderChoosesTheFormat(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	const (
		markdown = "text/markdown; charset=utf-8"
		manual   = "text/plain; charset=utf-8"
		browsed  = "text/html; charset=utf-8"
	)
	cases := []struct {
		name        string
		path        string
		accept      string
		userAgent   string
		contentType string
	}{
		{name: "anything, from an agent no list names", path: "/", accept: "*/*", userAgent: unknownAgent, contentType: browsed},
		{name: "nothing asked, from an agent no list names", path: "/", accept: "", userAgent: unknownAgent, contentType: browsed},
		{name: "nothing asked, from no agent", path: "/", accept: "", userAgent: "", contentType: browsed},
		{name: "curl, taking anything", path: "/", accept: "*/*", userAgent: curlAgent, contentType: manual},
		{name: "curl, asking for nothing", path: "/", accept: "", userAgent: curlAgent, contentType: manual},
		{name: "a terminal's client in capitals", path: "/", accept: "*/*", userAgent: "CURL/8.5.0", contentType: manual},
		{name: "an agent whose name opens with a terminal's", path: "/", accept: "*/*", userAgent: "curlish/1.0", contentType: browsed},
		{name: "an agent asking for markdown", path: "/", accept: "text/markdown", userAgent: "", contentType: markdown},
		{name: "a terminal asking for markdown", path: "/", accept: "text/markdown", userAgent: curlAgent, contentType: markdown},
		{name: "a request asking for plain text", path: "/", accept: "text/plain", userAgent: "", contentType: manual},
		{name: "a terminal asking for HTML before anything", path: "/", accept: "text/html, */*", userAgent: curlAgent, contentType: browsed},
		{name: "HTML before anything, from an agent no list names", path: "/", accept: "text/html, */*", userAgent: unknownAgent, contentType: browsed},
		{name: "markdown and HTML before anything", path: "/", accept: "text/markdown, text/html, */*", userAgent: "", contentType: markdown},
		{name: "markdown refused", path: "/", accept: "text/markdown;q=0, */*", userAgent: unknownAgent, contentType: browsed},
		{name: "markdown refused, by a terminal", path: "/", accept: "text/markdown;q=0, */*", userAgent: curlAgent, contentType: manual},
		{name: "HTML refused, and anything taken", path: "/", accept: "text/html;q=0, */*", userAgent: unknownAgent, contentType: markdown},
		{name: "HTML refused by a terminal, and nothing named", path: "/", accept: "text/html;q=0", userAgent: curlAgent, contentType: manual},
		{name: "markdown among others", path: "/", accept: "text/html;q=0.9, text/markdown", userAgent: "", contentType: markdown},
		{name: "plain text ranked above markdown", path: "/", accept: "text/plain, text/markdown;q=0.1", userAgent: "", contentType: manual},
		{name: "markdown ranked above plain text", path: "/", accept: "text/markdown, text/plain;q=0.5", userAgent: "", contentType: markdown},
		{name: "all of a family", path: "/", accept: "text/*", userAgent: unknownAgent, contentType: browsed},
		{name: "all of a family, by a terminal", path: "/", accept: "text/*", userAgent: curlAgent, contentType: manual},
		{name: "markdown below anything", path: "/", accept: "text/markdown;q=0.5, */*", userAgent: unknownAgent, contentType: browsed},
		{name: "markdown below anything, by a terminal", path: "/", accept: "text/markdown;q=0.5, */*", userAgent: curlAgent, contentType: manual},
		{name: "markdown below its family", path: "/", accept: "text/markdown;q=0.5, text/*", userAgent: unknownAgent, contentType: browsed},
		{name: "a browser asking for HTML", path: "/", accept: "text/html", userAgent: "", contentType: browsed},
		{name: "a browser's own Accept", path: "/", accept: browserAccept, userAgent: "", contentType: browsed},
		{name: "HTML and markdown alike", path: "/", accept: "text/html, text/markdown, text/plain;q=0.1", userAgent: "", contentType: markdown},
		{name: "a project's page in markdown", path: "/projects/tidy-tool", accept: "text/markdown", userAgent: "", contentType: markdown},
		{name: "a project's page as a manual", path: "/projects/tidy-tool", accept: "*/*", userAgent: curlAgent, contentType: manual},
		{name: "a project's page in a browser", path: "/projects/tidy-tool", accept: "text/html", userAgent: "", contentType: browsed},
		{name: "a post in markdown", path: "/blog/reading-slowly", accept: "text/markdown", userAgent: "", contentType: markdown},
		{name: "a post as a manual", path: "/blog/reading-slowly", accept: "*/*", userAgent: curlAgent, contentType: manual},
		{name: "a post in a browser", path: "/blog/reading-slowly", accept: browserAccept, userAgent: "", contentType: browsed},
		{name: "the blog's list in markdown", path: "/blog", accept: "text/markdown", userAgent: "", contentType: markdown},
		{name: "the blog's list in a browser", path: "/blog", accept: "text/html", userAgent: "", contentType: browsed},
		{name: "the list by series in a browser", path: "/blog/series", accept: "text/html", userAgent: "", contentType: browsed},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			response := serve(server, http.MethodGet, testCase.path, testCase.accept, testCase.userAgent)
			header := response.Header()
			if header.Get("Content-Type") != testCase.contentType || header.Get("Vary") != negotiatedVary {
				test.Errorf("GET %s, Accept %q, User-Agent %q = %q, Vary %q; want %q, Vary %q", testCase.path,
					testCase.accept, testCase.userAgent, header.Get("Content-Type"), header.Get("Vary"),
					testCase.contentType, negotiatedVary)
			}
		})
	}
}

// A browser that came in by plain http, as the proxy the server trusts says, is sent for good to the same address on
// the site's own host by https; a terminal's client reads the manual by plain http, as curl follows no redirect by
// itself, and a server that trusts no proxy takes no word of the scheme.
func TestABrowserByPlainHTTPIsSentToHTTPS(test *testing.T) {
	trusting, _ := servedWith(test, fixtures.ContentFolder(test), false, Settings{
		IndexNowKey: "", Letters: &fakeInbox{refusal: nil, taken: nil}, TrustProxy: true, Logger: slog.New(slog.DiscardHandler),
		Recorder: newKeptEvents(), Visitors: testVisitors(test),
	})
	trustingNone := fixtureServer(test, fixtures.ContentFolder(test), false)
	cases := []struct {
		name      string
		server    http.Handler
		scheme    string
		accept    string
		userAgent string
		status    int
		location  string
	}{
		{name: "a browser by plain http", server: trusting, scheme: "http", accept: browserAccept, userAgent: "", status: http.StatusMovedPermanently, location: "https://example.test/blog?series=all"},
		{name: "curl by plain http", server: trusting, scheme: "http", accept: "*/*", userAgent: curlAgent, status: http.StatusOK, location: ""},
		{name: "markdown asked by plain http", server: trusting, scheme: "http", accept: "text/markdown", userAgent: "", status: http.StatusOK, location: ""},
		{name: "a browser by https", server: trusting, scheme: "https", accept: browserAccept, userAgent: "", status: http.StatusOK, location: ""},
		{name: "a browser, no proxy trusted", server: trustingNone, scheme: "http", accept: browserAccept, userAgent: "", status: http.StatusOK, location: ""},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/blog?series=all", nil)
			request.Header.Set("Accept", testCase.accept)
			request.Header.Set("User-Agent", testCase.userAgent)
			request.Header.Set("X-Forwarded-Proto", testCase.scheme)
			response := httptest.NewRecorder()
			testCase.server.ServeHTTP(response, request)
			if response.Code != testCase.status || response.Header().Get("Location") != testCase.location {
				test.Errorf("GET by %s, Accept %q = %d to %q; want %d to %q", testCase.scheme, testCase.accept, response.Code,
					response.Header().Get("Location"), testCase.status, testCase.location)
			}
		})
	}
}

// A browser is told to come by https alone for a year on the answers that came in by https, as the proxy the server
// trusts says, a page, a refusal and a terminal's client among them; never on one that came by plain http, which a
// browser ignores, nor on one of a server that trusts no proxy and so knows nothing of the scheme.
func TestAnswersByHTTPSTellBrowsersToComeByHTTPSAlone(test *testing.T) {
	trusting, _ := servedWith(test, fixtures.ContentFolder(test), false, Settings{
		IndexNowKey: "", Letters: &fakeInbox{refusal: nil, taken: nil}, TrustProxy: true, Logger: slog.New(slog.DiscardHandler),
		Recorder: newKeptEvents(), Visitors: testVisitors(test),
	})
	trustingNone := fixtureServer(test, fixtures.ContentFolder(test), false)
	cases := []struct {
		name      string
		server    http.Handler
		scheme    string
		path      string
		userAgent string
		want      string
	}{
		{name: "a page by https", server: trusting, scheme: "https", path: "/", userAgent: "", want: "max-age=31536000"},
		{name: "no page by https", server: trusting, scheme: "https", path: "/nothing", userAgent: "", want: "max-age=31536000"},
		{name: "the manual by https", server: trusting, scheme: "https", path: "/", userAgent: curlAgent, want: "max-age=31536000"},
		{name: "the manual by plain http", server: trusting, scheme: "http", path: "/", userAgent: curlAgent, want: ""},
		{name: "a browser by plain http", server: trusting, scheme: "http", path: "/", userAgent: "", want: ""},
		{name: "https said, no proxy trusted", server: trustingNone, scheme: "https", path: "/", userAgent: "", want: ""},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			request := httptest.NewRequest(http.MethodGet, testCase.path, nil)
			request.Header.Set("Accept", browserAccept)
			request.Header.Set("User-Agent", testCase.userAgent)
			request.Header.Set("X-Forwarded-Proto", testCase.scheme)
			response := httptest.NewRecorder()
			testCase.server.ServeHTTP(response, request)
			if got := response.Header().Get("Strict-Transport-Security"); got != testCase.want {
				test.Errorf("GET %s by %s, User-Agent %q: Strict-Transport-Security %q; want %q", testCase.path, testCase.scheme,
					testCase.userAgent, got, testCase.want)
			}
		})
	}
}

// Each format of a page names the address the page is known by, whole, so a search engine counts its markdown and
// its manual as that page; the index, which is no page a person reads, names none, nor a filtered list, a part of the
// list and no copy of it, nor an unlisted post, which no search engine indexes.
func TestEveryFormatOfAPageNamesItsCanonicalAddress(test *testing.T) {
	server := unlistedPostServer(test)
	cases := []struct {
		name   string
		path   string
		accept string
		want   string
	}{
		{name: "the résumé in markdown", path: "/index.md", accept: "", want: `<https://example.test/>; rel="canonical"`},
		{name: "the résumé as a manual", path: "/index.txt", accept: "", want: `<https://example.test/>; rel="canonical"`},
		{name: "the résumé, chosen", path: "/", accept: "text/html", want: `<https://example.test/>; rel="canonical"`},
		{name: "a project's page in markdown", path: "/projects/tidy-tool.md", accept: "", want: `<https://example.test/projects/tidy-tool>; rel="canonical"`},
		{name: "a project's page, chosen", path: "/projects/tidy-tool", accept: "*/*", want: `<https://example.test/projects/tidy-tool>; rel="canonical"`},
		{name: "a tab of the résumé in markdown", path: "/experience.md", accept: "", want: `<https://example.test/experience>; rel="canonical"`},
		{name: "a post in markdown", path: "/blog/reading-slowly.md", accept: "", want: `<https://example.test/blog/reading-slowly>; rel="canonical"`},
		{name: "a post, chosen", path: "/blog/reading-slowly", accept: "*/*", want: `<https://example.test/blog/reading-slowly>; rel="canonical"`},
		{name: "a post in a browser", path: "/blog/reading-slowly", accept: "text/html", want: `<https://example.test/blog/reading-slowly>; rel="canonical"`},
		{name: "a translation in markdown", path: "/ru/blog/reading-slowly.md", accept: "", want: `<https://example.test/ru/blog/reading-slowly>; rel="canonical"`},
		{name: "a filtered list in markdown, a part of the list and no copy of it", path: "/blog.md?tag=reading", accept: "", want: ""},
		{name: "a filtered list as a manual", path: "/blog.txt?tag=reading", accept: "", want: ""},
		{name: "a filtered list in a browser", path: "/blog?tag=terminals", accept: "text/html", want: ""},
		{name: "a tab filtered by a technology in a browser", path: "/experience?technology=docker", accept: "text/html", want: ""},
		{name: "a tab filtered by a technology in markdown", path: "/experience.md?technology=docker", accept: "", want: ""},
		{name: "an unlisted post in a browser", path: unlistedPostPath, accept: "text/html", want: ""},
		{name: "an unlisted post in markdown", path: unlistedPostPath + ".md", accept: "", want: ""},
		{name: "an unlisted post as a manual", path: unlistedPostPath + ".txt", accept: "", want: ""},
		{name: "the index", path: "/llms.txt", accept: "", want: ""},
		{name: "no page", path: "/nothing", accept: "", want: ""},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			response := serve(server, http.MethodGet, testCase.path, testCase.accept, "")
			if got := linkedBy(response, `rel="canonical"`); got != testCase.want {
				test.Errorf("GET %s, Accept %q: Link = %q, want %q", testCase.path, testCase.accept, got, testCase.want)
			}
		})
	}
}

// linkedBy is what the Link header of a response names by a relation, the values that end in it, one after another as
// the header writes them; empty where it names none.
func linkedBy(response *httptest.ResponseRecorder, relation string) string {
	values := strings.Split(response.Header().Get("Link"), ", ")
	return strings.Join(slices.DeleteFunc(values, func(value string) bool { return !strings.HasSuffix(value, relation) }), ", ")
}

// Each format of a page leads an agent to llms.txt, which describes the site, and each but markdown to the page's
// markdown copy, an unlisted post's too, which an agent reads in place of the page; llms.txt itself and no page name
// neither.
func TestEveryFormatOfAPageLeadsToTheSitesDescriptionAndItsMarkdown(test *testing.T) {
	server := unlistedPostServer(test)
	const described = `<https://example.test/llms.txt>; rel="describedby"`
	cases := []struct {
		name      string
		path      string
		accept    string
		described string
		markdown  string
	}{
		{name: "the résumé in a browser", path: "/", accept: "text/html", described: described, markdown: `<https://example.test/index.md>; rel="alternate"; type="text/markdown"`},
		{name: "the résumé as a manual", path: "/index.txt", accept: "", described: described, markdown: `<https://example.test/index.md>; rel="alternate"; type="text/markdown"`},
		{name: "the résumé in markdown", path: "/index.md", accept: "", described: described, markdown: ""},
		{name: "a translation in a browser", path: "/ru/blog/reading-slowly", accept: "text/html", described: described, markdown: `<https://example.test/ru/blog/reading-slowly.md>; rel="alternate"; type="text/markdown"`},
		{name: "an unlisted post in a browser", path: unlistedPostPath, accept: "text/html", described: described, markdown: `<https://example.test` + unlistedPostPath + `.md>; rel="alternate"; type="text/markdown"`},
		{name: "the contact page in a browser", path: "/contact", accept: "text/html", described: described, markdown: `<https://example.test/contact.md>; rel="alternate"; type="text/markdown"`},
		{name: "the index", path: "/llms.txt", accept: "", described: "", markdown: ""},
		{name: "no page", path: "/nothing", accept: "text/html", described: "", markdown: ""},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			response := serve(server, http.MethodGet, testCase.path, testCase.accept, "")
			described, markdown := linkedBy(response, `rel="describedby"`), linkedBy(response, `type="text/markdown"`)
			if described != testCase.described || markdown != testCase.markdown {
				test.Errorf("GET %s, Accept %q: Link names %q and %q, want %q and %q", testCase.path, testCase.accept,
					described, markdown, testCase.described, testCase.markdown)
			}
		})
	}
}

// A filtered list, a view of the list and no page of its own, an older version of a post, which a newer stands over,
// an unlisted post, read by whoever has its address, and the privacy page in each language, which answers no search,
// tell a search engine not to index them, in each format; the list itself, and any other page, leaves it free to.
func TestAPageOfNoIndexIsSentForNoSearchEngineToIndex(test *testing.T) {
	server := unlistedPostServer(test)
	cases := []struct {
		name   string
		path   string
		accept string
		want   string
	}{
		{name: "filtered by a tag, in a browser", path: "/blog?tag=reading", accept: "text/html", want: "noindex"},
		{name: "filtered, in markdown", path: "/blog.md?tag=terminals", accept: "", want: "noindex"},
		{name: "filtered, as a manual", path: "/blog.txt?tag=terminals", accept: "", want: "noindex"},
		{name: "a tab filtered by a technology, in a browser", path: "/experience?technology=docker", accept: "text/html", want: "noindex"},
		{name: "a tab filtered by a technology, as a manual", path: "/experience.txt?technology=docker", accept: "", want: "noindex"},
		{name: "the tab", path: "/experience", accept: "text/html", want: ""},
		{name: "the list", path: "/blog", accept: "text/html", want: ""},
		{name: "the list in markdown", path: "/blog.md", accept: "", want: ""},
		{name: "a post", path: "/blog/reading-slowly", accept: "text/html", want: ""},
		{name: "an older version, in a browser", path: "/blog/reading-slowly/2026-11-10", accept: "text/html", want: "noindex"},
		{name: "an older version, in markdown", path: "/blog/reading-slowly/2026-11-10.md", accept: "", want: "noindex"},
		{name: "an older version, as a manual", path: "/blog/reading-slowly/2026-11-10.txt", accept: "", want: "noindex"},
		{name: "an unlisted post, in a browser", path: unlistedPostPath, accept: "text/html", want: "noindex"},
		{name: "an unlisted post, in markdown", path: unlistedPostPath + ".md", accept: "", want: "noindex"},
		{name: "an unlisted post, as a manual", path: unlistedPostPath + ".txt", accept: "", want: "noindex"},
		{name: "the privacy page, in a browser", path: "/privacy", accept: "text/html", want: "noindex"},
		{name: "the privacy page, in markdown", path: "/privacy.md", accept: "", want: "noindex"},
		{name: "the privacy page, as a manual", path: "/privacy.txt", accept: "", want: "noindex"},
		{name: "the privacy page in a language, in a browser", path: "/ru/privacy", accept: "text/html", want: "noindex"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			response := serve(server, http.MethodGet, testCase.path, testCase.accept, "")
			if got := response.Header().Get("X-Robots-Tag"); response.Code != http.StatusOK || got != testCase.want {
				test.Errorf("GET %s, Accept %q = %d, X-Robots-Tag %q; want %d, %q", testCase.path, testCase.accept, response.Code, got, http.StatusOK, testCase.want)
			}
		})
	}
}

// A post's number sends the reader on for good to the post's own address, by its path from the root, and a cache asks
// again, since the post's slug is its folder's name, which may change; the number of a post not served is no page. The
// day of a post's current version, the name its versions list it by, sends the reader on for a while to the same face
// at the post's own address, since the day names an older version once the post is updated.
func TestAPostsNumberSendsTheReaderOnToItsAddress(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	cases := []struct {
		name     string
		path     string
		status   int
		location string
	}{
		{name: "a post published", path: "/blog/1", status: http.StatusMovedPermanently, location: "/blog/reading-slowly"},
		{name: "a translation published", path: "/ru/blog/1", status: http.StatusMovedPermanently, location: "/ru/blog/reading-slowly"},
		{name: "a draft", path: "/blog/2", status: http.StatusNotFound, location: ""},
		{name: "the current version by its day", path: "/blog/reading-slowly/2026-11-12", status: http.StatusFound, location: "/blog/reading-slowly"},
		{name: "the current version by its day, in markdown", path: "/blog/reading-slowly/2026-11-12.md", status: http.StatusFound, location: "/blog/reading-slowly.md"},
		{name: "the current version by its day, as a manual", path: "/blog/reading-slowly/2026-11-12.txt", status: http.StatusFound, location: "/blog/reading-slowly.txt"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			response := serve(server, http.MethodGet, testCase.path, "*/*", "")
			header := response.Header()
			if response.Code != testCase.status || header.Get("Location") != testCase.location || header.Get("Cache-Control") != "no-cache" {
				test.Errorf("GET %s = %d, Location %q, Cache-Control %q; want %d, Location %q, Cache-Control %q", testCase.path,
					response.Code, header.Get("Location"), header.Get("Cache-Control"), testCase.status, testCase.location, "no-cache")
			}
		})
	}
}

// The folder of a language the site is translated into, which holds the blog alone, sends the reader on for good to
// the blog's list in that language, with a slash at its end or without; a cache asks again, as for every move.
func TestALanguagesFolderSendsTheReaderOnToItsBlog(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	for _, path := range []string{"/ru", "/ru/"} {
		test.Run(path, func(test *testing.T) {
			response := serve(server, http.MethodGet, path, "text/html", "")
			if header := response.Header(); response.Code != http.StatusMovedPermanently || header.Get("Location") != "/ru/blog" ||
				header.Get("Cache-Control") != "no-cache" {
				test.Errorf("GET %s = %d, Location %q, Cache-Control %q; want %d, Location %q, Cache-Control %q", path, response.Code,
					header.Get("Location"), header.Get("Cache-Control"), http.StatusMovedPermanently, "/ru/blog", "no-cache")
			}
		})
	}
}

// A path with a slash at its end, whose path without it is served, sends the reader on for good to that path, its query
// kept as written, or where that path sends the reader on to, straight there and for as long; a path with a slash at
// its end whose path without it is not served is no page, and the site's root is the résumé. A cache asks again, as for
// every move.
func TestAPathWithASlashAtItsEndSendsTheReaderOnToThePathWithout(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	cases := []struct {
		name     string
		path     string
		status   int
		location string
	}{
		{name: "the résumé", path: "/", status: http.StatusOK, location: ""},
		{name: "a page", path: "/projects/tidy-tool/", status: http.StatusMovedPermanently, location: "/projects/tidy-tool"},
		{name: "a tab", path: "/experience/", status: http.StatusMovedPermanently, location: "/experience"},
		{name: "the projects' tab, which is the projects' folder's name", path: "/projects/", status: http.StatusMovedPermanently, location: "/projects"},
		{name: "the blog's list", path: "/blog/", status: http.StatusMovedPermanently, location: "/blog"},
		{name: "the list in a language", path: "/ru/blog/", status: http.StatusMovedPermanently, location: "/ru/blog"},
		{
			name: "the list, its query kept as written", path: "/blog/?ref=feed&tag=reading", status: http.StatusMovedPermanently,
			location: "/blog?ref=feed&tag=reading",
		},
		{name: "a page's markdown", path: "/index.md/", status: http.StatusMovedPermanently, location: "/index.md"},
		{
			name: "an older version, drawn when first asked for", path: "/blog/reading-slowly/2026-11-10/", status: http.StatusMovedPermanently,
			location: "/blog/reading-slowly/2026-11-10",
		},
		{
			name: "an older version's markdown, drawn when first asked for", path: "/blog/reading-slowly/2026-11-10.md/",
			status: http.StatusMovedPermanently, location: "/blog/reading-slowly/2026-11-10.md",
		},
		{name: "a picture of the site", path: "/favicon.svg/", status: http.StatusMovedPermanently, location: "/favicon.svg"},
		{name: "a post's number, straight to the post", path: "/blog/1/", status: http.StatusMovedPermanently, location: "/blog/reading-slowly"},
		{
			name: "the current version by its day, straight to the post for a while", path: "/blog/reading-slowly/2026-11-12/",
			status: http.StatusFound, location: "/blog/reading-slowly",
		},
		{name: "no page", path: "/nothing/", status: http.StatusNotFound, location: ""},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			response := serve(server, http.MethodGet, testCase.path, "", "")
			header := response.Header()
			if response.Code != testCase.status || header.Get("Location") != testCase.location || header.Get("Cache-Control") != "no-cache" {
				test.Errorf("GET %s = %d, Location %q, Cache-Control %q; want %d, Location %q, Cache-Control %q", testCase.path,
					response.Code, header.Get("Location"), header.Get("Cache-Control"), testCase.status, testCase.location, "no-cache")
			}
		})
	}
}

// An address of no page is not found: it is answered with the status, and says the address asked for, its path as the
// request decoded it and its query as written: its format chosen as a page's is, in text where the manual or markdown
// would be, in HTML where HTML would, in the language whose folder the path opens with, the site's own where it opens
// with none the site is translated into; and a cache keeps one copy for each Accept and User-Agent.
func TestAnAddressOfNoPageIsNotFound(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	const (
		plain   = "text/plain; charset=utf-8"
		browsed = "text/html; charset=utf-8"
	)
	cases := []struct {
		name        string
		path        string
		accept      string
		userAgent   string
		contentType string
		holds       string
		language    string
	}{
		{name: "a project with no page", path: "/projects/other-tool.md", accept: "text/plain", userAgent: "", contentType: plain, holds: "/projects/other-tool.md", language: ""},
		{name: "no page at all", path: "/nothing", accept: "text/plain", userAgent: "", contentType: plain, holds: "/nothing", language: ""},
		{name: "a path written escaped", path: "/no%20thing", accept: "text/plain", userAgent: "", contentType: plain, holds: "/no thing", language: ""},
		{
			name: "a post's own text beside its picture", path: "/blog/reading-slowly/post.en.md", accept: "text/plain", userAgent: "",
			contentType: plain, holds: "/blog/reading-slowly/post.en.md", language: "",
		},
		{
			name: "a path out of a post's folder, its slashes escaped", path: "/blog/reading-slowly/..%2F..%2Fprofile.yaml", accept: "text/plain",
			userAgent: "", contentType: plain, holds: "/blog/reading-slowly/../../profile.yaml", language: "",
		},
		{
			name: "the list filtered by a tag no post carries", path: "/blog?tag=nothing", accept: "text/plain", userAgent: "", contentType: plain,
			holds: "/blog", language: "",
		},
		{name: "the list filtered by no tag", path: "/blog.md?tag=", accept: "text/plain", userAgent: "", contentType: plain, holds: "/blog.md", language: ""},
		{
			name: "the experience filtered by a technology it names nowhere", path: "/experience?technology=cobol", accept: "text/plain", userAgent: "",
			contentType: plain, holds: "/experience", language: "",
		},
		{
			name: "the list filtered by a tag twice", path: "/blog?tag=reading&tag=terminals", accept: "text/plain", userAgent: "", contentType: plain,
			holds: "/blog", language: "",
		},
		{name: "no page, with a query", path: "/nothing?ref=feed", accept: "text/plain", userAgent: "", contentType: plain, holds: "/nothing", language: ""},
		{name: "no page for a browser, with a query", path: "/nothing?ref=feed", accept: browserAccept, userAgent: "", contentType: browsed, holds: "/nothing", language: "en"},
		{name: "anything, from an agent no list names", path: "/nothing", accept: "*/*", userAgent: unknownAgent, contentType: browsed, holds: "/nothing", language: "en"},
		{name: "nothing asked, from no agent", path: "/nothing", accept: "", userAgent: "", contentType: browsed, holds: "/nothing", language: "en"},
		{name: "curl, taking anything", path: "/nothing", accept: "*/*", userAgent: curlAgent, contentType: plain, holds: "/nothing", language: ""},
		{name: "curl, asking for nothing", path: "/nothing", accept: "", userAgent: curlAgent, contentType: plain, holds: "/nothing", language: ""},
		{name: "an agent asking for markdown", path: "/nothing", accept: "text/markdown", userAgent: "", contentType: plain, holds: "/nothing", language: ""},
		{name: "a browser", path: "/nothing", accept: browserAccept, userAgent: "", contentType: browsed, holds: "/nothing", language: "en"},
		{name: "a browser, in a translation's folder", path: "/ru/blog/nothing", accept: browserAccept, userAgent: "", contentType: browsed, holds: "/ru/blog/nothing", language: "ru"},
		{
			name: "a browser, in the folder of a language the site has no words for", path: "/de/blog", accept: browserAccept, userAgent: "",
			contentType: browsed, holds: "/de/blog", language: "en",
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			response := serve(server, http.MethodGet, testCase.path, testCase.accept, testCase.userAgent)
			header := response.Header()
			body := response.Body.String()
			language := htmlLanguageOf(test, body)
			if response.Code != http.StatusNotFound || header.Get("Content-Type") != testCase.contentType || header.Get("Vary") != negotiatedVary ||
				!strings.Contains(body, testCase.holds) || language != testCase.language {
				test.Errorf("GET %s, Accept %q, User-Agent %q = %d %q, Vary %q, in %q, %q; want %d %q, Vary %q, in %q, holding %q", testCase.path,
					testCase.accept, testCase.userAgent, response.Code, header.Get("Content-Type"), header.Get("Vary"), language, body,
					http.StatusNotFound, testCase.contentType, negotiatedVary, testCase.language, testCase.holds)
			}
		})
	}
}

// Every answer tells a browser not to guess its type, to load nothing and send no form but from and to the site,
// and to let no site frame it: a page in each format, the 404 page, and a refusal net/http writes itself.
func TestEveryAnswerTellsBrowsersWhatTheyMayDo(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	const policy = "default-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"
	cases := []struct {
		name   string
		method string
		path   string
		accept string
	}{
		{name: "a page in a browser", method: http.MethodGet, path: "/", accept: "text/html"},
		{name: "a page as a manual", method: http.MethodGet, path: "/", accept: "text/plain"},
		{name: "a page in markdown at its own path", method: http.MethodGet, path: "/index.md", accept: ""},
		{name: "no page in a browser", method: http.MethodGet, path: "/nothing", accept: "text/html"},
		{name: "no page as text", method: http.MethodGet, path: "/nothing", accept: "text/plain"},
		{name: "a method refused", method: http.MethodPost, path: "/", accept: ""},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			header := serve(server, testCase.method, testCase.path, testCase.accept, "").Header()
			if sentSniffing, sentPolicy := header.Get("X-Content-Type-Options"), header.Get("Content-Security-Policy"); sentSniffing != "nosniff" || sentPolicy != policy {
				test.Errorf("%s %s, Accept %q: X-Content-Type-Options %q, Content-Security-Policy %q; want %q, %q",
					testCase.method, testCase.path, testCase.accept, sentSniffing, sentPolicy, "nosniff", policy)
			}
		})
	}
}

// A page and a feed tell a cache to ask again each time, since a reload, or a post coming out, can change them.
func TestAPageTellsCachesToAskAgain(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	for _, path := range []string{"/index.md", "/blog.atom"} {
		test.Run(path, func(test *testing.T) {
			if got := serve(server, http.MethodGet, path, "", "").Header().Get("Cache-Control"); got != "no-cache" {
				test.Errorf("GET %s: Cache-Control = %q, want %q", path, got, "no-cache")
			}
		})
	}
}

// A page, a feed, robots.txt and the sitemap carry a validator of their bytes, drawn once a snapshot: a cache asking
// again by it is answered 304, and by another it is sent the answer whole.
func TestAPageAndAFeedAnswerAConditionalRequest(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	cases := []struct {
		name   string
		path   string
		accept string
	}{
		{name: "a page in markdown", path: "/index.md", accept: ""},
		{name: "a page in a browser", path: "/", accept: "text/html"},
		{name: "a page chosen as a manual", path: "/", accept: "text/plain"},
		{name: "a page drawn when first asked for", path: "/blog?tag=reading", accept: "text/html"},
		{name: "the blog's feed", path: "/blog.atom", accept: ""},
		{name: "robots.txt", path: "/robots.txt", accept: ""},
		{name: "the sitemap", path: "/sitemap.xml", accept: ""},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			whole := serve(server, http.MethodGet, testCase.path, testCase.accept, "")
			validator := whole.Header().Get("ETag")
			matched := serveAgainBy(server, testCase.path, testCase.accept, validator)
			unmatched := serveAgainBy(server, testCase.path, testCase.accept, `"another"`)
			if validator == "" || matched.Code != http.StatusNotModified || unmatched.Code != http.StatusOK || unmatched.Body.String() != whole.Body.String() {
				test.Errorf("GET %s, Accept %q: ETag %q, asked again by it = %d, by another = %d with %d bytes; want a validator, %d, %d with %d bytes",
					testCase.path, testCase.accept, validator, matched.Code, unmatched.Code, unmatched.Body.Len(), http.StatusNotModified, http.StatusOK, whole.Body.Len())
			}
		})
	}
}

// The formats served at one address differ in their bytes, so each has a validator of its own.
func TestEachFormatAtOneAddressHasItsOwnValidator(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	validators := map[string]bool{}
	for _, accept := range []string{"text/markdown", "text/plain", "text/html"} {
		validators[serve(server, http.MethodGet, "/", accept, "").Header().Get("ETag")] = true
	}
	if len(validators) != 3 {
		test.Errorf("GET / in three formats: %d distinct validators, want 3", len(validators))
	}
}

// An address of no page is drawn for each request, quoting what was asked for, so it carries no validator.
func TestAnAddressOfNoPageCarriesNoValidator(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	if got := serve(server, http.MethodGet, "/nothing", "text/plain", "").Header().Get("ETag"); got != "" {
		test.Errorf("GET /nothing: ETag = %q, want none", got)
	}
}

// serveAgainBy is the server's answer to a GET asking again by a validator.
func serveAgainBy(server http.Handler, path, accept, validator string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, path, nil)
	request.Header.Set("Accept", accept)
	request.Header.Set("If-None-Match", validator)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	return response
}

// A file of the build is served at its path as the type its name says, whatever the request asks for, and a cache
// keeps it for good: a file changed is built under another name.
func TestABuiltFileIsServedForCachesToKeepForGood(test *testing.T) {
	response := serve(fixtureServer(test, fixtures.ContentFolder(test), false), http.MethodGet, stylesheetPath, "*/*", "")
	header := response.Header()
	const (
		wantType  = "text/css; charset=utf-8"
		wantCache = "public, max-age=31536000, immutable"
	)
	if response.Code != http.StatusOK || header.Get("Content-Type") != wantType || header.Get("Cache-Control") != wantCache ||
		response.Body.String() != "body{margin:0}\n" {
		test.Errorf("GET %s = %d %q, Cache-Control %q, %q; want %d %q, %q, the fixture's stylesheet", stylesheetPath,
			response.Code, header.Get("Content-Type"), header.Get("Cache-Control"), response.Body.String(), http.StatusOK,
			wantType, wantCache)
	}
}

// A card is served at its address as a PNG, whatever the request asks for, for a cache to keep for good: a card changed
// is drawn under another name.
func TestACardIsServedForCachesToKeepForGood(test *testing.T) {
	response := serve(fixtureServer(test, fixtures.ContentFolder(test), false), http.MethodGet, cardPath, "text/plain", curlAgent)
	header := response.Header()
	const (
		wantType  = "image/png"
		wantCache = "public, max-age=31536000, immutable"
		wantBody  = "PNG page fixture\n"
	)
	if response.Code != http.StatusOK || header.Get("Content-Type") != wantType || header.Get("Cache-Control") != wantCache ||
		response.Body.String() != wantBody {
		test.Errorf("GET %s = %d %q, Cache-Control %q, %q; want %d %q, %q, %q", cardPath, response.Code, header.Get("Content-Type"),
			header.Get("Cache-Control"), response.Body.String(), http.StatusOK, wantType, wantCache, wantBody)
	}
}

// The CV is served at its address as a PDF, whatever the request asks for, naming the résumé as the page it is known
// by, with a validator a cache asks again by, and answered unchanged where the cache holds what it names.
func TestTheCVIsServedAsAPDFKnownByTheResume(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	response := serve(server, http.MethodGet, printedCVPath, "text/plain", curlAgent)
	header := response.Header()
	const (
		wantType = "application/pdf"
		wantLink = `<https://example.test/>; rel="canonical"`
		wantBody = "%PDF-1.7 CV fixture\n"
	)
	if response.Code != http.StatusOK || header.Get("Content-Type") != wantType || header.Get("Link") != wantLink ||
		response.Body.String() != wantBody || header.Get("ETag") == "" {
		test.Errorf("GET %s = %d %q, Link %q, ETag %q, %q; want %d %q, %q, a validator, %q", printedCVPath, response.Code,
			header.Get("Content-Type"), header.Get("Link"), header.Get("ETag"), response.Body.String(), http.StatusOK, wantType,
			wantLink, wantBody)
	}
	request := httptest.NewRequest(http.MethodGet, printedCVPath, nil)
	request.Header.Set("If-None-Match", header.Get("ETag"))
	again := httptest.NewRecorder()
	server.ServeHTTP(again, request)
	if again.Code != http.StatusNotModified {
		test.Errorf("GET %s asked again by its validator = %d, want %d", printedCVPath, again.Code, http.StatusNotModified)
	}
}

// Where the CV is served
const printedCVPath = "/cv.pdf"

// The sitemap names no CV: a search engine reads the résumé it is known by.
func TestTheSitemapNamesNoCV(test *testing.T) {
	sitemap := serve(fixtureServer(test, fixtures.ContentFolder(test), false), http.MethodGet, "/sitemap.xml", "", "").Body.String()
	if strings.Contains(sitemap, printedCVPath) {
		test.Errorf("the sitemap = %q, want no %q in it", sitemap, printedCVPath)
	}
}

// Nothing of the drawn folder is served but the cards and the CV, each at its own address: neither its manifest, nor a
// file it names not, nor the CV among the cards.
func TestNothingOfTheDrawnFolderIsServedButWhatTheManifestNames(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	for _, path := range []string{"/cards/manifest.json", "/cards/stray-fixture.png", "/cards/cv-fixture.pdf"} {
		test.Run(path, func(test *testing.T) {
			if got := serve(server, http.MethodGet, path, "", "").Code; got != http.StatusNotFound {
				test.Errorf("GET %s = %d, want %d", path, got, http.StatusNotFound)
			}
		})
	}
}

// A page a browser reads, and the 404 page, load the build's stylesheet and its script.
func TestABrowsedPageLoadsTheStylesheetAndTheScript(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	cases := []struct {
		name string
		path string
	}{
		{name: "a page", path: "/"},
		{name: "no page", path: "/nothing"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			body := serve(server, http.MethodGet, testCase.path, "text/html", "").Body.String()
			stylesheets, scripts := linkedFilesOf(test, body, stylesheetRel), scriptsOf(test, body)
			if !slices.Contains(stylesheets, stylesheetPath) || !slices.Contains(scripts, scriptPath) {
				test.Errorf("GET %s as a browser loads the stylesheets %q and the scripts %q, want %q and %q", testCase.path,
					stylesheets, scripts, stylesheetPath, scriptPath)
			}
		})
	}
}

// A browser finds the site's icon: each picture of it a page's head links, among them the one a phone keeps on its home
// screen and the one a browser asks for by name on a page with no head, as the manual, is served at its path as its
// type, for a cache to ask for again, since a new build of the server may draw it anew under the same path.
func TestABrowserFindsTheSiteIcon(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	page := serve(server, http.MethodGet, "/", "text/html", "").Body.String()
	icons := slices.Concat(linkedFilesOf(test, page, iconRel), linkedFilesOf(test, page, homeScreenIconRel))
	cases := []struct {
		name        string
		path        string
		contentType string
	}{
		{name: "the drawing", path: "/favicon.svg", contentType: "image/svg+xml"},
		{name: "the home screen's", path: "/apple-touch-icon.png", contentType: "image/png"},
		{name: "the one asked for by name", path: "/favicon.ico", contentType: "image/vnd.microsoft.icon"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			response := serve(server, http.MethodGet, testCase.path, "image/*", "")
			header := response.Header()
			const wantCache = "no-cache"
			if response.Code != http.StatusOK || header.Get("Content-Type") != testCase.contentType ||
				header.Get("Cache-Control") != wantCache || response.Body.Len() == 0 || !slices.Contains(icons, testCase.path) {
				test.Errorf("GET %s = %d %q, Cache-Control %q, of %d bytes, the page linking it %t; want %d %q, %q, "+
					"a picture, linked by %q", testCase.path, response.Code, header.Get("Content-Type"),
					header.Get("Cache-Control"), response.Body.Len(), slices.Contains(icons, testCase.path), http.StatusOK,
					testCase.contentType, wantCache, testCase.path)
			}
		})
	}
}

// A post's picture, and a project's clip's still, are served at their files beside the page, each
// as its type, for a cache to ask for again since a reload may change one under the same name, and under the policy
// that loads and runs nothing in it, so a drawing opened alone runs no script.
func TestAFileBesideAPageIsServedAsItsType(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	const (
		wantCache  = "no-cache"
		wantPolicy = "default-src 'none'; style-src 'unsafe-inline'; sandbox"
	)
	cases := []struct {
		name        string
		path        string
		file        string
		contentType string
	}{
		{name: "a post's picture", path: picturePath, file: pictureFile, contentType: "image/png"},
		{name: "its still", path: "/projects/tidy-tool/tidying.png", file: "projects/tidy-tool/tidying.png", contentType: "image/png"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			want, err := os.ReadFile(filepath.Join(fixtures.ContentFolder(test), testCase.file))
			if err != nil {
				test.Fatalf("read %q: %v", testCase.file, err)
			}
			response := serve(server, http.MethodGet, testCase.path, "*/*", "")
			header := response.Header()
			if response.Code != http.StatusOK || header.Get("Content-Type") != testCase.contentType || header.Get("Cache-Control") != wantCache ||
				header.Get("Content-Security-Policy") != wantPolicy || !bytes.Equal(response.Body.Bytes(), want) {
				test.Errorf("GET %s = %d %q, Cache-Control %q, Content-Security-Policy %q, of %d bytes; want %d %q, %q, %q, the %d bytes of %q",
					testCase.path, response.Code, header.Get("Content-Type"), header.Get("Cache-Control"), header.Get("Content-Security-Policy"),
					response.Body.Len(), http.StatusOK, testCase.contentType, wantCache, wantPolicy, len(want), testCase.file)
			}
		})
	}
}

// The key a site tells IndexNow of, and the path its file is served at, from the site's root (indexnow.org); and the
// path of the file of an empty key
const (
	indexNowKey      = "fixture-key-3f9a"
	indexNowKeyPath  = "/fixture-key-3f9a.txt"
	emptyKeyFilePath = "/.txt"
)

// seenKeyFile is the key's file as a test reads it: its status, its type, how long a cache keeps it, and whether its
// body is the key, all it holds.
type seenKeyFile struct {
	status       int
	contentType  string
	cacheControl string
	isKey        bool
}

// Where a site is served with an IndexNow key, its file at the site's root holds the key as plain text, whatever the
// request asks, for a cache to ask for again; where it is served with none, there is no such file, nor one of an empty
// key.
func TestTheIndexNowKeyIsServedWhereTheSiteHasOne(test *testing.T) {
	missing := seenKeyFile{status: http.StatusNotFound, contentType: "text/html; charset=utf-8", cacheControl: "no-cache", isKey: false}
	cases := []struct {
		name string
		key  string
		path string
		want seenKeyFile
	}{
		{
			name: "a key", key: indexNowKey, path: indexNowKeyPath,
			want: seenKeyFile{status: http.StatusOK, contentType: "text/plain; charset=utf-8", cacheControl: "no-cache", isKey: true},
		},
		{name: "none", key: "", path: indexNowKeyPath, want: missing},
		{name: "none, at an empty key's path", key: "", path: emptyKeyFilePath, want: missing},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			server, _ := fixtureSite(test, fixtures.ContentFolder(test), false, testCase.key)
			response := serve(server, http.MethodGet, testCase.path, "text/html", "")
			header := response.Header()
			got := seenKeyFile{
				status: response.Code, contentType: header.Get("Content-Type"), cacheControl: header.Get("Cache-Control"),
				isKey: response.Body.String() == indexNowKey,
			}
			if got != testCase.want {
				test.Errorf("GET %s with the key %q = %+v, want %+v", testCase.path, testCase.key, got, testCase.want)
			}
		})
	}
}

// What the store holds is drawn again once it holds new content: a reload reaches the next request, for a page and for
// a post's picture alike.
func TestAReloadReachesTheNextRequest(test *testing.T) {
	newPicture := string(pngOfTwoByOne(test))
	cases := []struct {
		name        string
		file        string
		path        string
		original    string
		replacement string
		want        string
	}{
		{name: "a page", file: "profile.yaml", path: "/index.md", original: "name: Mira Example", replacement: "name: Mira Other", want: "# Mira Other"},
		{name: "a post's picture", file: pictureFile, path: picturePath, original: string(fixturePicture(test)), replacement: newPicture, want: newPicture},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := fixtures.Copy(test, fixtures.ContentFolder(test))
			server, store := fixtureSite(test, folder, false, "")
			serve(server, http.MethodGet, testCase.path, "", "")
			fixtures.ReplaceIn(test, folder, testCase.file, testCase.original, testCase.replacement)
			if err := store.Reload(test.Context()); err != nil {
				test.Fatalf("Reload = %v, want no error", err)
			}
			if body := serve(server, http.MethodGet, testCase.path, "", "").Body.String(); !strings.Contains(body, testCase.want) {
				test.Errorf("GET %s after a reload = %q, want it to hold %q", testCase.path, body, testCase.want)
			}
		})
	}
}

// A post dated an hour after a synctest bubble's clock starts, which every request in the bubble reads the site at,
// and its file
const (
	comingPostFile = "posts/coming/post.en.md"
	comingPostPath = "/blog/coming"
	comingPostText = "---\nid: 3\ntitle: Coming\ndescription: About what comes.\nstatus: published\npublished: 2000-01-01T01:00+00:00\n---\nIts text.\n"
	comingIn       = time.Hour
)

// seenAnswer is an answer as a test reads it: its status, and whether it holds a text.
type seenAnswer struct {
	status int
	holds  bool
}

// A post dated later than the request is a draft until its moment: served at its address to its author alone, who reads
// the drafts, and not at its number, nor in the blog's list or llms.txt; from its moment on it is, with no reload.
func TestAPostComesOutAtItsMoment(test *testing.T) {
	cases := []struct {
		name   string
		path   string
		drafts bool
		holds  string
		before seenAnswer
		after  seenAnswer
	}{
		{name: "its page", path: "/blog/coming.md", drafts: false, holds: "# Coming", before: seenAnswer{status: http.StatusNotFound, holds: false}, after: seenAnswer{status: http.StatusOK, holds: true}},
		{name: "its page, to its author", path: "/blog/coming.md", drafts: true, holds: "# Coming", before: seenAnswer{status: http.StatusOK, holds: true}, after: seenAnswer{status: http.StatusOK, holds: true}},
		{name: "its number", path: "/blog/3", drafts: false, holds: "/blog/coming", before: seenAnswer{status: http.StatusNotFound, holds: false}, after: seenAnswer{status: http.StatusMovedPermanently, holds: true}},
		{name: "the blog's list", path: "/blog.md", drafts: false, holds: "Coming", before: seenAnswer{status: http.StatusOK, holds: false}, after: seenAnswer{status: http.StatusOK, holds: true}},
		{name: "the blog's list, to its author", path: "/blog.md", drafts: true, holds: "Coming", before: seenAnswer{status: http.StatusOK, holds: false}, after: seenAnswer{status: http.StatusOK, holds: true}},
		{name: "the index", path: "/llms.txt", drafts: false, holds: "Coming", before: seenAnswer{status: http.StatusOK, holds: false}, after: seenAnswer{status: http.StatusOK, holds: true}},
		// the bubble's clock starts in 2000, before the fixture's post: the blog lists none until this one comes out
		{name: "the blog's feed", path: "/blog.atom", drafts: false, holds: "Coming", before: seenAnswer{status: http.StatusNotFound, holds: false}, after: seenAnswer{status: http.StatusOK, holds: true}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			synctest.Test(test, func(test *testing.T) {
				folder := fixtures.Copy(test, fixtures.ContentFolder(test))
				fixtures.WriteIn(test, folder, comingPostFile, comingPostText)
				server := fixtureServer(test, folder, testCase.drafts)
				before := seenAnswerOf(serve(server, http.MethodGet, testCase.path, "", ""), testCase.holds)
				time.Sleep(comingIn)
				synctest.Wait()
				after := seenAnswerOf(serve(server, http.MethodGet, testCase.path, "", ""), testCase.holds)
				if before != testCase.before || after != testCase.after {
					test.Errorf("GET %s before the post's moment and at it = %+v and %+v, want %+v and %+v", testCase.path, before, after,
						testCase.before, testCase.after)
				}
			})
		})
	}
}

// seenAnswerOf is an answer as a test reads it, whether it holds a text in its body or its location.
func seenAnswerOf(response *httptest.ResponseRecorder, text string) seenAnswer {
	held := response.Body.String() + response.Header().Get("Location")
	return seenAnswer{status: response.Code, holds: strings.Contains(held, text)}
}

// A draft is served at its address only on a server its author runs to read the drafts.
func TestADraftIsServedToItsAuthorAlone(test *testing.T) {
	cases := []struct {
		name   string
		drafts bool
		want   seenAnswer
	}{
		{name: "to the public", drafts: false, want: seenAnswer{status: http.StatusNotFound, holds: false}},
		{name: "to its author", drafts: true, want: seenAnswer{status: http.StatusOK, holds: true}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			server := fixtureServer(test, fixtures.ContentFolder(test), testCase.drafts)
			if got := seenAnswerOf(serve(server, http.MethodGet, "/blog/notes-on-tools.md", "", ""), "# Notes on tools"); got != testCase.want {
				test.Errorf("GET /blog/notes-on-tools.md = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

// A page is only read: a request to change it is refused.
func TestAPageIsOnlyRead(test *testing.T) {
	server := fixtureServer(test, fixtures.ContentFolder(test), false)
	if response := serve(server, http.MethodPost, "/index.md", "", ""); response.Code != http.StatusMethodNotAllowed {
		test.Errorf("POST /index.md = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
}

// serve is the server's answer to a request by a method at a path, with an Accept header and a User-Agent, either empty
// where the request sends none.
func serve(server http.Handler, method, path, accept, userAgent string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, nil)
	request.Header.Set("Accept", accept)
	request.Header.Set("User-Agent", userAgent)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	return response
}

// fixturePicture is what the fixture post's picture holds.
func fixturePicture(test *testing.T) []byte {
	test.Helper()
	picture, err := os.ReadFile(filepath.Join(fixtures.ContentFolder(test), pictureFile))
	if err != nil {
		test.Fatalf("read the fixture's picture: %v", err)
	}
	return picture
}

// pngOfTwoByOne is a PNG two pixels by one.
func pngOfTwoByOne(test *testing.T) []byte {
	test.Helper()
	var written bytes.Buffer
	if err := png.Encode(&written, image.NewGray(image.Rect(0, 0, 2, 1))); err != nil {
		test.Fatalf("write a PNG: %v", err)
	}
	return written.Bytes()
}

// An unlisted post, out long before any test runs: its file in the content's folder, its text and the path it is
// served at
const (
	unlistedPostFile = "posts/aside/post.en.md"
	unlistedPostText = "---\nid: 3\ntitle: Aside\ndescription: A note for those sent it.\nstatus: unlisted\npublished: 2000-01-01T00:00+00:00\n---\nIts text.\n"
	unlistedPostPath = "/blog/aside"
)

// unlistedPostServer is a server of the fixture content with an unlisted post beside its own.
func unlistedPostServer(test *testing.T) *Server {
	folder := fixtures.Copy(test, fixtures.ContentFolder(test))
	fixtures.WriteIn(test, folder, unlistedPostFile, unlistedPostText)
	return fixtureServer(test, folder, false)
}

// fixtureServer is a server of a release of the content in a folder, as fixtureSite opens it, with no IndexNow key.
func fixtureServer(test *testing.T, folder string, drafts bool) *Server {
	server, _ := fixtureSite(test, folder, drafts, "")
	return server
}

// fixtureSite is a server and its store of a release of the content in a folder, the build's fixture and the cards',
// with a card for each post a test here adds, its drafts read where drafts says, serving the file of an IndexNow key
// where one is given, handing its letters to an inbox that keeps every one; the store is open, and swaps a post dated
// later in at its moment until the test ends.
func fixtureSite(test *testing.T, folder string, drafts bool, indexNowKey string) (*Server, *release.Store) {
	return servedWith(test, folder, drafts, Settings{
		IndexNowKey: indexNowKey, Letters: &fakeInbox{refusal: nil, taken: nil}, TrustProxy: false, Logger: slog.New(slog.DiscardHandler),
		Recorder: newKeptEvents(), Visitors: testVisitors(test),
	})
}

// servedWith is a server and its store of a release of the content in a folder, as fixtureSite opens it, made with
// settings.
func servedWith(test *testing.T, folder string, drafts bool, settings Settings) (*Server, *release.Store) {
	drawn := fixtures.DrawnWith(test, comingPostPath, unlistedPostPath)
	store := release.NewStore(release.Folders{Content: folder, Build: fixtures.BuildFolder(test), Drawn: drawn}, drafts, fixtures.NewRecordedTeller())
	server := New(store, settings)
	if err := store.Open(); err != nil {
		test.Fatalf("Open(fixtures) = %v, want no error", err)
	}
	go store.Run(test.Context(), slog.New(slog.DiscardHandler))
	return server, store
}

// The attribute names and values a test reads a page's links and language by
const (
	languageAttribute = "lang"
	relationAttribute = "rel"
	addressAttribute  = "href"
	sourceAttribute   = "src"
	stylesheetRel     = "stylesheet"
	iconRel           = "icon"
	homeScreenIconRel = "apple-touch-icon"
)

// parsedPage is the tree a page's markup parses to, as a browser reads it.
func parsedPage(test *testing.T, body string) *html.Node {
	root, err := html.Parse(strings.NewReader(body))
	if err != nil {
		test.Fatalf("parse a page: %v", err)
	}
	return root
}

// elementsNamed are the elements of a tree with a name, in document order.
func elementsNamed(root *html.Node, name string) []*html.Node {
	found := []*html.Node{}
	for node := range root.Descendants() {
		if node.Type == html.ElementNode && node.Data == name {
			found = append(found, node)
		}
	}
	return found
}

// attributeOf is the value of an element's attribute, or none.
func attributeOf(element *html.Node, key string) string {
	for _, attribute := range element.Attr {
		if attribute.Key == key {
			return attribute.Val
		}
	}
	return ""
}

// htmlLanguageOf is the language a page says it is in, by the lang of its root element; none for text that is no page.
func htmlLanguageOf(test *testing.T, body string) string {
	return attributeOf(elementsNamed(parsedPage(test, body), "html")[0], languageAttribute)
}

// linkedFilesOf are the addresses a page's links of a relation name, whose rel holds the word among others.
func linkedFilesOf(test *testing.T, body, relation string) []string {
	addresses := []string{}
	for _, link := range elementsNamed(parsedPage(test, body), "link") {
		if slices.Contains(strings.Fields(attributeOf(link, relationAttribute)), relation) {
			addresses = append(addresses, attributeOf(link, addressAttribute))
		}
	}
	return addresses
}

// scriptsOf are the addresses of the scripts a page loads.
func scriptsOf(test *testing.T, body string) []string {
	addresses := []string{}
	for _, script := range elementsNamed(parsedPage(test, body), "script") {
		addresses = append(addresses, attributeOf(script, sourceAttribute))
	}
	return addresses
}
