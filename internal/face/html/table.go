package html

import (
	"slices"
	"strings"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// tableLayout is what a table's text says of how it stands on a phone (DESIGN.md, Table), worked out once where the
// table is drawn: the type is monospace, so the text alone says it.
type tableLayout struct {
	// NamesColumns is whether the table has a row that names its columns; a table that names none has no more of a layout
	NamesColumns bool
	// FitsPhone is whether the cells its columns need, with the gaps between them, are no more than the phone's room
	FitsPhone bool
	// PhraseColumns is, for each column, whether it holds phrases, which a phone gives a least width so they wrap into
	// lines of a few words; a column of short values has none
	PhraseColumns []bool
}

// holdsPhrases is whether a column holds phrases; none does where the table names no columns.
func (layout tableLayout) holdsPhrases(columnIndex int) bool {
	return columnIndex < len(layout.PhraseColumns) && layout.PhraseColumns[columnIndex]
}

// columnMeasure is the widest cell of a column and the widest word in it, in cells.
type columnMeasure struct {
	longestCell int
	longestWord int
}

// tableLayoutOf reads a table's layout off its text.
func tableLayoutOf(table document.Table) tableLayout {
	if len(table.Header.Cells) == 0 {
		return tableLayout{NamesColumns: false, FitsPhone: false, PhraseColumns: nil}
	}
	measures := measureColumns(table)
	phraseColumns := make([]bool, len(measures))
	columnsNeed := (len(measures) - 1) * look.Cell2
	for columnIndex, measure := range measures {
		phraseColumns[columnIndex] = measure.longestCell > look.TablePhraseLeast
		columnsNeed += measure.need()
	}
	return tableLayout{NamesColumns: true, FitsPhone: columnsNeed <= look.PhoneBlockRoomInSmallCells, PhraseColumns: phraseColumns}
}

// measureColumns measures each column of a table that names its columns, its naming row's cell too.
func measureColumns(table document.Table) []columnMeasure {
	measures := make([]columnMeasure, len(table.Header.Cells))
	for _, row := range slices.Concat([]document.Row{table.Header}, table.Rows) {
		for columnIndex, cell := range row.Cells {
			text := document.PlainText(cell.Spans)
			measures[columnIndex].longestCell = max(measures[columnIndex].longestCell, look.CellsOf(text))
			measures[columnIndex].longestWord = max(measures[columnIndex].longestWord, longestWordCells(text))
		}
	}
	return measures
}

// need is how many cells the column needs on a phone: its widest cell where that is no wider than a phrase's least,
// else the wider of its widest word and that least.
func (measure columnMeasure) need() int {
	return min(measure.longestCell, max(measure.longestWord, look.TablePhraseLeast))
}

// longestWordCells is the cells of the widest word of a text.
func longestWordCells(text string) int {
	widest := 0
	for word := range strings.FieldsSeq(text) {
		widest = max(widest, look.CellsOf(word))
	}
	return widest
}
