package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/vrppaul/paranin/internal/document"
)

// laidLink is a link of a tab a key goes to (DESIGN.md, The TUI), words that open a page or a post's tile: the page
// Enter opens; its first line and its last, which a key shows whole, a tile's edges among them; and the ground the
// keys' mark lays on it. The zero link is none.
type laidLink struct {
	page   document.Page
	top    int
	bottom int
	ground linkGround
}

// linkedLines are lines laid out with the links a key goes to among them, in reading order.
type linkedLines struct {
	lines []line
	links []laidLink
}

// linkedTab is a tab laid out in lines with links among them, opening on its first link, with no group of the blog's
// list and no named section.
func linkedTab(linked linkedLines) laidTab {
	laid := linesAlone(linked.lines)
	laid.links = linked.links
	return laid
}

// stackedLinks are lines and their links above others and theirs, a row of nothing between where there are lines on
// both sides, as stacked parts them.
func stackedLinks(above, below linkedLines) linkedLines {
	lines := stacked(above.lines, below.lines)
	return linkedLines{lines: lines, links: slices.Concat(above.links, shiftedLinks(below.links, len(lines)-len(below.lines), 0))}
}

// besideLinks are two columns of lines and their links side by side, the second standing a width in from the first's
// left edge, as besideLines stands them; the first column's links before the second's.
func besideLinks(left linkedLines, rightStart int, right linkedLines) linkedLines {
	lines := besideLines(left.lines, rightStart, right.lines)
	return linkedLines{lines: lines, links: slices.Concat(left.links, shiftedLinks(right.links, 0, rightStart))}
}

// shiftedLinks are links each a number of lines lower and of columns further right.
func shiftedLinks(links []laidLink, lines, columns int) []laidLink {
	shifted := make([]laidLink, 0, len(links))
	for _, link := range links {
		shifted = append(shifted, link.shifted(lines, columns))
	}
	return shifted
}

// linkGround is the cells a link's mark lays the panel's ground on: a link's words, or the rows between a tile's edges
// over the columns between them.
type linkGround struct {
	lines   lineSpan
	columns columnSpan
}

// tileLink is a post's tile as a link: from its top edge to its bottom edge, its ground the rows between them over
// columns.
func tileLink(page document.Page, top, bottom int, columns columnSpan) laidLink {
	return laidLink{page: page, top: top, bottom: bottom, ground: linkGround{lines: lineSpan{first: top + 1, end: bottom}, columns: columns}}
}

// wordsLink is words on a line that open a page as a link, its ground the columns they take.
func wordsLink(page document.Page, line int, columns columnSpan) laidLink {
	return laidLink{page: page, top: line, bottom: line, ground: linkGround{lines: lineSpan{first: line, end: line + 1}, columns: columns}}
}

// groundOn is the columns the link's ground takes on a line: none on a line it does not cross.
func (link laidLink) groundOn(line int) columnSpan {
	if !link.ground.lines.holds(line) {
		return columnSpan{start: 0, end: 0}
	}
	return link.ground.columns
}

// shifted is the link a number of lines lower and of columns further right.
func (link laidLink) shifted(lines, columns int) laidLink {
	ground := link.ground
	link.top, link.bottom = link.top+lines, link.bottom+lines
	link.ground = linkGround{
		lines:   lineSpan{first: ground.lines.first + lines, end: ground.lines.end + lines},
		columns: columnSpan{start: ground.columns.start + columns, end: ground.columns.end + columns},
	}
	return link
}

// spot is a place on a tab's lines, its line and its column, which a move went to or a click fell on.
type spot struct {
	line   int
	column int
}

// nearer is whether the link lies nearer a spot than another: fewer lines between them, or as few and fewer columns.
func (link laidLink) nearer(than laidLink, near spot) bool {
	lines, otherLines := max(link.top-near.line, near.line-link.bottom, 0), max(than.top-near.line, near.line-than.bottom, 0)
	if lines != otherLines {
		return lines < otherLines
	}
	columns, otherColumns := link.ground.columns, than.ground.columns
	return max(columns.start-near.column, near.column-columns.end, 0) < max(otherColumns.start-near.column, near.column-otherColumns.end, 0)
}

