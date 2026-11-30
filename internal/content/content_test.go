package content

import (
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"unicode"
	"unicode/utf8"

	"github.com/vrppaul/paranin/internal/words"
)

// The fixture content, and the repository's own, from this package
const (
	fixturePath      = "testdata/content"
	repositoryFolder = "../../content"
)

func TestTheRepositoryContentLoads(test *testing.T) {
	if _, err := Load(os.DirFS(repositoryFolder)); err != nil {
		test.Errorf("Load(%q) = %v, want no error", repositoryFolder, err)
	}
}

// A fault names where it stands, in a file and at a field, and what kind of fault it is; the sentence it tells the
// author with is read by no test.
func TestEveryFaultNamesItsFieldAndKind(test *testing.T) {
	const (
		firstSkill  = "skill_groups[0].skills[1].duration"
		tidyClip    = "projects.list[1].sections[1].clip"
		tidyProject = "projects.list[1]"
	)
	cases := []struct {
		name        string
		original    string
		replacement string
		field       string
		kind        FaultKind
	}{
		{name: "an empty name", original: "name: Mira Example", replacement: `name: ""`, field: "person.name", kind: FaultEmpty},
		{name: "a title of no part", original: "title: [Software Engineer, Go]", replacement: "title: []", field: "person.title", kind: FaultEmpty},
		{name: "a part of the title left empty", original: "title: [Software Engineer, Go]", replacement: `title: [Software Engineer, ""]`, field: "person.title[1]", kind: FaultEmpty},
		{name: "headline words the headline does not hold", original: "experience: Builds", replacement: "experience: Ships", field: "person.headline_links.experience", kind: FaultNotInHeadline},
		{name: "headline words the headline holds twice", original: "projects: small tools", replacement: "projects: s", field: "person.headline_links.projects", kind: FaultTwiceInHeadline},
		{name: "headline words left empty", original: "projects: small tools", replacement: `projects: ""`, field: "person.headline_links.projects", kind: FaultEmpty},
		{name: "headline words the other kind's share", original: "projects: small tools", replacement: "projects: Builds small", field: "person.headline_links.projects", kind: FaultHeadlineOverlap},
		{name: "a mail address with a name round it", original: "email: mira@example.test", replacement: "email: Mira <mira@example.test>", field: "person.email", kind: FaultNotAMail},
		{name: "a base address ending in a slash", original: "base_url: https://example.test", replacement: "base_url: https://example.test/", field: "site.base_url", kind: FaultTrailingSlash},
		{name: "a base address of no web scheme", original: "base_url: https://example.test", replacement: "base_url: ftp://example.test", field: "site.base_url", kind: FaultNotAnAddress},
		{name: "a base address of no host", original: "base_url: https://example.test", replacement: "base_url: https:///cv", field: "site.base_url", kind: FaultNotAnAddress},
		{name: "a link that is no address", original: "url: https://github.test/mira\n", replacement: "url: github mira\n", field: "person.links[0].url", kind: FaultNotAnAddress},
		{name: "a skill put forward that no group lists", original: "put_forward: [Go, ", replacement: "put_forward: [Haskell, ", field: "experience.put_forward[0]", kind: FaultNamesNothing},
		{name: "a month past twelve", original: "start: 2023-04", replacement: "start: 2023-13", field: "experience.roles[0].start", kind: FaultNotAMonth},
		{name: "a role whose start is a gap", original: "start: 2023-04", replacement: `start: "[2023]"`, field: "experience.roles[0].start", kind: FaultNotAMonth},
		{name: "a role ended by the old word", original: "end: 2023-03", replacement: "end: present", field: "experience.roles[1].end", kind: FaultNotAMonth},
		{name: "a role whose end is left empty", original: "end: 2023-03", replacement: "end:", field: "experience.roles[1].end", kind: FaultNotAMonth},
		{name: "a role that ends before it starts", original: "end: 2023-03", replacement: "end: 2019-01", field: "experience.roles[1].end", kind: FaultTooEarly},
		{name: "a role's mark in the CV of no kind", original: "title: Engineer\n", replacement: "title: Engineer\n      cv: half\n", field: "experience.roles[1].cv", kind: FaultNoneOfTheChoices},
		{name: "a slug with capitals", original: "slug: tidy-tool", replacement: "slug: Tidy-Tool", field: tidyProject + ".slug", kind: FaultNotASlug},
		{name: "a slug two projects share", original: "slug: other-tool", replacement: "slug: tidy-tool", field: tidyProject + ".slug", kind: FaultNamedTwice},
		{name: "a project with no level", original: "\n      level: told", replacement: "", field: "projects.list[0].level", kind: FaultNoneOfTheChoices},
		{name: "a project's level of no kind", original: "level: told", replacement: "level: page", field: "projects.list[0].level", kind: FaultNoneOfTheChoices},
		{name: "an auxiliary project with no repository", original: "repo: https://github.test/mira/trim", replacement: `repo: ""`, field: "projects.list[2].repo", kind: FaultEmpty},
		{name: "a stack with no name", original: "stack: [Penlight, LPeg]", replacement: `stack: [Penlight, ""]`, field: tidyProject + ".stack[1]", kind: FaultEmpty},
		{name: "a stack naming the language", original: "stack: [Penlight, LPeg]", replacement: "stack: [Lua, LPeg]", field: tidyProject + ".stack[0]", kind: FaultRepeatsLanguage},
		{name: "an install with no command", original: "command: go install example.test/tidy@latest", replacement: `command: ""`, field: tidyProject + ".install.command", kind: FaultEmpty},
		{name: "another way to install with no note", original: "note: On a machine with no Go\n            ", replacement: "", field: tidyProject + ".install.alternatives[0].note", kind: FaultEmpty},
		{name: "another way to install with no command", original: "command: curl -fsSL https://example.test/tidy.sh | sh", replacement: `command: ""`, field: tidyProject + ".install.alternatives[0].command", kind: FaultEmpty},
		{name: "a release with no changelog", original: "\n        changelog: https://github.test/mira/tidy/blob/HEAD/CHANGELOG.md", replacement: "", field: tidyProject + ".release.changelog", kind: FaultNotAnAddress},
		{name: "a section with no title", original: "title: Why", replacement: `title: ""`, field: tidyProject + ".sections[0].title", kind: FaultEmpty},
		{name: "a detail with no title", original: "title: Flags", replacement: `title: ""`, field: tidyProject + ".details[0].title", kind: FaultEmpty},
		{name: "a clip that shows nothing", original: "shows: \"`tidy .` tidying a folder\"", replacement: `shows: ""`, field: tidyClip + ".shows", kind: FaultEmpty},
		{name: "a clip of no MP4", original: "file: tidying.mp4", replacement: "file: tidying.mov", field: tidyClip + ".file", kind: FaultBadFileName},
		{name: "a clip whose recording is missing", original: "file: tidying.mp4", replacement: "file: untidy.mp4", field: tidyClip + ".file", kind: FaultUnreadable},
		{name: "a clip whose recording holds no length", original: "file: tidying.mp4", replacement: "file: unmeasured.mp4", field: tidyClip + ".file", kind: FaultNotARecording},
		{name: "a clip whose still is of no picture's type", original: "still: tidying.png", replacement: "still: tidying.gif", field: tidyClip + ".still", kind: FaultUnservedType},
		{name: "a link with no name", original: "name: source", replacement: `name: ""`, field: tidyProject + ".sections[1].links[0].name", kind: FaultEmpty},
		{name: "a link with no line", original: "line: where the code lives", replacement: `line: ""`, field: tidyProject + ".sections[1].links[0].line", kind: FaultEmpty},
		{name: "a link to no web address", original: "url: https://docs.example.test/tidy,", replacement: "url: docs.example.test/tidy,", field: tidyProject + ".sections[1].links[1].url", kind: FaultNotAnAddress},
		{name: "a section with no paragraph and no point", original: "          paragraphs:\n            - Files were untidy.\n", replacement: "", field: tidyProject + ".sections[0]", kind: FaultEmpty},
		{name: "a release with no newest", original: "latest: https://github.test/mira/tidy/releases/latest\n        ", replacement: "", field: tidyProject + ".release.latest", kind: FaultNotAnAddress},
		{name: "a group with no title", original: "title: Tools", replacement: `title: ""`, field: "skill_groups[1].title", kind: FaultEmpty},
		{name: "a group written twice", original: "title: Tools", replacement: "title: Languages", field: "skill_groups[1].title", kind: FaultNamedTwice},
		{name: "a group with no skills", original: "    skills:\n      - {name: Docker, duration: side, sources: [Northwind], learning: true}\n", replacement: "    skills: []\n", field: "skill_groups[1].skills", kind: FaultEmpty},
		{name: "a skill with no name", original: "name: Docker", replacement: `name: ""`, field: "skill_groups[1].skills[0].name", kind: FaultEmpty},
		{name: "a skill another group names", original: "name: Docker", replacement: "name: Go", field: "skill_groups[1].skills[0].name", kind: FaultNamedTwice},
		{name: "a duration of no span", original: "duration: 3y", replacement: "duration: three years", field: firstSkill, kind: FaultNotASpan},
		{name: "a span of months before years", original: "duration: 3y", replacement: "duration: 7m 1y", field: firstSkill, kind: FaultNotASpan},
		{name: "a span of no months", original: "duration: 3y", replacement: "duration: 0m", field: firstSkill, kind: FaultNotASpan},
		{name: "a span with more after its months", original: "duration: 3y", replacement: "duration: 1y 7mo", field: firstSkill, kind: FaultNotASpan},
		{name: "a duration left empty", original: "duration: 3y", replacement: `duration: ""`, field: firstSkill, kind: FaultNotASpan},
		{name: "a duration left out", original: "duration: 3y, ", replacement: "", field: firstSkill, kind: FaultNotASpan},
		{name: "a span with no space between years and months", original: "duration: 3y", replacement: "duration: 1y7m", field: firstSkill, kind: FaultNotASpan},
		{name: "a span with a space after it", original: "duration: 3y", replacement: `duration: "1y "`, field: firstSkill, kind: FaultNotASpan},
		{name: "a span with a sign", original: "duration: 3y", replacement: "duration: +1y", field: firstSkill, kind: FaultNotASpan},
		{name: "a span with a nought before its count", original: "duration: 3y", replacement: "duration: 01y", field: firstSkill, kind: FaultNotASpan},
		{name: "a span of a year's months after years", original: "duration: 3y", replacement: "duration: 1y 12m", field: firstSkill, kind: FaultNotASpan},
		{name: "a span of a year's months alone", original: "duration: 3y", replacement: "duration: 12m", field: firstSkill, kind: FaultNotASpan},
		{name: "a skill still being learnt by its duration alone", original: "duration: 3y", replacement: "duration: learning", field: firstSkill, kind: FaultUnflaggedLearning},
		{name: "a salary from nothing", original: "min: 1000", replacement: "min: 0", field: "contact.salary.min", kind: FaultNotPositive},
		{name: "a salary range upside down", original: "soft_max: 9000", replacement: "soft_max: 500", field: "contact.salary.soft_max", kind: FaultNotAboveMin},
		{name: "a salary range of no width", original: "soft_max: 9000", replacement: "soft_max: 1000", field: "contact.salary.soft_max", kind: FaultNotAboveMin},
		{name: "a salary range too narrow for its brackets", original: "soft_max: 9000", replacement: "soft_max: 1003", field: "contact.salary.soft_max", kind: FaultTooNarrow},
		{name: "a salary in no currency", original: "currencies: [EUR]", replacement: "currencies: []", field: "contact.salary.currencies", kind: FaultEmpty},
		{name: "a salary asked for no choice", original: "for: a role", replacement: "for: a job", field: "contact.salary.for", kind: FaultNoneOfTheChoices},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			faults := faultsOf(test, changedProfile(test, testCase.original, testCase.replacement))
			want := placedFault{file: profileFile, field: testCase.field, line: 0, kind: testCase.kind}
			if !slices.Contains(placedFaultsOf(faults), want) {
				test.Errorf("faults with %q = %q, want one %+v", testCase.replacement, faults, want)
			}
		})
	}
}

