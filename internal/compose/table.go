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

// Fits is whether the columns stand as a table in a room of cells, a gap of cells between each two: each column's
// least and the gaps sum to no more than the room. A table that names no columns fits none: it has no names for its
// values to stand under, and folds.
func (measured TableColumns) Fits(room, gap int) bool {
	if len(measured.columns) == 0 {
		return false
	}
	needed := (len(measured.columns) - 1) * gap
	for _, column := range measured.columns {
		needed += column.least()
	}
	return needed <= room
}

// HoldsPhrases is whether a column holds phrases, which a least width holds to lines of a few words; a column of
// short values, and any column of a table that names none, holds none.
func (measured TableColumns) HoldsPhrases(columnIndex int) bool {
	return columnIndex < len(measured.columns) && measured.columns[columnIndex].longestCell > look.TablePhraseLeast
}

// Widths share a room the columns fit among them, a gap of cells between each two, as a browser's automatic table
// layout shares it: each column its least, then the cells left over in proportion to how much wider its longest cell
// is than that least, so none is wider than its longest cell; the cells a rounding leaves go one each to the first
// columns that can take one.
func (measured TableColumns) Widths(room, gap int) []int {
	widths := make([]int, len(measured.columns))
	spare, growth := room-(len(measured.columns)-1)*gap, 0
	for columnIndex, column := range measured.columns {
		widths[columnIndex] = column.least()
		spare -= widths[columnIndex]
		growth += column.longestCell - widths[columnIndex]
	}
	if spare >= growth {
		for columnIndex, column := range measured.columns {
			widths[columnIndex] = column.longestCell
		}
		return widths
	}
	leftByRounding := spare
	for columnIndex, column := range measured.columns {
		share := (column.longestCell - widths[columnIndex]) * spare / growth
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
