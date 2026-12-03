package tui

import (
	"slices"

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
	// variantsStoodIn draws no diagram, as a diagram wider than its room stands in
	variantsStoodIn
)

// variantShapeOf is how a comparison's variants stand in a room: side by side where the room holds them, one under
// another where it holds the widest, else stood in.
func variantShapeOf(compare document.Compare, room int) variantShape {
	switch {
	case besideWidth(compare) <= room:
		return variantsBeside
	case compare.Width <= room:
		return variantsUnder
	}
	return variantsStoodIn
}

// variantWidth is how many cells each variant takes side by side: its drawing's, or its title's where that is wider,
// so a title stands on one line.
func variantWidth(compare document.Compare) int {
	width := compare.Width
	for _, variant := range compare.Variants {
		width = max(width, textWidth(variant.Title))
	}
	return width
}

// besideWidth is how many cells a comparison's variants take across side by side, a gap between each two.
func besideWidth(compare document.Compare) int {
	return len(compare.Variants)*variantWidth(compare) + (len(compare.Variants)-1)*compareGap
}

// comparedWidth is how many cells a comparison's drawings take across where they are drawn in a room, none where they
// stand in.
func comparedWidth(compare document.Compare, room int) int {
	switch variantShapeOf(compare, room) {
	case variantsBeside:
		return besideWidth(compare)
	case variantsUnder:
		return compare.Width
	case variantsStoodIn:
	}
	return 0
}

// compare lays out a comparison from a column (DESIGN.md, The TUI): its variants' diagrams each under its title, a
// quiet rule under them, then its table and its caption; or, where its diagrams fit no room, what stands in for them
// in their place.
func (writing *article) compare(compare document.Compare, column int) []line {
	layout := writing.layout
	drawn := layout.comparedVariants(compare, variantShapeOf(compare, writing.drawingRoom), column)
	return slices.Concat(drawn, layout.articleTable(compare.Table, column), layout.fill(textWords(compare.Caption, kindMuted), column))
}

// comparedVariants lays out a comparison's variants from a column as a shape says, a quiet rule across them under
// them; where they stand in, their alt text and the address of the post's page at the comparison.
func (layout layout) comparedVariants(compare document.Compare, shape variantShape, column int) []line {
	switch shape {
	case variantsBeside:
		width := variantWidth(compare)
		beside := []line{}
		for place, variant := range compare.Variants {
			beside = besideLines(beside, place*(width+compareGap), layout.variantLines(variant, width, 0))
		}
		return slices.Concat(shiftedLines(beside, column), []line{quietRule(column, besideWidth(compare))})
	case variantsUnder:
		under := []line{}
		for _, variant := range compare.Variants {
			under = stacked(under, layout.variantLines(variant, compare.Width, column))
		}
		return append(under, quietRule(column, compare.Width))
	case variantsStoodIn:
	}
	return layout.standIn(compare.Live, compare.Alt, column)
}

// variantLines are a variant's title, bold and wrapped to a width, and its drawing under it, from a column.
func (layout layout) variantLines(variant document.Variant, width, column int) []line {
	titled := layout
	titled.width = column + width
	return slices.Concat(titled.fill(textWords(variant.Title, kindStrong), column), layout.drawingLines(variant.Drawing, column))
}
