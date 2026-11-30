package pdf

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
)

// Poppler's programs the tests read a PDF with, its options, and the file a PDF is written to for them
const (
	textProgram   = "pdftotext"
	infoProgram   = "pdfinfo"
	readingOrder  = "-raw"
	asLaidOut     = "-layout"
	standardOut   = "-"
	printedFile   = "cv.pdf"
	titleLabel    = "Title:"
	fixtureFile   = "profile.yaml"
	lineSeparator = "\n"
)

// The fixture's commands that reach the site in a terminal, as its foot line names them
const (
	fixtureSSH     = "ssh example.test"
	fixtureBlogSSH = "ssh blog@example.test"
	fixtureCurl    = "curl https://example.test/"
)

// A screening tool reads the CV's text in order: the head's main part, then the ways beside it; the summary, then the
// skills and the languages beside it; each role, its heading and points, then its technologies; each project, then
// its stack; the foot line last.
func TestTheCVReadsInOrder(test *testing.T) {
	read := strings.ToLower(popplerOutput(test, textProgram, printedOf(test, fixtures.LoadedContent(test)), readingOrder))
	inOrder := []string{
		"mira example", "software engineer", "brno", "mira@example.test", "github.test/mira",
		"writes software for people who read it.", "rust", "english",
		"northwind", "kept the queue moving", "docker",
		"southwind", "wrote the first parser",
		"tidy-tool", "tidies files.", "penlight",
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

// No address on the CV wraps, even one longer than its column: each reads whole on one line.
func TestAnAddressReadsWholeOnOneLine(test *testing.T) {
	// longer than the side's column holds, by a few letters the margin has room for
	const longAddress = "github.test/mira-example/a-profile"
	folder := fixtures.Copy(test, fixtures.ContentFolder(test))
	fixtures.ReplaceIn(test, folder, fixtureFile, "text: github.test/mira", "text: "+longAddress)
	snapshot := fixtures.LoadedFrom(test, folder)
	lines := strings.Split(popplerOutput(test, textProgram, printedOf(test, snapshot), asLaidOut), lineSeparator)
	for _, address := range []string{"mira@example.test", "example.test", longAddress} {
		if !slices.ContainsFunc(lines, func(line string) bool { return strings.Contains(line, address) }) {
			test.Errorf("the CV as laid out holds no line with %q whole, want one", address)
		}
	}
}

// The PDF is titled with the author's name, as the profile writes it.
func TestThePDFIsTitledWithTheName(test *testing.T) {
	info := popplerOutput(test, infoProgram, printedOf(test, fixtures.LoadedContent(test)))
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

// A role the profile marks to stand by its heading stands on the CV with no points: its company is read, its points
// are not.
func TestARoleByItsHeadingHasNoPoints(test *testing.T) {
	folder := fixtures.Copy(test, fixtures.ContentFolder(test))
	fixtures.ReplaceIn(test, folder, fixtureFile, "title: Engineer", "title: Engineer\n      cv: heading")
	read := popplerOutput(test, textProgram, printedOf(test, fixtures.LoadedFrom(test, folder)), readingOrder)
	if !strings.Contains(read, "Southwind") || strings.Contains(read, "Wrote the first parser") {
		test.Errorf("the CV's text = %q, want Southwind's heading and none of its points", read)
	}
}

// The foot line names each session that holds something to read, with the command that opens it: the blog's only
// once a post is out.
func TestTheFootNamesEachSessionWithSomethingToRead(test *testing.T) {
	cases := []struct {
		name     string
		audience compose.Audience
		want     []string
	}{
		{name: "a post out", audience: compose.Audience{At: fixturesite.Day(), Drafts: false}, want: []string{fixtureSSH, fixtureBlogSSH}},
		{name: "no post out", audience: compose.Audience{At: fixtures.MomentOf(test, "2026-01-01T00:00+00:00"), Drafts: false}, want: []string{fixtureSSH}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			site := compose.SiteOf(compose.Prepare(fixtures.LoadedContent(test)), testCase.audience)
			got := []string{}
			for _, session := range FactsOf(site.PrintedCV, site.Own.Frame, site.Addresses).Foot.Sessions {
				got = append(got, session.Command)
			}
			if !slices.Equal(got, testCase.want) {
				test.Errorf("the foot's sessions' commands = %q, want %q", got, testCase.want)
			}
		})
	}
}

// printedOf is the CV of a snapshot's site, on the fixture's day, printed.
func printedOf(test *testing.T, snapshot *content.Snapshot) []byte {
	test.Helper()
	site := compose.SiteOf(compose.Prepare(snapshot), compose.Audience{At: fixturesite.Day(), Drafts: false})
	printed, err := Draw(test.Context(), fixtures.TypstProgram(test), FactsOf(site.PrintedCV, site.Own.Frame, site.Addresses))
	if err != nil {
		test.Fatalf("Draw = %v, want a PDF", err)
	}
	return printed
}

// popplerOutput is what one of poppler's programs writes of a PDF, read with options.
func popplerOutput(test *testing.T, program string, printed []byte, options ...string) string {
	test.Helper()
	file := filepath.Join(test.TempDir(), printedFile)
	if err := os.WriteFile(file, printed, 0o600); err != nil {
		test.Fatalf("write the PDF to %s: %v", file, err)
	}
	arguments := append(slices.Clone(options), file)
	if program == textProgram {
		arguments = append(arguments, standardOut)
	}
	written, err := exec.CommandContext(test.Context(), program, arguments...).Output()
	if err != nil {
		test.Fatalf("%s %q = %v, want what it reads; install poppler's utilities", program, arguments, err)
	}
	return string(written)
}
