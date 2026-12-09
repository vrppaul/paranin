package content

import (
	"bytes"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/yuin/goldmark/ast"
	extensionast "github.com/yuin/goldmark/extension/ast"

	"github.com/vrppaul/paranin/internal/words"
)

// A post that loads, which a case writes beside the fixture's own posts, changed: its body's lines are the file's 8th
// to 12th
const samplePost = `---
id: 3
title: A sample post
description: What a sample says.
status: published
published: 2026-11-10T09:00+01:00
---
A paragraph.

## A section

Its text.
`

// A series that loads, which a case writes beside the fixture's own series, changed
const sampleSeries = `title: Tools
line: On the tools a writer keeps.
posts: [notes-on-tools]
`

// A translation of the fixture's series that loads in place of its own in Russian, which a case writes changed
const sampleSeriesTranslation = `title: Чтение
line: Как читатель удерживает прочитанное.
`

// Where the fixture's series is translated into Russian
const fixtureSeriesTranslation = "series/reading.ru.yaml"

// A translation that loads in place of the fixture post's own in Russian, which a case writes changed: its body's lines
// are the file's 8th to 12th
const sampleTranslation = `---
title: Пример
description: Что говорит пример.
status: published
published: 2026-11-16T09:00+01:00
` + sourceLine + `
---
Абзац.

## Раздел

Его текст.
`

// The line of the sample translation that names the original's text it was made from, as it stands
const sourceLine = "source: " + currentSource

// Where a case writes the sample translation, and the language it is in; and the sources a translation names the
// fixture post's text by, as it stands and as its revision of the 10th keeps it
const (
	translationFile = "posts/reading-slowly/post.ru.md"
	russian         = "ru"
	currentSource   = "en@62e3d54503f9"
	revisionSource  = "en@52e9fe85faec"
)

// Where a case writes a sample unless it names another place, and the fixture's post of every kind of block
const (
	samplePostFile   = "posts/sample-post/post.en.md"
	sampleSeriesFile = "series/tools.yaml"
	samplePostSlug   = "sample-post"
	fixturePostSlug  = "reading-slowly"
	fixtureProject   = "tidy-tool"
)

// postFields are the fields of a loaded post a test reads, its times as RFC 3339 writes them.
type postFields struct {
	ID          int
	Title       string
	Description string
	Status      Status
	Published   string
	Updated     string
	Tags        []string
	Releases    []string
	Discussions []discussionFields
}

type discussionFields struct {
	Site    string
	Address string
}

// placedFault is where a fault stands, its file, and its field or its line where it names one, and its kind.
type placedFault struct {
	file  string
	field string
	line  int
	kind  FaultKind
}

func TestAPostLoadsWithItsFieldsAndItsBodyParsed(test *testing.T) {
	snapshot, err := Load(fixtureFolder(test))
	if err != nil {
		test.Fatalf("Load of the fixture = %v, want no error", err)
	}
	post := postNamed(test, snapshot, "", fixturePostSlug)
	got := postFields{
		ID: post.ID, Title: post.Title, Description: post.Description, Status: post.Status,
		Published: post.Published.At().Format(time.RFC3339), Updated: post.Updated.Start().Format(time.DateOnly),
		Tags: post.Tags, Releases: post.Releases, Discussions: nil,
	}
	for _, discussion := range post.Discussions {
		got.Discussions = append(got.Discussions, discussionFields{Site: discussion.Site, Address: discussion.Address.Written()})
	}
	want := postFields{
		ID: 1, Title: "Reading slowly", Description: "Why a page read twice is read once.", Status: StatusPublished,
		Published: "2026-11-10T09:00:00+01:00", Updated: "2026-11-12", Tags: []string{"reading", "terminals"}, Releases: []string{"1.0.0", "1.1.0"},
		Discussions: []discussionFields{{Site: "Lobsters", Address: "https://lobsters.example.test/s/slow"}},
	}
	if !reflect.DeepEqual(got, want) {
		test.Errorf("%s loads as %+v, want %+v", fixturePostSlug, got, want)
	}
	if !bytes.HasPrefix(post.Body.Source, []byte("A page read twice")) {
		test.Errorf("%s's body = %q, want it to start after the front matter", fixturePostSlug, post.Body.Source)
	}
	kinds := kindsOf(post.Body.Tree)
	for _, kind := range []ast.NodeKind{extensionast.KindTable, extensionast.KindFootnoteList, ast.KindList, ast.KindBlockquote, ast.KindFencedCodeBlock} {
		if !slices.Contains(kinds, kind) {
			test.Errorf("%s's tree holds %v, want a %v among them", fixturePostSlug, kinds, kind)
		}
	}
}

// A translation loads as the content in its language: the language's words, and each post translated into it, its own
// title, lead, status, dates and body, and its original's number, tags, releases and discussions, which are the post's
// alone.
func TestATranslationLoadsWithItsOwnTextAndItsOriginalsFacts(test *testing.T) {
	snapshot, err := Load(fixtureFolder(test))
	if err != nil {
		test.Fatalf("Load of the fixture = %v, want no error", err)
	}
	languages := []string{}
	for _, edition := range snapshot.Editions() {
		languages = append(languages, edition.Words.Tag()+":"+edition.Words.Translation())
	}
	if want := []string{"en:", "ru:ru"}; !slices.Equal(languages, want) {
		test.Fatalf("the editions' languages = %q, want %q", languages, want)
	}
	translated := snapshot.Translations[0]
	post := postNamed(test, snapshot, russian, fixturePostSlug)
	got := postFields{
		ID: post.ID, Title: post.Title, Description: post.Description, Status: post.Status,
		Published: post.Published.At().Format(time.RFC3339), Updated: post.Updated.Written(), Tags: post.Tags, Releases: post.Releases,
		Discussions: nil,
	}
	for _, discussion := range post.Discussions {
		got.Discussions = append(got.Discussions, discussionFields{Site: discussion.Site, Address: discussion.Address.Written()})
	}
	want := postFields{
		ID: 1, Title: "Медленное чтение", Description: "Почему страницу, прочитанную дважды, читают один раз.", Status: StatusPublished,
		Published: "2026-11-15T10:00:00+03:00", Updated: "", Tags: []string{"reading", "terminals"}, Releases: []string{"1.0.0", "1.1.0"},
		Discussions: []discussionFields{{Site: "Lobsters", Address: "https://lobsters.example.test/s/slow"}},
	}
	if !reflect.DeepEqual(got, want) || post.Translation != "ru" {
		test.Errorf("%s in Russian loads as %+v in %q, want %+v in %q", fixturePostSlug, got, post.Translation, want, "ru")
	}
	if !bytes.HasPrefix(post.Body.Source, []byte("Страницу")) || len(translated.Posts) != 1 {
		test.Errorf("the Russian content = %d posts, the first's body %q; want 1, its own", len(translated.Posts), post.Body.Source)
	}
}

