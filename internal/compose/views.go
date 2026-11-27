package compose

import (
	"slices"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
)

// viewsOf are the views of tabs filtered by a word, each a view of its tab with no address of its own: a tab holding
// the experience filtered by each technology it names (DESIGN.md, Position), as the blog's list is by each tag; a tab
// that holds none has no view.
func viewsOf(tabs []document.Document, words content.Words) []document.Document {
	views := []document.Document{}
	for _, tab := range tabs {
		for _, technology := range technologiesNamed(tab.Blocks) {
			views = append(views, experienceView(tab, technology, words))
		}
	}
	return views
}

// technologiesNamed are the technologies the experience among blocks names that lead to a view, those its head puts
// forward, then each role's, each name once, in the order they first stand in. Two names of one slug are two, so
// their views share an address, which Check refuses.
func technologiesNamed(blocks []document.Block) []document.Technology {
	named, seen := []document.Technology{}, map[string]bool{}
	for _, block := range blocks {
		experience, isExperience := block.(document.Experience)
		if !isExperience {
			continue
		}
		for _, technology := range experienceTechnologies(experience) {
			if technology.Filters() && !seen[technology.Name] {
				seen[technology.Name] = true
				named = append(named, technology)
			}
		}
	}
	return named
}

// experienceTechnologies are the technologies an experience names, those its head puts forward, then each role's, as
// often as each stands.
func experienceTechnologies(experience document.Experience) []document.Technology {
	technologies := []document.Technology{}
	for _, used := range experience.Head.Technologies {
		technologies = append(technologies, used.Technology)
	}
	for _, role := range experience.Roles {
		technologies = append(technologies, role.Named()...)
	}
	return technologies
}

// experienceView is a tab holding the experience filtered by a technology: its head the tab's, at the view, the
// technology's name under the tab's title, as a face that draws no filter of its own names it; the experience as
// filteredExperience shows it, the way back to every role leading to the tab.
func experienceView(tab document.Document, technology document.Technology, words content.Words) document.Document {
	head := tab.Head
	head.Page, head.Subtitle = technology.View, textSpans(technology.Name)
	allRoles := document.Link{Target: tab.Head.Page, Spans: textSpans(words.Text(content.WordAllRoles))}
	blocks := make([]document.Block, 0, len(tab.Blocks))
	for _, block := range tab.Blocks {
		if experience, isExperience := block.(document.Experience); isExperience {
			block = filteredExperience(experience, technology.View, allRoles)
		}
		blocks = append(blocks, block)
	}
	return document.Document{Head: head, Blocks: blocks}
}

// filteredExperience is an experience as its view filtered by a technology shows it: the technology marked current
// wherever it stands, each role that did not work with it marked filtered out, and the way back to every role in its
// head.
func filteredExperience(experience document.Experience, view document.Page, allRoles document.Link) document.Experience {
	head := experience.Head
	head.Technologies = slices.Clone(head.Technologies)
	for index, used := range head.Technologies {
		head.Technologies[index].Technology.Current = used.Technology.View == view
	}
	head.AllRoles = &allRoles
	roles := slices.Clone(experience.Roles)
	for index, role := range roles {
		roles[index].Technologies = currentAmong(role.Technologies, view)
		roles[index].FilteredOut = !slices.ContainsFunc(role.Named(), func(technology document.Technology) bool { return technology.View == view })
	}
	return document.Experience{Head: head, Roles: roles, End: experience.End}
}

// currentAmong are a role's technologies with the one a view is filtered by marked current; the gap still to fill as
// it is.
func currentAmong(technologies document.RoleTechnologies, view document.Page) document.RoleTechnologies {
	named, isNamed := technologies.(document.NamedTechnologies)
	if !isNamed {
		return technologies
	}
	marked := slices.Clone(named.List)
	for index, technology := range marked {
		marked[index].Current = technology.View == view
	}
	return document.NamedTechnologies{List: marked}
}
