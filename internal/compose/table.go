package compose

import (
	"slices"
	"strings"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// TableColumns are a table's columns as its text measures them: every face's one rule for when a table stands as a
// table in a room and when it folds, and how the columns share the room (DESIGN.md, Table). The type is monospace on
// every face, so the text alone says it. A table that names no columns has none.
type TableColumns struct {
	columns []columnMeasure
}

// columnMeasure is the widest cell of a column and the widest word in it, in cells.
type columnMeasure struct {
	longestCell int
	longestWord int
}

// MeasureColumns measures each column of a table that names its columns, its naming row's cell too.
func MeasureColumns(table document.Table) TableColumns {
	measures := make([]columnMeasure, len(table.Header.Cells))
	if len(measures) == 0 {
		return TableColumns{columns: measures}
	}
	for _, row := range slices.Concat([]document.Row{table.Header}, table.Rows) {
		for columnIndex, cell := range row.Cells {
			text := document.PlainText(cell.Spans)
			measures[columnIndex].longestCell = max(measures[columnIndex].longestCell, look.CellsOf(text))
			measures[columnIndex].longestWord = max(measures[columnIndex].longestWord, longestWordCells(text))
		}
	}
	return TableColumns{columns: measures}
}

// HoldsPhrases is whether a column holds phrases, which a least width holds to lines of a few words; a column of
// short values, and any column of a table that names none, holds none.
func (measured TableColumns) HoldsPhrases(columnIndex int) bool {
	return columnIndex < len(measured.columns) && measured.columns[columnIndex].longestCell > look.TablePhraseLeast
}

// Widths are the columns' widths in a room of cells, a gap of cells between each two, and whether they stand as a
// table there: they do where each column's least and the gaps sum to no more than the room, and a table that names
// no columns stands in none, as it has no names for its values to stand under and folds. Where they stand, the room
// is shared as a browser's automatic table layout shares it: each column its least, then the cells left over in
// proportion to how much wider its longest cell is than that least, so none is wider than its longest cell; the cells
// a rounding leaves go one each to the first columns that can take one. Where they do not, there are no widths.
func (measured TableColumns) Widths(room, gap int) ([]int, bool) {
	if len(measured.columns) == 0 {
		return nil, false
	}
	widths := make([]int, len(measured.columns))
	spare, growth := room-(len(measured.columns)-1)*gap, 0
	for columnIndex, column := range measured.columns {
		widths[columnIndex] = column.least()
		spare -= widths[columnIndex]
		growth += column.longestCell - widths[columnIndex]
	}
	if spare < 0 {
		return nil, false
	}
	return measured.widened(widths, spare, growth), true
}

// widened are the columns' least widths with the cells spare beyond them shared out, where growth is how many cells
// wider than their leasts their longest cells are together: each column its longest cell where the spare cells reach
// it, else a share in proportion to its own growth.
func (measured TableColumns) widened(leasts []int, spare, growth int) []int {
	widths := slices.Clone(leasts)
	if spare >= growth {
		for columnIndex, column := range measured.columns {
			widths[columnIndex] = column.longestCell
		}
		return widths
	}
	leftByRounding := spare
	for columnIndex, column := range measured.columns {
		share := (column.longestCell - leasts[columnIndex]) * spare / growth
		widths[columnIndex] += share
		leftByRounding -= share
	}
	for columnIndex, column := range measured.columns {
		if leftByRounding > 0 && widths[columnIndex] < column.longestCell {
			widths[columnIndex]++
			leftByRounding--
		}
	}
	return widths
}

// least is the fewest cells the column may be given: its widest cell where that is no wider than a phrase's least,
// else the wider of its widest word and that least, so a phrase wraps into lines of a few words, not one a row.
func (measure columnMeasure) least() int {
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
