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

// cvWayTargets are where the CV's ways to reach the author lead, in their order: the facts of the ways' kind its own
// blocks hold, outside its sections.
func cvWayTargets(test *testing.T, printed document.Document) []document.Target {
	targets := []document.Target{}
	others, _ := document.SectionsOf(printed.Blocks)
	for _, block := range others {
		for _, way := range as[document.Facts](test, block).List {
			targets = append(targets, linkTarget(test, way.Value))
		}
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

// seenSide is what stands beside the CV's summary as a test reads it: each skill's length by its name, and the
// languages; none of either where the side holds none.
type seenSide struct {
	skills    map[string]string
	languages []string
}

// Beside the CV's summary stand the skills the experience puts forward, each with how long it was used, and the
// languages the author speaks, each left out where the profile names none.
func TestTheCVsSummaryStandsBesideTheSkillsAndTheLanguages(test *testing.T) {
	skills, languages := map[string]string{"Go": "3y"}, []string{"English"}
	cases := []struct {
		name     string
		snapshot *content.Snapshot
		want     seenSide
	}{
		{name: "both", snapshot: puttingForward(fixtures.LoadedContent(test), "Go"), want: seenSide{skills: skills, languages: languages}},
		{name: "no skill put forward", snapshot: puttingForward(fixtures.LoadedContent(test)), want: seenSide{skills: nil, languages: languages}},
		{name: "no language", snapshot: speakingNone(puttingForward(fixtures.LoadedContent(test), "Go")), want: seenSide{skills: skills, languages: nil}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			printed := SiteOf(Prepare(testCase.snapshot), publicOnTheDay()).PrintedCV.Document
			if got := sideOfSummary(test, printed); !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("beside the summary stand %+v, want %+v", got, testCase.want)
			}
		})
	}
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

// sideOfSummary is what stands beside the CV's summary, read by kind: the skills as facts, the languages as a list.
func sideOfSummary(test *testing.T, printed document.Document) seenSide {
	seen := seenSide{skills: nil, languages: nil}
	for _, block := range sectionTitled(test, printed, "Summary").Blocks {
		side, isSide := block.(document.Side)
		if !isSide {
			continue
		}
		for _, part := range side.Blocks {
			seen = withSidePart(test, seen, as[document.Section](test, part).Blocks[0])
		}
	}
	return seen
}

// withSidePart is what a test has seen beside the summary, and a part of the side read into it by its kind.
func withSidePart(test *testing.T, seen seenSide, part document.Block) seenSide {
	switch typed := part.(type) {
	case document.Facts:
		seen.skills = map[string]string{}
		for _, fact := range typed.List {
			seen.skills[fact.Label] = document.PlainText(fact.Value)
		}
	case document.List:
		seen.languages = []string{}
		for _, item := range typed.Items {
			seen.languages = append(seen.languages, document.PlainText(as[document.Paragraph](test, item.Blocks[0]).Spans))
		}
	default:
		test.Fatalf("beside the summary stands %+v, want skills or languages", part)
	}
	return seen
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
