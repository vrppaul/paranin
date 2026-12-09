package compose

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/routes"
	"github.com/vrppaul/paranin/internal/words"
)

// Every fact of the profile a person reads reaches the résumé, as a phrase of its own: a face that shows every
// phrase shows every fact.
func TestEveryFactOfTheProfileReachesTheResume(test *testing.T) {
	phrases := document.Phrases(Resume(fixtures.LoadedContent(test), nil, nil))
	cases := []struct {
		name string
		want string
	}{
		{name: "the name", want: "Mira Example"},
		{name: "the title", want: "Software Engineer"},
		{name: "where the author works from", want: "remote across Europe"},
		{name: "the summary", want: "Writes software for people who read it."},
		{name: "a fact's label", want: "focus"},
		{name: "a fact's value", want: "5 years"},
		{name: "a gap", want: "[what came of it, in numbers]"},
		{name: "the work the author looks for", want: "work on a "},
		{name: "the mail address", want: "mira@example.test"},
		{name: "a profile's label", want: "GitHub"},
		{name: "a profile's address as written", want: "github.test/mira"},
		{name: "the ssh command", want: "ssh example.test"},
		{name: "a company", want: "Northwind"},
		{name: "a role", want: "Senior Engineer"},
		{name: "a point", want: "Wrote the first parser"},
		{name: "a role's technology", want: "Docker"},
		{name: "a role's description", want: "Joined a team of four that ran a "},
		{name: "the experience's line", want: "Ships tools a team "},
		{name: "a skill the experience puts forward", want: "Go"},
		{name: "a highlighted result", want: "queue"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if !slices.Contains(phrases, testCase.want) {
				test.Errorf("phrases = %q, want one %q", phrases, testCase.want)
			}
		})
	}
}

// The résumé's parts stand in one order, decided once here, which every face follows: three sections, each under the
// site's word for it, about the author, their experience and their projects (DESIGN.md, Pages).
func TestTheResumeKeepsOneOrder(test *testing.T) {
	got := []string{}
	for _, block := range Resume(fixtures.LoadedContent(test), nil, nil).Blocks {
		got = append(got, titleOf(test, as[document.Section](test, block)))
	}
	if want := []string{"About", "Experience", "Projects"}; !slices.Equal(got, want) {
		test.Errorf("sections = %q, want %q", got, want)
	}
}

// The résumé's first section, about the author, holds the summary, the facts, and the ways to reach them, which the
// first screen places, and nothing more.
func TestTheAboutSectionHoldsTheSummaryTheFactsAndTheWays(test *testing.T) {
	about := sectionTitled(test, Resume(fixtures.LoadedContent(test), nil, nil), "About").Blocks
	got := make([]string, 0, len(about))
	for _, block := range about {
		got = append(got, fmt.Sprintf("%T", block))
	}
	if want := []string{"document.Paragraph", "document.Facts", "document.Facts"}; !slices.Equal(got, want) {
		test.Fatalf("the about section holds %q, want %q", got, want)
	}
	if ways := as[document.Facts](test, about[len(about)-1]).Kind; ways != document.FactsWays {
		test.Errorf("the about section's last facts are of kind %d, want the ways' kind, %d", ways, document.FactsWays)
	}
}

// A fact that names the profile's languages in place of a value reads as them, joined by commas.
func TestAFactDrawnFromTheLanguagesReadsAsThem(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	snapshot.Profile.Languages = []content.Language{{Name: "English"}, {Name: "Czech"}}
	about := sectionTitled(test, Resume(snapshot, nil, nil), snapshot.Own.Words.About)
	got := []string{}
	for _, fact := range as[document.Facts](test, about.Blocks[1]).List {
		if fact.Label == "languages" {
			got = append(got, document.PlainText(fact.Value))
		}
	}
	if want := []string{"English, Czech"}; !slices.Equal(got, want) {
		test.Errorf("the languages fact reads %q, want %q", got, want)
	}
}

// The author's status leads the about section's facts, before the profile's own, under the site's word for it: a dot
// and the site's words for being open, then the work looked for and the month he is free from, as a month a face
// writes; or a ring and the site's words for not looking alone.
func TestTheStatusLeadsTheFacts(test *testing.T) {
	// the work the fixture's author looks for, its marks gone, and the month he is free from
	const fixtureLookingFor = "work on a small team"
	freeFrom := document.KnownMonth{Start: firstMoment(2027, time.March)}
	open := fixtures.LoadedContent(test).Profile.Availability
	cases := []struct {
		name         string
		availability content.Availability
		wantMark     document.StatusMark
		// the words the value holds, the site's of its own and what the profile hands in
		wantWords func(siteWords words.Words) []string
		wantMonth bool
	}{
		{
			name: "open to offers", availability: open,
			wantMark:  document.StatusMark{Open: true},
			wantWords: func(siteWords words.Words) []string { return []string{siteWords.OpenToOffers, fixtureLookingFor} },
			wantMonth: true,
		},
		{
			name: "not looking", availability: content.Availability{Open: false, LookingFor: "", From: content.Month{}},
			wantMark:  document.StatusMark{Open: false},
			wantWords: func(siteWords words.Words) []string { return []string{siteWords.NotLooking} },
			wantMonth: false,
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot := fixtures.LoadedContent(test)
			snapshot.Profile.Availability = testCase.availability
			siteWords := snapshot.Own.Words
			about := sectionTitled(test, Resume(snapshot, nil, nil), siteWords.About)
			facts := as[document.Facts](test, about.Blocks[1]).List
			if len(facts) != len(snapshot.Profile.Facts)+1 || facts[0].Label != siteWords.Status || facts[1].Label != snapshot.Profile.Facts[0].Label {
				test.Fatalf("the facts are %+v, want the status under %q, then the profile's", facts, siteWords.Status)
			}
			status := facts[0].Value
			if len(status) == 0 || status[0] != testCase.wantMark {
				test.Errorf("the status = %+v, want it to open with %+v", status, testCase.wantMark)
			}
			text := document.PlainText(status)
			for _, want := range testCase.wantWords(siteWords) {
				if !strings.Contains(text, want) {
					test.Errorf("the status reads %q, want %q in it", text, want)
				}
			}
			if holds := slices.Contains(status, document.Span(freeFrom)); holds != testCase.wantMonth {
				test.Errorf("the status = %+v holds the month %+v: %t, want %t", status, freeFrom, holds, testCase.wantMonth)
			}
		})
	}
}

// The experience section holds one experience, which opens with its head, its line and the skills it puts forward,
// each by its name, in the profile's order, leading to the tab filtered by it where a role names it and nowhere where
// none does; its roles come after.
func TestTheExperienceOpensWithItsLineAndTheSkillsPutForward(test *testing.T) {
	blocks := sectionTitled(test, Resume(fixtures.LoadedContent(test), nil, nil), "Experience").Blocks
	if len(blocks) != 1 {
		test.Fatalf("the experience section holds %d blocks, want one experience", len(blocks))
	}
	experience := as[document.Experience](test, blocks[0])
	if len(experience.Roles) != 2 {
		test.Errorf("the experience holds %d roles, want the profile's 2", len(experience.Roles))
	}
	head := experience.Head
	want := document.ExperienceHead{
		Line:         []document.Span{document.Text{Text: "Ships tools a team "}, document.Highlight{Spans: []document.Span{document.Text{Text: "leans on"}}}, document.Text{Text: " every day."}},
		Technologies: []document.Technology{experienceTechnology("Go", "go"), leadingNowhere("Rust")},
		AllRoles:     nil,
	}
	if !reflect.DeepEqual(head, want) {
		test.Errorf("the experience's head = %+v, want %+v", head, want)
	}
}