// A translation names the text of its original it was made from, by its hash: where that is the original's text as it
// stands, it is current; where it is an older version, a revision's or one edited since, it is stale, which the load
// warns of at its source and refuses nothing for.
func TestATranslationMadeFromAnOlderTextIsStale(test *testing.T) {
	cases := []struct {
		name     string
		source   string
		stale    bool
		warnings []placedFault
	}{
		{name: "made from the original as it stands", source: currentSource, stale: false, warnings: []placedFault{}},
		{name: "made from a version a revision keeps", source: revisionSource, stale: true, warnings: []placedFault{{file: translationFile, field: "source", line: 6, kind: FaultStale}}},
		{name: "made from a text kept nowhere", source: "en@000000000000", stale: true, warnings: []placedFault{{file: translationFile, field: "source", line: 6, kind: FaultStale}}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := sampleWith(test, sampleTranslation, currentSource, testCase.source)
			snapshot, err := Load(writtenFile(fixtureFolder(test), translationFile, written))
			if err != nil {
				test.Fatalf("Load = %v, want no error", err)
			}
			warnings := []placedFault{}
			for _, warning := range snapshot.Warnings {
				warnings = append(warnings, placedOf(warning))
			}
			stale := postNamed(test, snapshot, russian, fixturePostSlug).Stale
			if stale != testCase.stale || !slices.Equal(warnings, testCase.warnings) {
				test.Errorf("a translation of source %q is stale: %t, warned at %+v; want %t, at %+v", testCase.source, stale, warnings, testCase.stale,
					testCase.warnings)
			}
		})
	}
}

// The snapshot keeps the posts in the order of their slugs, which no edit of a post's fields changes.
func TestThePostsComeInTheOrderOfTheirSlugs(test *testing.T) {
	snapshot, err := Load(writtenFile(fixtureFolder(test), "posts/a-first/post.en.md", samplePost))
	if err != nil {
		test.Fatalf("Load = %v, want no error", err)
	}
	slugs := []string{}
	for _, post := range snapshot.Own.Posts {
		slugs = append(slugs, post.Slug)
	}
	if want := []string{"a-first", "notes-on-tools", fixturePostSlug}; !slices.Equal(slugs, want) {
		test.Errorf("the posts' slugs = %q, want %q", slugs, want)
	}
}

