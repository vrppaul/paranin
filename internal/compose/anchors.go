package compose

import (
	"cmp"
	"strconv"

	"github.com/vrppaul/paranin/internal/document"
)

// What joins an anchor asked for again to its count, as a slug joins its words, and the count it takes the second time
const (
	countJoint  = "-"
	secondCount = 2
)

// The name of a heading whose title holds no letter or digit, which document.SlugOf makes none of
const unnamedHeading = "heading"

// The anchors a diagram and a chart with no caption ask for, each asking for its caption's slug where it has one
const (
	diagramAnchor = "diagram"
	chartAnchor   = "chart"
)

// The anchors a card and a comparison with no caption ask for, and the name a quote's fold asks for
const (
	cardAnchor    = "card"
	compareAnchor = "compare"
	foldAnchor    = "fold"
)

// anchors are the anchors given so far on one page, to the headings, widgets and diagrams of one version of a post or
// to the sections of a project's page, so no two share one.
type anchors map[string]bool

// given is the anchor a heading, a widget or a diagram asking for one is given, and takes: the one it asks for, or that
// with its count after it, from the second, where an earlier one took it already.
func (taken anchors) given(asked string) string {
	anchor := asked
	for count := secondCount; taken[anchor]; count++ {
		anchor = asked + countJoint + strconv.Itoa(count)
	}
	taken[anchor] = true
	return anchor
}

// anchorFor is the post's page at the anchor a block asks for by its caption's slug, or by a word where it has no
// caption, counted where an earlier heading, widget or block took it.
func (reader bodyReader) anchorFor(caption, word string) document.Anchor {
	return document.Anchor{Page: reader.page, Name: reader.anchors.given(cmp.Or(document.SlugOf(caption), word))}
}

// headingAnchor is the anchor a heading of a title is given: its title's slug, or the word for a heading where the
// title holds no letter or digit.
func (taken anchors) headingAnchor(title []document.Span) string {
	return taken.given(cmp.Or(document.SlugOf(document.PlainText(title)), unnamedHeading))
}
