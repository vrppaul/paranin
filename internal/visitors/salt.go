package visitors

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// How long a salt names visitors: a day, from midnight UTC, so a reader is one visitor for the day and another the
// next; and how many random bytes a salt is, as many as SHA-256 hashes at once
const (
	saltDay   = 24 * time.Hour
	saltBytes = 32
)

// A day's salt in its folder: a file named by the day's UTC date, its owner's alone; and what parts the date from the
// rest of the name of a salt being written
const (
	saltFileMode       = 0o600
	temporarySeparator = "."
)

// What the log says of a folder that failed the day's salt, and its key
const (
	saltFolderFaultLog = "the salts' folder failed: a day's salt it could not keep lives in memory for the day, so a restart names its readers anew"
	saltFolderKey      = "folder"
)

// errSaltCut is a salt's file that holds less or more than a salt.
var errSaltCut = errors.New("holds no whole salt")

// dailySalt is the key a day's visitors are named under, made at random as the day's first visitor comes. Where a
// folder is named, the day's is kept in a file of it, so a restart names the rest of the day's visitors alike, and the
// days before's are removed; where none is, or the folder fails, it is kept in memory alone.
type dailySalt struct {
	folder string
	logger *slog.Logger
	mutex  sync.Mutex
	day    time.Time
	key    []byte
}

// keyOf is the salt of a moment's day, taken where the day has none yet, the day before's let go then. The day only
// moves forward: a moment of a day before the salt's, read from the clock just before another request took the new
// day, takes the salt there is, and nothing of the folder is touched for it.
func (salt *dailySalt) keyOf(moment time.Time) []byte {
	day := moment.UTC().Truncate(saltDay)
	salt.mutex.Lock()
	defer salt.mutex.Unlock()
	if day.After(salt.day) {
		salt.day, salt.key = day, salt.taken(day)
	}
	return salt.key
}

// taken is a day's salt: made anew where no folder is named; else the folder's for the day, the days before's files
// removed. A fault of the folder is logged in one line, once a day as a day's salt is taken once, and leaves the salt
// in memory: the record never stops the site.
func (salt *dailySalt) taken(day time.Time) []byte {
	if salt.folder == "" {
		return freshSalt()
	}
	name := day.Format(time.DateOnly)
	key, keepErr := keptSalt(salt.folder, name)
	if keepErr != nil {
		key = freshSalt()
	}
	if err := errors.Join(keepErr, removeDaysBefore(salt.folder, name)); err != nil {
		salt.logger.Warn(saltFolderFaultLog, saltFolderKey, salt.folder, errorKey, err)
	}
	return key
}

// freshSalt is a salt made at random.
func freshSalt() []byte {
	key := make([]byte, saltBytes)
	// rand.Read never fails, as its docs say: it crashes the program where the system has no randomness
	_, _ = rand.Read(key)
	return key
}

// keptSalt is the salt a folder keeps under a day's name: a new one written whole to a file of its own, then linked to
// the name, so the name only ever holds a whole salt; where a process linked one first, this one before a restart or
// another beside it at a deploy, that one is read. A link, not a rename: a rename replaces what the name holds, and
// two sites at a deploy must agree on the first salt written.
func keptSalt(folder, name string) ([]byte, error) {
	key := freshSalt()
	temporary := filepath.Join(folder, name+temporarySeparator+rand.Text())
	if err := writtenNew(temporary, key); err != nil {
		return nil, err
	}
	path := filepath.Join(folder, name)
	linkErr := os.Link(temporary, path)
	removeErr := os.Remove(temporary)
	switch {
	case errors.Is(linkErr, fs.ErrExist):
		key, linkErr = saltIn(path)
	case linkErr != nil:
		key, linkErr = nil, fmt.Errorf("keep the salt %q: %w", path, linkErr)
	}
	if removeErr != nil {
		removeErr = fmt.Errorf("remove the salt written %q: %w", temporary, removeErr)
	}
	return key, errors.Join(linkErr, removeErr)
}

// saltIn is the salt a file holds, a fault where it holds anything but a whole salt: the link never writes such a file,
// but the folder is the host's, and a short key, an empty one at worst, would make every name computable from a
// reader's block and agent.
func saltIn(path string) ([]byte, error) {
	//nolint:gosec // the path is the folder the host names and a date, no reader's text
	key, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the salt %q: %w", path, err)
	}
	if len(key) != saltBytes {
		return nil, fmt.Errorf("read the salt %q: %w, %d bytes", path, errSaltCut, len(key))
	}
	return key, nil
}

// writtenNew writes a salt into a file it makes, its owner's alone; a file it could not write whole is removed.
func writtenNew(path string, key []byte) error {
	//nolint:gosec // the path is the folder the host names, a date and a random name, no reader's text
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, saltFileMode)
	if err != nil {
		return fmt.Errorf("make the salt %q: %w", path, err)
	}
	_, writeErr := file.Write(key)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return fmt.Errorf("write the salt %q: %w", path, errors.Join(err, os.Remove(path)))
	}
	return nil
}

// removeDaysBefore removes the files of a folder of the days before a day, as dates of the form YYYY-MM-DD sort by
// date: a day's salt, the salts being written for it, a crash's leftover of it, and a later day's another site took
// first all sort after it and stay. A salt a late site made for the day before stays so until the next day's first
// reader.
func removeDaysBefore(folder, day string) error {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return fmt.Errorf("list the salts in %q: %w", folder, err)
	}
	faults := []error{}
	for _, entry := range entries {
		if name := entry.Name(); name < day {
			faults = append(faults, os.Remove(filepath.Join(folder, name)))
		}
	}
	return errors.Join(faults...)
}
