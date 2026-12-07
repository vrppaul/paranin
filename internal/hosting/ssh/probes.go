package ssh

import (
	"context"
	"log/slog"
	"maps"
	"net/netip"
	"os"
	"slices"
	"sync/atomic"
	"time"

	"github.com/vrppaul/paranin/internal/clients"
	"github.com/vrppaul/paranin/internal/visitors"
)

// The most probes waiting for the writer, and the most probe sessions' refused requests, each queue its own, past
// which one is dropped and counted, so no connection waits on it: several minutes of what a flood gets through the
// host's bound of new connections a source. Both drops count as probes dropped, as a probe session's refused requests
// are part of its probe.
const probeQueueCapacity = 256

// How often the log sums the probes up while there are any, and the most user names and networks a sum names, past
// which it counts them as others, so a flood of names holds a bounded memory
const (
	probeSummaryInterval = time.Minute
	mostUsersNamed       = 32
	mostNetworksNamed    = 32
)

// What the log says of a minute's probes, and its keys
const (
	probeSummaryLog  = "the probes of the last minute"
	kindsKey         = "kinds"
	usersKey         = "users"
	otherUsersKey    = "users_others"
	networksKey      = "networks"
	otherNetworksKey = "networks_others"
	requestsKey      = "refused_requests"
	droppedKey       = "probes_dropped"
)

// probe is a connection refused, or a session that never showed the TUI, as the host's blocker reads it: when, from
// which address, of what kind, and the user name it gave, cut as the log cuts a client's text, where it gave one.
type probe struct {
	at      time.Time
	address netip.Addr
	kind    probeKind
	user    string
}

// origins tell where an address lies. The visitors package's are one.
type origins interface {
	OriginOf(address netip.Addr) visitors.Origin
}

// Probes keep the SSH face's probes, never by address in the log: each probe's address as a line of a file the
// host's blocker reads, where a path is named, and a sum of them logged once a minute while there are any, and once
// more as Run stops. A connection hands its probe over and never waits; one goroutine, Run, owns the file and the
// sum, as the recorder owns its batch, so nothing of them takes a lock.
type Probes struct {
	path    string
	logger  *slog.Logger
	origins origins
	queue   chan probe
	// requests are the counts of a probe session's refused requests, which the sum counts too
	requests chan refusalCounts
	dropped  atomic.Int64
	// Run's alone: the file open, its size, when the log last said it failed, and the minute's sum
	file   *os.File
	size   int64
	warned time.Time
	sum    probeSum
}

// NewProbes keep probes in a file at a path, none where it is empty, and sum them up by where their addresses lie.
func NewProbes(path string, origins origins, logger *slog.Logger) *Probes {
	return &Probes{
		path: path, logger: logger, origins: origins, queue: make(chan probe, probeQueueCapacity),
		requests: make(chan refusalCounts, probeQueueCapacity), dropped: atomic.Int64{}, file: nil, size: 0,
		warned: time.Time{}, sum: newProbeSum(),
	}
}

// note hands a probe from a remote address over, or drops it, counted, where the queue is full.
func (probes *Probes) note(remote string, kind probeKind, user string) {
	select {
	case probes.queue <- probe{at: time.Now(), address: clients.AddressOf(remote), kind: kind, user: cutText(user)}:
	default:
		probes.dropped.Add(1)
	}
}

// noteRequests hands a probe session's refused requests over, or drops them, counted, where the queue is full.
func (probes *Probes) noteRequests(refused refusalCounts) {
	select {
	case probes.requests <- refused:
	default:
		probes.dropped.Add(1)
	}
}

// Run writes and sums each probe as it comes until the context ends, logging the sum each minute there were any;
// then it takes those still waiting, logs the sum a last time, and closes the file.
func (probes *Probes) Run(ctx context.Context) {
	summing := time.NewTicker(probeSummaryInterval)
	defer summing.Stop()
	// a fault closing the file at the stop is nobody's to hear
	defer func() { _ = probes.close() }()
	for {
		select {
		case <-ctx.Done():
			probes.takeWaiting()
			probes.summarize()
			return
		case found := <-probes.queue:
			probes.take(found)
		case refused := <-probes.requests:
			probes.sum.requests.addAll(refused)
		case <-summing.C:
			probes.summarize()
		}
	}
}