// A face passes text on as the content writes it, so a character a terminal or a browser acts on rather than shows
// is a fault at the field that holds it, wherever the file writes it, as it is or by an escape; a line feed is text.
func TestACharacterAReaderWouldActOnIsAFaultAtItsField(test *testing.T) {
	cases := []struct {
		name        string
		file        string
		original    string
		replacement string
		field       string
	}{
		{
			name: "an escape that links and clears the screen", file: profileFile, original: "name: Mira Example",
			replacement: `name: "Mira \e]8;;https://evil.test\e\\Example\e[2J"`, field: "person.name",
		},
		{
			name: "an escape written as binary", file: profileFile, original: "name: Mira Example",
			replacement: "name: !!binary TWlyYSAbXTg7O2h0dHBzOi8vZXZpbC50ZXN0G1xFeGFtcGxlG1sySg==", field: "person.name",
		},
		{name: "a byte of no character written as binary", file: profileFile, original: "name: Mira Example", replacement: "name: !!binary mw==", field: "person.name"},
		{name: "a bell in a point", file: profileFile, original: `- "Kept the ==queue== moving"`, replacement: `- "Kept the ==queue== moving\a"`, field: "experience.roles[0].bullets[0]"},
		{name: "a nul in a fact's value", file: profileFile, original: "value: 5 years", replacement: `value: "5 years\0"`, field: "facts[0].value"},
		{name: "a tab in a skill's name", file: profileFile, original: "name: Docker,", replacement: `name: "Doc\tker",`, field: "skill_groups[1].skills[0].name"},
		{name: "a carriage return in a description", file: profileFile, original: "description: A tool that ==tidies files==.", replacement: `description: "A tool that\r\n==tidies files==."`, field: "projects.list[1].description"},
		{name: "a delete in a fact", file: profileFile, original: "value: 5 years", replacement: `value: "5 years\x7f"`, field: "facts[0].value"},
		{name: "a control of the upper half in the summary", file: profileFile, original: "summary: Writes software for people who read it.", replacement: `summary: "Writes software\u009b2J"`, field: "summary"},
		{name: "an override of direction in a name", file: profileFile, original: "name: tidy-tool", replacement: `name: "tidy‮-tool"`, field: "projects.list[1].name"},
		{name: "an isolate written as it is in a stack", file: profileFile, original: "LPeg]", replacement: "LP⁦eg]", field: "projects.list[1].stack[1]"},
		{name: "a mark of direction in the headline", file: profileFile, original: "headline: Builds", replacement: "headline: ‏Builds", field: "person.headline"},
		{name: "an isolate in a word of the site", file: wordsFile(words.English), original: "about: About", replacement: `about: "Ab⁧out"`, field: "about"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			faults := faultsOf(test, changedFile(test, fixtureFolder(test), testCase.file, testCase.original, testCase.replacement))
			want := []placedFault{{file: testCase.file, field: testCase.field, line: 0, kind: FaultActedOnCharacter}}
			if !slices.Equal(placedFaultsOf(faults), want) {
				test.Errorf("faults with %q = %q, want %+v alone", testCase.replacement, faults, want)
			}
		})
	}
}