// The experience ends with the mail, the CV, the profiles and the projects with a page, none where none has
// (ExperienceEnd).
func TestTheExperienceEndsWithTheWaysToTheAuthorAndTheProjectPages(test *testing.T) {
	contact := document.Contact{Title: []document.Span{document.Text{Text: "contact"}}, Mail: document.Mail{Address: "mira@example.test"}}
	linked := []document.Link{
		{Target: document.PageOf(document.PageCV), Spans: []document.Span{document.Text{Text: routes.CVName}}},
		{Target: document.Address{URL: "https://github.test/mira"}, Spans: []document.Span{document.Text{Text: "GitHub"}}},
	}
	panes := &document.ProjectPanes{
		Title: []document.Span{document.Text{Text: "projects"}},
		All:   document.Link{Target: document.Page{Kind: document.PageResume, Slug: "", Tab: "projects"}, Spans: []document.Span{document.Text{Text: "all projects"}}},
		List: []document.OtherProject{
			{
				Name: []document.Span{document.Text{Text: "tidy-tool"}}, Tagline: []document.Span{document.Text{Text: "Tidies files."}},
				Stack: []string{"Lua", "Penlight", "LPeg"}, Page: document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: ""},
			},
			{
				Name: []document.Span{document.Text{Text: "tame-tool"}}, Tagline: []document.Span{document.Text{Text: "Tames files."}},
				Stack: []string{"Go"}, Page: document.Page{Kind: document.PageProject, Slug: "tame-tool", Tab: ""},
			},
		},
	}
	cases := []struct {
		name     string
		snapshot *content.Snapshot
		want     *document.ExperienceEnd
	}{
		{name: "projects with a page", snapshot: fixtures.WithTwoProjectPages(test), want: &document.ExperienceEnd{Contact: contact, Ways: linked, Projects: panes, Blog: nil}},
		{name: "no project with a page", snapshot: withNoProjectPage(test), want: &document.ExperienceEnd{Contact: contact, Ways: linked, Projects: nil, Blog: nil}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := experienceOf(test, Resume(testCase.snapshot, nil, nil)).End; !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("the experience ends with %+v, want %+v", got, testCase.want)
			}
		})
	}
}

// withNoProjectPage is the fixture content, loaded, with its one project of a page of its own left out.
func withNoProjectPage(test *testing.T) *content.Snapshot {
	test.Helper()
	snapshot := *fixtures.LoadedContent(test)
	snapshot.Profile.Projects.List = slices.DeleteFunc(slices.Clone(snapshot.Profile.Projects.List), func(project content.Project) bool {
		return project.Level == content.ProjectFeatured
	})
	return &snapshot
}

// experienceOf is the one experience a résumé's experience section holds, or the test's end where it holds another.
func experienceOf(test *testing.T, resume document.Document) document.Experience {
	test.Helper()
	return as[document.Experience](test, sectionTitled(test, resume, "Experience").Blocks[0])
}

// A role's months reach the document typed, so each face writes them its own way, and a role still held stays
// current.
func TestEachRoleKeepsItsPeriod(test *testing.T) {
	_, sections := document.SectionsOf(Resume(fixtures.LoadedContent(test), nil, nil).Blocks)
	got := []document.Period{}
	for _, role := range document.BriefOf(sections).Roles {
		got = append(got, role.Period)
	}
	want := []document.Period{
		{Start: document.KnownMonth{Start: firstMoment(2023, time.April)}, End: document.CurrentMonth{Text: "present"}},
		{Start: document.KnownMonth{Start: firstMoment(2020, time.January)}, End: document.KnownMonth{Start: firstMoment(2023, time.March)}},
	}
	if !reflect.DeepEqual(got, want) {
		test.Errorf("periods = %+v, want %+v", got, want)
	}
}

// A role's technologies are the skills whose sources name its company, in the profile's order of groups and skills,
// a skill still being learnt among them, each leading to the experience's tab filtered by its slug; none where no
// skill's sources name it.
func TestARolesTechnologiesAreTheSkillsItsCompanyIsASourceOf(test *testing.T) {
	_, sections := document.SectionsOf(Resume(fixtures.LoadedContent(test), nil, nil).Blocks)
	got := map[string][]document.Technology{}
	for _, role := range document.BriefOf(sections).Roles {
		got[document.PlainText(role.Title)] = role.Technologies
	}
	want := map[string][]document.Technology{
		"Northwind": {
			experienceTechnology("Go", "go"), experienceTechnology("Shell scripts for the build machines", "shell-scripts-for-the-build-machines"),
			experienceTechnology("Docker", "docker"),
		},
		"Southwind": {},
	}
	if !reflect.DeepEqual(got, want) {
		test.Errorf("technologies by company = %+v, want %+v", got, want)
	}
}

// experienceTechnology is a technology by its name, leading to the experience's tab filtered by its slug, as the
// whole tab names it, current nowhere.
func experienceTechnology(name, slug string) document.Technology {
	return document.Technology{Name: name, View: experienceTab().FilteredBy(slug), Current: false}
}

// experienceTab is the fixture's experience tab, by its title's slug.
func experienceTab() document.Page {
	return document.Page{Kind: document.PageResume, Slug: "", Tab: "experience"}
}

// leadingNowhere is a technology by its name that no role names, so it leads to no view.
func leadingNowhere(name string) document.Technology {
	return document.Technology{Name: name, View: document.PageOf(document.PageNone), Current: false}
}

// Every link of the résumé and of a project's page leads where the profile says: a face writes the address, but
// never chooses it.
func TestEveryLinkLeadsWhereTheProfileSays(test *testing.T) {
	documents := DocumentsOf(SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Pages)
	resume := fixtures.DocumentOf(test, documents, document.Page{Kind: document.PageResume, Slug: "", Tab: ""})
	project := fixtures.DocumentOf(test, documents, document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: ""})
	ways := waysOf(test, resume)
	cases := []struct {
		name string
		got  document.Target
		want document.Target
	}{
		{name: "the mail address", got: linkTarget(test, factLabelled(test, ways, "mail").Value), want: document.Mail{Address: "mira@example.test"}},
		{name: "a public profile", got: linkTarget(test, factLabelled(test, ways, "GitHub").Value), want: document.Address{URL: "https://github.test/mira"}},
		{name: "a project's page to its code", got: fixtures.KindOf[document.HeadProject](test, project.Head).Project.Repository.Address, want: document.Address{URL: "https://github.test/mira/tidy"}},
		{name: "a project's page to its newest release", got: fixtures.KindOf[document.HeadProject](test, project.Head).Project.Release.Latest.Target, want: document.Address{URL: "https://github.test/mira/tidy/releases/latest"}},
		{name: "a project's page to its releases' history", got: fixtures.KindOf[document.HeadProject](test, project.Head).Project.Release.Changelog.Target, want: document.Address{URL: "https://github.test/mira/tidy/blob/HEAD/CHANGELOG.md"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if testCase.got != testCase.want {
				test.Errorf("target = %+v, want %+v", testCase.got, testCase.want)
			}
		})
	}
}

