package compose

import (
	"slices"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// The site serves each notice in each language it has words for, among that language's pages, its body read into
// blocks.
func TestEachLanguageServesItsNotices(test *testing.T) {
	site := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay())
	for _, blog := range site.Blogs() {
		test.Run(blog.Frame.Words.Tag(), func(test *testing.T) {
			want := document.NoticePage("privacy").InLanguage(blog.Frame.Words.Translation())
			served := slices.IndexFunc(blog.Served(), func(page document.Document) bool { return page.Head.Page == want && len(page.Blocks) > 0 })
			if served < 0 {
				test.Errorf("the pages served in %q hold no %+v with its body", blog.Frame.Words.Tag(), want)
			}
		})
	}
}

// The form in each language leads to the privacy notice in that language, by its title.
func TestTheFormLeadsToThePrivacyNoticeInItsLanguage(test *testing.T) {
	site := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay())
	for _, blog := range site.Blogs() {
		test.Run(blog.Frame.Words.Tag(), func(test *testing.T) {
			want := document.NoticePage("privacy").InLanguage(blog.Frame.Words.Translation())
			if got := blog.Frame.Form.Privacy.Target; got != want {
				test.Errorf("the form's privacy line leads to %+v, want %+v", got, want)
			}
		})
	}
}
