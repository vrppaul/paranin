package visitors

import (
	"context"
	"encoding/hex"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"

	"github.com/vrppaul/paranin/internal/events"
)

// The block of addresses the tests' databases place in a city and a network, an address in it, and where they place it
const (
	placedBlock   = "203.0.113.0/24"
	placedAddress = "203.0.113.9"
	placedCountry = "CZ"
	placedCity    = "Prague"
	placedNumber  = 64500
	placedHolder  = "Example Networks"
)

// What a browser, Googlebot and an SSH client name themselves by, as each writes it
const (
	browserAgent   = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"
	googlebotAgent = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"
	sshAgent       = "SSH-2.0-OpenSSH_9.6p1 Ubuntu-3ubuntu13"
)

// Googlebot's published addresses, as the list writes one of its blocks, an address among them, and one outside
const (
	googlebotList     = `{"creationTime": "2026-12-06T00:00:00", "prefixes": [{"ipv4Prefix": "66.249.64.0/19"}]}`
	googlebotAddress  = "66.249.66.1"
	pretenderAddress  = "192.0.2.44"
	googlebotListFile = "googlebot.json"
)

// The tests' tables of agents and of networks, and the block of the known address a database must place before it is
// taken
const (
	fixtureAgentTable   = "testdata/agents.yaml"
	fixtureNetworkTable = "testdata/networks.yaml"
	knownBlock          = "1.1.1.0/24"
)

// The blocks of addresses the tests' databases place in a hosting provider's network and in a relay's, an address in
// each, and the numbers the tests' table of networks lists them by
const (
	hostingBlock   = "198.51.100.0/25"
	hostingAddress = "198.51.100.9"
	hostingNumber  = 64501
	relayBlock     = "198.51.100.128/25"
	relayAddress   = "198.51.100.200"
	relayNumber    = 64502
)

// The file of the addresses a relay publishes that the tests' table names, as Apple writes its list: a block a line,
// one inside another; an address of the hosting provider's network inside the outer block, outside the inner; and a
// list with a line that is no block
const (
	relayListFile    = "relays.csv"
	relayListWritten = "198.51.100.64/27,GB,GB-EN,London,\n198.51.100.66/31,GB,GB-SC,Aberdeen,\n2001:db8:5::/48,DE,DE-BE,Berlin,\n"
	publishedAddress = "198.51.100.90"
	relayListGarbled = "198.51.100.64/27,GB,GB-EN,London,\nLondon,GB\n"
)

// writeRelayList writes the tests' relay's list in a folder as given.
func writeRelayList(test *testing.T, folder, written string) {
	test.Helper()
	if err := os.WriteFile(filepath.Join(folder, relayListFile), []byte(written), 0o600); err != nil {
		test.Fatalf("write the relay's list: %v", err)
	}
}

// fixtureVisitors are the visitors of the folders by the tests' tables, logging to a logger.
func fixtureVisitors(test *testing.T, folders Folders, logger *slog.Logger) *Visitors {
	test.Helper()
	agents, err := agentsOf(fixtureFile(test, fixtureAgentTable))
	if err != nil {
		test.Fatalf("the tests' table of agents is refused: %v", err)
	}
	networks, err := networksOf(fixtureFile(test, fixtureNetworkTable))
	if err != nil {
		test.Fatalf("the tests' table of networks is refused: %v", err)
	}
	return visitorsOf(folders, tables{agents: agents, networks: networks}, logger)
}

// fixtureFile is a file of the tests' own, as written.
func fixtureFile(test *testing.T, path string) []byte {
	test.Helper()
	written, err := os.ReadFile(path) //nolint:gosec // a file of the tests' own testdata
	if err != nil {
		test.Fatalf("read the tests' file %s: %v", path, err)
	}
	return written
}

// quietVisitors are the visitors of a folder of IP data by the tests' table, the salt in memory, logging nowhere.
func quietVisitors(test *testing.T, folder string) *Visitors {
	return fixtureVisitors(test, Folders{IPData: folder, Salt: ""}, slog.New(slog.DiscardHandler))
}

// arrivalOf is a reader who counts, from an address, naming an agent.
func arrivalOf(address, agent string) Arrival {
	return Arrival{Address: netip.MustParseAddr(address), Agent: agent, OptedOut: false}
}

