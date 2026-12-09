package tui

import (
	"slices"
	"strings"
	"time"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
)

// The blog's list's columns (DESIGN.md, The TUI): the groups' names at the left, narrower on a page under the widest
// and none on a page under the least, where a group's name stands over its tiles; the gap after them; the least width
// of a tile, its left edge with it, as the page's tiles keep thirty cells; the room inside a tile at each side and
// above and below its words; and how far into its top edge a tile's date stands
const (
	nameColumnWide   = 22
	nameColumnNarrow = 18
	nameColumnLeast  = 100
	nameGap          = 4
	leastTile        = 31
	tilePadding      = 2
	tileRowsAround   = 1
	tileLabelInset   = 2
)

// The list's head and groups: the width the blog's line wraps at, as the page holds its lead to a measure; the gap
// between the way the list is grouped and its tags, and between two tags; the rows between the head and the first
// group and between two groups; and the row a group's name keeps from the page's top while its tiles scroll under it,
// as a post's Outline keeps while its body scrolls
const (
	blogLineMeasure = 52
	waysGap         = 4
	tagGap          = 2
	groupRows       = 2
	stuckRow        = 1
)

// The mark before a post's tag, as readers know a tag that gathers posts (DESIGN.md, Content)
const tagMark = "#"

// laidGroup is a group of the blog's list whose name stands in the names' column: the lines its tiles take, from its
// first to the one past its last, and its name's lines, which stay in sight while its tiles scroll.
type laidGroup struct {
	first int
	end   int
	name  []line
}

// junction is which lines meet at a point of a grid of tiles: from above, below, the left and the right.
type junction struct {
	above bool
	below bool
	left  bool
	right bool
}

// junctionMarks are the mark drawn at each meeting of a grid's lines, as tmux draws the borders between its panes.
func junctionMarks() map[junction]string {
	return map[junction]string{
		{above: false, below: true, left: false, right: true}:  frameTopLeft,
		{above: false, below: true, left: true, right: true}:   frameTopJoin,
		{above: false, below: true, left: true, right: false}:  frameTopRight,
		{above: true, below: true, left: false, right: true}:   frameRuleLeft,
		{above: true, below: true, left: true, right: true}:    frameCrossing,
		{above: true, below: true, left: true, right: false}:   frameRuleRight,
		{above: true, below: false, left: false, right: true}:  frameBottomLeft,
		{above: true, below: false, left: true, right: true}:   frameBottomJoin,
		{above: true, below: false, left: true, right: false}:  frameBottomRight,
		{above: false, below: false, left: true, right: true}:  frameAcross,
		{above: false, below: false, left: true, right: false}: frameAcross,
		{above: false, below: false, left: false, right: true}: frameAcross,
	}
}

// list lays out the blog's list (DESIGN.md, The TUI): its head, then each group's tiles, the group's name in the
// column at its left where the page is wide enough, over its tiles where not; with the links a key goes to, the head's
// and the tiles', and the groups whose names stay in sight, and the line each series' group starts at. A block that is
// no group, which compose writes none of, stands as any page lays it out, as the page draws it.
func (layout layout) list(head document.Head, list document.HeadList, blocks []document.Block) laidTab {
	column := nameColumnOf(layout.width)
	headLines := layout.blogHead(head, list, column)
	links := wordLinks(headLines)
	laid := laidTab{lines: headLines, links: links, walk: linkToLink, opening: 0, opensAtTop: false, groups: []laidGroup{}, split: 0, sections: map[string]int{}, outline: noOutline(), margin: nil}
	if column > 0 {
		laid.split = column + nameGap
	}
	for _, block := range blocks {
		laid.lines = append(laid.lines, make([]line, groupRows)...)
		group, isGroup := document.GroupOf(block)
		if group.Name != "" {
			laid.sections[group.Name] = len(laid.lines)
		}
		switch {
		case !isGroup:
			laid.lines = append(laid.lines, layout.block(block, 0).lines...)
		case column == 0:
			laid = layout.groupOver(laid, group)
		default:
			laid = layout.groupBeside(laid, group, column)
		}
	}
	// the list opens on its first tile, after the head's links, or on its first link where it has no tile
	if len(laid.links) > len(links) {
		laid.opening = len(links)
	}
	return laid
}

