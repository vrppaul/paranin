package compose

import (
	"reflect"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
)

// A card's block is a card of the document: its fields as the load read them, its foot of the kind it writes, its
// choices as the document names them, and the post's page at its anchor, its caption's slug or the word for a card
// where it has none, counted where an earlier heading, widget or block took it.
func TestACardsBlockIsACardNamedForALink(test *testing.T) {
	page := document.PostPage(samplePostSlug)
	const required = "domain: shop.example\nsignature: failed\npayee: Shop Ltd\nalt: A card.\n"
	cases := []struct {
		name string
		body string
		want document.Card
	}{
		{
			name: "a card at rest with its buttons, its checkbox ticked and its caption",
			body: "```card\n" + required + "item: Shoes\namount: 0.50 USD\nnote: new\ntick: Remember\nticked: true\nactions: [decline, confirm]\ncaption: The ask\n```",
			want: document.Card{
				Domain: "shop.example", Signature: document.SignatureFailed, Item: "Shoes", Amount: "0.50 USD", Payee: "Shop Ltd", Note: "new",
				Tick: "Remember", Ticked: true, Foot: document.CardActions{Actions: []document.CardAction{document.ActionDecline, document.ActionConfirm}},
				Alt: "A card.", Caption: "The ask", Live: document.Anchor{Page: page, Name: "the-ask"},
			},
		},
		{
			name: "a card with an outcome and no caption",
			body: "```card\n" + required + "outcome: {kind: declined, at: 12:04}\n```",
			want: document.Card{
				Domain: "shop.example", Signature: document.SignatureFailed, Item: "", Amount: "", Payee: "Shop Ltd", Note: "", Tick: "", Ticked: false,
				Foot: document.CardOutcome{Kind: document.OutcomeDeclined, At: "12:04"}, Alt: "A card.", Caption: "", Live: document.Anchor{Page: page, Name: "card"},
			},
		},
		{
			name: "a card with nothing at its foot",
			body: "```card\ndomain: shop.example\nsignature: none\npayee: Shop Ltd\nalt: A card.\n```",
			want: document.Card{
				Domain: "shop.example", Signature: document.SignatureNone, Item: "", Amount: "", Payee: "Shop Ltd", Note: "", Tick: "", Ticked: false,
				Foot: nil, Alt: "A card.", Caption: "", Live: document.Anchor{Page: page, Name: "card"},
			},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot := withSamplePost(test, samplePostFields+"status: published\n---\n"+testCase.body+"\n")
			got := postNamed(test, SiteOf(Prepare(snapshot), publicOnTheDay()).Own.Posts, samplePostSlug).Blocks
			if want := []document.Block{testCase.want}; !reflect.DeepEqual(got, want) {
				test.Errorf("the body %q composes to\n%#v\nwant\n%#v", testCase.body, got, want)
			}
		})
	}
}

// A quote folds at its fold: the blocks before it are the quote's, the blocks after it stay folded, and a quote with
// no fold folds nothing.
func TestAQuoteIsSplitAtItsFold(test *testing.T) {
	cases := []struct {
		name string
		body string
		want document.Quote
	}{
		{
			name: "a quote with a fold",
			body: "> Shown.\n>\n> …\n>\n> Folded.\n>\n> More.",
			want: document.Quote{
				Blocks: []document.Block{document.Paragraph{Spans: textSpans("Shown.")}},
				Folded: []document.Block{document.Paragraph{Spans: textSpans("Folded.")}, document.Paragraph{Spans: textSpans("More.")}},
			},
		},
		{
			name: "a quote with no fold",
			body: "> Shown.",
			want: document.Quote{Blocks: []document.Block{document.Paragraph{Spans: textSpans("Shown.")}}, Folded: nil},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot := withSamplePost(test, samplePostFields+"status: published\n---\n"+testCase.body+"\n")
			got := postNamed(test, SiteOf(Prepare(snapshot), publicOnTheDay()).Own.Posts, samplePostSlug).Blocks
			if want := []document.Block{testCase.want}; !reflect.DeepEqual(got, want) {
				test.Errorf("the body %q composes to\n%#v\nwant\n%#v", testCase.body, got, want)
			}
		})
	}
}
