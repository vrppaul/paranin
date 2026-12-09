package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/vrppaul/paranin/internal/document"
)

// linkAction is what a link a key goes to does on Enter: open a page of the site, open or shut a role's description
// or a quote's rest under its fold, open the form, as the primary button does, or copy a text. A run of no link
// does nothing, nil.
//
//sumtype:decl
type linkAction interface {
	linkAction()
}

// openingPage opens a page of the site, as the page's link leads.
type openingPage struct {
	page document.Page
}

// togglingFold opens a fold, a role's description or a quote's rest, where it stands folded, and folds it where it
// stands open.
type togglingFold struct {
	fold foldKey
}

// openingForm opens the form a reader writes to the author in.
type openingForm struct{}

// copyingText copies a text to the reader's clipboard, the command line naming it as named says: a post's link's
// address, since the server cannot open the reader's browser, or a post's code as written.
type copyingText struct {
	text  string
	named string
}

// goingToSection goes to a section of a page of the site, the page shown first where another is, as the command line
// goes to a place: a post's link to a heading, the way from a post to its series' group on the list.
type goingToSection struct {
	section document.Anchor
}

func (openingPage) linkAction()    {}
func (togglingFold) linkAction()   {}
func (openingForm) linkAction()    {}
func (copyingText) linkAction()    {}
func (goingToSection) linkAction() {}

// siteAction is what a link to a target of the site does: a page opens, a section is gone to; none for a page no tab
// shows, and for an address off the site, a file, a feed or a mailbox.
func siteAction(target document.Target) linkAction {
	switch typed := target.(type) {
	case document.Page:
		return pageAction(typed)
	case document.Anchor:
		if pageAction(typed.Page) == nil {
			return nil
		}
		return goingToSection{section: typed}
	case document.Address, document.File, document.Feed, document.Mail:
		return nil
	}
	return nil
}

// linkWalk is how j and k go over a tab's links.
type linkWalk int

const (
	// linkToLink keeps the keys on a link always, j and k going from link to link and the page scrolled to show the
	// one chosen, as on the blog's list
	linkToLink linkWalk = iota
	// linkInSight chooses a link only in sight, as lynx does: j the next link where it shows, else the page a line
	// down, and k the same upward; none is chosen as the tab opens, and a move that leaves none in sight drops the
	// choice, as on a post
	linkInSight
)

// pageAction is what a link to a page does, open it; none for PageNone, where a technology no role names leads, nor for
// the CV, a PDF no terminal shows, whose address the link shows alone.
func pageAction(page document.Page) linkAction {
	if page.Kind == document.PageNone || page.Kind == document.PageCV {
		return nil
	}
	return openingPage{page: page}
}

// laidLink is a link of a tab a key goes to (DESIGN.md, The TUI); the zero link is none.
type laidLink struct {
	// action is what Enter does on it
	action linkAction
	// top and bottom are its first line and its last, which a key shows whole, a tile's edges among them
	top    int
	bottom int
	// ground is the cells the keys' mark lays the panel's ground on, row by row: its words on each line they take, or
	// the rows between a tile's edges over the columns between them
	ground []groundRow
}

// groundRow is the columns of a line a link's ground takes.
type groundRow struct {
	line    int
	columns columnSpan
}

// linkedLines are lines laid out with the links a key goes to among them, in reading order, and the marks they hang in
// the page's margin.
type linkedLines struct {
	lines  []line
	links  []laidLink
	margin []marginMark
}

// unlinked are lines with no link among them and no mark in the margin.
//
//wrapper:names lines that carry nothing a key goes to, which most blocks lay out
func unlinked(lines []line) linkedLines {
	return linkedLines{lines: lines, links: nil, margin: nil}
}

// wordLinked are lines with the links their words lead by (wordLinks), and no mark in the margin.
func wordLinked(lines []line) linkedLines {
	return linkedLines{lines: lines, links: wordLinks(lines), margin: nil}
}

// linkedTab is a tab laid out in lines with links among them, opening on its first link, and the marks its lines hang
// in the margin, with no group of the blog's list and no named section.
func linkedTab(linked linkedLines) laidTab {
	laid := linesAlone(linked.lines)
	laid.links, laid.margin = linked.links, linked.margin
	return laid
}

