package ssh

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"time"
)

// The most bytes the file grows to before it is moved aside, one file of them kept beside it: a few days of probes,
// in the host's memory
const (
	probeFileBound = 8 << 20
	movedAside     = ".1"
)

// What ends each probe's line
const lineEnd = '\n'

// The file's mode, its owner's to write and its group's, the host's agent's, to read; and how often the log says at
// most that the file failed
const (
	probeFileMode      = 0o640
	probeFaultInterval = time.Minute
)

// What the log says of a probe the file could not keep, and its key; the fault names the file
const (
	probeFaultLog = "a probe could not be written for the host's blocker"
	errorKey      = "error"
)

// probeLine is a probe as a line of the file writes it.
type probeLine struct {
	Time    time.Time  `json:"time"`
	Address netip.Addr `json:"address"`
	Kind    string     `json:"kind"`
	User    string     `json:"user,omitempty"`
}

// write writes a probe's line, the file moved aside first where the line would take it past its bound; a fault is
// logged at most once a probeFaultInterval and stops nothing.
func (probes *Probes) write(found probe) {
	line, err := json.Marshal(probeLine{Time: found.at.UTC(), Address: found.address, Kind: string(found.kind), User: found.user})
	if err == nil {
		err = probes.append(append(line, lineEnd))
	}
	if err != nil && time.Since(probes.warned) >= probeFaultInterval {
		probes.warned = time.Now()
		probes.logger.Warn(probeFaultLog, errorKey, err)
	}
}

// append adds a line to the file, opening it where it is not open, as it may be after a restart, and moving it aside
// where the line would take it past its bound.
func (probes *Probes) append(line []byte) error {
	if probes.file == nil {
		if err := probes.open(); err != nil {
			return err
		}
	}
	if probes.size > 0 && probes.size+int64(len(line)) > probeFileBound {
		if err := probes.moveAside(); err != nil {
			return err
		}
		if err := probes.open(); err != nil {
			return err
		}
	}
	written, err := probes.file.Write(line)
	probes.size += int64(written)
	if err != nil {
		return fmt.Errorf("write a probe: %w", err)
	}
	return nil
}

// open opens the file to add to, as long as it is already.
func (probes *Probes) open() error {
	opened, err := os.OpenFile(probes.path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, probeFileMode)
	if err != nil {
		return fmt.Errorf("open the probes: %w", err)
	}
	held, err := opened.Stat()
	if err != nil {
		return fmt.Errorf("measure the probes: %w", errors.Join(err, opened.Close()))
	}
	probes.file, probes.size = opened, held.Size()
	return nil
}

// moveAside closes the file and moves it aside, replacing the one moved before; the next line begins a new one.
func (probes *Probes) moveAside() error {
	closeErr := probes.close()
	if err := os.Rename(probes.path, probes.path+movedAside); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("move the probes aside: %w", errors.Join(err, closeErr))
	}
	return closeErr
}

// close closes the file, if it is open.
func (probes *Probes) close() error {
	if probes.file == nil {
		return nil
	}
	err := probes.file.Close()
	probes.file = nil
	if err != nil {
		return fmt.Errorf("close the probes: %w", err)
	}
	return nil
}
