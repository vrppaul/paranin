package content

import (
	"errors"
	"fmt"
	"os"
	"path"
	"time"

	"github.com/vrppaul/paranin/internal/atomicfile"
)

// Who may read and write what the content writes, as git checks a file of the repository out: its owner reads and
// writes, anyone reads, and a folder's owner lists and enters it too
const (
	revisionFileMode   = 0o644
	revisionFolderMode = 0o755
)

// How a revision's file is written: once, and only where none is there yet
const newFileOnly = os.O_WRONLY | os.O_CREATE | os.O_EXCL

// TakeRevision takes a revision of a post's current version out at a moment, beside the post in its content folder, and
// dates the post as updated on the moment's day, so the folder loads again at once (docs/FOUNDATION.md §5.4,
// Revisions): the revision's path in the folder. It is a fault where the version came out on the moment's day or later,
// or the post's text is its newest revision's already; and where a file of that name is there, which is kept as it was
// and leaves the post undated.
func TakeRevision(folderPath string, post Post, now time.Time) (string, error) {
	taken, err := revisionOf(post, now)
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(folderPath)
	if err != nil {
		return "", fmt.Errorf("open the content folder %q: %w", folderPath, err)
	}
	err = writeRevisionIn(root, taken)
	if err == nil {
		err = datePostIn(root, post, now)
	}
	if err = errors.Join(err, root.Close()); err != nil {
		return "", err
	}
	return taken.path, nil
}

// writeRevisionIn writes a revision's file in a root, making its revisions folder where it is missing, never over a
// file there, and takes it away where it could not be written whole. A reload that meets the file half written refuses
// it as it refuses the whole one, which the post's current version's day names, until the post is dated by a later
// update.
func writeRevisionIn(root *os.Root, taken revisionFile) error {
	if err := root.MkdirAll(path.Dir(taken.path), revisionFolderMode); err != nil {
		return fmt.Errorf("make the revisions folder of %q: %w", taken.path, err)
	}
	file, err := root.OpenFile(taken.path, newFileOnly, revisionFileMode)
	if err != nil {
		return fmt.Errorf("make the revision %q: %w", taken.path, err)
	}
	_, err = file.Write(taken.text)
	if err = errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("write the revision %q: %w", taken.path, errors.Join(err, root.Remove(taken.path)))
	}
	return nil
}

// datePostIn dates a post's file in a root as updated on the day a moment falls on in the post's zone, every other byte
// as its author wrote it, and writes it in its place whole, its mode kept.
func datePostIn(root *os.Root, post Post, now time.Time) error {
	file := textPath(post.Slug, post.Translation)
	written, err := root.ReadFile(file)
	if err != nil {
		return fmt.Errorf("read the post %q: %w", file, err)
	}
	dated, err := updatedText(post, file, written, now)
	if err != nil {
		return fmt.Errorf("date the post %q: %w", file, err)
	}
	info, err := root.Stat(file)
	if err != nil {
		return fmt.Errorf("read the mode of the post %q: %w", file, err)
	}
	return atomicfile.Replace(root, file, dated, info.Mode().Perm()) //nolint:wrapcheck // its error names both files
}