// nameColumnOf is how wide the groups' names' column stands on a page of a width, none on a narrow one.
func nameColumnOf(width int) int {
	switch {
	case width >= widestBlogPage:
		return nameColumnWide
	case width >= nameColumnLeast:
		return nameColumnNarrow
	}
	return 0
}

// blogHead is the list's head (DESIGN.md, BlogHead): the blog's name in the titles' font, in the names' column; beside
// it the blog's line, then the way the list is grouped, the grouping shown chosen, and the tags of the posts it lists;
// under the name where the page has no column for it.
func (layout layout) blogHead(head document.Head, list document.HeadList, column int) []line {
	named, about := layout, layout
	if column > 0 {
		named.width, about.width = column, layout.width-column-nameGap
	}
	measured := about
	measured.width = min(about.width, blogLineMeasure)
	ways := about.waysLines(head, list)
	right := slices.Concat(measured.fill(about.words(head.Lead, kindText), 0), blankLines(), ways)
	letters := named.titleRows(document.PlainText(head.Title))
	if column == 0 {
		return stacked(letters, right)
	}
	return besideLines(letters, column+nameGap, right)
}

// waysLines are the ways the list is grouped (compose.Groupings), after the site's word before them, the
// grouping shown chosen, a filtered list's the one it filters; then its filters, the tags of the posts it lists; the
// filters on lines of their own where both do not fit a line. Each way and each filter opens the list it leads to.
func (layout layout) waysLines(head document.Head, list document.HeadList) []line {
	grouped, _ := head.Page.Unfiltered()
	grouping := []word{wordOf(layout.siteFrame.Words.By, kindMuted)}
	for _, way := range compose.Groupings(layout.siteFrame.Words) {
		shown := kindText
		if way.List == grouped {
			shown = kindChosen
		}
		grouping = append(grouping, chipWord(way.Words, shown, way.List))
	}
	filters := make([]word, 0, len(list.Filters))
	for _, filter := range list.Filters {
		filters = append(filters, filterWord(filter, filter.Page))
	}
	ways, tags := wordRuns(grouping), tagRuns(filters)
	if len(tags) == 0 {
		return []line{ways}
	}
	if runsWidth(ways)+waysGap+runsWidth(tags) <= layout.width {
		return []line{slices.Concat(ways, line{gapRun(waysGap)}, tags)}
	}
	return slices.Concat([]line{ways}, blankLines(), layout.fill(filters, 0))
}

// filterWord is a filter a head offers as the page writes it (DESIGN.md, BlogHead and Tag), opening a page, none where
// the keys never stand on it: its tag's muted word after a faint hash; the filter the list is filtered by chosen whole,
// hash and all, a space either side, so it stands as one chip.
func filterWord(filter document.Filter, opens document.Page) word {
	if !filter.Current {
		return tagWord(filter.Tag, kindMuted, opens)
	}
	chosen := chipWord(tagMark+filter.Tag, kindChosen, opens)
	chosen.spaceBefore.kind = kindChosen
	return chosen
}

// chipWord is a text of a kind standing as a chip, opening a page: a space either side, each a run of its own that
// opens none, so a link's ground and underline keep to the text, as lipgloss draws the spaces of an underlined run
// without their reversal.
func chipWord(text string, shown kind, opens document.Page) word {
	padding := plainRun(space, shown)
	return word{runs: []run{padding, linkRun(text, shown, pageAction(opens)), padding}, spaceBefore: textSpace()}
}

// tagWords are tags as the page writes them (DESIGN.md, Tag), each tag's word of a kind, opening no page.
func tagWords(tags []string, wordKind kind) []word {
	words := make([]word, 0, len(tags))
	for _, tag := range tags {
		words = append(words, tagWord(tag, wordKind, document.PageOf(document.PageNone)))
	}
	return words
}

