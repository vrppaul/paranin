package ssh

import (
	"fmt"
	"log/slog"
	"maps"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/vrppaul/paranin/internal/clients"
	"github.com/vrppaul/paranin/internal/events"
	"github.com/vrppaul/paranin/internal/visitors"
)

// How often the log sums the probes up while there are any, and the most user names and networks a sum names, which
// bound the memory a flood of probes holds
const (
	probeSummaryInterval = time.Minute
	mostUsersNamed       = 32
	mostNetworksNamed    = 32
)

// What the log says of a minute's probes, its keys, and how it names a network: its organization and its country
const (
	probeSummaryLog = "the probes of the last minute"
	kindsKey        = "kinds"
	usersKey        = "users"
	networksKey     = "networks"
	droppedKey      = "probes_dropped"
	networkFormat   = "%s (%s)"
	unknownNetwork  = "unknown"
)

// probe is a connection refused, or a session that never showed the TUI, as the host's blocker reads it: when, from
// which address, of what kind, and the user name it gave, cut as the log cuts a client's text, where it gave one.
type probe struct {
	at      time.Time
	address netip.Addr
	kind    connectionRefusal
	user    string
}

// ProbeSink takes each probe for the host's blocker, never making a connection wait, and says how many it dropped
// since it was last asked. ProbeFile is one.
type ProbeSink interface {
	take(found probe)
	droppedSince() int64
}

// probeTally hands each probe to the sink and sums the probes up a minute at a time, never by address: their counts by
// kind, the user names tried and the networks they came from, each count under the name the log gives it. The first
// probe of a quiet spell opens a minute, at whose end the sum is logged and the counts start again; a minute with no
// probe logs nothing.
type probeTally struct {
	logger   *slog.Logger
	visitors Visitors
	sink     ProbeSink
	lock     sync.Mutex
	// counting is whether a minute is open; the counts are its own
	counting bool
	kinds    map[string]int
	users    map[string]int
	networks map[string]int
}

// newProbeTally is a tally of no probe, placing each probe's network by the visitors and handing it to the sink.
func newProbeTally(logger *slog.Logger, visitors Visitors, sink ProbeSink) *probeTally {
	return &probeTally{
		logger: logger, visitors: visitors, sink: sink, lock: sync.Mutex{}, counting: false,
		kinds: map[string]int{}, users: map[string]int{}, networks: map[string]int{},
	}
}

// note hands a probe from a remote address to the sink and counts it in the minute's sum, opening a minute where none
// is open.
func (tally *probeTally) note(remote string, kind connectionRefusal, user string) {
	address := clients.AddressOf(remote)
	cut := cutText(user)
	tally.sink.take(probe{at: time.Now(), address: address, kind: kind, user: cut})
	network := networkName(tally.visitors.Of(visitors.Arrival{Address: address, Agent: "", OptedOut: false}))
	tally.lock.Lock()
	defer tally.lock.Unlock()
	tally.kinds[string(kind)]++
	countNamed(tally.users, cut, mostUsersNamed)
	countNamed(tally.networks, network, mostNetworksNamed)
	if !tally.counting {
		tally.counting = true
		time.AfterFunc(probeSummaryInterval, tally.summarize)
	}
}

// networkName is the name the log gives the network a probe came from: its organization and its country, or unknown
// where neither is known.
func networkName(placed events.Visitor) string {
	if placed.Network.Organization == "" && placed.Place.Country == "" {
		return unknownNetwork
	}
	return fmt.Sprintf(networkFormat, placed.Network.Organization, placed.Place.Country)
}

// countNamed counts a name among a bounded few: a name past the bound goes uncounted, and an empty one, of a probe
// that gave none, too.
func countNamed(counts map[string]int, name string, most int) {
	if _, counted := counts[name]; name == "" || !counted && len(counts) >= most {
		return
	}
	counts[name]++
}

// summarize logs the minute's sum, and how many probes the sink dropped, and starts the counts again.
func (tally *probeTally) summarize() {
	tally.lock.Lock()
	kinds, users, networks := tally.kinds, tally.users, tally.networks
	tally.kinds, tally.users, tally.networks = map[string]int{}, map[string]int{}, map[string]int{}
	tally.counting = false
	tally.lock.Unlock()
	tally.logger.Info(probeSummaryLog, slog.Group(kindsKey, countAttributes(kinds)...),
		slog.Group(usersKey, countAttributes(users)...), slog.Group(networksKey, countAttributes(networks)...),
		slog.Int64(droppedKey, tally.sink.droppedSince()))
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