// placedFaultsOf are the faults as a test reads them: where each stands and its kind, never its words.
func placedFaultsOf(faults Faults) []placedFault {
	placed := make([]placedFault, 0, len(faults))
	for _, fault := range faults {
		placed = append(placed, fieldPlacedOf(fault))
	}
	return placed
}

// A fault's line reaches a terminal, and a key or the decoder's words in it come from the file: each fault stands on a
// line of its own, holding no character a terminal acts on and no byte of no character, each written as %q writes it.
func TestAFaultsLineHoldsNothingATerminalActsOn(test *testing.T) {
	cases := []struct {
		name        string
		file        string
		original    string
		replacement string
	}{
		{name: "an escape in a key the site has no word for", file: wordsFile(words.English), original: "about: About", replacement: "about: About\n\"evil\\e[2J\": \"x\\e\""},
		{name: "a line feed in a key the site has no word for", file: wordsFile(words.English), original: "about: About", replacement: "about: About\n\"ev\\nil\": x"},
		{name: "a byte of no character in a key", file: wordsFile(words.English), original: "about: About", replacement: "about: About\n!!binary mw==: x"},
		{name: "an escape in a key no type knows", file: profileFile, original: "headline:", replacement: "\"head\\e[2Jline\":"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			faults := faultsOf(test, changedFile(test, fixtureFolder(test), testCase.file, testCase.original, testCase.replacement))
			lines := strings.Split(faults.Error(), "\n")
			if len(lines) != len(faults) || slices.ContainsFunc(lines, actedOnByATerminal) {
				test.Errorf("faults with %q write %q, want %d lines with no control character, mark of direction or byte of no character",
					testCase.replacement, lines, len(faults))
			}
		})
	}
}

