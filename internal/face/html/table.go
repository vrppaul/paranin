package html

import (
	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// tableLayout is how a table stands on a phone (DESIGN.md, Table), worked out once where the table is drawn by the
// rule every face shares (compose.TableColumns).
type tableLayout struct {
	// NamesColumns is whether the table has a row that names its columns; a table that names none has no more of a layout
	NamesColumns bool
	// FitsPhone is whether its columns stand as a table in the phone's room, the small style's cells two apart
	FitsPhone bool
	// Columns are its columns as its text measures them, which say which of them hold phrases a phone gives a least width
	Columns compose.TableColumns
}

// tableLayoutOf reads a table's layout off its text.
func tableLayoutOf(table document.Table) tableLayout {
	columns := compose.MeasureColumns(table)
	// the browser shares the phone's room among the columns itself, so the page keeps whether they fit alone
	_, fitsPhone := columns.Widths(look.PhoneBlockRoomInSmallCells, look.Cell2)
	return tableLayout{NamesColumns: len(table.Header.Cells) > 0, FitsPhone: fitsPhone, Columns: columns}
}
