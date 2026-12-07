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

// A day's salt in its folder: a file named by the day's UTC date, its owner's alone
const saltFileMode = 0o600

// What the log says of a salt the folder could not keep, or of the other days' it could not remove, and its key
const (
	saltInMemoryLog = "the day's salt cannot be kept in its folder: it lives in memory for the day, so a restart names its readers anew"
	saltsLeftLog    = "the other days' salts cannot be removed from their folder"
	saltFolderKey   = "folder"
)

// errSaltCut is a salt's file that holds less or more than a salt.
var errSaltCut = errors.New("holds no whole salt")

// dailySalt is the key a day's visitors are named under, made at random as the day's first visitor comes. Where a
// folder is named, the day's is kept in a file of it, so a restart names the rest of the day's visitors alike, and
// every other day's is removed; where none is, or the folder fails, it is kept in memory alone.
type dailySalt struct {
	folder string
	logger *slog.Logger
	mutex  sync.Mutex
	day    time.Time
	key    []byte
}

// keyOf is the salt of a moment's day, taken where the day has none yet; the day before's is let go then.
func (salt *dailySalt) keyOf(moment time.Time) []byte {
	day := moment.UTC().Truncate(saltDay)
	salt.mutex.Lock()
	defer salt.mutex.Unlock()
	if !day.Equal(salt.day) {
		salt.day, salt.key = day, salt.taken(day)
	}
	return salt.key
}

// taken is a day's salt: made anew where no folder is named; else the folder's for the day, every other file of the
// folder removed. A fault of the folder is logged, once a day as a day's salt is taken once, and leaves the salt in
// memory: the record never stops the site.
func (salt *dailySalt) taken(day time.Time) []byte {
	if salt.folder == "" {
		return freshSalt()
	}
	name := day.Format(time.DateOnly)
	key, err := keptSalt(filepath.Join(salt.folder, name))
	if err != nil {
		salt.logger.Warn(saltInMemoryLog, saltFolderKey, salt.folder, errorKey, err)
		key = freshSalt()
	}
	if err := removeAllBut(salt.folder, name); err != nil {
		salt.logger.Warn(saltsLeftLog, saltFolderKey, salt.folder, errorKey, err)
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

// keptSalt is the salt a file keeps: made there where there is none, read where a process made it first, this one
// before a restart or another beside it at a deploy.
func keptSalt(path string) ([]byte, error) {
	key := freshSalt()
	err := writtenOnce(path, key)
	switch {
	case errors.Is(err, fs.ErrExist):
		return wholeSaltIn(path)
	case err != nil:
		return nil, err
	}
	return key, nil
}

// wholeSaltIn is the salt a file holds, a fault where it holds anything but a whole salt.
func wholeSaltIn(path string) ([]byte, error) {
	key, err := os.ReadFile(path) //nolint:gosec // the folder the host names, and a name of the date
	if err != nil {
		return nil, fmt.Errorf("read the salt %q: %w", path, err)
	}
	if len(key) != saltBytes {
		return nil, fmt.Errorf("read the salt %q: %w, %d bytes", path, errSaltCut, len(key))
	}
	return key, nil
}

// writtenOnce writes a salt into a file made for it, a fault where the file is there already; a salt it could not
// write whole is removed, so the next start makes it anew.
func writtenOnce(path string, key []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, saltFileMode) //nolint:gosec // as wholeSaltIn
	if err != nil {
		return fmt.Errorf("make the salt %q: %w", path, err)
	}
	_, writeErr := file.Write(key)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return fmt.Errorf("write the salt %q: %w", path, errors.Join(err, os.Remove(path)))
	}
	return nil
}

// removeAllBut removes every file of a folder but the one of a name.
func removeAllBut(folder, kept string) error {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return fmt.Errorf("list the salts in %q: %w", folder, err)
	}
	faults := []error{}
	for _, entry := range entries {
		if entry.Name() != kept {
			faults = append(faults, os.Remove(filepath.Join(folder, entry.Name())))
		}
	}
	return errors.Join(faults...)
}
