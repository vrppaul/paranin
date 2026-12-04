package tui

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/look"
)

// The footer's windows of the blog's session on the fixture: its list shown alone, its list beside the post read, and
// the post read
const (
	listAlone      = "1:posts*"
	listBesidePost = "1:posts"
	postRead       = "2:reading-slowly*"
	resumeOpened   = "1:about*"
)

// The footer's windows of the blog's session in Russian, the fixture's translation: its list shown alone, and its list
// beside the post read
const (
	russianListAlone      = "1:посты*"
	russianListBesidePost = "1:посты"
)

// openedModel is a session on what the fixture draws, opened on the page a name reaches, of a size.
func openedModel(test *testing.T, opening string, width, height int) Model {
	return New(HoldingsOf(sessionDrawing(fixtures.LoadedContent(test), false)), sessionOf(opening, width, height))
}

// A session opens on the page of the blog its SSH user's name reaches (D26): the blog's list by blog, a post by its
// slug and by its number, the list beside it in the first window; a name in the blog's folder that reaches no post,
// a draft's among them, opens the list and says it finds no page by the name; any other name opens the résumé. A name
// in a language's folder opens that language's blog, framed in its words, as its address does on the web.
func TestASessionOpensOnTheBlogsPageItsNameReaches(test *testing.T) {
	cases := []struct {
		name  string
		user  string
		holds []string
		lacks []string
	}{
		{name: "the list", user: "blog", holds: []string{listAlone}, lacks: []string{"2:"}},
		{name: "a post by its number", user: "blog/1", holds: []string{listBesidePost, postRead}, lacks: nil},
		{name: "a post by its slug", user: "blog/reading-slowly", holds: []string{listBesidePost, postRead}, lacks: nil},
		{name: "an older version by its address", user: "blog/reading-slowly/2026-11-10", holds: []string{listBesidePost, postRead}, lacks: nil},
		{name: "a number no post has", user: "blog/9", holds: []string{listAlone, "E447", `"blog/9"`}, lacks: nil},
		{name: "a draft's number", user: "blog/2", holds: []string{listAlone, "E447", `"blog/2"`}, lacks: nil},
		{name: "the list in Russian", user: "ru/blog", holds: []string{russianListAlone}, lacks: []string{"2:"}},
		{name: "a translation by its number", user: "ru/blog/1", holds: []string{russianListBesidePost, postRead}, lacks: nil},
		{name: "a translation by its slug", user: "ru/blog/reading-slowly", holds: []string{russianListBesidePost, postRead}, lacks: nil},
		{
			name: "a number no translation has", user: "ru/blog/9", holds: []string{russianListAlone, "E447", `"ru/blog/9"`},
			lacks: nil,
		},
		{name: "a language the site has no words for", user: "de/blog", holds: []string{resumeOpened}, lacks: []string{"E447"}},
		{name: "a login name", user: "reader", holds: []string{resumeOpened}, lacks: []string{"posts", "E447"}},
		{name: "a project's slug, which :e reads and no address of the blog is", user: "tidy-tool", holds: []string{resumeOpened}, lacks: []string{"E447"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			footer := atTheFoot(screenOf(test, openedModel(test, testCase.user, commonWidth, commonHeight)))
			for _, want := range testCase.holds {
				if !strings.Contains(footer, want) {
					test.Errorf("opened by %q the footer = %q, want it to hold %q", testCase.user, footer, want)
				}
			}
			for _, unwanted := range testCase.lacks {
				if strings.Contains(footer, unwanted) {
					test.Errorf("opened by %q the footer = %q, want it not to hold %q", testCase.user, footer, unwanted)
				}
			}
		})
	}
}

// A name from outside reaches the screen as letters alone: a control character in an SSH user's name, as a terminal's
// title written with OSC 0, never reaches the terminal, and the command line says the name without it.
func TestANameFromOutsideReachesTheScreenAsLetters(test *testing.T) {
	view := openedModel(test, "blog/\x1b]0;owned\x07x", commonWidth, commonHeight).View().Content
	if strings.Contains(view, "\x1b]0;") || !strings.Contains(ansi.Strip(view), "E447") || !strings.Contains(ansi.Strip(view), `"blog/]0;ownedx"`) {
		test.Errorf("opened by a name holding OSC 0 the screen = %q, want the name's letters alone", view)
	}
}

// A session handed no list of the blog opens a post by its name with no list beside it, q on it going back to the
// résumé; a name of the blog that reaches no page opens the résumé, saying so; and :e of the list it does not hold
// says it finds none.
func TestASessionWithNoListOpensAPostAlone(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	drawn := sessionDrawing(snapshot, false)
	documents := []document.Document{compose.Resume(snapshot, nil, nil), fixtures.DocumentOf(test, drawn.Documents, document.Page{Kind: document.PagePost, Slug: "reading-slowly", Tab: ""})}
	drawing := Drawing{Documents: documents, Frames: drawn.Frames, Site: fixtures.Site(snapshot)}
	cases := []struct {
		name  string
		model Model
		holds []string
	}{
		{name: "a post, closed", model: pressed(test, New(HoldingsOf(drawing), sessionOf("blog/1", commonWidth, commonHeight)), "q"), holds: []string{resumeOpened}},
		{name: "a name of no page", model: New(HoldingsOf(drawing), sessionOf("blog/9", commonWidth, commonHeight)), holds: []string{resumeOpened, "E447", `"blog/9"`}},
		{
			name:  "the list it does not hold",
			model: commanded(test, New(HoldingsOf(drawing), sessionOf("", commonWidth, commonHeight)), "e blog"),
			holds: []string{resumeOpened, "E447", `"blog"`},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			below := atTheFoot(screenOf(test, testCase.model))
			for _, want := range testCase.holds {
				if !strings.Contains(below, want) {
					test.Errorf("the foot = %q, want it to hold %q", below, want)
				}
			}
		})
	}
}

// :e opens the blog's pages from the résumé by the names a terminal reaches them by: the list by year, a post by its
// number and its slug, and the list by series, each in Russian too by the name in its folder; and says it finds no post
// of a number no post has.
func TestEditOpensTheBlogsPages(test *testing.T) {
	cases := []struct {
		name   string
		text   string
		holds  string
		footer string
	}{
		{name: "the list", text: "e blog", holds: "Reading slowly", footer: listAlone},
		{name: "a post by its number", text: "e blog/1", holds: "What a reader keeps", footer: postRead},
		{name: "a post by its slug", text: "e blog/reading-slowly", holds: "What a reader keeps", footer: postRead},
		{name: "the list by series", text: "e blog/series", holds: "Reading aloud", footer: listAlone},
		{name: "the list in Russian", text: "e ru/blog", holds: "Медленное чтение", footer: russianListAlone},
		{name: "a translation by its number", text: "e ru/blog/1", holds: "Что остаётся у читателя", footer: postRead},
		{name: "the list by series in Russian", text: "e ru/blog/series", holds: "Чтение вслух", footer: russianListAlone},
		{name: "a number no post has", text: "e blog/9", holds: "E447", footer: resumeOpened},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			screen := screenOf(test, commanded(test, fixtureModel(test, commonWidth, tallHeight), testCase.text))
			if !strings.Contains(screen, testCase.holds) || !strings.Contains(footerOf(screen), testCase.footer) {
				test.Errorf("after :%s the screen =\n%s\nwant %q on it and %q in the footer", testCase.text, screen, testCase.holds, testCase.footer)
			}
		})
	}
}

