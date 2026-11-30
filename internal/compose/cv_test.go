package compose

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// The fixture's role the cases mark, its title's line, which its mark follows, and its points
const (
	standingRole       = "Southwind"
	standingRoleTitle  = "title: Engineer\n"
	standingRolePoints = 2
)

// seenRole is how a role stands as a test reads it: whether the CV holds it and with how many points, and whether the
// experience holds it.
type seenRole struct {
	inCV         bool
	pointsInCV   int
	onExperience bool
}

// A role stands in the CV as the profile marks it, and on the experience whatever the mark: with no mark, whole, its
// points with it; by its heading, with no points; marked none, left out.
func TestARoleStandsInTheCVAsItsMarkSays(test *testing.T) {
	cases := []struct {
		name   string
		change func(test *testing.T, folder string)
		want   seenRole
	}{
		{name: "with no mark", change: fixtures.KeepFolder, want: seenRole{inCV: true, pointsInCV: standingRolePoints, onExperience: true}},
		{name: "by its heading", change: markRole("      cv: heading\n"), want: seenRole{inCV: true, pointsInCV: 0, onExperience: true}},
		{name: "left out", change: markRole("      cv: none\n"), want: seenRole{inCV: false, pointsInCV: 0, onExperience: true}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := fixtures.Copy(test, fixtures.ContentFolder(test))
			testCase.change(test, folder)
			site := SiteOf(Prepare(fixtures.LoadedFrom(test, folder)), publicOnTheDay())
			resume := fixtures.DocumentOf(test, DocumentsOf(site.Pages), document.PageOf(document.PageResume))
			points, inCV := pointsByCompany(experienceOf(test, site.PrintedCV.Document).Roles)[standingRole]
			_, onExperience := pointsByCompany(experienceOf(test, resume).Roles)[standingRole]
			if got := (seenRole{inCV: inCV, pointsInCV: points, onExperience: onExperience}); got != testCase.want {
				test.Errorf("the role %s stands %+v, want %+v", testCase.name, got, testCase.want)
			}
		})
	}
}

// markRole is the change that writes a mark under the title of the role the cases mark.
func markRole(mark string) func(test *testing.T, folder string) {
	return func(test *testing.T, folder string) {
		fixtures.ReplaceIn(test, folder, profileFile, standingRoleTitle, standingRoleTitle+mark)
	}
}

// pointsByCompany are how many points each role holds, by its company.
func pointsByCompany(roles []document.Entry) map[string]int {
	points := map[string]int{}
	for _, role := range roles {
		points[document.PlainText(role.Title)] = len(role.Points)
	}
	return points
}

// The CV leads where the profile says: its ways to reach the author to the mail, the site by its host and each
// profile, and no ssh, which its foot gives; each featured project to its repository.
func TestTheCVLeadsWhereTheProfileSays(test *testing.T) {
	cases := []struct {
		name  string
		leads func(test *testing.T, printed document.Document) []document.Target
		want  []document.Target
	}{
		{
			name: "the ways to reach the author", leads: cvWayTargets,
			want: []document.Target{
				document.Mail{Address: "mira@example.test"}, document.PageOf(document.PageResume), document.Address{URL: "https://github.test/mira"},
			},
		},
		{name: "each featured project's code", leads: cvRepositories, want: []document.Target{document.Address{URL: "https://github.test/mira/tidy"}}},
	}
	printed := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).PrintedCV.Document
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := testCase.leads(test, printed); !slices.Equal(got, testCase.want) {
				test.Errorf("%s lead to %+v, want %+v", testCase.name, got, testCase.want)
			}
		})
	}
}

// cvWayTargets are where the CV's ways to reach the author lead, in their order: the links of the list at their place
// among the CV's blocks, each an item's one paragraph.
func cvWayTargets(test *testing.T, printed document.Document) []document.Target {
	targets := []document.Target{}
	for _, item := range as[document.List](test, printed.Blocks[waysPlace]).Items {
		targets = append(targets, linkTarget(test, as[document.Paragraph](test, item.Blocks[0]).Spans))
	}
	return targets
}

// cvRepositories are where the CV's featured projects' code lives, in their order.
func cvRepositories(test *testing.T, printed document.Document) []document.Target {
	targets := []document.Target{}
	for _, project := range as[document.ProjectList](test, sectionTitled(test, printed, "Projects").Blocks[0]).Featured {
		targets = append(targets, *project.Repository)
	}
	return targets
}

// Where the CV holds the ways to reach the author and its summary among its blocks; where the summary holds its side,
// after its paragraph; and where the side holds the skills and the languages.
const (
	waysPlace      = 0
	summaryPlace   = 1
	sidePlace      = 1
	skillsPlace    = 0
	languagesPlace = 1
)