// takeWaiting takes every probe and refused request still waiting.
func (probes *Probes) takeWaiting() {
	for {
		select {
		case found := <-probes.queue:
			probes.take(found)
		case refused := <-probes.requests:
			probes.sum.requests.addAll(refused)
		default:
			return
		}
	}
}

// take writes a probe to the file, where there is one, and counts it in the sum.
func (probes *Probes) take(found probe) {
	if probes.path != "" {
		probes.write(found)
	}
	probes.sum.add(found, probes.origins.OriginOf(found.address))
}

// summarize logs the sum, where it holds anything, and starts it again.
func (probes *Probes) summarize() {
	dropped := probes.dropped.Swap(0)
	if probes.sum.isEmpty() && dropped == 0 {
		return
	}
	held := probes.sum
	probes.sum = newProbeSum()
	probes.logger.Info(probeSummaryLog,
		slog.Group(kindsKey, countAttributes(held.kinds)...),
		slog.Group(usersKey, countAttributes(held.users.named)...), slog.Int(otherUsersKey, held.users.others),
		slog.Group(networksKey, countAttributes(held.networks.named)...), slog.Int(otherNetworksKey, held.networks.others),
		slog.Group(requestsKey, held.requests.attributes()...), slog.Int64(droppedKey, dropped))
}

// probeSum is a minute's probes: their counts by kind, by the user names tried and by the networks they came from,
// and the requests the probe sessions refused.
type probeSum struct {
	kinds    map[string]int
	users    boundedCounts
	networks boundedCounts
	requests refusalCounts
}

// newProbeSum is a sum of no probe.
func newProbeSum() probeSum {
	return probeSum{
		kinds: map[string]int{}, users: newBoundedCounts(mostUsersNamed), networks: newBoundedCounts(mostNetworksNamed),
		requests: refusalCounts{unreadable: 0, unread: 0, setAlready: 0, tooLong: 0},
	}
}

// add counts a probe, from where its address lies.
func (sum *probeSum) add(found probe, origin visitors.Origin) {
	sum.kinds[string(found.kind)]++
	if found.user != "" {
		sum.users.add(found.user)
	}
	sum.networks.add(networkName(origin))
}

// isEmpty is whether the sum counts nothing.
func (sum *probeSum) isEmpty() bool {
	return len(sum.kinds) == 0 && sum.requests == refusalCounts{unreadable: 0, unread: 0, setAlready: 0, tooLong: 0}
}

// boundedCounts are counts by a bounded few names, and how many came under any other.
type boundedCounts struct {
	named  map[string]int
	others int
	most   int
}

// newBoundedCounts are counts of no name, naming a few at most.
func newBoundedCounts(most int) boundedCounts {
	return boundedCounts{named: map[string]int{}, others: 0, most: most}
}

// add counts a name, under itself where it is named already or there is room for it, and among the others where not.
func (counts *boundedCounts) add(name string) {
	if _, named := counts.named[name]; named || len(counts.named) < counts.most {
		counts.named[name]++
		return
	}
	counts.others++
}

// countAttributes are counts as a log's attributes, each under its name, in the order of the names; a handler quotes
// a name that needs it, a user name a client typed among them.
func countAttributes(counts map[string]int) []any {
	names := slices.Sorted(maps.Keys(counts))
	attributes := make([]any, 0, len(names))
	for _, name := range names {
		attributes = append(attributes, slog.Int(name, counts[name]))
	}
	return attributes
}

// networkName is the name the log gives the network an address lies in: its organization and its country, whichever
// is known, or unknown where neither is.
func networkName(origin visitors.Origin) string {
	organization, country := origin.Network.Organization, origin.Place.Country
	switch {
	case organization != "" && country != "":
		return organization + networkCountryOpening + country + networkCountryClosing
	case organization != "":
		return organization
	case country != "":
		return country
	default:
		return unknownNetwork
	}
}

// How a network's name sets its country after its organization, and the name of one where neither is known
const (
	networkCountryOpening = " ("
	networkCountryClosing = ")"
	unknownNetwork        = "unknown"
)