// A character that is text, the replacement character, reaches the reader as itself: not escaped, and no fault of a
// byte of no character.
func TestAReplacementCharacterInAKeyReachesTheReaderAsItself(test *testing.T) {
	const key = "ev�il"
	folder := changedFile(test, fixtureFolder(test), wordsFile(words.English), "about: About", "about: About\n\"ev\\uFFFDil\": x")
	faults := faultsOf(test, folder)
	if !strings.Contains(faults.Error(), key) || slices.ContainsFunc(faults, func(fault Fault) bool { return placedOf(fault).kind == FaultActedOnCharacter }) {
		test.Errorf("faults with the key %q = %q, want the key as itself and no fault of a character acted on", key, faults.Error())
	}
}

// actedOnByATerminal is whether a line holds a character a terminal acts on rather than shows, or bytes of no
// character, which a terminal may read as one.
func actedOnByATerminal(line string) bool {
	return !utf8.ValidString(line) || strings.ContainsFunc(line, func(character rune) bool {
		return unicode.IsControl(character) || unicode.Is(unicode.Bidi_Control, character)
	})
}

// How long a skill was used reads as what the profile writes: a span, years before months, as the months it comes to;
// a skill used on the side, one still being learnt, by its duration and its learning alike, or a gap still to fill,
// as one of no months.
func TestASkillsDurationReadsAsItsKindAndMonths(test *testing.T) {
	// Go's line of the fixture, whose duration each case but the one on Rust's line writes anew
	const goDuration = "name: Go, duration: 3y"
	kindNames := map[DurationKind]string{
		durationUnread: "unread", DurationMeasured: "span", DurationSide: "side", DurationLearning: "learning", DurationGap: "gap",
	}
	cases := []struct {
		name        string
		original    string
		replacement string
		skill       string
		kind        DurationKind
		months      int
	}{
		{name: "years", original: goDuration, replacement: goDuration, skill: "Go", kind: DurationMeasured, months: 36},
		{name: "years and months", original: goDuration, replacement: "name: Go, duration: 1y 7m", skill: "Go", kind: DurationMeasured, months: 19},
		{name: "years of two counts and months", original: goDuration, replacement: "name: Go, duration: 10y 11m", skill: "Go", kind: DurationMeasured, months: 131},
		{name: "months", original: goDuration, replacement: "name: Go, duration: 11m", skill: "Go", kind: DurationMeasured, months: 11},
		{name: "on the side", original: goDuration, replacement: "name: Go, duration: side", skill: "Go", kind: DurationSide, months: 0},
		{name: "a gap", original: goDuration, replacement: `name: Go, duration: "[2y?]"`, skill: "Go", kind: DurationGap, months: 0},
		{name: "still being learnt", original: "name: Rust", replacement: "name: Rust", skill: "Rust", kind: DurationLearning, months: 0},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot, err := Load(changedProfile(test, testCase.original, testCase.replacement))
			if err != nil {
				test.Fatalf("Load with %q = %v, want no error", testCase.replacement, err)
			}
			duration := skillNamed(test, snapshot, testCase.skill).Duration
			if duration.Kind() != testCase.kind || duration.Months() != testCase.months {
				test.Errorf("%s's duration = a %s of %d months, want a %s of %d", testCase.skill, kindNames[duration.Kind()],
					duration.Months(), kindNames[testCase.kind], testCase.months)
			}
		})
	}
}