// The résumé's projects stand as one list at their levels, each level in the profile's order: under the line the
// author gives them, a featured project by its name, line, description, what it is made of, its language first, its
// page and its repository; an auxiliary one by its name, line and repository; one told in words by its name, line and
// description.
func TestTheProjectsStandAtTheirLevels(test *testing.T) {
	got := sectionTitled(test, Resume(fixtures.LoadedContent(test), nil, nil), "Projects").Blocks
	want := []document.Block{document.ProjectList{
		Line: []document.Span{
			document.Text{Text: "Small tools, each doing "},
			document.Highlight{Spans: []document.Span{document.Text{Text: "one thing"}}},
			document.Text{Text: " well."},
		},
		Featured: []document.FeaturedProject{{
			Name:    []document.Span{document.Text{Text: "tidy-tool"}},
			Tagline: []document.Span{document.Text{Text: "Tidies files."}},
			Description: []document.Span{
				document.Text{Text: "A tool that "}, document.Highlight{Spans: []document.Span{document.Text{Text: "tidies files"}}}, document.Text{Text: "."},
			},
			Stack:      []string{"Lua", "Penlight", "LPeg"},
			Page:       document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: ""},
			Repository: &document.Address{URL: "https://github.test/mira/tidy"},
		}},
		Auxiliary: []document.AuxiliaryProject{{
			Name:       []document.Span{document.Text{Text: "trim-tool"}},
			Tagline:    []document.Span{document.Text{Text: "Trims space at a line's end."}},
			Repository: document.Address{URL: "https://github.test/mira/trim"},
		}},
		Told: []document.ToldProject{{
			Name:        []document.Span{document.Text{Text: "other-tool"}},
			Tagline:     []document.Span{document.Text{Text: "Sorted mail by its sender."}},
			Description: []document.Span{document.Text{Text: "A tool that ran for a year, until no mail came for it to sort."}},
			Stack:       []string{"Perl", "Procmail"},
		}},
	}}
	if !reflect.DeepEqual(got, want) {
		test.Errorf("the projects' section holds %+v, want %+v", got, want)
	}
}

// Every fact of a project the profile gives reaches its page, as a phrase of its own: a face that shows every phrase
// shows every fact.
func TestEveryFactOfAProjectReachesItsPage(test *testing.T) {
	project := fixtures.DocumentOf(test, DocumentsOf(SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Pages), document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: ""})
	phrases := document.Phrases(project)
	cases := []struct {
		name string
		want string
	}{
		{name: "its name", want: "tidy-tool"},
		{name: "its tagline", want: "Tidies files."},
		{name: "its language", want: "Lua"},
		{name: "what it is built on", want: "LPeg"},
		{name: "its repository", want: "https://github.test/mira/tidy"},
		{name: "its install command", want: "go install example.test/tidy@latest"},
		{name: "a later install's note", want: "On a machine with no Go"},
		{name: "a later install's command", want: "curl -fsSL https://example.test/tidy.sh | sh"},
		{name: "the link to its newest release", want: "latest"},
		{name: "the link to its releases' history", want: "changelog"},
		{name: "its licence", want: "MIT"},
		{name: "a section's paragraph", want: "Files were untidy."},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if !slices.Contains(phrases, testCase.want) {
				test.Errorf("phrases = %q, want one %q", phrases, testCase.want)
			}
		})
	}
}

// A project's section holds its paragraphs, then its points, their marks read, then its side: its clip, its still
// beside the project's page, where it plays and what it shows; then its links, in their order, each leading to its
// address by its name, with its line.
func TestAProjectsSectionHoldsItsWordsThenItsSide(test *testing.T) {
	tidyTool := document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: ""}
	project := fixtures.DocumentOf(test, DocumentsOf(SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Pages), tidyTool)
	got := sectionTitled(test, project, "How it tidies").Blocks
	want := []document.Block{
		document.Paragraph{Spans: []document.Span{document.Code{Text: "tidy ."}, document.Text{Text: " reads each file once."}}},
		document.Points{List: []document.Point{
			{Spans: []document.Span{document.Text{Text: "Sorts the lines"}}},
			{Spans: []document.Span{document.Text{Text: "Keeps the "}, document.Highlight{Spans: []document.Span{document.Text{Text: "blank"}}}, document.Text{Text: " ones"}}},
		}},
		document.Side{Blocks: []document.Block{document.Clip{
			Still:       document.File{Page: tidyTool, Name: "tidying.png"},
			StillWidth:  128,
			StillHeight: 72,
			Plays:       document.Address{URL: "https://github.test/mira/tidy#readme"},
			Shows:       []document.Span{document.Code{Text: "tidy ."}, document.Text{Text: " tidying a folder"}},
		}, document.Contents{Listings: []document.Listing{
			{Target: document.Address{URL: "https://github.test/mira/tidy"}, Title: []document.Span{document.Text{Text: "source"}}, Note: []document.Span{document.Text{Text: "where the code lives"}}},
			{Target: document.Address{URL: "https://docs.example.test/tidy"}, Title: []document.Span{document.Text{Text: "manual"}}, Note: []document.Span{document.Text{Text: "every flag it takes"}}},
		}}}},
	}
	if !reflect.DeepEqual(got, want) {
		test.Errorf("the section's blocks = %+v, want %+v", got, want)
	}
}

// A project's page holds its story's sections, then its details after them, each section named by its title, as a
// post's headings are, so a link reaches it; two of one title are named apart, a detail and a section of the story too.
func TestAProjectsDetailsFollowItsStoryEachNamedApart(test *testing.T) {
	snapshot := *fixtures.LoadedContent(test)
	snapshot.Profile.Projects.List = slices.Clone(snapshot.Profile.Projects.List)
	tidy := &snapshot.Profile.Projects.List[slices.IndexFunc(snapshot.Profile.Projects.List, func(project content.Project) bool { return project.Slug == "tidy-tool" })]
	again := content.Section{Title: "Why", Paragraphs: []string{"Files were untidy again."}, Points: nil, Links: nil}
	tidy.Sections, tidy.Details = append(slices.Clone(tidy.Sections), again), append(slices.Clone(tidy.Details), again)
	project := fixtures.DocumentOf(test, DocumentsOf(SiteOf(Prepare(&snapshot), publicOnTheDay()).Pages), document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: ""})
	last := len(project.Blocks) - 1
	story := []string{}
	for _, block := range project.Blocks[:last] {
		story = append(story, as[document.Section](test, block).Name)
	}
	details := []string{}
	for _, section := range as[document.Reference](test, project.Blocks[last]).Sections {
		details = append(details, section.Name)
	}
	if wantStory, wantDetails := []string{"why", "how-it-tidies", "why-2"}, []string{"flags", "why-3"}; !slices.Equal(story, wantStory) || !slices.Equal(details, wantDetails) {
		test.Errorf("the story's sections = %q and the details = %q, want %q and %q", story, details, wantStory, wantDetails)
	}
}

