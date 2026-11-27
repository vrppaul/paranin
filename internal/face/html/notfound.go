package html

import (
	"strconv"

	"github.com/a-h/templ"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/routes"
)

// What the page types before the path, as Neovim's command line does, and the mark Go quotes a string between
const (
	editCommand = ":e "
	quoteMark   = `"`
)

// NotFound is the page of an address the site has no page at, for a browser: drawn for each path asked for, from
// the parts worked out once for the site.
type NotFound struct {
	// status is the status the host answers with, as HTTP writes it: 404 Not Found
	status string
	// language is the tag of the language of the frame's words, the foot line's, in which the page of a path in a
	// language's folder stands; its own words are HTTP's status, in English as the protocol writes it, and the site's
	// name
	language string
	// included is what the page includes to run the site's script, as every page does, so it is seen in the theme
	// the reader chose
	included assets.Included
	// foot is the foot line every page ends with, whose site's name and start the page's own link to where the site
	// begins reads; it has no windows, as the page has no tabs, and offers the résumé to read, as it has nothing to
	foot footLine
	// heading is the status in the titles' block letters, the page's h1, drawn once for every path asked for
	heading templ.Component
	// checkAddress is the site's line saying what to fix, in the frame's language, round the host that links to the
	// start
	checkAddress document.Around
}

// NewNotFound is the page of an address of no page of a site, titled by the status the host answers with, drawn in the
// build's stylesheet and running its script, in the frame of every page in a language.
func NewNotFound(site routes.Site, status string, build *assets.Build, composed compose.Frame) NotFound {
	around, resume := frameOf(site, composed), document.PageOf(document.PageResume)
	return NotFound{
		status:       status,
		language:     composed.Language,
		included:     build.Includes(assets.Site),
		foot:         footLineOf(around, around.ssh, around.sessionsOf(resume), nil, resume, nil),
		heading:      titleHeading(status, text(status)),
		checkAddress: composed.CheckAddress,
	}
}

// For is the page for a path asked for, its query left out by the host: its status, the site's line linking to where
// the site begins, and the :e of the path with Neovim's answer.
func (notFound NotFound) For(path string) string {
	return rendered(notFound.page(quotedWithoutQuotes(path)))
}

// quotedWithoutQuotes is a path as Go quotes a string, less the quotes, so no control character in it reaches the
// page: the quotes are Neovim's E447 own (look.FileNotFoundOpening).
func quotedWithoutQuotes(path string) string {
	quoted := strconv.Quote(path)
	return quoted[len(quoteMark) : len(quoted)-len(quoteMark)]
}
