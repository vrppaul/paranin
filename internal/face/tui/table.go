package tui

import (
	"slices"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// How a table stands (DESIGN.md, Table and The TUI): its cells as many apart as the page's, and a folded row's values
// as far after the widest column name
const (
	tableColumnGap = look.Cell3
	foldedNameGap  = look.Cell2
)

// table lays out a table from a column by the rule every face shares (compose.TableColumns): as a table where its
// columns fit the room to the layout's edge, else folded, row by row.
func (layout layout) table(table document.Table, column int) []line {
	columns := compose.MeasureColumns(table)
	if room := layout.width - column; columns.Fits(room, tableColumnGap) {
		return layout.columnedTable(table, columns.Widths(room, tableColumnGap), column)
	}
	return layout.foldedTable(table, column)
}

// columnedTable lays out a table in columns of widths from a column: its naming row, a quiet rule across the table,
// then its rows a blank row apart.
func (layout layout) columnedTable(table document.Table, widths []int, column int) []line {
	tableWidth := (len(widths) - 1) * tableColumnGap
	for _, width := range widths {
		tableWidth += width
	}
	lines := slices.Concat(layout.cellRow(table.Header.Cells, widths, column, kindStrong), []line{quietRule(column, tableWidth)})
	for rowIndex, row := range table.Rows {
		if rowIndex > 0 {
			lines = append(lines, blankLines()...)
		}
		lines = append(lines, layout.cellRow(row.Cells, widths, column, kindText)...)
	}
	return lines
}

// cellRow lays out a row's cells side by side from a column, each wrapped by words inside its column's width, the row
// as tall as its tallest cell: the first cell strong, as it names the row, the rest of a kind.
func (layout layout) cellRow(cells []document.Cell, widths []int, column int, restKind kind) []line {
	wrapped := make([][]line, len(cells))
	height := 0
	for place, cell := range cells {
		wrapped[place] = packed(line{}, line{}, layout.words(cell.Spans, cellKind(place, restKind)), widths[place])
		height = max(height, len(wrapped[place]))
	}
	lines := make([]line, 0, height)
	for lineIndex := range height {
		lines = append(lines, sideBySide(wrapped, lineIndex, widths, column))
	}
	return lines
}

// cellKind is how a cell of a row reads (DESIGN.md, Table): the first strong, as it names the row, the rest of a kind.
func cellKind(place int, restKind kind) kind {
	if place == 0 {
		return kindStrong
	}
	return restKind
}

// sideBySide is one line of a row whose cells are wrapped in their columns, from a column: each cell's line of an
// index, blank where the cell has fewer lines, padded to its column's width and the gap after it.
func sideBySide(wrapped [][]line, lineIndex int, widths []int, column int) line {
	laid := line{gapRun(column)}
	for place, cellLines := range wrapped {
		cellLine := line{}
		if lineIndex < len(cellLines) {
			cellLine = cellLines[lineIndex]
		}
		laid = append(laid, cellLine...)
		if place < len(wrapped)-1 {
			laid = append(laid, gapRun(widths[place]+tableColumnGap-runsWidth(cellLine)))
		}
	}
	return laid
}

// foldedTable lays out a table folded from a column, its rows a blank row apart, each value beside its column's name,
// the names as wide as the widest. Where that leaves the values less room than a phrase's least, as a terminal too
// narrow for a long name does, each value stands under its name instead, as the page folds a table; a table that
// names no columns sets its values one under another.
func (layout layout) foldedTable(table document.Table, column int) []line {
	names := make([][]word, len(table.Header.Cells))
	nameWidth := 0
	for place, name := range table.Header.Cells {
		names[place] = layout.words(name.Spans, kindColumnName)
		// the first column's name stands over no value: its cell names the row
		if place > 0 {
			nameWidth = max(nameWidth, wordsWidth(names[place]))
		}
	}
	valueColumn := column
	if nameWidth > 0 {
		valueColumn += nameWidth + foldedNameGap
	}
	if layout.width-valueColumn < look.TablePhraseLeast {
		valueColumn = column
	}
	lines := []line{}
	for rowIndex, row := range table.Rows {
		if rowIndex > 0 {
			lines = append(lines, blankLines()...)
		}
		lines = append(lines, layout.foldedRow(row.Cells, names, column, valueColumn)...)
	}
	return lines
}

// foldedRow lays out a row of a folded table from a column: its first cell strong on a line of its own, then each
// other cell's value from the value column, its column's name before it, a cell left empty passed over.
func (layout layout) foldedRow(cells []document.Cell, names [][]word, column, valueColumn int) []line {
	lines := []line{}
	for place, cell := range cells {
		switch {
		case place == 0:
			lines = append(lines, layout.fill(layout.words(cell.Spans, kindStrong), column)...)
		case len(cell.Spans) > 0:
			name := []word{}
			if place < len(names) {
				name = names[place]
			}
			lines = append(lines, layout.namedValue(name, cell, column, valueColumn)...)
		}
	}
	return lines
}

// namedValue lays out a folded row's value from a value column with its column's name from a column: beside it where
// the value column stands past the names, else on a line over it.
func (layout layout) namedValue(name []word, value document.Cell, column, valueColumn int) []line {
	valueWords := layout.words(value.Spans, kindText)
	if valueColumn == column {
		return slices.Concat(layout.fill(name, column), layout.fill(valueWords, column))
	}
	lead := slices.Concat(line{gapRun(column)}, wordRuns(name), line{gapRun(valueColumn - column - wordsWidth(name))})
	return layout.continued(lead, valueWords, valueColumn)
}
