package atomicfile

import (
	"os"
	"path/filepath"
	"testing"
)

// The names and words of the files a test writes.
const (
	fileName   = "page.txt"
	oldText    = "old"
	newText    = "new"
	insideName = "inside.txt"
	insideText = "inside"
	belowName  = "below"
	// askedMode is a mode no umask of a usual kind changes: the owner alone reads and writes
	askedMode os.FileMode = 0o600
	// widerMode lets anyone read and write
	widerMode os.FileMode = 0o666
)

// openedRoot is the root of a folder of the test.
func openedRoot(test *testing.T) (*os.Root, string) {
	folder := test.TempDir()
	root, err := os.OpenRoot(folder)
	if err != nil {
		test.Fatalf("OpenRoot(%q) = %v, want a root", folder, err)
	}
	test.Cleanup(func() { _ = root.Close() })
	return root, folder
}

// A file replaced is the text written whole, in the mode asked, with no leftover beside it.
func TestAFileIsReplacedWholeWithNoLeftover(test *testing.T) {
	root, folder := openedRoot(test)
	if err := os.WriteFile(filepath.Join(folder, fileName), []byte(oldText), FileMode); err != nil {
		test.Fatalf("write the old file: %v", err)
	}
	if err := Replace(root, fileName, []byte(newText), askedMode); err != nil {
		test.Fatalf("Replace = %v, want the file replaced", err)
	}
	got, err := os.ReadFile(filepath.Join(folder, fileName))
	if err != nil || string(got) != newText {
		test.Errorf("the file holds %q, %v; want %q", got, err, newText)
	}
	if status, err := os.Stat(filepath.Join(folder, fileName)); err != nil || status.Mode().Perm() != askedMode {
		test.Errorf("the file has the mode %v, %v; want %v", status, err, askedMode)
	}
	if _, err := os.Stat(filepath.Join(folder, Leftover(fileName))); !os.IsNotExist(err) {
		test.Errorf("a leftover stands beside the file after the replace: %v, want none", err)
	}
}

// A leftover a stopped write left with a wider mode passes none of it on: the file replaced has the mode asked.
func TestALeftoversModeIsNotPassedOn(test *testing.T) {
	root, folder := openedRoot(test)
	leftover := filepath.Join(folder, Leftover(fileName))
	if err := os.WriteFile(leftover, []byte(oldText), askedMode); err != nil {
		test.Fatalf("write the leftover: %v", err)
	}
	// set after the write, so no umask narrows it
	if err := os.Chmod(leftover, widerMode); err != nil {
		test.Fatalf("widen the leftover's mode: %v", err)
	}
	if err := Replace(root, fileName, []byte(newText), askedMode); err != nil {
		test.Fatalf("Replace = %v, want the file replaced", err)
	}
	if status, err := os.Stat(filepath.Join(folder, fileName)); err != nil || status.Mode().Perm() != askedMode {
		test.Errorf("the file has the mode %v, %v; want %v", status, err, askedMode)
	}
}

// A file in a folder below the root is replaced whole, as one at the root is.
func TestAFileInAFolderBelowTheRootIsReplacedWhole(test *testing.T) {
	root, folder := openedRoot(test)
	nested := filepath.Join(belowName, fileName)
	if err := root.MkdirAll(filepath.Dir(nested), FolderMode); err != nil {
		test.Fatalf("make the folder of %q: %v", nested, err)
	}
	if err := Replace(root, nested, []byte(newText), FileMode); err != nil {
		test.Fatalf("Replace(%q) = %v, want the file written", nested, err)
	}
	got, err := os.ReadFile(filepath.Join(folder, nested))
	if err != nil || string(got) != newText {
		test.Errorf("the file holds %q, %v; want %q", got, err, newText)
	}
}

// A write that cannot take the file's place leaves what stood there whole and leaves no leftover. Here a folder holding
// a file stands in the file's place, which no rename can take.
func TestAFailedReplaceLeavesWhatStoodWholeAndNoLeftover(test *testing.T) {
	root, folder := openedRoot(test)
	standing := filepath.Join(folder, fileName)
	if err := os.Mkdir(standing, FolderMode); err != nil {
		test.Fatalf("make the folder in the file's place: %v", err)
	}
	if err := os.WriteFile(filepath.Join(standing, insideName), []byte(insideText), FileMode); err != nil {
		test.Fatalf("write a file in it: %v", err)
	}
	if err := Replace(root, fileName, []byte(newText), FileMode); err == nil {
		test.Fatalf("Replace over a folder holding a file = nil, want a fault")
	}
	kept, err := os.ReadFile(filepath.Join(standing, insideName))
	if err != nil || string(kept) != insideText {
		test.Errorf("what stood in the file's place holds %q, %v; want %q whole", kept, err, insideText)
	}
	if _, err := os.Stat(filepath.Join(folder, Leftover(fileName))); !os.IsNotExist(err) {
		test.Errorf("a leftover stands beside after the failed replace: %v, want none", err)
	}
}

// A file written a part at a time stands as it was until the write is committed, which puts every part in its place,
// in order, with no leftover; a write aborted leaves the file as it was and no leftover.
func TestAFileWrittenInPartsTakesItsPlaceOnlyWhenCommitted(test *testing.T) {
	for _, isCommitted := range []bool{true, false} {
		root, folder := openedRoot(test)
		path := filepath.Join(folder, fileName)
		if err := os.WriteFile(path, []byte(oldText), FileMode); err != nil {
			test.Fatalf("write the old file: %v", err)
		}
		written, err := Create(root, fileName, askedMode)
		if err != nil {
			test.Fatalf("Create = %v, want a writer", err)
		}
		for _, part := range []string{newText, insideText} {
			if _, err := written.Write([]byte(part)); err != nil {
				test.Fatalf("Write(%q) = %v", part, err)
			}
		}
		meanwhile, _ := os.ReadFile(path)
		want, end := oldText, written.Abort
		if isCommitted {
			want, end = newText+insideText, written.Commit
		}
		if err := end(); err != nil {
			test.Fatalf("ending the write, committed %t = %v", isCommitted, err)
		}
		got, err := os.ReadFile(path)
		_, leftoverErr := os.Stat(filepath.Join(folder, Leftover(fileName)))
		if string(meanwhile) != oldText || string(got) != want || err != nil || !os.IsNotExist(leftoverErr) {
			test.Errorf("committed %t: the file held %q while written and %q after, %v, a leftover %v; want %q, %q and none",
				isCommitted, meanwhile, got, err, leftoverErr, oldText, want)
		}
	}
}