// The menu names the blog's places by their kinds, those of the tab chosen alone: on a post its headings and its other
// languages; on the list its posts, its tags and its series, a series named as a tag standing beside it, and not the
// headings of the post read beside it, the post read going by its window; and after :e and a space the blog's lists and
// each post they list, in every language, by the names a terminal reaches them by, never a filter of the list, which
// Tab does not offer.
func TestTheMenuNamesTheBlogsPlacesByTheirKinds(test *testing.T) {
	beside := pressed(test, openedModel(test, "blog/1", commonWidth, commonHeight), "h")
	cases := []struct {
		name  string
		model Model
		text  string
		after []string
		holds []string
		lacks []string
	}{
		{name: "a post's headings", model: openedModel(test, "blog/1", commonWidth, commonHeight), text: "a", after: nil, holds: []string{`afterwards +heading`}, lacks: nil},
		{name: "a post's other language", model: openedModel(test, "blog/1", commonWidth, commonHeight), text: "r", after: nil, holds: []string{`ru +language`}, lacks: nil},
		{name: "the list beside the post", model: beside, text: "a", after: nil, holds: nil, lacks: []string{`afterwards`}},
		{
			name: "the list's post read beside it, by its window", model: beside, text: "r", after: nil, holds: []string{`reading-slowly +tab`},
			lacks: []string{`reading-slowly +post`},
		},
		{
			name: "the list's posts, tags and series, a tag and a series named alike each by its kind", model: openedModel(test, "blog", commonWidth, commonHeight),
			text: "re", after: nil, holds: []string{`reading-slowly +post`, `reading +tag`, `reading +series`}, lacks: nil,
		},
		{
			name: "the series Tab chose beside the tag named alike, which Enter goes to", model: openedModel(test, "blog", commonWidth, commonHeight),
			text: "rea", after: []string{"tab", "tab", "tab", "enter"}, holds: []string{`Reading aloud`}, lacks: nil,
		},
		{name: "the list's other tag", model: openedModel(test, "blog", commonWidth, commonHeight), text: "t", after: nil, holds: []string{`terminals +tag`}, lacks: nil},
		{name: "the list's series", model: handSeriesModel(test, commonHeight), text: "ea", after: nil, holds: []string{`early +series`}, lacks: nil},
		{
			name: "the blog's pages :e opens", model: openedModel(test, "", commonWidth, commonHeight), text: "e b", after: nil,
			holds: []string{`blog +list`, `blog/series +list`, `blog/reading-slowly +post`}, lacks: []string{`blog/1`, `blog\?tag`},
		},
		{
			name: "the blog's pages :e opens in Russian", model: openedModel(test, "", commonWidth, commonHeight), text: "e r", after: nil,
			holds: []string{`ru/blog +list`, `ru/blog/series +list`, `ru/blog/reading-slowly +post`}, lacks: []string{`ru/blog/1`},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			above := aboveTheCommandLine(screenOf(test, pressed(test, typed(test, pressed(test, testCase.model, ":"), testCase.text), testCase.after...)))
			for _, want := range testCase.holds {
				if !regexp.MustCompile(want).MatchString(above) {
					test.Errorf("after :%s the screen above the command line =\n%s\nwant it to hold %q", testCase.text, above, want)
				}
			}
			for _, unwanted := range testCase.lacks {
				if regexp.MustCompile(unwanted).MatchString(above) {
					test.Errorf("after :%s the screen above the command line =\n%s\nwant it not to hold %q", testCase.text, above, unwanted)
				}
			}
		})
	}
}

// A second post the tests write beside the fixture's, of a tag of its own: its file, and its text; and its Russian
// translation's, made from a text it never had, which the load warns of and takes
const (
	secondPostFile = "posts/second/post.en.md"
	secondPostText = "---\nid: 3\ntitle: The second post\ndescription: About the second.\nstatus: published\npublished: 2026-11-12T09:00+01:00\n" +
		"tags: [tools]\n---\nIts text.\n"
	secondTranslationFile = "posts/second/post.ru.md"
	secondTranslationText = "---\ntitle: Второй пост\ndescription: О втором.\nstatus: published\npublished: 2026-11-16T09:00+03:00\n" +
		"source: en@000000000000\n---\nЕго текст.\n"
)

// fixtureFile is a file a test writes into a copy of the fixture's content: its path there, and its text.
type fixtureFile struct {
	path string
	text string
}

// secondPost is the second post's file, in English.
func secondPost() fixtureFile {
	return fixtureFile{path: secondPostFile, text: secondPostText}
}

// contentWith is the fixture's content with files written beside its own.
func contentWith(test *testing.T, files ...fixtureFile) *content.Snapshot {
	folder := fixtures.Copy(test, fixtures.ContentFolder(test))
	for _, written := range files {
		fixtures.WriteIn(test, folder, written.path, written.text)
	}
	snapshot, err := content.Load(os.DirFS(folder))
	if err != nil {
		test.Fatalf("load the fixture with %d files beside its own: %v", len(files), err)
	}
	return snapshot
}

// A tag's name shows the list filtered by it in the list's window, and on that list, where it is the filter, the list
// whole again; another tag's filters the list anew. :e opens the list filtered by a tag, by the name a terminal reaches
// it by.
func TestATagsPlaceFiltersTheList(test *testing.T) {
	list := New(HoldingsOf(sessionDrawing(contentWith(test, secondPost()), false)), sessionOf("blog", commonWidth, tallHeight))
	cases := []struct {
		name     string
		commands []string
		holds    []string
		lacks    []string
	}{
		{name: "a tag", commands: []string{"tools"}, holds: []string{"The second post"}, lacks: []string{"Reading slowly"}},
		{name: "the tag filtering it", commands: []string{"tools", "tools"}, holds: []string{"The second post", "Reading slowly"}, lacks: nil},
		{name: "another tag", commands: []string{"tools", "terminals"}, holds: []string{"Reading slowly"}, lacks: []string{"The second post"}},
		{name: "a tag's filter by :e", commands: []string{"e blog?tag=tools"}, holds: []string{"The second post"}, lacks: []string{"Reading slowly"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := list
			for _, text := range testCase.commands {
				model = commanded(test, model, text)
			}
			screen := screenOf(test, model)
			for _, want := range testCase.holds {
				if !strings.Contains(screen, want) || !strings.Contains(footerOf(screen), listAlone) {
					test.Errorf("after :%s the screen =\n%s\nwant %q on it and %q in the footer", strings.Join(testCase.commands, ", :"), screen, want, listAlone)
				}
			}
			for _, unwanted := range testCase.lacks {
				if strings.Contains(screen, unwanted) {
					test.Errorf("after :%s the screen =\n%s\nwant no %q on it", strings.Join(testCase.commands, ", :"), screen, unwanted)
				}
			}
		})
	}
}

