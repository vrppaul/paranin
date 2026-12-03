package compose

import (
	"slices"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
)

// compare is a comparison of the body, its table read from the node's as a table of the body is, and the post's page at
// its anchor: its caption's slug, or the word for a comparison where it has none, counted where an earlier heading,
// widget or block took it.
func (reader bodyReader) compare(node *content.CompareNode) document.Compare {
	compare := node.Compare
	variants, width := laidVariants(compare.Variants)
	return document.Compare{
		Alt: compare.Alt, Caption: compare.Caption, Variants: variants, Table: reader.table(node.Table()), Width: width,
		Live: reader.anchorFor(compare.Caption, compareAnchor),
	}
}

// laidVariants are the variants of a comparison with their drawings laid out, and the cells the comparison takes
// across. Variants whose participants are the same, by id and name in the same order, share one grid, so each
// participant stands at the same column in every variant and every variant is as wide as the comparison; any others are
// laid out each alone, the comparison as wide as the widest.
func laidVariants(variants []content.Variant) ([]document.Variant, int) {
	if sharesParticipants(variants) {
		return sharedVariants(variants)
	}
	laid, width := make([]document.Variant, 0, len(variants)), 0
	for _, variant := range variants {
		drawing := laidDrawing(variant.Drawing)
		laid = append(laid, document.Variant{Title: variant.Title, Drawing: drawing})
		width = max(width, drawing.Width)
	}
	return laid, width
}

// sharesParticipants is whether every variant has the participants of the first, by id and name, in its order.
func sharesParticipants(variants []content.Variant) bool {
	first := variants[0].Participants
	for _, variant := range variants[1:] {
		if !slices.EqualFunc(first, variant.Participants, isSameParticipant) {
			return false
		}
	}
	return true
}

// isSameParticipant is whether two participants have one id and one name, so one box on the grid.
func isSameParticipant(left, right content.Participant) bool {
	return left.ID == right.ID && left.Name == right.Name
}

// sharedVariants lays the variants out on one grid: one set of columns, each gap as wide as the widest label any
// variant sends across it.
func sharedVariants(variants []content.Variant) ([]document.Variant, int) {
	grid := participantsOf(variants[0].Drawing)
	messageLists := make([][]document.Message, 0, len(variants))
	for _, variant := range variants {
		messageLists = append(messageLists, messagesOf(variant.Drawing))
	}
	width := layOut(grid, messageLists...)
	laid := make([]document.Variant, 0, len(variants))
	for index, variant := range variants {
		participants := participantsOf(variant.Drawing)
		for place := range participants {
			participants[place].Column = grid[place].Column
		}
		laid = append(laid, document.Variant{
			Title: variant.Title, Drawing: document.Drawing{Participants: participants, Messages: messageLists[index], Width: width},
		})
	}
	return laid, width
}
