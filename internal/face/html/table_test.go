package html

import (
	"slices"
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
)

// rowOf is a table row a test builds by hand, one cell to each argument.
func rowOf(cells ...string) document.Row {
	row := document.Row{Cells: nil}
	for _, cell := range cells {
		row.Cells = append(row.Cells, document.Cell{Spans: textOf(cell)})
	}
	return row
}

func TestATableStandsOnAPhoneByTheWidthItsTextNeeds(test *testing.T) {
	longPhrase := "the agent has to pay on its own for a resource it found along the way"
	cases := []struct {
		name          string
		table         document.Table
		fits          bool
		phraseColumns []bool
	}{
		{
			name:          "two columns of phrases wrap in their least width and stand as a table",
			table:         document.Table{Header: rowOf("Problem", "Solution"), Rows: []document.Row{rowOf(longPhrase, longPhrase)}},
			fits:          true,
			phraseColumns: []bool{true, true},
		},
		{
			name:          "three columns of phrases are too many to stand",
			table:         document.Table{Header: rowOf("What", "Where", "What it does"), Rows: []document.Row{rowOf(longPhrase, longPhrase, longPhrase)}},
			fits:          false,
			phraseColumns: []bool{true, true, true},
		},
		{
			name: "four columns of short values stand as a table, none of them a phrase's",
			table: document.Table{
				Header: rowOf("Way", "Fee", "Time", "Refund"),
				Rows:   []document.Row{rowOf("Card", "2.9%", "instant", "30 days"), rowOf("Transfer", "0.5%", "2 days", "none")},
			},
			fits:          true,
			phraseColumns: []bool{false, false, false, false},
		},
		{
			name: "three columns of eleven cells stand as a table",
			table: document.Table{
				Header: rowOf("Merchant", "Payment", "Reference"),
				Rows:   []document.Row{rowOf("example.com", "card-12345", "ref-1234567")},
			},
			fits:          true,
			phraseColumns: []bool{false, false, false},
		},
		{
			name:          "a phrase beside short values makes only its column a phrase's",
			table:         document.Table{Header: rowOf("Key", "Note"), Rows: []document.Row{rowOf("a", longPhrase)}},
			fits:          true,
			phraseColumns: []bool{false, true},
		},
		{
			name:          "a column whose longest word is wider than the room cannot stand",
			table:         document.Table{Header: rowOf("Key", "Note"), Rows: []document.Row{rowOf("a", strings.Repeat("x", 40))}},
			fits:          false,
			phraseColumns: []bool{false, true},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			layout := tableLayoutOf(testCase.table)
			if layout.FitsPhone != testCase.fits {
				test.Errorf("tableLayoutOf(%q).FitsPhone = %t, want %t", testCase.name, layout.FitsPhone, testCase.fits)
			}
			if !slices.Equal(layout.PhraseColumns, testCase.phraseColumns) {
				test.Errorf("tableLayoutOf(%q).PhraseColumns = %v, want %v", testCase.name, layout.PhraseColumns, testCase.phraseColumns)
			}
		})
	}
}

func TestATableThatNamesNoColumnHasNoLayoutToMeasure(test *testing.T) {
	layout := tableLayoutOf(document.Table{Header: document.Row{Cells: nil}, Rows: []document.Row{rowOf("a", "b")}})
	if layout.NamesColumns || layout.FitsPhone || len(layout.PhraseColumns) != 0 {
		test.Errorf("tableLayoutOf(a table with no naming row) = %+v, want the zero layout", layout)
	}
}