// stackedLinks are lines and their links above others and theirs, a blank row between the two where both hold lines,
// as stacked parts them.
func stackedLinks(above, below linkedLines) linkedLines {
	lines := stacked(above.lines, below.lines)
	shift := len(lines) - len(below.lines)
	return linkedLines{
		lines:  lines,
		links:  slices.Concat(above.links, shiftedLinks(below.links, shift, 0)),
		margin: slices.Concat(above.margin, shiftedMarks(below.margin, shift)),
	}
}

// followedBy is lines and their links with others and theirs after them, from the next line on.
func (linked linkedLines) followedBy(after linkedLines) linkedLines {
	shift := len(linked.lines)
	return linkedLines{
		lines:  slices.Concat(linked.lines, after.lines),
		links:  slices.Concat(linked.links, shiftedLinks(after.links, shift, 0)),
		margin: slices.Concat(linked.margin, shiftedMarks(after.margin, shift)),
	}
}

// standingIn is lines and their links a number of columns further right, as a block laid out from the page's left
// edge stands at an indent; their marks stay in the margin.
func (linked linkedLines) standingIn(indent int) linkedLines {
	return linkedLines{lines: shiftedLines(linked.lines, indent), links: shiftedLinks(linked.links, 0, indent), margin: linked.margin}
}

// besideLinks are two columns of lines and their links side by side, the second standing a width in from the first's
// left edge, as besideLines stands them; the first column's links before the second's.
func besideLinks(left linkedLines, rightStart int, right linkedLines) linkedLines {
	lines := besideLines(left.lines, rightStart, right.lines)
	return linkedLines{lines: lines, links: slices.Concat(left.links, shiftedLinks(right.links, 0, rightStart)), margin: slices.Concat(left.margin, right.margin)}
}

// shiftedLinks are links each a number of lines lower and of columns further right.
func shiftedLinks(links []laidLink, lines, columns int) []laidLink {
	shifted := make([]laidLink, 0, len(links))
	for _, link := range links {
		shifted = append(shifted, link.shifted(lines, columns))
	}
	return shifted
}

// tileLink is a post's tile as a link: from its top edge to its bottom edge, its ground the rows between them over
// columns.
func tileLink(page document.Page, top, bottom int, columns columnSpan) laidLink {
	ground := make([]groundRow, 0, bottom-top)
	for line := top + 1; line < bottom; line++ {
		ground = append(ground, groundRow{line: line, columns: columns})
	}
	return laidLink{action: openingPage{page: page}, top: top, bottom: bottom, ground: ground}
}

// wordsLink is words as a link that does what they lead to, their ground the columns they take on a line, which the
// lines they go on in join (withLinkRun).
func wordsLink(action linkAction, row groundRow) laidLink {
	return laidLink{action: action, top: row.line, bottom: row.line, ground: []groundRow{row}}
}

// groundOn is the columns the link's ground takes on a line: none on a line it does not cross.
func (link laidLink) groundOn(line int) columnSpan {
	for _, row := range link.ground {
		if row.line == line {
			return row.columns
		}
	}
	return columnSpan{start: 0, end: 0}
}

// across is the columns from the leftmost its ground takes to the rightmost.
func (link laidLink) across() columnSpan {
	span := columnSpan{start: 0, end: 0}
	for index, row := range link.ground {
		if index == 0 {
			span = row.columns
			continue
		}
		span = columnSpan{start: min(span.start, row.columns.start), end: max(span.end, row.columns.end)}
	}
	return span
}

// shifted is the link a number of lines lower and of columns further right.
func (link laidLink) shifted(lines, columns int) laidLink {
	ground := make([]groundRow, 0, len(link.ground))
	for _, row := range link.ground {
		ground = append(ground, groundRow{line: row.line + lines, columns: columnSpan{start: row.columns.start + columns, end: row.columns.end + columns}})
	}
	link.top, link.bottom, link.ground = link.top+lines, link.bottom+lines, ground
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
	columns, otherColumns := link.across(), than.across()
	return max(columns.start-near.column, near.column-columns.end, 0) < max(otherColumns.start-near.column, near.column-otherColumns.end, 0)
}

// holds is whether a spot lies on the link: on a line from its first to its last and in its ground's columns there;
// on a tile's edges, which its ground takes no row of, in the columns its ground stands over.
func (link laidLink) holds(at spot) bool {
	if at.line < link.top || at.line > link.bottom {
		return false
	}
	columns := link.groundOn(at.line)
	if columns.start == columns.end {
		columns = link.across()
	}
	return columns.holds(at.column)
}

