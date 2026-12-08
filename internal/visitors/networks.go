package visitors

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/vrppaul/paranin/internal/events"
)

// listedNetworks is the table of networks as its file writes it: the numbers of the autonomous systems of hosting
// providers and of relays, and the files of the addresses relays publish, which the host fetches into the IP data's
// folder.
type listedNetworks struct {
	Hosting    []uint32 `yaml:"hosting"`
	Relay      []uint32 `yaml:"relay"`
	RelayLists []string `yaml:"relay_lists"`
}

// networkTable is what the table of networks tells: the kinds of the networks it lists, by their numbers, and the
// files of the addresses relays publish.
type networkTable struct {
	kinds      networkKinds
	relayLists []string
}

// networkKinds are the kinds of the networks a table lists, by their autonomous systems' numbers; a number it does not
// list reads as no kind, events.NetworkUnlisted.
type networkKinds map[uint32]events.NetworkKind

// kindListing is the numbers a table lists under one kind.
type kindListing struct {
	kind    events.NetworkKind
	numbers []uint32
}

// The number DB-IP's database gives a network it does not know, which the table cannot list
const unknownNumber = 0

// The extension of a file of the addresses a relay publishes, which lists a block of addresses a line, first, before
// a comma, as Apple writes iCloud Private Relay's
const (
	relayListExtension = ".csv"
	relayListSeparator = ","
)

// The faults of a table of networks and of a file of a relay's addresses
var (
	errUnknownNumber  = errors.New("lists the number of no network")
	errListedTwice    = errors.New("lists a network twice")
	errNoRelayList    = errors.New("names a relay's addresses by no plain name of a CSV file")
	errNoRelayAddress = errors.New("holds a line that is no block of addresses")
)

// networksOf is what a table writes, each entry checked: a number of a network listed once, and a plain name of a CSV
// file for each relay's addresses; a fault naming the first that is not.
func networksOf(written []byte) (networkTable, error) {
	var table listedNetworks
	var none networkTable
	decoder := yaml.NewDecoder(bytes.NewReader(written))
	decoder.KnownFields(true)
	if err := decoder.Decode(&table); err != nil {
		return none, fmt.Errorf("read the table of networks: %w", err)
	}
	kinds := networkKinds{}
	listings := []kindListing{{kind: events.NetworkHosting, numbers: table.Hosting}, {kind: events.NetworkRelay, numbers: table.Relay}}
	for _, listing := range listings {
		for _, number := range listing.numbers {
			if err := kinds.add(number, listing.kind); err != nil {
				return none, fmt.Errorf("the table's network %d: %w", number, err)
			}
		}
	}
	for _, list := range table.RelayLists {
		if !isPlainFileName(list, relayListExtension) {
			return none, fmt.Errorf(faultOfValue, errNoRelayList, list)
		}
	}
	return networkTable{kinds: kinds, relayLists: table.RelayLists}, nil
}

// add lists a network's number under a kind; a fault where the number names no network or is listed already.
func (kinds networkKinds) add(number uint32, kind events.NetworkKind) error {
	if number == unknownNumber {
		return errUnknownNumber
	}
	if _, isListed := kinds[number]; isListed {
		return errListedTwice
	}
	kinds[number] = kind
	return nil
}

// addressRanges are blocks of addresses as runs that do not overlap, ordered by their first address, so an address is
// found among the hundreds of thousands of blocks a relay publishes by a binary search.
type addressRanges []addressRange

// addressRange is a run of addresses, from its first to its last, both of one family.
type addressRange struct {
	first netip.Addr
	last  netip.Addr
}

// The bits of a byte, by which a block's last address is worked out
const bitsPerByte = 8

// readRelayList reads a file of the addresses a relay publishes, a block a line; a fault where it does not read, or a
// line holds no block.
func readRelayList(path string) (addressRanges, error) {
	written, err := os.ReadFile(path) //nolint:gosec // a file of the folder the configuration names, by the table's name
	if err != nil {
		return nil, fmt.Errorf(listReadFault, err)
	}
	blocks := []netip.Prefix{}
	lines := bufio.NewScanner(bytes.NewReader(written))
	for lineNumber := 1; lines.Scan(); lineNumber++ {
		blockText, _, _ := strings.Cut(lines.Text(), relayListSeparator)
		if strings.TrimSpace(blockText) == "" {
			continue
		}
		block, err := netip.ParsePrefix(blockText)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w: %w", lineNumber, errNoRelayAddress, err)
		}
		blocks = append(blocks, block)
	}
	if err := lines.Err(); err != nil {
		return nil, fmt.Errorf("read the list's lines: %w", err)
	}
	return rangesOf(blocks), nil
}

// rangesOf are blocks of addresses merged into runs that do not overlap, ordered by their first address: a block
// inside another, or overlapping it, joins its run.
func rangesOf(blocks []netip.Prefix) addressRanges {
	ranges := make(addressRanges, 0, len(blocks))
	for _, block := range blocks {
		ranges = append(ranges, addressRange{first: block.Masked().Addr(), last: lastOf(block)})
	}
	sort.Slice(ranges, func(left, right int) bool { return ranges[left].first.Less(ranges[right].first) })
	merged := addressRanges{}
	for _, next := range ranges {
		end := len(merged) - 1
		if end >= 0 && next.first.Compare(merged[end].last) <= 0 {
			merged[end].last = later(merged[end].last, next.last)
			continue
		}
		merged = append(merged, next)
	}
	return merged
}

// lastOf is the last address of a block.
func lastOf(block netip.Prefix) netip.Addr {
	address := block.Masked().Addr().AsSlice()
	for bit := block.Bits(); bit < len(address)*bitsPerByte; bit++ {
		address[bit/bitsPerByte] |= 1 << (bitsPerByte - 1 - bit%bitsPerByte)
	}
	last, _ := netip.AddrFromSlice(address)
	return last
}

// later is the later of two addresses.
func later(one, other netip.Addr) netip.Addr {
	if one.Less(other) {
		return other
	}
	return one
}

// contain is whether an address lies in a run: the last that begins at it or before it.
func (ranges addressRanges) contain(address netip.Addr) bool {
	address = address.Unmap()
	after := sort.Search(len(ranges), func(place int) bool { return address.Less(ranges[place].first) })
	return after > 0 && address.Compare(ranges[after-1].last) <= 0
}
