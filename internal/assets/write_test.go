package assets_test

import (
	"encoding/json"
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

// The pictures a test writes by hand, each a card's as the folder holds it, and the CVs, each opening as a PDF does
const (
	resumePicture  = "the résumé's card"
	listPicture    = "the list's card"
	projectPicture = "the project's card"
	firstCV        = "%PDF-1.7 the CV"
	revisedCV      = "%PDF-1.7 the CV, revised"
)

// The name of the folder a test writes what was drawn into
const drawnFolderName = "drawn"

// cardsWrittenTwice writes cards with the CV into a folder, then other cards over them, and returns the folder.
func cardsWrittenTwice(test *testing.T, first, second []assets.DrawnCard) string {
	test.Helper()
	folder := filepath.Join(test.TempDir(), drawnFolderName)
	writeTestDrawing(test, folder, assets.Drawing{Cards: first, PrintedCV: []byte(firstCV)})
	writeTestDrawing(test, folder, assets.Drawing{Cards: second, PrintedCV: []byte(firstCV)})
	return folder
}

// loadedFrom is what a folder written holds, loaded, or ends the test where it does not load.
func loadedFrom(test *testing.T, folder string) *assets.Drawn {
	test.Helper()
	drawn, err := assets.LoadDrawn(os.DirFS(folder))
	if err != nil {
		test.Fatalf("LoadDrawn(%q) = %v, want what was drawn", folder, err)
	}
	return drawn
}

// pictureOf is the picture of a page's card in a folder written.
func pictureOf(test *testing.T, folder, page string) string {
	test.Helper()
	return string(maps.Collect(loadedFrom(test, folder).Cards())[cardNamed(test, folder, page)].Body)
}

// A card rewritten for a picture that changed takes the new picture under another name, and the old file leaves the
// folder.
func TestACardsPictureChangedTakesAnotherNameAndTheOldLeaves(test *testing.T) {
	folder := filepath.Join(test.TempDir(), drawnFolderName)
	writeTestDrawing(test, folder, assets.Drawing{Cards: []assets.DrawnCard{{Path: "/", Picture: []byte(resumePicture)}}, PrintedCV: []byte(firstCV)})
	oldName := cardNamed(test, folder, "/")
	writeTestDrawing(test, folder, assets.Drawing{Cards: []assets.DrawnCard{{Path: "/", Picture: []byte(listPicture)}}, PrintedCV: []byte(firstCV)})
	newName, files := cardNamed(test, folder, "/"), fixtures.FilesIn(test, folder)
	wantFiles := sortedNames(newName, printedCVNamed(test, folder), assets.DrawnManifest)
	if shown := pictureOf(test, folder, "/"); newName == oldName || shown != listPicture || !slices.Equal(files, wantFiles) {
		test.Errorf("the card is %q before and %q after, showing %q, in the folder %q; want another name, %q and the folder %q",
			oldName, newName, shown, files, listPicture, wantFiles)
	}
}

// A CV printed anew takes its new bytes under another name, and the old file leaves the folder.
func TestACVPrintedAnewTakesAnotherNameAndTheOldLeaves(test *testing.T) {
	folder := filepath.Join(test.TempDir(), drawnFolderName)
	writeTestDrawing(test, folder, assets.Drawing{Cards: nil, PrintedCV: []byte(firstCV)})
	oldName := printedCVNamed(test, folder)
	writeTestDrawing(test, folder, assets.Drawing{Cards: nil, PrintedCV: []byte(revisedCV)})
	newName, files := printedCVNamed(test, folder), fixtures.FilesIn(test, folder)
	shown := string(loadedFrom(test, folder).PrintedCV().Body)
	if newName == oldName || shown != revisedCV || !slices.Equal(files, sortedNames(newName, assets.DrawnManifest)) {
		test.Errorf("the CV is %q before and %q after, holding %q, in the folder %q; want another name, %q, beside the manifest alone",
			oldName, newName, shown, files, revisedCV)
	}
}

// Two pages that show the same picture share one file of the folder.
func TestTwoPagesShowingOnePictureShareOneFile(test *testing.T) {
	folder := cardsWrittenTwice(test, nil, []assets.DrawnCard{{Path: "/p/tidy-tool", Picture: []byte(projectPicture)}, {Path: "/blog/series", Picture: []byte(projectPicture)}})
	first, second := cardNamed(test, folder, "/p/tidy-tool"), cardNamed(test, folder, "/blog/series")
	if files := fixtures.FilesIn(test, folder); first != second || !slices.Equal(files, sortedNames(first, printedCVNamed(test, folder), assets.DrawnManifest)) {
		test.Errorf("the cards of two pages with one picture are %q and %q, the folder %q; want one file beside the CV and the manifest", first, second, files)
	}
}

// A card no page shows any more leaves the folder, and the manifest names it no more.
func TestACardNoPageShowsAnyMoreLeavesTheFolder(test *testing.T) {
	before := []assets.DrawnCard{{Path: "/", Picture: []byte(resumePicture)}, {Path: "/blog", Picture: []byte(listPicture)}}
	folder := cardsWrittenTwice(test, before, before[:1])
	_, listKept := loadedFrom(test, folder).NameOf("/blog")
	wantFiles := sortedNames(cardNamed(test, folder, "/"), printedCVNamed(test, folder), assets.DrawnManifest)
	if files := fixtures.FilesIn(test, folder); listKept || !slices.Equal(files, wantFiles) {
		test.Errorf("the list's card kept: %t, the folder holding %q; want none, %q", listKept, files, wantFiles)
	}
}

// A file a writing that stopped left beside its place leaves the folder at the next writing.
func TestALeftoverOfAStoppedWritingLeavesTheFolder(test *testing.T) {
	drawing := assets.Drawing{Cards: []assets.DrawnCard{{Path: "/", Picture: []byte(resumePicture)}}, PrintedCV: []byte(firstCV)}
	folder := filepath.Join(test.TempDir(), drawnFolderName)
	writeTestDrawing(test, folder, drawing)
	fixtures.WriteIn(test, folder, atomicfile.Leftover(cardNamed(test, folder, "/")), resumePicture)
	writeTestDrawing(test, folder, drawing)
	wantFiles := sortedNames(cardNamed(test, folder, "/"), printedCVNamed(test, folder), assets.DrawnManifest)
	if files := fixtures.FilesIn(test, folder); !slices.Equal(files, wantFiles) {
		test.Errorf("the folder holds %q after a leftover and a writing, want %q", files, wantFiles)
	}
}

// cardNamed is the name of the file of a page's card in a folder written, or ends the test where the folder names none.
func cardNamed(test *testing.T, folder, page string) string {
	test.Helper()
	name, found := loadedFrom(test, folder).NameOf(page)
	if !found {
		test.Fatalf("the manifest of %q names no card of %q", folder, page)
	}
	return name
}

// printedCVNamed is the name of the CV's file in a folder written, as its manifest names it.
func printedCVNamed(test *testing.T, folder string) string {
	test.Helper()
	written, err := os.ReadFile(filepath.Join(folder, assets.DrawnManifest))
	if err != nil {
		test.Fatalf("read the manifest of %q: %v", folder, err)
	}
	var manifest assets.Manifest
	if err := json.Unmarshal(written, &manifest); err != nil {
		test.Fatalf("decode the manifest of %q: %v", folder, err)
	}
	return manifest.PrintedCV
}

// sortedNames are names in order, as a folder's files are listed.
//
//wrapper:names the files a test wants a folder to hold, in the order fixtures.FilesIn lists them
func sortedNames(names ...string) []string {
	return slices.Sorted(slices.Values(names))
}

// writeTestDrawing writes a drawing into a folder, or ends the test where it cannot be written.
func writeTestDrawing(test *testing.T, folder string, drawing assets.Drawing) {
	test.Helper()
	if err := assets.WriteDrawn(folder, drawing); err != nil {
		test.Fatalf("WriteDrawn(%q) = %v, want no error", folder, err)
	}
}

// A name shaped as a card's, the start of a sha256 in small hex digits and the picture's ending
const cardShapedName = "0123456789abcdef.png"

// A folder that holds anything a writing of what was drawn does not make is refused before anything in it changes, so
// a folder named by mistake, as a build's or the repository's, loses nothing: a folder in it, a file of another name, a
// picture or a PDF not named by its hash, a name of sixteen letters not hex digits or of seventeen hex digits, and a
// folder or a link named as a card.
func TestAFolderHoldingMoreThanWhatWasDrawnIsRefused(test *testing.T) {
	cases := []struct {
		name  string
		place func(test *testing.T, folder string)
	}{
		{name: "a folder in it, as a build's", place: writtenAt("web/manifest.json")},
		{name: "a file of another name", place: writtenAt("notes.txt")},
		{name: "a picture not named by its hash", place: writtenAt("photo.png")},
		{name: "a PDF not named by its hash", place: writtenAt("resume.pdf")},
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
			err := assets.WriteDrawn(folder, assets.Drawing{Cards: []assets.DrawnCard{{Path: "/", Picture: []byte(resumePicture)}}, PrintedCV: []byte(firstCV)})
			if files := fixtures.FilesIn(test, folder); !errors.Is(err, assets.ErrForeignFile) || !slices.Equal(files, before) {
				test.Errorf("WriteDrawn = %v, the folder holding %q; want %v, the folder holding %q", err, files, assets.ErrForeignFile, before)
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

// A writing that changes nothing writes no file, so a site watching the folder loads nothing again.
func TestAWritingThatChangesNothingWritesNoFile(test *testing.T) {
	folder := test.TempDir()
	drawing := assets.Drawing{Cards: []assets.DrawnCard{{Path: "/", Picture: []byte(resumePicture)}}, PrintedCV: []byte(firstCV)}
	writeTestDrawing(test, folder, drawing)
	written := fixturesite.Day()
	for _, name := range fixtures.FilesIn(test, folder) {
		if err := os.Chtimes(filepath.Join(folder, name), written, written); err != nil {
			test.Fatalf("set the time of %s: %v", name, err)
		}
	}
	writeTestDrawing(test, folder, drawing)
	times := []time.Time{}
	for _, name := range fixtures.FilesIn(test, folder) {
		info, err := os.Stat(filepath.Join(folder, name))
		if err != nil {
			test.Fatalf("stat %s: %v", name, err)
		}
		times = append(times, info.ModTime().UTC())
	}
	if want := []time.Time{written, written, written}; !slices.Equal(times, want) {
		test.Errorf("the files written at %v, want %v: untouched", times, want)
	}
}
