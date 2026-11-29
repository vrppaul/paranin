package text

import (
	"strconv"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/routes"
)

// NotFound is the text for an address with no page, for a terminal. It is built once per site; only the path varies.
type NotFound struct {
	// status is the HTTP status the host answers with: 404 Not Found.
	status string
	// startCommand is the command that reads the site from its start.
	startCommand string
}

// NewNotFound returns the text for a site, opening with the status the host answers with.
func NewNotFound(site routes.Site, status string) NotFound {
	return NotFound{status: status, startCommand: site.ReadCommand(document.PageOf(document.PageResume))}
}

// For returns the status, the path quoted as Go quotes a string (so no control character reaches the reader's
// terminal), then the command that reads the site from its start.
func (notFound NotFound) For(path string) string {
	return notFound.status + labelEnd + strconv.Quote(path) + blankLine + notFound.startCommand + lineEnd
}
