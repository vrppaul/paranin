package compose

import (
	"reflect"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// The experience's tab is filtered by each technology a role names, those the head puts forward first, then each
// role's, each once: a view of the tab at the tab's address filtered by the technology's slug, the technology's name
// under the tab's title. A technology put forward that no role names has no view, which would filter every role out.
func TestTheExperienceIsFilteredByEachTechnologyNamed(test *testing.T) {
	got := []namedView{}
	for _, view := range resumeViews(test) {
		got = append(got, namedView{page: view.Head.Page, subtitle: document.PlainText(view.Head.Subtitle())})
	}
	want := []namedView{
		{page: experienceTab().FilteredBy("go"), subtitle: "Go"},
		{page: experienceTab().FilteredBy("shell-scripts-for-the-build-machines"), subtitle: "Shell scripts for the build machines"},
		{page: experienceTab().FilteredBy("docker"), subtitle: "Docker"},
	}
	if !reflect.DeepEqual(got, want) {
		test.Errorf("the résumé's views = %+v, want %+v", got, want)
	}
}

// namedView is a view as a reader finds it: its page, and the words under its title that name its filter.
type namedView struct {
	page     document.Page
	subtitle string
}

// A view of the experience filtered by a technology marks each role that did not work with it filtered out, marks the
// technology current wherever it stands, in the head or beside a role, and leads back to every role.
func TestAViewOfTheExperienceMarksTheRolesFilteredOut(test *testing.T) {
	allRoles := experienceTab()
	cases := []struct {
		name string
		slug string
		want filtering
	}{
		{
			name: "a technology a role worked with", slug: "docker",
			want: filtering{
				head: []markedTechnology{{name: "Go", current: false}, {name: "Rust", current: false}},
				roles: []markedRole{
					{company: "Northwind", filteredOut: false, technologies: northwindMarked(false, false, true)},
					{company: "Southwind", filteredOut: true, technologies: []markedTechnology{}},
				},
				allRoles: allRoles,
			},
		},
		{
			name: "a technology put forward and named by a role, marked in both", slug: "go",
			want: filtering{
				head: []markedTechnology{{name: "Go", current: true}, {name: "Rust", current: false}},
				roles: []markedRole{
					{company: "Northwind", filteredOut: false, technologies: northwindMarked(true, false, false)},
					{company: "Southwind", filteredOut: true, technologies: []markedTechnology{}},
				},
				allRoles: allRoles,
			},
		},
	}
	views := resumeViews(test)
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			view := fixtures.DocumentOf(test, views, experienceTab().FilteredBy(testCase.slug))
			if got := filteringOf(test, view); !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("the view by %q filters %+v, want %+v", testCase.slug, got, testCase.want)
			}
		})
	}
}

// The experience's tab shown whole filters out no role, marks no technology current and needs no way back.
func TestTheWholeExperienceFiltersNothing(test *testing.T) {
	whole := fixtures.DocumentOf(test, SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Pages[0].Tabs, experienceTab())
	want := filtering{
		head: []markedTechnology{{name: "Go", current: false}, {name: "Rust", current: false}},
		roles: []markedRole{
			{company: "Northwind", filteredOut: false, technologies: northwindMarked(false, false, false)},
			{company: "Southwind", filteredOut: false, technologies: []markedTechnology{}},
		},
		allRoles: nil,
	}
	if got := filteringOf(test, whole); !reflect.DeepEqual(got, want) {
		test.Errorf("the whole tab filters %+v, want %+v", got, want)
	}
}

// A view of the experience filtered by a technology ends as the whole tab does.
func TestAViewOfTheExperienceEndsAsTheWholeTab(test *testing.T) {
	resume := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Pages[0]
	whole := as[document.Experience](test, fixtures.DocumentOf(test, resume.Tabs, experienceTab()).Blocks[0]).End
	view := as[document.Experience](test, fixtures.DocumentOf(test, resume.Views, experienceTab().FilteredBy("docker")).Blocks[0]).End
	if !reflect.DeepEqual(view, whole) {
		test.Errorf("the view by docker ends with %+v, want the whole tab's %+v", view, whole)
	}
}

// filtering is what a view of the experience marks: each technology its head puts forward, each role, and its way
// back to every role.
type filtering struct {
	head     []markedTechnology
	roles    []markedRole
	allRoles document.Target
}

// markedRole is a role as a view marks it: by its company, whether the view filters it out, and its technologies.
type markedRole struct {
	company      string
	filteredOut  bool
	technologies []markedTechnology
}

// markedTechnology is a technology as a view marks it: by its name, and whether the view is filtered by it.
type markedTechnology struct {
	name    string
	current bool
}

// filteringOf is what the experience a tab holds marks.
func filteringOf(test *testing.T, tab document.Document) filtering {
	experience := as[document.Experience](test, tab.Blocks[0])
	head := []document.Technology{}
	for _, used := range experience.Head.Technologies {
		head = append(head, used.Technology)
	}
	roles := []markedRole{}
	for _, role := range experience.Roles {
		roles = append(roles, markedRole{company: document.PlainText(role.Title), filteredOut: role.FilteredOut, technologies: markedTechnologies(role.Named())})
	}
	return filtering{head: markedTechnologies(head), roles: roles, allRoles: wayBackOf(experience.Head.AllRoles)}
}

// wayBackOf is where a view's way back to every role leads, none where it has none.
func wayBackOf(link *document.Link) document.Target {
	if link == nil {
		return nil
	}
	return link.Target
}

// markedTechnologies are technologies as a view marks them, in their order.
func markedTechnologies(technologies []document.Technology) []markedTechnology {
	marked := []markedTechnology{}
	for _, technology := range technologies {
		marked = append(marked, markedTechnology{name: technology.Name, current: technology.Current})
	}
	return marked
}

// northwindMarked are the fixture's Northwind's technologies, Go, its shell scripts and Docker, each marked current or
// not as handed, in that order.
func northwindMarked(goCurrent, scriptsCurrent, dockerCurrent bool) []markedTechnology {
	return []markedTechnology{
		{name: "Go", current: goCurrent}, {name: "Shell scripts for the build machines", current: scriptsCurrent}, {name: "Docker", current: dockerCurrent},
	}
}

// resumeViews are the views of the fixture's résumé's tabs.
func resumeViews(test *testing.T) []document.Document {
	return SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Pages[0].Views
}
