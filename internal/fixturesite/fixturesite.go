// Package fixturesite holds where the fixture site stands, its folders and its day, written once for whoever reads it:
// the tests, through internal/fixtures, and scripts/pages, which draws the fixture site for the page's own tests. It
// imports nothing of testing, so a program may read it, and stands outside internal/fixtures, which only tests import.
package fixturesite

import "time"

// Where the fixture folders stand, from the module's root: the content's, the page's build's and the drawn folder's
const (
	ContentFolder = "internal/content/testdata/content"
	BuildFolder   = "internal/assets/testdata/build"
	DrawnFolder   = "internal/assets/testdata/drawn"
)

// The year and the day of the month the fixtures are drawn on, in November
const (
	dayYear       = 2026
	dayOfTheMonth = 23
)

// Day is the day the fixtures are drawn on, a TUI's session opening and the page's career line, the fixture's role
// still held running to it, and read the site on, after the fixture's post, and every post a test dates, has come out.
//
//wrapper:names the one day every fixture is drawn on
func Day() time.Time {
	return time.Date(dayYear, time.November, dayOfTheMonth, 0, 0, 0, 0, time.UTC)
}