// Enter on a heading's name brings it to the page's top; on a post's or a part's name opens that post beside the
// list; on a version's, by its day, that version, in the post's window, an older one from the current and back; on a
// language's, by its tag, the post in that language, its blog's list beside it.
func TestEnterOnABlogsPlaceGoesThere(test *testing.T) {
	cases := []struct {
		name   string
		model  Model
		text   string
		top    string
		footer string
	}{
		{name: "a heading", model: openedModel(test, "blog/1", commonWidth, commonHeight), text: "in-a-terminal", top: "In a terminal", footer: postRead},
		{name: "a post from the list", model: openedModel(test, "blog", commonWidth, commonHeight), text: "reading-slowly", top: "Reading slowly", footer: postRead},
		{name: "another part", model: pressed(test, commanded(test, handSeriesModel(test, tallHeight), "late"), "enter"), text: "fifth", top: "The fifth post", footer: "2:fifth*"},
		{name: "an older version", model: openedModel(test, "blog/1", commonWidth, commonHeight), text: "2026-11-10", top: "Slow reading", footer: postRead},
		{
			name: "the current version", model: openedModel(test, "blog/reading-slowly/2026-11-10", commonWidth, commonHeight), text: "2026-11-12",
			top: "Reading slowly", footer: postRead,
		},
		{name: "a translation", model: openedModel(test, "blog/1", commonWidth, commonHeight), text: "ru", top: "Медленное чтение", footer: russianListBesidePost},
		{name: "the original", model: openedModel(test, "ru/blog/1", commonWidth, commonHeight), text: "en", top: "Reading slowly", footer: listBesidePost},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			screen := screenOf(test, commanded(test, testCase.model, testCase.text))
			if top := firstRowOf(screen); !strings.Contains(top, testCase.top) || !strings.Contains(footerOf(screen), testCase.footer) {
				test.Errorf("after :%s the screen =\n%s\nwant %q on its first row and %q in the footer", testCase.text, screen, testCase.top, testCase.footer)
			}
		})
	}
}

// A series' name opens the list by series at its group, the keys on its first part, which Enter reads: on a screen
// that shows the whole list, where the tile the keys stood on stays in sight, and on a short one, where the group
// shows.
func TestASeriesNameOpensItsGroup(test *testing.T) {
	// a screen too short for the list by series whole
	const shortScreen = 14
	cases := []struct {
		name   string
		height int
	}{
		{name: "the whole list in sight", height: tallHeight},
		{name: "a short screen", height: shortScreen},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := commanded(test, handSeriesModel(test, testCase.height), "late")
			if seen := screenOf(test, model); !strings.Contains(seen, "The fourth post") {
				test.Errorf("after :late the screen =\n%s\nwant the late series' first tile in sight", seen)
			}
			if footer := footerOf(screenOf(test, pressed(test, model, "enter"))); !strings.Contains(footer, "2:fourth*") {
				test.Errorf("after :late and Enter the footer = %q, want the fourth post read", footer)
			}
		})
	}
}

// handSeriesModel is a session of a height on a résumé and a blog a test builds by hand, opened on its list by year:
// five posts, the first three the early series, the last two the late one, the fourth leading to the fifth, the next
// part; the list by year naming each post's series; and the list by series holding the early series, then the late.
func handSeriesModel(test *testing.T, height int) Model {
	resume := document.Document{Head: fixtures.HeadOf(document.Page{Kind: document.PageResume, Slug: "", Tab: ""}, textOf("home")), Blocks: nil}
	fourth, fifth := document.Page{Kind: document.PagePost, Slug: "fourth", Tab: ""}, document.Page{Kind: document.PagePost, Slug: "fifth", Tab: ""}
	late := &document.Series{Title: textOf("Late"), Parts: []document.Part{
		{Number: 1, Title: textOf("The fourth post"), State: document.PartReading, Page: fourth},
		{Number: 2, Title: textOf("The fifth post"), State: document.PartNext, Page: fifth},
	}}
	postPlaces := map[string]document.PostPlace{"fourth": {Series: late, Neighbours: document.Neighbours{Before: nil, After: nil}, Discussions: nil, Listed: true}}
	seriesOf := map[string]string{"first": "early", "second": "early", "third": "early", "fourth": "late", "fifth": "late"}
	documents := []document.Document{resume}
	listed := []document.ListedPost{}
	bySeries := document.Page{Kind: document.PageBlogSeries, Slug: "", Tab: ""}
	for index, slug := range slices.Backward(handPostSlugs()) {
		page := document.Page{Kind: document.PagePost, Slug: slug, Tab: ""}
		head := fixtures.HeadOf(page, textOf("The "+slug+" post"))
		post := fixtures.EmptyPost()
		post.Place = postPlaces[slug]
		head.Kind = post
		documents = append(documents, document.Document{Head: head, Blocks: nil})
		out := document.PostOut{Page: page, Published: time.Date(2026, time.November, len(handPostSlugs())-index, 0, 0, 0, 0, time.UTC)}
		listed = append(listed, document.ListedPost{Readiness: out, PostTile: document.PostTile{
			Title: textOf("The " + slug + " post"), Lead: nil, Part: nil, Series: nil,
			SeriesGroup: document.Anchor{Page: bySeries, Name: seriesOf[slug]}, Tags: nil,
		}})
	}
	byYear := document.Document{Head: fixtures.HeadOf(document.Page{Kind: document.PageBlog, Slug: "", Tab: ""}, textOf("blog")), Blocks: []document.Block{
		document.Section{Title: textOf(olderYear), Name: "", Blocks: []document.Block{document.Posts{Line: nil, Count: textOf("five"), List: listed}}},
	}}
	series := document.Document{Head: fixtures.HeadOf(bySeries, textOf("blog")), Blocks: []document.Block{
		document.Section{Title: textOf("Early"), Name: "early", Blocks: []document.Block{document.Posts{Line: nil, Count: textOf("three"), List: listed[:3]}}},
		document.Section{Title: textOf("Late"), Name: "late", Blocks: []document.Block{document.Posts{Line: nil, Count: textOf("two"), List: listed[3:]}}},
	}}
	return commanded(test, handModel(test, commonWidth, height, slices.Concat(documents, []document.Document{byYear, series})...), "e blog")
}

// A roomy screen read down to the page's first row, the row under the marks where the frame's lines cross, as the
// page's corners, and on to its end
const pageTopRow = `(?s)^.*?\n *\+ +\+ *\n([^\n]*).*$`

// firstRowOf is the page's first row on a roomy screen, under the marks where the frame's lines cross; the screen whole
// where it has no such marks.
func firstRowOf(screen string) string {
	return regexp.MustCompile(pageTopRow).ReplaceAllString(screen, "$1")
}

