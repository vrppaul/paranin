package ssh

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
)

// The file a test's probes are written to, the address they come from, and what a test fills a file with
const (
	probeFileName = "ssh.log"
	probedFrom    = "203.0.113.7"
	filler        = "x"
)

// writtenProbe is a probe's line as the host's blocker reads it.
type writtenProbe struct {
	Time    time.Time `json:"time"`
	Address string    `json:"address"`
	Kind    string    `json:"kind"`
	User    string    `json:"user"`
}

// probesIn are the lines a file of probes holds, each read as the blocker reads it.
func probesIn(test *testing.T, path string) []writtenProbe {
	test.Helper()
	written, err := os.ReadFile(path)
	if err != nil {
		test.Fatalf("read the probes: %v", err)
	}
	read := []writtenProbe{}
	decoder := json.NewDecoder(bytes.NewReader(written))
	for decoder.More() {
		var next writtenProbe
		if err := decoder.Decode(&next); err != nil {
			test.Fatalf("a line of the probes is no JSON: %v", err)
		}
		read = append(read, next)
	}
	return read
}

// A probe the file takes is written as a line of JSON: when, the address, the kind and the user name tried.
func TestAProbeIsWrittenAsALineForTheBlocker(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := filepath.Join(test.TempDir(), probeFileName)
		file := NewProbeFile(path, slog.New(slog.DiscardHandler))
		ctx, stop := context.WithCancel(test.Context())
		returned := make(chan struct{})
		go runProbesUntilStopped(ctx, file, returned)
		file.take(probe{at: time.Now(), address: netip.MustParseAddr(probedFrom), kind: tuiUnshown, user: proberName})
		stop()
		<-returned
		want := writtenProbe{Time: time.Now().UTC(), Address: probedFrom, Kind: string(tuiUnshown), User: proberName}
		if written := probesIn(test, path); len(written) != 1 || written[0] != want {
			test.Errorf("a probe taken wrote %+v; want the one line %+v", written, want)
		}
	})
}

// runProbesUntilStopped runs a file of probes until its context ends, then says it returned.
func runProbesUntilStopped(ctx context.Context, file *ProbeFile, returned chan<- struct{}) {
	defer close(returned)
	file.Run(ctx)
}

// Past its bound the file is moved aside, replacing the one moved before, and a new one begun with the line that would
// have taken it past.
func TestTheProbesFileIsMovedAsidePastItsBound(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		path := filepath.Join(test.TempDir(), probeFileName)
		nearlyFull := bytes.Repeat([]byte(filler), probeFileBound-1)
		if err := os.WriteFile(path, nearlyFull, probeFileMode); err != nil {
			test.Fatalf("fill the probes: %v", err)
		}
		if err := os.WriteFile(path+movedAside, []byte(filler), probeFileMode); err != nil {
			test.Fatalf("write the probes moved aside before: %v", err)
		}
		file := NewProbeFile(path, slog.New(slog.DiscardHandler))
		ctx, stop := context.WithCancel(test.Context())
		returned := make(chan struct{})
		go runProbesUntilStopped(ctx, file, returned)
		file.take(probe{at: time.Now(), address: netip.MustParseAddr(probedFrom), kind: handshakeFailed, user: ""})
		stop()
		<-returned
		aside, err := os.Stat(path + movedAside)
		if err != nil || aside.Size() != int64(len(nearlyFull)) || len(probesIn(test, path)) != 1 {
			test.Errorf("past the bound the file moved aside is %v, %v, and the file holds %d lines; want the full one aside, "+
				"and one line", aside, err, len(probesIn(test, path)))
		}
	})
}

// A probe that finds the queue full is dropped, so no connection waits on the file, and counted; the count starts again
// once read.
func TestAFullQueueOfProbesDropsAndCounts(test *testing.T) {
	file := NewProbeFile(filepath.Join(test.TempDir(), probeFileName), slog.New(slog.DiscardHandler))
	const overflow = 3
	for range probeQueueCapacity + overflow {
		file.take(probe{at: time.Now(), address: netip.MustParseAddr(probedFrom), kind: handshakeFailed, user: ""})
	}
	if first, second := file.droppedSince(), file.droppedSince(); first != overflow || second != 0 {
		test.Errorf("%d probes past a full queue counted %d dropped, then %d; want %d, then none", overflow, first, second, overflow)
	}
}
