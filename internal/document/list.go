package document

import "time"

// Posts are the posts a group of the blog's list holds, the group a section of the list under its name (D25): what
// a series' group is about, none for a year's or the posts in no series; how many it holds, in the site's words; and
// each post, in the list's order.
type Posts struct {
	Line  []Span
	Count []Span
	List  []ListedPost
}

// ListedPost is a post as the blog's list names it: whether it is out or still to come, and what its tile says.
type ListedPost struct {
	Readiness Readiness
	PostTile
}

// LatestPost is a post out as the blog's latest name it: when it came out and its page, and what its tile says.
type LatestPost struct {
	Out PostOut
	PostTile
}

// PostTile is what a post's tile says of it (DESIGN.md, Tile).
type PostTile struct {
	Title []Span
	// Lead is none for a part to come
	Lead []Span
	// Part is its place in its series, in the site's words: "part 6"; none outside a series
	Part []Span
	// Series is its series' title where the group it stands in is no series' own; none in its series' group or
	// outside a series
	Series []Span
	// SeriesGroup is its series' group on the list by series (DESIGN.md, Tile); the zero anchor outside a series
	SeriesGroup Anchor
	Tags        []string
	// Releases are the releases of its project the post covers, where the tile stands on the project's page; none
	// elsewhere
	Releases ReleaseRange
}

// ReleaseRange is the releases of a project a post covers, from the first to the last; the last is empty where it
// covers one release, and the zero range, NoReleases, is none.
type ReleaseRange struct {
	First string
	Last  string
}

// NoReleases is the range of a post that covers no release.
//
//wrapper:names the zero range as none, which a tile off a project's page holds
func NoReleases() ReleaseRange {
	return ReleaseRange{First: "", Last: ""}
}

// Ends are the range's releases a face writes, the first alone or the first and the last, which it joins as a range;
// none where the range is none.
func (covered ReleaseRange) Ends() []string {
	switch {
	case covered.First == "":
		return nil
	case covered.Last == "":
		return []string{covered.First}
	}
	return []string{covered.First, covered.Last}
}

// Group is a group of the blog's list: its title, what a place reaches it by, a series' name and none for another
// group, and the posts it holds.
type Group struct {
	Title []Span
	Name  string
	Posts Posts
}

// GroupOf is a block of the blog's list as a group, where it is one: a section holding the posts it names alone.
func GroupOf(block Block) (Group, bool) {
	section, isSection := block.(Section)
	if !isSection || len(section.Blocks) != 1 {
		return Group{Title: nil, Name: "", Posts: Posts{Line: nil, Count: nil, List: nil}}, false
	}
	posts, isPosts := section.Blocks[0].(Posts)
	return Group{Title: section.Title, Name: section.Name, Posts: posts}, isPosts
}

// Filter is a tag a head offers to filter the blog's list by (DESIGN.md, Tag and BlogHead), in the order a face shows
// them: the tag, which a face writes after its hash; where it leads, the list it filters, or the whole list where it
// is the filter shown, none where it leads nowhere, as a tag of a post the lists name nowhere; whether it is the
// filter the list shown is filtered by, which a face shows reversed; and then what names it to a screen reader, in the
// site's words, as the way to the whole list, empty elsewhere.
type Filter struct {
	Tag     string
	Page    Page
	Current bool
	WayOut  string
}

// InItsSeriesGroup is whether a post stands in its own series' group, which names the series, so its part alone says
// where it stands, set into its tile's top edge.
func (tile PostTile) InItsSeriesGroup() bool {
	return len(tile.Part) > 0 && len(tile.Series) == 0
}

// Readiness is whether a post the list names is out, to read at its page, or a part of a series still to come.
//
//sumtype:decl
type Readiness interface {
	readiness()
}

// PostOut is a post out: its page, and when it came out, in the zone it was written in.
type PostOut struct {
	Page      Page
	Published time.Time
}

// ComingPart is a part of a series not out yet, which has no page: the site's word saying it comes, where a post out
// stands by its day.
type ComingPart struct {
	Coming []Span
}

func (Posts) block()          {}
func (PostOut) readiness()    {}
func (ComingPart) readiness() {}