// holds is whether a spot lies on the link: on a line from its first to its last, a tile's edges among them, and in its
// ground's columns.
func (link laidLink) holds(at spot) bool {
	return at.line >= link.top && at.line <= link.bottom && link.ground.columns.holds(at.column)
}

// wordLinks are the links among lines, in reading order: runs side by side on a line that open one page, as a tag's
// hash and word, are one link.
func wordLinks(lines []line) []laidLink {
	links := []laidLink{}
	for row, shown := range lines {
		column := 0
		for _, piece := range shown {
			end := column + textWidth(piece.text)
			if piece.opensPage() {
				links = withLinkRun(links, piece.opens, row, columnSpan{start: column, end: end})
			}
			column = end
		}
	}
	return links
}

// withLinkRun is links with a run that opens a page at columns of a row: the last link widened over it where the run
// goes on from it, opening the same page; else a link of its own after them.
func withLinkRun(links []laidLink, opens document.Page, row int, columns columnSpan) []laidLink {
	last := len(links) - 1
	if last >= 0 && links[last].page == opens && links[last].top == row && links[last].ground.columns.end == columns.start {
		links[last].ground.columns.end = columns.end
		return links
	}
	return append(links, wordsLink(opens, row, columns))
}

// linkStoodOn is the place among a tab's links of the one the keys stand on, which the tab's position counts from the
// link the tab opens on.
func (model Model) linkStoodOn(place int) int {
	return model.laid[place].opening + model.positions[place].link
}

// pointedLink is the link the keys stand on in a tab, the zero link where the tab holds no links.
func (model Model) pointedLink(place int) laidLink {
	links := model.laid[place].links
	if len(links) == 0 {
		noGround := linkGround{lines: lineSpan{first: 0, end: 0}, columns: columnSpan{start: 0, end: 0}}
		return laidLink{page: document.PageOf(document.PageNone), top: 0, bottom: 0, ground: noGround}
	}
	return links[model.linkStoodOn(place)]
}

// walksLinks is whether the keys go from link to link on the tab chosen: whether it holds any.
func (model Model) walksLinks() bool {
	return len(model.laid[model.chosen].links) > 0
}

// downward is j's and the down arrow's: on a tab with links a link on, else a line down.
func (model Model) downward() (Model, tea.Cmd) {
	return model.movedBy(forwardStep), nil
}

// upward is k's and the up arrow's: on a tab with links a link back, else a line up.
func (model Model) upward() (Model, tea.Cmd) {
	return model.movedBy(backwardStep), nil
}

// movedBy is the model a step on or back: on a tab with links a link, or the link the keys stand on brought in sight
// where it shows not, as the first screen's below a short screen's last row; else a line.
func (model Model) movedBy(step int) Model {
	pointed := model.pointedLink(model.chosen)
	switch {
	case model.walksLinks() && !model.inSight(model.chosen, pointed):
		return model.scrolledTo(model.scrollShowing(model.chosen, pointed))
	case model.walksLinks():
		return model.toLink(model.linkStoodOn(model.chosen) + step)
	}
	return model.scrolledTo(model.positions[model.chosen].scroll + step)
}

// toLink has the keys stand on a link of the chosen tab, by its place in reading order, and the page scrolled to show
// it whole; past the first link or the last the keys stay and the page scrolls by the line the step went past, so what
// stands before the first link and after the last comes in sight.
func (model Model) toLink(wanted int) Model {
	links, scroll := model.laid[model.chosen].links, model.positions[model.chosen].scroll
	chosen := min(max(wanted, 0), len(links)-1)
	if chosen == model.linkStoodOn(model.chosen) {
		return model.scrolledTo(scroll + wanted - chosen)
	}
	model = model.choseLink(chosen)
	return model.scrolledTo(model.scrollShowing(model.chosen, links[chosen]))
}

