package visitors

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"time"

	"github.com/oschwald/maxminddb-golang/v2"

	"github.com/vrppaul/paranin/internal/events"
)

// The databases of DB-IP Lite in the folder, as the host names them when it fetches them: the city an address lies in
// and the network that holds it, each in MaxMind's format
const (
	citiesFile   = "dbip-city-lite.mmdb"
	networksFile = "dbip-asn-lite.mmdb"
)

// An address every database of the world places, Cloudflare's resolver, which a database read must place in a country
// or a network before it is taken: one cut short or of another kind places it nowhere
const knownAddress = "1.1.1.1"

// How a fault of the known address's lookup is said, and one of a list's read
const (
	knownLookupFault = "look the known address up: %w"
	listReadFault    = "read the list: %w"
)

// What the log says of a file of the folder, and its keys
const (
	fileMissingLog     = "a file of the IP data is missing: what was read of it before, if anything, is kept"
	fileRefusedLog     = "a file of the IP data is refused: what was read of it before, if anything, is kept"
	fileReadLog        = "a file of the IP data is read"
	lookupFaultLog     = "a lookup in a database of the IP data failed; its next faults go unsaid"
	carriersStandInLog = "a relay's list is not read: every address of its carriers counts as a relay's until it is"
	fileKey            = "file"
	errorKey           = "error"
	carriersKey        = "carriers"
)

// The size of a file not looked at yet, which no file the folder shows has
const sizeUnread = -1

// The faults of a database that reads but does not answer as one of its kind
var (
	errNoCountry = errors.New("places the known address in no country")
	errNoNetwork = errors.New("places the known address in no network")
)

// holdings are what the folder's files tell, as last read: the city of an address, the network that holds it, the
// addresses each owner publishes for its agent, and those each relay publishes, by the list's file.
type holdings struct {
	cities    heldFile[database]
	networks  heldFile[database]
	published map[string]heldFile[[]netip.Prefix]
	relays    map[string]heldFile[addressRanges]
}

// heldFile is a file of the folder as last read: what the folder showed of it, and what it told, kept from the read
// before where the file went missing or was refused, nothing where it never read.
type heldFile[Told any] struct {
	stamp fileStamp
	told  Told
}

// fileStamp is a file as the folder showed it, by its size and when it changed; the zero stamp, a file missing.
type fileStamp struct {
	size    int64
	changed time.Time
}

// database is a database of the folder, read whole into memory, so no write of the host's to its file reaches a
// lookup; and whether a lookup's fault in it has been logged, once a database.
type database struct {
	reader    *maxminddb.Reader
	faultSaid *atomic.Bool
}

// emptyHoldings are holdings of no file, each yet to be looked at.
func emptyHoldings() holdings {
	unread := fileStamp{size: sizeUnread, changed: time.Time{}}
	return holdings{
		cities:    heldFile[database]{stamp: unread, told: database{reader: nil, faultSaid: nil}},
		networks:  heldFile[database]{stamp: unread, told: database{reader: nil, faultSaid: nil}},
		published: map[string]heldFile[[]netip.Prefix]{},
		relays:    map[string]heldFile[addressRanges]{},
	}
}

// folderReader reads the files of the folder, logging what comes of each.
type folderReader struct {
	folder string
	logger *slog.Logger
}

// reload reads again each file of the folder that changed since it was read, and replaces the holdings with what they
// tell. Run alone calls it, after New, so it reads the holdings it replaces with no lock.
func (visitors *Visitors) reload() {
	held, reader := visitors.held, folderReader{folder: visitors.ipData, logger: visitors.logger}
	next := holdings{
		cities:    refreshed(reader, held.cities, citiesFile, func(path string) (database, error) { return readDatabase(path, placesKnown) }),
		networks:  refreshed(reader, held.networks, networksFile, func(path string) (database, error) { return readDatabase(path, holdsKnown) }),
		published: refreshedLists(reader, held.published, visitors.lists, readPublished),
		relays:    refreshedLists(reader, held.relays, visitors.relayFiles, readRelayList),
	}
	visitors.sayCarriersStandIn(held.relays, next.relays)
	visitors.mutex.Lock()
	visitors.held = next
	visitors.mutex.Unlock()
}

