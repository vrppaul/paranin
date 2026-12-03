package text

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yuin/goldmark/ast"
	extensionast "github.com/yuin/goldmark/extension/ast"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
	"github.com/vrppaul/paranin/internal/routes"
	"github.com/vrppaul/paranin/internal/words"
)

// format is one format this package writes, the function that writes it in a language's manual words, and how a
// reader finds a phrase in it; and the phrases it shows by their form, not as text: the alt text of a card and of a
// comparison, which stands in for what it draws.
type format struct {
	format routes.Format
	write  func(document.Document, routes.Site, words.Words) string
	holds  func(text, phrase string) bool
	byForm []string
}

func formats() []format {
	return []format{
		{format: routes.FormatMarkdown, write: Markdown, holds: strings.Contains, byForm: nil},
		{
			format: routes.FormatManual, write: Manual, holds: manualHolds,
			byForm: []string{
				"A card asking for four dollars for a year of margins, from a payee never paid before.",
				"One reading against two, the second answering what the first left in the margin.",
			},
		},
	}
}

// framedPage is a document with the site's words in its language.
type framedPage struct {
	document  document.Document
	siteWords words.Words
}

// ownWords returns the fixture's words in the site's own language.
func ownWords(test *testing.T) words.Words {
	test.Helper()
	return compose.SiteOf(compose.Prepare(fixtures.LoadedContent(test)), compose.Audience{At: fixturesite.Day(), Drafts: false}).Own.Frame.Words
}

// manualHolds reports whether the manual holds the phrase, though its lines may break inside it and a section's title
// is in capitals.
func manualHolds(text, phrase string) bool {
	words, wanted := strings.Join(strings.Fields(text), " "), strings.Join(strings.Fields(phrase), " ")
	return strings.Contains(words, wanted) || strings.Contains(words, strings.ToUpper(wanted))
}

// textPages returns the text pages of a snapshot as its author reads it on the tests' day: the résumé and its
// projects, the contact page, the posts with the draft and older versions, and the blog's list in each grouping, in
// every language.
func textPages(snapshot *content.Snapshot) []framedPage {
	site := compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: true})
	pages := framedPages(append(compose.DocumentsOf(site.Pages), site.Contact.Document), site.Own.Frame.Words)
	for _, blog := range site.Blogs() {
		pages = append(pages, framedPages(slices.Concat(compose.DocumentsOf(blog.Posts), compose.DocumentsOf(blog.Versions), compose.DocumentsOf(blog.Lists)), blog.Frame.Words)...)
	}
	return pages
}

// framedPages pairs each document with the words of its language.
func framedPages(documents []document.Document, siteWords words.Words) []framedPage {
	pages := make([]framedPage, 0, len(documents))
	for _, composed := range documents {
		pages = append(pages, framedPage{document: composed, siteWords: siteWords})
	}
	return pages
}

// A project's page with another to lead to leads to it, in each format, at the address that format serves its page at,
// and to the list of all projects.
func TestAProjectsEndLeadsToTheOtherProjectsInEachFormat(test *testing.T) {
	snapshot := fixtures.WithTwoProjectPages(test)
	site := compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: false})
	project := fixtures.DocumentOf(test, compose.DocumentsOf(site.Pages), document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: ""})
	leadsTo := []document.Page{{Kind: document.PageProject, Slug: "tame-tool", Tab: ""}, {Kind: document.PageResume, Slug: "", Tab: "projects"}}
	for _, written := range formats() {
		test.Run(routes.Path(project.Head.Page, written.format), func(test *testing.T) {
			text := written.write(project, fixtures.Site(snapshot), site.Own.Frame.Words)
			for _, page := range leadsTo {
				if address := fixtures.Site(snapshot).Address(page, written.format); !strings.Contains(text, address) {
					test.Errorf("the project's page = %q, want it to lead to %q", text, address)
				}
			}
		})
	}
}

