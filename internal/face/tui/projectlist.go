package tui

import (
	"slices"

	"github.com/vrppaul/paranin/internal/document"
)

// projectTiles lays out the author's projects as the TUI draws them (DESIGN.md, The TUI): their line; the featured
// projects on the blog's grid of tiles, each a link to its page a key goes to; the auxiliary ones in rows of their own
// under them, the edge between shared; then each one told in words.
func (layout layout) projectTiles(list document.ProjectList) linkedLines {
	listLine := linkedLines{lines: layout.fill(layout.words(list.Line, kindText), 0), links: nil}
	told := linkedLines{lines: layout.toldProjects(list.Told), links: nil}
	return stackedLinks(stackedLinks(listLine, layout.projectGrid(list)), told)
}

// projectGrid lays out the featured and the auxiliary projects on the blog's grid of tiles, as many in a row as hold a
// tile each, the auxiliary ones starting a row of their own: each featured tile opens its project's page; an auxiliary
// one leads out of the TUI, to its repository, which only the terminal follows, so it opens none.
func (layout layout) projectGrid(list document.ProjectList) linkedLines {
	grid := gridOf(layout.width)
	inside := layout
	inside.width = grid.inside()
	featured := make([]gridCell, 0, len(list.Featured))
	for _, project := range list.Featured {
		featured = append(featured, gridCell{label: nil, words: inside.featuredWords(project), leads: true, opens: project.Page})
	}
	auxiliary := make([]gridCell, 0, len(list.Auxiliary))
	for _, project := range list.Auxiliary {
		words := tileWords{top: inside.projectNameLines(project.Repository, project.Name, project.Tagline), foot: nil}
		auxiliary = append(auxiliary, gridCell{label: nil, words: words, leads: true, opens: document.PageOf(document.PageNone)})
	}
	rows := slices.Concat(slices.Collect(slices.Chunk(featured, grid.columns)), slices.Collect(slices.Chunk(auxiliary, grid.columns)))
	return grid.framedRows(rows)
}

// featuredWords are a featured project's words in its tile: its name and its line, a row of nothing, its description
// muted; at its foot what it is made of, as another project's tile at a project's end.
func (layout layout) featuredWords(project document.FeaturedProject) tileWords {
	top := stacked(layout.projectNameLines(project.Page, project.Name, project.Tagline), layout.fill(layout.words(project.Description, kindMuted), 0))
	return tileWords{top: top, foot: layout.stackFoot(project.Stack)}
}

// projectNameLines are a project's name, bold, a link to where it leads, and its line right under it, as each tile of
// the projects tab opens.
func (layout layout) projectNameLines(target document.Target, name, tagline []document.Span) []line {
	linked := layout.words([]document.Span{document.Link{Target: target, Spans: name}}, kindStrong)
	return slices.Concat(layout.fill(linked, 0), layout.fill(layout.words(tagline, kindText), 0))
}

// toldProjects lays out the projects told in words alone, under the quiet rule the page sets them under: each its
// name, strong, its line, and its description, muted, a row of nothing between two; none where none is.
func (layout layout) toldProjects(told []document.ToldProject) []line {
	if len(told) == 0 {
		return nil
	}
	lines := []line{quietRule(0, layout.width)}
	for _, project := range told {
		projectLines := slices.Concat(
			layout.fill(layout.words(project.Name, kindStrong), 0),
			layout.fill(layout.words(project.Tagline, kindText), 0),
			layout.fill(layout.words(project.Description, kindMuted), 0),
		)
		lines = stacked(lines, projectLines)
	}
	return lines
}
