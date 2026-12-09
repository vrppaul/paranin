package compose

import (
	"slices"
	"strconv"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
)

// projectSeries are the series about a project with a part out, in their names' order, as the project's page shows
// each at its end (DESIGN.md, ProjectEnd): its title, the way to its group on the list by series by how many parts the
// group holds, and its parts out, newest first.
func (read blog) projectSeries(project string) []document.ProjectSeries {
	about := []document.ProjectSeries{}
	for _, series := range read.series {
		out := read.partsOut(series)
		if series.Project != project || len(out) == 0 {
			continue
		}
		parts, group := read.partsOf(series, read.audience.lists), read.seriesGroup(series)
		posts := make([]document.ListedPost, 0, len(out))
		for _, post := range out {
			posts = append(posts, read.partOnProjectPage(post, partNumber(partIndex(parts, post.Slug)), group))
		}
		all := document.Link{Target: group, Spans: textSpans(read.words.PartsInBlog.Of(len(parts)))}
		about = append(about, document.ProjectSeries{Title: textSpans(series.Title), All: all, Posts: posts})
	}
	return about
}

// partOnProjectPage is a part out of a series about a project as the project's page shows it: the tile its series' own
// group gives it, its part set into its edge, with the releases it covers where that tile has its tags, since the
// project's reader comes for what changed in the project.
func (read blog) partOnProjectPage(post content.Post, number int, group document.Anchor) document.ListedPost {
	tile := postTile(post)
	tile.Part, tile.SeriesGroup = textSpans(read.words.Part.Fill(strconv.Itoa(number))), group
	tile.Tags, tile.Releases = nil, releaseEnds(post.Releases)
	return document.ListedPost{Readiness: postOut(post), PostTile: tile}
}

// releaseEnds are the first and the last of the releases a post covers, or the one it covers, which a face joins as a
// range; none where it covers none.
func releaseEnds(releases []string) []string {
	if len(releases) <= 1 {
		return slices.Clone(releases)
	}
	return []string{releases[0], releases[len(releases)-1]}
}
