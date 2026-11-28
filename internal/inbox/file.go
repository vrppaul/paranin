package inbox

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// The most bytes the letters' file may hold. A letter of the longest takes some 31 kB, each character of its message
// one JSON escapes in six bytes, as it does <, so the file holds two thousand of those and many times more of real
// mail; a flood at the rate for everyone fills it in some seven hours, and never the disk, and a letter past it is
// still delivered.
const fileBound = 64 << 20

// Who may read the letters, the owner alone, and the folder they are kept in
const (
	fileMode   fs.FileMode = 0o600
	folderMode fs.FileMode = 0o700
)

// How long a letter is kept, in years
const keptYears = 1

// What ends each letter's line in the file, and what follows the file's name in the name of the file a prune writes
// anew beside it, its star a random number
const (
	lineEnd            = '\n'
	replacementPattern = ".*"
)

// errFull is the fault of a letter the file has no room left for.
var errFull = errors.New("the letters' file holds as many bytes as it may")

// keptLetter is a letter as the file keeps it, one JSON line each: when it came, and what it says.
type keptLetter struct {
	At      time.Time   `json:"at"`
	Source  string      `json:"source"`
	Mail    string      `json:"mail"`
	Name    string      `json:"name,omitempty"`
	About   string      `json:"about,omitempty"`
	Salary  *keptSalary `json:"salary,omitempty"`
	Message string      `json:"message"`
}

// keptSalary is a salary a letter asks for as the file keeps it: an open bracket has no high end.
type keptSalary struct {
	Low      int    `json:"low"`
	High     int    `json:"high,omitzero"`
	Currency string `json:"currency"`
	Period   string `json:"period"`
}

// keptMoment is when a letter of the file came, which is all a prune reads of it.
type keptMoment struct {
	At time.Time `json:"at"`
}

// sourceNames name each source as the file keeps it.
func sourceNames() map[Source]string {
	return map[Source]string{SourceWeb: "web", SourceTerminal: "terminal"}
}

// keptAs is a letter as the file keeps it, come at a moment.
func keptAs(letter Letter, at time.Time) keptLetter {
	kept := keptLetter{
		At: at, Source: sourceNames()[letter.source], Mail: letter.mail, Name: letter.name, About: letter.about,
		Salary: nil, Message: letter.message,
	}
	if salary := letter.salary; salary != nil {
		kept.Salary = &keptSalary{
			Low: salary.bracket.Low, High: salary.bracket.High, Currency: salary.currency, Period: salary.period,
		}
	}
	return kept
}

// keep appends a letter to the file as one line, come now, making the file and its folder where there are none; an
// error where it is not kept, errFull where the file has no room for it.
func (inbox *Inbox) keep(letter Letter) error {
	line, err := json.Marshal(keptAs(letter, time.Now()))
	if err != nil {
		return fmt.Errorf("write the letter as JSON: %w", err)
	}
	line = append(line, lineEnd)
	inbox.writing.Lock()
	defer inbox.writing.Unlock()
	if err := os.MkdirAll(filepath.Dir(inbox.path), folderMode); err != nil {
		return fmt.Errorf("make the letters' folder: %w", err)
	}
	// read as well as appended to, so its last byte says whether its last line ends
	file, err := os.OpenFile(inbox.path, os.O_RDWR|os.O_APPEND|os.O_CREATE, fileMode)
	if err != nil {
		return fmt.Errorf("open the letters' file: %w", err)
	}
	appendErr := appendWithin(file, line)
	// a close may write the line appended, so a line is kept only once the file closes
	if err := file.Close(); err != nil {
		return errors.Join(appendErr, fmt.Errorf("close the letters' file: %w", err))
	}
	return appendErr
}

// appendWithin appends a line to a file opened to append to, where the file has room for it, on a line of its own
// where a crash cut the last one short.
func appendWithin(file *os.File, line []byte) error {
	status, err := file.Stat()
	if err != nil {
		return fmt.Errorf("read the letters' file's size: %w", err)
	}
	size := status.Size()
	isEnded, err := endsInLine(file, size)
	if err != nil {
		return err
	}
	if !isEnded {
		line = slices.Concat([]byte{lineEnd}, line)
	}
	if size+int64(len(line)) > fileBound {
		return errFull
	}
	if _, err := file.Write(line); err != nil {
		return fmt.Errorf("append to the letters' file: %w", err)
	}
	return nil
}

// endsInLine is whether a file of a size is empty or ends its last line.
func endsInLine(file *os.File, size int64) (bool, error) {
	if size == 0 {
		return true, nil
	}
	last := make([]byte, 1)
	if _, err := file.ReadAt(last, size-1); err != nil {
		return false, fmt.Errorf("read the letters' file's last byte: %w", err)
	}
	return last[0] == lineEnd, nil
}

// Prune drops from the file each letter that came longer than a year ago: the host calls it as it starts and once a
// day. A line that reads as no letter stays, since it may be one a crash cut short, and the owner reads it.
func (inbox *Inbox) Prune() error {
	inbox.writing.Lock()
	defer inbox.writing.Unlock()
	kept, err := os.ReadFile(inbox.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read the letters' file: %w", err)
	}
	staying := linesSince(kept, time.Now().AddDate(-keptYears, 0, 0))
	if len(staying) == len(kept) {
		return nil
	}
	return inbox.replace(staying)
}

// linesSince are the lines of a file's letters that came at a moment or after it, and those that read as none.
func linesSince(kept []byte, since time.Time) []byte {
	staying := []byte{}
	for line := range bytes.Lines(kept) {
		var moment keptMoment
		if err := json.Unmarshal(line, &moment); err != nil || !moment.At.Before(since) {
			staying = append(staying, line...)
		}
	}
	return staying
}

// replace writes the letters' file anew whole, through a file beside it renamed over it, so a crash leaves the one or
// the other.
func (inbox *Inbox) replace(staying []byte) error {
	// os.CreateTemp makes the file the owner's alone, as fileMode is
	replacement, err := os.CreateTemp(filepath.Dir(inbox.path), filepath.Base(inbox.path)+replacementPattern)
	if err != nil {
		return fmt.Errorf("make the letters' file anew: %w", err)
	}
	_, writeErr := replacement.Write(staying)
	if err := errors.Join(writeErr, replacement.Close()); err != nil {
		return errors.Join(fmt.Errorf("write the letters' file anew: %w", err), os.Remove(replacement.Name()))
	}
	if err := os.Rename(replacement.Name(), inbox.path); err != nil {
		return errors.Join(fmt.Errorf("put the letters' file anew in place: %w", err), os.Remove(replacement.Name()))
	}
	return nil
}