// What tells about a project in its head: what it is made of, where its releases are read, its licence
type toldAbout struct {
	stack []string
	// whether the head names a release whose links lead to the newest release and to the history
	release bool
	licence string
}

// A project's head tells about the project as DESIGN.md's ProjectHead does: what it is made of, each name whole, its
// language first; its newest release and their history, each a link by the site's word; its licence. What the profile
// does not give is left out.
func TestAProjectsHeadTellsAboutTheProject(test *testing.T) {
	tidyTool := document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: ""}
	latest := document.Address{URL: "https://github.test/mira/tidy/releases/latest"}
	changelog := document.Address{URL: "https://github.test/mira/tidy/blob/HEAD/CHANGELOG.md"}
	cases := []struct {
		name     string
		snapshot *content.Snapshot
		want     toldAbout
	}{
		{name: "a project the profile tells all of", snapshot: fixtures.LoadedContent(test), want: toldAbout{stack: []string{"Lua", "Penlight", "LPeg"}, release: true, licence: "MIT"}},
		{name: "a project that names no language", snapshot: withoutLanguages(fixtures.LoadedContent(test)), want: toldAbout{stack: []string{"Penlight", "LPeg"}, release: true, licence: "MIT"}},
		{name: "a project the profile tells nothing of", snapshot: withoutAbout(fixtures.LoadedContent(test)), want: toldAbout{stack: nil, release: false, licence: ""}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			project := fixtures.KindOf[document.HeadProject](test, fixtures.DocumentOf(test, DocumentsOf(SiteOf(Prepare(testCase.snapshot), publicOnTheDay()).Pages), tidyTool).Head).Project
			release := project.Release != nil && project.Release.Latest.Target == latest && project.Release.Changelog.Target == changelog
			if got := (toldAbout{stack: project.Stack, release: release, licence: project.Licence}); !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("what tidy-tool's head tells of it = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

// A project's head says how to get the project: its install's command, then each other way with its note, which says
// when to take it instead, in the profile's order.
func TestAProjectsHeadSaysEachWayToInstallTheProject(test *testing.T) {
	project := fixtures.KindOf[document.HeadProject](test, fixtures.DocumentOf(test, DocumentsOf(SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Pages), document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: ""}).Head).Project
	const wantInstall = "go install example.test/tidy@latest"
	wantAlternatives := []document.Alternative{
		{Note: []document.Span{document.Text{Text: "On a machine with no Go"}}, Command: "curl -fsSL https://example.test/tidy.sh | sh"},
	}
	if project.Install != wantInstall || !reflect.DeepEqual(project.Alternatives, wantAlternatives) {
		test.Errorf("the ways to install tidy-tool = %q and %+v, want %q and %+v", project.Install, project.Alternatives, wantInstall, wantAlternatives)
	}
}

// Where a project's page leads its reader at its end: the other projects and the author's mail
type pageEnd struct {
	others  *document.ProjectPanes
	contact document.Contact
}

// A project's page ends with the other projects with a page, none where there are none, and the mail (ProjectEnd).
func TestAProjectsPageEndsWhereItsReaderGoesNext(test *testing.T) {
	tidyTool := document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: ""}
	tame := document.OtherProject{
		Name: []document.Span{document.Text{Text: "tame-tool"}}, Tagline: []document.Span{document.Text{Text: "Tames files."}},
		Stack: []string{"Go"}, Page: document.Page{Kind: document.PageProject, Slug: "tame-tool", Tab: ""},
	}
	others := &document.ProjectPanes{
		Title: []document.Span{document.Text{Text: "Other projects"}},
		All:   document.Link{Target: document.Page{Kind: document.PageResume, Slug: "", Tab: "projects"}, Spans: []document.Span{document.Text{Text: "all projects"}}},
		List:  []document.OtherProject{tame},
	}
	contact := document.Contact{Title: []document.Span{document.Text{Text: "contact"}}, Mail: document.Mail{Address: "mira@example.test"}}
	cases := []struct {
		name     string
		snapshot *content.Snapshot
		want     pageEnd
	}{
		{name: "another project with a page", snapshot: fixtures.WithTwoProjectPages(test), want: pageEnd{others: others, contact: contact}},
		{name: "no other", snapshot: fixtures.LoadedContent(test), want: pageEnd{others: nil, contact: contact}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			pages := DocumentsOf(SiteOf(Prepare(testCase.snapshot), publicOnTheDay()).Pages)
			project := fixtures.KindOf[document.HeadProject](test, fixtures.DocumentOf(test, pages, tidyTool).Head).Project
			if got := (pageEnd{others: project.Others, contact: project.Contact}); !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("tidy-tool's page ends with %+v, want %+v", got, testCase.want)
			}
		})
	}
}

// What a case writes of the fixture to show the series about a project: the fixture's series' file and the lines a
// case writes over, the fixture post's releases, and a newer part, its file and its text, out before the tests' day,
// covering three releases
const (
	fixtureSeriesFile    = "series/reading.yaml"
	fixtureSeriesParts   = "posts: [reading-slowly]"
	fixtureSeriesProject = "project: tidy-tool\n"
	fixturePostReleases  = "releases: [1.0.0, 1.1.0]\n"
	newerPartFile        = "posts/reading-fast/post.en.md"
	newerPartText        = "---\nid: 3\ntitle: Reading fast\ndescription: Why a page read fast is read again.\nstatus: published\n" +
		"published: " + later + "\nreleases: [1.2.0, 1.2.1, 1.3.0]\n---\nIts text.\n"
)

// seenSeriesTile is a part of a series as a project's page shows it, as a test reads it: what the blog's list would
// read of it, and the releases it covers.
type seenSeriesTile struct {
	listed   seenListed
	releases document.ReleaseRange
}

// seenProjectSeries is a series about a project as its page shows it, as a test reads it: its title, the way to its
// group on the blog's list, and its parts.
type seenProjectSeries struct {
	title string
	all   document.Link
	parts []seenSeriesTile
}

