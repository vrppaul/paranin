package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// The fixture's posts' files: a draft's folder, a published post's original and its translation, the line of the
// translation's status as written, which draftStatus makes a draft; and the name of the folder a test publishes into
const (
	draftFolder        = "posts/" + draftSlug
	publishedOriginal  = "posts/reading-slowly/post.en.md"
	publishedTranslate = "posts/reading-slowly/post.ru.md"
	publishedStatus    = "status: published"
	publishedName      = "published"
)

// The published content holds every file a reader reads and none of a draft: a draft post's folder is left out
// whole, and a translation that is a draft of a post that is not leaves its file out alone; what is published loads.
func TestPublishedContentHoldsNoDraft(test *testing.T) {
	cases := []struct {
		name        string
		start       func(test *testing.T, folder string)
		leftOut     []string
		keptPresent []string
	}{
		{name: "a draft post", start: fixtures.KeepFolder, leftOut: []string{draftFolder}, keptPresent: []string{publishedOriginal, publishedTranslate}},
		{name: "a draft translation", start: draftTheTranslation, leftOut: []string{draftFolder, publishedTranslate}, keptPresent: []string{publishedOriginal}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := fixtures.Copy(test, fixtures.ContentFolder(test))
			testCase.start(test, folder)
			published := filepath.Join(test.TempDir(), publishedName)
			if err := publishInto(folder, published); err != nil {
				test.Fatalf("publishInto = %v, want the content published", err)
			}
			for _, name := range testCase.leftOut {
				if _, err := os.Stat(filepath.Join(published, name)); !errors.Is(err, fs.ErrNotExist) {
					test.Errorf("the published content holds %s (%v), want it left out", name, err)
				}
			}
			for _, name := range testCase.keptPresent {
				if _, err := os.Stat(filepath.Join(published, name)); err != nil {
					test.Errorf("the published content lacks %s: %v", name, err)
				}
			}
			if _, err := content.Load(os.DirFS(published)); err != nil {
				test.Errorf("the published content does not load: %v", err)
			}
		})
	}
}

// draftTheTranslation makes the fixture post's translation a draft.
//
//wrapper:a case of the table names the change it starts with
func draftTheTranslation(test *testing.T, folder string) {
	fixtures.ReplaceIn(test, folder, publishedTranslate, publishedStatus, draftStatus)
}

// Content is published into a new folder alone, so nothing a folder held before mixes with it.
func TestPublishingRefusesAFolderThatStands(test *testing.T) {
	if err := publishInto(fixtures.ContentFolder(test), test.TempDir()); err == nil {
		test.Errorf("publishInto a folder that stands = nil, want a fault")
	}
}
