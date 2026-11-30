package typst_test

import (
	"bytes"
	"errors"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/typst"
)

// A Typst of another version than the one pinned, as it says its version
const otherTypst = "testdata/typst-0.14.0"

// A template of one blank page, the file it is written in, and how every PDF opens
const (
	blankPageFile = "page.typ"
	blankPage     = ""
	pdfOpening    = "%PDF-"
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

// A template compiled to a PDF comes back as one.
func TestATemplateCompiledToAPDFComesBackAsOne(test *testing.T) {
	template := typst.Template{Files: fstest.MapFS{blankPageFile: {Data: []byte(blankPage)}}, Main: blankPageFile}
	compiled, err := fixtures.TypstProgram(test).Compile(test.Context(), template, typst.Inputs{Facts: nil, Values: nil}, typst.PDF{})
	if err != nil {
		test.Fatalf("Compile(%s) = %v, want a PDF", blankPageFile, err)
	}
	if !bytes.HasPrefix(compiled, []byte(pdfOpening)) {
		test.Errorf("Compile(%s) opens with %q, want a PDF's %q", blankPageFile, compiled[:min(len(compiled), len(pdfOpening))], pdfOpening)
	}
}