// choseLink has the keys stand on a link of the chosen tab, by its place, the link left and the link chosen painted
// again and no other line.
func (model Model) choseLink(chosen int) Model {
	laid := model.laid[model.chosen]
	left, link := model.pointedLink(model.chosen), laid.links[chosen]
	marks := model.drawn.tabs[model.chosen].marks
	marks.pointed = link
	model.positions = slices.Clone(model.positions)
	model.positions[model.chosen].link = chosen - laid.opening
	return model.repaintedLines(slices.Concat(linesBetween(left.top, left.bottom), linesBetween(link.top, link.bottom)), marks)
}

// withChosenLinkNear is the model where, on a tab with links chosen, the link the keys stand on has gone out of sight:
// the keys stand on the link nearest a spot the page went to, among those in sight where any is.
func (model Model) withChosenLinkNear(near spot) Model {
	links, chosen := model.laid[model.chosen].links, model.chosen
	if len(links) == 0 || model.inSight(chosen, model.pointedLink(chosen)) {
		return model
	}
	nearest := 0
	for index, link := range links {
		best := links[nearest]
		if model.inSight(chosen, link) != model.inSight(chosen, best) {
			if model.inSight(chosen, link) {
				nearest = index
			}
			continue
		}
		if link.nearer(best, near) {
			nearest = index
		}
	}
	return model.choseLink(nearest)
}

// withFirstLinkFrom is the model, on a tab with links chosen, with the keys on the first link at or after a line,
// where any is.
func (model Model) withFirstLinkFrom(line int) Model {
	first := slices.IndexFunc(model.laid[model.chosen].links, func(link laidLink) bool { return link.top >= line })
	if first < 0 || first == model.linkStoodOn(model.chosen) {
		return model
	}
	return model.choseLink(first)
}

// inSight is whether a line of a link shows on a tab's page at its scroll.
func (model Model) inSight(place int, link laidLink) bool {
	scroll := model.positions[place].scroll
	return link.bottom >= scroll && link.top < scroll+model.frame.rows
}

// linksSeen are, for each tab shown, by its place, whether the link the keys stand on shows on its page.
func (model Model) linksSeen() []bool {
	seen := make([]bool, 0, len(model.tabs))
	for place := range model.tabs {
		seen = append(seen, len(model.laid[place].links) > 0 && model.inSight(place, model.pointedLink(place)))
	}
	return seen
}

// withLinksInSight is the model after a resize with each tab whose link the keys stand on showed before it, as seen
// says, and is out of sight now scrolled as little as shows it whole; a tab whose link shows stays where it stands, and
// one whose link never showed, as the first screen's below a short screen's last row, at its top as it opens.
func (model Model) withLinksInSight(seen []bool) Model {
	model.positions = slices.Clone(model.positions)
	for place := range model.tabs {
		if pointed := model.pointedLink(place); seen[place] && !model.inSight(place, pointed) {
			model.positions[place].scroll = model.scrollShowing(place, pointed)
		}
	}
	return model.clamped()
}

// withMatchLinkTop is the model, on a tab with links, with the page scrolled up where it shows a line of the link the
// keys stand on but not its first, so a tile shows its date, as j shows it.
func (model Model) withMatchLinkTop(line int) Model {
	link := model.pointedLink(model.chosen)
	if !model.walksLinks() || line < link.top || line > link.bottom || link.top >= model.positions[model.chosen].scroll {
		return model
	}
	return model.scrolledTo(link.top)
}

// linesBetween are the lines from a first to a last, both among them.
func linesBetween(first, last int) []int {
	lines := make([]int, 0, last-first+1)
	for line := first; line <= last; line++ {
		lines = append(lines, line)
	}
	return lines
}

// scrollShowing is the scroll of a tab nearest its own that shows a link whole, a tile's edges with it, or its top
// where the page is too short for the whole.
func (model Model) scrollShowing(place int, link laidLink) int {
	return min(max(model.positions[place].scroll, link.bottom+1-model.frame.rows), link.top)
}

// followLink is Enter's: on a tab with links the page the link the keys stand on opens, as the page's link leads: on
// the blog's list a grouping's list or a tag's, shown in the list's window, or a tile's post, beside the list.
func (model Model) followLink() (Model, tea.Cmd) {
	if !model.walksLinks() {
		return model, nil
	}
	return model.showing(model.pointedLink(model.chosen).page), nil
}