// writeDatabase writes a database in MaxMind's format holding blocks of addresses, each with its record.
func writeDatabase(test *testing.T, path string, records map[string]mmdbtype.Map) {
	test.Helper()
	tree, err := mmdbwriter.New(mmdbwriter.Options{IncludeReservedNetworks: true, RecordSize: 24})
	if err != nil {
		test.Fatalf("make a database: %v", err)
	}
	for written, record := range records {
		_, block, _ := net.ParseCIDR(written)
		if err := tree.Insert(block, record); err != nil {
			test.Fatalf("insert the block %s into the database: %v", written, err)
		}
	}
	file, err := os.Create(path) //nolint:gosec // a file of the test's own folder
	if err != nil {
		test.Fatalf("make the database's file: %v", err)
	}
	defer file.Close()
	if _, err := tree.WriteTo(file); err != nil {
		test.Fatalf("write the database: %v", err)
	}
}

// cityOf is a record of the cities' database, of a city in a country.
func cityOf(city, country string) mmdbtype.Map {
	return mmdbtype.Map{
		"city":    mmdbtype.Map{"names": mmdbtype.Map{"en": mmdbtype.String(city)}},
		"country": mmdbtype.Map{"iso_code": mmdbtype.String(country)},
	}
}

// networkOf is a record of the networks' database, of an autonomous system and its holder.
func networkOf(number uint32, holder string) mmdbtype.Map {
	return mmdbtype.Map{
		"autonomous_system_number":       mmdbtype.Uint32(number),
		"autonomous_system_organization": mmdbtype.String(holder),
	}
}

// writeDatabases writes DB-IP's two databases into a folder, each placing the tests' block and the known address.
func writeDatabases(test *testing.T, folder string) {
	test.Helper()
	city := cityOf(placedCity, placedCountry)
	writeDatabase(test, filepath.Join(folder, citiesFile), map[string]mmdbtype.Map{placedBlock: city, knownBlock: city})
	network := networkOf(placedNumber, placedHolder)
	writeDatabase(test, filepath.Join(folder, networksFile), map[string]mmdbtype.Map{placedBlock: network, knownBlock: network})
}

// A reader is one visitor through a day, from any address of their block with the same agent, another with another
// agent, and another the next day; their name holds no address.
func TestAVisitorIsNamedAlikeForADayAlone(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		visitors := quietVisitors(test, test.TempDir())
		first := visitors.Of(arrivalOf("2001:db8:1:2::10", browserAgent)).ID
		sameBlock := visitors.Of(arrivalOf("2001:db8:1:2::99", browserAgent)).ID
		otherAgent := visitors.Of(arrivalOf("2001:db8:1:2::10", sshAgent)).ID
		otherBlock := visitors.Of(arrivalOf("2001:db8:1:3::10", browserAgent)).ID
		decoded, err := hex.DecodeString(first)
		if first != sameBlock || first == otherAgent || first == otherBlock || err != nil || len(decoded) != visitorBytes {
			test.Errorf("the names are %q, %q from the same block, %q with another agent, %q from another block; "+
				"want the first two alike, the others apart, %d bytes in hex", first, sameBlock, otherAgent, otherBlock, visitorBytes)
		}
		time.Sleep(saltDay)
		if nextDay := visitors.Of(arrivalOf("2001:db8:1:2::10", browserAgent)).ID; nextDay == first {
			test.Errorf("the next day names the reader %q, as the day before did", nextDay)
		}
	})
}

// A reader who asks not to be counted is named by their agent alone: no name for the day, no place, no network.
func TestAReaderWhoRefusesCountingIsNamedByTheirAgentAlone(test *testing.T) {
	folder := test.TempDir()
	writeDatabases(test, folder)
	visitors := quietVisitors(test, folder)
	got := visitors.Of(Arrival{Address: netip.MustParseAddr(placedAddress), Agent: browserAgent, OptedOut: true})
	want := events.Visitor{
		ID: "", Place: events.Place{Country: "", City: ""}, Network: events.Network{Number: 0, Organization: ""},
		Agent: events.Agent{Kind: events.AgentBrowser, Name: "", Verification: events.Unchecked},
	}
	if got != want {
		test.Errorf("a reader who opted out is %+v; want %+v", got, want)
	}
}

