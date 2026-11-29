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

// Who may read and write what is written to the cards' folder: its owner reads and writes, anyone reads, and a
// folder's owner lists and enters it too
const (
	cardFileMode   = 0o644
	cardFolderMode = 0o755
)

// How the cards' manifest is written, for a person to read: each page on a line of its own
const manifestIndent = "  "

// ErrForeignFile is what a cards' folder is refused for: holding a file no writing of the cards makes, which the
// writing would take away.
var ErrForeignFile = errors.New("the cards' folder holds what is no card")

// DrawnCard is a page's card as drawn: the path its page is served at, and the picture.
type DrawnCard struct {
	Path    string
	Picture []byte
}

// WriteCards writes cards into their folder, made where it is missing, as writeCardsIn has it.
func WriteCards(folderPath string, drawn []DrawnCard) error {
	if err := os.MkdirAll(folderPath, cardFolderMode); err != nil {
		return fmt.Errorf("make the cards' folder %q: %w", folderPath, err)
	}
	root, err := os.OpenRoot(folderPath)
	if err != nil {
		return fmt.Errorf("open the cards' folder %q: %w", folderPath, err)
	}
	return errors.Join(writeCardsIn(root, drawn), root.Close())
}

// writeCardsIn writes cards in a root: each card's file by what it holds, then the manifest naming them, each written
// beside its place and renamed into it whole, so a reader meets a manifest whose cards are all there, the one before
// or this one; then it takes away every card the manifest names no more. A root that holds any file a writing does not
// make is refused before anything is written, so a folder named by mistake, a build's or the repository's, loses
// nothing.
func writeCardsIn(root *os.Root, drawn []DrawnCard) error {
	held, err := heldFiles(root)
	if err != nil {
		return err
	}
	names := CardNames{}
	for _, card := range drawn {
		name := cardFile(card.Picture)
		names[card.Path] = name
		if err := writeChanged(root, name, card.Picture); err != nil {
			return err
		}
	}
	manifest, err := json.MarshalIndent(names, "", manifestIndent)
	if err != nil {
		return fmt.Errorf("write the cards' manifest: %w", err)
	}
	if err := writeChanged(root, CardsManifest, manifest); err != nil {
		return err
	}
	return removeStale(root, held, names)
}

// heldFiles are the files a cards' folder holds, each one a writing makes; a fault where it holds anything else.
func heldFiles(root *os.Root) ([]string, error) {
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("list the cards' folder %q: %w", root.Name(), err)
	}
	held := []string{}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !isWrittenFile(entry.Name()) {
			return nil, fmt.Errorf("%w: %q holds %q; name a folder of the cards alone", ErrForeignFile, root.Name(), entry.Name())
		}
		held = append(held, entry.Name())
	}
	return held, nil
}

// isWrittenFile is whether a file's name is one a writing of the cards makes: the manifest or a card, or either left
// beside its place by a writing that stopped before renaming it.
func isWrittenFile(name string) bool {
	written := atomicfile.Replaced(name)
	return written == CardsManifest || isCardFile(written)
}

// writeChanged writes a file of a root whole where it does not hold those bytes already, so a writing that changes no
// card touches no file, and a site watching the folder loads nothing again.
func writeChanged(root *os.Root, name string, text []byte) error {
	if held, err := root.ReadFile(name); err == nil && bytes.Equal(held, text) {
		return nil
	}
	return atomicfile.Replace(root, name, text, cardFileMode) //nolint:wrapcheck // its error names both files
}

// removeStale takes away the files a cards' folder held that its manifest names no more: cards no page shows, and any
// left beside its place by a writing that stopped.
func removeStale(root *os.Root, held []string, names CardNames) error {
	kept := map[string]bool{CardsManifest: true}
	for _, name := range names {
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
