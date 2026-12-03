package html

import (
	stdhtml "html"
	"net/url"
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// The attributes a feed reader may not be given: an id, which a page's script or link finds a part by, a style, which a
// feed reader has no rule of the site's for, and a part a script finds
const (
	forbiddenIDKey      = "id"
	forbiddenStyleKey   = "style"
	forbiddenPartPrefix = "data-"
)

// A feed reader shows a post's body away from the site, so every address the body leads to or loads is whole.
func TestAPostsBodyInAFeedLeadsByWholeAddresses(test *testing.T) {
	for _, written := range leadingAddressesOf(parsedPage(test, fixtureFeedBody(test))) {
		if address, err := url.Parse(written); err != nil || !address.IsAbs() {
			test.Errorf("the post's body in a feed leads to %q, which is no whole address", written)
		}
	}
}

// A feed reader shows a post's body with no stylesheet of the site's and runs no script, so the body holds none of the
// page's own parts, which would show there as stray words or do nothing: no id, no part the site's script finds, no
// style, no button, no script.
func TestAPostsBodyInAFeedCarriesNoPartOfThePage(test *testing.T) {
	body := parsedPage(test, fixtureFeedBody(test))
	if own := pageOwnAttributesOf(body); len(own) != 0 {
		test.Errorf("the post's body in a feed holds the attributes %q, want none of the page's own", own)
	}
	for _, tag := range []string{"button", "script", "style"} {
		if found := elementsNamed(body, tag); len(found) != 0 {
			test.Errorf("the post's body in a feed holds %d %q elements, want none", len(found), tag)
		}
	}
}

// A post's body in a feed holds every phrase of the post, and each note it cites once, as HTML writes text: what a feed
// reader shows is what the post says.
func TestAPostsBodyInAFeedHoldsEveryPhraseAndEachNoteOnce(test *testing.T) {
	post := fixturePost(test).Document
	body := fixtureFeedBody(test)
	written := document.Document{Head: fixtures.HeadOf(post.Head.Page, nil), Blocks: feedBlocksOf(post.Blocks)}
	for _, phrase := range document.Phrases(written) {
		if !strings.Contains(body, stdhtml.EscapeString(phrase)) {
			test.Errorf("the post's body in a feed %q holds no %q", body, phrase)
		}
	}
	for _, note := range document.NotesOf(post.Blocks) {
		if count := strings.Count(body, stdhtml.EscapeString(document.PlainText(note.Spans))); count != 1 {
			test.Errorf("the post's body in a feed holds a note %d times, want once", count)
		}
	}
}

// leadingAddressesOf are the addresses the elements of a tree lead to or load, in document order.
func leadingAddressesOf(root *xhtml.Node) []string {
	addresses := []string{}
	for _, element := range elementsWhere(root, func(*xhtml.Node) bool { return true }) {
		for _, attribute := range []string{hrefAttribute, sourceAttribute} {
			if hasAttribute(element, attribute) {
				addresses = append(addresses, attributeOf(element, attribute))
			}
		}
	}
	return addresses
}

// pageOwnAttributesOf are the attributes of a tree's elements that belong to a page and its script, never to a body: an
// id, a style and a part.
func pageOwnAttributesOf(root *xhtml.Node) []string {
	found := []string{}
	for _, element := range elementsWhere(root, func(*xhtml.Node) bool { return true }) {
		for _, attribute := range element.Attr {
			if attribute.Key == forbiddenIDKey || attribute.Key == forbiddenStyleKey || strings.HasPrefix(attribute.Key, forbiddenPartPrefix) {
				found = append(found, element.Data+" "+attribute.Key)
			}
		}
	}
	return found
}

// fixtureFeedBody is the fixture post's body as a feed holds it.
func fixtureFeedBody(test *testing.T) string {
	return NewFeedWriter(fixtures.Site(fixtures.LoadedContent(test))).Body(fixturePost(test).Document)
}

// feedBlocksOf are blocks as a feed shows them: a card, which a feed draws by its alt text and its caption, as words
// of those two, every other block as it is, a section's blocks so too.
func feedBlocksOf(blocks []document.Block) []document.Block {
	shown := make([]document.Block, 0, len(blocks))
	for _, block := range blocks {
		switch typed := block.(type) {
		case document.Card:
			shown = append(shown, document.Paragraph{Spans: textOf(typed.Alt)}, document.Paragraph{Spans: textOf(typed.Caption)})
		case document.Section:
			typed.Blocks = feedBlocksOf(typed.Blocks)
			shown = append(shown, typed)
		default:
			shown = append(shown, block)
		}
	}
	return shown
}
