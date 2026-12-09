package compose

import (
	"slices"
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// The rooms and gaps the measuring tests hand in: a post's text column in a terminal, its cells three apart, and the
// room a post's block has on a phone, its cells two apart
const (
	terminalRoom = 66
	terminalGap  = look.Cell3
	phoneRoom    = 38
	phoneGap     = look.Cell2
)

// A phrase longer than a phrase column's least, of words shorter than it
const longPhrase = "the agent has to pay on its own for a resource it found along the way"

// tableRow is a table's row a test builds by hand, one cell to each text.
func tableRow(texts ...string) document.Row {
	row := document.Row{Cells: nil}
	for _, text := range texts {
		row.Cells = append(row.Cells, document.Cell{Spans: textSpans(text)})
	}
	return row
}

// A table stands as a table in a room where each column's least, its longest cell where that is no wider than a
// phrase's least, else the wider of its longest word and that least, with the gaps between them, fits the room; a
// column of phrases is the one a least holds to a few words a line.
func TestATableFitsARoomByTheWidthItsTextNeeds(test *testing.T) {
	cases := []struct {
		name          string
		table         document.Table
		room          int
		gap           int
		fits          bool
		phraseColumns []bool
	}{
		{
			name:          "two columns of phrases wrap in their least width and fit a phone",
			table:         document.Table{Header: tableRow("Problem", "Solution"), Rows: []document.Row{tableRow(longPhrase, longPhrase)}},
			room:          phoneRoom,
			gap:           phoneGap,
			fits:          true,
			phraseColumns: []bool{true, true},
		},
		{
			name:          "three columns of phrases are too many for a phone",
			table:         document.Table{Header: tableRow("What", "Where", "What it does"), Rows: []document.Row{tableRow(longPhrase, longPhrase, longPhrase)}},
			room:          phoneRoom,
			gap:           phoneGap,
			fits:          false,
			phraseColumns: []bool{true, true, true},
		},
		{
			name: "four columns of short values fit a phone, none of them a phrase's",
			table: document.Table{
				Header: tableRow("Way", "Fee", "Time", "Refund"),
				Rows:   []document.Row{tableRow("Card", "2.9%", "instant", "30 days"), tableRow("Transfer", "0.5%", "2 days", "none")},
			},
			room:          phoneRoom,
			gap:           phoneGap,
			fits:          true,
			phraseColumns: []bool{false, false, false, false},
		},
		{
			name:          "a phrase beside short values makes only its column a phrase's",
			table:         document.Table{Header: tableRow("Key", "Note"), Rows: []document.Row{tableRow("a", longPhrase)}},
			room:          phoneRoom,
			gap:           phoneGap,
			fits:          true,
			phraseColumns: []bool{false, true},
		},
		{
			name:          "a column whose longest word is wider than the room cannot fit",
			table:         document.Table{Header: tableRow("Key", "Note"), Rows: []document.Row{tableRow("a", strings.Repeat("x", phoneRoom))}},
			room:          phoneRoom,
			gap:           phoneGap,
			fits:          false,
			phraseColumns: []bool{false, true},
		},
		{
			name:          "three columns of phrases fit a terminal's text column",
			table:         document.Table{Header: tableRow("What", "Where", "What it does"), Rows: []document.Row{tableRow(longPhrase, longPhrase, longPhrase)}},
			room:          terminalRoom,
			gap:           terminalGap,
			fits:          true,
			phraseColumns: []bool{true, true, true},
		},
		{
			name: "four columns of phrases are too many for a terminal's text column",
			table: document.Table{
				Header: tableRow("", "How", "Fetch?", "What is missing"),
				Rows:   []document.Row{tableRow(longPhrase, longPhrase, longPhrase, longPhrase)},
			},
			room:          terminalRoom,
			gap:           terminalGap,
			fits:          false,
			phraseColumns: []bool{true, true, true, true},
		},
		{
			name:          "a table that names no columns fits no room",
			table:         document.Table{Header: document.Row{Cells: nil}, Rows: []document.Row{tableRow("a", "b")}},
			room:          terminalRoom,
			gap:           terminalGap,
			fits:          false,
			phraseColumns: []bool{false, false},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			columns := MeasureColumns(testCase.table)
			if _, fits := columns.Widths(testCase.room, testCase.gap); fits != testCase.fits {
				test.Errorf("MeasureColumns(%q).Widths(%d, %d) fits = %t, want %t", testCase.name, testCase.room, testCase.gap, fits, testCase.fits)
			}
			phraseColumns := []bool{}
			for columnIndex := range testCase.phraseColumns {
				phraseColumns = append(phraseColumns, columns.HoldsPhrases(columnIndex))
			}
			if !slices.Equal(phraseColumns, testCase.phraseColumns) {
				test.Errorf("MeasureColumns(%q).HoldsPhrases = %v, want %v", testCase.name, phraseColumns, testCase.phraseColumns)
			}
		})
	}
}

// A room a table fits is shared among its columns: a column takes its longest cell where the room holds every longest
// cell; else each takes at least its least and at most its longest cell, and the columns with the gaps between them
// fill the room. A room the columns do not fit gives them no widths.
func TestATablesColumnsShareTheRoomTheyFit(test *testing.T) {
	cases := []struct {
		name   string
		table  document.Table
		widths []int
	}{
		{
			name: "columns of short values wider together than the room have no widths",
			table: document.Table{
				Header: tableRow("Way", "Fee", "Time", "Refund", "Limit"),
				Rows:   []document.Row{tableRow("bank transfer", "zero point five", "two working days", "thirty days", "ten thousand")},
			},
			widths: nil,
		},
		{
			name:   "columns whose longest cells fit take those",
			table:  document.Table{Header: tableRow("Way", "Fee"), Rows: []document.Row{tableRow("Transfer", "0.5%")}},
			widths: []int{len("Transfer"), len("0.5%")},
		},
		{
			name:   "two columns of one phrase share the room alike, the cell left over to the first",
			table:  document.Table{Header: tableRow("Problem", "Solution"), Rows: []document.Row{tableRow(longPhrase, longPhrase)}},
			widths: []int{(terminalRoom - terminalGap + 1) / 2, (terminalRoom - terminalGap) / 2},
		},
		{
			name: "a column of short values keeps its longest cell beside a phrase, which takes the rest",
			table: document.Table{
				Header: tableRow("Way", "Note"),
				Rows:   []document.Row{tableRow("Transfer", longPhrase+" "+longPhrase)},
			},
			widths: []int{len("Transfer"), terminalRoom - terminalGap - len("Transfer")},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if widths, _ := MeasureColumns(testCase.table).Widths(terminalRoom, terminalGap); !slices.Equal(widths, testCase.widths) {
				test.Errorf("MeasureColumns(%q).Widths(%d, %d) = %v, want %v", testCase.name, terminalRoom, terminalGap, widths, testCase.widths)
			}
		})
	}
}
