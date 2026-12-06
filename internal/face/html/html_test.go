package html

import (
	"slices"
	"testing"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
)

// seriesPost is a post a test builds by hand, of blocks: the second part of a series of four, the first out before it,
// the third out after it and the fourth to come.
func seriesPost(blocks ...document.Block) document.Document {
	head := fixtures.HeadOf(document.PostPage("second"), textOf("Second"))
	none := document.Page{Kind: document.PageNone, Slug: "", Tab: ""}
	series := &document.Series{Title: textOf("Stint"), Parts: []document.Part{
		{Number: 1, Title: textOf("First"), State: document.PartOut, Page: document.PostPage("first")},
		{Number: 2, Title: textOf("Second"), State: document.PartReading, Page: document.PostPage("second")},
		{Number: 3, Title: textOf("Third"), State: document.PartNext, Page: document.PostPage("third")},
		{Number: 4, Title: textOf("Fourth"), State: document.PartToCome, Page: none},
	}}
	post := fixtures.EmptyPost()
	post.Place = document.PostPlace{Series: series, Neighbours: document.Neighbours{Before: nil, After: nil}, Discussions: nil, Listed: true}
	head.Kind = post
	return document.Document{Head: head, Blocks: blocks}
}

// textOf is words a test builds by hand, with no marks.
func textOf(words string) []document.Span {
	return []document.Span{document.Text{Text: words}}
}

// emptySection is a section a test builds by hand: its title, named by its words, and no blocks.
func emptySection(title string) document.Block {
	return document.Section{Title: []document.Span{document.Text{Text: title}}, Name: document.SlugOf(title), Blocks: nil}
}

// fixturePost is the fixture's post as compose makes it, its document and its record.
func fixturePost(test *testing.T) compose.ComposedPost {
	posts := siteOnTheDay(fixtures.LoadedContent(test)).Own.Posts
	return composedPostOf(test, posts, document.Page{Kind: document.PagePost, Slug: "reading-slowly", Tab: ""})
}

// unlistedPost is the fixture's post as compose makes it, unlisted, with its record.
func unlistedPost(test *testing.T) compose.ComposedPost {
	post := fixturePost(test)
	post.Post.Place.Listed = false
	post.Document.Head.Kind = post.Post
	return post
}

// siteOnTheDay is the site of a snapshot as the public reads it on the tests' day.
//
//wrapper:names the one site every test of the page draws
func siteOnTheDay(snapshot *content.Snapshot) compose.Site {
	return compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: false})
}

// fixtureWriter writes the pages of the fixture's site, with the build's fixture and the fixture's words.
func fixtureWriter(test *testing.T) PageWriter {
	snapshot := fixtures.LoadedContent(test)
	return NewPageWriter(fixtures.Site(snapshot), fixtures.LoadedBuild(test), fixtures.LoadedDrawn(test), siteOnTheDay(snapshot).Own.Frame, fixturesite.Day())
}

// composedOf is a page of the fixture among those compose made, its document and its record.
func composedOf(test *testing.T, pages []compose.Composed, page document.Page) compose.Composed {
	for _, composed := range pages {
		if composed.Document.Head.Page == page {
			return composed
		}
	}
	test.Fatalf("compose made no page %+v", page)
	return compose.Composed{Document: document.Document{Head: fixtures.HeadOf(page, nil), Blocks: nil}, Tabs: nil, Record: nil}
}

// composedPostOf is a post of the fixture among those compose made, with its record and the kind its head holds.
func composedPostOf(test *testing.T, posts []compose.ComposedPost, page document.Page) compose.ComposedPost {
	test.Helper()
	index := slices.IndexFunc(posts, func(post compose.ComposedPost) bool { return post.Document.Head.Page == page })
	if index < 0 {
		test.Fatalf("compose made no post %+v", page)
	}
	return posts[index]
}

// blankPerson is a record of a person with no facts, for a page a test builds by hand: every page a person reads
// has a record, and a page standing for the résumé has a person's.
func blankPerson() compose.PersonRecord {
	return compose.PersonRecord{
		Name: "", AlternateNames: nil, Title: "", Description: "", City: "", Email: "",
		Employer: compose.Employer{Name: "", Site: ""}, Skills: nil, Languages: nil,
		Profiles: nil, Page: document.Page{Kind: document.PageResume, Slug: "", Tab: ""},
	}
}

// listOf is a list's page as a writer writes it, the kind its head holds read off the document, which compose makes
// with it.
//
//wrapper:hands the writer the kind a document's head holds, which a test that builds the document by hand never keeps
func listOf(test *testing.T, writer PageWriter, composed document.Document) string {
	test.Helper()
	return writer.List(composed, fixtures.KindOf[document.HeadList](test, composed.Head))
}

// postOf is a post's page as a writer writes it, the kind its head holds read off the document, which compose makes
// with it.
//
//wrapper:hands the writer the kind a document's head holds, which a test that builds the document by hand never keeps
func postOf(test *testing.T, writer PageWriter, composed document.Document, record compose.Record) string {
	test.Helper()
	return writer.Post(composed, fixtures.KindOf[document.HeadPost](test, composed.Head), record)
}
