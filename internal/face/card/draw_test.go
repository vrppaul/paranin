package card

import (
	"bytes"
	"errors"
	"image/png"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// The Typst the tests draw with, found on the path as the build finds it, and one of another version
const (
	typstProgram = "typst"
	otherTypst   = "testdata/typst-0.14.0"
)

// A Typst of another version than the cards are drawn with is refused before it draws a card.
func TestATypstOfAnotherVersionIsRefused(test *testing.T) {
	if _, err := NewDrawer(test.Context(), otherTypst, fixtures.InModule(test, FacesFolder)); !errors.Is(err, errTypstVersion) {
		test.Errorf("NewDrawer(%s) = %v, want %v", otherTypst, err, errTypstVersion)
	}
}

// A folder that lacks a face the cards are set in is refused before a card is drawn, where Typst would set another
// face and the template's measures would fail: none at all, and one of other files.
func TestAFolderLackingTheCardsFacesIsRefused(test *testing.T) {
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
			if _, err := NewDrawer(test.Context(), typstProgram, testCase.faces); !errors.Is(err, errNoFaces) {
				test.Errorf("NewDrawer(%s, %q) = %v, want %v", typstProgram, testCase.faces, err, errNoFaces)
			}
		})
	}
}

// A card is drawn as a PNG of Open Graph's size for a page's image.
func TestACardIsDrawnAsAPictureOfItsSize(test *testing.T) {
	drawn, err := typstDrawer(test).Draw(test.Context(), Resume{Name: "Mira Example", Line: "Software Engineer", WayIn: fixtureWayIn})
	if err != nil {
		test.Fatalf("Draw = %v, want a picture", err)
	}
	size, err := png.DecodeConfig(bytes.NewReader(drawn))
	if err != nil || size.Width != assets.CardWidth || size.Height != assets.CardHeight {
		test.Errorf("the card drawn = %d×%d (%v), want a PNG %d×%d", size.Width, size.Height, err, assets.CardWidth, assets.CardHeight)
	}
}

// The cards' mark stands in block letters on every card, so a mark with a letter they cannot draw is refused, on the
// list's card as on a post's, before Typst is run.
func TestAMarkTheBlockLettersCannotDrawIsRefused(test *testing.T) {
	cases := []struct {
		name  string
		facts Facts
	}{
		{name: "the list", facts: List{Mark: "блог", Line: "Что читает автор, и как.", WayIn: fixtureWayIn}},
		{name: "a post", facts: Post{Mark: "блог", Day: "15 нояб. 2026", Series: "", Title: "Медленное чтение", Lead: "", WayIn: fixtureWayIn}},
	}
	drawer := typstDrawer(test)
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if _, err := drawer.Draw(test.Context(), testCase.facts); !errors.Is(err, errUndrawnMark) {
				test.Errorf("Draw(%+v) = %v, want %v", testCase.facts, err, errUndrawnMark)
			}
		})
	}
}

// typstDrawer draws with the Typst on the path, in the cards' faces; the test ends where there is none, or another
// version.
func typstDrawer(test *testing.T) Drawer {
	test.Helper()
	program, err := exec.LookPath(typstProgram)
	if err != nil {
		test.Fatalf("find %s: %v; install it with go run ./scripts/typst", typstProgram, err)
	}
	drawer, err := NewDrawer(test.Context(), program, fixtures.InModule(test, FacesFolder))
	if err != nil {
		test.Fatalf("NewDrawer(%s) = %v", program, err)
	}
	return drawer
}
