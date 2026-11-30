package assets

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"iter"
	"maps"
	"path"
	"slices"
	"strings"
)

// The drawn folder's manifest, at its root, which its drawing writes last and the site never serves
const DrawnManifest = manifestFile

// CardNames are the name of each page's card's file, by the path the page is served at, as the drawn folder's
// manifest writes them: two pages whose cards are the same picture name one file.
type CardNames map[string]string

// Manifest is what the drawn folder's manifest names: each page's card's file by the path the page is served at, and
// the CV's file.
type Manifest struct {
	Cards         CardNames `json:"cards"`
	PrintedCVFile string    `json:"cv"`
}

// How a drawn file is named: by the start of the sha256 of what it holds, 64 bits in small hex digits, so its name
// changes with what it shows and no two files of a site share one, then the ending of its type
const (
	drawnHashLetters = 16
	hexDigits        = "0123456789abcdef"
	cardEnding       = ".png"
	printedCVEnding  = ".pdf"
)

// What every card is: the type it is drawn and served in, and its size in pixels, the one a link's preview wants
// (docs/SEO.md, A card), which the drawing sets the template to and a page's head names the card by
const (
	CardType   = "image/png"
	CardWidth  = 1200
	CardHeight = 630
)

// What the CV is: the type it is printed and served in, and the bytes every PDF opens with, by which a file is known
// to be one
const (
	PrintedCVType    = "application/pdf"
	printedCVOpening = "%PDF-"
)

// The faults the drawn folder can hold
var errDrawn = errors.New("the drawn folder has a fault")

// Drawn is what the build drew of the site with Typst (ADR-0005), read whole from its folder: each page's card's name
// by the path the page is served at, every card's file by its name, and the CV.
type Drawn struct {
	names     CardNames
	files     map[string]File
	printedCV File
}

// drawnFile is the name of the file what was drawn is written to, by what it holds and the ending of its type.
func drawnFile(drawn []byte, ending string) string {
	sum := sha256.Sum256(drawn)
	return hex.EncodeToString(sum[:])[:drawnHashLetters] + ending
}

// isDrawnFile is whether a name is one drawnFile gives, of a card or of the CV.
func isDrawnFile(name string) bool {
	hash, ending := strings.TrimSuffix(name, path.Ext(name)), path.Ext(name)
	return (ending == cardEnding || ending == printedCVEnding) && len(hash) == drawnHashLetters && strings.Trim(hash, hexDigits) == ""
}

// LoadDrawn reads what was drawn from its folder: the cards and the CV, or every fault that keeps the site from
// serving them: no manifest, one that does not read, a card it names missing or of no card's type, no CV named, or one
// missing or no PDF. A file the manifest names not is never read, so the site serves nothing of the folder but what it
// names.
func LoadDrawn(folder fs.FS) (*Drawn, error) {
	manifest, err := readJSON[Manifest](folder, DrawnManifest, errDrawn)
	if err != nil {
		return nil, err
	}
	files := map[string]File{}
	var faults []error
	for _, name := range slices.Compact(slices.Sorted(maps.Values(manifest.Cards))) {
		file, err := readCard(folder, name)
		if err != nil {
			faults = append(faults, err)
			continue
		}
		files[name] = file
	}
	printedCV, err := readPrintedCV(folder, manifest.PrintedCVFile)
	if err := errors.Join(append(faults, err)...); err != nil {
		return nil, err
	}
	return &Drawn{names: manifest.Cards, files: files, printedCV: printedCV}, nil
}

// readCard reads a card's file by its name; a fault where it is missing or of no card's type.
func readCard(folder fs.FS, name string) (File, error) {
	if path.Ext(name) != cardEnding {
		return File{ContentType: "", Body: nil}, fmt.Errorf("%w: %s names %q, which is no %s", errDrawn, DrawnManifest, name, cardEnding)
	}
	body, err := fs.ReadFile(folder, name)
	if err != nil {
		return File{ContentType: "", Body: nil}, fmt.Errorf(unreadFile, errDrawn, name, err)
	}
	return File{ContentType: CardType, Body: body}, nil
}

// readPrintedCV reads the CV's file by its name; a fault where the manifest names none, or it is missing or no PDF.
func readPrintedCV(folder fs.FS, name string) (File, error) {
	none := File{ContentType: "", Body: nil}
	if name == "" {
		return none, fmt.Errorf("%w: %s names no CV; paranin draw prints it", errDrawn, DrawnManifest)
	}
	body, err := fs.ReadFile(folder, name)
	if err != nil {
		return none, fmt.Errorf(unreadFile, errDrawn, name, err)
	}
	if path.Ext(name) != printedCVEnding || !bytes.HasPrefix(body, []byte(printedCVOpening)) {
		return none, fmt.Errorf("%w: %s names %q as the CV, which is no PDF", errDrawn, DrawnManifest, name)
	}
	return File{ContentType: PrintedCVType, Body: body}, nil
}

// NameOf is the name of the file of a page's card, by the path the page is served at, and whether the page has one.
func (drawn *Drawn) NameOf(page string) (string, bool) {
	name, found := drawn.names[page]
	return name, found
}

// Cards are every card's file, by its name.
func (drawn *Drawn) Cards() iter.Seq2[string, File] {
	return maps.All(drawn.files)
}

// PrintedCV is the CV, as a PDF.
func (drawn *Drawn) PrintedCV() File {
	return drawn.printedCV
}
