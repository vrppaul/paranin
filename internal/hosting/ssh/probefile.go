package ssh

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/netip"
	"os"
	"sync/atomic"
	"time"
)

// The most probes waiting for the file, past which a probe is dropped and counted, so no connection waits on the disk:
// several minutes of the probes a flood gets through the host's bound of new connections a source
const probeQueueCapacity = 256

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

// What the log says of a probe the file could not keep, and its keys
const (
	probeFaultLog = "a probe could not be written for the host's blocker"
	pathKey       = "path"
	errorKey      = "error"
)

// ProbeFile writes each probe as a line of JSON to a file the host's blocker reads, from a writer of its own (Run), so
// a connection never waits on it: a probe past the queue is dropped and counted. Past its bound the file is moved
// aside, replacing the one moved before, and a new one begun. With no path it writes nothing.
type ProbeFile struct {
	path    string
	logger  *slog.Logger
	queue   chan probe
	dropped atomic.Int64
	// the writer's alone: the file open, its size, and when the log last said it failed
	file   *os.File
	size   int64
	warned time.Time
}

// probeLine is a probe as a line of the file writes it.
type probeLine struct {
	Time    time.Time  `json:"time"`
	Address netip.Addr `json:"address"`
	Kind    string     `json:"kind"`
	User    string     `json:"user,omitempty"`
}

// NewProbeFile is a file of probes at a path, written once Run runs; none where the path is empty.
func NewProbeFile(path string, logger *slog.Logger) *ProbeFile {
	return &ProbeFile{
		path: path, logger: logger, queue: make(chan probe, probeQueueCapacity), dropped: atomic.Int64{}, file: nil, size: 0,
		warned: time.Time{},
	}
}

func (file *ProbeFile) take(found probe) {
	if file.path == "" {
		return
	}
	select {
	case file.queue <- found:
	default:
		file.dropped.Add(1)
	}
}

func (file *ProbeFile) droppedSince() int64 {
	return file.dropped.Swap(0)
}

// Run writes each probe as it comes until the context ends, then those still waiting, and closes the file.
func (file *ProbeFile) Run(ctx context.Context) {
	if file.path == "" {
		return
	}
	// a fault closing the file at the stop is nobody's to hear
	defer func() { _ = file.close() }()
	for {
		select {
		case <-ctx.Done():
			file.writeWaiting()
			return
		case found := <-file.queue:
			file.write(found)
		}
	}
}

// writeWaiting writes every probe still waiting.
func (file *ProbeFile) writeWaiting() {
	for {
		select {
		case found := <-file.queue:
			file.write(found)
		default:
			return
		}
	}
}

// write writes a probe's line, the file moved aside first where the line would take it past its bound; a fault is
// logged at most once a probeFaultInterval and stops nothing.
func (file *ProbeFile) write(found probe) {
	line, err := json.Marshal(probeLine{Time: found.at.UTC(), Address: found.address, Kind: string(found.kind), User: found.user})
	if err == nil {
		err = file.append(append(line, lineEnd))
	}
	if err != nil && time.Since(file.warned) >= probeFaultInterval {
		file.warned = time.Now()
		file.logger.Warn(probeFaultLog, pathKey, file.path, errorKey, err)
	}
}

// append adds a line to the file, opening it where it is not open, as it may be after a restart, and moving it aside
// where the line would take it past its bound.
func (file *ProbeFile) append(line []byte) error {
	if file.file == nil {
		if err := file.open(); err != nil {
			return err
		}
	}
	if file.size > 0 && file.size+int64(len(line)) > probeFileBound {
		if err := file.moveAside(); err != nil {
			return err
		}
		if err := file.open(); err != nil {
			return err
		}
	}
	written, err := file.file.Write(line)
	file.size += int64(written)
	if err != nil {
		return fmt.Errorf("write a probe to %q: %w", file.path, err)
	}
	return nil
}

// open opens the file to add to, as long as it is already.
func (file *ProbeFile) open() error {
	opened, err := os.OpenFile(file.path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, probeFileMode)
	if err != nil {
		return fmt.Errorf("open the probes %q: %w", file.path, err)
	}
	held, err := opened.Stat()
	if err != nil {
		return fmt.Errorf("measure the probes %q: %w", file.path, errors.Join(err, opened.Close()))
	}
	file.file, file.size = opened, held.Size()
	return nil
}

// moveAside closes the file and moves it aside, replacing the one moved before; the next line begins a new one.
func (file *ProbeFile) moveAside() error {
	closeErr := file.close()
	if err := os.Rename(file.path, file.path+movedAside); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("move the probes %q aside: %w", file.path, errors.Join(err, closeErr))
	}
	return closeErr
}

// close closes the file, if it is open.
func (file *ProbeFile) close() error {
	if file.file == nil {
		return nil
	}
	err := file.file.Close()
	file.file = nil
	if err != nil {
		return fmt.Errorf("close the probes %q: %w", file.path, err)
	}
	return nil
}