// In the blog's session h and l go between the list and the post read; q on the post goes back to the list, its
// window closed, and q on the list back to the résumé, from the list beside a post too, the session going on.
func TestTheBlogsKeysGoBetweenItsWindows(test *testing.T) {
	cases := []struct {
		name  string
		keys  []string
		holds []string
		lacks []string
	}{
		{name: "h to the list", keys: []string{"h"}, holds: []string{"1:posts*", "2:reading-slowly"}, lacks: []string{postRead}},
		{name: "l back to the post", keys: []string{"h", "l"}, holds: []string{postRead}, lacks: []string{"1:posts*"}},
		{name: "q on the post", keys: []string{"q"}, holds: []string{listAlone}, lacks: []string{"2:"}},
		{name: "q on the list", keys: []string{"q", "q"}, holds: []string{resumeOpened}, lacks: []string{"posts"}},
		{name: "q on the list beside the post", keys: []string{"h", "q"}, holds: []string{resumeOpened}, lacks: []string{"posts"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := openedModel(test, "blog/1", commonWidth, commonHeight)
			for _, key := range testCase.keys {
				next, command := model.Update(keyPress(test, key))
				if command != nil {
					test.Fatalf("after %q a command came, want the session going on", testCase.keys)
				}
				model = as[Model](test, next)
			}
			footer := footerOf(screenOf(test, model))
			for _, want := range testCase.holds {
				if !strings.Contains(footer, want) {
					test.Errorf("on blog/1 after %q the footer = %q, want it to hold %q", testCase.keys, footer, want)
				}
			}
			for _, unwanted := range testCase.lacks {
				if strings.Contains(footer, unwanted) {
					test.Errorf("on blog/1 after %q the footer = %q, want it not to hold %q", testCase.keys, footer, unwanted)
				}
			}
		})
	}
}

// The blog's session owns its windows: :e of a list from a post shows that list in the first window, the post read
// kept beside it, and going to the résumé and back keeps both.
func TestTheBlogKeepsThePostReadBesideTheListShown(test *testing.T) {
	cases := []struct {
		name   string
		opened Model
		holds  string
		// the title of a part to come, which the list by series shows and the list by year does not
		toCome string
		shown  bool
	}{
		{name: "the list by year", opened: commanded(test, openedModel(test, "blog/1", commonWidth, tallHeight), "e blog"), holds: "Reading slowly", toCome: "Reading aloud", shown: false},
		{name: "the list by series", opened: commanded(test, openedModel(test, "blog/1", commonWidth, tallHeight), "e blog/series"), holds: "Reading aloud", toCome: "Reading aloud", shown: true},
		{
			name: "back from the résumé", opened: commanded(test, commanded(test, openedModel(test, "blog/1", commonWidth, tallHeight), "e tidy-tool"), "e blog"),
			holds: "Reading slowly", toCome: "Reading aloud", shown: false,
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			screen := screenOf(test, testCase.opened)
			if footer := footerOf(screen); !strings.Contains(footer, "1:posts*") || !strings.Contains(footer, "2:reading-slowly") ||
				!strings.Contains(screen, testCase.holds) || strings.Contains(screen, testCase.toCome) != testCase.shown {
				test.Errorf("the screen =\n%s\nwant the list shown, holding %q, the part to come %q shown: %t, the post's window beside it", screen, testCase.holds, testCase.toCome, testCase.shown)
			}
		})
	}
}

// The blog's session reads one language at a time, as a reader of the web stays in a language's folder: a page of
// another language shows in its window, and the other window follows it there, the post read in its translation where
// it has one, an older version's current one, and closed where not, its own language's list opening it no more; the
// list in the same grouping and filter where the language's list has that filter, and by year where not.
func TestTheBlogsSessionReadsOneLanguage(test *testing.T) {
	translated := []fixtureFile{secondPost(), {path: secondTranslationFile, text: secondTranslationText}}
	cases := []struct {
		name     string
		files    []fixtureFile
		user     string
		commands []string
		keys     []string
		holds    []string
		lacks    []string
	}{
		{
			name: "the post read, translated", files: nil, user: "blog/1", commands: []string{"e ru/blog"}, keys: []string{"l"},
			holds: []string{russianListBesidePost, postRead, "Медленное чтение"}, lacks: nil,
		},
		{
			name: "the post read, with no translation", files: []fixtureFile{secondPost()}, user: "blog/second", commands: []string{"e ru/blog"}, keys: nil,
			holds: []string{russianListAlone}, lacks: []string{"2:"},
		},
		{
			name: "an older version read, at its translation's current version", files: nil, user: "blog/reading-slowly/2026-11-10",
			commands: []string{"e ru/blog"}, keys: []string{"l"}, holds: []string{russianListBesidePost, postRead, "Медленное чтение"}, lacks: nil,
		},
		{
			name: "the post closed, which its own language's list opens no more", files: []fixtureFile{secondPost()}, user: "blog/second",
			commands: []string{"e ru/blog", "e blog"}, keys: nil, holds: []string{listAlone}, lacks: []string{"2:"},
		},
		{
			name: "the original read", files: nil, user: "ru/blog/1", commands: []string{"e blog/series"}, keys: []string{"l"},
			holds: []string{listBesidePost, postRead, "Reading slowly"}, lacks: nil,
		},
		{
			name: "the list's filter, which the language has", files: translated, user: "blog?tag=reading", commands: []string{"e ru/blog/1"}, keys: []string{"h"},
			holds: []string{russianListAlone, "Медленное чтение"}, lacks: []string{"Второй пост"},
		},
		{
			name: "the list's filter, which the language lacks", files: []fixtureFile{secondPost()}, user: "blog?tag=tools", commands: []string{"e ru/blog/1"},
			keys: []string{"h"}, holds: []string{russianListAlone, "Медленное чтение"}, lacks: nil,
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := New(HoldingsOf(sessionDrawing(contentWith(test, testCase.files...), false)), sessionOf(testCase.user, commonWidth, tallHeight))
			for _, text := range testCase.commands {
				model = commanded(test, model, text)
			}
			screen := screenOf(test, pressed(test, model, testCase.keys...))
			for _, want := range testCase.holds {
				if !strings.Contains(screen, want) {
					test.Errorf("opened by %q, after :%s and %q, the screen =\n%s\nwant %q on it", testCase.user, testCase.commands, testCase.keys, screen, want)
				}
			}
			for _, unwanted := range testCase.lacks {
				if strings.Contains(screen, unwanted) {
					test.Errorf("opened by %q, after :%s and %q, the screen =\n%s\nwant no %q on it", testCase.user, testCase.commands, testCase.keys, screen, unwanted)
				}
			}
		})
	}
}

// The slugs of the posts of a list a test builds by hand, in its order, newest first: the first of one year, the rest
// of the year before
func handPostSlugs() []string {
	return []string{"fifth", "fourth", "third", "second", "first"}
}

// The years of the list a test builds by hand, newest first
const (
	newerYear = "2027"
	olderYear = "2026"
)

// handBlogModel is a session of a size on a résumé and a blog's list a test builds by hand, of five posts in two
// years, each a post of its own, opened on the list; each year's count of its posts names the year.
func handBlogModel(test *testing.T, width, height int) Model {
	resume := document.Document{Head: fixtures.HeadOf(document.Page{Kind: document.PageResume, Slug: "", Tab: ""}, textOf("home")), Blocks: nil}
	list := document.Document{Head: fixtures.HeadOf(document.Page{Kind: document.PageBlog, Slug: "", Tab: ""}, textOf("blog")), Blocks: nil}
	documents := []document.Document{resume}
	years := map[string][]document.ListedPost{}
	for index, slug := range handPostSlugs() {
		page := document.Page{Kind: document.PagePost, Slug: slug, Tab: ""}
		documents = append(documents, document.Document{Head: fixtures.HeadOf(page, textOf("The "+slug+" post")), Blocks: nil})
		year := olderYear
		if index == 0 {
			year = newerYear
		}
		out := document.PostOut{Page: page, Published: time.Date(2026, time.November, index+1, 0, 0, 0, 0, time.UTC)}
		years[year] = append(years[year], document.ListedPost{Readiness: out, PostTile: document.PostTile{Title: textOf("The " + slug + " post"), Lead: nil, Part: nil, Series: nil, Tags: nil}})
	}
	for _, year := range []string{newerYear, olderYear} {
		posts := document.Posts{Line: nil, Count: textOf("posts of " + year), List: years[year]}
		list.Blocks = append(list.Blocks, document.Section{Title: textOf(year), Blocks: []document.Block{posts}})
	}
	// the list by series holds the same posts in one series, the oldest first
	inSeries := slices.Concat(years[newerYear], years[olderYear])
	slices.Reverse(inSeries)
	series := document.Document{
		Head:   fixtures.HeadOf(document.Page{Kind: document.PageBlogSeries, Slug: "", Tab: ""}, textOf("blog")),
		Blocks: []document.Block{document.Section{Title: textOf("A series"), Blocks: []document.Block{document.Posts{Line: nil, Count: textOf("five"), List: inSeries}}}},
	}
	return commanded(test, handModel(test, width, height, slices.Concat(documents, []document.Document{list, series})...), "e blog")
}