// sayCarriersStandIn logs each relay's list that the first look finds unread, whose carriers' addresses then count as
// a relay's: once, as a list never read is looked at again each time, and one read is kept.
func (visitors *Visitors) sayCarriersStandIn(before, after map[string]heldFile[addressRanges]) {
	for _, list := range visitors.relayLists {
		_, looked := before[list.File]
		if !looked && after[list.File].told == nil {
			visitors.logger.Warn(carriersStandInLog, fileKey, list.File, carriersKey, list.Carriers)
		}
	}
}

// refreshedLists are files of the folder, each as it stands, by its name, read by a function where it changed since
// it was held.
func refreshedLists[Told any](reader folderReader, held map[string]heldFile[Told], lists []string, read func(path string) (Told, error)) map[string]heldFile[Told] {
	next := make(map[string]heldFile[Told], len(lists))
	for _, list := range lists {
		previous, isHeld := held[list]
		if !isHeld {
			previous.stamp.size = sizeUnread
		}
		next[list] = refreshed(reader, previous, list, read)
	}
	return next
}

// refreshed is a file of the folder as it stands: as held where it has not changed, else read again by a function;
// where it is missing or refused, what it told before, and the log says so.
func refreshed[Told any](reader folderReader, previous heldFile[Told], name string, read func(path string) (Told, error)) heldFile[Told] {
	path := filepath.Join(reader.folder, name)
	var missing fileStamp
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// a file missing is said once, as it goes, not at every look
		if previous.stamp != missing {
			reader.logger.Warn(fileMissingLog, fileKey, path)
		}
		return heldFile[Told]{stamp: missing, told: previous.told}
	case err != nil:
		reader.logger.Warn(fileRefusedLog, fileKey, path, errorKey, err)
		return heldFile[Told]{stamp: missing, told: previous.told}
	}
	stamp := fileStamp{size: info.Size(), changed: info.ModTime()}
	if stamp == previous.stamp {
		return previous
	}
	told, err := read(path)
	if err != nil {
		reader.logger.Warn(fileRefusedLog, fileKey, path, errorKey, err)
		return heldFile[Told]{stamp: stamp, told: previous.told}
	}
	reader.logger.Info(fileReadLog, fileKey, path)
	return heldFile[Told]{stamp: stamp, told: told}
}

// readDatabase reads a database of DB-IP's in MaxMind's format whole into memory, and takes it where it answers a
// check as one of its kind; a fault where it does not read or does not answer.
func readDatabase(path string, answers func(reader *maxminddb.Reader) error) (database, error) {
	var none database
	written, err := os.ReadFile(path) //nolint:gosec // a file of the folder the configuration names, by its own name
	if err != nil {
		return none, fmt.Errorf("read the database: %w", err)
	}
	reader, err := maxminddb.OpenBytes(written)
	if err != nil {
		return none, fmt.Errorf("open the database: %w", err)
	}
	if err := answers(reader); err != nil {
		return none, fmt.Errorf("check the database: %w", err)
	}
	return database{reader: reader, faultSaid: &atomic.Bool{}}, nil
}

// placesKnown is a fault where a database of cities does not place the known address in a country.
func placesKnown(reader *maxminddb.Reader) error {
	var found cityRecord
	if err := reader.Lookup(netip.MustParseAddr(knownAddress)).Decode(&found); err != nil {
		return fmt.Errorf(knownLookupFault, err)
	}
	if found.Country.Code == "" {
		return errNoCountry
	}
	return nil
}

// holdsKnown is a fault where a database of networks does not place the known address in a network.
func holdsKnown(reader *maxminddb.Reader) error {
	var found networkRecord
	if err := reader.Lookup(netip.MustParseAddr(knownAddress)).Decode(&found); err != nil {
		return fmt.Errorf(knownLookupFault, err)
	}
	if found.Number == 0 {
		return errNoNetwork
	}
	return nil
}

// publishedList is a list of the addresses an owner publishes for its agent, as Google's lists write one.
type publishedList struct {
	Prefixes []publishedPrefix `json:"prefixes"`
}