// A series loads in each language with its parts in order: its title, line and parts to come as its file in the
// language writes them, its original's where it has none there, and its project and its posts its original's.
func TestASeriesLoadsInEachLanguageWithItsPartsInOrder(test *testing.T) {
	cases := []struct {
		name   string
		folder fstest.MapFS
		want   map[string][]Series
	}{
		{
			name: "a series written in Russian too", folder: fixtureFolder(test),
			want: map[string][]Series{
				words.English: {{Name: "reading", Title: "Reading", Line: "How a reader keeps what they read.", Project: fixtureProject, Posts: []string{fixturePostSlug}, ToCome: []string{"Reading aloud"}}},
				russian:       {{Name: "reading", Title: "Чтение", Line: "Как читатель удерживает прочитанное.", Project: fixtureProject, Posts: []string{fixturePostSlug}, ToCome: []string{"Чтение вслух"}}},
			},
		},
		{
			name: "a series written in English alone", folder: withoutFile(fixtureFolder(test), fixtureSeriesTranslation),
			want: map[string][]Series{
				words.English: {{Name: "reading", Title: "Reading", Line: "How a reader keeps what they read.", Project: fixtureProject, Posts: []string{fixturePostSlug}, ToCome: []string{"Reading aloud"}}},
				russian:       {{Name: "reading", Title: "Reading", Line: "How a reader keeps what they read.", Project: fixtureProject, Posts: []string{fixturePostSlug}, ToCome: []string{"Reading aloud"}}},
			},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot, err := Load(testCase.folder)
			if err != nil {
				test.Fatalf("Load = %v, want no error", err)
			}
			got := map[string][]Series{}
			for _, edition := range snapshot.Editions() {
				got[edition.Words.Tag()] = edition.Series
			}
			if !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("the series by language = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

// A post is CommonMark with GFM's tables and footnotes, and nothing else of GFM: the rest reads as CommonMark does. A
// term between two == reads as one, and == inside code as code.
func TestAPostsBodyReadsAsCommonMarkWithTablesAndFootnotes(test *testing.T) {
	cases := []struct {
		name    string
		body    string
		kind    ast.NodeKind
		present bool
	}{
		{name: "a table", body: "| Reading | Kept |\n| --- | --- |\n| Slow | Most |", kind: extensionast.KindTable, present: true},
		{name: "a footnote", body: "Its text.[^note]\n\n[^note]: A note.", kind: extensionast.KindFootnote, present: true},
		{name: "an address in angle brackets", body: "See <https://other.test>.", kind: ast.KindAutoLink, present: true},
		{name: "a bare address, as text", body: "See https://example.test now.", kind: ast.KindAutoLink, present: false},
		{name: "a strikethrough, as text", body: "~~Its~~ text.", kind: extensionast.KindStrikethrough, present: false},
		{name: "a task, as an item", body: "- [ ] a task", kind: extensionast.KindTaskCheckBox, present: false},
		{name: "dashes and quotes, as written", body: `Its -- "text".`, kind: ast.KindString, present: false},
		{name: "a term", body: "Call it a ==gateway==.", kind: KindTerm, present: true},
		{name: "a term in Cyrillic", body: "Назовём её ==шлюзом==.", kind: KindTerm, present: true},
		{name: "a term's marks in a code span, as code", body: "Its `a ==b== c` text.", kind: KindTerm, present: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := sampleWith(test, samplePost, "Its text.", testCase.body)
			snapshot, err := Load(writtenFile(fixtureFolder(test), samplePostFile, written))
			if err != nil {
				test.Fatalf("Load with the body %q = %v, want no error", testCase.body, err)
			}
			kinds := kindsOf(postNamed(test, snapshot, "", samplePostSlug).Body.Tree)
			if slices.Contains(kinds, testCase.kind) != testCase.present {
				test.Errorf("the body %q reads as %v, want a %v among them: %t", testCase.body, kinds, testCase.kind, testCase.present)
			}
		})
	}
}

// The format lets a post through that holds a tab inside code, which gofmt writes, a reference to a footnote or a
// term's mark written as code or escaped, front matter whose fences end as a file written on Windows ends its lines,
// and a pause inside a part, in each of the marks CommonMark breaks a theme with.
func TestAPostTheFormatAllowsLoads(test *testing.T) {
	cases := []struct {
		name        string
		original    string
		replacement string
	}{
		{name: "a tab in fenced code", original: "Its text.", replacement: "```go\nfunc main() {\n\tprintln()\n}\n```"},
		{name: "a tab in indented code", original: "Its text.", replacement: "\tprintln()"},
		{name: "a tab in a code span", original: "Its text.", replacement: "Its `a\tb` text."},
		{name: "a reference written as code", original: "Its text.", replacement: "Its `[^note]` text."},
		{name: "a reference escaped", original: "Its text.", replacement: `Its \[^note] text.`},
		{name: "a term's mark written as code", original: "Its text.", replacement: "Its `a == b` text."},
		{name: "a term's mark escaped", original: "Its text.", replacement: `Its a \== b text.`},
		{name: "a term inside strong text", original: "Its text.", replacement: "Its **==text==**."},
		{name: "an opening fence with a carriage return", original: "---\nid: 3", replacement: "---\r\nid: 3"},
		{name: "a closing fence with a carriage return", original: "---\nA paragraph.", replacement: "---\r\nA paragraph."},
		{name: "a link to a mailbox", original: "Its text.", replacement: "Its [mail](mailto:mira@example.test)."},
		{name: "a mailbox in angle brackets", original: "Its text.", replacement: "Its <mira@example.test>."},
		{name: "a link over plain HTTP", original: "Its text.", replacement: "Its [text](http://other.test)."},
		{name: "a link to a page of the site, by its path from the root", original: "Its text.", replacement: "Its [text](/projects/tidy-tool)."},
		{name: "a link to a section of a page of the site", original: "Its text.", replacement: "Its [text](/blog/reading-slowly#what-a-reader-keeps)."},
		{name: "a reference to a letter", original: "Its text.", replacement: "Its &amp; &#233; text."},
		{name: "a reference to a control character as code", original: "Its text.", replacement: "Its `&#27;` text."},
		{name: "a reference to a control character escaped", original: "Its text.", replacement: `Its \&#27; text.`},
		{name: "a pause of stars", original: "Its text.", replacement: "Its text.\n\n***\n\nMore."},
		{name: "a pause of hyphens", original: "Its text.", replacement: "Its text.\n\n---\n\nMore."},
		{name: "a pause of underscores", original: "Its text.", replacement: "Its text.\n\n___\n\nMore."},
		{name: "a diagram's alt text and caption holding a semicolon and a hash", original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccTitle: Step #1; asking\naccDescr: Two talk; one asks #1.\nA->>B: hi\n```"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := sampleWith(test, samplePost, testCase.original, testCase.replacement)
			if _, err := Load(writtenFile(fixtureFolder(test), samplePostFile, written)); err != nil {
				test.Errorf("Load with %q = %v, want no error", testCase.replacement, err)
			}
		})
	}
}

// A heading of the title's level is said once: the level it stands for is the author's to say, so the heading after
// it is no fault of a skipped level.
func TestAHeadingOfTheTitlesLevelIsTheOneFaultOfItsHeadings(test *testing.T) {
	written := sampleWith(test, samplePost, "## A section\n\nIts text.", "# A section\n\n### Its part")
	faults := faultsOf(test, writtenFile(fixtureFolder(test), samplePostFile, written))
	places := []placedFault{}
	for _, fault := range faults {
		places = append(places, placedOf(fault))
	}
	if want := []placedFault{{file: samplePostFile, field: "", line: 10, kind: FaultTitleLevel}}; !slices.Equal(places, want) {
		test.Errorf("faults with a heading of level 1, then one of 3 = %q, want one at %+v alone", faults, want)
	}
}

// A post may be updated on the day it was published, as its own zone counts the day, or later.
func TestAPostsUpdateComesNoEarlierThanTheDayOfItsPublishing(test *testing.T) {
	cases := []struct {
		name      string
		published string
		updated   string
	}{
		{name: "the next day", published: "2026-11-10T09:00+01:00", updated: "2026-11-11"},
		{name: "the same day, before midnight in UTC", published: "2026-11-10T00:30+01:00", updated: "2026-11-10"},
		{name: "the same day, after midnight in UTC", published: "2026-11-10T23:30-02:00", updated: "2026-11-10"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := sampleWith(test, samplePost, "published: 2026-11-10T09:00+01:00",
				"published: "+testCase.published+"\nupdated: "+testCase.updated)
			_, err := Load(writtenFile(fixtureFolder(test), samplePostFile, written))
			if err != nil {
				test.Errorf("Load of a post published %s, updated %s = %v, want it to load", testCase.published, testCase.updated, err)
			}
		})
	}
}

// Every fault of a post or a series stands at its file and at its field, or at its line in the post's body, so the
// author finds it from the fault alone.
func TestEveryFaultOfAPostOrASeriesStandsAtItsPlace(test *testing.T) {
	cases := []struct {
		name        string
		sample      string
		file        string
		original    string
		replacement string
		want        placedFault
	}{
		{name: "raw HTML of a block", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "<div>Its text.</div>", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultRawHTML}},
		{name: "raw HTML in a line", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its <b>text</b>.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultRawHTML}},
		{name: "raw HTML in a table", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "| Kept |\n| --- |\n| <b>Most</b> |", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultRawHTML}},
		{name: "a first heading that skips a level", sample: samplePost, file: samplePostFile, original: "## A section", replacement: "### A section", want: placedFault{file: samplePostFile, field: "", line: 10, kind: FaultSkippedLevel}},
		{name: "a heading that skips a level after another", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its text.\n\n#### Deeper", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultSkippedLevel}},
		{name: "a widget of no name", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget\nalt: A cache.\n```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotAWidgetName}},
		{name: "a widget named in small letters", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget cache\nalt: A cache.\n```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotAWidgetName}},
		{name: "a widget of two names", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Page Cache\nalt: A cache.\n```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotAWidgetName}},
		{name: "a widget with no alt text", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\ncaption: A cache.\n```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNoAlt}},
		{name: "a widget's empty alt text", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\npages: 4\nalt: \"\"\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultNotOneLine}},
		{name: "a widget's alt text of two lines", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: |\n  A cache,\n  read twice.\n```", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultNotOneLine}},
		{name: "a widget's alt text of no text", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: [a, cache]\n```", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultNotOneLine}},
		{name: "a widget's caption of two lines", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\ncaption: \"Read\\ntwice.\"\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultNotOneLine}},
		{name: "a widget's alt text holding an escape", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: \"A \\e[2J cache.\"\n```", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultActedOnCharacter}},
		{name: "a widget of no props", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\n```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotAMapping}},
		{name: "a widget's props of no YAML", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: [a\n```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotYAML}},
		{name: "a widget's props of no mapping", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\n- alt\n```", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultNotAMapping}},
		{name: "a widget's props of two documents", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\n---\npages: 4\n```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotAMapping}},
		{name: "an anchor in a widget's props", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\npages: &four 4\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultAnchor}},
		{name: "an alias in a widget's props", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\npages: &four 4\nrows: *four\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultAnchor}},
		{name: "a tag of a widget's own", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\npages: !!str 4\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultYAMLTag}},
		{name: "a tab in a widget's props", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A\tcache.\n```", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultActedOnCharacter}},
		{name: "an anchor in a prop's list", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\npages: [&four 4]\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultAnchor}},
		{name: "a tag in a prop's list", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\npages: [!!str 4]\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultYAMLTag}},
		{name: "an escape in a prop's list", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\npages: [\"\\e[2J\"]\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultActedOnCharacter}},
		{name: "an anchor on a prop's key", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\n&key pages: 4\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultAnchor}},
		{name: "a tag on a prop's key", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\n!!str pages: 4\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultYAMLTag}},
		{name: "an escape in a prop's key", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\n\"pa\\eges\": 4\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultActedOnCharacter}},
		{name: "a widget's key of no text", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\n4: pages\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultKeyNotText}},
		{name: "a widget's key twice", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\nalt: A page.\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultNamedTwice}},
		{name: "a key twice, the last one explicit, its value an implicit null", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\n? alt\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultNamedTwice}},
		{name: "a widget's props parted by a carriage return, an escape after it", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: x\rb: \"c\\e\"\n```", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultActedOnCharacter}},
		{name: "a widget's props parted by two carriage returns, an escape after them", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: x\r\rb: \"c\\e\"\n```", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultActedOnCharacter}},
		{name: "a widget's props parted by a line separator, an escape after it", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: x b: \"c\\e\"\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultActedOnCharacter}},
		{name: "a widget's props parted by a next line, an escape after it", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: x\u0085b: \"c\\e\"\n```", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultActedOnCharacter}},
		{name: "a prop JSON holds no number for, of no end", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\npages:\n  - .inf\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultInexactNumber}},
		{name: "a prop JSON holds no number for, no number at all", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\npages: .nan\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultInexactNumber}},
		{name: "a prop JSON holds no number for, past what it counts", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\npages: 18446744073709551615\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultInexactNumber}},
		{name: "a prop of no end YAML reads as text", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\npages: 1e400\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultInexactNumber}},
		{name: "a whole prop past what the page reads exactly", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\npages: 9007199254740992\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultInexactNumber}},
		{name: "a whole prop below what the page reads exactly", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\npages: [-9007199254740992]\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultInexactNumber}},
		{name: "a whole prop past 64 bits, which YAML reads as a fraction", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\npages: 99999999999999999999\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultInexactNumber}},
		{name: "a widget's caption of spaces", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\ncaption: \"  \"\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultNotOneLine}},
		{name: "a prop's key twice", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```widget Cache\nalt: A cache.\npages:\n  size: 4\n  size: 5\n```", want: placedFault{file: samplePostFile, field: "", line: 16, kind: FaultNamedTwice}},
		{name: "a widget in a quote", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "> ```widget Cache\n> alt: A cache.\n> ```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultMisplacedBlock}},
		{name: "a widget in a list's item", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "- one\n\n  ```widget Cache\n  alt: A cache.\n  ```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultMisplacedBlock}},
		{name: "a widget in a footnote", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its text.[^note]\n\n[^note]: A note.\n\n    ```widget Cache\n    alt: A cache.\n    ```", want: placedFault{file: samplePostFile, field: "", line: 16, kind: FaultMisplacedBlock}},
		{name: "a mermaid block that is no sequence diagram and no chart", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nclassDiagram\n```", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultUnknownDiagram}},
		{name: "a diagram's line of no form", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nNote over A: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultUnknownDiagramLine}},
		{name: "a diagram's message with no label's colon", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nA->>B\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultUnknownDiagramLine}},
		{name: "a diagram's message by another arrow", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nA-->>B: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultOtherArrow}},
		{name: "a diagram's message by an open arrow", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nA->B: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultOtherArrow}},
		{name: "a diagram with no alt text", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\nA->>B: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNoAlt}},
		{name: "a diagram's alt text of many lines", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr {\nTwo talk.\n}\nA->>B: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultNotOneLine}},
		{name: "a diagram's participant twice", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nparticipant A\nparticipant A\n```", want: placedFault{file: samplePostFile, field: "", line: 16, kind: FaultNamedTwice}},
		{name: "a diagram's refused before no message", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\n%% refused\nparticipant A\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultIdleMark}},
		{name: "a diagram's second refused before one message", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\n%% refused\n%% refused\nA->>B: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 16, kind: FaultIdleMark}},
		{name: "a chart's refused before a part", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n" + chainOfThree + "%% refused\nD[D]\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultIdleMark}},
		{name: "a diagram's new before no message", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\n%% new\nparticipant A\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultIdleMark}},
		{name: "a diagram's ours at its end", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nA->>B: hi\n%% ours\n```", want: placedFault{file: samplePostFile, field: "", line: 16, kind: FaultIdleMark}},
		{name: "a diagram's message by a cross", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nA-xB: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultOtherArrow}},
		{name: "a diagram's message by an open head", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nA-)B: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultOtherArrow}},
		{name: "a diagram's message both ways", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nA<<->>B: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultOtherArrow}},
		{name: "a diagram's line holding an arrow's mark inside a word", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nNote over pre-x: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultUnknownDiagramLine}},
		{name: "an empty mermaid block", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultUnknownDiagram}},
		{name: "a diagram's caption twice", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\naccTitle: Talk\naccTitle: More talk\nA->>B: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 16, kind: FaultNamedTwice}},
		{name: "a diagram's mark before sequenceDiagram", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n%% new\nsequenceDiagram\naccDescr: Two talk.\nA->>B: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultIdleMark}},
		{name: "a diagram's second new before one message", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\n%% new\n%% new\nA->>B: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 16, kind: FaultIdleMark}},
		{name: "a diagram's message activating its participant", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nA->>+B: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultMermaidCharacter}},
		{name: "a diagram's id holding a comma", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nA,C->>B: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultMermaidCharacter}},
		{name: "a diagram's line holding a semicolon", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nA->>B: hi; and more\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultMermaidCharacter}},
		{name: "a diagram's line holding a hash", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nA->>B: hi #1\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultMermaidCharacter}},
		{name: "a diagram's id of two words before its name", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nparticipant Our Wrapper as Wrapper\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultMermaidCharacter}},
		{name: "a diagram's configuration", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n%%{init: {}}%%\nsequenceDiagram\naccDescr: Two talk.\nA->>B: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultUnknownDiagramLine}},
		{name: "a tab in a diagram", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nA->>B:\thi\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultActedOnCharacter}},
		{name: "a diagram in a list's item", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "- one\n\n  ```mermaid\n  sequenceDiagram\n  accDescr: Two talk.\n  A->>B: hi\n  ```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultMisplacedBlock}},
		{name: "a diagram in a footnote", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its text.[^note]\n\n[^note]: A note.\n\n    ```mermaid\n    sequenceDiagram\n    accDescr: Two talk.\n    A->>B: hi\n    ```", want: placedFault{file: samplePostFile, field: "", line: 16, kind: FaultMisplacedBlock}},
		{name: "a diagram in a quote", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "> ```mermaid\n> sequenceDiagram\n> accDescr: Two talk.\n> A->>B: hi\n> ```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultMisplacedBlock}},
		{name: "a diagram's message inside a box", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nbox G\nparticipant A\nA->>B: hi\nend\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultInBox}},
		{name: "a diagram's box inside a box", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nbox G\nparticipant A\nbox H\nparticipant B\nend\nend\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultInBox}},
		{name: "a diagram's end with no box open", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nA->>B: hi\nend\n```", want: placedFault{file: samplePostFile, field: "", line: 16, kind: FaultUnmatchedBox}},
		{name: "a diagram's box open at its end", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nbox G\nparticipant A\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultUnmatchedBox}},
		{name: "a diagram's box with no participant", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nbox G\nend\nA->>B: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultEmpty}},
		{name: "a diagram's box with no name", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nbox\nparticipant A\nend\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultEmpty}},
		{name: "a diagram's box named from a colour's word", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nbox red Team\nparticipant A\nend\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultMermaidKeyword}},
		{name: "a diagram's box named from a colour's word a mark ends", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nbox Red-team agent\nparticipant A\nend\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultMermaidKeyword}},
		{name: "a diagram's box named from a colour's word an apostrophe ends", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nbox Gold's harness\nparticipant A\nend\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultMermaidKeyword}},
		{name: "a diagram's box named from a system colour", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nbox Window manager\nparticipant A\nend\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultMermaidKeyword}},
		{name: "a diagram's box named from a colour function", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nbox RGB(0,0,0) Team\nparticipant A\nend\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultMermaidKeyword}},
		{name: "a diagram's ours before a box", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\n%% ours\nbox G\nparticipant A\nend\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultIdleMark}},
		{name: "a diagram's new before a box's end", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nbox G\nparticipant A\n%% new\nend\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultIdleMark}},
		{name: "a chart drawn top down", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nflowchart TD\naccDescr: A chain.\nA[A]\n```", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultUnknownDiagram}},
		{name: "a chart's edge past a neighbour", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n" + chainOfThree + "A --> C\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultNotAChain}},
		{name: "a chart's edge back to a part before", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n" + chainOfThree + "C --> B\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultNotAChain}},
		{name: "a chart's second return", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n" + chainOfThree + "C --> A\nC -->|again| A\n```", want: placedFault{file: samplePostFile, field: "", line: 19, kind: FaultNotAChain}},
		{name: "a chart's second edge between two neighbours", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n" + chainOfThree + "A --> B\nA -->|again| B\n```", want: placedFault{file: samplePostFile, field: "", line: 19, kind: FaultNotAChain}},
		{name: "a chart's edge naming a part declared after it", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nflowchart LR\naccDescr: A chain.\nA[A]\nA --> B\nB[B]\n```", want: placedFault{file: samplePostFile, field: "", line: 16, kind: FaultNamesNothing}},
		{name: "a chart's subgraph", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n" + chainOfThree + "subgraph Inner\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultUnknownDiagramLine}},
		{name: "a chart's edge by another arrow", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n" + chainOfThree + "A ==> B\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultUnknownDiagramLine}},
		{name: "a chart's part twice", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n" + chainOfThree + "A[Again]\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultNamedTwice}},
		{name: "a chart's part by a mermaid keyword", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n" + chainOfThree + "end[The end]\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultMermaidKeyword}},
		{name: "a diagram's participant by a mermaid keyword", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nparticipant style\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultMermaidKeyword}},
		{name: "a diagram's message naming a mermaid keyword", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nsequenceDiagram\naccDescr: Two talk.\nA->>end: hi\n```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultMermaidKeyword}},
		{name: "a chart's name holding a bracket", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n" + chainOfThree + "D[The (fourth)]\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultMermaidCharacter}},
		{name: "a chart's label holding a quote", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n" + chainOfThree + "A -->|one \"two\"| B\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultMermaidCharacter}},
		{name: "a chart's new before an edge", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\n" + chainOfThree + "%% new\nA --> B\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultIdleMark}},
		{name: "a chart with no alt text", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "```mermaid\nflowchart LR\nA[A]\n```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNoAlt}},
		{name: "a chart in a quote", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "> ```mermaid\n> flowchart LR\n> accDescr: A chain.\n> A[A]\n> ```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultMisplacedBlock}},
		{name: "a mark of direction in the body", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its ‮ text.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultActedOnCharacter}},
		{name: "a tab in a paragraph", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its\ttext.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultActedOnCharacter}},
		{name: "a tab after a code span", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its `text`\there.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultActedOnCharacter}},
		{name: "a footnote no reference cites", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its text.\n\n[^note]: A note.", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultUncited}},
		{name: "a reference to no footnote", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its text[^note].", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultUnanswered}},
		{name: "a reference to no footnote on a later line", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its text,\nand [^note].", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultUnanswered}},
		{name: "a reference to no footnote after an escaped backslash", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: `Its text\\[^note].`, want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultUnanswered}},
		{name: "a table's row of more cells than its header", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "| A |\n| --- |\n| 1 | 2 |", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultExtraCells}},
		{name: "a footnote of two paragraphs", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its text.[^note]\n\n[^note]: A note.\n\n    More of it.", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultNotOneParagraph}},
		{name: "a footnote of a list", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its text.[^note]\n\n[^note]: - a point", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultNotOneParagraph}},
		{name: "a heading citing a footnote", sample: samplePost, file: samplePostFile, original: "## A section\n\nIts text.", replacement: "## A section[^note]\n\nIts text.\n\n[^note]: A source.", want: placedFault{file: samplePostFile, field: "", line: 10, kind: FaultMisplacedCitation}},
		{name: "a footnote citing a footnote", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its text.[^one]\n\n[^one]: See [^two].\n[^two]: A source.", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultMisplacedCitation}},
		{name: "a heading in a quote", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "> ## Inside\n>\n> Words.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultMisplacedBlock}},
		{name: "a heading in a list's item", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "- one\n\n  ## Inside", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultMisplacedBlock}},
		{name: "a pause in a quote", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "> One.\n>\n> ***\n>\n> Two.", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultMisplacedBlock}},
		{name: "a pause in a list's item", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "- one\n\n  ***\n\n  two", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultMisplacedBlock}},
		{name: "a pause at the body's start", sample: samplePost, file: samplePostFile, original: "A paragraph.", replacement: "***\n\nA paragraph.", want: placedFault{file: samplePostFile, field: "", line: 8, kind: FaultMisplacedBlock}},
		{name: "a pause at the body's end", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its text.\n\n***", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultMisplacedBlock}},
		{name: "a pause before the notes alone", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its text.[^note]\n\n***\n\n[^note]: A note.", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultMisplacedBlock}},
		{name: "a pause before a link's definition alone", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its [text][x].\n\n***\n\n[x]: https://other.test", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultMisplacedBlock}},
		{name: "a term's mark no other closes", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its ==text.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultUnpairedTermMark}},
		{name: "a term's mark no other closes, on a later line", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its text,\nand ==more.", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultUnpairedTermMark}},
		{name: "a term's closing mark after a space", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its ==text ==.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultUnpairedTermMark}},
		{name: "a term's marks of three", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its ===text===.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultUnpairedTermMark}},
		{name: "a term's mark after an escaped backslash", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: `Its \\==text.`, want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultUnpairedTermMark}},
		{name: "a hard line break by a backslash", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its text,\\\nand more.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultHardBreak}},
		{name: "a hard line break by two spaces", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its text,  \nand more.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultHardBreak}},
		{name: "a link by a path from its page", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its [text](p/tidy-tool).", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotAnAddress}},
		{name: "a link to an anchor alone", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its [text](#a-section).", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotAnAddress}},
		{name: "a link to the site's own address", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its [text](https://example.test/projects/tidy-tool).", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultOwnAddress}},
		{name: "a link to the site's own address at its port", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its [text](https://example.test:443/projects/tidy-tool).", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultOwnAddress}},
		{name: "a link to the site's own address in capitals", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its [text](https://EXAMPLE.test/projects/tidy-tool).", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultOwnAddress}},
		{name: "the site's own address in angle brackets", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its <https://example.test/projects/tidy-tool>.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultOwnAddress}},
		{name: "a link to a host with no scheme", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its [text](//other.test/a).", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotAnAddress}},
		{name: "an address of another scheme in angle brackets", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its <ftp://example.test/a>.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotAnAddress}},
		{name: "a link to a mailbox of no bare address", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its [mail](mailto:Mira).", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotAnAddress}},
		{name: "a link with a title", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: `Its [text](https://other.test "a title").`, want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultLinkTitle}},
		{name: "a reference to a control character", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its &#27;[2J text.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultActedOnCharacter}},
		{name: "a reference to a control character in a link's address", sample: samplePost, file: samplePostFile, original: "Its text.", replacement: "Its [text](https://other.test/&#27;).", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultActedOnCharacter}},
		{name: "an escape in a field", sample: samplePost, file: samplePostFile, original: "title: A sample post", replacement: `title: "A \e[2J post"`, want: placedFault{file: samplePostFile, field: "title", line: 3, kind: FaultActedOnCharacter}},
		{name: "no front matter", sample: samplePost, file: samplePostFile, original: "---\nid: 3\n", replacement: "id: 3\n", want: placedFault{file: samplePostFile, field: "", line: 1, kind: FaultNoFrontMatter}},
		{name: "front matter never closed", sample: samplePost, file: samplePostFile, original: "---\nA paragraph.", replacement: "A paragraph.", want: placedFault{file: samplePostFile, field: "", line: 1, kind: FaultUnclosedFrontMatter}},
		{name: "a field no post has", sample: samplePost, file: samplePostFile, original: "id: 3", replacement: "id: 3\nauthor: Mira", want: placedFault{file: samplePostFile, field: "", line: 0, kind: FaultMisshapen}},
		{name: "a number another post has", sample: samplePost, file: samplePostFile, original: "id: 3", replacement: "id: 1", want: placedFault{file: samplePostFile, field: "id", line: 2, kind: FaultNamedTwice}},
		{name: "no number", sample: samplePost, file: samplePostFile, original: "id: 3\n", replacement: "", want: placedFault{file: samplePostFile, field: "id", line: 2, kind: FaultNotPositive}},
		{name: "an empty title", sample: samplePost, file: samplePostFile, original: "title: A sample post", replacement: `title: ""`, want: placedFault{file: samplePostFile, field: "title", line: 3, kind: FaultEmpty}},
		{name: "a title of two lines", sample: samplePost, file: samplePostFile, original: "title: A sample post", replacement: `title: "A sample\npost"`, want: placedFault{file: samplePostFile, field: "title", line: 3, kind: FaultNotOneLine}},
		{name: "no description", sample: samplePost, file: samplePostFile, original: "description: What a sample says.\n", replacement: "", want: placedFault{file: samplePostFile, field: "description", line: 2, kind: FaultEmpty}},
		{name: "a status of no kind", sample: samplePost, file: samplePostFile, original: "status: published", replacement: "status: posted", want: placedFault{file: samplePostFile, field: "status", line: 5, kind: FaultNoneOfTheChoices}},
		{name: "no status", sample: samplePost, file: samplePostFile, original: "status: published\n", replacement: "", want: placedFault{file: samplePostFile, field: "status", line: 2, kind: FaultNoneOfTheChoices}},
		{name: "a published post with no date", sample: samplePost, file: samplePostFile, original: "published: 2026-11-10T09:00+01:00\n", replacement: "", want: placedFault{file: samplePostFile, field: "published", line: 2, kind: FaultEmpty}},
		{name: "a date with no zone", sample: samplePost, file: samplePostFile, original: "published: 2026-11-10T09:00+01:00", replacement: "published: 2026-11-10T09:00", want: placedFault{file: samplePostFile, field: "published", line: 6, kind: FaultNotAMoment}},
		{name: "an update before the post", sample: samplePost, file: samplePostFile, original: "published: 2026-11-10T09:00+01:00", replacement: "published: 2026-11-10T09:00+01:00\nupdated: 2026-11-09", want: placedFault{file: samplePostFile, field: "updated", line: 7, kind: FaultTooEarly}},
		{name: "an update of no date", sample: samplePost, file: samplePostFile, original: "published: 2026-11-10T09:00+01:00", replacement: "published: 2026-11-10T09:00+01:00\nupdated: soon", want: placedFault{file: samplePostFile, field: "updated", line: 7, kind: FaultNotADay}},
		{name: "a tag in capitals", sample: samplePost, file: samplePostFile, original: "status: published", replacement: "status: published\ntags: [Reading]", want: placedFault{file: samplePostFile, field: "tags[0]", line: 6, kind: FaultNotASlug}},
		{name: "a tag twice", sample: samplePost, file: samplePostFile, original: "status: published", replacement: "status: published\ntags: [reading, reading]", want: placedFault{file: samplePostFile, field: "tags[1]", line: 6, kind: FaultNamedTwice}},
		{name: "a discussion over plain HTTP", sample: samplePost, file: samplePostFile, original: "status: published", replacement: "status: published\ndiscussions: [{site: Lobsters, address: \"http://lobsters.example.test/s/x\"}]", want: placedFault{file: samplePostFile, field: "discussions[0].address", line: 6, kind: FaultNotSecure}},
		{name: "a discussion at no site", sample: samplePost, file: samplePostFile, original: "status: published", replacement: "status: published\ndiscussions: [{site: \"\", address: \"https://lobsters.example.test/s/x\"}]", want: placedFault{file: samplePostFile, field: "discussions[0].site", line: 6, kind: FaultEmpty}},
		{name: "a slug in capitals", sample: samplePost, file: "posts/Sample-Post/post.en.md", original: "id: 3", replacement: "id: 3", want: placedFault{file: "posts/Sample-Post", field: "", line: 0, kind: FaultNotASlug}},
		{name: "a slug of digits alone", sample: samplePost, file: "posts/12/post.en.md", original: "id: 3", replacement: "id: 3", want: placedFault{file: "posts/12", field: "", line: 0, kind: FaultNumberName}},
		{name: "a translation into a language of no words", sample: samplePost, file: "posts/reading-slowly/post.de.md", original: "id: 3", replacement: "id: 3", want: placedFault{file: "posts/reading-slowly/post.de.md", field: "", line: 0, kind: FaultNoWords}},
		{name: "a translation of no original", sample: sampleTranslation, file: "posts/empty-post/post.ru.md", original: "title:", replacement: "title:", want: placedFault{file: "posts/empty-post/post.en.md", field: "", line: 0, kind: FaultUnreadable}},
		{name: "a translation's number, the post's own", sample: sampleTranslation, file: translationFile, original: "title:", replacement: "id: 1\ntitle:", want: placedFault{file: translationFile, field: "", line: 0, kind: FaultMisshapen}},
		{name: "a translation with no title", sample: sampleTranslation, file: translationFile, original: "title: Пример", replacement: `title: ""`, want: placedFault{file: translationFile, field: "title", line: 2, kind: FaultEmpty}},
		{name: "a translation with no status", sample: sampleTranslation, file: translationFile, original: "status: published\n", replacement: "", want: placedFault{file: translationFile, field: "status", line: 2, kind: FaultNoneOfTheChoices}},
		{name: "a translation's heading of the title's level", sample: sampleTranslation, file: translationFile, original: "## Раздел", replacement: "# Раздел", want: placedFault{file: translationFile, field: "", line: 10, kind: FaultTitleLevel}},
		{name: "raw HTML in a translation", sample: sampleTranslation, file: translationFile, original: "Его текст.", replacement: "<b>Его</b> текст.", want: placedFault{file: translationFile, field: "", line: 12, kind: FaultRawHTML}},
		{name: "a translation's picture of no file", sample: sampleTranslation, file: translationFile, original: "Его текст.", replacement: "![Страница](missing.png)", want: placedFault{file: translationFile, field: "", line: 12, kind: FaultUnreadable}},
		{name: "a translation with no source", sample: sampleTranslation, file: translationFile, original: sourceLine + "\n", replacement: "", want: placedFault{file: translationFile, field: "source", line: 2, kind: FaultEmpty}},
		{
			name: "a translation's source in its own language", sample: sampleTranslation, file: translationFile, original: "source: en@", replacement: "source: ru@",
			want: placedFault{file: translationFile, field: "source", line: 6, kind: FaultNotASource},
		},
		{
			name: "a translation's source of a short hash", sample: sampleTranslation, file: translationFile, original: currentSource, replacement: "en@520f975",
			want: placedFault{file: translationFile, field: "source", line: 6, kind: FaultNotASource},
		},
		{
			name: "a translation's source of no hash", sample: sampleTranslation, file: translationFile, original: currentSource, replacement: "62e3d54503f9",
			want: placedFault{file: translationFile, field: "source", line: 6, kind: FaultNotASource},
		},
		{name: "an original naming a source", sample: samplePost, file: samplePostFile, original: "id: 3", replacement: "id: 3\n" + sourceLine, want: placedFault{file: samplePostFile, field: "", line: 0, kind: FaultMisshapen}},
		{name: "a widget's file", sample: samplePost, file: "posts/reading-slowly/widgets/Cache.svelte", original: "id: 3", replacement: "id: 3", want: placedFault{file: "posts/reading-slowly/widgets", field: "", line: 0, kind: FaultStrayFile}},
		{name: "a file of no part of a post", sample: samplePost, file: "posts/reading-slowly/notes.txt", original: "id: 3", replacement: "id: 3", want: placedFault{file: "posts/reading-slowly/notes.txt", field: "", line: 0, kind: FaultStrayFile}},
		{name: "a post's folder with no post", sample: samplePost, file: "posts/empty-post/notes.txt", original: "id: 3", replacement: "id: 3", want: placedFault{file: "posts/empty-post/post.en.md", field: "", line: 0, kind: FaultUnreadable}},
		{name: "a file among the posts' folders", sample: samplePost, file: "posts/README.md", original: "id: 3", replacement: "id: 3", want: placedFault{file: "posts/README.md", field: "", line: 0, kind: FaultStrayFile}},
		{name: "a series naming no post", sample: sampleSeries, file: sampleSeriesFile, original: "posts: [notes-on-tools]", replacement: "posts: [notes-on-tools, no-such-post]", want: placedFault{file: sampleSeriesFile, field: "posts[1]", line: 3, kind: FaultNamesNothing}},
		{name: "a post twice in a series", sample: sampleSeries, file: sampleSeriesFile, original: "posts: [notes-on-tools]", replacement: "posts: [notes-on-tools, notes-on-tools]", want: placedFault{file: sampleSeriesFile, field: "posts[1]", line: 3, kind: FaultNamedTwice}},
		{name: "a post in two series", sample: sampleSeries, file: sampleSeriesFile, original: "posts: [notes-on-tools]", replacement: "posts: [reading-slowly]", want: placedFault{file: sampleSeriesFile, field: "posts[0]", line: 3, kind: FaultInOtherSeries}},
		{
			name: "a series about no project", sample: sampleSeries, file: sampleSeriesFile, original: "posts: [notes-on-tools]",
			replacement: "posts: [notes-on-tools]\nproject: no-such-tool", want: placedFault{file: sampleSeriesFile, field: "project", line: 4, kind: FaultNamesNothing},
		},
		{
			name: "a series about a project with no page", sample: sampleSeries, file: sampleSeriesFile, original: "posts: [notes-on-tools]",
			replacement: "posts: [notes-on-tools]\nproject: other-tool", want: placedFault{file: sampleSeriesFile, field: "project", line: 4, kind: FaultNoPage},
		},
		{
			name: "a release twice", sample: samplePost, file: samplePostFile, original: "status: published", replacement: "status: published\nreleases: [1.0.0, 1.0.0]",
			want: placedFault{file: samplePostFile, field: "releases[1]", line: 6, kind: FaultNamedTwice},
		},
		{
			name: "a release of no name", sample: samplePost, file: samplePostFile, original: "status: published", replacement: "status: published\nreleases: [\"\"]",
			want: placedFault{file: samplePostFile, field: "releases[0]", line: 6, kind: FaultEmpty},
		},
		{
			name: "releases of a post in no series about a project", sample: samplePost, file: samplePostFile, original: "status: published",
			replacement: "status: published\nreleases: [1.0.0]", want: placedFault{file: samplePostFile, field: "releases", line: 6, kind: FaultIdleMark},
		},
		{name: "a series of no posts", sample: sampleSeries, file: sampleSeriesFile, original: "posts: [notes-on-tools]", replacement: "posts: []", want: placedFault{file: sampleSeriesFile, field: "posts", line: 3, kind: FaultEmpty}},
		{name: "a series with no title", sample: sampleSeries, file: sampleSeriesFile, original: "title: Tools", replacement: `title: ""`, want: placedFault{file: sampleSeriesFile, field: "title", line: 1, kind: FaultEmpty}},
		{name: "a series with no line", sample: sampleSeries, file: sampleSeriesFile, original: "line: On the tools a writer keeps.\n", replacement: "", want: placedFault{file: sampleSeriesFile, field: "line", line: 1, kind: FaultEmpty}},
		{name: "a part to come with no title", sample: sampleSeries, file: sampleSeriesFile, original: "posts: [notes-on-tools]", replacement: "posts: [notes-on-tools]\nto_come: [\"\"]", want: placedFault{file: sampleSeriesFile, field: "to_come[0]", line: 4, kind: FaultEmpty}},
		{name: "an escape in a series", sample: sampleSeries, file: sampleSeriesFile, original: "title: Tools", replacement: `title: "To\aols"`, want: placedFault{file: sampleSeriesFile, field: "title", line: 1, kind: FaultActedOnCharacter}},
		{name: "a field no series has", sample: sampleSeries, file: sampleSeriesFile, original: "title: Tools", replacement: "title: Tools\nauthor: Mira", want: placedFault{file: sampleSeriesFile, field: "", line: 0, kind: FaultMisshapen}},
		{name: "a series name in capitals", sample: sampleSeries, file: "series/Tools.yaml", original: "title: Tools", replacement: "title: Tools", want: placedFault{file: "series/Tools.yaml", field: "", line: 0, kind: FaultNotASlug}},
		{name: "a series name of digits alone", sample: sampleSeries, file: "series/12.yaml", original: "title: Tools", replacement: "title: Tools", want: placedFault{file: "series/12.yaml", field: "", line: 0, kind: FaultNumberName}},
		{name: "a file of no series", sample: sampleSeries, file: "series/notes.txt", original: "title: Tools", replacement: "title: Tools", want: placedFault{file: "series/notes.txt", field: "", line: 0, kind: FaultStrayFile}},
		{name: "a folder among the series", sample: sampleSeries, file: "series/old/tools.yaml", original: "title: Tools", replacement: "title: Tools", want: placedFault{file: "series/old", field: "", line: 0, kind: FaultStrayFile}},
		{
			name: "a series' translation into a language of no words", sample: sampleSeriesTranslation, file: "series/reading.de.yaml", original: "title:",
			replacement: "title:", want: placedFault{file: "series/reading.de.yaml", field: "", line: 0, kind: FaultNoWords},
		},
		{
			name: "a series' translation into English", sample: sampleSeriesTranslation, file: "series/reading.en.yaml", original: "title:",
			replacement: "title:", want: placedFault{file: "series/reading.en.yaml", field: "", line: 0, kind: FaultTranslatedIntoEnglish},
		},
		{
			name: "a series' translation of no series", sample: sampleSeriesTranslation, file: "series/tools.ru.yaml", original: "title:", replacement: "title:",
			want: placedFault{file: "series/tools.ru.yaml", field: "", line: 0, kind: FaultNoOriginal},
		},
		{
			name: "a series' translation naming its posts", sample: sampleSeriesTranslation, file: fixtureSeriesTranslation, original: "title:",
			replacement: "posts: [reading-slowly]\ntitle:", want: placedFault{file: fixtureSeriesTranslation, field: "", line: 0, kind: FaultMisshapen},
		},
		{
			name: "a series' translation with no title", sample: sampleSeriesTranslation, file: fixtureSeriesTranslation, original: "title: Чтение",
			replacement: `title: ""`, want: placedFault{file: fixtureSeriesTranslation, field: "title", line: 1, kind: FaultEmpty},
		},
		{
			name: "a series' translation with no line", sample: sampleSeriesTranslation, file: fixtureSeriesTranslation,
			original: "line: Как читатель удерживает прочитанное.\n", replacement: "", want: placedFault{file: fixtureSeriesTranslation, field: "line", line: 1, kind: FaultEmpty},
		},
		{
			name: "a series' translation's part to come with no title", sample: sampleSeriesTranslation, file: fixtureSeriesTranslation, original: "title: Чтение",
			replacement: "title: Чтение\nto_come: [\"\"]", want: placedFault{file: fixtureSeriesTranslation, field: "to_come[0]", line: 2, kind: FaultEmpty},
		},
		{
			name: "a series' name of digits alone in a translation", sample: sampleSeriesTranslation, file: "series/12.ru.yaml", original: "title:",
			replacement: "title:", want: placedFault{file: "series/12.ru.yaml", field: "", line: 0, kind: FaultNumberName},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := sampleWith(test, testCase.sample, testCase.original, testCase.replacement)
			faults := faultsOf(test, writtenFile(fixtureFolder(test), testCase.file, written))
			if !slices.ContainsFunc(faults, func(fault Fault) bool { return placedOf(fault) == testCase.want }) {
				test.Errorf("faults with %s at %s = %q, want one at %+v", testCase.replacement, testCase.file, faults, testCase.want)
			}
		})
	}
}