// A project's page ends with each series about it with a part out, under its title, the way to its group on the list
// by series saying how many parts the group holds, and its parts out, newest first, each by its part, its title and
// the first and the last release it covers, or the one, with no series' title and no tags; a draft is left out, and a
// series with no part out, or none about the project, shows nothing.
func TestAProjectsPageEndsWithItsSeries(test *testing.T) {
	tidyTool := document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: ""}
	group := document.Anchor{Page: document.PageOf(document.PageBlogSeries), Name: fixtureSeriesName}
	slowly := seenSeriesTile{
		listed: seenListed{
			readiness: outAt(test, fixturePostSlug, fixturePostMoment), title: fixturePostTitle, part: "part 1", series: "", seriesName: fixtureSeriesName, tags: "",
		},
		releases: document.ReleaseRange{First: "1.0.0", Last: "1.1.0"},
	}
	slowlyOfOneRelease := slowly
	slowlyOfOneRelease.releases = document.ReleaseRange{First: "1.0.0", Last: ""}
	fast := seenSeriesTile{
		listed:   seenListed{readiness: outAt(test, "reading-fast", later), title: "Reading fast", part: "part 2", series: "", seriesName: fixtureSeriesName, tags: ""},
		releases: document.ReleaseRange{First: "1.2.0", Last: "1.3.0"},
	}
	cases := []struct {
		name   string
		change func(*testing.T, string)
		want   []seenProjectSeries
	}{
		{
			name: "the fixture's series, a part out and one to come", change: fixtures.KeepFolder,
			want: []seenProjectSeries{{title: fixtureSeriesTitle, all: partsInTheBlog(group, "all 2 parts in the blog"), parts: []seenSeriesTile{slowly}}},
		},
		{
			name: "a newer part and a draft between them", change: newerPartAndDraft,
			want: []seenProjectSeries{{title: fixtureSeriesTitle, all: partsInTheBlog(group, "all 3 parts in the blog"), parts: []seenSeriesTile{fast, slowly}}},
		},
		{
			name: "a part covering one release", change: fixturePostOfOneRelease,
			want: []seenProjectSeries{{title: fixtureSeriesTitle, all: partsInTheBlog(group, "all 2 parts in the blog"), parts: []seenSeriesTile{slowlyOfOneRelease}}},
		},
		{name: "a series of a draft alone", change: seriesOfADraft, want: []seenProjectSeries{}},
		{name: "no series about the project", change: seriesAboutNoProject, want: []seenProjectSeries{}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := fixtures.Copy(test, fixtures.ContentFolder(test))
			testCase.change(test, folder)
			pages := DocumentsOf(SiteOf(Prepare(fixtures.LoadedFrom(test, folder)), publicOnTheDay()).Pages)
			project := fixtures.KindOf[document.HeadProject](test, fixtures.DocumentOf(test, pages, tidyTool).Head).Project
			got := []seenProjectSeries{}
			for _, series := range project.Series {
				got = append(got, seenProjectSeriesOf(series))
			}
			if !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("tidy-tool's page shows the series %+v, want %+v", got, testCase.want)
			}
		})
	}
}

// partsInTheBlog is the way to a series' group on the blog's list by series, in words a case writes.
func partsInTheBlog(group document.Anchor, words string) document.Link {
	return document.Link{Target: group, Spans: []document.Span{document.Text{Text: words}}}
}

// seenProjectSeriesOf is a series about a project as a test reads it.
func seenProjectSeriesOf(series document.ProjectSeries) seenProjectSeries {
	parts := []seenSeriesTile{}
	for _, post := range series.Posts {
		parts = append(parts, seenSeriesTile{listed: seenListedOf(post), releases: post.Releases})
	}
	return seenProjectSeries{title: document.PlainText(series.Title), all: series.All, parts: parts}
}

// newerPartAndDraft writes a newer part of the fixture's series after the fixture's draft, which it names between the
// two.
func newerPartAndDraft(test *testing.T, folder string) {
	fixtures.WriteIn(test, folder, newerPartFile, newerPartText)
	fixtures.ReplaceIn(test, folder, fixtureSeriesFile, fixtureSeriesParts, "posts: [reading-slowly, notes-on-tools, reading-fast]")
}

// fixturePostOfOneRelease makes the fixture's post cover its first release alone.
//
//wrapper:a case of the table names the change it writes
func fixturePostOfOneRelease(test *testing.T, folder string) {
	fixtures.ReplaceIn(test, folder, fixturePostFile, fixturePostReleases, "releases: [1.0.0]\n")
}

// seriesOfADraft makes the fixture's series hold the fixture's draft alone, its post covering no release.
func seriesOfADraft(test *testing.T, folder string) {
	fixtures.ReplaceIn(test, folder, fixturePostFile, fixturePostReleases, "")
	fixtures.ReplaceIn(test, folder, fixtureSeriesFile, fixtureSeriesParts, "posts: [notes-on-tools]")
}

// seriesAboutNoProject makes the fixture's series about no project, its post covering no release.
func seriesAboutNoProject(test *testing.T, folder string) {
	fixtures.ReplaceIn(test, folder, fixturePostFile, fixturePostReleases, "")
	fixtures.ReplaceIn(test, folder, fixtureSeriesFile, fixtureSeriesProject, "")
}

// The index lists each page under the site's word for its kind, by the title and the line its own page opens
// with, so an agent finds each page by what it is called there; the CV after the résumé, by its file's name.
func TestTheIndexListsEachPageUnderItsWord(test *testing.T) {
	index := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Index
	cases := []struct {
		name    string
		section string
		want    []document.Listing
	}{
		{name: "the résumé and the CV", section: "Résumé", want: []document.Listing{
			{
				Target: document.Page{Kind: document.PageResume, Slug: "", Tab: ""},
				Title:  []document.Span{document.Text{Text: "Mira Example"}},
				Note: []document.Span{document.Parts{List: [][]document.Span{
					{document.Text{Text: "Software Engineer"}}, {document.Text{Text: "Go"}},
				}}},
			},
			{
				Target: document.PageOf(document.PageCV), Title: []document.Span{document.Text{Text: routes.CVName}},
				Note: []document.Span{document.Text{Text: "The résumé as a PDF."}},
			},
		}},
		{name: "the projects' pages", section: "Projects", want: []document.Listing{{
			Target: document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: ""},
			Title:  []document.Span{document.Text{Text: "tidy-tool"}},
			Note:   []document.Span{document.Text{Text: "Tidies files."}},
		}}},
		{name: "a notice, under its title", section: "Privacy", want: []document.Listing{{
			Target: document.NoticePage("privacy"),
			Title:  []document.Span{document.Text{Text: "Privacy"}},
			Note:   []document.Span{document.Text{Text: "What the site keeps of its readers, why and for how long."}},
		}}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := contentsOf(test, sectionTitled(test, index, testCase.section)).Listings; !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("listings under %q = %+v, want %+v", testCase.section, got, testCase.want)
			}
		})
	}
}

// The index lists the résumé, the CV after it, and every project's page compose makes, in the order it makes them: a
// project's page added to the site is a page added to the index.
func TestTheIndexListsEveryPageComposeMakes(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	index := SiteOf(Prepare(snapshot), publicOnTheDay()).Index
	got := []document.Target{}
	for _, title := range []string{"Résumé", "Projects"} {
		for _, listed := range contentsOf(test, sectionTitled(test, index, title)).Listings {
			got = append(got, listed.Target)
		}
	}
	want := []document.Target{}
	for _, page := range DocumentsOf(SiteOf(Prepare(snapshot), publicOnTheDay()).Pages) {
		want = append(want, page.Head.Page)
	}
	// the résumé first, the CV after it
	want = slices.Insert(want, 1, document.Target(document.PageOf(document.PageCV)))
	if !slices.Equal(got, want) {
		test.Errorf("listed pages = %+v, want the pages compose makes, %+v", got, want)
	}
}

