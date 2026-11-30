// Package atomicfile replaces a file of a folder whole: it writes the new text beside the file, then renames it over
// the file, so a reader meets the file as it was or as written, never half written. A write that stops leaves its
// leftover beside the file, which a reader of the folder must refuse or clean. A file that must never be replaced is
// no concern of this package. It stands on nothing of ours: the parts that write a folder their own format reads share
// it, and with it the modes of a written file and folder, which every writer of the repository's folders uses, the
// replace among them.
package atomicfile

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// The modes of a file and a folder the repository writes, as git checks a file out: the owner reads and writes, anyone
// reads, and a folder's owner lists and enters it too.
const (
	FileMode   os.FileMode = 0o644
	FolderMode os.FileMode = 0o755
)

// leftoverEnding is what a file written in place of another is called beside it until it takes the other's place: the
// other's name and this ending.
const leftoverEnding = ".replacing"

// beingWritten is how a file written in place of another is opened beside it: to write, made new, or emptied where one
// was left.
const beingWritten = os.O_WRONLY | os.O_CREATE | os.O_TRUNC

// rootFolder is the root's own folder, which a rename is made durable in.
const rootFolder = "."

// Replace writes a file of a root in its place whole: beside it first, kept on the disk, then renamed over it, and the
// root's folder kept on the disk, so the rename survives a crash. The one beside it is taken away where it could not
// take the file's place.
func Replace(root *os.Root, name string, text []byte, mode os.FileMode) error {
	beside := Leftover(name)
	written, err := root.OpenFile(beside, beingWritten, mode)
	if err != nil {
		return fmt.Errorf("make %q: %w", beside, err)
	}
	_, err = written.Write(text)
	err = errors.Join(err, written.Sync(), written.Close())
	if err == nil {
		err = root.Rename(beside, name)
	}
	if err != nil {
		return fmt.Errorf("write %q in place of %q: %w", beside, name, errors.Join(err, root.Remove(beside)))
	}
	return syncFolder(root)
}

// syncFolder makes the entries of a root's folder durable: a file renamed over another.
func syncFolder(root *os.Root) error {
	folder, err := root.Open(rootFolder)
	if err != nil {
		return fmt.Errorf("open the folder of %q: %w", root.Name(), err)
	}
	if err := errors.Join(folder.Sync(), folder.Close()); err != nil {
		return fmt.Errorf("sync the folder of %q: %w", root.Name(), err)
	}
	return nil
}

// Leftover is the name Replace writes a file beside the one it replaces, which stays there where the write stops before
// its rename.
func Leftover(name string) string {
	return name + leftoverEnding
}

// Replaced is the name a leftover was to take the place of: a leftover is the file a write that stopped before its
// rename leaves beside the other. A name that is no leftover's comes back as it is.
//
//wrapper:names the leftover, which a cut of an ending does not
func Replaced(file string) string {
	return strings.TrimSuffix(file, leftoverEnding)
}
