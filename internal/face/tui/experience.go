package tui

import (
	"maps"
	"slices"
	"strings"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// The experience tab's columns (DESIGN.md, The TUI): the least page width its dates', role's and technologies' columns
// stand side by side on, where the role's keeps about forty cells and the technologies' about twenty-five; and the gap
// before the technologies, the page's three rows of air, row_3, which a terminal lays in about four cells. The gap
// after the dates and the shares of the room after them are the page's, cell_3, project_text and project_side.
const (
	threeColumnsLeast = 90
	technologiesGap   = 4
)

// What parts a period's start from its end
const rangeMark = "–"

// experienceGrid is where the experience's columns stand on a page of a width: whether the page holds the three, how
// wide the dates' column stands, and the columns the role's words and the technologies start at, the role's ending a
// gap before the technologies'; on a page of one column both start at its left edge.
type experienceGrid struct {
	width        int
	threeColumns bool
	datesWidth   int
	roleColumn   int
	sideColumn   int
}

// experienceGridOf is the experience's grid on a page of a width, its dates as wide as the widest.
func experienceGridOf(width, datesWidth int) experienceGrid {
	if width < threeColumnsLeast {
		return experienceGrid{width: width, threeColumns: false, datesWidth: datesWidth, roleColumn: 0, sideColumn: 0}
	}
	roleColumn := datesWidth + look.Cell3
	room := width - roleColumn - technologiesGap
	sideColumn := roleColumn + room*look.ProjectText/(look.ProjectText+look.ProjectSide) + technologiesGap
	return experienceGrid{width: width, threeColumns: true, datesWidth: datesWidth, roleColumn: roleColumn, sideColumn: sideColumn}
}

// roleWidth is how wide the role's column stands: to the gap before the technologies', or the page's width.
func (grid experienceGrid) roleWidth() int {
	if !grid.threeColumns {
		return grid.width
	}
	return grid.sideColumn - technologiesGap - grid.roleColumn
}

// sideWidth is how wide the technologies' column stands, to the page's edge.
func (grid experienceGrid) sideWidth() int {
	return grid.width - grid.sideColumn
}

// partsWidth is how wide a row of the end stands beside its name: from the role's column to the page's edge.
func (grid experienceGrid) partsWidth() int {
	return grid.width - grid.roleColumn
}

// experience lays out the experience as the page's (DESIGN.md, The TUI): its head; its roles, parted by a quiet rule
// with a row of nothing either side, the career's bar beside each in the page's margin, the rows between two roles
// too, so the bars meet as one, a role a view leaves out standing whole, set apart; then its end. The head's links and
// each role's are the keys' stops, in reading order.
func (layout layout) experience(experience document.Experience) linkedLines {
	grid := experienceGridOf(layout.width, periodWidthOf(experience.Roles))
	roles := unlinked(nil)
	for index, role := range experience.Roles {
		rows := layout.roleRows(role, grid)
		if role.FilteredOut {
			rows = filteredOutLines(rows)
		}
		if index > 0 {
			rows = slices.Concat(blankLines(), []line{quietRule(0, layout.width)}, blankLines(), rows)
		}
		bar := marginMark{lines: lineSpan{first: 0, end: len(rows)}, text: barMark, kind: barKind(role)}
		roles = roles.followedBy(linkedLines{lines: rows, links: wordLinks(rows), margin: []marginMark{bar}})
	}
	headLines := layout.experienceHead(experience.Head, grid)
	head := wordLinked(headLines)
	return stackedLinks(stackedLinks(head, roles), layout.experienceEnd(experience.End, grid))
}

// barKind is the career's bar's kind beside a role: the role still held stands out, the rest stand back.
func barKind(role document.Entry) kind {
	if role.Period.GoesOn() {
		return kindCurrent
	}
	return kindPast
}

// experienceHead lays out what the experience opens with (DESIGN.md, ExperienceHead): its line, held to the measure,
// and beside it in the technologies' column the technologies it puts forward, the way back to every role under them on
// a view filtered by one; on a page of one column, the line over them.
func (layout layout) experienceHead(head document.ExperienceHead, grid experienceGrid) []line {
	inSide := layout
	inSide.width = grid.sideWidth()
	technologies := inSide.headTechnologies(head.Technologies)
	if allRoles := head.AllRoles; allRoles != nil {
		technologies = stacked(technologies, inSide.fill(inSide.words([]document.Span{*allRoles}, kindText), 0))
	}
	room := layout.width
	if grid.threeColumns {
		room = grid.sideColumn - technologiesGap
	}
	inLine := layout
	inLine.width = min(room, look.Measure)
	headLine := inLine.fill(inLine.words(head.Line, kindText), 0)
	if !grid.threeColumns {
		return stacked(headLine, technologies)
	}
	return besideLines(headLine, grid.sideColumn, technologies)
}

// headTechnologies lays out the technologies an experience puts forward, one a line: each name bold, a link to the
// experience filtered by it, a long name going on under itself.
func (layout layout) headTechnologies(technologies []document.Technology) []line {
	lines := []line{}
	for _, technology := range technologies {
		lines = append(lines, layout.fill(layout.technologyWords(technology, kindStrong, kindFilterStrong), 0)...)
	}
	return lines
}

// roleRows are a role's rows (DESIGN.md, Position): on a page of three columns its dates, its words and its
// technologies side by side, their tops level; on one of one column the dates over the company and the title, the
// technologies in a row under them, then the points and the fold.
func (layout layout) roleRows(role document.Entry, grid experienceGrid) []line {
	dates := []line{{gapRun(0), plainRun(periodText(role.Period), datesKind(role))}}
	inRole := layout
	inRole.width = grid.roleWidth()
	if !grid.threeColumns {
		named := slices.Concat(dates, inRole.roleName(role), inRole.fill(markedParts(inRole.roleTechnologies(role), kindFaint), 0))
		return stacked(named, inRole.roleBody(role))
	}
	inSide := layout
	inSide.width = grid.sideWidth()
	words := stacked(inRole.roleName(role), inRole.roleBody(role))
	return besideLines(besideLines(dates, grid.roleColumn, words), grid.sideColumn, inSide.technologiesInColumn(role))
}

// filteredOutLines are a role's lines as a view that leaves the role out shows them: every run of them of the kind
// that says so, its highlights cleared, as the page clears them.
func filteredOutLines(lines []line) []line {
	filteredOut := make([]line, 0, len(lines))
	for _, shown := range lines {
		runs := slices.Clone(shown)
		for index := range runs {
			runs[index].kind, runs[index].highlighted = kindFilteredOut, false
		}
		filteredOut = append(filteredOut, runs)
	}
	return filteredOut
}

// datesKind is how a role's dates read (DESIGN.md, Entry): the role still held's bold, an ended one's muted.
func datesKind(role document.Entry) kind {
	if role.Period.GoesOn() {
		return kindStrong
	}
	return kindMuted
}

// roleName is the role's company, bold, and its title under it, muted.
func (layout layout) roleName(role document.Entry) []line {
	return slices.Concat(layout.fill(layout.words(role.Title, kindStrong), 0), layout.fill(layout.words(role.Subtitle, kindMuted), 0))
}

// roleBody is what stands under a role's title: its points, then, where it has a description, the line it folds
// under and the description under that line while it stands open.
func (layout layout) roleBody(role document.Entry) []line {
	points := layout.points(role.Points, 0)
	if len(role.Description) == 0 {
		return points
	}
	return stacked(stacked(points, layout.foldLine(role)), layout.description(role))
}

// foldLine is the line a role's description folds under (DESIGN.md, Position), a link that opens or shuts it.
func (layout layout) foldLine(role document.Entry) []line {
	key := roleKeyOf(role)
	mark, words := look.FoldShutMark, layout.siteFrame.Words.ReadMore.Fill(key.company)
	if layout.unfolded[key] {
		mark, words = look.FoldOpenMark, layout.siteFrame.Words.Hide
	}
	return layout.toggleLine(togglingFold{fold: key}, mark, words)
}

// toggleLine is the line a fold opens or shuts by: its mark, then its words, bold, one link that does what the toggle
// says, going on under itself in from the words.
func (layout layout) toggleLine(toggle togglingFold, mark, words string) []line {
	lead := line{gapRun(0), linkRun(mark, kindFoldMark, toggle), linkRun(strings.Repeat(space, bulletHang-textWidth(mark)), kindText, toggle)}
	return layout.continued(lead, layout.formWords([]document.Span{document.Text{Text: words}}, linkRun("", kindStrong, toggle)), bulletHang)
}

// description is a role's description while the reader holds it open, standing in from the fold's mark as the
// points' text does, held to the measure, its paragraphs a row apart; none while it stands folded.
func (layout layout) description(role document.Entry) []line {
	if !layout.unfolded[roleKeyOf(role)] {
		return nil
	}
	measured := layout
	measured.width = min(layout.width, bulletHang+look.Measure)
	lines := []line{}
	for _, passage := range role.Description {
		lines = stacked(lines, measured.fill(measured.words(passage.Spans, kindText), bulletHang))
	}
	return lines
}

// foldKey is a fold by what it is, which it is known by across layouts and the session: a role's, or a quote's.
//
//sumtype:decl
type foldKey interface {
	foldKey()
}

// roleKey is a role by what it is, its company and the month it started.
type roleKey struct {
	company string
	start   document.KnownMonth
}

// roleKeyOf is a role's key.
func roleKeyOf(role document.Entry) roleKey {
	return roleKey{company: document.PlainText(role.Title), start: role.Period.Start}
}

// quoteKey is a quote that folds by its place: how many quotes that fold stand before it in its post, counting from
// one.
type quoteKey struct {
	place int
}

func (roleKey) foldKey()  {}
func (quoteKey) foldKey() {}

// foldSet is the folds the reader opened on a page; a fold it holds none of stands folded.
type foldSet map[foldKey]bool

// toggled is the set with a fold opened where it stood folded and folded where it stood open, the set it was left as
// it is.
func (folds foldSet) toggled(fold foldKey) foldSet {
	toggled := maps.Clone(folds)
	if toggled == nil {
		toggled = foldSet{}
	}
	if toggled[fold] {
		delete(toggled, fold)
		return toggled
	}
	toggled[fold] = true
	return toggled
}

// holdsExperience is whether blocks hold the experience, whose tab opens at its top.
func holdsExperience(blocks []document.Block) bool {
	for _, block := range blocks {
		if _, isExperience := block.(document.Experience); isExperience {
			return true
		}
	}
	return false
}

// technologiesInColumn are what a role worked with, one a line, a long name going on under itself.
func (layout layout) technologiesInColumn(role document.Entry) []line {
	lines := []line{}
	for _, technology := range layout.roleTechnologies(role) {
		lines = append(lines, layout.fill(technology, 0)...)
	}
	return lines
}

// roleTechnologies are what a role worked with, each technology its name's words, a link to the experience filtered by
// it; none where the profile names none.
func (layout layout) roleTechnologies(role document.Entry) [][]word {
	named := make([][]word, 0, len(role.Technologies))
	for _, technology := range role.Technologies {
		named = append(named, layout.technologyWords(technology, kindText, kindFilter))
	}
	return named
}

// technologyWords are a technology's name as words of a kind, a link to the experience filtered by it, in the head and
// beside a role alike, the one a view is filtered by of the filter's kind there; one that filters nothing leads to no
// page, which has no address, so it stands as its name.
func (layout layout) technologyWords(technology document.Technology, shown, filtered kind) []word {
	if technology.Current {
		shown = filtered
	}
	name := document.Link{Target: technology.View, Spans: []document.Span{document.Text{Text: technology.Name}}}
	return layout.words([]document.Span{name}, shown)
}

// experienceEnd lays out where the experience's reader goes next (DESIGN.md, ExperienceEnd), each row under a quiet
// rule: the ways to write to the author; the projects with a page of their own, where one has; and the blog's latest
// posts, where one is out. An experience with no end lays out nothing after its roles. The keys stop at each link of
// it in reading order: the primary button, the way to the projects and each project's tile, the way to the blog's list
// and each post's tile.
func (layout layout) experienceEnd(end *document.ExperienceEnd, grid experienceGrid) linkedLines {
	if end == nil {
		return unlinked(nil)
	}
	inParts := layout
	inParts.width = grid.partsWidth()
	rule := unlinked([]line{quietRule(0, layout.width)})
	ended := stackedLinks(rule, layout.endRow(end.Contact.Title, nil, layout.contactParts(*end, grid), grid))
	if projects := end.Projects; projects != nil {
		row := layout.endRow(projects.Title, []document.Span{projects.All}, inParts.otherTiles(projects.List), grid)
		ended = stackedLinks(ended, stackedLinks(rule, row))
	}
	if blog := end.Blog; blog != nil {
		row := layout.endRow(blog.Latest.Title, []document.Span{blog.Latest.All}, inParts.endPosts(*blog), grid)
		ended = stackedLinks(ended, stackedLinks(rule, row))
	}
	return ended
}

// endRow is a row of the experience's end: its name bold and the way to more under it, in the dates' column beside
// its parts on a page of three columns, over them on one of one; its way to more a link before its parts' links.
func (layout layout) endRow(name, way []document.Span, parts linkedLines, grid experienceGrid) linkedLines {
	named := layout
	if grid.threeColumns {
		named.width = grid.datesWidth
	}
	head := wordLinked(slices.Concat(named.fill(named.words(name, kindStrong), 0), named.fill(named.words(way, kindText), 0)))
	if !grid.threeColumns {
		return stackedLinks(head, parts)
	}
	return besideLinks(head, grid.roleColumn, parts)
}

// contactParts are the end's ways to write to the author: the mail, as a project's end writes it, the ways after it
// under it, the CV and the profiles, the place mark faint between two; and the primary button, level with the mail in
// the technologies' column, under them on a page of one column; the button the one link the keys stop at, with any way
// that leads inside the TUI.
func (layout layout) contactParts(end document.ExperienceEnd, grid experienceGrid) linkedLines {
	mail := []line{layout.mailLine(end.Contact.Mail)}
	inRole := layout
	inRole.width = grid.roleWidth()
	reached := wordLinked(slices.Concat(mail, inRole.wayLines(end.Ways)))
	button := wordLinked([]line{buttonLine(layout.siteFrame.Words.WriteTo)})
	if !grid.threeColumns {
		return stackedLinks(reached, button)
	}
	return besideLinks(reached, grid.sideColumn-grid.roleColumn, button)
}

// wayLines are the ways to the author after the mail, each a link by its words, the place mark faint between two, as
// the first screen and the experience's end write them (DESIGN.md, Pages and ExperienceEnd).
func (layout layout) wayLines(ways []document.Link) []line {
	parts := make([][]word, 0, len(ways))
	for _, way := range ways {
		parts = append(parts, layout.words([]document.Span{way}, kindText))
	}
	return layout.fill(markedParts(parts, kindFaint), 0)
}

// buttonLine is the primary button, a link that opens the form as :hire does (DESIGN.md, The TUI).
func buttonLine(words string) line {
	button := buttonRun(words, kindButton)
	button.action = openingForm{}
	return line{gapRun(0), button}
}

// buttonRun is a button's words of a kind, padded either side as the page pads a regular control.
func buttonRun(words string, shown kind) run {
	padding := strings.Repeat(space, look.Cell2)
	return plainRun(padding+words+padding, shown)
}

// endPosts are the blog's latest posts at the experience's end: the line the author gives them, muted, over their
// tiles as the blog's list draws them, whole, each a link to its post.
func (layout layout) endPosts(blog document.EndBlog) linkedLines {
	return stackedLinks(unlinked(layout.fill(layout.words(blog.Line, kindMuted), 0)), layout.tiles(blog.Latest.Listed()))
}

// periodWidthOf is how wide the widest period of roles is.
func periodWidthOf(roles []document.Entry) int {
	width := 0
	for _, role := range roles {
		width = max(width, textWidth(periodText(role.Period)))
	}
	return width
}

// periodText writes a period: its start and its end, a known month as its number and its year.
func periodText(period document.Period) string {
	return monthText(period.Start) + space + rangeMark + space + monthText(period.End)
}

func monthText(month document.Month) string {
	switch typed := month.(type) {
	case document.KnownMonth:
		return typed.Start.Format(document.MonthLayout)
	case document.CurrentMonth:
		return typed.Text
	}
	return ""
}
