package assets_test

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/atomicfile"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
)

// The pictures a test writes by hand, each a card's as the folder holds it
const (
	resumePicture  = "the résumé's card"
	listPicture    = "the list's card"
	projectPicture = "the project's card"
)

// Cards are written into their folder whole, each page's by a name that changes with what it shows, two pages that show
// the same sharing one, under a manifest naming each; a card no page shows any more leaves the folder, and so does a
// file a writing that stopped left beside its place, so the folder holds nothing else.
func TestTheCardsFolderHoldsTheCardsWrittenAlone(test *testing.T) {
	folder := filepath.Join(test.TempDir(), "cards")
	before := []assets.DrawnCard{{Path: "/", Picture: []byte(resumePicture)}, {Path: "/blog", Picture: []byte(listPicture)}}
	after := []assets.DrawnCard{
		{Path: "/", Picture: []byte(resumePicture)},
		{Path: "/p/tidy-tool", Picture: []byte(projectPicture)},
		{Path: "/blog/series", Picture: []byte(projectPicture)},
	}
	writeTestCards(test, folder, before)
	listFile := cardNamed(test, folder, "/blog")
	fixtures.WriteIn(test, folder, atomicfile.Leftover(listFile), listPicture)
	writeTestCards(test, folder, after)
	cards, err := assets.LoadCards(os.DirFS(folder))
	if err != nil {
		test.Fatalf("LoadCards(%q) = %v, want the cards", folder, err)
	}
	pictures := map[string]string{}
	for name, file := range cards.Files() {
		pictures[name] = string(file.Body)
	}
	shown := map[string]string{}
	for _, page := range []string{"/", "/p/tidy-tool", "/blog/series"} {
		name, _ := cards.NameOf(page)
		shown[page] = pictures[name]
	}
	wantShown := map[string]string{"/": resumePicture, "/p/tidy-tool": projectPicture, "/blog/series": projectPicture}
	_, listKept := cards.NameOf("/blog")
	wantFiles := []string{cardNamed(test, folder, "/"), cardNamed(test, folder, "/p/tidy-tool"), assets.CardsManifest}
	slices.Sort(wantFiles)
	if files := fixtures.FilesIn(test, folder); !maps.Equal(shown, wantShown) || listKept || !slices.Equal(files, wantFiles) {
		test.Errorf("the cards shown = %q, the list's kept: %t, the folder holding %q; want %q, none, %q", shown, listKept, files,
			wantShown, wantFiles)
	}
}

// cardNamed is the name of the file of a page's card in a folder written, or ends the test where the folder names none.
func cardNamed(test *testing.T, folder, page string) string {
	test.Helper()
	cards, err := assets.LoadCards(os.DirFS(folder))
	if err != nil {
		test.Fatalf("LoadCards(%q) = %v, want the cards", folder, err)
	}
	name, found := cards.NameOf(page)
	if !found {
		test.Fatalf("the manifest of %q names no card of %q", folder, page)
	}
	return name
}

// writeTestCards writes cards into a folder, or ends the test where they cannot be written.
func writeTestCards(test *testing.T, folder string, drawn []assets.DrawnCard) {
	test.Helper()
	if err := assets.WriteCards(folder, drawn); err != nil {
		test.Fatalf("WriteCards(%q) = %v, want no error", folder, err)
	}
}

// A name shaped as a card's, the start of a sha256 in small hex digits and the picture's ending
const cardShapedName = "0123456789abcdef.png"

// A folder that holds anything a writing of the cards does not make is refused before anything in it changes, so a
// folder named by mistake, as a build's or the repository's, loses nothing: a folder in it, a file of another name, a
// picture not named by its hash, a name of sixteen letters not hex digits or of seventeen hex digits, and a folder or a
// link named as a card.
func TestAFolderHoldingMoreThanCardsIsRefused(test *testing.T) {
	cases := []struct {
		name  string
		place func(test *testing.T, folder string)
	}{
		{name: "a folder in it, as a build's", place: writtenAt("web/manifest.json")},
		{name: "a file of another name", place: writtenAt("notes.txt")},
		{name: "a picture not named by its hash", place: writtenAt("photo.png")},
		{name: "sixteen letters not hex digits", place: writtenAt("ghijklmnopqrstuv.png")},
		{name: "seventeen hex digits", place: writtenAt("0123456789abcdef0.png")},
		{name: "a folder named as a card", place: writtenAt(cardShapedName + "/inside.png")},
		{name: "a link named as a card", place: linkedAsACard},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := test.TempDir()
			testCase.place(test, folder)
			before := fixtures.FilesIn(test, folder)
			err := assets.WriteCards(folder, []assets.DrawnCard{{Path: "/", Picture: []byte(resumePicture)}})
			if files := fixtures.FilesIn(test, folder); !errors.Is(err, assets.ErrForeignFile) || !slices.Equal(files, before) {
				test.Errorf("WriteCards = %v, the folder holding %q; want %v, the folder holding %q", err, files, assets.ErrForeignFile, before)
			}
		})
	}
}

// writtenAt places a file at a path of a folder, made with the folders it stands in.
func writtenAt(path string) func(test *testing.T, folder string) {
	return func(test *testing.T, folder string) { fixtures.WriteIn(test, folder, path, resumePicture) }
}

// linkedAsACard places a link named as a card in a folder, leading to a file beside the folder.
func linkedAsACard(test *testing.T, folder string) {
	target := filepath.Join(test.TempDir(), resumeCardFile)
	fixtures.WriteIn(test, filepath.Dir(target), resumeCardFile, resumePicture)
	if err := os.Symlink(target, filepath.Join(folder, cardShapedName)); err != nil {
		test.Fatalf("link %s: %v", cardShapedName, err)
	}
}

// The file a link named as a card leads to
const resumeCardFile = "resume.png"

// A writing that changes no card writes no file, so a site watching the folder loads nothing again.
func TestAWritingThatChangesNoCardWritesNoFile(test *testing.T) {
	folder := test.TempDir()
	drawn := []assets.DrawnCard{{Path: "/", Picture: []byte(resumePicture)}}
	writeTestCards(test, folder, drawn)
	written := fixturesite.Day()
	for _, name := range fixtures.FilesIn(test, folder) {
		if err := os.Chtimes(filepath.Join(folder, name), written, written); err != nil {
			test.Fatalf("set the time of %s: %v", name, err)
		}
	}
	writeTestCards(test, folder, drawn)
	times := []time.Time{}
	for _, name := range fixtures.FilesIn(test, folder) {
		info, err := os.Stat(filepath.Join(folder, name))
		if err != nil {
			test.Fatalf("stat %s: %v", name, err)
		}
		times = append(times, info.ModTime().UTC())
	}
	if want := []time.Time{written, written}; !slices.Equal(times, want) {
		test.Errorf("the files written at %v, want %v: untouched", times, want)
	}
}