// skillNamed is the skill of a name, in whichever group the profile lists it.
func skillNamed(test *testing.T, snapshot *Snapshot, name string) Skill {
	for _, group := range snapshot.Profile.SkillGroups {
		for _, skill := range group.Skills {
			if skill.Name == name {
				return skill
			}
		}
	}
	test.Fatalf("the profile lists no skill %q", name)
	return Skill{Name: name, Duration: Duration{}, Sources: nil, Learning: false}
}

// The site's tag authority (RFC 4151) takes one form: a domain, a comma, and a day its author held it on, a year or a
// date. A profile with none, or one of another form RFC 4151 has, a month or a mail address, is refused.
func TestATagAuthorityIsADomainAndAYearOrADate(test *testing.T) {
	const authorityField = "site.tag_authority"
	cases := []struct {
		name      string
		authority string
		want      []placedFault
	}{
		{name: "a domain and a year", authority: "example.test,2026", want: []placedFault{}},
		{name: "a domain and a date", authority: "example.test,2026-11-24", want: []placedFault{}},
		{name: "none", authority: "", want: []placedFault{{file: profileFile, field: authorityField, line: 0, kind: FaultEmpty}}},
		{name: "a domain alone", authority: "example.test", want: []placedFault{{file: profileFile, field: authorityField, line: 0, kind: FaultNotATagAuthority}}},
		{name: "a domain and a month", authority: "example.test,2026-11", want: []placedFault{{file: profileFile, field: authorityField, line: 0, kind: FaultNotATagAuthority}}},
		{name: "a domain and a date of no day", authority: "example.test,2026-13-01", want: []placedFault{{file: profileFile, field: authorityField, line: 0, kind: FaultNotATagAuthority}}},
		{name: "a mail address", authority: "mira@example.test,2026", want: []placedFault{{file: profileFile, field: authorityField, line: 0, kind: FaultNotATagAuthority}}},
		{name: "a web address", authority: "https://example.test,2026", want: []placedFault{{file: profileFile, field: authorityField, line: 0, kind: FaultNotATagAuthority}}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			placed := placedFaultsLoadedOf(changedProfile(test, "tag_authority: example.test,2026", "tag_authority: "+testCase.authority))
			if !slices.Equal(placed, testCase.want) {
				test.Errorf("a profile whose tag authority is %q has the faults %+v, want %+v", testCase.authority, placed, testCase.want)
			}
		})
	}
}

// The host a terminal reaches the site at over ssh is a domain alone, which every ssh command the site writes names: a
// command, a user or a port written into it is refused, as is none.
func TestTheSSHHostIsADomain(test *testing.T) {
	const hostField = "site.ssh_host"
	cases := []struct {
		name string
		host string
		want []placedFault
	}{
		{name: "a domain", host: "example.test", want: []placedFault{}},
		{name: "none", host: `""`, want: []placedFault{{file: profileFile, field: hostField, line: 0, kind: FaultEmpty}}},
		{name: "a command", host: "ssh example.test", want: []placedFault{{file: profileFile, field: hostField, line: 0, kind: FaultNotAHost}}},
		{name: "a user", host: "mira@example.test", want: []placedFault{{file: profileFile, field: hostField, line: 0, kind: FaultNotAHost}}},
		{name: "a port", host: "example.test:2222", want: []placedFault{{file: profileFile, field: hostField, line: 0, kind: FaultNotAHost}}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			placed := placedFaultsLoadedOf(changedProfile(test, "ssh_host: example.test", "ssh_host: "+testCase.host))
			if !slices.Equal(placed, testCase.want) {
				test.Errorf("a profile whose ssh host is %q has the faults %+v, want %+v", testCase.host, placed, testCase.want)
			}
		})
	}
}

// placedFaultsLoadedOf are the faults a folder is refused with as a test reads them, none where it loads.
func placedFaultsLoadedOf(folder fstest.MapFS) []placedFault {
	_, err := Load(folder)
	var faults Faults
	errors.As(err, &faults)
	return placedFaultsOf(faults)
}

// The site's base address is read once, as the content writes it, and keeps its host, which names the site.
func TestTheBaseAddressKeepsItsHost(test *testing.T) {
	cases := []struct {
		name string
		base string
		want string
	}{
		{name: "a bare address", base: "https://example.test", want: "example.test"},
		{name: "an address with a path", base: "https://example.test/cv", want: "example.test"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot, err := Load(changedProfile(test, "base_url: https://example.test", "base_url: "+testCase.base))
			if err != nil {
				test.Fatalf("Load with base_url %q = %v, want no error", testCase.base, err)
			}
			if address := snapshot.Profile.Site.BaseURL; address.Written() != testCase.base || address.Host() != testCase.want {
				test.Errorf("base_url %q reads as %q of the host %q, want it as written, of the host %q", testCase.base,
					address.Written(), address.Host(), testCase.want)
			}
		})
	}
}

