package text

import (
	"regexp"
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
	"github.com/vrppaul/paranin/internal/routes"
)

// secondPartOfReading is a post of the fixture series, out after its first part, which the fixture content leaves with
// one part out and one to come.
const secondPartOfReading = `---
id: 3
title: Reading twice
description: What a second reading finds.
status: published
published: 2026-11-18T09:00+01:00
---
A second reading finds what the first passed over.
`

// withSecondPart is the fixture content with a second part of its series out, so the first has a post beside it.
func withSecondPart(test *testing.T) *content.Snapshot {
	test.Helper()
	folder := fixtures.Copy(test, fixtures.ContentFolder(test))
	fixtures.WriteIn(test, folder, "posts/reading-twice/post.en.md", secondPartOfReading)
	fixtures.ReplaceIn(test, folder, "series/reading.yaml", "posts: [reading-slowly]", "posts: [reading-slowly, reading-twice]")
	return fixtures.LoadedFrom(test, folder)
}

// postDocuments are the documents of the posts and the older versions the snapshot's own blog serves.
func postDocuments(snapshot *content.Snapshot) []document.Document {
	own := compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: false}).Own
	return append(compose.DocumentsOf(own.Posts), compose.DocumentsOf(own.Versions)...)
}

// A part of a series leads, in each format, to the part beside it and to the places it is discussed.
func TestAPostInASeriesLeadsToItsNeighbourAndItsDiscussions(test *testing.T) {
	snapshot := withSecondPart(test)
	first := fixtures.DocumentOf(test, postDocuments(snapshot), document.PostPage("reading-slowly"))
	place := fixtures.KindOf[document.HeadPost](test, first.Head).Place
	if place.Neighbours.After == nil || len(place.Discussions) == 0 {
		test.Fatalf("the first part holds neighbours %+v and discussions %+v, want a part after it and a discussion", place.Neighbours, place.Discussions)
	}
	site := fixtures.Site(snapshot)
	for _, written := range formats() {
		test.Run(routes.Path(first.Head.Page, written.format), func(test *testing.T) {
			text := written.write(first, writingIn(test, site, ownWords(test)))
			leadsTo := []string{site.Address(place.Neighbours.After.Page, written.format), place.Discussions[0].Target.(document.Address).URL}
			for _, address := range leadsTo {
				if !strings.Contains(text, address) {
					test.Errorf("the first part = %q, want it to lead to %q", text, address)
				}
			}
		})
	}
}

// A post's notes and the addresses its links lead to outside the site stand under numbers no two of which are alike, so
// a number in a manual's text names one thing.
func TestNoNumberOfAManualNamesTwoThings(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	post := fixtures.DocumentOf(test, postDocuments(snapshot), document.PostPage("reading-slowly"))
	if len(document.NotesOf(post.Blocks)) == 0 {
		test.Fatalf("the fixture post cites no note, want one to number beside its links")
	}
	numbered := regexp.MustCompile(`(?m)^\s*\[(\d+)\] `)
	seen := map[string]bool{}
	for _, mark := range numbered.FindAllStringSubmatch(Manual(post, writingIn(test, fixtures.Site(snapshot), ownWords(test))), -1) {
		if seen[mark[1]] {
			test.Errorf("the manual numbers two things %s", mark[1])
		}
		seen[mark[1]] = true
	}
	if len(seen) <= len(document.NotesOf(post.Blocks)) {
		test.Errorf("the manual numbers %d things, want its addresses beside its %d notes", len(seen), len(document.NotesOf(post.Blocks)))
	}
}

// A post of several versions leads, in each format, to its older ones.
func TestAPostLeadsToItsOlderVersions(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	current := fixtures.DocumentOf(test, postDocuments(snapshot), document.PostPage("reading-slowly"))
	older := document.VersionsOf(fixtures.KindOf[document.HeadPost](test, current.Head).Version)[1].Page
	site := fixtures.Site(snapshot)
	for _, written := range formats() {
		test.Run(routes.Path(current.Head.Page, written.format), func(test *testing.T) {
			if text, want := written.write(current, writingIn(test, site, ownWords(test))), site.Address(older, written.format); !strings.Contains(text, want) {
				test.Errorf("the current version = %q, want it to lead to the older %q", text, want)
			}
		})
	}
}
