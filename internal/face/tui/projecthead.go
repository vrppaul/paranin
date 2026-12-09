package tui

import (
	"slices"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/routes"
)

// projectHead lays out a project's head as the page lays it, in one column (DESIGN.md, The TUI): the name in the
// titles' font; the tagline, and what the project does; what gets it; then what tells about it.
func (layout layout) projectHead(head document.Head, kind document.HeadProject) []line {
	lines := slices.Concat(layout.heading(document.PlainText(head.Title)), layout.fill(layout.words(kind.Subtitle, kindStrong), 0), layout.fill(layout.words(head.Lead, kindText), 0))
	return stacked(stacked(lines, layout.projectGets(kind.Project)), layout.projectAbout(kind.Project))
}

// projectGets are what gets a project: the repository's owner and name, a link to it; its install, a command in a box
// under the site's word; then each other way as the manual lays it, its note on a line of its own and its command
// boxed under it.
func (layout layout) projectGets(project document.Project) []line {
	lines := layout.fill(layout.repositoryWords(project.Repository), 0)
	if install, installed := project.InstallFact(); installed {
		lines = stacked(lines, layout.commandBox(install, 0))
	}
	for _, alternative := range project.Alternatives {
		note := layout.fill(layout.words(alternative.Note, kindText), 0)
		box := layout.commandBox(document.CommandFact(project.Labels.Install, alternative.Command), 0)
		lines = stacked(lines, append(note, box...))
	}
	return lines
}

// projectAbout are what tells about a project, each under the site's word, the words in a column after the widest
// label: its parts, each whole, the faint mark between two.
func (layout layout) projectAbout(project document.Project) []line {
	about := project.About()
	labels := make([]string, 0, len(about))
	for _, told := range about {
		labels = append(labels, told.Label)
	}
	column, lines := labelColumn(labels), []line{}
	for _, told := range about {
		parts := make([][]word, 0, len(told.Parts.List))
		for _, part := range told.Parts.List {
			parts = append(parts, layout.valueWords(part))
		}
		words := markedParts(parts, kindFaint)
		lines = append(lines, layout.labelled(labelledWords{label: told.Label, words: words}, 0, column, kindMuted)...)
	}
	return lines
}

// projectEnd lays out where a project's reader goes next, after its sections, in one column (DESIGN.md, ProjectEnd),
// under a quiet rule: each series about it, its title, strong, the way to its group beside it, then its parts out on
// the blog's grid of tiles, as its group draws them; where it has others, the heading over them and the way to them
// all, then the others on the grid; then the author's mail, parted as the brief parts it, with no word over it, as the
// page draws it.
func (layout layout) projectEnd(project document.Project) []line {
	end := []line{quietRule(0, layout.width)}
	for _, series := range project.Series {
		end = stacked(end, slices.Concat(layout.endHeading(series.Title, series.All), blankLines(), layout.tiles(series.Posts).lines))
	}
	if panes := project.Others; panes != nil {
		end = stacked(end, slices.Concat(layout.endHeading(panes.Title, panes.All), blankLines(), layout.otherTiles(panes.List).lines))
	}
	return stacked(end, []line{layout.mailLine(project.Contact.Mail)})
}

// endHeading is the heading over a group at a project's end, strong, the way to all it names beside it.
func (layout layout) endHeading(title []document.Span, all document.Link) []line {
	lead := line{plainRun(document.PlainText(title), kindStrong), gapRun(headingGap)}
	return layout.continued(lead, layout.words([]document.Span{all}, kindText), 0)
}

// mailLine is the author's mail, parted as the brief parts it, a link that writes to them: at a page's end, and where
// the form's window says where a letter goes.
func (layout layout) mailLine(mail document.Mail) line {
	return mailRuns(wordRuns(layout.valueWords([]document.Span{mail.Link()})), mail)
}

// otherTiles are the other projects on the blog's grid of tiles, as many in a row as hold a tile each, sharing their
// edges as the page's panes share their lines; each its name, bold, a link to its page, its tagline muted, and what it
// is made of faint at its foot, each name whole, the faint mark between two; each tile a link a key goes to where its
// project has a page of its own.
func (layout layout) otherTiles(others []document.OtherProject) linkedLines {
	grid := gridOf(layout.width)
	inside := layout
	inside.width = grid.inside()
	cells := make([]gridCell, 0, len(others))
	for _, other := range others {
		cells = append(cells, gridCell{label: nil, words: inside.otherWords(other), leads: true, opens: other.Page})
	}
	return grid.framed(cells)
}

// otherWords are another project's words in its tile: its name, bold, a link to its page, and its tagline muted at
// its top; what it is made of, each name whole, the faint mark between two, at its foot.
func (layout layout) otherWords(other document.OtherProject) tileWords {
	name := layout.words([]document.Span{document.Link{Target: other.Page, Spans: other.Name}}, kindStrong)
	top := slices.Concat(layout.fill(name, 0), layout.fill(layout.words(other.Tagline, kindMuted), 0))
	return tileWords{top: top, foot: layout.stackFoot(other.Stack)}
}

// stackFoot is what a project is made of at its tile's foot, after a row of nothing, each name whole, the faint mark
// between two; none where the project names nothing.
func (layout layout) stackFoot(stack []string) []line {
	if len(stack) == 0 {
		return nil
	}
	return append(blankLines(), layout.fill(faintParts(document.NameParts(stack)), 0)...)
}

// faintParts are what a project is made of, each name's words and the place mark between two faint.
func faintParts(parts document.Parts) []word {
	groups := make([][]word, 0, len(parts.List))
	for _, part := range parts.List {
		words := textWords(document.PlainText(part), kindFaint)
		for index := range words {
			words[index].spaceBefore.kind = kindFaint
		}
		groups = append(groups, words)
	}
	return markedParts(groups, kindFaint)
}

// repositoryWords are a repository's owner and name, as its address names them, the path's mark between the two, each
// a piece of the link to the repository that copies its address; the address as written where it names none; none
// where there is no repository.
func (layout layout) repositoryWords(repository *document.Repository) []word {
	if repository == nil {
		return nil
	}
	written := repository.Address.URL
	link := run{text: written, kind: kindText, highlighted: false, address: layout.site.Address(repository.Address, routes.FormatChosen), copied: written, tone: 0, cites: noCitation, action: nil, linkPart: linkWord, goesOnLink: false}
	_, owner, name, parted := repository.Parts()
	if !parted {
		return []word{{runs: []run{link}, spaceBefore: textSpace()}}
	}
	return []word{
		{runs: []run{retold(link, owner, kindOwner)}, spaceBefore: textSpace()},
		{runs: []run{retold(link, document.RepositoryPathMark, kindFaint)}, spaceBefore: textSpace()},
		{runs: []run{retold(link, name, kindRepository)}, spaceBefore: textSpace()},
	}
}
