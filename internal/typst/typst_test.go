package typst_test

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/typst"
)

// A Typst of another version than the one pinned, as it says its version
const otherTypst = "testdata/typst-0.14.0"

// A template of one page, the file it is written in, which compiles only where the design's tokens stand beside it and
// its facts and its value arrive as handed in; the facts and the value; and how every PDF opens
const (
	pageFile     = "page.typ"
	pageTemplate = `#import "tokens.typ": face
#set text(font: face)
#if json(bytes(sys.inputs.facts)) != %q { panic("the facts did not arrive") }
#if sys.inputs.at(%q, default: none) != %q { panic("the value did not arrive") }
A page.
`
	pageFacts  = "the facts handed in"
	valueName  = "value"
	valueText  = "the value handed in"
	pdfOpening = "%PDF-"
)

// A Typst of another version than the one pinned is refused before it compiles a template.
func TestATypstOfAnotherVersionIsRefused(test *testing.T) {
	if _, err := typst.NewProgram(test.Context(), otherTypst, fixtures.InModule(test, typst.FacesFolder)); !errors.Is(err, typst.ErrVersion) {
		test.Errorf("NewProgram(%s) = %v, want %v", otherTypst, err, typst.ErrVersion)
	}
}

// A folder that lacks a face the templates are set in is refused before a template is compiled, where Typst would set
// another face and a template's measures would fail: none at all, and one of other files.
func TestAFolderLackingTheFacesIsRefused(test *testing.T) {
	otherFiles := test.TempDir()
	fixtures.WriteIn(test, otherFiles, "JetBrainsMono-Regular.woff2", "wOF2")
	cases := []struct {
		name  string
		faces string
	}{
		{name: "no folder", faces: filepath.Join(test.TempDir(), "none")},
		{name: "a folder of other files", faces: otherFiles},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if _, err := typst.NewProgram(test.Context(), typst.ProgramName, testCase.faces); !errors.Is(err, typst.ErrNoFaces) {
				test.Errorf("NewProgram(%s, %q) = %v, want %v", typst.ProgramName, testCase.faces, err, typst.ErrNoFaces)
			}
		})
	}
}

// A template is compiled beside the design's tokens, reading its facts and its plain values, into a PDF.
func TestATemplateCompilesWithItsTokensFactsAndValuesToAPDF(test *testing.T) {
	text := fmt.Sprintf(pageTemplate, pageFacts, valueName, valueText)
	template := typst.Template{Files: fstest.MapFS{pageFile: {Data: []byte(text)}}, Main: pageFile}
	inputs := typst.Inputs{Facts: pageFacts, Values: []typst.Value{{Name: valueName, Text: valueText}}}
	compiled, err := fixtures.TypstProgram(test).Compile(test.Context(), template, inputs, typst.PDF{})
	if err != nil {
		test.Fatalf("Compile(%s, %+v) = %v, want a PDF", pageFile, inputs, err)
	}
	if !bytes.HasPrefix(compiled, []byte(pdfOpening)) {
		test.Errorf("Compile(%s) opens with %q, want a PDF's %q", pageFile, compiled[:min(len(compiled), len(pdfOpening))], pdfOpening)
	}
}