// seenListing is a page the index lists as a test reads it: the page, its title and its line.
type seenListing struct {
	target document.Target
	title  string
	note   string
}

// The index lists the blog under its name as a title writes it: the blog's list in each grouping, by its title naming
// the grouping and by the grouping's line, then each post the list names, newest first, by its title and its
// description; never a draft, a post unlisted or one that comes later than its reader.
func TestTheIndexListsTheBlogsListsThenEveryPostListedNewestFirst(test *testing.T) {
	posts := []writtenPost{
		{slug: "first", id: 3, status: "published", published: earlier, tags: ""},
		{slug: "toolbox", id: 4, status: "published", published: latest, tags: ""},
		{slug: "drafted", id: 5, status: "draft", published: later, tags: ""},
		{slug: "hidden", id: 7, status: "unlisted", published: later, tags: ""},
		{slug: "coming", id: 8, status: "published", published: afterTheDay, tags: ""},
	}
	index := SiteOf(Prepare(withPostsAndSeries(test, posts, nil)), publicOnTheDay()).Index
	// the two lists, by year and by series, stand first; their titles and lines are the site's words, read by target alone
	const lists = 2
	wantLists := []document.Target{document.PageOf(document.PageBlog), document.PageOf(document.PageBlogSeries)}
	wantPosts := []seenListing{
		{target: document.Page{Kind: document.PagePost, Slug: "toolbox", Tab: ""}, title: "toolbox", note: "About toolbox."},
		{target: document.Page{Kind: document.PagePost, Slug: fixturePostSlug, Tab: ""}, title: fixturePostTitle, note: "Why a page read twice is read once."},
		{target: document.Page{Kind: document.PagePost, Slug: "first", Tab: ""}, title: "first", note: "About first."},
	}
	listings := contentsOf(test, sectionTitled(test, index, "Blog")).Listings
	if len(listings) < lists {
		test.Fatalf("listings under the blog = %+v, want the two lists first", listings)
	}
	gotLists, gotPosts := []document.Target{}, []seenListing{}
	for _, listed := range listings[:lists] {
		gotLists = append(gotLists, listed.Target)
	}
	for _, listed := range listings[lists:] {
		gotPosts = append(gotPosts, seenListing{target: listed.Target, title: document.PlainText(listed.Title), note: document.PlainText(listed.Note)})
	}
	if !reflect.DeepEqual(gotLists, wantLists) || !reflect.DeepEqual(gotPosts, wantPosts) {
		test.Errorf("listings under the blog = the lists %+v and the posts %+v, want %+v and %+v", gotLists, gotPosts, wantLists, wantPosts)
	}
}

// The projects' word stands in the index only where a project has a page to list under it, a featured one.
func TestTheIndexHasNoProjectsWhereNoProjectHasAPage(test *testing.T) {
	withoutPages := *fixtures.LoadedContent(test)
	withoutPages.Profile.Projects.List = slices.Clone(withoutPages.Profile.Projects.List)
	for index := range withoutPages.Profile.Projects.List {
		withoutPages.Profile.Projects.List[index].Level = content.ProjectTold
	}
	got := []string{}
	for _, block := range SiteOf(Prepare(&withoutPages), publicOnTheDay()).Index.Blocks {
		got = append(got, titleOf(test, as[document.Section](test, block)))
	}
	if want := []string{"Résumé", "Blog", "Блог", "Privacy"}; !slices.Equal(got, want) {
		test.Errorf("sections = %q, want %q", got, want)
	}
}

// The index lists the blog in each other language after the site's own, under its name in that language: its lists,
// each by the name its page's title gives it and its line, and its posts, by their titles and descriptions, all in
// that language, so an agent finds the posts a reader of it reads.
func TestTheIndexListsEachTranslationUnderItsName(test *testing.T) {
	index := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Index
	got := []seenListing{}
	for _, listed := range contentsOf(test, sectionTitled(test, index, "Блог")).Listings {
		got = append(got, seenListing{target: listed.Target, title: document.PlainText(listed.Title), note: document.PlainText(listed.Note)})
	}
	want := []seenListing{
		{target: document.PageOf(document.PageBlog).InLanguage(russian), title: "Блог", note: "Что читает автор, и как."},
		{target: document.PageOf(document.PageBlogSeries).InLanguage(russian), title: "Блог по сериям", note: "Посты блога по сериям."},
		{target: document.PostPage(fixturePostSlug).InLanguage(russian), title: "Медленное чтение", note: "Почему страницу, прочитанную дважды, читают один раз."},
	}
	if !reflect.DeepEqual(got, want) {
		test.Errorf("listings under the blog in Russian = %+v, want %+v", got, want)
	}
}

// Whose site it is, the site's words and every listing's title and line reach the index as phrases of their own:
// a face that shows every phrase lists every page.
func TestEveryPageReachesTheIndex(test *testing.T) {
	phrases := document.Phrases(SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Index)
	cases := []struct {
		name string
		want string
	}{
		{name: "the headline's words for a kind of work", want: "small tools"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if !slices.Contains(phrases, testCase.want) {
				test.Errorf("phrases = %q, want one %q", phrases, testCase.want)
			}
		})
	}
}

// Every document compose makes is in the language its words are written in, the fixture's English, so a face can
// name the language its reader reads.
func TestEveryDocumentIsInTheLanguageOfItsWords(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	site := SiteOf(Prepare(snapshot), publicOnTheDay())
	documents := slices.Concat(DocumentsOf(site.Pages), tabDocumentsOf(snapshot), []document.Document{site.Index})
	for _, composed := range documents {
		if got, want := composed.Head.Language, "en"; got != want {
			test.Errorf("the language of %+v = %q, want %q", composed.Head.Page, got, want)
		}
	}
}

// Each page a person reads has a description, for a search engine's snippet and a link's preview where it is
// shared: the résumé's its job in its city before its headline, a project's page's what the project does, a tab's the
// line it opens with, so no two tabs share one.
func TestEachPageHasADescription(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	documents := slices.Concat(DocumentsOf(SiteOf(Prepare(snapshot), publicOnTheDay()).Pages), tabDocumentsOf(snapshot))
	cases := []struct {
		name string
		page document.Page
		want string
	}{
		{name: "the résumé", page: document.Page{Kind: document.PageResume, Slug: "", Tab: ""}, want: "Software Engineer in Brno. Builds small tools that last."},
		{name: "a project's page", page: document.Page{Kind: document.PageProject, Slug: "tidy-tool", Tab: ""}, want: "A tool that tidies files."},
		{name: "the résumé's experience", page: document.Page{Kind: document.PageResume, Slug: "", Tab: "experience"}, want: "Ships tools a team leans on every day."},
		{name: "the résumé's projects", page: document.Page{Kind: document.PageResume, Slug: "", Tab: "projects"}, want: "Small tools, each doing one thing well."},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := document.PlainText(fixtures.DocumentOf(test, documents, testCase.page).Head.Description()); got != testCase.want {
				test.Errorf("the description of %+v = %q, want %q", testCase.page, got, testCase.want)
			}
		})
	}
}

