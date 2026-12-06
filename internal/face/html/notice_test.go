package html

import (
	"slices"
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
	"github.com/vrppaul/paranin/internal/routes"
)

// Every phrase of a notice, in each language, reaches what its page gives a reader.
func TestEveryPhraseOfANoticeReachesItsPage(test *testing.T) {
	for _, written := range writtenNotices(test) {
		test.Run(written.name, func(test *testing.T) {
			read := postReadOf(parsedPage(test, written.markup))
			for _, phrase := range document.Phrases(written.notice) {
				if !strings.Contains(read, phrase) {
					test.Errorf("the page of %+v gives a reader no %q", written.notice.Head.Page, phrase)
				}
			}
		})
	}
}

// The form every page holds leads to the privacy notice in the page's language.
func TestTheFormLeadsToThePrivacyNoticeInThePagesLanguage(test *testing.T) {
	for _, written := range writtenNotices(test) {
		test.Run(written.name, func(test *testing.T) {
			form := soleElement(test, partsNamed(parsedPage(test, written.markup), writeFormPart), writeFormPart)
			want := routes.Path(document.NoticePage("privacy").InLanguage(written.notice.Head.Page.Translation), routes.FormatChosen)
			if !slices.Contains(addressesOf(form), want) {
				test.Errorf("the form leads to %q, want %q among them", addressesOf(form), want)
			}
		})
	}
}

// writtenNotice is a notice of the fixture's site as the HTML face writes it in its language's frame: the notice, and
// its page, named by its path.
type writtenNotice struct {
	name   string
	notice document.Document
	markup string
}

// writtenNotices are every notice of the fixture's site, in each language, as the HTML face writes them.
func writtenNotices(test *testing.T) []writtenNotice {
	snapshot := fixtures.LoadedContent(test)
	written := []writtenNotice{}
	for _, blog := range siteOnTheDay(snapshot).Blogs() {
		writer := NewPageWriter(fixtures.Site(snapshot), fixtures.LoadedBuild(test), fixtures.LoadedDrawn(test), blog.Frame, fixturesite.Day())
		for _, notice := range compose.DocumentsOf(blog.Notices) {
			written = append(written, writtenNotice{name: routes.Path(notice.Head.Page, routes.FormatChosen), notice: notice, markup: writer.Notice(notice)})
		}
	}
	return written
}