// Each of the blog's lists keeps the tile its keys stood on, as it keeps its scroll: back from the résumé, and back
// from the other list, the keys of each stand where they stood on it.
func TestEachListKeepsTheTileItsKeysStoodOn(test *testing.T) {
	model := handBlogModel(test, commonWidth, tallHeight)
	byYear := commanded(test, pressed(test, model, "j", "q"), "e blog")
	if footer := footerOf(screenOf(test, pressed(test, byYear, "enter"))); !strings.Contains(footer, "2:fourth*") {
		test.Errorf("after j, q, :e blog and Enter the footer = %q, want %q", footer, "2:fourth*")
	}
	bySeries := commanded(test, pressed(test, commanded(test, pressed(test, model, "j"), "e blog/series"), "j", "j"), "e blog")
	if footer := footerOf(screenOf(test, pressed(test, bySeries, "enter"))); !strings.Contains(footer, "2:fourth*") {
		test.Errorf("after j, :e blog/series, j j, :e blog and Enter the footer = %q, want %q", footer, "2:fourth*")
	}
	if footer := footerOf(screenOf(test, pressed(test, commanded(test, bySeries, "e blog/series"), "enter"))); !strings.Contains(footer, "2:third*") {
		test.Errorf("back on the list by series, Enter gives the footer %q, want %q", footer, "2:third*")
	}
}

// The keys never stand on a link out of sight: a move that takes the page from the link they stand on has them stand
// on the link in sight nearest where the page went, G on the last tile, gg on the first grouping, a search's match on
// its own tile, the wheel on the later tile of the row it brings in; and a screen made smaller keeps the link they
// stand on in sight. Enter then follows a link the reader sees.
func TestTheLinkTheKeysStandOnStaysInSight(test *testing.T) {
	// a screen too short for the list whole, and one shorter still; and the steps of the wheel that take it past the
	// first tile
	const (
		shortScreen                = 14
		shorterStill               = 10
		wheelStepsPastTheFirstTile = 5
	)
	list := handBlogModel(test, commonWidth, shortScreen)
	cases := []struct {
		name    string
		moved   Model
		resized int
		// seen is what shows the link in sight: the title of a tile, or a grouping's count
		seen string
		// opened is what the screen shows after Enter: the post's window in the footer, or the day of the first tile of
		// the list by year, which the list by series shows out of sight
		opened string
	}{
		{name: "G", moved: pressed(test, list, "G"), resized: shortScreen, seen: "The first post", opened: "2:first*"},
		{name: "gg after G", moved: pressed(test, list, "G", "g", "g"), resized: shortScreen, seen: "posts of " + newerYear, opened: "1 Nov 2026"},
		{name: "a search", moved: pressed(test, typed(test, pressed(test, list, "/"), "third"), "enter"), resized: shortScreen, seen: "The third post", opened: "2:third*"},
		{name: "the wheel", moved: updated(test, list, slices.Repeat([]tea.Msg{wheelStep(tea.MouseWheelDown)}, wheelStepsPastTheFirstTile)...), resized: shortScreen, seen: "The third post", opened: "2:third*"},
		{name: "the screen made smaller", moved: pressed(test, list, "j", "j", "j"), resized: shorterStill, seen: "The second post", opened: "2:second*"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			next, _ := testCase.moved.Update(tea.WindowSizeMsg{Width: commonWidth, Height: testCase.resized})
			model := as[Model](test, next)
			if screen := screenOf(test, model); !strings.Contains(screen, testCase.seen) {
				test.Errorf("the screen =\n%s\nwant %q in sight", screen, testCase.seen)
			}
			if screen := screenOf(test, pressed(test, model, "enter")); !strings.Contains(screen, testCase.opened) {
				test.Errorf("after Enter the screen =\n%s\nwant %q on it", screen, testCase.opened)
			}
		})
	}
}

// The list opens at its top, as gg leaves it, its first tile in sight though not whole, the blog's name whole above
// it; and a search that finds a tile's words shows that tile from its top edge, its date with it, as j does.
func TestTheListOpensAtItsTopAndASearchShowsItsTilesDate(test *testing.T) {
	// a terminal short enough to show the fixture's first tile in part
	const tileInPart = 20
	if footer := footerOf(screenOf(test, openedModel(test, "blog", narrowWidth*sides, tileInPart))); !strings.Contains(footer, startShown) {
		test.Errorf("opened by blog the footer = %q, want the list at its top, %q", footer, startShown)
	}
	found := pressed(test, typed(test, pressed(test, handBlogModel(test, commonWidth, 14), "/"), "third post"), "enter")
	if screen := screenOf(test, found); !strings.Contains(screen, "3 Nov 2026") {
		test.Errorf("after /third post the screen =\n%s\nwant the third post's tile from its top edge, %q", screen, "3 Nov 2026")
	}
}

// The list opens with the tile the keys stand on in sight: on a screen whose page shows the list's head and no more, it
// opens scrolled down to its first tile, as the terminal says its size.
func TestTheListOpensWithItsFirstTileInSight(test *testing.T) {
	// a screen so short that the list's head fills its page
	const headOnlyHeight = 10
	sized, _ := openedModel(test, "blog", leastWidth, headOnlyHeight).Update(tea.WindowSizeMsg{Width: leastWidth, Height: headOnlyHeight})
	if screen := screenOf(test, as[Model](test, sized)); !strings.Contains(screen, "Reading slowly") {
		test.Errorf("opened by blog the screen =\n%s\nwant the first tile, %q, in sight", screen, "Reading slowly")
	}
}

// The terminals the keys walk the blog's list on: the least a terminal opens at, and a roomy one, wide enough for the
// groups' names' column
const (
	leastWidth  = 80
	leastHeight = 24
	roomyWidth  = 200
	roomyHeight = 50
)