// tagWord is a tag as the page writes it (DESIGN.md, Tag), opening a page: its word after a faint hash, the word of a
// kind.
func tagWord(tag string, wordKind kind, opens document.Page) word {
	action := pageAction(opens)
	return word{runs: []run{linkRun(tagMark, kindFaint, action), linkRun(tag, wordKind, action)}, spaceBefore: textSpace()}
}

// tagRuns are filters on one line, each two the page's gap apart.
func tagRuns(filters []word) line {
	runs := line{}
	for index, filter := range filters {
		if index > 0 {
			runs = append(runs, gapRun(tagGap))
		}
		runs = append(runs, filter.runs...)
	}
	return runs
}

// groupOver lays out a group on a page with no names' column: its name in the gradient and how many posts it holds on
// one line over its tiles, a series' line under them.
func (layout layout) groupOver(laid laidTab, group document.Group) laidTab {
	name := append(append(line{gapRun(0)}, wordRuns(gradientWords(document.PlainText(group.Title), kindHeading))...), gapRun(waysGap))
	heading := slices.Concat(layout.continued(name, layout.words(group.Posts.Count, kindMuted), 0), layout.fill(layout.words(group.Posts.Line, kindMuted), 0))
	laid.lines = slices.Concat(laid.lines, heading, blankLines())
	tiles := layout.tiles(group.Posts.List)
	return laid.joined(tiles.lines, tiles.links, 0)
}

// groupBeside lays out a group beside its name, in the names' column of a width: the name in the titles' font, a
// series' line and how many posts it holds under it, standing in sight while the group's tiles scroll.
func (layout layout) groupBeside(laid laidTab, group document.Group, column int) laidTab {
	named, tiled := layout, layout
	named.width, tiled.width = column, layout.width-column-nameGap
	about := slices.Concat(named.fill(named.words(group.Posts.Line, kindMuted), 0), named.fill(named.words(group.Posts.Count, kindMuted), 0))
	name := stacked(named.titleRows(document.PlainText(group.Title)), about)
	first, tiles := len(laid.lines), tiled.tiles(group.Posts.List)
	laid = laid.joined(besideLines(name, column+nameGap, tiles.lines), tiles.links, column+nameGap)
	laid.groups = append(laid.groups, laidGroup{first: first, end: len(laid.lines), name: name})
	return laid
}

// tiles lays out posts as a grid of tiles: each row of tiles as tall as its tallest, the tiles sharing their edges, as
// tmux's panes share theirs. A post out is a tile a key goes to, a link; a part to come is none.
func (layout layout) tiles(posts []document.ListedPost) linkedLines {
	grid := gridOf(layout.width)
	inside := layout
	inside.width = grid.inside()
	cells := make([]gridCell, 0, len(posts))
	for _, post := range posts {
		cell := gridCell{label: layout.edgeLabel(post), words: inside.tileWordsOf(post), leads: false, opens: document.PageOf(document.PageNone)}
		if out, isOut := post.Readiness.(document.PostOut); isOut {
			cell.leads, cell.opens = true, out.Page
		}
		cells = append(cells, cell)
	}
	return grid.framed(cells)
}

// gridCell is a cell of a grid framed as tmux frames its panes, a tile of the blog's list or a pane of a post's foot:
// what is set into its top edge, its words, whether it leads somewhere, which its frame says, and the page Enter opens
// where the keys stand on it, none for a cell no key goes to.
type gridCell struct {
	label line
	words tileWords
	leads bool
	opens document.Page
}

// framed lays out cells as a grid, as many in a row as the grid has columns (framedRows).
func (grid tileGrid) framed(cells []gridCell) linkedLines {
	return grid.framedRows(slices.Collect(slices.Chunk(cells, grid.columns)))
}

