package document

import (
	"slices"
	"strings"
)

// WrittenBlocks are blocks as a reader of the finished work sees them (DESIGN.md, Content): a fact, a point or a
// technology put forward, a label and its value as a fact is, that holds nothing but gaps still to fill is left out
// until its author fills it, and a list of facts or of points left with none goes with it; a gap among written words
// stays, and so does every other part that is only a gap, which a face shows as one. A face that keeps the author's
// notes, as the text faces do, draws the blocks whole. The blocks it is handed keep everything they had.
func WrittenBlocks(blocks []Block) []Block {
	kept := make([]Block, 0, len(blocks))
	for _, block := range blocks {
		if shown, isShown := writtenBlock(block); isShown {
			kept = append(kept, shown)
		}
	}
	return kept
}

// writtenBlock is a block with its facts, points and technologies put forward that are only gaps left out; not shown at
// all where it is a list of facts or of points left with none.
func writtenBlock(block Block) (Block, bool) {
	switch typed := block.(type) {
	case Section:
		typed.Blocks = WrittenBlocks(typed.Blocks)
		return typed, true
	case Facts:
		typed.List = WrittenFacts(typed.List)
		return typed, len(typed.List) > 0
	case Experience:
		return writtenExperience(typed), true
	case Points:
		typed.List = writtenPoints(typed.List)
		return typed, len(typed.List) > 0
	case Reference:
		sections := make([]Section, 0, len(typed.Sections))
		for _, section := range typed.Sections {
			section.Blocks = WrittenBlocks(section.Blocks)
			sections = append(sections, section)
		}
		typed.Sections = sections
		return typed, true
	case Paragraph, Table, CodeBlock, List, Quote, Pause, Figure, Widget, Side, Clip, ProjectList, Contents,
		Posts:
	}
	return block, true
}

// writtenExperience is the experience with each technology put forward and each role's point that is only a gap left
// out.
func writtenExperience(experience Experience) Experience {
	experience.Head.Technologies = slices.DeleteFunc(slices.Clone(experience.Head.Technologies), func(used UsedTechnology) bool { return !written(used.Used) })
	experience.Roles = slices.Clone(experience.Roles)
	for roleIndex, role := range experience.Roles {
		experience.Roles[roleIndex].Points = writtenPoints(role.Points)
	}
	return experience
}

// WrittenFacts are the facts whose values hold a written word, in their order, as WrittenBlocks keeps them: a brief's
// among them.
func WrittenFacts(facts []Fact) []Fact {
	return slices.DeleteFunc(slices.Clone(facts), func(fact Fact) bool { return !written(fact.Value) })
}

// writtenPoints are the points that hold a written word, in their order.
func writtenPoints(points []Point) []Point {
	return slices.DeleteFunc(slices.Clone(points), func(point Point) bool { return !written(point.Spans) })
}

// written is whether spans hold a word the author wrote, not gaps alone.
//
//wrapper:the one test every part of a document makes of its words before it is shown
func written(spans []Span) bool {
	return slices.ContainsFunc(spans, spanWritten)
}

// spanWritten is whether a span holds a word the author wrote: text that is more than spaces, code, or a mark round
// such a span; a gap is still to write.
func spanWritten(span Span) bool {
	switch typed := span.(type) {
	case Text:
		return strings.TrimSpace(typed.Text) != ""
	case Code:
		return true
	case Parts:
		return slices.ContainsFunc(typed.List, written)
	case Highlight:
		return written(typed.Spans)
	case Emphasis:
		return written(typed.Spans)
	case Strong:
		return written(typed.Spans)
	case Link:
		return written(typed.Spans)
	case Note:
		return written(typed.Spans)
	case Gap:
	}
	return false
}