// A tab filtered by a technology keeps the roles that worked with it alone, in each format.
func TestAFilteredTabKeepsTheRolesThatWorkedWithTheTechnology(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	views := compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: false}).Pages[0].Views
	experience := document.Page{Kind: document.PageResume, Slug: "", Tab: "experience"}
	const (
		withDocker    = "Northwind"
		withoutDocker = "Southwind"
	)
	for _, written := range formats() {
		test.Run(routes.Path(experience, written.format), func(test *testing.T) {
			filtered := fixtures.DocumentOf(test, views, experience.FilteredBy("docker"))
			text := written.write(filtered, fixtures.Site(snapshot), ownWords(test))
			if !strings.Contains(text, withDocker) || strings.Contains(text, withoutDocker) {
				test.Errorf("the tab filtered by Docker = %q, want %q and not %q", text, withDocker, withoutDocker)
			}
		})
	}
}

// A list filtered by a tag leads to the posts it keeps, in each format, at the address that format serves them at.
func TestAFilteredListLeadsToItsPosts(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	filtered := compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: false}).Own.Filtered
	page := document.PageOf(document.PageBlog).FilteredBy("reading")
	kept := document.PostPage("reading-slowly")
	for _, written := range formats() {
		test.Run(routes.Path(document.PageOf(document.PageBlog), written.format), func(test *testing.T) {
			text := written.write(fixtures.DocumentOf(test, compose.DocumentsOf(filtered), page), fixtures.Site(snapshot), ownWords(test))
			if address := fixtures.Site(snapshot).Address(kept, written.format); !strings.Contains(text, address) {
				test.Errorf("the list filtered by reading = %q, want it to lead to %q", text, address)
			}
		})
	}
}

// The index, llms.txt, leads to every page it lists, at the address of its markdown.
func TestTheIndexLeadsToEveryListedPage(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	index := compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: false}).Index
	text := Markdown(index, fixtures.Site(snapshot), ownWords(test))
	listings := listingsOf(index.Blocks)
	if len(listings) == 0 {
		test.Fatalf("the index lists no page, want at least one")
	}
	for _, listing := range listings {
		if address := fixtures.Site(snapshot).Address(listing.Target, routes.FormatMarkdown); !strings.Contains(text, address) {
			test.Errorf("the index's markdown = %q, want it to lead to %q", text, address)
		}
	}
}

// The index, llms.txt, names the CV at its whole address, as an agent fetches it.
func TestTheIndexNamesTheCV(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	index := compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: false}).Index
	if text, want := Markdown(index, fixtures.Site(snapshot), ownWords(test)), "https://example.test/cv.pdf"; !strings.Contains(text, want) {
		test.Errorf("the index's markdown = %q, want it to name %q", text, want)
	}
}

// listingsOf returns the listings of the contents among the blocks, sections' too.
func listingsOf(blocks []document.Block) []document.Listing {
	listings := []document.Listing{}
	for _, block := range blocks {
		switch typed := block.(type) {
		case document.Contents:
			listings = append(listings, typed.Listings...)
		case document.Section:
			listings = append(listings, listingsOf(typed.Blocks)...)
		}
	}
	return listings
}

// Every phrase of a document reaches its text in each format: the facts a reader reads are the facts the
// document holds, found as each format writes them.
func TestEveryPhraseReachesEveryFormat(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	filtered := compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: false}).Own.Filtered
	pages, site := slices.Concat(textPages(snapshot), framedPages(compose.DocumentsOf(filtered), ownWords(test))), fixtures.Site(snapshot)
	for _, written := range formats() {
		for _, page := range pages {
			text := written.write(page.document, site, page.siteWords)
			for _, phrase := range document.Phrases(page.document) {
				if !written.holds(text, phrase) && !slices.Contains(written.byForm, phrase) {
					test.Errorf("the %s of %+v holds no %q", routes.Path(page.document.Head.Page, written.format), page.document.Head.Page, phrase)
				}
			}
		}
	}
}

// A text format writes the status by its words alone: a fact whose value opens with the status's mark reads, in each
// format, as the same fact with no mark.
func TestATextFormatWritesTheStatusByItsWords(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	site, siteWords := fixtures.Site(snapshot), ownWords(test)
	statusWords := document.Text{Text: "not looking"}
	for _, written := range formats() {
		for _, mark := range []document.StatusMark{{Open: true}, {Open: false}} {
			marked := statusPage(document.Fact{Label: "status", Value: []document.Span{mark, statusWords}})
			unmarked := statusPage(document.Fact{Label: "status", Value: []document.Span{statusWords}})
			if got, want := written.write(marked, site, siteWords), written.write(unmarked, site, siteWords); got != want {
				test.Errorf("the %v of a status marked %+v =\n%s\nwant it as with no mark:\n%s", written.format, mark, got, want)
			}
		}
	}
}