// wordLinks are the links among lines, in reading order: runs side by side on a line that do one thing, as a tag's
// hash and word, are one link, and so are a link's words a line breaks.
func wordLinks(lines []line) []laidLink {
	links := []laidLink{}
	for row, shown := range lines {
		column := 0
		for _, piece := range shown {
			end := column + textWidth(piece.text)
			if piece.isLink() {
				links = withLinkRun(links, piece, groundRow{line: row, columns: columnSpan{start: column, end: end}})
			}
			column = end
		}
	}
	return links
}

// withLinkRun is links with a run of a link at a row's columns: the last link widened over it where the run goes on
// from it on its line, doing the same, or taking its row where the run goes on the link a line break parted it from
// (run.goesOnLink); else a link of its own after them.
func withLinkRun(links []laidLink, piece run, row groundRow) []laidLink {
	last := len(links) - 1
	if last < 0 || links[last].action != piece.action {
		return append(links, wordsLink(piece.action, row))
	}
	ground := links[last].ground
	end := ground[len(ground)-1]
	switch {
	case end.line == row.line && end.columns.end == row.columns.start:
		ground[len(ground)-1].columns.end = row.columns.end
		return links
	case piece.goesOnLink:
		links[last].ground, links[last].bottom = append(ground, row), row.line
		return links
	}
	return append(links, wordsLink(piece.action, row))
}

// The place among a tab's links of a link it holds none of
const noLink = -1

// chosenLink is the link the keys stand on in a tab by what it is, so a layout for another size finds it again, though
// links come and go with the width: what it does, the page it opens or the role it folds, and how many of the tab's
// links before it do that too. The zero chosen link, which does nothing, is the link the tab opens on, which no key has
// stood on yet, or none on a tab whose links are chosen in sight.
type chosenLink struct {
	action linkAction
	before int
}

// noChosenLink is the zero chosen link.
func noChosenLink() chosenLink {
	return chosenLink{action: nil, before: 0}
}

// chosen is whether a key or a click stood on the link, or a layout put the keys on it for one it holds no more; the
// zero chosen link, the one the tab opens on, is not.
func (link chosenLink) chosen() bool {
	return link.action != nil
}

// chosenLinkOf is a link of a tab, by its place among the tab's links, as the keys stand on it.
func chosenLinkOf(links []laidLink, place int) chosenLink {
	chosen := chosenLink{action: links[place].action, before: 0}
	for _, link := range links[:place] {
		if link.action == chosen.action {
			chosen.before++
		}
	}
	return chosen
}

// placeOf is the place among the tab's links of a chosen link, noLink where the layout holds it no more.
func (laid laidTab) placeOf(chosen chosenLink) int {
	if !chosen.chosen() {
		return laid.opening
	}
	seen := 0
	for index, link := range laid.links {
		if link.action != chosen.action {
			continue
		}
		if seen == chosen.before {
			return index
		}
		seen++
	}
	return noLink
}

// linkStoodOn is the place among a tab's links of the one the keys stand on, as the tab is laid out now, noLink where
// they stand on none.
func (screen screen) linkStoodOn(place int) int {
	return screen.positions[place].linkPlace
}

// standsOnLink is whether the keys stand on a link of a tab: on a tab with links always, but where its links are
// chosen in sight and none is.
func (screen screen) standsOnLink(place int) bool {
	return len(screen.laid[place].links) > 0 && screen.linkStoodOn(place) != noLink
}

// noLaidLink is the zero link, which is none.
func noLaidLink() laidLink {
	return laidLink{action: nil, top: 0, bottom: 0, ground: nil}
}

// pointedLink is the link the keys stand on in a tab, the zero link where they stand on none.
func (screen screen) pointedLink(place int) laidLink {
	if !screen.standsOnLink(place) {
		return noLaidLink()
	}
	return screen.laid[place].links[screen.linkStoodOn(place)]
}

// pointedLines are the lines of the link the keys stand on in a tab, none where they stand on none.
func (screen screen) pointedLines(place int) []int {
	if !screen.standsOnLink(place) {
		return nil
	}
	pointed := screen.pointedLink(place)
	return linesBetween(pointed.top, pointed.bottom)
}

