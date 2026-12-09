package tui

import (
	"iter"
	"maps"

	tea "charm.land/bubbletea/v2"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
)

// The tab of a place that is no tab
const noTab = -1

// place is somewhere the command line goes by its name: a tab of the page shown, a place of the tab's page's own, a
// page :e opens, the window of keys or the form; the kind the menu over the command line names it by, as Neovim's popup
// menu names a completion's, the window of keys and the form going by their titles; and where it leads, which the root
// goes to.
type place struct {
	name string
	kind string
	// offeredIdle is whether Tab offers the place before anything is typed: the tabs and the window of keys it does,
	// the page's own places, the projects' pages and the form only once the reader types, so Tab goes round the page
	// shown first
	offeredIdle bool
	leads       placeLead
	// key is the place as the menu tells it from another, and tab the tab shown it is, noTab where it is none, both
	// worked out once from where it leads (placeOf)
	key placeKey
	tab int
}

// placeLead is where a place leads, and so what going there does, which the root does (Model.atPlace): a tab shown
// chosen, as its digit chooses it; a place of a page's own gone to; a page opened, as :e opens it; the window of keys
// opened, as the question mark opens it; or the form opened, as :hire opens it.
//
//sumtype:decl
type placeLead interface {
	placeLead()
}

// tabLead is a tab shown, by its place among the tabs shown, and the tab it is of its page.
type tabLead struct {
	shown    int
	page     document.Page
	tabPlace int
}

// ownLead is a place of a page's own.
type ownLead struct {
	place document.Place
}

// pageLead is a page :e opens, a project's or the blog's, by a name :e reads.
type pageLead struct {
	name string
	page document.Page
}

// keysLead is the window of keys, and formLead the form.
type (
	keysLead struct{}
	formLead struct{}
)

func (tabLead) placeLead()  {}
func (ownLead) placeLead()  {}
func (pageLead) placeLead() {}
func (keysLead) placeLead() {}
func (formLead) placeLead() {}

// destination is where a place leads, whatever kind of place it is: a page, the tab of its buffer and the section of
// it, by its anchor; the zero destination is a window, the keys' or the form's, which is no page.
type destination struct {
	page    document.Page
	tab     int
	section string
}

// placeKey is a place as the menu tells two apart: by its name and where it leads, so a name two places share stands
// once where both lead to one place, as the post read and the list's own post do, and twice where they lead apart, as
// a tag and a series named alike do, each by its kind.
type placeKey struct {
	name   string
	goesTo destination
}

// placeOf is a place of a name and a kind leading somewhere, offered before anything is typed or not.
func placeOf(name, kind string, offeredIdle bool, lead placeLead) place {
	tab, goesTo := leadTarget(lead)
	return place{name: name, kind: kind, offeredIdle: offeredIdle, leads: lead, key: placeKey{name: name, goesTo: goesTo}, tab: tab}
}

// leadTarget is the tab shown a lead is, noTab where it is none, and where it leads.
func leadTarget(lead placeLead) (int, destination) {
	switch target := lead.(type) {
	case tabLead:
		return target.shown, destination{page: target.page, tab: target.tabPlace, section: ""}
	case ownLead:
		return noTab, destination{page: target.place.Page, tab: 0, section: target.place.Section}
	case pageLead:
		return noTab, destination{page: target.page, tab: 0, section: ""}
	case keysLead, formLead:
	}
	return noTab, destination{page: document.PageOf(document.PageNone), tab: 0, section: ""}
}

// shownPlaces are the places the command line goes to from the tabs shown, in the order Tab goes round them, a name
// two share where both lead to one place going to the first, as the page's line has it: the tabs; each tab's page's
// own places, by the tab's place, but those a tab takes; and the site's places, but those named holds for the tab
// chosen, the tabs and its page's own places, worked out as the tabs are shown.
type shownPlaces struct {
	tabs  []place
	own   [][]place
	site  []place
	named []map[placeKey]bool
}