// statusPage is a résumé whose one section holds a fact.
func statusPage(fact document.Fact) document.Document {
	about := document.Section{
		Title: []document.Span{document.Text{Text: "About"}}, Name: "",
		Blocks: []document.Block{document.Facts{Kind: document.FactsDetails, List: []document.Fact{fact}}},
	}
	return document.Document{Head: fixtures.HeadOf(document.PageOf(document.PageResume), nil), Blocks: []document.Block{about}}
}

// Every phrase of the index reaches llms.txt, the markdown it is served as: an agent reads every page the index
// lists, by its title and its line.
func TestEveryPhraseOfTheIndexReachesItsMarkdown(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	index := compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: false}).Index
	text := Markdown(index, fixtures.Site(snapshot), ownWords(test))
	for _, phrase := range document.Phrases(index) {
		if !strings.Contains(text, phrase) {
			test.Errorf("the index's markdown %q holds no %q", text, phrase)
		}
	}
}

// A bar in a cell of a table under a header stays in its cell in markdown, escaped, since GFM would end the cell at
// it.
func TestABarInATablesCellStaysInItsCell(test *testing.T) {
	table := document.Table{
		Header: document.Row{Cells: []document.Cell{cellOf("Pipe"), cellOf("Reads")}},
		Rows:   []document.Row{{Cells: []document.Cell{cellOf("a | b"), cellOf("both")}}},
	}
	tree := parsedMarkdown(markdownOf(test, table))
	if got, want := tree.words(), "Pipe\nReads\na | b\nboth\n"; !strings.HasSuffix(got, want) {
		test.Errorf("the table reads as %q, want it to end with the cells %q", got, want)
	}
}

// A code block holding a fence of its own stays one block: it is fenced by a longer one, and its code reads as written.
func TestCodeHoldingAFenceStaysOneBlock(test *testing.T) {
	const code = "```go\nfmt.Println()\n```"
	block := document.CodeBlock{Language: "", Runs: []document.CodeRun{{Kind: document.CodePlain, Text: code}}}
	tree := parsedMarkdown(markdownOf(test, block))
	fenced, isFenced := tree.root.LastChild().(*ast.FencedCodeBlock)
	if !isFenced {
		test.Fatalf("the code block reads as a %v, want a fenced block", tree.root.LastChild().Kind())
	}
	if got := string(fenced.Lines().Value(tree.source)); got != code+"\n" {
		test.Errorf("the code block reads as %q, want %q", got, code+"\n")
	}
}

// A post written back with its diagram as markdown wrote it, so far as markdown keeps a post
const writtenBackPost = `---
id: 9
title: Written back
description: A diagram as markdown writes it.
status: published
published: 2026-11-10T09:00+01:00
---
`

// Where the post written back stands among the fixture's
const (
	writtenBackFile = "posts/written-back/post.en.md"
	writtenBackSlug = "written-back"
)

