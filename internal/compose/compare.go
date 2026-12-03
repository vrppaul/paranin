package compose

import (
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
)

// compare is a comparison of the body, its table read from the node's as a table of the body is, and the post's page at
// its anchor: its caption's slug, or the word for a comparison where it has none, counted where an earlier heading,
// widget or block took it.
func (reader bodyReader) compare(node *content.CompareNode) document.Compare {
	compare := node.Compare
	variants := make([]document.Variant, 0, len(compare.Variants))
	for _, variant := range compare.Variants {
		variants = append(variants, document.Variant{Title: variant.Title, Drawing: drawingOf(variant.Drawing)})
	}
	return document.Compare{
		Alt: compare.Alt, Caption: compare.Caption, Variants: variants, Table: reader.table(node.Table()),
		Live: reader.anchorFor(compare.Caption, compareAnchor),
	}
}