// A character no value may hold, written in a post's text, is one fault at its line: the check of the source's
// lines names it, and the check of the text's references does not name it again.
func TestACharacterWrittenInAPostIsOneFault(test *testing.T) {
	written := sampleWith(test, samplePost, "Its text.", "Its \x1b[2J text.")
	faults := faultsOf(test, writtenFile(fixtureFolder(test), samplePostFile, written))
	if count := len(faults); count != 1 {
		test.Errorf("faults with an escape written in the text = %q, want one", faults)
	}
}

// A reference to a character, by its name or its number, reads as the character, and a backslash before a mark keeps
// the mark as written, in a run of text and in a link's address alike.
func TestAReferenceInAPostsTextResolvesToItsCharacter(test *testing.T) {
	cases := []struct {
		name    string
		written string
		resolve func([]byte) string
		want    string
	}{
		{name: "a name in text", written: "Tom &amp; Jerry", resolve: Resolved, want: "Tom & Jerry"},
		{name: "a number in text", written: "a&#35;b", resolve: Resolved, want: "a#b"},
		{name: "an escaped mark in text", written: `snake\_case`, resolve: Resolved, want: "snake_case"},
		{name: "an escaped reference in text", written: `\&amp;`, resolve: Resolved, want: "&amp;"},
		{name: "a name in an address", written: "a?b=1&amp;c=2", resolve: ResolvedAddress, want: "a?b=1&c=2"},
		{name: "an escaped mark in an address", written: `a\_b`, resolve: ResolvedAddress, want: "a_b"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := testCase.resolve([]byte(testCase.written)); got != testCase.want {
				test.Errorf("%q resolves to %q, want %q", testCase.written, got, testCase.want)
			}
		})
	}
}