// A diagram is written as mermaid that the post's format reads back as the same diagram, which GitHub and any reader
// of markdown that can draw: its caption, alt text, participants with their ids, names and ours, and its messages,
// new among them.
func TestADiagramIsWrittenAsMermaidThatReadsBackAsTheSameDiagram(test *testing.T) {
	diagram := document.Diagram{
		Alt: "The agent asks the wrapper, which asks Mira.", Caption: "Asking",
		// markdown writes no layout, so the diagram written lays out none
		Drawing: document.Drawing{
			Participants: []document.Participant{
				{ID: "Wrapper", Name: "Our wrapper", Ours: true, Column: 0, Box: 0},
				{ID: "Agent", Name: "Agent", Ours: false, Column: 0, Box: 0},
				{ID: "Мира Ли", Name: "Мира Ли", Ours: false, Column: 0, Box: 0},
			},
			Messages: []document.Message{
				{From: "Agent", To: "Wrapper", Label: "run a tool", New: false, LabelColumn: 0},
				{From: "Wrapper", To: "Wrapper", Label: "", New: true, LabelColumn: 0},
				{From: "Wrapper", To: "Мира Ли", Label: "may it? Yes: it may", New: true, LabelColumn: 0},
			},
			Width: 0,
		},
		Live: document.Anchor{Page: document.PostPage(writtenBackSlug), Name: "asking"},
	}
	tree := parsedMarkdown(markdownOf(test, diagram))
	fenced, isFenced := tree.root.LastChild().(*ast.FencedCodeBlock)
	if !isFenced {
		test.Fatalf("the diagram reads as a %v, want a fenced block", tree.root.LastChild().Kind())
	}
	block := "```" + string(fenced.Language(tree.source)) + "\n" + string(fenced.Lines().Value(tree.source)) + "```\n"
	folder := fixtures.Copy(test, fixtures.ContentFolder(test))
	fixtures.WriteIn(test, folder, writtenBackFile, writtenBackPost+block)
	site := compose.SiteOf(compose.Prepare(fixtures.LoadedFrom(test, folder)), compose.Audience{At: fixturesite.Day(), Drafts: false})
	composed := fixtures.DocumentOf(test, compose.DocumentsOf(site.Own.Posts), diagram.Live.Page)
	read, isDiagram := composed.Blocks[0].(document.Diagram)
	if !isDiagram {
		test.Fatalf("the block written, %q, reads back as %#v, want a diagram", block, composed.Blocks)
	}
	if got := withoutLayout(read); !reflect.DeepEqual(got, diagram) {
		test.Errorf("the block written, %q, reads back as\n%+v\nwant\n%+v", block, got, diagram)
	}
}

// A card is written as the YAML of a card block that the post's format reads back as the same card, whatever marks its
// words hold.
func TestACardIsWrittenAsYAMLThatReadsBackAsTheSameCard(test *testing.T) {
	page := document.PostPage(writtenBackSlug)
	card := document.Card{
		Domain: "shop.example", Signature: document.SignatureFailed, Item: "Shoes: a pair", Amount: "0.50 USD", Payee: "Shop Ltd",
		Note: "new, never paid before", Tick: "Remember this payee", Ticked: true, Foot: nil, Alt: "A card asking for a payment.",
		Caption: "Asking", Live: document.Anchor{Page: page, Name: "asking"},
	}
	withActions, withOutcome := card, card
	withActions.Foot = document.CardActions{Actions: []document.CardAction{document.ActionDecline, document.ActionConfirm}}
	withOutcome.Foot = document.CardOutcome{Kind: document.OutcomeConfirmed, At: "12:04"}
	cases := []struct {
		name string
		card document.Card
	}{{name: "no foot", card: card}, {name: "its actions", card: withActions}, {name: "its outcome", card: withOutcome}}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := testCase.card
			tree := parsedMarkdown(markdownOf(test, written))
			fenced, isFenced := tree.root.LastChild().(*ast.FencedCodeBlock)
			if !isFenced {
				test.Fatalf("the card reads as a %v, want a fenced block", tree.root.LastChild().Kind())
			}
			block := "```" + string(fenced.Language(tree.source)) + "\n" + string(fenced.Lines().Value(tree.source)) + "```\n"
			folder := fixtures.Copy(test, fixtures.ContentFolder(test))
			fixtures.WriteIn(test, folder, writtenBackFile, writtenBackPost+block)
			site := compose.SiteOf(compose.Prepare(fixtures.LoadedFrom(test, folder)), compose.Audience{At: fixturesite.Day(), Drafts: false})
			composed := fixtures.DocumentOf(test, compose.DocumentsOf(site.Own.Posts), page)
			if !reflect.DeepEqual(composed.Blocks, []document.Block{written}) {
				test.Errorf("the block written, %q, reads back as\n%+v\nwant\n%+v", block, composed.Blocks, written)
			}
		})
	}
}

