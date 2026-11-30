package text

import (
	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/words"
)

// singleVersion is the count of versions of a post that has no other to lead to.
const singleVersion = 1

// linkSection is a run of links a post's text ends with: the site's words over it, then each entry as spans, a link
// among them. Both text faces write it, each in its own format.
type linkSection struct {
	heading string
	entries [][]document.Span
}

// postLinkSections are the sections of links a post's page and the TUI draw after its body, in the order the page
// draws them: the posts beside it, which in a series are its parts, where it is discussed, and, on its current
// version, its other versions. An older version leads to the newer alone, in its head's note. A section with no entry
// is left out.
func postLinkSections(head document.Head, siteWords words.Words) []linkSection {
	post, isPost := head.Kind.(document.HeadPost)
	if !isPost {
		return nil
	}
	sections := []linkSection{
		{heading: besideHeading(post.Place, siteWords), entries: neighbourEntries(post.Place, siteWords)},
		{heading: siteWords.Discuss, entries: discussionEntries(post.Place.Discussions)},
		{heading: siteWords.Versions, entries: versionEntries(post.Version, siteWords)},
	}
	return sectionsWithEntries(sections)
}

// sectionsWithEntries are the sections that hold an entry, in their order.
func sectionsWithEntries(sections []linkSection) []linkSection {
	kept := make([]linkSection, 0, len(sections))
	for _, section := range sections {
		if len(section.entries) > 0 {
			kept = append(kept, section)
		}
	}
	return kept
}

// besideHeading is the heading over the posts beside a post: in a series the series' other parts, else the blog's other
// posts.
func besideHeading(place document.PostPlace, siteWords words.Words) string {
	if series := place.Series; series != nil {
		return siteWords.OtherParts.Fill(document.PlainText(series.Title))
	}
	return siteWords.OtherPosts
}

// neighbourEntries are the posts before and after a post, each by the name of its side, or its part's number in a
// series, then a link to it; a part to come by its title and the site's word saying it comes. A side with no post is
// left out.
func neighbourEntries(place document.PostPlace, siteWords words.Words) [][]document.Span {
	panes := compose.Panes(siteWords).Posts
	if place.Series != nil {
		panes = compose.Panes(siteWords).Parts
	}
	entries := [][]document.Span{}
	if before := place.Neighbours.Before; before != nil {
		entries = append(entries, neighbourEntry(siteWords, panes.Before, *before))
	}
	if after := place.Neighbours.After; after != nil {
		entries = append(entries, neighbourEntry(siteWords, panes.After, *after))
	}
	return entries
}

// neighbourEntry is a neighbour as an entry: the name of its side, then a link to it, or for a part to come its title
// and the word saying it comes.
func neighbourEntry(siteWords words.Words, side compose.SideWords, neighbour document.Neighbour) []document.Span {
	name := document.Text{Text: compose.PaneName(siteWords, side, &neighbour) + labelEnd}
	if neighbour.Page.Kind == document.PageNone {
		soon := document.Text{Text: space + compose.PartState(siteWords, document.PartToCome)}
		return append(append([]document.Span{name}, neighbour.Title...), soon)
	}
	return []document.Span{name, document.Link{Target: neighbour.Page, Spans: neighbour.Title}}
}

// discussionEntries are the places a post is discussed, each a link by its site's name.
func discussionEntries(discussions []document.Link) [][]document.Span {
	entries := make([][]document.Span, 0, len(discussions))
	for _, discussion := range discussions {
		entries = append(entries, []document.Span{discussion})
	}
	return entries
}

// versionEntries are the versions of a post whose current version is read, each by its day, a link to it where it is
// not the one read, then where it stands; none for a post of one version, an older version, which leads to the newer
// in its head, or a draft.
func versionEntries(read document.Version, siteWords words.Words) [][]document.Span {
	out, isOut := read.(document.VersionOut)
	if !isOut || len(out.Versions) <= singleVersion {
		return nil
	}
	entries := make([][]document.Span, 0, len(out.Versions))
	for _, version := range out.Versions {
		day := []document.Span{document.Text{Text: dayText(version.Day)}}
		entry := day
		if !version.Read {
			entry = []document.Span{document.Link{Target: version.Page, Spans: day}}
		}
		if state := compose.VersionState(siteWords, version); state != "" {
			entry = append(entry, document.Text{Text: space + state})
		}
		entries = append(entries, entry)
	}
	return entries
}
