package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
)

// handCard is a card a test builds by hand: asked of a domain whose signature holds, for an item and its amount, its
// payee and the note under it, a checkbox and both buttons.
func handCard() document.Card {
	return document.Card{
		Domain: "notes.example.test", Signature: document.SignatureOK, Item: "A year of margins", Amount: "4.00 USD",
		Payee: "Margins Ltd", Note: "new, never paid before", Tick: "Remember this payee", Ticked: false,
		Foot: document.CardActions{Actions: []document.CardAction{document.ActionConfirm, document.ActionDecline}},
		Alt:  "A card asking for four dollars", Caption: "What the reader is asked before paying.",
		Live: document.Anchor{Page: document.PostPage("reading-slowly"), Name: "card"},
	}
}

// A card is drawn as lines of the text's column: what it says reaches the screen, a ticked one writes its mark, and one
// a human answered shows the answer and its time where the buttons were.
func TestACardIsDrawnAsLines(test *testing.T) {
	ticked := handCard()
	ticked.Ticked = true
	confirmed := handCard()
	confirmed.Foot = document.CardOutcome{Kind: document.OutcomeConfirmed, At: "14:03"}
	cases := []struct {
		name  string
		card  document.Card
		holds []string
		lacks []string
	}{
		{
			name: "at rest", card: handCard(), lacks: []string{"[x]"},
			holds: []string{"notes.example.test", "A year of margins", "4.00 USD", "Margins Ltd", "new, never paid before", "[ ] Remember this payee", "What the reader is asked"},
		},
		{name: "ticked", card: ticked, holds: []string{"[x] Remember this payee"}, lacks: []string{"[ ]"}},
		{name: "answered", card: confirmed, holds: []string{"14:03"}, lacks: nil},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			read := readRows(aboveTheFooter(screenOf(test, handPost(test, commonWidth, tallHeight, testCase.card))))
			for _, want := range testCase.holds {
				if !strings.Contains(read, want) {
					test.Errorf("the post =\n%s\nwant %q on it", read, want)
				}
			}
			for _, unwanted := range testCase.lacks {
				if strings.Contains(read, unwanted) {
					test.Errorf("the post =\n%s\nwant no %q on it", read, unwanted)
				}
			}
		})
	}
}

// A quote folded at its ellipsis shows what stands before the fold: Enter on the fold's line shows what stood folded,
// and Enter again folds it away.
func TestAQuotesFoldOpensAndShutsItsRest(test *testing.T) {
	const (
		shown  = "What a reader sees first."
		folded = "What waits behind the fold."
	)
	quote := document.Quote{
		Blocks: []document.Block{document.Paragraph{Spans: textOf(shown)}},
		Folded: []document.Block{document.Paragraph{Spans: textOf(folded)}},
	}
	atRest := handPost(test, commonWidth, tallHeight, quote)
	cases := []struct {
		name  string
		shown Model
		holds string
		lacks []string
	}{
		{name: "at rest", shown: atRest, holds: shown, lacks: []string{folded}},
		{name: "Enter opens it", shown: pressed(test, atRest, "enter"), holds: folded, lacks: nil},
		{name: "Enter again folds it away", shown: pressed(test, atRest, "enter", "enter"), holds: shown, lacks: []string{folded}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			read := readRows(aboveTheFooter(screenOf(test, testCase.shown)))
			if !strings.Contains(read, testCase.holds) || slices.ContainsFunc(testCase.lacks, func(unwanted string) bool { return strings.Contains(read, unwanted) }) {
				test.Errorf("the post =\n%s\nwant %q on it and none of %q", read, testCase.holds, testCase.lacks)
			}
		})
	}
}