// publishedPrefix is a block of the list, of IPv4 or of IPv6.
type publishedPrefix struct {
	IPv4 string `json:"ipv4Prefix"`
	IPv6 string `json:"ipv6Prefix"`
}

// readPublished reads a list of published addresses; a fault where it does not read, or holds a block that does not.
func readPublished(path string) ([]netip.Prefix, error) {
	written, err := os.ReadFile(path) //nolint:gosec // a file of the folder the configuration names, by the table's name
	if err != nil {
		return nil, fmt.Errorf(listReadFault, err)
	}
	var list publishedList
	if err := json.Unmarshal(written, &list); err != nil {
		return nil, fmt.Errorf("read the list's JSON: %w", err)
	}
	prefixes := make([]netip.Prefix, 0, len(list.Prefixes))
	for _, listed := range list.Prefixes {
		prefix, err := netip.ParsePrefix(listed.IPv4 + listed.IPv6)
		if err != nil {
			return nil, fmt.Errorf("read a block of the list: %w", err)
		}
		prefixes = append(prefixes, prefix)
	}
	return prefixes, nil
}

// cityRecord is what the cities' database holds of an address: its city's names and its country's code.
type cityRecord struct {
	City    namedRecord   `maxminddb:"city"`
	Country countryRecord `maxminddb:"country"`
}

// namedRecord is a place of the database by its names, of which the English one is read.
type namedRecord struct {
	Names englishName `maxminddb:"names"`
}

// englishName is a place's name in English.
type englishName struct {
	English string `maxminddb:"en"`
}

// countryRecord is a country of the database, by its ISO 3166 code.
type countryRecord struct {
	Code string `maxminddb:"iso_code"`
}

// networkRecord is what the networks' database holds of an address: the autonomous system that holds it.
type networkRecord struct {
	Number       uint32 `maxminddb:"autonomous_system_number"`
	Organization string `maxminddb:"autonomous_system_organization"`
}

// placeOf is the place an address lies in, nothing where the database is not held or knows none.
func (visitors *Visitors) placeOf(address netip.Addr) events.Place {
	var found cityRecord
	visitors.lookUp(visitors.held.cities.told, citiesFile, address, &found)
	return events.Place{Country: found.Country.Code, City: found.City.Names.English}
}

// networkOf is the network that holds an address, nothing where the database is not held or knows none: a relay's
// where a relay publishes the address, whoever holds it, and else of the kind the table of networks lists it under.
func (visitors *Visitors) networkOf(address netip.Addr) events.Network {
	var found networkRecord
	visitors.lookUp(visitors.held.networks.told, networksFile, address, &found)
	kind := visitors.networks[found.Number]
	if visitors.relayed(address, found.Number) {
		kind = events.NetworkRelay
	}
	return events.Network{Number: found.Number, Organization: found.Organization, Kind: kind}
}

// relayed is whether an address, of a network, is a relay's by a relay's list: one read lists it, or one never read
// names its network a carrier.
func (visitors *Visitors) relayed(address netip.Addr, number uint32) bool {
	for _, list := range visitors.relayLists {
		held := visitors.held.relays[list.File].told
		if held.contain(address) || (held == nil && slices.Contains(list.Carriers, number)) {
			return true
		}
	}
	return false
}

// lookUp decodes what a database holds of an address into a record, which stays empty where it holds nothing or
// the database is not held; the first fault of a database is logged, by its file.
func (visitors *Visitors) lookUp(held database, file string, address netip.Addr, record any) {
	if held.reader == nil {
		return
	}
	if err := held.reader.Lookup(address).Decode(record); err != nil && held.faultSaid.CompareAndSwap(false, true) {
		visitors.logger.Warn(lookupFaultLog, fileKey, file, errorKey, err)
	}
}

// verified is whether an address is among those an owner publishes in a list: unchecked where the agent names no list
// or the list is not held.
func (held holdings) verified(list string, address netip.Addr) events.Verification {
	published := held.published[list].told
	if published == nil {
		return events.Unchecked
	}
	for _, block := range published {
		if block.Contains(address) {
			return events.Verified
		}
	}
	return events.NotVerified
}
