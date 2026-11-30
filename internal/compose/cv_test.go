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
			snapshot := fixtures.LoadedFrom(test, folder)
			site := SiteOf(Prepare(snapshot), publicOnTheDay())
			resume := fixtures.DocumentOf(test, DocumentsOf(site.Pages), document.PageOf(document.PageResume))
			points, inCV := pointsByCompany(experienceOf(test, PrintedCV(snapshot).Document).Roles)[standingRole]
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

// The fixture's projects the cases mark, by their names, the line of each that its mark follows, and the mark that
// leaves a project out of the CV
const (
	featuredProject     = "tidy-tool"
	featuredProjectLine = "level: featured\n"
	toldProject         = "other-tool"
	toldProjectLine     = "level: told\n"
	leftOutMark         = "      cv: none\n"
)

// seenProject is how a project stands as a test reads it: whether the CV holds it, and whether the résumé's projects
// do.
type seenProject struct {
	inCV      bool
	onTheSite bool
}

// A project stands in the CV as the profile marks it, a featured one and a told one alike, and on the site whatever
// the mark: with no mark, in the CV; marked none, left out of it.
func TestAProjectStandsInTheCVAsItsMarkSays(test *testing.T) {
	cases := []struct {
		name    string
		project string
		change  func(test *testing.T, folder string)
		want    seenProject
	}{
		{name: "a featured one with no mark", project: featuredProject, change: fixtures.KeepFolder, want: seenProject{inCV: true, onTheSite: true}},
		{name: "a told one with no mark", project: toldProject, change: fixtures.KeepFolder, want: seenProject{inCV: true, onTheSite: true}},
		{name: "a featured one left out", project: featuredProject, change: leaveOut(featuredProjectLine), want: seenProject{inCV: false, onTheSite: true}},
		{name: "a told one left out", project: toldProject, change: leaveOut(toldProjectLine), want: seenProject{inCV: false, onTheSite: true}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := fixtures.Copy(test, fixtures.ContentFolder(test))
			testCase.change(test, folder)
			snapshot := fixtures.LoadedFrom(test, folder)
			inCV := slices.Contains(projectNames(test, PrintedCV(snapshot).Document), testCase.project)
			onTheSite := slices.Contains(projectNames(test, Resume(snapshot, nil, nil)), testCase.project)
			if got := (seenProject{inCV: inCV, onTheSite: onTheSite}); got != testCase.want {
				test.Errorf("the project %s stands %+v, want %+v", testCase.project, got, testCase.want)
			}
		})
	}
}

// leaveOut is the change that marks the project of a line left out of the CV, under that line.
func leaveOut(line string) func(test *testing.T, folder string) {
	return func(test *testing.T, folder string) {
		fixtures.ReplaceIn(test, folder, profileFile, line, line+leftOutMark)
	}
}

// projectNames are the names of the projects a document lists, at every level.
func projectNames(test *testing.T, composed document.Document) []string {
	list := as[document.ProjectList](test, sectionTitled(test, composed, "Projects").Blocks[0])
	names := []string{}
	for _, project := range list.Featured {
		names = append(names, document.PlainText(project.Name))
	}
	for _, project := range list.Auxiliary {
		names = append(names, document.PlainText(project.Name))
	}
	for _, project := range list.Told {
		names = append(names, document.PlainText(project.Name))
	}
	return names
}

// A told project stands in the CV with what it is made of, the language it is written in first, as a featured one
// does.
func TestAToldProjectStandsInTheCVWithItsStack(test *testing.T) {
	printed := PrintedCV(fixtures.LoadedContent(test)).Document
	got := [][]string{}
	for _, project := range as[document.ProjectList](test, sectionTitled(test, printed, "Projects").Blocks[0]).Told {
		got = append(got, project.Stack)
	}
	if want := [][]string{{"Perl", "Procmail"}}; !reflect.DeepEqual(got, want) {
		test.Errorf("the CV's told projects are made of %q, want %q", got, want)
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
	printed := PrintedCV(fixtures.LoadedContent(test)).Document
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

// seenSide is what stands beside the CV's summary as a test reads it: the skills' names, and the languages'.
type seenSide struct {
	skills    []string
	languages []string
}

// Beside the CV's summary stand, under no name, the skills the experience puts forward, a list of their names, then
// the languages the author speaks, the parts of one line.
func TestTheCVsSummaryStandsBesideTheSkillsAndTheLanguages(test *testing.T) {
	printed := PrintedCV(puttingForward(fixtures.LoadedContent(test), "Go", "Rust")).Document
	side := as[document.Side](test, summaryOf(test, printed).Blocks[sidePlace])
	got := seenSide{skills: listedNames(test, side.Blocks[skillsPlace]), languages: lineParts(test, side.Blocks[languagesPlace])}
	if want := (seenSide{skills: []string{"Go", "Rust"}, languages: []string{"English"}}); !reflect.DeepEqual(got, want) {
		test.Errorf("beside the summary stand %+v, want %+v", got, want)
	}
}

// listedNames are the names a list of the CV's side holds, an item each, in their order.
func listedNames(test *testing.T, block document.Block) []string {
	names := []string{}
	for _, item := range as[document.List](test, block).Items {
		names = append(names, document.PlainText(as[document.Paragraph](test, item.Blocks[0]).Spans))
	}
	return names
}

// lineParts are the parts of a line of the CV's side, a paragraph of parts alone, in their order.
func lineParts(test *testing.T, block document.Block) []string {
	names := []string{}
	for _, part := range as[document.Parts](test, as[document.Paragraph](test, block).Spans[0]).List {
		names = append(names, document.PlainText(part))
	}
	return names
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
			summary := summaryOf(test, PrintedCV(testCase.snapshot).Document)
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

// The CV leaves to the site what tells at length: a role's description, a featured project's and a told one's, of
// which the fixture's each have one.
func TestTheCVLeavesTheDescriptionsToTheSite(test *testing.T) {
	printed := PrintedCV(fixtures.LoadedContent(test)).Document
	described := 0
	for _, role := range experienceOf(test, printed).Roles {
		described += len(role.Description)
	}
	projects := as[document.ProjectList](test, sectionTitled(test, printed, "Projects").Blocks[0])
	for _, project := range projects.Featured {
		described += len(project.Description)
	}
	for _, project := range projects.Told {
		described += len(project.Description)
	}
	if described > 0 {
		test.Errorf("the CV holds %d descriptions' parts, want none", described)
	}
}