// withLinksPlaced is the screen with the link the keys stand on found among each tab's links, once a layout is made.
// Where the layout holds it no more, as a small tile on a screen too narrow for one, the keys stand on the link nearest
// the top of the page shown, among those in sight where any is, as a move off a link chooses; on a tab whose links are
// chosen in sight, on none.
func (screen screen) withLinksPlaced() screen {
	screen.positions = slices.Clone(screen.positions)
	for place, laid := range screen.laid {
		position := &screen.positions[place]
		position.linkPlace = laid.placeOf(position.link)
		if len(laid.links) == 0 || position.linkPlace != noLink {
			continue
		}
		switch laid.walk {
		case linkToLink:
			position.linkPlace = screen.nearestLink(place, spot{line: position.scroll, column: 0})
			position.link = chosenLinkOf(laid.links, position.linkPlace)
		case linkInSight:
			position.link = noChosenLink()
		}
	}
	return screen
}

// walksLinks is whether the keys go over links on the tab chosen: whether it holds any.
func (screen screen) walksLinks() bool {
	return len(screen.laid[screen.chosen].links) > 0
}

// movedBy is the screen a step on or back: on a tab with links as its walk goes, on a tab with none a line.
func (screen screen) movedBy(step int) screen {
	if !screen.walksLinks() {
		return screen.scrolledTo(screen.chosenScroll() + step)
	}
	switch screen.laid[screen.chosen].walk {
	case linkInSight:
		return screen.steppedInSight(step)
	case linkToLink:
		return screen.steppedToLink(step)
	}
	return screen
}

// steppedToLink is the screen a step on or back on a tab whose keys stand on a link always: a link; where the link the
// keys stand on shows not, as the first screen's under a short screen's last row, that link brought in sight by a step
// toward it, and a line scrolled by a step away.
func (screen screen) steppedToLink(step int) screen {
	pointed, scroll := screen.pointedLink(screen.chosen), screen.chosenScroll()
	// a link out of sight lies under the page where it starts below its top, else above it
	linkBelow, stepDown := pointed.top >= scroll, step > 0
	switch {
	case screen.inSight(screen.chosen, pointed):
		return screen.toLink(screen.linkStoodOn(screen.chosen) + step)
	case linkBelow == stepDown:
		return screen.broughtInSight()
	}
	return screen.scrolledTo(scroll + step)
}

// steppedInSight is the screen a step on or back on a tab whose links are chosen in sight, as lynx goes: the next link
// that way chosen where it shows, the page scrolled as little as shows it whole; else the page a line that way.
func (screen screen) steppedInSight(step int) screen {
	next := screen.nextInSight(step)
	if next == noLink {
		return screen.scrolledTo(screen.chosenScroll() + step)
	}
	screen = screen.choseLink(next)
	return screen.scrolledTo(screen.scrollShowing(screen.chosen, screen.laid[screen.chosen].links[next]))
}

// nextInSight is the place among the chosen tab's links of the one a step on or back from the link the keys stand on,
// or from the page's edge where they stand on none (firstFromEdge), where it shows; noLink where none such shows.
func (screen screen) nextInSight(step int) int {
	links, next := screen.laid[screen.chosen].links, screen.linkStoodOn(screen.chosen)+step
	if !screen.standsOnLink(screen.chosen) {
		next = screen.firstFromEdge(step)
	}
	if next < 0 || next >= len(links) || !screen.inSight(screen.chosen, links[next]) {
		return noLink
	}
	return next
}

// firstFromEdge is the place among the chosen tab's links of the first a step meets from the page's edge: going down,
// the first that starts at its top or under it; going up, the last that ends above its foot; noLink where none does.
func (screen screen) firstFromEdge(step int) int {
	links, scroll := screen.laid[screen.chosen].links, screen.chosenScroll()
	if step > 0 {
		if first := slices.IndexFunc(links, func(link laidLink) bool { return link.top >= scroll }); first >= 0 {
			return first
		}
		return noLink
	}
	last, foot := noLink, scroll+screen.frame.rows
	for index, link := range links {
		if link.bottom < foot {
			last = index
		}
	}
	return last
}

