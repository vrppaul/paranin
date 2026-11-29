package text

import (
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/routes"
)

// A page the site does not have quotes the path asked for, so no control character in it reaches the reader's
// terminal, and leads to where the site begins.
func TestAMissingPageQuotesItsPathAndLeadsToWhereTheSiteBegins(test *testing.T) {
	const (
		escape = "\x1b"
		asked  = "/nothing" + escape + "[2J"
		quoted = `"/nothing\x1b[2J"`
	)
	snapshot := fixtures.LoadedContent(test)
	got := NewNotFound(fixtures.Site(snapshot), "404 Not Found").For(asked)
	if strings.Contains(got, escape) || !strings.Contains(got, quoted) || !strings.Contains(got, fixtures.Site(snapshot).Address(document.PageOf(document.PageResume), routes.FormatChosen)) {
		test.Errorf("NotFound for %q = %q, want the path quoted as %s, no escape in it, and the address where the site begins", asked, got, quoted)
	}
}
