package html

import (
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

// A table stands on a phone where its columns fit the room a post's block has there, two cells apart: two columns of
// phrases do, three do not. The rule itself is every face's, compose's.
func TestATableStandsOnAPhoneByTheWidthItsTextNeeds(test *testing.T) {
	longPhrase := "the agent has to pay on its own for a resource it found along the way"
	cases := []struct {
		name  string
		table document.Table
		fits  bool
	}{
		{
			name:  "two columns of phrases wrap in their least width and stand as a table",
			table: document.Table{Header: rowOf("Problem", "Solution"), Rows: []document.Row{rowOf(longPhrase, longPhrase)}},
			fits:  true,
		},
		{
			name:  "three columns of phrases are too many to stand",
			table: document.Table{Header: rowOf("What", "Where", "What it does"), Rows: []document.Row{rowOf(longPhrase, longPhrase, longPhrase)}},
			fits:  false,
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if layout := tableLayoutOf(testCase.table); layout.FitsPhone != testCase.fits {
				test.Errorf("tableLayoutOf(%q).FitsPhone = %t, want %t", testCase.name, layout.FitsPhone, testCase.fits)
			}
		})
	}
}

func TestATableThatNamesNoColumnNeitherNamesNorFits(test *testing.T) {
	layout := tableLayoutOf(document.Table{Header: document.Row{Cells: nil}, Rows: []document.Row{rowOf("a", "b")}})
	if layout.NamesColumns || layout.FitsPhone {
		test.Errorf("tableLayoutOf(a table with no naming row) = %+v, want it to name no columns and fit no phone", layout)
	}
}