// A reader's address is placed by the folder's databases, as a reader and as an address alone; where they are missing,
// the place is unsaid and nothing stops.
func TestAnAddressIsPlacedByTheDatabasesWhereTheyAre(test *testing.T) {
	placed := test.TempDir()
	writeDatabases(test, placed)
	cases := []struct {
		name    string
		folder  string
		place   events.Place
		network events.Network
	}{
		{
			name: "the databases there", folder: placed, place: events.Place{Country: placedCountry, City: placedCity},
			network: events.Network{Number: placedNumber, Organization: placedHolder, Kind: events.NetworkUnlisted},
		},
		{
			name: "no database", folder: test.TempDir(), place: events.Place{Country: "", City: ""},
			network: events.Network{Number: 0, Organization: "", Kind: events.NetworkUnlisted},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			visitors := quietVisitors(test, testCase.folder)
			got, origin := visitors.Of(arrivalOf(placedAddress, browserAgent)), visitors.OriginOf(netip.MustParseAddr(placedAddress))
			if got.Place != testCase.place || got.Network != testCase.network || origin.Place != testCase.place || origin.Network != testCase.network {
				test.Errorf("the address is placed in %+v, %+v, and its origin in %+v; want %+v, %+v for both", got.Place, got.Network,
					origin, testCase.place, testCase.network)
			}
		})
	}
}

// A reader's network is a relay's where a relay publishes their address, whoever's network holds it; else of the kind
// the table of networks lists its number under, a hosting provider's or a relay's, and of none where the table does
// not list it.
func TestATableOfNetworksTellsANetworksKind(test *testing.T) {
	folder := listedNetworksFolder(test)
	writeRelayList(test, folder, relayListWritten)
	visitors := quietVisitors(test, folder)
	cases := []struct {
		name    string
		address string
		want    events.NetworkKind
	}{
		{name: "a hosting provider's", address: hostingAddress, want: events.NetworkHosting},
		{name: "a relay's by its number", address: relayAddress, want: events.NetworkRelay},
		{name: "a relay's by the address it publishes, in a hosting provider's", address: publishedAddress, want: events.NetworkRelay},
		{name: "a relay's by an IPv6 address it publishes", address: "2001:db8:5::7", want: events.NetworkRelay},
		{name: "a relay's by an address it publishes, in its IPv6 form", address: "::ffff:" + publishedAddress, want: events.NetworkRelay},
		{name: "one the table does not list", address: placedAddress, want: events.NetworkUnlisted},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := visitors.Of(arrivalOf(testCase.address, browserAgent)).Network.Kind; got != testCase.want {
				test.Errorf("a reader from %s comes through a network of the kind %q; want %q", testCase.address, got, testCase.want)
			}
		})
	}
}

// listedNetworksFolder is a folder of IP data whose database of networks holds a block of each network the tests'
// table lists, and of one it does not.
func listedNetworksFolder(test *testing.T) string {
	folder := test.TempDir()
	writeDatabases(test, folder)
	placed := networkOf(placedNumber, placedHolder)
	writeDatabase(test, filepath.Join(folder, networksFile), map[string]mmdbtype.Map{
		knownBlock: placed, placedBlock: placed,
		hostingBlock: networkOf(hostingNumber, "Example Hosting"), relayBlock: networkOf(relayNumber, "Example Relay"),
	})
	return folder
}

// Until a relay's list is read, every address of the networks that carry it is a relay's, so a list the host has not
// fetched judges no person a bot; once it is read, the list alone says which are.
func TestACarriersAddressIsARelaysUntilItsListIsRead(test *testing.T) {
	folder := listedNetworksFolder(test)
	visitors := quietVisitors(test, folder)
	if got := visitors.Of(arrivalOf(hostingAddress, browserAgent)).Network.Kind; got != events.NetworkRelay {
		test.Errorf("with the relay's list unread, a reader of its carrier comes through a network of the kind %q; want %q", got, events.NetworkRelay)
	}
	writeRelayList(test, folder, relayListWritten)
	visitors.reload()
	if got := visitors.Of(arrivalOf(hostingAddress, browserAgent)).Network.Kind; got != events.NetworkHosting {
		test.Errorf("with the relay's list read, a reader of its carrier it does not list comes through a network of the kind %q; want %q", got, events.NetworkHosting)
	}
}