// The résumé is described first by the job its title names first, in the city the author is based in, in the site's
// words, then by its headline: what a search engine reads first of the person, read off the profile's own facts; by
// the headline alone where the profile names no city.
func TestTheResumeIsDescribedByItsJobInItsCityFirst(test *testing.T) {
	cases := []struct {
		name  string
		start func(test *testing.T, folder string)
		want  string
	}{
		{name: "a profile naming its city", start: fixtures.KeepFolder, want: "Software Engineer in Brno. Builds small tools that last."},
		{name: "a profile naming no city", start: leaveTheCityOut, want: "Builds small tools that last."},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := fixtures.Copy(test, fixtures.ContentFolder(test))
			testCase.start(test, folder)
			resume := Resume(fixtures.LoadedFrom(test, folder), nil, nil)
			if got := document.PlainText(resume.Head.Description()); got != testCase.want {
				test.Errorf("the résumé's description = %q, want %q", got, testCase.want)
			}
		})
	}
}

// leaveTheCityOut takes the city the author is based in, and where they work from, which stands with it, out of the
// profile.
//
//wrapper:a case of the table names the change it starts with
func leaveTheCityOut(test *testing.T, folder string) {
	fixtures.ReplaceIn(test, folder, "profile.yaml", "  location: Brno\n  works_from: remote across Europe\n", "")
}

// The headline's words for each kind of work lead to the résumé's tab that holds that work, the experience's and the
// projects', and the words round them stand as the headline writes them (DESIGN.md, Pages).
func TestTheHeadlineLeadsEachKindOfWorkToItsTab(test *testing.T) {
	resume := Resume(fixtures.LoadedContent(test), nil, nil)
	experience := document.Page{Kind: document.PageResume, Slug: "", Tab: "experience"}
	projects := document.Page{Kind: document.PageResume, Slug: "", Tab: "projects"}
	want := []document.Span{
		document.Link{Target: experience, Spans: []document.Span{document.Text{Text: "Builds"}}},
		document.Text{Text: " "},
		document.Link{Target: projects, Spans: []document.Span{document.Text{Text: "small tools"}}},
		document.Text{Text: " that last."},
	}
	if got := resume.Head.Lead; !reflect.DeepEqual(got, want) {
		test.Errorf("the headline = %+v, want %+v", got, want)
	}
	tabs := []document.Page{}
	for _, tab := range tabDocuments(resume) {
		tabs = append(tabs, tab.Head.Page)
	}
	for _, page := range []document.Page{experience, projects} {
		if !slices.Contains(tabs, page) {
			test.Errorf("the résumé's tabs %+v hold no %+v", tabs, page)
		}
	}
}

// The résumé's head places the author (DESIGN.md, Pages): the city they are based in, then where they work from, each a
// part of its own a face joins with its own mark; the city alone where the profile says nowhere they work from. Each
// part holds what the profile says.
func TestTheResumeHeadSaysWhereTheAuthorWorksFrom(test *testing.T) {
	cases := []struct {
		name     string
		snapshot *content.Snapshot
		holds    []string
	}{
		{name: "a city and where they work from", snapshot: fixtures.LoadedContent(test), holds: []string{"Brno", "remote across Europe"}},
		{name: "a city alone", snapshot: withoutWorkingFrom(fixtures.LoadedContent(test)), holds: []string{"Brno"}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := fixtures.KindOf[document.HeadResume](test, Resume(testCase.snapshot, nil, nil).Head).Location.Parts(); !slices.EqualFunc(got, testCase.holds, strings.Contains) {
				test.Errorf("the place = %q, want one part holding each of %q", got, testCase.holds)
			}
		})
	}
}

// seenLatest are the latest posts the résumé ends with as a test reads them: the page the way to the list leads to, and
// the posts.
type seenLatest struct {
	list  document.Target
	posts []seenLatestPost
}

// seenLatestPost is a post the résumé ends with as a test reads it: the moment it came out, as RFC 3339 writes it, its
// title, and its page.
type seenLatestPost struct {
	out   string
	title string
	page  document.Page
}

// The résumé's first screen ends with the blog's latest posts out in the site's language as its reader reads the site,
// three at most, newest first, each by its day and its title alone, after the blog's name and the way to its list:
// never a draft, an unlisted post or one that comes later than its reader; and the experience ends with the blog
// (DESIGN.md, LatestPosts).
func TestTheResumeEndsWithTheLatestPostsOut(test *testing.T) {
	posts := []writtenPost{
		{slug: "first", id: 3, status: content.StatusPublished, published: earliest, tags: "reading"},
		{slug: "second", id: 4, status: content.StatusPublished, published: earlier, tags: ""},
		{slug: "newest", id: 5, status: content.StatusPublished, published: latest, tags: ""},
		{slug: "hidden", id: 6, status: content.StatusUnlisted, published: later, tags: ""},
		{slug: "drafted", id: 7, status: content.StatusDraft, published: later, tags: ""},
		{slug: "coming", id: 8, status: content.StatusPublished, published: afterTheDay, tags: ""},
	}
	want := seenLatest{
		list: document.PageOf(document.PageBlog),
		posts: []seenLatestPost{
			{out: "2026-11-21T09:00:00+01:00", title: "newest", page: document.PostPage("newest")},
			{out: "2026-11-10T09:00:00+01:00", title: fixturePostTitle, page: document.PostPage(fixturePostSlug)},
			{out: "2026-11-02T09:00:00+01:00", title: "second", page: document.PostPage("second")},
		},
	}
	resume := fixtures.DocumentOf(test, DocumentsOf(SiteOf(Prepare(withPostsAndSeries(test, posts, nil)), publicOnTheDay()).Pages), document.PageOf(document.PageResume))
	latest := fixtures.KindOf[document.HeadResume](test, resume.Head).Latest
	if latest == nil {
		test.Fatalf("the first screen ends with no latest posts, want %+v", want)
	}
	if got := seenLatestOf(*latest); !reflect.DeepEqual(got, want) {
		test.Errorf("the first screen's latest posts = %+v, want %+v", got, want)
	}
	if experienceOf(test, resume).End.Blog == nil {
		test.Errorf("the experience ends with no blog, want it to end with the latest posts %+v", want)
	}
}

// Where no post is out as its reader reads the site, neither the résumé's first screen nor its experience ends with the
// blog (DESIGN.md, LatestPosts).
func TestTheResumeEndsWithNoBlogWhereNoPostIsOut(test *testing.T) {
	// a day before the fixture's post comes out, when no post is out yet
	const beforeAnyPost = "2026-01-01T00:00+00:00"
	reader := Audience{At: fixtures.MomentOf(test, beforeAnyPost), Drafts: false}
	resume := fixtures.DocumentOf(test, DocumentsOf(SiteOf(Prepare(fixtures.LoadedContent(test)), reader).Pages), document.PageOf(document.PageResume))
	if latest := fixtures.KindOf[document.HeadResume](test, resume.Head).Latest; latest != nil {
		test.Errorf("the first screen's latest posts = %+v, want none", seenLatestOf(*latest))
	}
	if blog := experienceOf(test, resume).End.Blog; blog != nil {
		test.Errorf("the experience ends with the blog %+v, want none", blog)
	}
}