// framedRows lays out rows of cells as a grid, each row as given, so a kind of cell starts a row of its own, and as
// tall as its tallest cell, the cells sharing their edges, the rows' too; each cell that opens a page a link from its
// top edge to its bottom one. A grid of no rows is no lines, not an edge alone.
func (grid tileGrid) framedRows(rows [][]gridCell) linkedLines {
	laid, above := linkedLines{lines: []line{}, links: []laidLink{}, margin: nil}, []bool{}
	if len(rows) == 0 {
		return laid
	}
	for _, row := range rows {
		labels, words, leads := make([]line, 0, len(row)), make([]tileWords, 0, len(row)), make([]bool, 0, len(row))
		for _, cell := range row {
			labels, words, leads = append(labels, cell.label), append(words, cell.words), append(leads, cell.leads)
		}
		top := len(laid.lines)
		laid.lines = append(append(laid.lines, grid.edgeLine(above, leads, labels)), grid.tileRows(words, leads)...)
		laid.links = append(laid.links, grid.cellLinks(row, top, len(laid.lines))...)
		above = leads
	}
	laid.lines = append(laid.lines, grid.edgeLine(above, nil, nil))
	return laid
}

// cellLinks are the links of a row of cells between the line of its top edge and of its bottom one, one for each cell
// that opens a page, its ground the columns between its edges.
func (grid tileGrid) cellLinks(row []gridCell, top, bottom int) []laidLink {
	links := []laidLink{}
	left := textWidth(frameDown)
	for column, cell := range row {
		if cell.opens.Kind != document.PageNone {
			columns := columnSpan{start: left, end: left + grid.widthOf(column) - textWidth(frameDown)}
			links = append(links, tileLink(cell.opens, top, bottom, columns))
		}
		left += grid.widthOf(column)
	}
	return links
}

// joined is a laid list with lines after its own, among them tiles' links laid out from the lines' top, standing a
// number of columns in from the page's left edge.
func (laid laidTab) joined(lines []line, tiles []laidLink, left int) laidTab {
	laid.links = slices.Concat(laid.links, shiftedLinks(tiles, len(laid.lines), left))
	laid.lines = append(laid.lines, lines...)
	return laid
}

// tileGrid is how the list's tiles, or a post's panes, share a width: how many stand in a row, how wide each is with
// its left edge, and how much wider the last column stands, so a row fills the width whole.
type tileGrid struct {
	columns   int
	width     int
	lastWider int
}

// gridOf is the grid of tiles over a width: as many in a row as are at least the least tile wide, their right edge
// closing the row, the room left over after it.
func gridOf(width int) tileGrid {
	room := width - textWidth(frameDown)
	columns := max(room/leastTile, 1)
	return tileGrid{columns: columns, width: room / columns, lastWider: 0}
}

// filledGrid is a grid of a number of columns sharing a width whole, the last column taking what is left over.
func filledGrid(columns, width int) tileGrid {
	room := width - textWidth(frameDown)
	return tileGrid{columns: columns, width: room / columns, lastWider: room % columns}
}

// widthOf is how wide a column of the grid stands with its left edge.
func (grid tileGrid) widthOf(column int) int {
	if column == grid.columns-1 {
		return grid.width + grid.lastWider
	}
	return grid.width
}

// inside is the room for a tile's words, its padding at each side gone.
func (grid tileGrid) inside() int {
	return grid.width - textWidth(frameDown) - sides*tilePadding
}

// tileWords are a tile's or a pane's words laid out: its title and lead at its top, and at its foot where it stands,
// after a row of room.
type tileWords struct {
	top  []line
	foot []line
}

