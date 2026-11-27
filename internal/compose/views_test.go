package compose

import (
	"reflect"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// The experience's tab is filtered by each technology the experience names, those its head puts forward first, then
// each role's, each once: a view of the tab at the tab's address filtered by the technology's slug, the technology's
// name under the tab's title.
func TestTheExperienceIsFilteredByEachTechnologyNamed(test *testing.T) {
	got := []namedView{}
	for _, view := range resumeViews(test) {
		got = append(got, namedView{page: view.Head.Page, subtitle: document.PlainText(view.Head.Subtitle)})
	}
	want := []namedView{
		{page: experienceTab().FilteredBy("go"), subtitle: "Go"},
		{page: experienceTab().FilteredBy("rust"), subtitle: "Rust"},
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
	allRoles := &document.Link{Target: experienceTab(), Spans: []document.Span{document.Text{Text: "show all roles"}}}
	cases := []struct {
		name string
		slug string
		want filtering
	}{
		{
			name: "a technology a role worked with", slug: "docker",
			want: filtering{filteredOut: []string{"Southwind"}, current: []string{"Docker"}, allRoles: allRoles},
		},
		{
			name: "a technology put forward and named by a role, marked in both", slug: "go",
			want: filtering{filteredOut: []string{"Southwind"}, current: []string{"Go", "Go"}, allRoles: allRoles},
		},
		{
			name: "a technology put forward that no role names", slug: "rust",
			want: filtering{filteredOut: []string{"Northwind", "Southwind"}, current: []string{"Rust"}, allRoles: allRoles},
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
	want := filtering{filteredOut: []string{}, current: []string{}, allRoles: nil}
	if got := filteringOf(test, whole); !reflect.DeepEqual(got, want) {
		test.Errorf("the whole tab filters %+v, want %+v", got, want)
	}
}

// filtering is what a view of the experience marks: the companies of the roles it filters out, the technologies it
// marks current wherever each stands, and its way back to every role.
type filtering struct {
	filteredOut []string
	current     []string
	allRoles    *document.Link
}

// filteringOf is what the experience a tab holds marks.
func filteringOf(test *testing.T, tab document.Document) filtering {
	experience := as[document.Experience](test, tab.Blocks[0])
	marked := filtering{filteredOut: []string{}, current: []string{}, allRoles: experience.Head.AllRoles}
	for _, used := range experience.Head.Technologies {
		marked.current = append(marked.current, currentNames(used.Technology)...)
	}
	for _, role := range experience.Roles {
		for _, technology := range role.Technologies {
			marked.current = append(marked.current, currentNames(technology)...)
		}
		marked.filteredOut = append(marked.filteredOut, filteredOutCompany(role)...)
	}
	return marked
}

// currentNames are a technology's name where it is marked current, none where it is not.
func currentNames(technology document.Technology) []string {
	return map[bool][]string{true: {technology.Name}, false: nil}[technology.Current]
}

// filteredOutCompany is a role's company where it is filtered out, none where it is not.
func filteredOutCompany(role document.Entry) []string {
	return map[bool][]string{true: {document.PlainText(role.Title)}, false: nil}[role.FilteredOut]
}

// resumeViews are the views of the fixture's résumé's tabs.
func resumeViews(test *testing.T) []document.Document {
	return SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Pages[0].Views
}
