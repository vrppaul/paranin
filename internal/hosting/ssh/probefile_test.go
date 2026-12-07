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

	"github.com/vrppaul/paranin/internal/fixtures"
)

// The file a test's probes are written to, the port they come from, and what a test fills a file with
const (
	probeFileName = "ssh.log"
	probedPort    = 50100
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

// probedRemote is the remote address a test's probe comes from.
func probedRemote() string {
	return netip.AddrPortFrom(netip.MustParseAddr(cappedClient), probedPort).String()
}

// writtenOnce runs probes over a file in a bubble, hands them one probe, and stops them.
func writtenOnce(test *testing.T, path string, kind probeKind, user string) {
	test.Helper()
	synctest.Test(test, func(test *testing.T) {
		probes := NewProbes(path, placedOrigins{}, slog.New(slog.DiscardHandler))
		ctx, stop := context.WithCancel(test.Context())
		returned := make(chan struct{})
		go runUntilStopped(ctx, probes, returned)
		probes.note(probedRemote(), kind, user)
		synctest.Wait()
		stop()
		<-returned
	})
}

// A probe is written as a line of JSON: when, the address, the kind and the user name tried.
func TestAProbeIsWrittenAsALineForTheBlocker(test *testing.T) {
	path := filepath.Join(test.TempDir(), probeFileName)
	writtenOnce(test, path, tuiUnshown, proberName)
	written := probesIn(test, path)
	if len(written) != 1 {
		test.Fatalf("a probe noted wrote %d lines; want one", len(written))
	}
	want := writtenProbe{Time: written[0].Time, Address: cappedClient, Kind: string(tuiUnshown), User: proberName}
	if written[0] != want || written[0].Time.IsZero() {
		test.Errorf("a probe noted wrote %+v; want %+v, at its moment", written[0], want)
	}
}

// Past its bound the file is moved aside, replacing the one moved before, and a new one begun with the line that would
// have taken it past.
func TestTheProbesFileIsMovedAsidePastItsBound(test *testing.T) {
	path := filepath.Join(test.TempDir(), probeFileName)
	nearlyFull := bytes.Repeat([]byte(filler), probeFileBound-1)
	if err := os.WriteFile(path, nearlyFull, probeFileMode); err != nil {
		test.Fatalf("fill the probes: %v", err)
	}
	if err := os.WriteFile(path+movedAside, []byte(filler), probeFileMode); err != nil {
		test.Fatalf("write the probes moved aside before: %v", err)
	}
	writtenOnce(test, path, handshakeFailed, "")
	aside, err := os.Stat(path + movedAside)
	if err != nil || aside.Size() != int64(len(nearlyFull)) || len(probesIn(test, path)) != 1 {
		test.Errorf("past the bound the file moved aside is %v, %v, and the file holds %d lines; want the full one aside, "+
			"and one line", aside, err, len(probesIn(test, path)))
	}
}

// A probe that finds the queue full is dropped, so no connection waits on the writer, and the sum counts it.
func TestAFullQueueOfProbesDropsAndCounts(test *testing.T) {
	records := make(chan slog.Record, logLines)
	const overflow = 3
	synctest.Test(test, func(test *testing.T) {
		probes := NewProbes("", placedOrigins{}, slog.New(fixtures.RecordedLog{Records: records}))
		for range probeQueueCapacity + overflow {
			probes.note(probedRemote(), handshakeFailed, "")
		}
		ctx, stop := context.WithCancel(test.Context())
		stop()
		probes.Run(ctx)
	})
	logged := recordsOf(records)
	if len(logged) != 1 {
		test.Fatalf("a full queue logged %d lines; want one sum", len(logged))
	}
	dropped, _ := valueOf(logged[0], droppedKey)
	if kinds, _ := valueOf(logged[0], kindsKey); dropped.Int64() != overflow || countsOf(kinds)[string(handshakeFailed)] != probeQueueCapacity {
		test.Errorf("%d probes past a full queue of %d summed %v and counted %d dropped; want %d summed and %d dropped",
			overflow, probeQueueCapacity, countsOf(kinds), dropped.Int64(), probeQueueCapacity, overflow)
	}
}
