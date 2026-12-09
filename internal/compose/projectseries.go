package compose

import (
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
	tile.Tags, tile.Releases = nil, releaseRangeOf(post.Releases)
	return document.ListedPost{Readiness: postOut(post), PostTile: tile}
}

// releaseRangeOf is the range of the releases a post covers, in the order they came out: from the first to the last,
// the first alone where it covers one, since the content names each release once; none where it covers none.
func releaseRangeOf(releases []string) document.ReleaseRange {
	if len(releases) == 0 {
		return document.NoReleases()
	}
	first, last := releases[0], releases[len(releases)-1]
	if last == first {
		last = ""
	}
	return document.ReleaseRange{First: first, Last: last}
}