// A profile missing or empty is a fault of the file, which is named once.
func TestAMissingOrEmptyProfileIsAFaultOfTheFile(test *testing.T) {
	cases := []struct {
		name   string
		folder fstest.MapFS
		want   placedFault
	}{
		{name: "no profile in the folder", folder: fstest.MapFS{wordsFile(words.English): fixtureFolder(test)[wordsFile(words.English)]}, want: placedFault{file: profileFile, field: "", line: 0, kind: FaultUnreadable}},
		{name: "an empty profile", folder: writtenFile(fixtureFolder(test), profileFile, ""), want: placedFault{file: profileFile, field: "", line: 0, kind: FaultEmpty}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if faults := placedFaultsOf(faultsOf(test, testCase.folder)); !slices.Equal(faults, []placedFault{testCase.want}) {
				test.Errorf("Load faults = %+v, want %+v alone", faults, testCase.want)
			}
		})
	}
}

// A key no field takes is a fault of the file, for each key.
func TestEveryUnknownKeyIsAFault(test *testing.T) {
	folder := changedProfile(test, "headline:", "tagline:")
	faults := placedFaultsOf(faultsOf(test, changedFile(test, folder, profileFile, "location: Brno", "place: Brno")))
	want := []placedFault{{file: profileFile, field: "", line: 0, kind: FaultMisshapen}, {file: profileFile, field: "", line: 0, kind: FaultMisshapen}}
	if !slices.Equal(faults, want) {
		test.Errorf("faults = %+v, want %+v", faults, want)
	}
}

// The languages the site is translated into are the catalogues beside its own, by tag.
func TestTheSiteIsTranslatedIntoTheLanguagesOfItsCatalogues(test *testing.T) {
	snapshot, err := Load(fixtureFolder(test))
	if err != nil {
		test.Fatalf("Load of the fixture = %v, want no error", err)
	}
	if got, want := snapshot.TranslatedInto(), []string{russian}; !slices.Equal(got, want) {
		test.Errorf("the languages the fixture is translated into = %q, want %q", got, want)
	}
}

func TestEveryFaultIsReportedAtOnce(test *testing.T) {
	folder := changedProfile(test, "ssh_host: example.test", `ssh_host: ""`)
	faults := placedFaultsOf(faultsOf(test, changedFile(test, folder, profileFile, "title: [Software Engineer, Go]", "title: []")))
	slices.SortFunc(faults, func(first, second placedFault) int { return strings.Compare(first.field, second.field) })
	want := []placedFault{
		{file: profileFile, field: "person.title", line: 0, kind: FaultEmpty},
		{file: profileFile, field: "site.ssh_host", line: 0, kind: FaultEmpty},
	}
	if !slices.Equal(faults, want) {
		test.Errorf("faults, sorted by field = %+v, want %+v", faults, want)
	}
}

// The site's words are content too: each one is there, in every language, and a catalogue holds no word the site has
// not.
func TestEveryWordOfTheSiteIsRequired(test *testing.T) {
	cases := []struct {
		name        string
		file        string
		original    string
		replacement string
		field       string
		kind        FaultKind
	}{
		{name: "a word left empty", file: wordsFile(words.English), original: "experience: Experience", replacement: `experience: ""`, field: "experience", kind: FaultEmpty},
		{name: "a word left out", file: wordsFile(words.English), original: "experience: Experience\n", replacement: "", field: "experience", kind: FaultEmpty},
		{name: "a word left out of a translation's words", file: wordsFile("ru"), original: "experience: Опыт\n", replacement: "", field: "experience", kind: FaultEmpty},
		{name: "a word the site has not", file: wordsFile(words.English), original: "about: About", replacement: "about: About\nhobbies: Hobbies", field: "hobbies", kind: FaultUnknownWord},
		{name: "a word written twice", file: wordsFile(words.English), original: "about: About", replacement: "about: About\nabout: About", field: "about", kind: FaultNamedTwice},
		{
			name: "a count's form written twice", file: wordsFile(words.English), original: `  one: "{} post"`, replacement: "  one: \"{} post\"\n  one: \"{} post\"",
			field: "posts_count.one", kind: FaultNamedTwice,
		},
		{name: "a phrase with no place for its value", file: wordsFile(words.English), original: `copied_command: "Copied {}"`, replacement: "copied_command: Copied", field: "copied_command", kind: FaultPlaceCount},
		{name: "a phrase with two places", file: wordsFile(words.English), original: `copied_command: "Copied {}"`, replacement: `copied_command: "Copied {} {}"`, field: "copied_command", kind: FaultPlaceCount},
		{name: "a phrase of two values with one place", file: wordsFile(words.English), original: `part_of: "{} of {}"`, replacement: `part_of: "{} of"`, field: "part_of", kind: FaultPlaceCount},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			faults := faultsOf(test, changedFile(test, fixtureFolder(test), testCase.file, testCase.original, testCase.replacement))
			want := placedFault{file: testCase.file, field: testCase.field, line: 0, kind: testCase.kind}
			if !slices.Contains(placedFaultsOf(faults), want) {
				test.Errorf("faults with %q = %q, want one %+v", testCase.replacement, faults, want)
			}
		})
	}
}