// A file a folder holds besides the posts and the series keeps none of them from being read, so it holds back no
// fault of what they say: the author fixes both in one pass.
func TestAFileBesideThePostsHoldsBackNoFaultOfWhatTheySay(test *testing.T) {
	cases := []struct {
		name  string
		file  string
		stray placedFault
	}{
		{name: "a translation into a language of no words", file: "posts/sample-post/post.de.md", stray: placedFault{file: "posts/sample-post/post.de.md", field: "", line: 0, kind: FaultNoWords}},
		{name: "a file among the posts' folders", file: "posts/README.md", stray: placedFault{file: "posts/README.md", field: "", line: 0, kind: FaultStrayFile}},
		{name: "a file of no series", file: "series/notes.txt", stray: placedFault{file: "series/notes.txt", field: "", line: 0, kind: FaultStrayFile}},
	}
	heading := placedFault{file: samplePostFile, field: "", line: 10, kind: FaultTitleLevel}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := writtenFile(fixtureFolder(test), samplePostFile, sampleWith(test, samplePost, "## A section", "# A section"))
			faults := faultsOf(test, writtenFile(folder, testCase.file, samplePost))
			places := []placedFault{}
			for _, fault := range faults {
				places = append(places, placedOf(fault))
			}
			if !slices.Contains(places, testCase.stray) || !slices.Contains(places, heading) {
				test.Errorf("faults with %s and a heading of level 1 = %q, want one at %+v and one at %+v", testCase.file, faults,
					testCase.stray, heading)
			}
		})
	}
}