// toLink has the keys stand on a link of the chosen tab, by its place in reading order, and the page scrolled to show
// it whole; past the first link or the last the keys stay and the page scrolls by the line the step went past, so what
// stands before the first link and after the last comes in sight.
func (screen screen) toLink(wanted int) screen {
	links, scroll := screen.laid[screen.chosen].links, screen.positions[screen.chosen].scroll
	chosen := min(max(wanted, 0), len(links)-1)
	if chosen == screen.linkStoodOn(screen.chosen) {
		return screen.scrolledTo(scroll + wanted - chosen)
	}
	screen = screen.choseLink(chosen)
	return screen.scrolledTo(screen.scrollShowing(screen.chosen, links[chosen]))
}

// choseLink has the keys stand on a link of the chosen tab, by its place, the link left and the link chosen painted
// again and no other line.
func (screen screen) choseLink(chosen int) screen {
	laid := screen.laid[screen.chosen]
	left, link := screen.pointedLines(screen.chosen), laid.links[chosen]
	marks := screen.drawn.tabs[screen.chosen].marks
	marks.pointed = link
	position := screen.positions[screen.chosen]
	position.link, position.linkPlace = chosenLinkOf(laid.links, chosen), chosen
	screen = screen.withPosition(screen.chosen, position)
	return screen.repaintedLines(slices.Concat(left, linesBetween(link.top, link.bottom)), marks)
}

// leftLink has the keys stand on no link of the chosen tab, whose links are chosen in sight, the link left painted
// again and no other line.
func (screen screen) leftLink() screen {
	left := screen.pointedLines(screen.chosen)
	marks := screen.drawn.tabs[screen.chosen].marks
	marks.pointed = noLaidLink()
	position := screen.positions[screen.chosen]
	position.link, position.linkPlace = noChosenLink(), noLink
	return screen.withPosition(screen.chosen, position).repaintedLines(left, marks)
}

// withChosenLinkNear is the screen where, on a tab with links chosen, the link the keys stand on has gone out of
// sight: the keys stand on the link nearest a spot the page went to, among those in sight where any is; where none is
// on a tab whose links are chosen in sight, on none.
func (screen screen) withChosenLinkNear(near spot) screen {
	if !screen.standsOnLink(screen.chosen) || screen.inSight(screen.chosen, screen.pointedLink(screen.chosen)) {
		return screen
	}
	nearest := screen.nearestLink(screen.chosen, near)
	if screen.laid[screen.chosen].walk == linkInSight && !screen.inSight(screen.chosen, screen.laid[screen.chosen].links[nearest]) {
		return screen.leftLink()
	}
	return screen.choseLink(nearest)
}

// nearestLink is the place among a tab's links of the one nearest a spot, among those in sight where any is.
func (screen screen) nearestLink(place int, near spot) int {
	links, nearest := screen.laid[place].links, 0
	for index, link := range links {
		best := links[nearest]
		if screen.inSight(place, link) != screen.inSight(place, best) {
			if screen.inSight(place, link) {
				nearest = index
			}
			continue
		}
		if link.nearer(best, near) {
			nearest = index
		}
	}
	return nearest
}

// withFirstLinkFrom is the screen, on a tab chosen whose keys stand on a link always, with the keys on the first link
// at or after a line, where any is.
func (screen screen) withFirstLinkFrom(line int) screen {
	laid := screen.laid[screen.chosen]
	first := slices.IndexFunc(laid.links, func(link laidLink) bool { return link.top >= line })
	if laid.walk != linkToLink || first < 0 || first == screen.linkStoodOn(screen.chosen) {
		return screen
	}
	return screen.choseLink(first)
}

// inSight is whether a line of a link shows on a tab's page at its scroll.
func (screen screen) inSight(place int, link laidLink) bool {
	scroll := screen.positions[place].scroll
	return link.bottom >= scroll && link.top < scroll+screen.frame.rows
}

// withLinksInSight is the screen laid out anew with each tab whose link the keys stand on is out of sight scrolled as
// little as shows it whole; a tab whose link shows stays where it stands, and so does one that opens at its top while
// no key has stood on a link, as the first screen under a short screen's last row.
func (screen screen) withLinksInSight() screen {
	screen.positions = slices.Clone(screen.positions)
	for place, laid := range screen.laid {
		pointed, position := screen.pointedLink(place), screen.positions[place]
		if screen.standsOnLink(place) && !screen.inSight(place, pointed) && (position.link.chosen() || !laid.opensAtTop) {
			screen.positions[place].scroll = screen.scrollShowing(place, pointed)
		}
	}
	return screen.clamped()
}