// Every fault of a catalogue's count or months stands at its key, and at the form or the month it names: a form the
// language's rule gives a whole count and the catalogue leaves out, or one the rule never gives.
func TestEveryFaultOfACatalogueStandsAtItsPlace(test *testing.T) {
	cases := []struct {
		name        string
		file        string
		original    string
		replacement string
		want        placedFault
	}{
		{
			name: "a form its language gives left out", file: wordsFile(russian), original: "  few: \"{} поста\"\n", replacement: "",
			want: placedFault{file: wordsFile(russian), field: "posts_count.few", line: 0, kind: FaultEmpty},
		},
		{
			name: "a form its language never gives a whole count", file: wordsFile(words.English), original: "  other: \"{} posts\"",
			replacement: "  other: \"{} posts\"\n  few: \"{} posts\"", want: placedFault{file: wordsFile(words.English), field: "posts_count.few", line: 0, kind: FaultStrayForm},
		},
		{
			name: "a form of no name CLDR gives", file: wordsFile(words.English), original: "  other: \"{} posts\"",
			replacement: "  other: \"{} posts\"\n  several: \"{} posts\"", want: placedFault{file: wordsFile(words.English), field: "posts_count.several", line: 0, kind: FaultStrayForm},
		},
		{
			name: "a form with no place for its count", file: wordsFile(words.English), original: `one: "{} post"`, replacement: `one: "a post"`,
			want: placedFault{file: wordsFile(words.English), field: "posts_count.one", line: 0, kind: FaultPlaceCount},
		},
		{
			name: "a word written as forms", file: wordsFile(words.English), original: "about: About", replacement: "about: {one: About}",
			want: placedFault{file: wordsFile(words.English), field: "about", line: 0, kind: FaultNotText},
		},
		{
			name: "a count's form written as no text", file: wordsFile(words.English), original: `one: "{} post"`, replacement: "one: [a, b]",
			want: placedFault{file: wordsFile(words.English), field: "posts_count.one", line: 0, kind: FaultNotText},
		},
		{
			name: "a month of two lines", file: wordsFile(words.English), original: "Apr,", replacement: `"A\npr",`,
			want: placedFault{file: wordsFile(words.English), field: "months[3]", line: 0, kind: FaultNotOneLine},
		},
		{
			name: "eleven months", file: wordsFile(words.English), original: "Nov, Dec]", replacement: "Nov]",
			want: placedFault{file: wordsFile(words.English), field: "months", line: 0, kind: FaultNotTheMonths},
		},
		{
			name: "a month left empty", file: wordsFile(words.English), original: "Apr,", replacement: `"",`,
			want: placedFault{file: wordsFile(words.English), field: "months[3]", line: 0, kind: FaultEmpty},
		},
		{
			name: "months written as one text", file: wordsFile(words.English), original: "months: [Jan, Feb, Mar, Apr, May, Jun, Jul, Aug, Sep, Oct, Nov, Dec]",
			replacement: "months: Jan", want: placedFault{file: wordsFile(words.English), field: "months", line: 0, kind: FaultNotTheMonths},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			faults := faultsOf(test, changedFile(test, fixtureFolder(test), testCase.file, testCase.original, testCase.replacement))
			if !slices.ContainsFunc(faults, func(fault Fault) bool { return fieldPlacedOf(fault) == testCase.want }) {
				test.Errorf("faults with %q = %q, want one at %+v", testCase.replacement, faults, testCase.want)
			}
		})
	}
}

// A count written as one text is one fault, at its key: a count refused is held to no form of its language besides.
func TestACountWrittenAsOneTextIsOneFault(test *testing.T) {
	folder := changedFile(test, fixtureFolder(test), wordsFile(words.English), "posts_count:\n  one: \"{} post\"\n  other: \"{} posts\"", `posts_count: "{} posts"`)
	got := placedFaultsOf(faultsOf(test, folder))
	want := []placedFault{{file: wordsFile(words.English), field: "posts_count", line: 0, kind: FaultNotACount}}
	if !slices.Equal(got, want) {
		test.Errorf("the faults of a count written as one text = %+v, want %+v", got, want)
	}
}

// A catalogue is named by its language's tag, which an address of the site writes before a translated page's path:
// a file named otherwise is a fault of its own.
func TestACatalogueIsNamedByItsLanguage(test *testing.T) {
	cases := []struct {
		name string
		file string
		kind FaultKind
	}{
		{name: "a language written whole", file: "i18n/russian.yaml", kind: FaultStrayFile},
		{name: "a language with its region", file: "i18n/pt-br.yaml", kind: FaultStrayFile},
		{name: "a tag in capitals", file: "i18n/RU.yaml", kind: FaultStrayFile},
		{name: "a file of no catalogue", file: "i18n/notes.txt", kind: FaultStrayFile},
		{name: "a tag of no language", file: "i18n/xx.yaml", kind: FaultUnknownLanguage},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			faults := faultsOf(test, writtenFile(fixtureFolder(test), testCase.file, "about: About\n"))
			want := placedFault{file: testCase.file, field: "", line: 0, kind: testCase.kind}
			if !slices.ContainsFunc(faults, func(fault Fault) bool { return fieldPlacedOf(fault) == want }) {
				test.Errorf("faults with %s = %q, want one at %+v", testCase.file, faults, want)
			}
		})
	}
}