// tileWordsOf lays out a tile's words (DESIGN.md, Tile): a post out by its title bold and its lead muted, a part to
// come by its title faint and not bold; at its foot its part and its series where its group does not name the series,
// the releases it covers, muted, on a project's page, and its tags, faint. A post out's title opens it.
func (layout layout) tileWordsOf(post document.ListedPost) tileWords {
	top := []line{}
	switch typed := post.Readiness.(type) {
	case document.PostOut:
		title := titleLines(layout.fill(textWords(document.PlainText(post.Title), kindStrong), 0), typed.Page)
		top = slices.Concat(title, layout.fill(layout.words(post.Lead, kindMuted), 0))
	case document.ComingPart:
		top = layout.fill(layout.words(post.Title, kindFaint), 0)
	}
	foot := blankLines()
	if len(post.Series) > 0 {
		series := []word{wordOf(document.PlainText(post.Part), kindStrong), wordOf(placeMark, kindFaint)}
		foot = append(foot, layout.fill(append(series, layout.words(post.Series, kindText)...), 0)...)
	}
	if ends := post.Releases.Ends(); len(ends) > 0 {
		foot = append(foot, layout.fill(textWords(strings.Join(ends, space+rangeMark+space), kindMuted), 0)...)
	}
	return tileWords{top: top, foot: append(foot, layout.fill(tagWords(post.Tags, kindFaint), 0)...)}
}

// titleLines are a tile's title's lines, opening its post's page, each one run after its indent, so the tile the keys
// stand on underlines the spaces between its words too, as the page underlines a link whole.
func titleLines(lines []line, page document.Page) []line {
	whole := make([]line, 0, len(lines))
	for _, shown := range lines {
		var text strings.Builder
		for _, piece := range shown[1:] {
			text.WriteString(piece.text)
		}
		whole = append(whole, line{shown[0], linkRun(text.String(), kindStrong, pageAction(page))})
	}
	return whole
}

// tileDay is the day a post came out as a tile sets it into its top edge, in the site's words for a day, muted.
//
//wrapper:the one look a tile's day takes, a tile's of the blog's list and a small one's under the résumé alike
func (layout layout) tileDay(day time.Time) run {
	return plainRun(layout.siteFrame.Day(day), kindMuted)
}

// edgeLabel is what a tile's top edge holds (DESIGN.md, Tile): when its post came out, in the site's words for a day,
// muted, after its part, bold, where it stands in its series' own group; for a part to come, its part and the word
// saying it comes, faint.
func (layout layout) edgeLabel(post document.ListedPost) line {
	partKind, label := kindStrong, line{}
	if _, isComing := post.Readiness.(document.ComingPart); isComing {
		partKind = kindFaint
	}
	if post.InItsSeriesGroup() {
		label = line{plainRun(document.PlainText(post.Part), partKind), plainRun(space+placeMark+space, kindFaint)}
	}
	switch typed := post.Readiness.(type) {
	case document.PostOut:
		return append(label, layout.tileDay(typed.Published))
	case document.ComingPart:
		return append(label, plainRun(document.PlainText(typed.Coming), kindFaint))
	}
	return label
}

// edgeLine is the grid's line across between a row of tiles above and one below, by whether each tile leads
// somewhere, each label of those below, where it has one, set into its top edge; each piece of it framed as the tiles
// it bounds have it.
func (grid tileGrid) edgeLine(above, below []bool, labels []line) line {
	marks, widest := junctionMarks(), max(len(above), len(below))
	edge := line{gapRun(0)}
	for point := 0; point <= widest; point++ {
		// a page narrower than a tile's two edges leaves no room across between them
		across := max(grid.widthOf(point)-textWidth(frameDown), 0)
		meeting := junction{above: point <= len(above) && len(above) > 0, below: point <= len(below) && len(below) > 0, left: point > 0, right: point < widest}
		around := frameKind(leadsAt(above, point-1), leadsAt(above, point), leadsAt(below, point-1), leadsAt(below, point))
		edge = append(edge, plainRun(marks[meeting], around))
		beside := frameKind(leadsAt(above, point), leadsAt(below, point))
		switch {
		case point == widest:
		case point < len(below) && len(labels[point]) > 0:
			inset := min(tileLabelInset, across)
			label := cutRuns(slices.Concat(line{gapRun(spaceWidth)}, labels[point], line{gapRun(spaceWidth)}), across-inset)
			rest := across - inset - runsWidth(label)
			edge = slices.Concat(edge, line{plainRun(strings.Repeat(frameAcross, inset), beside)}, label, line{plainRun(strings.Repeat(frameAcross, rest), beside)})
		default:
			edge = append(edge, plainRun(strings.Repeat(frameAcross, across), beside))
		}
	}
	return edge
}

