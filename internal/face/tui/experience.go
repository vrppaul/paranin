package tui

import (
	"slices"
	"strings"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
	"github.com/vrppaul/paranin/internal/routes"
)

// The experience tab's columns (DESIGN.md, The TUI): the least page width its dates', role's and technologies' columns
// stand side by side on, where the role's keeps about forty cells and the technologies' about twenty-five; the gap
// after the dates and the one before the technologies; and the shares of the room after the dates the role's column
// and the technologies' take, three fifths to two, as the page's project_text and project_side (design/tokens.yaml),
// which reach no Go
const (
	threeColumnsLeast = 90
	datesGap          = 3
	technologiesGap   = 4
	roleShare         = 3
	technologiesShare = 2
)

// The marks of a role and its dates: the career's bar beside each role in the page's margin, as the career's line
// draws a role; how a known month is written, as a reader reads it (DESIGN.md, Content); and what parts a period's
// start from its end
const (
	careerBar   = "▌"
	monthLayout = "01/2006"
	rangeMark   = "–"
)

// The room either side of the primary button's words, as the page pads a button
const buttonPadding = 2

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
	roleColumn := datesWidth + datesGap
	room := width - roleColumn - technologiesGap
	sideColumn := roleColumn + room*roleShare/(roleShare+technologiesShare) + technologiesGap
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
// too, so the bars meet as one; then its end.
func (layout layout) experience(experience document.Experience) linkedLines {
	grid := experienceGridOf(layout.width, periodWidthOf(experience.Roles))
	roles := unlinked(nil)
	for index, role := range experience.Roles {
		rows := layout.roleRows(role, grid)
		if index > 0 {
			rows = slices.Concat(blankLines(), []line{quietRule(0, layout.width)}, blankLines(), rows)
		}
		bar := marginMark{lines: lineSpan{first: 0, end: len(rows)}, text: careerBar, kind: barKind(role)}
		roles = roles.followedBy(linkedLines{lines: rows, links: nil, margin: []marginMark{bar}})
	}
	head := unlinked(layout.experienceHead(experience.Head, grid))
	return stackedLinks(stackedLinks(head, roles), unlinked(layout.experienceEnd(experience.End, grid)))
}

// barKind is the career's bar's kind beside a role: the role still held stands out, the rest stand back.
func barKind(role document.Entry) kind {
	if role.Period.GoesOn() {
		return kindCurrent
	}
	return kindPast
}

// experienceHead lays out what the experience opens with (DESIGN.md, ExperienceHead): its line, and beside it in the
// technologies' column the technologies it puts forward; on a page of one column, the line over them.
func (layout layout) experienceHead(head document.ExperienceHead, grid experienceGrid) []line {
	inSide := layout
	inSide.width = grid.sideWidth()
	technologies := inSide.usedTechnologies(head.Technologies)
	if !grid.threeColumns {
		return stacked(layout.fill(layout.words(head.Line, kindText), 0), technologies)
	}
	inLine := layout
	inLine.width = grid.sideColumn - technologiesGap
	return besideLines(inLine.fill(inLine.words(head.Line, kindText), 0), grid.sideColumn, technologies)
}