// On the blog's list j and k go from link to link in reading order: the ways the list is grouped, its tags, then its
// tiles, newest first, staying on the first and the last; the list opens on its first tile. Enter follows the link the
// keys stand on, as the page's links lead: a grouping to the list grouped so, a tag to the list it filters, the tag the
// list is filtered by to the whole list, a tile to its post beside the list. So on the list by year, by series and
// filtered, on the least terminal and a roomy one.
func TestTheKeysGoFromLinkToLink(test *testing.T) {
	// what tells the lists apart on their first screen: the tile each tag keeps
	const (
		taggedTools  = "The second post"
		taggedReader = "Reading slowly"
	)
	cases := []struct {
		name    string
		opening string
		keys    []string
		footer  string
		holds   []string
		lacks   []string
	}{
		{name: "Enter on the first tile, where the list opens", opening: "e blog", keys: []string{"enter"}, footer: "2:second*", holds: nil, lacks: nil},
		{name: "j to the next tile", opening: "e blog", keys: []string{"j", "enter"}, footer: postRead, holds: nil, lacks: nil},
		{name: "j past the last", opening: "e blog", keys: []string{"j", "j", "enter"}, footer: postRead, holds: nil, lacks: nil},
		{name: "the down arrow", opening: "e blog", keys: []string{"down", "enter"}, footer: postRead, holds: nil, lacks: nil},
		{name: "k to the last tag", opening: "e blog", keys: []string{"k", "enter"}, footer: listAlone, holds: []string{taggedTools}, lacks: []string{taggedReader}},
		{name: "k to the first tag", opening: "e blog", keys: []string{"k", "k", "k", "enter"}, footer: listAlone, holds: []string{taggedReader}, lacks: []string{taggedTools}},
		{name: "the up arrow", opening: "e blog", keys: []string{"up", "enter"}, footer: listAlone, holds: []string{taggedTools}, lacks: []string{taggedReader}},
		{name: "j from the head to the first tile", opening: "e blog", keys: []string{"k", "j", "enter"}, footer: "2:second*", holds: nil, lacks: nil},
		{name: "by series, Enter on its first tile", opening: "e blog/series", keys: []string{"enter"}, footer: postRead, holds: nil, lacks: nil},
		{name: "filtered, Enter on its tile", opening: "e blog?tag=tools", keys: []string{"enter"}, footer: "2:second*", holds: nil, lacks: nil},
		{name: "filtered, k to another tag", opening: "e blog?tag=tools", keys: []string{"k", "k", "enter"}, footer: listAlone, holds: []string{taggedReader}, lacks: []string{taggedTools}},
	}
	terminals := []struct {
		name   string
		width  int
		height int
	}{
		{name: "the least", width: leastWidth, height: leastHeight},
		{name: "a roomy one", width: roomyWidth, height: roomyHeight},
	}
	drawing := sessionDrawing(contentWith(test, secondPost()), false)
	for _, terminal := range terminals {
		for _, testCase := range cases {
			test.Run(terminal.name+"/"+testCase.name, func(test *testing.T) {
				list := commanded(test, New(HoldingsOf(drawing), sessionOf("blog", terminal.width, terminal.height)), testCase.opening)
				screen := screenOf(test, pressed(test, list, testCase.keys...))
				if footer := footerOf(screen); !strings.Contains(footer, testCase.footer) {
					test.Errorf("after :%s and %q the footer = %q, want %q", testCase.opening, testCase.keys, footer, testCase.footer)
				}
				for _, want := range testCase.holds {
					if !strings.Contains(screen, want) {
						test.Errorf("after :%s and %q the screen =\n%s\nwant %q on it", testCase.opening, testCase.keys, screen, want)
					}
				}
				for _, unwanted := range testCase.lacks {
					if strings.Contains(screen, unwanted) {
						test.Errorf("after :%s and %q the screen =\n%s\nwant no %q on it", testCase.opening, testCase.keys, screen, unwanted)
					}
				}
			})
		}
	}
}

// Enter on a grouping link of the blog's list opens the list grouped so, and on the link of the tag the list is
// filtered by the whole list again, each as :e opens it, the keys reaching the link by k from the first tile: the
// grouping by series after the tags, the grouping by year before it.
func TestEnterOnAGroupingOrFilterLinkOpensItsList(test *testing.T) {
	// the presses of k from the first tile to the tags (three: the fixture's two and the one a tag filters by), to the
	// grouping by series and to the grouping by year
	var (
		toTheBySeries = slices.Repeat([]string{"k"}, 4)
		toTheByYear   = slices.Repeat([]string{"k"}, 6)
	)
	cases := []struct {
		name    string
		opening string
		keys    []string
		opens   string
	}{
		{name: "k to the second grouping", opening: "e blog", keys: toTheBySeries, opens: "e blog/series"},
		{name: "k past the first", opening: "e blog", keys: toTheByYear, opens: "e blog"},
		{name: "by series, k to the first grouping", opening: "e blog/series", keys: slices.Repeat([]string{"k"}, 5), opens: "e blog"},
		{name: "filtered, k to its filter", opening: "e blog?tag=tools", keys: []string{"k"}, opens: "e blog"},
	}
	drawing := sessionDrawing(contentWith(test, secondPost()), false)
	for _, terminal := range []struct {
		name          string
		width, height int
	}{{name: "the least", width: leastWidth, height: leastHeight}, {name: "a roomy one", width: roomyWidth, height: roomyHeight}} {
		for _, testCase := range cases {
			test.Run(terminal.name+"/"+testCase.name, func(test *testing.T) {
				session := New(HoldingsOf(drawing), sessionOf("blog", terminal.width, terminal.height))
				opened := screenOf(test, pressed(test, commanded(test, session, testCase.opening), append(testCase.keys, "enter")...))
				if want := screenOf(test, commanded(test, session, testCase.opens)); opened != want {
					test.Errorf("after :%s, %q and Enter the screen =\n%s\nwant the list as :%s opens it =\n%s", testCase.opening, testCase.keys, opened, testCase.opens, want)
				}
			})
		}
	}
}

// A list with no post out, as the blog before its first, opens on its first link, the grouping by year, as gg goes to
// it: Enter there opens the list by year, and after j the list by series.
func TestAListWithNoPostOpensOnItsFirstLink(test *testing.T) {
	// the lead of each list, which tells the two apart
	const (
		byYearLead   = "Every post by its year."
		bySeriesLead = "Every post by its series."
	)
	resume := document.Document{Head: fixtures.HeadOf(document.Page{Kind: document.PageResume, Slug: "", Tab: ""}, textOf("home")), Blocks: nil}
	byYear := document.Document{Head: fixtures.HeadOf(document.Page{Kind: document.PageBlog, Slug: "", Tab: ""}, textOf("blog")), Blocks: nil}
	byYear.Head.Lead = textOf(byYearLead)
	bySeries := document.Document{Head: fixtures.HeadOf(document.Page{Kind: document.PageBlogSeries, Slug: "", Tab: ""}, textOf("blog")), Blocks: nil}
	bySeries.Head.Lead = textOf(bySeriesLead)
	list := commanded(test, handModel(test, leastWidth, leastHeight, resume, byYear, bySeries), "e blog")
	cases := []struct {
		name  string
		keys  []string
		holds string
		lacks string
	}{
		{name: "Enter where it opens", keys: []string{"enter"}, holds: byYearLead, lacks: bySeriesLead},
		{name: "j to the second grouping", keys: []string{"j", "enter"}, holds: bySeriesLead, lacks: byYearLead},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			screen := screenOf(test, pressed(test, list, testCase.keys...))
			if !strings.Contains(screen, testCase.holds) || strings.Contains(screen, testCase.lacks) {
				test.Errorf("after %q the screen =\n%s\nwant %q on it and no %q", testCase.keys, screen, testCase.holds, testCase.lacks)
			}
		})
	}
}