func placedOf(fault Fault) placedFault {
	return placedFault{file: fault.File, field: fault.Field, line: fault.Line, kind: fault.Kind}
}

// sampleWith is a sample with one piece of it written otherwise; the piece must be there once.
func sampleWith(test *testing.T, sample, original, replacement string) string {
	test.Helper()
	if strings.Count(sample, original) != 1 {
		test.Fatalf("the sample holds %q %d times, want once", original, strings.Count(sample, original))
	}
	return strings.Replace(sample, original, replacement, 1)
}

// postNamed is the post of a slug in a snapshot, in the language it is translated into, the original where none.
func postNamed(test *testing.T, snapshot *Snapshot, translation, slug string) Post {
	test.Helper()
	post, isHeld := snapshot.Post(translation, slug)
	if !isHeld {
		test.Fatalf("the snapshot holds no post %q in %q", slug, translation)
	}
	return post
}

// kindsOf are the kinds of a tree's nodes, the root's first and then its children's, each in turn.
func kindsOf(node ast.Node) []ast.NodeKind {
	kinds := []ast.NodeKind{node.Kind()}
	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		kinds = append(kinds, kindsOf(child)...)
	}
	return kinds
}

// fieldPlacedOf is a fault as a test reads it where the fault stands at a field: its file, field and kind. The line of
// a fault at a field is held by TestAFaultAtAFieldNamesItsLine alone.
func fieldPlacedOf(fault Fault) placedFault {
	return placedFault{file: fault.File, field: fault.Field, line: 0, kind: fault.Kind}
}