// broughtInSight is the screen with the chosen tab scrolled to show the link the keys stand on, which they now hold
// as a link a key stood on.
func (screen screen) broughtInSight() screen {
	position := screen.positions[screen.chosen]
	position.link = chosenLinkOf(screen.laid[screen.chosen].links, position.linkPlace)
	screen = screen.withPosition(screen.chosen, position)
	return screen.scrolledTo(screen.scrollShowing(screen.chosen, screen.pointedLink(screen.chosen)))
}

// withMatchLinkTop is the screen, where the keys stand on a link, with the page scrolled up where it shows a line of
// that link but not its first, so a tile shows its date, as j shows it.
func (screen screen) withMatchLinkTop(line int) screen {
	link := screen.pointedLink(screen.chosen)
	if !screen.standsOnLink(screen.chosen) || line < link.top || line > link.bottom || link.top >= screen.positions[screen.chosen].scroll {
		return screen
	}
	return screen.scrolledTo(link.top)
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
func (screen screen) scrollShowing(place int, link laidLink) int {
	return min(max(screen.positions[place].scroll, link.bottom+1-screen.frame.rows), link.top)
}

// following is the screen as Enter leaves it, and what the link the keys stand on does, for the root to do: that link
// brought in sight where it is out of it, and what it does once it is; where the keys stand on none, the first fold
// whose line shows, none where none does.
func (screen screen) following() (screen, linkAction) {
	pointed := screen.pointedLink(screen.chosen)
	switch {
	case !screen.standsOnLink(screen.chosen):
		return screen, screen.foldInSight()
	case !screen.inSight(screen.chosen, pointed):
		return screen.broughtInSight(), nil
	}
	return screen, pointed.action
}

// foldInSight is what the first fold among the chosen tab's links whose line shows does, nothing where none shows.
func (screen screen) foldInSight() linkAction {
	for _, link := range screen.laid[screen.chosen].links {
		if togglesFold(link) && screen.inSight(screen.chosen, link) {
			return link.action
		}
	}
	return nil
}

// togglesFold is whether a link opens or shuts a fold.
func togglesFold(link laidLink) bool {
	_, toggles := link.action.(togglingFold)
	return toggles
}

// leadsInSite is whether a link leads to a page of the site or a section of one.
func leadsInSite(link laidLink) bool {
	switch link.action.(type) {
	case openingPage, goingToSection:
		return true
	case togglingFold, openingForm, copyingText:
		return false
	}
	return false
}

// copiesText is whether a link copies a text.
func copiesText(link laidLink) bool {
	_, copies := link.action.(copyingText)
	return copies
}

// clickedOn is the screen after a click on a row and a column of the screen, and what Enter on the link there does:
// the link there stood on, as j and k stand on it, and followed; nothing anywhere else.
func (screen screen) clickedOn(screenRow, screenColumn int) (screen, linkAction) {
	row := screenRow - screen.frame.pageTop()
	if row < 0 || row >= screen.frame.rows {
		return screen, nil
	}
	at := spot{line: screen.chosenScroll() + row, column: screenColumn - screen.frame.left}
	found := slices.IndexFunc(screen.laid[screen.chosen].links, func(link laidLink) bool { return link.holds(at) })
	if found < 0 {
		return screen, nil
	}
	if found != screen.linkStoodOn(screen.chosen) {
		screen = screen.choseLink(found)
	}
	return screen.following()
}

// followLink is Enter's: on a tab with links it does what the link the keys stand on does, once that link is in sight.
func (model Model) followLink() (Model, tea.Cmd) {
	followed, action := model.screen.following()
	return model.withScreen(followed).followed(action)
}

// followed is the model after a link's action: a page of the site shown or a section of one gone to, a role's
// description opened or shut, the form opened, or a text copied; nothing where the link does nothing.
func (model Model) followed(action linkAction) (Model, tea.Cmd) {
	switch action := action.(type) {
	case openingPage:
		return model.showing(action.page), nil
	case goingToSection:
		return model.atSection(action.section), nil
	case togglingFold:
		return model.toggled(action.fold), nil
	case openingForm:
		return model.formOpened(), nil
	case copyingText:
		return model.copied(action)
	}
	return model, nil
}