// An older version of a post writes its own title and lead, and a version a newer stands is told by the frame's mark
// with the day of the current version; a translation made from an older text of its original is told by it too, and a
// post up to date by none.
func TestAnOlderVersionAndAnOutdatedTranslationSayANewerTextStands(test *testing.T) {
	cases := []struct {
		name  string
		user  string
		holds []string
		marks bool
	}{
		{name: "an older version", user: "blog/reading-slowly/2026-11-10", holds: []string{"Slow reading", "Why a page read twice is read once, first said."}, marks: true},
		{name: "a translation made from an older text", user: "ru/blog/reading-slowly", holds: []string{"Медленное чтение"}, marks: true},
		{name: "a post up to date", user: "blog/reading-slowly", holds: []string{"Reading slowly"}, marks: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			read := readRows(aboveTheFooter(screenOf(test, openedModel(test, testCase.user, commonWidth, tallHeight))))
			for _, want := range testCase.holds {
				if !strings.Contains(read, want) {
					test.Errorf("opened by %q the page =\n%s\nwant %q on it", testCase.user, read, want)
				}
			}
			if marked := strings.Contains(read, look.VersionNoteMark); marked != testCase.marks {
				test.Errorf("opened by %q the page =\n%s\nholds the note's mark: %t, want %t", testCase.user, read, marked, testCase.marks)
			}
		})
	}
}

// The narrowest terminals whose page, eight cells narrower, holds a post's Outline and its sources beside its text,
// 132 cells, the blog's widest; and its sources alone, 106 cells
const (
	outlinedWidth = 140
	sourcedWidth  = 114
)

// handPost is a session on a résumé and a post a test builds by hand of blocks, of a size, opened on the post, at the
// fixture's post's address, which the frame's :e reads.
func handPost(test *testing.T, width, height int, blocks ...document.Block) Model {
	resume := document.Document{Head: fixtures.HeadOf(document.Page{Kind: document.PageResume, Slug: "", Tab: ""}, textOf("home")), Blocks: nil}
	post := document.Document{Head: fixtures.HeadOf(document.Page{Kind: document.PagePost, Slug: "reading-slowly", Tab: ""}, textOf("Coded")), Blocks: blocks}
	return commanded(test, handModel(test, width, height, resume, post), "e blog/reading-slowly")
}

// codeModel is a post a test builds by hand, of one block of code.
func codeModel(test *testing.T, code string) Model {
	return handPost(test, commonWidth, tallHeight, document.CodeBlock{Language: "", Runs: []document.CodeRun{{Kind: document.CodePlain, Text: code}}})
}

// A tab in a post's code reaches no terminal, which would widen it to its own eight: it stands as spaces, and the
// code's letters stay apart by them.
func TestATabInCodeReachesNoTerminal(test *testing.T) {
	cases := []struct {
		name  string
		code  string
		apart string
	}{
		{name: "in the middle of a line", code: "ab\tc", apart: `ab +c`},
		{name: "at a line's start", code: "x\n\ty", apart: ` y`},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := codeModel(test, testCase.code)
			screen := screenOf(test, model)
			if strings.Contains(model.View().Content, tabCharacter) || !regexp.MustCompile(testCase.apart).MatchString(screen) {
				test.Errorf("the post of %q =\n%s\nwant the letters apart as %q, and no tab", testCase.code, screen, testCase.apart)
			}
		})
	}
}

// A line of code wider than its frame goes on under itself, and no letter of it is lost.
func TestALongLineOfCodeLosesNoLetter(test *testing.T) {
	code := strings.Repeat("word ", 30) + "end"
	screen := screenOf(test, codeModel(test, code))
	read := strings.Join(strings.Fields(strings.NewReplacer(frameDown, "", codeGoesOnMark, "").Replace(aboveTheFooter(screen))), "")
	if !strings.Contains(read, strings.Join(strings.Fields(code), "")) {
		test.Errorf("the post =\n%s\nwant the line of code whole", screen)
	}
}

// A widget, which a terminal runs none of, is its name, its alt text, the address of the live one and its caption.
func TestAWidgetHoldsItsNameAltTextAddressAndCaption(test *testing.T) {
	live := document.Anchor{Page: document.PostPage("reading-slowly"), Name: "PageCache"}
	widget := document.Widget{Name: "PageCache", Alt: "A page read twice", Caption: "The cache", Live: live}
	read := readRows(aboveTheFooter(screenOf(test, handPost(test, commonWidth, tallHeight, widget))))
	for _, want := range []string{"PageCache", "A page read twice", "https://example.test/blog/reading-slowly#PageCache", "The cache"} {
		if !strings.Contains(read, want) {
			test.Errorf("the post =\n%s\nwant %q on it", read, want)
		}
	}
}

// A diagram is drawn in its box marks, a participant's name on the screen, where it fits the room the page gives it:
// the text's column, and the sources' too where they stand beside the text; where it is wider, since a wrapped picture
// is no picture, its alt text stands in for it.
func TestADiagramIsDrawnWhereItsRoomHoldsTheDiagram(test *testing.T) {
	cases := []struct {
		name   string
		screen int
		width  int
		shown  string
	}{
		{name: "a diagram that fits the text's column", screen: commonWidth, width: handDiagramWidth, shown: "Reader"},
		{name: "a wider one beside room for the sources", screen: sourcedWidth, width: textMeasure + 1, shown: "Reader"},
		{name: "a wider one where the sources stand at the end", screen: commonWidth, width: textMeasure + 1, shown: "The reader asks"},
		{name: "one wider than the sources' room too", screen: sourcedWidth, width: sourcesFrom, shown: "The reader asks"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			read := readRows(aboveTheFooter(screenOf(test, handPost(test, testCase.screen, tallHeight, handDiagram(testCase.width)))))
			if !strings.Contains(read, testCase.shown) {
				test.Errorf("the post =\n%s\nwant %q on it", read, testCase.shown)
			}
		})
	}
}

// A chart is drawn in its box marks, each part's name and each label on the screen and not its alt text, on a terminal
// of 80 cells and of 132, in a row or one under another; where its room holds it in neither, as with a label of one
// word wider than the room, its alt text stands in for it.
func TestAChartIsDrawnWhereItsRoomHoldsTheChart(test *testing.T) {
	const (
		narrowScreen = 80
		roomyScreen  = 132
	)
	drawn := []string{"Reader", "Page", "asks", "thinks", "answers"}
	cases := []struct {
		name   string
		screen int
		label  string
		shown  []string
		lacks  string
	}{
		{name: "80 cells", screen: narrowScreen, label: "asks", shown: drawn, lacks: handChartAlt},
		{name: "132 cells", screen: roomyScreen, label: "asks", shown: drawn, lacks: handChartAlt},
		{name: "a label wider than the room", screen: narrowScreen, label: strings.Repeat("n", narrowScreen), shown: []string{handChartAlt}, lacks: "Reader"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			read := readRows(aboveTheFooter(screenOf(test, handPost(test, testCase.screen, tallHeight, handChart(testCase.label)))))
			for _, shown := range testCase.shown {
				if !strings.Contains(read, shown) {
					test.Errorf("the post =\n%s\nwant %q on it", read, shown)
				}
			}
			if strings.Contains(read, testCase.lacks) {
				test.Errorf("the post =\n%s\nwant no %q on it", read, testCase.lacks)
			}
		})
	}
}

