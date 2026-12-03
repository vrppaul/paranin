package html

import "github.com/vrppaul/paranin/internal/document"

// criterionOf is the cell that names a row of a comparison's table, its first; a row with no cells names nothing.
func criterionOf(row document.Row) document.Cell {
	if len(row.Cells) == 0 {
		return document.Cell{Spans: nil}
	}
	return row.Cells[0]
}

// valuesOf are the cells of a comparison's row after its name, one for each variant in the order the variants stand.
func valuesOf(row document.Row) []document.Cell {
	if len(row.Cells) == 0 {
		return nil
	}
	return row.Cells[1:]
}
