package pdf

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
)

// The file a PDF is written to for poppler, the label pdfinfo writes the title under, the fixture's profile, where a
// test lengthens an address, and what parts the lines of a text
const (
	printedFile   = "cv.pdf"
	titleLabel    = "Title:"
	fixtureFile   = "profile.yaml"
	lineSeparator = "\n"
)

// The fixture's profile address a test lengthens, and what it lengthens it into: one nearly as wide as the ways'
// column, which a narrower line would break at a slash or a hyphen, and one wider than the column
const (
	fixtureProfile = "text: github.test/mira"
	fillingItsRoom = "github.test/mira-example/pro"
	pastItsRoom    = "github.test/mira-example/profile"
)

// The fixture's first company, whose role a test hands more technologies, and the group of skills it adds them as
const (
	fixtureCompany = "Northwind"
	practicesGroup = "Practices"
)

// The fixture's commands that reach the site in a terminal, as its foot line names them
const (
	fixtureSSH     = "ssh example.test"
	fixtureBlogSSH = "ssh blog@example.test"
	fixtureCurl    = "curl example.test"
)

// popplerRead is how a test reads a PDF with one of poppler's programs: the program, its options before the file, and
// its arguments after it.
type popplerRead struct {
	program   string
	options   []string
	afterFile []string
}

// popplerReadings are the ways the tests read a PDF: its text in reading order, its text as laid out on the sheet, and
// what it says of itself.
type popplerReadings struct {
	inOrder   popplerRead
	asLaidOut popplerRead
	info      popplerRead
}

// readings are the ways the tests read a PDF, each by its program and its arguments, pdftotext writing to its
// standard output.
func readings() popplerReadings {
	return popplerReadings{
		inOrder:   popplerRead{program: "pdftotext", options: []string{"-raw"}, afterFile: []string{"-"}},
		asLaidOut: popplerRead{program: "pdftotext", options: []string{"-layout"}, afterFile: []string{"-"}},
		info:      popplerRead{program: "pdfinfo", options: nil, afterFile: nil},
	}
}

// A screening tool reads the CV's text in order: the head's main part, then the ways beside it; the summary, then the
// skills and the languages beside it; each role, its heading and points, then its technologies; each project, the
// featured ones and then the told ones, then its stack; the foot line last.
func TestTheCVReadsInOrder(test *testing.T) {
	read := strings.ToLower(popplerOutput(test, readings().inOrder, printedOf(test, fixtures.LoadedContent(test))))
	inOrder := []string{
		"mira example", "software engineer", "brno", "mira@example.test", "github.test/mira",
		"writes software for people who read it.", "go", "rust", "english",
		"northwind", "kept the queue moving", "docker",
		"southwind", "wrote the first parser",
		"tidy-tool", "tidies files.", "penlight",
		"other-tool", "sorted mail by its sender.", "perl", "procmail",
		fixtureSSH, fixtureBlogSSH, fixtureCurl,
	}
	position := 0
	for _, words := range inOrder {
		found := strings.Index(read[position:], words)
		if found < 0 {
			test.Fatalf("the CV's text read in order holds no %q after %q, want each of %q in order", words, read[:position], inOrder)
		}
		position += found + len(words)
	}
}

// Beside the summary stand the skills put forward, by their names, and under them the languages, the parts of one
// line.
func TestTheSummarysSideGivesTheSkillsThenTheLanguages(test *testing.T) {
	summary := factsOf(test, fixtures.LoadedContent(test)).Sections[0]
	want := Side{Names: []string{"Go", "Rust"}, Lines: [][]string{{"English"}}}
	if !reflect.DeepEqual(summary.Side, want) {
		test.Errorf("beside the summary stand %q, want %q", summary.Side, want)
	}
}

// An address nearly as wide as the ways' column reads whole on one line.
func TestAnAddressReadsWholeOnOneLine(test *testing.T) {
	lines := strings.Split(popplerOutput(test, readings().asLaidOut, printedOf(test, withProfileAddress(test, fillingItsRoom))), lineSeparator)
	if !slices.ContainsFunc(lines, func(line string) bool { return strings.Contains(line, fillingItsRoom) }) {
		test.Errorf("the CV as laid out = %q, want a line with %q whole", lines, fillingItsRoom)
	}
}

// An address wider than the ways' column is refused, as the CV wraps none.
func TestAnAddressWiderThanItsColumnIsRefused(test *testing.T) {
	facts := factsOf(test, withProfileAddress(test, pastItsRoom))
	if _, err := Draw(test.Context(), fixtures.TypstProgram(test), facts); err == nil {
		test.Errorf("Draw with the address %q = a PDF, want it refused", pastItsRoom)
	}
}