// usedTechnologies lays out the technologies an experience puts forward: each name bold, a link to the experience
// filtered by it, and how long it was used muted, in a column after the widest name.
func (layout layout) usedTechnologies(technologies []document.UsedTechnology) []line {
	names := make([]string, 0, len(technologies))
	for _, used := range technologies {
		names = append(names, used.Technology.Name)
	}
	column := labelColumn(names)
	lines := []line{}
	for _, used := range technologies {
		lead := append(line{gapRun(0)}, layout.technologyWord(used.Technology, kindStrong).runs...)
		lead = append(lead, gapRun(column-runsWidth(lead)))
		lines = append(lines, layout.continued(lead, layout.words(used.Used, kindMuted), column)...)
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
		named := slices.Concat(dates, inRole.roleName(role), inRole.fill(faintlyMarked(inRole.roleTechnologies(role)), 0))
		return stacked(named, inRole.roleBody(role))
	}
	inSide := layout
	inSide.width = grid.sideWidth()
	words := stacked(inRole.roleName(role), inRole.roleBody(role))
	return besideLines(besideLines(dates, grid.roleColumn, words), grid.sideColumn, inSide.technologiesInColumn(role))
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

// roleBody is what stands under a role's title: its points, then the line its description folds under.
func (layout layout) roleBody(role document.Entry) []line {
	return stacked(layout.points(role.Points, 0), layout.foldLine(role))
}

// foldLine is the line a role's description folds away under (DESIGN.md, Position), shut: the mark where a point has
// its dash, then the site's words naming the role's company, bold; none where the role has no description. The
// description itself stands folded away.
func (layout layout) foldLine(role document.Entry) []line {
	if len(role.Description) == 0 {
		return nil
	}
	lead := line{gapRun(0), plainRun(look.FoldShutMark, kindLookMark), gapRun(bulletHang - textWidth(look.FoldShutMark))}
	return layout.continued(lead, textWords(layout.siteWords.Fold.Shut(document.PlainText(role.Title)), kindStrong), bulletHang)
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
// it; the gap still to fill where the profile names none.
func (layout layout) roleTechnologies(role document.Entry) [][]word {
	switch technologies := role.Technologies.(type) {
	case document.NamedTechnologies:
		named := make([][]word, 0, len(technologies.List))
		for _, technology := range technologies.List {
			name := document.Link{Target: technology.View, Spans: []document.Span{document.Text{Text: technology.Name}}}
			named = append(named, layout.words([]document.Span{name}, kindText))
		}
		return named
	case document.TechnologiesToFill:
		return [][]word{faintParts([]document.Span{technologies.Gap})}
	}
	return nil
}

// technologyWord is a technology's name as one word of a kind, never broken, the link to the experience filtered by it;
// one that filters nothing leads to no page, which has no address, so it stands as its name.
func (layout layout) technologyWord(technology document.Technology, shown kind) word {
	linked := plainRun(technology.Name, shown)
	linked.address = layout.site.Address(technology.View, routes.FormatChosen)
	return word{runs: []run{linked}, spaceBefore: textSpace()}
}

// experienceEnd lays out where the experience's reader goes next (DESIGN.md, ExperienceEnd), each row under a quiet
// rule: the ways to write to the author; the projects with a page of their own, where one has; and the blog's latest
// posts, where one is out.
func (layout layout) experienceEnd(end document.ExperienceEnd, grid experienceGrid) []line {
	inParts := layout
	inParts.width = grid.partsWidth()
	rows := [][]line{layout.endRow(end.Contact.Title, nil, layout.contactParts(end, grid), grid)}
	if projects := end.Projects; projects != nil {
		rows = append(rows, layout.endRow(projects.Title, []document.Span{projects.All}, inParts.otherTiles(projects.List), grid))
	}
	if blog := end.Blog; blog != nil {
		rows = append(rows, layout.endRow(blog.Latest.Title, []document.Span{blog.Latest.All}, inParts.endPosts(*blog), grid))
	}
	lines := []line{}
	for _, row := range rows {
		lines = stacked(lines, stacked([]line{quietRule(0, layout.width)}, row))
	}
	return lines
}

// endRow is a row of the experience's end: its name bold and the way to more under it, in the dates' column beside
// its parts on a page of three columns, over them on one of one.
func (layout layout) endRow(name, way []document.Span, parts []line, grid experienceGrid) []line {
	named := layout
	if grid.threeColumns {
		named.width = grid.datesWidth
	}
	head := slices.Concat(named.fill(named.words(name, kindStrong), 0), named.fill(named.words(way, kindText), 0))
	if !grid.threeColumns {
		return stacked(head, parts)
	}
	return besideLines(head, grid.roleColumn, parts)
}

// contactParts are the end's ways to write to the author: the mail, as a project's end writes it, the author's
// profiles under it, the place mark faint between two; and the primary button, level with the mail in the
// technologies' column, under them on a page of one column.
func (layout layout) contactParts(end document.ExperienceEnd, grid experienceGrid) []line {
	mail := []line{mailRuns(wordRuns(layout.valueWords([]document.Span{end.Contact.MailLink()})), end.Contact.Mail)}
	profiles := make([][]word, 0, len(end.Profiles))
	for _, profile := range end.Profiles {
		profiles = append(profiles, layout.words([]document.Span{profile}, kindText))
	}
	inRole := layout
	inRole.width = grid.roleWidth()
	reached := slices.Concat(mail, inRole.fill(faintlyMarked(profiles), 0))
	button := []line{buttonLine(layout.siteWords.WriteTo)}
	if !grid.threeColumns {
		return stacked(reached, button)
	}
	return besideLines(reached, grid.sideColumn-grid.roleColumn, button)
}

// buttonLine is the primary button, its words padded either side. It does nothing yet: it waits for :hire, which
// writes to the author.
func buttonLine(words string) line {
	padding := strings.Repeat(space, buttonPadding)
	return line{gapRun(0), plainRun(padding+words+padding, kindButton)}
}

// endPosts are the blog's latest posts at the experience's end: the line the author gives them, muted, over their
// small tiles, a place for each the blog names at most side by side where the row has room for each, one under
// another where not.
func (layout layout) endPosts(blog document.EndBlog) []line {
	columns := oneUnderAnother
	if smallTilesAcross(layout.width) {
		columns = look.LatestPosts
	}
	return stacked(layout.fill(layout.words(blog.Line, kindMuted), 0), layout.smallTiles(blog.Latest.Posts, filledGrid(columns, layout.width)).lines)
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
		return typed.Start.Format(monthLayout)
	case document.CurrentMonth:
		return typed.Text
	}
	return ""
}
