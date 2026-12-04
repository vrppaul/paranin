package tui

import (
	"slices"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
)

// compareGap is the cells between two variants' diagrams standing side by side.
const compareGap = 4

// variantShape is how a comparison's variants stand (DESIGN.md, The TUI), by the room a diagram may take.
type variantShape int

const (
	// variantsBeside has the diagrams side by side, each under its title
	variantsBeside variantShape = iota
	// variantsUnder has each title and diagram under the one before, where the room holds one diagram but not two
	variantsUnder
	// variantsStoodIn draws no diagram, as a diagram wider than its room, wrapped, stands in
	variantsStoodIn
)

// laidComparison is a comparison's variants as they stand in a room: their shape, their drawings laid out for it, the
// cells each takes across, and the cells all of them take across together, none where they stand in.
type laidComparison struct {
	shape    variantShape
	variants []compose.LaidDrawing
	width    int
	across   int
}

// laidComparisonIn lays a comparison's variants out for a room: side by side, each in its share of the room less the
// gaps, where that holds them and their titles; else one under another in the whole room; else stood in.
func laidComparisonIn(compare document.Compare, room int) laidComparison {
	count := len(compare.Variants)
	besideRoom := (room - (count-1)*compareGap) / count
	beside, drawnWidth := compose.LayOutVariants(compare.Variants, besideRoom)
	width := variantWidth(compare, drawnWidth)
	if drawnWidth <= besideRoom && besideWidth(count, width) <= room {
		return laidComparison{shape: variantsBeside, variants: beside, width: width, across: besideWidth(count, width)}
	}
	under, drawnWidth := compose.LayOutVariants(compare.Variants, room)
	if drawnWidth <= room {
		return laidComparison{shape: variantsUnder, variants: under, width: drawnWidth, across: drawnWidth}
	}
	return laidComparison{shape: variantsStoodIn, variants: nil, width: 0, across: 0}
}

// variantWidth is how many cells each variant takes side by side: its drawing's, or its title's where that is wider,
// so a title stands on one line.
func variantWidth(compare document.Compare, drawnWidth int) int {
	width := drawnWidth
	for _, variant := range compare.Variants {
		width = max(width, textWidth(variant.Title))
	}
	return width
}

// besideWidth is how many cells a number of variants of a width take across side by side, a gap between each two.
func besideWidth(count, width int) int {
	return count*width + (count-1)*compareGap
}

// compare lays out a comparison from a column (DESIGN.md, The TUI): its variants' diagrams each under its title, a
// quiet rule under them, then its table and its caption; or, where its diagrams fit no room, what stands in for them
// in their place.
func (writing *article) compare(compare document.Compare, column int) laidBlock {
	layout := writing.layout
	laid := laidComparisonIn(compare, writing.drawingRoom)
	drawn := layout.comparedVariants(compare, laid, column)
	lines := slices.Concat(drawn, layout.articleTable(compare.Table, column), layout.fill(textWords(compare.Caption, kindMuted), column))
	return laidBlock{lines: lines, drawnWidth: laid.across}
}

// comparedVariants lays out a comparison's variants from a column as their shape says, a quiet rule across them under
// them; where they stand in, their alt text and the address of the post's page at the comparison.
func (layout layout) comparedVariants(compare document.Compare, laid laidComparison, column int) []line {
	switch laid.shape {
	case variantsBeside:
		beside := []line{}
		for place, variant := range compare.Variants {
			beside = besideLines(beside, place*(laid.width+compareGap), layout.variantLines(variant.Title, laid.variants[place], laid.width, 0))
		}
		return slices.Concat(shiftedLines(beside, column), []line{quietRule(column, laid.across)})
	case variantsUnder:
		under := []line{}
		for place, variant := range compare.Variants {
			under = stacked(under, layout.variantLines(variant.Title, laid.variants[place], laid.width, column))
		}
		return append(under, quietRule(column, laid.across))
	case variantsStoodIn:
	}
	return layout.standIn(compare.Live, compare.Alt, column)
}

// variantLines are a variant's title, bold and wrapped to a width, and its drawing under it, from a column.
func (layout layout) variantLines(title string, drawing compose.LaidDrawing, width, column int) []line {
	titled := layout
	titled.width = column + width
	return slices.Concat(titled.fill(textWords(title, kindStrong), column), markLines(compose.DiagramMarks(drawing), column))
}
