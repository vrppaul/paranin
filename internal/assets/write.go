package assets

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"

	"github.com/vrppaul/paranin/internal/atomicfile"
)

// How the drawn folder's manifest is written, for a person to read: each page on a line of its own
const manifestIndent = "  "

// ErrForeignFile is what a drawn folder is refused for: holding a file no writing of it makes, which the writing would
// take away.
var ErrForeignFile = errors.New("the drawn folder holds a file no drawing wrote")

// DrawnCard is a page's card as drawn: the path its page is served at, and the picture.
type DrawnCard struct {
	Path    string
	Picture []byte
}

// Drawing is what Typst drew of the site at once: each page's card, and the CV, as a PDF.
type Drawing struct {
	Cards     []DrawnCard
	PrintedCV []byte
}

// WriteDrawn writes a drawing into the drawn folder, made where it is missing, as writeDrawnIn has it.
func WriteDrawn(folderPath string, drawing Drawing) error {
	if err := os.MkdirAll(folderPath, atomicfile.FolderMode); err != nil {
		return fmt.Errorf("make the drawn folder %q: %w", folderPath, err)
	}
	root, err := os.OpenRoot(folderPath)
	if err != nil {
		return fmt.Errorf("open the drawn folder %q: %w", folderPath, err)
	}
	return errors.Join(writeDrawnIn(root, drawing), root.Close())
}

// writeDrawnIn writes a drawing in a root: each card's file and the CV's by what it holds, then the manifest naming
// them, each written beside its place and renamed into it whole, so a reader meets a manifest whose files are all
// there, the one before or this one; then it takes away every file the manifest names no more. A root that holds any
// file a writing does not make is refused before anything is written, so a folder named by mistake, a build's or the
// repository's, loses nothing.
func writeDrawnIn(root *os.Root, drawing Drawing) error {
	held, err := heldFiles(root)
	if err != nil {
		return err
	}
	manifest := Manifest{Cards: CardNames{}, PrintedCVFile: drawnFile(drawing.PrintedCV, printedCVEnding)}
	for _, card := range drawing.Cards {
		name := drawnFile(card.Picture, cardEnding)
		manifest.Cards[card.Path] = name
		if err := writeChanged(root, name, card.Picture); err != nil {
			return err
		}
	}
	if err := writeChanged(root, manifest.PrintedCVFile, drawing.PrintedCV); err != nil {
		return err
	}
	written, err := json.MarshalIndent(manifest, "", manifestIndent)
	if err != nil {
		return fmt.Errorf("write the drawn folder's manifest: %w", err)
	}
	if err := writeChanged(root, DrawnManifest, written); err != nil {
		return err
	}
	return removeStale(root, held, manifest)
}

// heldFiles are the files a drawn folder holds, each one a writing makes; a fault where it holds anything else.
func heldFiles(root *os.Root) ([]string, error) {
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("list the drawn folder %q: %w", root.Name(), err)
	}
	held := []string{}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !isWrittenFile(entry.Name()) {
			return nil, fmt.Errorf("%w: %q holds %q; name a folder of what Typst drew alone", ErrForeignFile, root.Name(), entry.Name())
		}
		held = append(held, entry.Name())
	}
	return held, nil
}

// isWrittenFile is whether a file's name is one a writing of the drawn folder makes: the manifest, a card or the CV,
// or any of them left beside its place by a writing that stopped before renaming it.
func isWrittenFile(name string) bool {
	written := atomicfile.Replaced(name)
	return written == DrawnManifest || isDrawnFile(written)
}

// writeChanged writes a file of a root whole where it does not hold those bytes already, so a writing that changes
// nothing touches no file, and a site watching the folder loads nothing again.
func writeChanged(root *os.Root, name string, text []byte) error {
	if held, err := root.ReadFile(name); err == nil && bytes.Equal(held, text) {
		return nil
	}
	return atomicfile.Replace(root, name, text, atomicfile.FileMode) //nolint:wrapcheck // its error names both files
}

// removeStale takes away the files a drawn folder held that its manifest names no more: cards no page shows, a CV
// printed before, and any left beside its place by a writing that stopped.
func removeStale(root *os.Root, held []string, manifest Manifest) error {
	kept := map[string]bool{DrawnManifest: true, manifest.PrintedCVFile: true}
	for _, name := range manifest.Cards {
		kept[name] = true
	}
	var faults []error
	for _, name := range slices.DeleteFunc(held, func(name string) bool { return kept[name] }) {
		// a file left beside its place may have been written again and renamed into it since
		if err := root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			faults = append(faults, err)
		}
	}
	return errors.Join(faults...)
}