// seenLatestOf are the latest posts the résumé ends with as a test reads them.
func seenLatestOf(latest document.LatestPosts) seenLatest {
	seen := seenLatest{list: latest.All.Target, posts: []seenLatestPost{}}
	for _, post := range latest.Posts {
		seen.posts = append(seen.posts, seenLatestPost{out: post.Out.Published.Format(time.RFC3339), title: document.PlainText(post.Title), page: post.Out.Page})
	}
	return seen
}

// The latest posts are the list's newest tiles, which the experience ends with under a line of its own (ExperienceEnd).
func TestTheLatestPostsAreTheNewestTilesOfTheList(test *testing.T) {
	site := SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay())
	resume := fixtures.DocumentOf(test, DocumentsOf(site.Pages), document.PageOf(document.PageResume))
	listed := []document.ListedPost{}
	for _, block := range fixtures.DocumentOf(test, DocumentsOf(site.Own.Lists), document.PageOf(document.PageBlog)).Blocks {
		group, _ := document.GroupOf(block)
		listed = append(listed, group.Posts.List...)
	}
	latest := fixtures.KindOf[document.HeadResume](test, resume.Head).Latest
	if got := latest.Listed(); !reflect.DeepEqual(got, listed) {
		test.Errorf("the latest posts = %+v, want the list's %+v", got, listed)
	}
	want := &document.EndBlog{Line: []document.Span{document.Gap{Text: "[what the writer learns, in the blog]"}}, Latest: *latest}
	if got := experienceOf(test, resume).End.Blog; !reflect.DeepEqual(got, want) {
		test.Errorf("the experience ends with the blog %+v, want %+v", got, want)
	}
}

// The résumé's head greets the reader before the author's name.
func TestTheResumeHeadGreetsTheReader(test *testing.T) {
	documents := DocumentsOf(SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Pages)
	resume := fixtures.DocumentOf(test, documents, document.PageOf(document.PageResume))
	if greeting := fixtures.KindOf[document.HeadResume](test, resume.Head).Greeting; greeting == "" {
		test.Errorf("the résumé's greeting = %q, want one", greeting)
	}
}

// tabDocumentsOf are the documents of every tab past an opening of the documents a snapshot makes.
func tabDocumentsOf(snapshot *content.Snapshot) []document.Document {
	documents := []document.Document{}
	for _, composed := range SiteOf(Prepare(snapshot), publicOnTheDay()).Pages {
		documents = append(documents, composed.Tabs...)
	}
	return documents
}

// contentsOf are a section's contents, wherever compose put them.
func contentsOf(test *testing.T, section document.Section) document.Contents {
	for _, block := range section.Blocks {
		if contents, isContents := block.(document.Contents); isContents {
			return contents
		}
	}
	test.Fatalf("the section %+v lists no pages", section.Title)
	return document.Contents{Listings: nil}
}

// withoutLanguages is a snapshot whose projects name no language, the rest as it was.
func withoutLanguages(snapshot *content.Snapshot) *content.Snapshot {
	changed := *snapshot
	changed.Profile.Projects.List = slices.Clone(snapshot.Profile.Projects.List)
	for index := range changed.Profile.Projects.List {
		changed.Profile.Projects.List[index].Language = ""
	}
	return &changed
}

// withoutWorkingFrom is a snapshot whose author names no place they work from, the rest as it was.
func withoutWorkingFrom(snapshot *content.Snapshot) *content.Snapshot {
	changed := *snapshot
	changed.Profile.Person.WorksFrom = ""
	return &changed
}

// withoutAbout is a snapshot whose projects give nothing that tells about them: no language, stack, release or
// licence.
func withoutAbout(snapshot *content.Snapshot) *content.Snapshot {
	changed := *snapshot
	changed.Profile.Projects.List = slices.Clone(snapshot.Profile.Projects.List)
	for index := range changed.Profile.Projects.List {
		changed.Profile.Projects.List[index].Language = ""
		changed.Profile.Projects.List[index].Stack = nil
		changed.Profile.Projects.List[index].Release = nil
		changed.Profile.Projects.List[index].Licence = ""
	}
	return &changed
}

// waysOf are the ways to reach the author a page holds, the facts of their kind in any of its sections, found as a
// face finds them.
func waysOf(test *testing.T, page document.Document) []document.Fact {
	for _, block := range page.Blocks {
		// a block that is no section holds no block of its own
		section, _ := block.(document.Section)
		for _, inner := range section.Blocks {
			if facts, isFacts := inner.(document.Facts); isFacts && facts.Kind == document.FactsWays {
				return facts.List
			}
		}
	}
	test.Fatalf("the page %+v has no ways to reach its author", page.Head.Page)
	return nil
}

// factLabelled is the fact under a label.
func factLabelled(test *testing.T, facts []document.Fact, label string) document.Fact {
	for _, fact := range facts {
		if fact.Label == label {
			return fact
		}
	}
	test.Fatalf("no fact is labelled %q among %+v", label, facts)
	return document.Fact{Label: label, Value: nil}
}

// sectionTitled is a document's section under a title, wherever compose put it, nested in another or not.
func sectionTitled(test *testing.T, composed document.Document, title string) document.Section {
	if section, found := sectionIn(test, composed.Blocks, title); found {
		return section
	}
	test.Fatalf("the page %+v has no section %q", composed.Head.Page, title)
	return document.Section{Title: nil, Blocks: nil}
}

// sectionIn is the section under a title among blocks or the sections nested in them, and whether there is one.
func sectionIn(test *testing.T, blocks []document.Block, title string) (document.Section, bool) {
	for _, block := range blocks {
		section, isSection := block.(document.Section)
		if !isSection {
			continue
		}
		if titleOf(test, section) == title {
			return section, true
		}
		if nested, found := sectionIn(test, section.Blocks, title); found {
			return nested, true
		}
	}
	return document.Section{Title: nil, Blocks: nil}, false
}

func titleOf(test *testing.T, section document.Section) string {
	return as[document.Text](test, section.Title[0]).Text
}

// linkTarget is where a value that is one link leads.
func linkTarget(test *testing.T, spans []document.Span) document.Target {
	return as[document.Link](test, spans[0]).Target
}

// as is a value as the kind a test expects of it, or the test's end, saying what it was.
func as[Kind any](test *testing.T, value any) Kind {
	typed, isKind := value.(Kind)
	if !isKind {
		test.Fatalf("%+v is no %T", value, typed)
	}
	return typed
}

// firstMoment is a month's first moment, as a known month holds it.
//
//wrapper:names the moment a known month starts at, which every expected period writes
func firstMoment(year int, month time.Month) time.Time {
	return time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
}
