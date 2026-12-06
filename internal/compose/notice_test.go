package compose

import (
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// The site serves the privacy page in each language it has words for, its notice's body read into blocks, and the
// frame of each language leads to the page in that language.
func TestEachLanguageLeadsToItsOwnPrivacyPage(test *testing.T) {
	site := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay())
	served := map[document.Page]document.Document{}
	for _, composed := range site.ownPages() {
		served[composed.Head.Page] = composed
	}
	for _, blog := range site.Blogs() {
		frame := blog.Frame
		test.Run(frame.Words.Tag(), func(test *testing.T) {
			want := document.PageOf(document.PagePrivacy).InLanguage(frame.Words.Translation())
			if frame.Privacy.Target != want {
				test.Errorf("the frame's privacy link leads to %+v, want %+v", frame.Privacy.Target, want)
			}
			if page := served[want]; len(page.Blocks) == 0 {
				test.Errorf("the site serves %+v with no blocks, want it served with its body", want)
			}
		})
	}
}
