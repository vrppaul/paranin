package main

import (
	"slices"
	"testing"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
	"github.com/vrppaul/paranin/internal/release"
)

// A post published after the tests' day, which comes out on the clock with no build: its file in the content's folder,
// and its text
const (
	laterPostFile = "posts/coming-soon/post.en.md"
	laterPostText = "---\nid: 3\ntitle: Coming soon\ndescription: A post to come.\nstatus: published\npublished: 2026-12-01T09:00+00:00\n---\nIts text.\n"
)

// The pages of the fixture content a preview shows, by the path each is served at: the résumé, the project with a page,
// and the blog's lists and its post, in English and in Russian
func fixtureCardPaths() []string {
	return []string{
		"/", "/blog", "/blog/reading-slowly", "/blog/series", "/p/tidy-tool", "/ru/blog", "/ru/blog/reading-slowly", "/ru/blog/series",
	}
}

// writeLaterPost writes a post dated after the tests' day beside the fixture's.
//
//wrapper:a case of the table names the change it writes
func writeLaterPost(test *testing.T, folder string) {
	fixtures.WriteIn(test, folder, laterPostFile, laterPostText)
}

// What a test writes into the drawn folder by hand: a card's picture, and a CV
const (
	resumePicture = "the résumé's card"
	printedCV     = "%PDF-1.7 the CV"
)

// What is drawn over the content, by the Typst found on the path, is what a release of it takes: a card for every page
// a preview shows from the moment they are drawn on, a post dated later among them, which comes out with no build, and
// the CV; a draft, which no preview shows, has no card.
func TestWhatIsDrawnIsWhatAReleaseTakes(test *testing.T) {
	cases := []struct {
		name   string
		change func(test *testing.T, folder string)
		want   int
	}{
		{name: "the fixture, with a draft", change: fixtures.KeepFolder, want: len(fixtureCardPaths())},
		{name: "a post dated later", change: writeLaterPost, want: len(fixtureCardPaths()) + 1},
	}
	program := fixtures.TypstProgram(test)
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folders := release.Folders{Content: fixtures.Copy(test, fixtures.ContentFolder(test)), Build: fixtures.BuildFolder(test), Drawn: test.TempDir()}
			testCase.change(test, folders.Content)
			drawing := typstDrawing{program: program, content: folders.Content, drawn: folders.Drawn}
			drawn, err := drawing.draw(test.Context(), fixturesite.Day())
			if err != nil {
				test.Fatalf("draw = %v, want the cards drawn", err)
			}
			if _, _, err := release.Load(folders, fixturesite.Day()); drawn != testCase.want || err != nil {
				test.Errorf("drew %d cards, and a release of them loads with %v; want %d, and no fault", drawn, err, testCase.want)
			}
		})
	}
}

// A drawing refused leaves the drawn folder as it was: of content the site's own check refuses, its résumé's tab
// titled as the blog takes the blog's address, and of a card that cannot be drawn, its mark in letters the block
// letters do not draw.
func TestARefusedDrawingLeavesTheDrawnFolderUnchanged(test *testing.T) {
	cases := []struct {
		name        string
		original    string
		replacement string
	}{
		{name: "content the site's check refuses", original: "experience: Experience", replacement: "experience: Blog"},
		{name: "a card that cannot be drawn", original: "blog: blog", replacement: "blog: блог"},
	}
	program := fixtures.TypstProgram(test)
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			contentFolder, drawnFolder := fixtures.Copy(test, fixtures.ContentFolder(test)), test.TempDir()
			fixtures.ReplaceIn(test, contentFolder, wordsFile, testCase.original, testCase.replacement)
			drawn := assets.Drawing{Cards: []assets.DrawnCard{{Path: "/", Picture: []byte(resumePicture)}}, PrintedCV: []byte(printedCV)}
			if err := assets.WriteDrawn(drawnFolder, drawn); err != nil {
				test.Fatalf("WriteDrawn(%q) = %v, want no error", drawnFolder, err)
			}
			before := fixtures.FilesIn(test, drawnFolder)
			drawing := typstDrawing{program: program, content: contentFolder, drawn: drawnFolder}
			if _, err := drawing.draw(test.Context(), fixturesite.Day()); err == nil || !slices.Equal(fixtures.FilesIn(test, drawnFolder), before) {
				test.Errorf("draw = %v, the folder holding %q; want a fault, the folder holding %q", err, fixtures.FilesIn(test, drawnFolder), before)
			}
		})
	}
}

// The site's words in its own language, in the content's folder
const wordsFile = "i18n/en.yaml"