// seenSide is what stands beside the CV's summary as a test reads it: each skill's length by its name, and the
// languages.
type seenSide struct {
	skills    map[string]string
	languages []string
}

// Beside the CV's summary stand the skills the experience puts forward, each with how long it was used, then the
// languages the author speaks.
func TestTheCVsSummaryStandsBesideTheSkillsAndTheLanguages(test *testing.T) {
	printed := SiteOf(Prepare(puttingForward(fixtures.LoadedContent(test), "Go")), publicOnTheDay()).PrintedCV.Document
	side := as[document.Side](test, summaryOf(test, printed).Blocks[sidePlace])
	got := seenSide{skills: map[string]string{}, languages: []string{}}
	for _, fact := range as[document.Facts](test, as[document.Section](test, side.Blocks[skillsPlace]).Blocks[0]).List {
		got.skills[fact.Label] = document.PlainText(fact.Value)
	}
	for _, item := range as[document.List](test, as[document.Section](test, side.Blocks[languagesPlace]).Blocks[0]).Items {
		got.languages = append(got.languages, document.PlainText(as[document.Paragraph](test, item.Blocks[0]).Spans))
	}
	if want := (seenSide{skills: map[string]string{"Go": "3y"}, languages: []string{"English"}}); !reflect.DeepEqual(got, want) {
		test.Errorf("beside the summary stand %+v, want %+v", got, want)
	}
}

// seenSummary is how much a CV's summary holds as a test counts it: its blocks, and the parts of what stands beside
// it.
type seenSummary struct {
	blocks    int
	sideParts int
}

// The CV's side leaves out what the profile names none of, the skills or the languages, and stands not at all where
// it names neither.
func TestTheCVsSideLeavesOutWhatTheProfileNamesNone(test *testing.T) {
	cases := []struct {
		name     string
		snapshot *content.Snapshot
		want     seenSummary
	}{
		{
			name: "the skills and the languages, both named", snapshot: puttingForward(fixtures.LoadedContent(test), "Go"),
			want: seenSummary{blocks: 2, sideParts: 2},
		},
		{
			name: "the languages alone, no skill put forward", snapshot: puttingForward(fixtures.LoadedContent(test)),
			want: seenSummary{blocks: 2, sideParts: 1},
		},
		{
			name: "the skills alone, no language named", snapshot: speakingNone(puttingForward(fixtures.LoadedContent(test), "Go")),
			want: seenSummary{blocks: 2, sideParts: 1},
		},
		{
			name: "no side, neither named", snapshot: speakingNone(puttingForward(fixtures.LoadedContent(test))),
			want: seenSummary{blocks: 1, sideParts: 0},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			summary := summaryOf(test, SiteOf(Prepare(testCase.snapshot), publicOnTheDay()).PrintedCV.Document)
			got := seenSummary{blocks: len(summary.Blocks), sideParts: 0}
			for _, side := range summary.Blocks[sidePlace:] {
				got.sideParts += len(as[document.Side](test, side).Blocks)
			}
			if got != testCase.want {
				test.Errorf("the summary holds %+v, want %+v", got, testCase.want)
			}
		})
	}
}

// summaryOf is the CV's summary, at its place among the CV's blocks.
func summaryOf(test *testing.T, printed document.Document) document.Section {
	return as[document.Section](test, printed.Blocks[summaryPlace])
}

// puttingForward is a snapshot whose experience puts forward the skills of names, the rest as it was.
func puttingForward(snapshot *content.Snapshot, names ...string) *content.Snapshot {
	changed := *snapshot
	changed.Profile.Experience.PutForward = names
	return &changed
}

// speakingNone is a snapshot whose author speaks no language the profile names, the rest as it was.
func speakingNone(snapshot *content.Snapshot) *content.Snapshot {
	changed := *snapshot
	changed.Profile.Languages = nil
	return &changed
}

// The CV leaves to the site what tells at length: a role's description and a featured project's, of which the
// fixture's each have one.
func TestTheCVLeavesTheDescriptionsToTheSite(test *testing.T) {
	printed := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).PrintedCV.Document
	described := 0
	for _, role := range experienceOf(test, printed).Roles {
		described += len(role.Description)
	}
	for _, project := range as[document.ProjectList](test, sectionTitled(test, printed, "Projects").Blocks[0]).Featured {
		described += len(project.Description)
	}
	if described > 0 {
		test.Errorf("the CV holds %d descriptions' parts, want none", described)
	}
}
