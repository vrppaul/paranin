// Package visitors is the one place a reader's address enters the record of what readers do, and it keeps none: of
// the address and the agent a reader reads with it makes a visitor, a name for the day, the place and the network the
// address lies in, the network's kind by the table of networks the package embeds, and the agent, by the table of
// agents it embeds, verified against the addresses its owner publishes; then it lets the address go. The day's name
// is a keyed hash under a salt made for each day, kept in a file of the host's memory where a folder is named, so a
// restart keeps a reader's name for the day, and the day before's removed: no day's name is matched to another's, nor
// to the address, once the salt is gone. The place and the network come from DB-IP's free databases (CC BY 4.0), and
// the published addresses from the lists the host fetches, all files of a folder the configuration names, read again
// as they change: a file missing leaves what it would tell unsaid and stops nothing. A reader who asks not to be
// counted is named by their agent alone.
package visitors

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"log/slog"
	"net/netip"
	"sync"
	"time"

	"github.com/vrppaul/paranin/internal/clients"
	"github.com/vrppaul/paranin/internal/events"
)

// How long the folder's files stand before the package looks whether they changed: the host fetches the lists a day
// and the databases a month, so a change is read within the hour of its fetch
const lookInterval = 10 * time.Minute

// How many bytes of the keyed hash name a visitor, half of SHA-256's: past what a day's readers would ever share
const visitorBytes = 16

// What parts the values the hash is taken of, a byte no address block or agent holds
const hashSeparator = "\x00"

// Arrival is a reader as a host meets them: the address they connect from, the agent they name, their User-Agent or
// their SSH client's version, and whether they asked not to be counted.
type Arrival struct {
	Address  netip.Addr
	Agent    string
	OptedOut bool
}

// Visitors makes a visitor of each arrival: the agents and the networks of the embedded tables, the day's salt, and
// what the IP data's files tell, read again by Run as they change.
type Visitors struct {
	ipData   string
	logger   *slog.Logger
	agents   []agent
	networks networkKinds
	// lists are the files of published addresses the agents name, each once; relayLists, the lists of the addresses
	// relays publish, and relayFiles, their files
	lists      []string
	relayLists []relayList
	relayFiles []string
	salt       dailySalt
	// mutex guards held: a lookup reads it, and Run replaces it
	mutex sync.RWMutex
	held  holdings
}

// Folders are where the visitors read and keep what they know: the IP data the host fetches, and the day's salt, in
// the host's memory and never on a disk, none where it is empty, which keeps the salt in the process's memory alone.
type Folders struct {
	IPData string
	Salt   string
}

//go:embed agents.yaml networks.yaml
var tableFiles embed.FS

// The tables' files among the embedded ones
const (
	agentTableFile   = "agents.yaml"
	networkTableFile = "networks.yaml"
)

// New is the visitors of the IP data's files, read now, missing ones logged and left unsaid, by the embedded tables of
// agents and networks, keeping the day's salt in its folder; a fault where a table does not read.
func New(folders Folders, logger *slog.Logger) (*Visitors, error) {
	agents, err := agentsOf(embeddedTable(agentTableFile))
	if err != nil {
		return nil, err
	}
	networks, err := networksOf(embeddedTable(networkTableFile))
	if err != nil {
		return nil, err
	}
	return visitorsOf(folders, tables{agents: agents, networks: networks}, logger), nil
}

// embeddedTable is an embedded table, as written.
func embeddedTable(file string) []byte {
	// a file embedded is there, so its read never fails
	written, _ := tableFiles.ReadFile(file)
	return written
}

// tables are what the site's tables tell of a reader: their agent, and the kind of the network they come through.
type tables struct {
	agents   []agent
	networks networkTable
}

// visitorsOf are the visitors of the IP data's files, read now, by the tables, keeping the day's salt in its folder.
func visitorsOf(folders Folders, embedded tables, logger *slog.Logger) *Visitors {
	visitors := &Visitors{
		ipData: folders.IPData, logger: logger, agents: embedded.agents, networks: embedded.networks.kinds,
		lists: listsOf(embedded.agents), relayLists: embedded.networks.relayLists,
		relayFiles: relayListFiles(embedded.networks.relayLists),
		salt:       dailySalt{folder: folders.Salt, logger: logger, mutex: sync.Mutex{}, day: time.Time{}, key: nil},
		mutex:      sync.RWMutex{}, held: emptyHoldings(),
	}
	visitors.reload()
	return visitors
}

// Run reads the folder's files again each time they change, until the context ends.
func (visitors *Visitors) Run(ctx context.Context) {
	looking := time.NewTicker(lookInterval)
	defer looking.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-looking.C:
			visitors.reload()
		}
	}
}

// Of is the visitor an arrival is: their agent, verified where its owner's list is held; and, unless they asked not to
// be counted, the day's name for them, by the block of addresses that counts as one client and their agent, and the
// place and the network their address lies in.
func (visitors *Visitors) Of(arrival Arrival) events.Visitor {
	visitors.mutex.RLock()
	defer visitors.mutex.RUnlock()
	agent := visitors.agentOf(arrival)
	if arrival.OptedOut {
		return events.Visitor{
			ID: "", Place: events.Place{Country: "", City: ""}, Agent: agent,
			Network: events.Network{Number: 0, Organization: "", Kind: events.NetworkUnlisted},
		}
	}
	origin := visitors.originOf(arrival.Address)
	return events.Visitor{ID: visitors.nameOf(arrival, time.Now()), Place: origin.Place, Network: origin.Network, Agent: agent}
}

// Origin is where an address lies: the network that holds it and its place.
type Origin struct {
	Network events.Network
	Place   events.Place
}

// OriginOf is where an address lies, and nothing of who comes from it: no name for the day, no agent, no salt taken,
// for a part that counts addresses by their networks.
func (visitors *Visitors) OriginOf(address netip.Addr) Origin {
	visitors.mutex.RLock()
	defer visitors.mutex.RUnlock()
	return visitors.originOf(address)
}

// originOf is where an address lies, by what the folder's files told; the caller holds the lock.
func (visitors *Visitors) originOf(address netip.Addr) Origin {
	return Origin{Network: visitors.networkOf(address), Place: visitors.placeOf(address)}
}

// nameOf is the name an arrival goes by on a moment's day: the keyed hash, under the day's salt, of their client's
// block of addresses and their agent, cut short.
func (visitors *Visitors) nameOf(arrival Arrival, moment time.Time) string {
	hash := hmac.New(sha256.New, visitors.salt.keyOf(moment))
	// a hash's Write never fails
	_, _ = hash.Write([]byte(clients.BlockOf(arrival.Address).String() + hashSeparator + arrival.Agent))
	return hex.EncodeToString(hash.Sum(nil)[:visitorBytes])
}