// A way to reach the author that holds no link is refused: the CV prints each way as a link.
func TestAWayWithNoLinkIsRefused(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	site := siteOf(snapshot)
	printedCV := compose.PrintedCV(snapshot)
	unlinked := document.Item{Blocks: []document.Block{document.Paragraph{Spans: []document.Span{document.Text{Text: "mira@example.test"}}}}}
	printedCV.Document.Blocks = []document.Block{document.List{Ordered: false, Start: 0, Tight: true, Items: []document.Item{unlinked}}}
	if _, err := FactsOf(printedCV, site.Own.Frame, site.Addresses); !errors.Is(err, errWayWithNoLink) {
		test.Errorf("FactsOf a CV with a way of no link = %v, want %v", err, errWayWithNoLink)
	}
}

// The PDF is titled with the author's name, as the profile writes it.
func TestThePDFIsTitledWithTheName(test *testing.T) {
	info := popplerOutput(test, readings().info, printedOf(test, fixtures.LoadedContent(test)))
	var title string
	for line := range strings.Lines(info) {
		if found, isTitle := strings.CutPrefix(line, titleLabel); isTitle {
			title = strings.TrimSpace(found)
		}
	}
	if want := "Mira Example"; title != want {
		test.Errorf("the PDF's title = %q, want %q", title, want)
	}
}

// The foot line names every session with the command that opens it.
func TestTheFootNamesEverySession(test *testing.T) {
	got := []string{}
	for _, session := range factsOf(test, fixtures.LoadedContent(test)).Foot.Sessions {
		got = append(got, session.Command)
	}
	if want := []string{fixtureSSH, fixtureBlogSSH}; !slices.Equal(got, want) {
		test.Errorf("the foot's sessions' commands = %q, want %q", got, want)
	}
}

// What a role worked with stands in lines that break only between two names: each name reads whole on one line, one
// of more words than one and one with a hyphen too, however many lines the names run to.
func TestARolesTechnologiesBreakOnlyBetweenNames(test *testing.T) {
	names := []string{
		"Event sourcing", "Domain-driven design", "Message queues", "Load balancing", "Feature flags", "Blue-green deploys",
		"Rate limiting",
	}
	printed := printedOf(test, withRoleTechnologies(fixtures.LoadedContent(test), names))
	lines := strings.Split(popplerOutput(test, readings().asLaidOut, printed), lineSeparator)
	broken := []string{}
	for _, name := range names {
		if !slices.ContainsFunc(lines, func(line string) bool { return strings.Contains(line, name) }) {
			broken = append(broken, name)
		}
	}
	if len(broken) > 0 {
		test.Errorf("the CV as laid out = %q, which breaks %q across lines, want each of %q whole", lines, broken, names)
	}
}

// withRoleTechnologies is a snapshot whose role at the fixture's first company works with technologies of names too,
// skills of a group of their own.
func withRoleTechnologies(snapshot *content.Snapshot, names []string) *content.Snapshot {
	changed := *snapshot
	skills := make([]content.Skill, 0, len(names))
	for _, name := range names {
		skills = append(skills, content.Skill{Name: name, Sources: []string{fixtureCompany}, Learning: false})
	}
	changed.Profile.SkillGroups = append(slices.Clone(snapshot.Profile.SkillGroups), content.SkillGroup{Title: practicesGroup, Skills: skills})
	return &changed
}

// withProfileAddress is the fixture content with its profile's address written as another.
func withProfileAddress(test *testing.T, address string) *content.Snapshot {
	test.Helper()
	folder := fixtures.Copy(test, fixtures.ContentFolder(test))
	fixtures.ReplaceIn(test, folder, fixtureFile, fixtureProfile, "text: "+address)
	return fixtures.LoadedFrom(test, folder)
}

// siteOf is a snapshot's site on the fixture's day.
func siteOf(snapshot *content.Snapshot) compose.Site {
	return compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: false})
}

// factsOf are the facts of a snapshot's CV, on the fixture's day.
func factsOf(test *testing.T, snapshot *content.Snapshot) Facts {
	test.Helper()
	site := siteOf(snapshot)
	facts, err := FactsOf(compose.PrintedCV(snapshot), site.Own.Frame, site.Addresses)
	if err != nil {
		test.Fatalf("FactsOf = %v, want the CV's facts", err)
	}
	return facts
}

// printedOf is the CV of a snapshot's site, on the fixture's day, printed.
func printedOf(test *testing.T, snapshot *content.Snapshot) []byte {
	test.Helper()
	printed, err := Draw(test.Context(), fixtures.TypstProgram(test), factsOf(test, snapshot))
	if err != nil {
		test.Fatalf("Draw = %v, want a PDF", err)
	}
	return printed
}

// popplerOutput is what one of poppler's programs writes of a PDF, read as a reading says.
func popplerOutput(test *testing.T, reading popplerRead, printed []byte) string {
	test.Helper()
	file := filepath.Join(test.TempDir(), printedFile)
	if err := os.WriteFile(file, printed, 0o600); err != nil {
		test.Fatalf("write the PDF to %s: %v", file, err)
	}
	arguments := slices.Concat(reading.options, []string{file}, reading.afterFile)
	written, err := exec.CommandContext(test.Context(), reading.program, arguments...).Output()
	if err != nil {
		test.Fatalf("%s %q = %v, want what it reads; install poppler's utilities", reading.program, arguments, err)
	}
	return string(written)
}
