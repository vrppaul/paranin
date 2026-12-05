// Package atomicfile replaces a file of a folder whole: it writes the new text beside the file, then renames it over
// the file, so a reader meets the file as it was or as written, never half written. A write that stops leaves its
// leftover beside the file, which a reader of the folder must refuse or clean. A file that must never be replaced is
// no concern of this package. It stands on nothing of ours: the parts that write a folder their own format reads share
// it, and with it the modes of a written file and folder, which every writer of the repository's folders uses, the
// replace among them.
package atomicfile

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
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

// beingWritten is how a file written in place of another is opened beside it: to write, and made new by this open, so
// it takes the mode asked and never that of a file a stopped write left there.
const beingWritten = os.O_WRONLY | os.O_CREATE | os.O_EXCL

// Replace writes a file of a root in its place whole, as a Writer does, from one text in memory.
func Replace(root *os.Root, name string, text []byte, mode os.FileMode) error {
	written, err := Create(root, name, mode)
	if err != nil {
		return err
	}
	if _, err := written.Write(text); err != nil {
		return errors.Join(err, written.Abort())
	}
	return written.Commit()
}

// Writer writes a file of a root in its place whole, a part at a time, so a text too long to hold in memory takes the
// place of the file as Replace's does: beside it first, buffered, then kept on the disk, renamed over it, and the
// folder that holds the file kept on the disk, so the rename survives a crash. Its writes go to the file beside alone;
// Commit puts it in the file's place, and Abort takes it away. One goroutine writes it.
type Writer struct {
	root     *os.Root
	name     string
	file     *os.File
	buffered *bufio.Writer
}

// Create opens a Writer of a file of a root, made new beside it in a mode; a leftover beside it is removed first.
func Create(root *os.Root, name string, mode os.FileMode) (*Writer, error) {
	beside := Leftover(name)
	if err := root.Remove(beside); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("remove the leftover %q: %w", beside, err)
	}
	file, err := root.OpenFile(beside, beingWritten, mode)
	if err != nil {
		return nil, fmt.Errorf("make %q: %w", beside, err)
	}
	return &Writer{root: root, name: name, file: file, buffered: bufio.NewWriter(file)}, nil
}

// Write writes a part of the text after those before it.
func (written *Writer) Write(part []byte) (int, error) {
	count, err := written.buffered.Write(part)
	if err != nil {
		return count, fmt.Errorf("write %q: %w", Leftover(written.name), err)
	}
	return count, nil
}

// Commit puts the text written in the file's place: kept on the disk, renamed over the file, and the folder kept on
// the disk. Where it cannot, the file beside is taken away and the file stays as it was.
func (written *Writer) Commit() error {
	beside := Leftover(written.name)
	err := errors.Join(written.buffered.Flush(), written.file.Sync(), written.file.Close())
	if err == nil {
		err = written.root.Rename(beside, written.name)
	}
	if err != nil {
		return fmt.Errorf("write %q in place of %q: %w", beside, written.name, errors.Join(err, written.root.Remove(beside)))
	}
	return syncFolder(written.root, path.Dir(written.name))
}

// Abort takes the file beside away, leaving the file as it was.
func (written *Writer) Abort() error {
	beside := Leftover(written.name)
	if err := errors.Join(written.file.Close(), written.root.Remove(beside)); err != nil {
		return fmt.Errorf("take %q away: %w", beside, err)
	}
	return nil
}

// syncFolder makes the entries of a folder of a root durable: a file renamed over another.
func syncFolder(root *os.Root, folderName string) error {
	folder, err := root.Open(folderName)
	if err != nil {
		return fmt.Errorf("open the folder %q: %w", folderName, err)
	}
	if err := errors.Join(folder.Sync(), folder.Close()); err != nil {
		return fmt.Errorf("sync the folder %q: %w", folderName, err)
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