// tileRows are a row of tiles' rows, by whether each tile leads somewhere: as many as the tallest tile's words and the
// room above and below them, each tile's foot standing on its last row of room, each edge down framed as the tiles
// beside it have it.
func (grid tileGrid) tileRows(tiles []tileWords, leads []bool) []line {
	topRows, footRows := 0, 0
	for _, tile := range tiles {
		topRows, footRows = max(topRows, len(tile.top)), max(footRows, len(tile.foot))
	}
	height := tileRowsAround + topRows + footRows + tileRowsAround
	footStart := height - tileRowsAround - footRows
	lines := make([]line, 0, height)
	for row := range height {
		shown := line{gapRun(0)}
		for column, tile := range tiles {
			cell := append(line{gapRun(tilePadding)}, tile.wordsOn(row, footStart)...)
			edge := plainRun(frameDown, frameKind(leadsAt(leads, column-1), leadsAt(leads, column)))
			shown = slices.Concat(shown, line{edge}, cell, line{gapRun(grid.widthOf(column) - textWidth(frameDown) - runsWidth(cell))})
		}
		lines = append(lines, append(shown, plainRun(frameDown, frameKind(leadsAt(leads, len(leads)-1)))))
	}
	return lines
}

// leadsAt is whether the tile at a column of a row leads somewhere; none does past the row's ends.
func leadsAt(row []bool, column int) bool {
	return column >= 0 && column < len(row) && row[column]
}

// frameKind is how a piece of a frame reads by the tiles or panes it bounds (DESIGN.md, Colour): muted where one of
// them leads somewhere, off where none does.
func frameKind(leads ...bool) kind {
	if slices.Contains(leads, true) {
		return kindMuted
	}
	return kindOff
}

// wordsOn is a tile's words on a row of it: its title and lead under the row of room at its top, its foot from the row
// it starts at; nothing on any other row.
func (tile tileWords) wordsOn(row, footStart int) line {
	switch {
	case row >= tileRowsAround && row-tileRowsAround < len(tile.top):
		return tile.top[row-tileRowsAround]
	case row >= footStart && row-footStart < len(tile.foot):
		return tile.foot[row-footStart]
	}
	return line{}
}

// paintedGroup is a group's name painted alone, to stand in sight while its tiles scroll: the lines its tiles take,
// from its first to the one past its last; its name's rows and a row of nothing, each as wide as the names' column and
// the gap after it.
type paintedGroup struct {
	first int
	end   int
	rows  []stuckLine
	blank stuckLine
}

// groupNames paints the names of the blog's list's groups alone, once, each row as wide as the names' column and its
// gap, the split of the list's lines.
func (paint paint) groupNames(groups []laidGroup, split int, frame frame) []paintedGroup {
	painted := make([]paintedGroup, 0, len(groups))
	blank := paint.stuckLineOf(line{}, 0, split, frame)
	for _, group := range groups {
		painted = append(painted, paintedGroup{first: group.first, end: group.end, rows: paint.stuckLines(group.name, 0, split, frame), blank: blank})
	}
	return painted
}

// stuckNames are, for each row of a page of a number of rows at a scroll, the name's row stuck in sight over the
// row's left part, none where none is: each group whose top has scrolled past the row a name keeps from the page's top
// keeps its name at that row, its other rows blank; where the group's tiles end above the name's last row, the name
// rises with them.
func stuckNames(groups []paintedGroup, scroll, pageRows int) []stuckLine {
	stuck := make([]stuckLine, pageRows)
	for _, group := range groups {
		nameTop := min(scroll+stuckRow, group.end-len(group.rows))
		if nameTop <= group.first {
			continue
		}
		for row := max(group.first-scroll, 0); row < min(group.end-scroll, pageRows); row++ {
			stuck[row] = group.blank
			if nameRow := scroll + row - nameTop; nameRow >= 0 && nameRow < len(group.rows) {
				stuck[row] = group.rows[nameRow]
			}
		}
	}
	return stuck
}
