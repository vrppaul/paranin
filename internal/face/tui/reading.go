package tui

import (
	"maps"
	"time"

	"github.com/vrppaul/paranin/internal/document"
)

// reading is which page each session of the reader's shows, and where they left each page they read, on the day they
// read. Its maps are written only through its setters, each of which clones the map it writes, so a copy of the model
// never shares a change with another.
type reading struct {
	// today is the day the session opened, which a role still held runs to on the career's line
	today time.Time
	// sitePage is the page the site's session shows, blog what the blog's session shows, in one language, and inBlog
	// whether the blog's is the session shown
	sitePage document.Page
	blog     blogSession
	inBlog   bool
	// left is where the reader stood in each page not shown, as they left it: put back as a page leaves the screen and
	// taken out as it comes back, so the screen alone says where they stand in a page shown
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
// by year or by series, and the post read in its second, PageNone where none is. atPost is whether the reader left
// the session at the post's window, written as it leaves the screen and read only while it is not shown, since the
// screen's chosen tab says it while it is.
type blogSession struct {
	list   document.Page
	post   document.Page
	atPost bool
}

// openingReading is a session's reading on a day before the reader reads anything: the résumé in the site's session,
// the blog's list by year in the blog's, no page left yet.
func openingReading(today time.Time) reading {
	return reading{
		today:    today,
		sitePage: document.PageOf(document.PageResume),
		blog:     blogSession{list: document.PageOf(document.PageBlog), post: document.PageOf(document.PageNone), atPost: false},
		inBlog:   false,
		left:     map[document.Page]readerPlace{},
		unfolded: map[document.Page]roleSet{},
		viewing:  map[document.Page]document.Page{},
	}
}

// placeIn is where the reader left a page of so many tabs, or, where they never left it, where they stand before
// they first read it.
func (reading reading) placeIn(page document.Page, tabCount int) readerPlace {
	if place, left := reading.left[page]; left {
		return place
	}
	return unreadPlace(tabCount)
}

// unreadPlace is where a reader stands in a page of so many tabs before they read it: on its first tab, scrolled
// nowhere, on its first tile.
func unreadPlace(tabCount int) readerPlace {
	return readerPlace{chosen: 0, positions: make([]tabPosition, tabCount)}
}

// withLeft is the reading with where the reader left a page as it leaves the screen.
func (reading reading) withLeft(page document.Page, place readerPlace) reading {
	reading.left = maps.Clone(reading.left)
	reading.left[page] = place
	return reading
}

// withoutLeft is the reading with a page taken out of where the reader left pages, as it comes on the screen.
func (reading reading) withoutLeft(page document.Page) reading {
	if _, left := reading.left[page]; !left {
		return reading
	}
	reading.left = maps.Clone(reading.left)
	delete(reading.left, page)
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