// A relay's list with a line that is no block, or with no block at all, is refused, and the list read before is kept.
func TestARelaysListWrittenWrongLeavesTheOneReadBefore(test *testing.T) {
	cases := []struct {
		name    string
		written string
	}{
		{name: "a line that is no block", written: relayListGarbled},
		{name: "an empty file", written: ""},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := listedNetworksFolder(test)
			writeRelayList(test, folder, relayListWritten)
			visitors := quietVisitors(test, folder)
			writeRelayList(test, folder, testCase.written)
			visitors.reload()
			if got := visitors.Of(arrivalOf(publishedAddress, browserAgent)).Network.Kind; got != events.NetworkRelay {
				test.Errorf("after the relay's list was spoiled, a reader from an address it lists comes through a network of the kind %q; want %q, as read before", got, events.NetworkRelay)
			}
			if got := visitors.Of(arrivalOf(hostingAddress, browserAgent)).Network.Kind; got != events.NetworkHosting {
				test.Errorf("after the relay's list was spoiled, a reader of its carrier it does not list comes through a network of the kind %q; want %q, as read before", got, events.NetworkHosting)
			}
		})
	}
}

// A table of networks that names a kind there is none of, the number of no network, a network twice, a number that is
// none, or a relay's list by a path, of another type, named twice or carried by no network, is refused.
func TestATableOfNetworksWrittenWrongIsRefused(test *testing.T) {
	cases := []struct {
		name    string
		written string
	}{
		{name: "a kind there is none of", written: "office:\n  - 64501\n"},
		{name: "the number of no network", written: "hosting:\n  - 0\n"},
		{name: "a network twice under one kind", written: "hosting:\n  - 64501\n  - 64501\n"},
		{name: "a network under two kinds", written: "hosting:\n  - 64501\nrelay:\n  - 64501\n"},
		{name: "a number that is none", written: "hosting:\n  - AS64501\n"},
		{name: "a relay's list by a path", written: "relay_lists:\n  - file: ../relays.csv\n"},
		{name: "a relay's list of another type", written: "relay_lists:\n  - file: relays.json\n"},
		{name: "a relay's list named twice", written: "relay_lists:\n  - file: relays.csv\n  - file: relays.csv\n"},
		{name: "a relay's list carried by no network", written: "relay_lists:\n  - file: relays.csv\n    carriers:\n      - 0\n"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if _, err := networksOf([]byte(testCase.written)); err == nil {
				test.Errorf("the table %q is taken; want it refused", testCase.written)
			}
		})
	}
}

// A database that comes while the site runs is read within a look.
func TestADatabaseThatComesIsReadWithinALook(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		folder := test.TempDir()
		visitors := quietVisitors(test, folder)
		go visitors.Run(test.Context())
		writeDatabases(test, folder)
		time.Sleep(lookInterval)
		synctest.Wait()
		if got := visitors.Of(arrivalOf(placedAddress, browserAgent)).Place.City; got != placedCity {
			test.Errorf("a look after the databases came the city is %q; want %q", got, placedCity)
		}
	})
}

