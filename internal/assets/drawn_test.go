package assets_test

import (
	"maps"
	"os"
	"testing"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// The drawn fixture's files a test reads and changes, from its root, beside its manifest: two cards and the CV
const (
	resumeCard    = "resume-fixture.png"
	pageCard      = "page-fixture.png"
	printedCVFile = "cv-fixture.pdf"
)

// The cards are every card the drawn folder's manifest names, each once, by its name, as a PNG, and each page's card is
// the file the manifest names for the path the page is served at; a file the manifest names not is none of them. The
// CV is the file it names as the CV, as a PDF.
func TestWhatWasDrawnIsTheFilesItsManifestNames(test *testing.T) {
	drawn := fixtures.LoadedDrawn(test)
	wantCards := map[string]assets.File{
		resumeCard: {ContentType: assets.CardType, Body: []byte("PNG résumé fixture\n")},
		pageCard:   {ContentType: assets.CardType, Body: []byte("PNG page fixture\n")},
	}
	if got := maps.Collect(drawn.Cards()); !maps.EqualFunc(got, wantCards, sameFile) {
		test.Errorf("Cards() = %q, want %q", got, wantCards)
	}
	if got, want := drawn.PrintedCV(), (assets.File{ContentType: assets.PrintedCVType, Body: []byte("%PDF-1.7 CV fixture\n")}); !sameFile(got, want) {
		test.Errorf("PrintedCV() = %q, want %q", got, want)
	}
	cases := []struct {
		page      string
		wantName  string
		wantFound bool
	}{
		{page: "/", wantName: resumeCard, wantFound: true},
		{page: "/ru/blog/reading-slowly", wantName: pageCard, wantFound: true},
		{page: "/experience", wantName: "", wantFound: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.page, func(test *testing.T) {
			if name, found := drawn.NameOf(testCase.page); name != testCase.wantName || found != testCase.wantFound {
				test.Errorf("NameOf(%q) = %q, %t; want %q, %t", testCase.page, name, found, testCase.wantName, testCase.wantFound)
			}
		})
	}
}

// What the site cannot serve is refused: no manifest, one that does not read, a card it names missing or of a type no
// card is drawn in, no CV named, the CV missing, and a CV that is no PDF.
func TestWhatNoSiteServesIsRefused(test *testing.T) {
	cases := []struct {
		name   string
		change func(test *testing.T, folder string)
	}{
		{name: "no manifest", change: func(test *testing.T, folder string) { removeFile(test, folder, manifestPath) }},
		{name: "a manifest that does not read", change: func(test *testing.T, folder string) { fixtures.ReplaceIn(test, folder, manifestPath, "{", "[") }},
		{name: "a card missing", change: func(test *testing.T, folder string) { removeFile(test, folder, pageCard) }},
		{name: "a card of another type", change: func(test *testing.T, folder string) { renameNamed(test, folder, resumeCard, "resume-fixture.svg") }},
		{name: "no CV named", change: replacedIn(manifestPath, `"`+printedCVFile+`"`, `""`)},
		{name: "the CV missing", change: func(test *testing.T, folder string) { removeFile(test, folder, printedCVFile) }},
		{name: "a CV that is no PDF", change: replacedIn(printedCVFile, "%PDF-", "%PNG-")},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := fixtures.Copy(test, fixtures.DrawnFolder(test))
			testCase.change(test, folder)
			if drawn, err := assets.LoadDrawn(os.DirFS(folder)); drawn != nil || err == nil {
				test.Errorf("LoadDrawn = %v, %v; want nothing drawn and a fault", drawn, err)
			}
		})
	}
}

// replacedIn writes text over other text in a file of a folder, as a case of a table names the change.
func replacedIn(file, original, replacement string) func(test *testing.T, folder string) {
	return func(test *testing.T, folder string) { fixtures.ReplaceIn(test, folder, file, original, replacement) }
}