// sitePlaces are the places every page's command line goes to after its tabs and its own, as a frame names them: each
// project's page, as :e opens it; the window of keys, as the question mark opens it; and the form, as :hire opens it,
// by its window's title, offered once the reader types, as the primary button shows it on the page.
func sitePlaces(frame compose.Frame) []place {
	places := make([]place, 0, len(frame.Projects))
	for _, project := range frame.Projects {
		places = append(places, placeOf(project.Name, string(project.Kind), false, pageLead{name: project.Name, page: project.Page}))
	}
	return append(places, placeOf(keysPlace, keysTitle, true, keysLead{}), placeOf(hireCommand, frame.Words.ContactTitle, false, formLead{}))
}

// shownPlacesOf are the places of tabs shown, beside the site's, each page's own as pagePlaces holds them.
func shownPlacesOf(tabs []tab, site []place, pagePlaces map[document.Page][]document.Place) shownPlaces {
	tabsTaken := map[placeKey]bool{}
	shown := shownPlaces{tabs: make([]place, 0, len(tabs)), own: make([][]place, 0, len(tabs)), site: site, named: make([]map[placeKey]bool, 0, len(tabs))}
	for index, held := range tabs {
		tabPlace := placeOf(held.slug, string(document.PlaceTab), true, tabLead{shown: index, page: held.page, tabPlace: held.place})
		shown.tabs = append(shown.tabs, firstNamed([]place{tabPlace}, tabsTaken)...)
	}
	for _, held := range tabs {
		named := maps.Clone(tabsTaken)
		shown.own, shown.named = append(shown.own, firstNamed(ownPlaces(pagePlaces[held.page]), named)), append(shown.named, named)
	}
	return shown
}

// firstNamed are the places none before them took, by name and where they lead, which they take in turn.
func firstNamed(places []place, taken map[placeKey]bool) []place {
	kept := make([]place, 0, len(places))
	for _, known := range places {
		if !taken[known.key] {
			taken[known.key] = true
			kept = append(kept, known)
		}
	}
	return kept
}

// ownPlaces are a page's own places as the command line goes to them, each by its name.
func ownPlaces(offered []document.Place) []place {
	places := make([]place, 0, len(offered))
	for _, own := range offered {
		places = append(places, placeOf(own.Name, string(own.Kind), false, ownLead{place: own}))
	}
	return places
}

// from are the places the command line goes to from a tab shown, in the order Tab goes round them, each once.
func (shown shownPlaces) from(chosen int) iter.Seq[place] {
	return func(yield func(place) bool) {
		if handedOn(shown.tabs, kept, yield) && handedOn(shown.own[chosen], kept, yield) {
			handedOn(shown.site, func(known place) bool { return !shown.named[chosen][known.key] }, yield)
		}
	}
}

// handedOn is whether yield took each of places a test keeps, handed on in turn, and asked for more.
func handedOn(places []place, keeps, yield func(place) bool) bool {
	for _, known := range places {
		if keeps(known) && !yield(known) {
			return false
		}
	}
	return true
}

// kept keeps every place handed on, as the tabs and a page's own are, each name once already (shownPlacesOf).
func kept(place) bool {
	return true
}

// placeNamed is the place of a name from the tab chosen, nil where none is named so.
func (screen screen) placeNamed(name string) *place {
	for known := range screen.places.from(screen.chosen) {
		if known.name == name {
			return &known
		}
	}
	return nil
}

// atPlace is the model at a place the command line goes to, as where it leads says.
func (model Model) atPlace(lead placeLead) (Model, tea.Cmd) {
	switch target := lead.(type) {
	case tabLead:
		return model.withScreen(model.screen.choose(target.shown)), nil
	case ownLead:
		return model.atSection(document.Anchor{Page: target.place.Page, Name: target.place.Section}), nil
	case pageLead:
		return model.edit(target.name)
	case keysLead:
		return model.openKeys()
	case formLead:
		return model.formOpened(), nil
	}
	return model, nil
}
