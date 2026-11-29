package compose

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
)

// Every document the site composes holds the kind of head its page's kind has, a tab and a view of one their own, so a
// face that reads an address by its page and a document by its head never disagree.
func TestEveryDocumentHoldsTheKindOfHeadItsPageHas(test *testing.T) {
	site := SiteOf(Prepare(fixtures.LoadedContent(test)), Audience{At: fixturesite.Day(), Drafts: true})
	for _, composed := range slices.Concat(site.ownPages(), site.Served()) {
		if got, want := reflect.TypeOf(composed.Head.Kind), reflect.TypeOf(fixtures.EmptyKindOf(composed.Head.Page)); got != want {
			test.Errorf("the head of %+v holds %v, want %v", composed.Head.Page, got, want)
		}
	}
}
