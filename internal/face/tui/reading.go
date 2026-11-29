package tui

import (
	"maps"

	"github.com/vrppaul/paranin/internal/document"
)

// reading is which page each session of the reader's shows, and where they left each page they read. Its maps are
// written only through its setters, each of which clones the map it writes, so a copy of the model never shares a
// change with another.
type reading struct {
	// sitePage is the page the site's session shows, blog what the blog's session shows, in one language, and inBlog
	// whether the blog's is the session shown
	sitePage document.Page
	blog     blogSession
	inBlog   bool
	// left is where the reader stood in each page, as they left it
	left map[document.Page]readerPlace
	// unfolded are the roles whose description the reader opened, by the page they stand on, kept till the session
	// ends
	unfolded map[document.Page]roleSet
	// viewing is the view each tab shows, by the page of the tab alone, a tab it names none of shown whole
	viewing map[document.Page]document.Page
}

// readerPlace is where a reader stood in a buffer: the tab chosen, and where they stood in each tab, by the tab's
// place.
type readerPlace struct {
	chosen    int
	positions []tabPosition
}

// blogSession is what the blog's session shows, as tmux holds a session's windows: the list its first window shows,
// by year or by series; the post read in its second, PageNone where none is; and whether the reader stands at the
// post's window.
type blogSession struct {
	list   document.Page
	post   document.Page
	atPost bool
}

// readingOf is a session's reading before the reader reads anything: the résumé in the site's session, the blog's
// list by year in the blog's, each buffer at its start.
func readingOf(buffers map[document.Page][]tab) reading {
	return reading{
		sitePage: document.PageOf(document.PageResume),
		blog:     blogSession{list: document.PageOf(document.PageBlog), post: document.PageOf(document.PageNone), atPost: false},
		inBlog:   false,
		left:     placesLeft(buffers),
		unfolded: map[document.Page]roleSet{},
		viewing:  map[document.Page]document.Page{},
	}
}

// placesLeft are where a reader stands in each buffer before they first read it: on its first tab, scrolled nowhere,
// on its first tile.
func placesLeft(buffers map[document.Page][]tab) map[document.Page]readerPlace {
	left := make(map[document.Page]readerPlace, len(buffers))
	for page, tabs := range buffers {
		left[page] = readerPlace{chosen: 0, positions: make([]tabPosition, len(tabs))}
	}
	return left
}

// withLeft is the reading with where the reader left a page.
func (reading reading) withLeft(page document.Page, place readerPlace) reading {
	reading.left = maps.Clone(reading.left)
	reading.left[page] = place
	return reading
}

// withUnfolded is the reading with the roles whose description the reader opened on a page.
func (reading reading) withUnfolded(page document.Page, roles roleSet) reading {
	reading.unfolded = maps.Clone(reading.unfolded)
	reading.unfolded[page] = roles
	return reading
}

// withViewing is the reading with a tab, by its page alone, showing a view of it, or shown whole where the view is
// PageNone.
func (reading reading) withViewing(filtered, view document.Page) reading {
	reading.viewing = maps.Clone(reading.viewing)
	delete(reading.viewing, filtered)
	if view.Kind != document.PageNone {
		reading.viewing[filtered] = view
	}
	return reading
}
