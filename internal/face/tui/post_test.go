package tui

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/vrppaul/paranin/internal/document"
)

// handCard is a card a test builds by hand: asked of a domain whose signature holds, for an item and its amount, its
// payee and the note under it, a checkbox and both buttons.
func handCard() document.Card {
	return document.Card{
		Domain: "notes.example.test", Signature: document.SignatureOK, Registry: document.RegistryListed, Item: "A year of margins", Amount: "4.00 USD",
		Payee: "Margins Ltd", Note: "new, never paid before", Tick: "Remember this payee", Ticked: false,
		Foot: document.CardActions{Actions: []document.CardAction{document.ActionConfirm, document.ActionDecline}},
		Alt:  "A card asking for four dollars", Caption: "What the reader is asked before paying.",
		Live: document.Anchor{Page: document.PostPage("reading-slowly"), Name: "card"},
	}
}

// A card's words reach the screen, and a card a human answered shows the time of the answer.
func TestACardsWordsReachTheScreen(test *testing.T) {
	confirmed := handCard()
	confirmed.Foot = document.CardOutcome{Kind: document.OutcomeConfirmed, At: "14:03"}
	cases := []struct {
		name  string
		card  document.Card
		holds []string
	}{
		{
			name: "at rest", card: handCard(),
			holds: []string{
				"notes.example.test", fixtureFrame(test).Words.CardRegistryListed, "A year of margins", "4.00 USD", "Margins Ltd", "new, never paid before",
				"Remember this payee", "What the reader is asked",
			},
		},
		{name: "answered", card: confirmed, holds: []string{"14:03"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			read := readRows(aboveTheFooter(screenOf(test, handPost(test, commonWidth, tallHeight, testCase.card))))
			for _, want := range testCase.holds {
				if !strings.Contains(read, want) {
					test.Errorf("the post =\n%s\nwant %q on it", read, want)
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
		Fold:   "fold",
	}
	atRest := handPost(test, commonWidth, tallHeight, quote)
	// the fold's line stands on the row under the words shown, from the same column
	above := cellOf(test, screenOf(test, atRest), shown)
	foldLine := screenCell{row: above.row + 1, column: above.column}
	cases := []struct {
		name  string
		shown Model
		holds string
		lacks []string
	}{
		{name: "at rest", shown: atRest, holds: shown, lacks: []string{folded}},
		{name: "Enter opens it", shown: pressed(test, atRest, "enter"), holds: folded, lacks: nil},
		{name: "a click on its line opens it", shown: updated(test, atRest, clickOn(foldLine, tea.MouseLeft)), holds: folded, lacks: nil},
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

// What a quote shows again after its fold, its attribution, stands on the screen shut and open, and open it stands on
// a row after the part that stood folded.
func TestAQuotesTailStandsAfterItsFoldShutAndOpen(test *testing.T) {
	const (
		shown  = "What a reader sees first."
		folded = "What waits behind the fold."
		tail   = "Who said it."
	)
	quote := document.Quote{
		Blocks: []document.Block{document.Paragraph{Spans: textOf(shown)}},
		Folded: []document.Block{document.Paragraph{Spans: textOf(folded)}},
		Tail:   []document.Block{document.Paragraph{Spans: textOf(tail)}},
		Fold:   "fold",
	}
	atRest := handPost(test, commonWidth, tallHeight, quote)
	opened := pressed(test, atRest, "enter")
	if read := readRows(aboveTheFooter(screenOf(test, atRest))); !strings.Contains(read, tail) {
		test.Errorf("the shut quote's post =\n%s\nwant %q on it", read, tail)
	}
	screen := screenOf(test, opened)
	if read := readRows(aboveTheFooter(screen)); !strings.Contains(read, tail) || !strings.Contains(read, folded) {
		test.Fatalf("the open quote's post =\n%s\nwant %q and %q on it", read, folded, tail)
	}
	if foldedRow, tailRow := cellOf(test, screen, folded).row, cellOf(test, screen, tail).row; tailRow <= foldedRow {
		test.Errorf("the tail stands on row %d, the folded part on row %d: want the tail after it", tailRow, foldedRow)
	}
}

// Enter on a post whose fold is out of sight changes nothing: it opens no fold the reader cannot see.
func TestEnterOpensNoFoldOutOfSight(test *testing.T) {
	quote := document.Quote{
		Blocks: []document.Block{document.Paragraph{Spans: textOf("Shown.")}},
		Folded: []document.Block{document.Paragraph{Spans: textOf("Folded.")}},
		Fold:   "fold",
	}
	// words enough above the quote to push its fold off the page's first screen
	words := slices.Repeat([]document.Block{document.Paragraph{Spans: textOf("Words.")}}, commonHeight)
	post := handPost(test, commonWidth, commonHeight, append(words, quote)...)
	if before, after := screenOf(test, post), screenOf(test, pressed(test, post, "enter")); before != after {
		test.Errorf("the post before Enter =\n%s\nafter =\n%s\nwant it unchanged", before, after)
	}
}

// handComparison is a comparison a test builds by hand: two variants of one drawing a width given across, and the table
// that compares them, whose header names them.
func handComparison(width int) document.Compare {
	drawing := handDiagram(width).Drawing
	return document.Compare{
		Alt: "One reading against two", Caption: "One reading, or two.",
		Variants: []document.Variant{{Title: "First variant", Drawing: drawing}, {Title: "Second variant", Drawing: drawing}},
		Table:    document.Table{Header: rowOfCells("", "First variant", "Second variant"), Rows: []document.Row{rowOfCells("Notes kept", "Few", "Most")}},
		Live:     document.Anchor{Page: document.PostPage("reading-slowly"), Name: "compare"},
	}
}

// rowOfCells is a table's row of cells that hold words.
func rowOfCells(texts ...string) document.Row {
	row := document.Row{Cells: nil}
	for _, text := range texts {
		row.Cells = append(row.Cells, document.Cell{Spans: textOf(text)})
	}
	return row
}

// A comparison's titles and its table's cells reach the screen, and its variants' diagrams are drawn where the room a
// diagram may take holds one; where it holds not even one, the comparison stands in as a diagram does, its table still
// there.
func TestAComparisonHoldsItsTitlesItsTableAndItsDiagrams(test *testing.T) {
	cases := []struct {
		name  string
		width int
		holds []string
		lacks []string
	}{
		{name: "diagrams that fit", width: textMeasure, holds: []string{"First variant", "Second variant", "Notes kept", "Reader"}, lacks: nil},
		{name: "diagrams wider than the room", width: textMeasure + 1, holds: []string{"Notes kept", "One reading against two"}, lacks: []string{"Reader"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			read := readRows(aboveTheFooter(screenOf(test, handPost(test, commonWidth, tallHeight, handComparison(testCase.width)))))
			unwanted := slices.ContainsFunc(testCase.lacks, func(lacking string) bool { return strings.Contains(read, lacking) })
			if unwanted || slices.ContainsFunc(testCase.holds, func(wanted string) bool { return !strings.Contains(read, wanted) }) {
				test.Errorf("the post =\n%s\nwant all of %q on it and none of %q", read, testCase.holds, testCase.lacks)
			}
		})
	}
}

// How many words a test's table's cell holds, enough to make it a phrase that wraps in its column
const cellPhraseWords = 8

// cellPhrase is a cell's words a test hands in, each a word no other cell holds, so the test finds each whole wherever
// its cell wraps.
func cellPhrase(cell string) string {
	words := make([]string, 0, cellPhraseWords)
	for wordIndex := range cellPhraseWords {
		words = append(words, cell+"w"+strconv.Itoa(wordIndex))
	}
	return strings.Join(words, space)
}

// phraseRow is a table's row of phrases, one to each cell's name.
func phraseRow(cells ...string) document.Row {
	phrases := make([]string, 0, len(cells))
	for _, cell := range cells {
		phrases = append(phrases, cellPhrase(cell))
	}
	return rowOfCells(phrases...)
}

// A post's table whose columns fit the text's column names each column once, over its rows; one whose columns do not
// fit folds, naming each value's column beside it in every row, and the first column's name nowhere, as its cell names
// the row; one that names no columns folds with no names. Every word of every cell reaches the screen.
func TestAPostsTableNamesItsColumnsOverItsRowsOrBesideEachValue(test *testing.T) {
	cases := []struct {
		name       string
		table      document.Table
		nameCounts map[string]int
	}{
		{
			name:       "two columns of phrases fit",
			table:      document.Table{Header: rowOfCells("Firstname", "Secondname"), Rows: []document.Row{phraseRow("r1c1", "r1c2"), phraseRow("r2c1", "r2c2")}},
			nameCounts: map[string]int{"Firstname": 1, "Secondname": 1},
		},
		{
			name: "four columns of phrases fold",
			table: document.Table{
				Header: rowOfCells("Firstname", "Secondname", "Thirdname", "Fourthname"),
				Rows:   []document.Row{phraseRow("r1c1", "r1c2", "r1c3", "r1c4"), phraseRow("r2c1", "r2c2", "r2c3", "r2c4")},
			},
			nameCounts: map[string]int{"Firstname": 0, "Secondname": 2, "Thirdname": 2, "Fourthname": 2},
		},
		{
			name:       "a table that names no columns folds",
			table:      document.Table{Header: document.Row{Cells: nil}, Rows: []document.Row{phraseRow("r1c1", "r1c2"), phraseRow("r2c1", "r2c2")}},
			nameCounts: map[string]int{},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			read := readRows(aboveTheFooter(screenOf(test, handPost(test, commonWidth, tallHeight, testCase.table))))
			for columnName, count := range testCase.nameCounts {
				if named := strings.Count(read, columnName); named != count {
					test.Errorf("the post =\n%s\nnames the column %q %d times, want %d", read, columnName, named, count)
				}
			}
			for _, row := range testCase.table.Rows {
				for _, cell := range row.Cells {
					for word := range strings.FieldsSeq(document.PlainText(cell.Spans)) {
						if !strings.Contains(read, word) {
							test.Errorf("the post =\n%s\nwant the cell's word %q on it", read, word)
						}
					}
				}
			}
		})
	}
}