// fixtureFolder is the fixture content in a folder in memory, which a test may change.
func fixtureFolder(test *testing.T) fstest.MapFS {
	copied := fixtureCopy{source: os.DirFS(fixturePath), folder: fstest.MapFS{}}
	if err := fs.WalkDir(copied.source, ".", copied.visit); err != nil {
		test.Fatalf("read the fixture: %v", err)
	}
	return copied.folder
}

// fixtureCopy gathers the files of a fixture's folder into a folder in memory.
type fixtureCopy struct {
	source fs.FS
	folder fstest.MapFS
}

func (copied fixtureCopy) visit(file string, entry fs.DirEntry, err error) error {
	if err != nil || entry.IsDir() {
		return err
	}
	data, err := fs.ReadFile(copied.source, file)
	copied.folder[file] = &fstest.MapFile{Data: data}
	return err
}

// changedFile writes one piece of a file of the folder otherwise; the piece must be there once.
func changedFile(test *testing.T, folder fstest.MapFS, file, original, replacement string) fstest.MapFS {
	text := string(folder[file].Data)
	if strings.Count(text, original) != 1 {
		test.Fatalf("%s holds %q %d times, want once", file, original, strings.Count(text, original))
	}
	return writtenFile(folder, file, strings.Replace(text, original, replacement, 1))
}

// changedProfile is the fixture content with one piece of its profile written otherwise.
func changedProfile(test *testing.T, original, replacement string) fstest.MapFS {
	return changedFile(test, fixtureFolder(test), profileFile, original, replacement)
}

func writtenFile(folder fstest.MapFS, file, text string) fstest.MapFS {
	folder[file] = &fstest.MapFile{Data: []byte(text)}
	return folder
}

// withoutFile is a folder with one of its files taken away.
func withoutFile(folder fstest.MapFS, file string) fstest.MapFS {
	delete(folder, file)
	return folder
}

// faultsOf loads a folder and hands back the faults it was refused with.
func faultsOf(test *testing.T, folder fstest.MapFS) Faults {
	_, err := Load(folder)
	var faults Faults
	if !errors.As(err, &faults) {
		test.Fatalf("Load = %v, want faults", err)
	}
	return faults
}

// A fault at a field of a YAML file names the line the field is written on, as a compiler names a place; a field the
// file leaves out stands on the line of the mapping that should hold it.
func TestAFaultAtAFieldNamesItsLine(test *testing.T) {
	cases := []struct {
		name        string
		file        string
		original    string
		replacement string
		// where is the text whose line the fault stands on, in the file as changed
		where string
		field string
		kind  FaultKind
	}{
		{
			name: "a field of the profile", file: profileFile, original: "title: [Software Engineer, Go]", replacement: "title: []",
			where: "title: []", field: "person.title", kind: FaultEmpty,
		},
		{
			name: "a field of a list's item", file: profileFile, original: "title: Senior Engineer", replacement: `title: ""`,
			where: `title: ""`, field: "experience.roles[0].title", kind: FaultEmpty,
		},
		{
			name: "a field left out of the profile", file: profileFile, original: "\n      level: told", replacement: "",
			where: "- slug: other-tool", field: "projects.list[0].level", kind: FaultNoneOfTheChoices,
		},
		{
			name: "a field of a post's front matter", file: "posts/reading-slowly/post.en.md", original: "status: published", replacement: "status: lost",
			where: "status: lost", field: "status", kind: FaultNoneOfTheChoices,
		},
		{
			name: "a field of a translation's front matter", file: "posts/reading-slowly/post.ru.md", original: "status: published", replacement: "status: lost",
			where: "status: lost", field: "status", kind: FaultNoneOfTheChoices,
		},
		{
			name: "a field of a revision's front matter", file: "posts/reading-slowly/revisions/2026-11-10.en.md", original: "title: Slow reading", replacement: `title: ""`,
			where: `title: ""`, field: "title", kind: FaultEmpty,
		},
		{
			name: "an item of a series' list", file: "series/reading.yaml", original: "posts: [reading-slowly]", replacement: "posts: [lost-post]",
			where: "posts: [lost-post]", field: "posts[0]", kind: FaultNamesNothing,
		},
		{
			name: "a word of a catalogue", file: wordsFile(words.English), original: "experience: Experience", replacement: `experience: ""`,
			where: `experience: ""`, field: "experience", kind: FaultEmpty,
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := changedFile(test, fixtureFolder(test), testCase.file, testCase.original, testCase.replacement)
			text := string(folder[testCase.file].Data)
			want := strings.Count(text[:strings.Index(text, testCase.where)], "\n") + 1
			faults := faultsOf(test, folder)
			got := placedFault{file: testCase.file, field: testCase.field, line: want, kind: testCase.kind}
			if !slices.Contains(lineFaultsOf(faults), got) {
				test.Errorf("faults = %q, want one of kind %q at %q on line %d", faults, testCase.kind, testCase.field, want)
			}
		})
	}
}

// lineFaultsOf are the faults as a test reads them where it holds their lines: where each stands, down to its line,
// and its kind.
func lineFaultsOf(faults Faults) []placedFault {
	placed := make([]placedFault, 0, len(faults))
	for _, fault := range faults {
		placed = append(placed, placedFault{file: fault.File, field: fault.Field, line: fault.Line, kind: fault.Kind})
	}
	return placed
}