// The alt text of a hand-made chart
const handChartAlt = "The reader asks the page, which answers"

// handChart is a chart of a reader and a page: the reader asks the page by the label given, the page thinks, and
// answers the reader back.
func handChart(label string) document.Chart {
	return document.Chart{
		Alt: handChartAlt, Caption: "",
		Parts: []document.ChartPart{{ID: "Reader", Name: "Reader", Ours: true}, {ID: "Page", Name: "Page", Ours: false}},
		Edges: []document.ChartEdge{
			{From: "Reader", To: "Page", Label: label, Kind: document.ChartStep},
			{From: "Page", To: "Page", Label: "thinks", Kind: document.ChartLoop},
			{From: "Page", To: "Reader", Label: "answers", Kind: document.ChartReturn},
		},
		Live: document.Anchor{Page: document.PostPage("reading-slowly"), Name: "chart"},
	}
}

// A diagram wider than the terminal is drawn wrapped, its label on several lines, not stood in for by its alt text.
func TestADiagramWiderThanTheTerminalIsDrawnWrapped(test *testing.T) {
	label := strings.TrimSpace(strings.Repeat("a word of the label ", commonWidth))
	read := readRows(aboveTheFooter(screenOf(test, handPost(test, commonWidth, tallHeight, handLabelledDiagram(label)))))
	if !strings.Contains(read, "Reader") || strings.Contains(read, "The reader asks") {
		test.Errorf("the post =\n%s\nwant the diagram's box marks on it, not its alt text", read)
	}
}

// A diagram that reaches into the sources' column starts below the last row the notes beside the text above it take,
// so the notes hanging beside the paragraph above end before the drawing begins: above the row over the boxes' names.
func TestNotesBesideTheTextEndAboveAWideDiagram(test *testing.T) {
	cases := []struct {
		name  string
		notes int
	}{
		{name: "one note", notes: 1},
		{name: "several notes", notes: 3},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			rows := strings.Split(aboveTheFooter(screenOf(test, handPost(test, sourcedWidth, tallHeight, citing(testCase.notes), handDiagram(textMeasure+1)))), lineEnd)
			notesEnd := slices.IndexFunc(rows, func(row string) bool { return strings.Contains(row, lastNoteWord) })
			names := slices.IndexFunc(rows, func(row string) bool { return strings.Contains(row, "Reader") })
			if notesEnd < 0 || names < 0 || notesEnd >= names-1 {
				test.Errorf("the post =\n%s\nwant the notes' last row, %d, above the row over the boxes' names, %d", strings.Join(rows, lineEnd), notesEnd, names)
			}
		})
	}
}

// A heading after a diagram moved down clear of the notes above it is still gone to at its own line.
func TestAHeadingAfterAMovedDiagramIsGoneToAtItsLine(test *testing.T) {
	// words enough under the heading for the page to scroll it to its top
	words := slices.Repeat([]document.Block{document.Paragraph{Spans: textOf("Words.")}}, commonHeight)
	after := document.Section{Title: textOf("After the picture"), Name: "after-the-picture", Blocks: words}
	post := handPost(test, sourcedWidth, commonHeight, citing(1), handDiagram(textMeasure+1), after)
	if top := firstRowOf(screenOf(test, commanded(test, post, after.Name))); !strings.Contains(top, "After the picture") {
		test.Errorf("after :%s the first row = %q, want the heading on it", after.Name, top)
	}
}

// How many times a note says its words, to run on past the paragraph that cites it; and the word the last note ends
// in
const (
	noteRepeats  = 8
	lastNoteWord = "zebra"
)

// citing is a paragraph citing notes, each long enough to run on past it, the last ending in its own word.
func citing(notes int) document.Paragraph {
	source := strings.Repeat("a long source that runs on ", noteRepeats)
	spans := []document.Span{document.Text{Text: "Cited."}}
	for number := 1; number < notes; number++ {
		spans = append(spans, document.Note{Number: number, Spans: textOf(source)})
	}
	spans = append(spans, document.Note{Number: notes, Spans: textOf(source + lastNoteWord)})
	return document.Paragraph{Spans: spans}
}

// How wide a hand-made diagram is that fits any column of the tests; and the cells of a label that sets the width of a
// hand-made diagram alone, by which its cells besides its label's are measured, and the room it is laid out in then
const (
	handDiagramWidth       = 19
	handMeasuringLabel     = 20
	handMeasuringRoomCells = 1000
)

// handDiagram is a diagram of two participants and a message between them whose label is one word, which no wrapping
// breaks, so that the diagram takes the width given across: it says whether the diagram fits a column.
func handDiagram(width int) document.Diagram {
	measured := compose.LayOut(handLabelledDiagram(strings.Repeat("n", handMeasuringLabel)).Drawing, handMeasuringRoomCells)
	return handLabelledDiagram(strings.Repeat("n", width-(measured.Width-handMeasuringLabel)))
}

// handLabelledDiagram is a diagram of two participants and a message between them, the label given.
func handLabelledDiagram(label string) document.Diagram {
	return document.Diagram{
		Alt: "The reader asks the page", Caption: "",
		Drawing: document.Drawing{
			Participants: []document.Participant{{ID: "Reader", Name: "Reader", Ours: false}, {ID: "Page", Name: "Page", Ours: false}},
			Messages:     []document.Message{{From: "Reader", To: "Page", Label: label, New: false}},
		},
		Live: document.Anchor{Page: document.PostPage("reading-slowly"), Name: "diagram"},
	}
}

// An item of a list that opens with a block, a picture, code, a quote, a table or a list, keeps that block.
func TestAnItemOpeningWithABlockKeepsTheBlock(test *testing.T) {
	picture := document.Figure{Picture: document.File{Page: document.PostPage("reading-slowly"), Name: "shelf.svg"}, Alt: "A shelf", Caption: "", Width: 1, Height: 1}
	code := document.CodeBlock{Language: "go", Runs: []document.CodeRun{{Kind: document.CodePlain, Text: "main()"}}}
	quote := document.Quote{Blocks: []document.Block{document.Paragraph{Spans: textOf("A quote")}}}
	table := document.Table{Header: document.Row{Cells: nil}, Rows: []document.Row{{Cells: []document.Cell{
		{Spans: textOf("Reading")}, {Spans: textOf("Kept")},
	}}}}
	inner := document.List{Ordered: false, Start: 0, Tight: true, Items: []document.Item{{Blocks: []document.Block{document.Paragraph{Spans: textOf("inside")}}}}}
	items := []document.Item{{Blocks: []document.Block{picture}}, {Blocks: []document.Block{code}}, {Blocks: []document.Block{quote}}, {Blocks: []document.Block{table}}, {Blocks: []document.Block{inner}}}
	read := readRows(aboveTheFooter(screenOf(test, handPost(test, commonWidth, tallHeight, document.List{Ordered: false, Start: 0, Tight: true, Items: items}))))
	for _, want := range []string{"A shelf", "main()", "A quote", "Reading", "Kept", "inside"} {
		if !strings.Contains(read, want) {
			test.Errorf("the post =\n%s\nwant %q on it", read, want)
		}
	}
}