// An agent is known by its token in the table, a whole word in any case, and verified where its owner's list is held;
// a terminal's HTTP client by the one list of them; an agent the table does not list is a browser where it opens as
// one, and else unknown, and named by nothing it said.
func TestAnAgentIsKnownByTheTableAndVerifiedByItsList(test *testing.T) {
	listed := test.TempDir()
	if err := os.WriteFile(filepath.Join(listed, googlebotListFile), []byte(googlebotList), 0o600); err != nil {
		test.Fatalf("write Googlebot's list: %v", err)
	}
	cases := []struct {
		name    string
		folder  string
		arrival Arrival
		want    events.Agent
	}{
		{name: "Googlebot from its own addresses", folder: listed, arrival: arrivalOf(googlebotAddress, googlebotAgent), want: events.Agent{Kind: events.AgentSearchCrawler, Name: "Googlebot", Verification: events.Verified}},
		{name: "Googlebot from another's", folder: listed, arrival: arrivalOf(pretenderAddress, googlebotAgent), want: events.Agent{Kind: events.AgentSearchCrawler, Name: "Googlebot", Verification: events.NotVerified}},
		{name: "Googlebot with no list held", folder: test.TempDir(), arrival: arrivalOf(googlebotAddress, googlebotAgent), want: events.Agent{Kind: events.AgentSearchCrawler, Name: "Googlebot", Verification: events.Unchecked}},
		{name: "an agent whose owner publishes no list", folder: listed, arrival: arrivalOf(pretenderAddress, "Mozilla/5.0 (compatible; ClaudeBot/1.0)"), want: events.Agent{Kind: events.AgentTrainingCrawler, Name: "ClaudeBot", Verification: events.Unchecked}},
		{name: "curl", folder: listed, arrival: arrivalOf(pretenderAddress, "curl/8.5.0"), want: events.Agent{Kind: events.AgentTerminal, Name: "curl", Verification: events.Unchecked}},
		{name: "an SSH client", folder: listed, arrival: arrivalOf(pretenderAddress, sshAgent), want: events.Agent{Kind: events.AgentTerminal, Name: "OpenSSH", Verification: events.Unchecked}},
		{name: "a token inside a longer word", folder: listed, arrival: arrivalOf(pretenderAddress, "OpenSSHelper/2.0"), want: events.Agent{Kind: events.AgentUnknown, Name: "", Verification: events.Unchecked}},
		{name: "a browser", folder: listed, arrival: arrivalOf(pretenderAddress, browserAgent), want: events.Agent{Kind: events.AgentBrowser, Name: "", Verification: events.Unchecked}},
		{name: "a crawler no table lists", folder: listed, arrival: arrivalOf(pretenderAddress, "Mozilla/5.0 (compatible; NewCrawlerBot/1.0)"), want: events.Agent{Kind: events.AgentUnknown, Name: "", Verification: events.Unchecked}},
		{name: "a product of its own", folder: listed, arrival: arrivalOf(pretenderAddress, "MyTool-81.2.69.142/1.0"), want: events.Agent{Kind: events.AgentUnknown, Name: "", Verification: events.Unchecked}},
		{name: "no agent", folder: listed, arrival: arrivalOf(pretenderAddress, ""), want: events.Agent{Kind: events.AgentUnknown, Name: "", Verification: events.Unchecked}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := quietVisitors(test, testCase.folder).Of(testCase.arrival).Agent; got != testCase.want {
				test.Errorf("%q from %s is %+v; want %+v", testCase.arrival.Agent, testCase.arrival.Address, got, testCase.want)
			}
		})
	}
}

// The platform's own agents name themselves in the shipped table, monitors, so what they fetch counts as no reader's:
// its outside probe, and its reader of Search Console, which fetches the sitemap daily.
func TestThePlatformsOwnAgentsAreMonitors(test *testing.T) {
	agents, err := agentsOf(embeddedTable(agentTableFile))
	if err != nil {
		test.Fatalf("read the table of agents: %v", err)
	}
	networks, err := networksOf(fixtureFile(test, fixtureNetworkTable))
	if err != nil {
		test.Fatalf("the tests' table of networks is refused: %v", err)
	}
	folders := Folders{IPData: test.TempDir(), Salt: ""}
	visitors := visitorsOf(folders, tables{agents: agents, networks: networks}, slog.New(slog.DiscardHandler))
	cases := []struct {
		agent string
		name  string
	}{
		{agent: "platform-outside-probe/1", name: "Platform probe"},
		{agent: "platform-search-console/1", name: "Platform Search Console"},
	}
	for _, testCase := range cases {
		test.Run(testCase.agent, func(test *testing.T) {
			want := events.Agent{Kind: events.AgentMonitor, Name: testCase.name, Verification: events.Unchecked}
			if got := visitors.Of(arrivalOf(pretenderAddress, testCase.agent)).Agent; got != want {
				test.Errorf("%q is %+v; want %+v", testCase.agent, got, want)
			}
		})
	}
}