// A comparison is written as a mermaid block for each variant, its title its caption, and the table after them.
func TestAComparisonIsWrittenAsADiagramForEachVariantAndItsTable(test *testing.T) {
	drawing := document.Drawing{Participants: []document.Participant{{ID: "A", Name: "A", Ours: false, Column: 0, Box: 0}}, Messages: nil, Width: 0}
	table := document.Table{Header: document.Row{Cells: []document.Cell{cellOf(""), cellOf("One"), cellOf("Two")}}, Rows: []document.Row{{Cells: []document.Cell{cellOf("Cost"), cellOf("High"), cellOf("Low")}}}}
	compare := document.Compare{
		Alt: "Two ways.", Caption: "", Variants: []document.Variant{{Title: "One", Drawing: drawing}, {Title: "Two", Drawing: drawing}},
		Table: table, Width: 0, Live: document.Anchor{Page: document.PostPage(writtenBackSlug), Name: "compare"},
	}
	kinds := []ast.NodeKind{}
	for child := parsedMarkdown(markdownOf(test, compare)).root.FirstChild(); child != nil; child = child.NextSibling() {
		kinds = append(kinds, child.Kind())
	}
	if got := kinds[len(kinds)-3:]; !slices.Equal(got, []ast.NodeKind{ast.KindFencedCodeBlock, ast.KindFencedCodeBlock, extensionast.KindTable}) {
		test.Errorf("the comparison written ends in the blocks %v, want a mermaid block for each variant, then the table", got)
	}
}

// A quote with a fold is written whole, the blocks after the fold with the rest.
func TestAFoldedQuoteIsWrittenWhole(test *testing.T) {
	quote := document.Quote{
		Blocks: []document.Block{document.Paragraph{Spans: []document.Span{document.Text{Text: "Shown."}}}},
		Folded: []document.Block{document.Paragraph{Spans: []document.Span{document.Text{Text: "Folded."}}}},
	}
	if got, want := parsedMarkdown(markdownOf(test, quote)).words(), "Shown.\nFolded.\n"; !strings.HasSuffix(got, want) {
		test.Errorf("the quote reads as %q, want it to end with %q", got, want)
	}
}

// withoutLayout is a diagram with its cells taken away: the layout is compose's, which its own tests hold, and
// markdown carries the rest.
func withoutLayout(diagram document.Diagram) document.Diagram {
	participants := slices.Clone(diagram.Participants)
	for index := range participants {
		participants[index].Column, participants[index].Box = 0, 0
	}
	messages := slices.Clone(diagram.Messages)
	for index := range messages {
		messages[index].LabelColumn = 0
	}
	diagram.Participants, diagram.Messages, diagram.Width = participants, messages, 0
	return diagram
}

// A list in order is numbered from its start, one to an item.
func TestAListInOrderIsNumberedFromItsStart(test *testing.T) {
	const start = 3
	item := document.Item{Blocks: []document.Block{document.Paragraph{Spans: []document.Span{document.Text{Text: "x"}}}}}
	list := document.List{Ordered: true, Start: start, Tight: true, Items: []document.Item{item, item}}
	tree := parsedMarkdown(markdownOf(test, list))
	parsed, isList := tree.root.LastChild().(*ast.List)
	if !isList || !parsed.IsOrdered() || parsed.Start != start || parsed.ChildCount() != len(list.Items) {
		test.Errorf("the list in order reads as %v, want an ordered list of %d items from %d", tree.root.LastChild().Kind(), len(list.Items), start)
	}
}

// A list is as tight or as loose in markdown as the document holds it, whatever its items hold.
func TestAListKeepsItsTightnessInMarkdown(test *testing.T) {
	item := document.Item{Blocks: []document.Block{document.Paragraph{Spans: []document.Span{document.Text{Text: "x"}}}}}
	cases := []struct {
		name  string
		tight bool
	}{
		{name: "a tight list", tight: true},
		{name: "a loose list of one paragraph an item", tight: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			list := document.List{Ordered: false, Start: 0, Tight: testCase.tight, Items: []document.Item{item, item}}
			parsed, isList := parsedMarkdown(markdownOf(test, list)).root.LastChild().(*ast.List)
			if !isList || parsed.IsTight != testCase.tight {
				test.Errorf("the list reads as tight = %v, want %v", isList && parsed.IsTight, testCase.tight)
			}
		})
	}
}

// cellOf is a table cell of a text.
func cellOf(text string) document.Cell {
	return document.Cell{Spans: []document.Span{document.Text{Text: text}}}
}
