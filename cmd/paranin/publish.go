package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/vrppaul/paranin/internal/atomicfile"
	"github.com/vrppaul/paranin/internal/content"
)

// How publish is written: its command, then its two words, the content folder and the folder it writes the published
// content into, by their places
const (
	publishCommand = "publish"
	publishWords   = 2
	publishedPlace = 1
)

// publishing is a copy of a content folder being made: what it is read from, the folder it is written into, and the
// paths it leaves out.
type publishing struct {
	source      fs.FS
	target      string
	unpublished []string
}

// publish copies a content folder into a new folder, leaving out what no reader may read, as a draft (content's
// Unpublished), so a public image holds no post its author has not let out; and is what the program exits with: a
// failure once the faults are printed where the folder does not load or the copy cannot be made.
func publish(contentFolder, publishedFolder string) int {
	if err := publishInto(contentFolder, publishedFolder); err != nil {
		return refused(err, contentFolder)
	}
	return succeeded
}

// publishInto copies a content folder into a new folder, its drafts left out; a fault where the folder does not load,
// the new folder stands already, or a file cannot be copied.
func publishInto(contentFolder, publishedFolder string) error {
	source := os.DirFS(contentFolder)
	snapshot, err := content.Load(source)
	if err != nil {
		return err //nolint:wrapcheck // the content's faults, printed one a line as they come
	}
	if err := os.Mkdir(publishedFolder, atomicfile.FolderMode); err != nil { //nolint:gosec // the folder its operator names
		return fmt.Errorf("make the folder of the published content: %w", err)
	}
	copying := publishing{source: source, target: publishedFolder, unpublished: snapshot.Unpublished()}
	if err := fs.WalkDir(source, ".", copying.copyEntry); err != nil {
		return fmt.Errorf("copy the published content: %w", err)
	}
	return nil
}

// copyEntry copies a file or folder of the content into the published folder, unless it is unpublished.
func (copying publishing) copyEntry(name string, entry fs.DirEntry, walkErr error) error {
	switch {
	case walkErr != nil:
		return walkErr
	case slices.Contains(copying.unpublished, name) && entry.IsDir():
		return fs.SkipDir
	case slices.Contains(copying.unpublished, name):
		return nil
	}
	target := filepath.Join(copying.target, filepath.FromSlash(name))
	if entry.IsDir() {
		if err := os.MkdirAll(target, atomicfile.FolderMode); err != nil {
			return fmt.Errorf("make %q: %w", target, err)
		}
		return nil
	}
	text, err := fs.ReadFile(copying.source, name)
	if err != nil {
		return fmt.Errorf("read %q: %w", name, err)
	}
	if err := os.WriteFile(target, text, atomicfile.FileMode); err != nil {
		return fmt.Errorf("write %q: %w", target, err)
	}
	return nil
}
