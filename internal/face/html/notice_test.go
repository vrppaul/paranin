package html

import (
	"slices"
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
	"github.com/vrppaul/paranin/internal/routes"
)

// Every phrase of the privacy page, in each language, reaches what its page gives a reader; and the form every page
// holds leads to the privacy page in the page's language.
func TestThePrivacyPageIsReadWholeAndTheFormLeadsToThePageInItsLanguage(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	site := siteOnTheDay(snapshot)
	for _, blog := range site.Blogs() {
		privacy := site.Privacy[blog.Frame.Words.Translation()].Document
		test.Run(blog.Frame.Words.Tag(), func(test *testing.T) {
			writer := NewPageWriter(fixtures.Site(snapshot), fixtures.LoadedBuild(test), fixtures.LoadedDrawn(test), blog.Frame, fixturesite.Day())
			root := parsedPage(test, writer.Notice(privacy))
			read := postReadOf(root)
			for _, phrase := range document.Phrases(privacy) {
				if !strings.Contains(read, phrase) {
					test.Errorf("the page of %+v gives a reader no %q", privacy.Head.Page, phrase)
				}
			}
			form := soleElement(test, partsNamed(root, writeFormPart), writeFormPart)
			if want := routes.Path(privacy.Head.Page, routes.FormatChosen); !slices.Contains(addressesOf(form), want) {
				test.Errorf("the form leads to %q, want %q among them", addressesOf(form), want)
			}
		})
	}
}
