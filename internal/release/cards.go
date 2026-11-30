package release

import (
	"fmt"
	"strings"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/routes"
)

// missingCards are the pages a preview shows, by the path each is served at, whose card a release lacks.
type missingCards []string

// How a page with no card is refused, the page quoted, and the faults' separator
const (
	missingCardProblem = "%q has no card: paranin draw draws them"
	missingCardJoint   = "\n"
)

func (missing missingCards) Error() string {
	lines := make([]string, 0, len(missing))
	for _, path := range missing {
		lines = append(lines, fmt.Sprintf(missingCardProblem, path))
	}
	return strings.Join(lines, missingCardJoint)
}

// missingCardsOf are the pages a preview shows of a settled site, the one the public reads once every post dated later
// is out, whose card a release's drawn folder lacks; none where it holds every one.
func missingCardsOf(settled compose.Site, drawn *assets.Drawn) error {
	missing := missingCards{}
	for _, page := range settled.Served() {
		path := routes.Path(page.Head.Page, routes.FormatChosen)
		if _, found := drawn.NameOf(path); page.Head.OwnsCard() && !found {
			missing = append(missing, path)
		}
	}
	if len(missing) > 0 {
		return missing
	}
	return nil
}