// A table of agents that names no token, a kind there is none of, a list by a path, or a key it has not, is refused.
func TestATableOfAgentsWrittenWrongIsRefused(test *testing.T) {
	cases := []struct {
		name    string
		written string
	}{
		{name: "no token", written: "agents:\n  - {name: Nobody, kind: browser}\n"},
		{name: "a kind there is none of", written: "agents:\n  - {token: Robot, name: Robot, kind: robot}\n"},
		{name: "a list by a path", written: "agents:\n  - {token: Robot, name: Robot, kind: monitor, addresses: ../robot.json}\n"},
		{name: "a key the table has not", written: "agents:\n  - {token: Robot, name: Robot, kind: monitor, verified: true}\n"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if _, err := agentsOf([]byte(testCase.written)); err == nil {
				test.Errorf("the table %q is taken; want it refused", testCase.written)
			}
		})
	}
}

// garbled writes bytes no database reads over a file, in place, as a host's write broken off would leave it.
func garbled(test *testing.T, path string) {
	if err := os.WriteFile(path, []byte("no database"), 0o600); err != nil {
		test.Fatalf("garble %s: %v", path, err)
	}
}

// ofAnotherKind writes over a file a database that reads but places the known address nowhere.
func ofAnotherKind(test *testing.T, path string) {
	writeDatabase(test, path, map[string]mmdbtype.Map{placedBlock: cityOf(placedCity, placedCountry)})
}

// removed takes a file away.
func removed(test *testing.T, path string) {
	if err := os.Remove(path); err != nil {
		test.Fatalf("remove %s: %v", path, err)
	}
}

// A database is read whole into memory, so its file written over in place reaches no lookup; one that does not read,
// one that does not place the known address, or one gone, is refused, and the database read before is kept.
func TestADatabaseWrittenWrongLeavesTheOneReadBefore(test *testing.T) {
	cases := []struct {
		name  string
		spoil func(test *testing.T, path string)
	}{
		{name: "bytes no database reads", spoil: garbled},
		{name: "a database of another kind", spoil: ofAnotherKind},
		{name: "the file gone", spoil: removed},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := test.TempDir()
			writeDatabases(test, folder)
			visitors := quietVisitors(test, folder)
			testCase.spoil(test, filepath.Join(folder, citiesFile))
			visitors.reload()
			if got := visitors.Of(arrivalOf(placedAddress, browserAgent)).Place.City; got != placedCity {
				test.Errorf("after the cities' file was spoiled the city is %q; want %q, as read before", got, placedCity)
			}
		})
	}
}

// countingHandler counts the records a logger is handed.
type countingHandler struct {
	count *atomic.Int64
}

func (counting countingHandler) Enabled(context.Context, slog.Level) bool { return true }

func (counting countingHandler) Handle(context.Context, slog.Record) error {
	counting.count.Add(1)
	return nil
}

func (counting countingHandler) WithAttrs([]slog.Attr) slog.Handler { return counting }

func (counting countingHandler) WithGroup(string) slog.Handler { return counting }

// A lookup a database cannot decode leaves the place unsaid, and its fault is logged once, however many follow.
func TestALookupsFaultIsLoggedOnce(test *testing.T) {
	folder := test.TempDir()
	writeDatabases(test, folder)
	// a country written as a string where a record of it is read
	broken := mmdbtype.Map{"country": mmdbtype.String(placedCountry)}
	writeDatabase(test, filepath.Join(folder, citiesFile), map[string]mmdbtype.Map{knownBlock: cityOf(placedCity, placedCountry), placedBlock: broken})
	logged := &atomic.Int64{}
	visitors := fixtureVisitors(test, Folders{IPData: folder, Salt: ""}, slog.New(countingHandler{count: logged}))
	logged.Store(0)
	first := visitors.Of(arrivalOf(placedAddress, browserAgent))
	visitors.Of(arrivalOf(placedAddress, browserAgent))
	if first.Place.Country != "" || logged.Load() != 1 {
		test.Errorf("two lookups the database cannot decode placed the address in %+v and logged %d lines; want no place, one line", first.Place, logged.Load())
	}
}
