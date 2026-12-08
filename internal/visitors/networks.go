package visitors

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/vrppaul/paranin/internal/events"
)

// listedNetworks is the table of networks as its file writes it: the numbers of the autonomous systems of hosting
// providers and of relays, and the lists of the addresses relays publish.
type listedNetworks struct {
	Hosting    []uint32    `yaml:"hosting"`
	Relay      []uint32    `yaml:"relay"`
	RelayLists []relayList `yaml:"relay_lists"`
}

// relayList is a list of the addresses a relay publishes: its file, which the host fetches into the IP data's folder,
// and the networks its addresses lie in, whose every address counts as a relay's until the file is read, so a missing
// file judges no person a bot.
type relayList struct {
	File     string   `yaml:"file"`
	Carriers []uint32 `yaml:"carriers"`
}

// networkTable is what the table of networks tells: the kinds of the networks it lists, by their numbers, and the
// lists of the addresses relays publish.
type networkTable struct {
	kinds      networkKinds
	relayLists []relayList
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
	relayListLineEnd   = "\n"
)

// The faults of a table of networks and of a file of a relay's addresses
var (
	errUnknownNumber  = errors.New("lists the number of no network")
	errListedTwice    = errors.New("lists a network twice")
	errNoRelayList    = errors.New("names a relay's addresses by no plain name of a CSV file")
	errRelayListTwice = errors.New("names a relay's list twice")
	errNoRelayAddress = errors.New("holds a line that is no block of addresses")
	errEmptyRelayList = errors.New("holds no block of addresses")
)

// networksOf is what a table writes, each entry checked: a number of a network listed once, and for each relay's
// addresses a plain name of a CSV file, named once, and carriers that are networks; a fault naming the first that is
// not.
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
	named := map[string]bool{}
	for _, list := range table.RelayLists {
		if err := list.checked(named); err != nil {
			return none, fmt.Errorf(faultOfValue, err, list.File)
		}
		named[list.File] = true
	}
	return networkTable{kinds: kinds, relayLists: table.RelayLists}, nil
}

// checked is a fault where a relay's list is named by no plain name of a CSV file, by a name already named, or names a
// carrier that is no network.
func (list relayList) checked(named map[string]bool) error {
	switch {
	case !isPlainFileName(list.File, relayListExtension):
		return errNoRelayList
	case named[list.File]:
		return errRelayListTwice
	case slices.Contains(list.Carriers, unknownNumber):
		return errUnknownNumber
	}
	return nil
}

// relayListFiles are the files of relays' lists.
func relayListFiles(lists []relayList) []string {
	files := make([]string, 0, len(lists))
	for _, list := range lists {
		files = append(files, list.File)
	}
	return files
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

// The bits of a byte, and the bits an IPv4 address follows in its IPv6 form, by which a block's last address is worked
// out
const (
	bitsPerByte      = 8
	ipv4MappedPrefix = 96
)

// readRelayList reads a file of the addresses a relay publishes, a block a line; a fault where it does not read, or a
// line holds no block.
func readRelayList(path string) (addressRanges, error) {
	written, err := os.ReadFile(path) //nolint:gosec // a file of the folder the configuration names, by the table's name
	if err != nil {
		return nil, fmt.Errorf(listReadFault, err)
	}
	// a run a line at most, so the runs are held in one slice, allocated once
	ranges := make(addressRanges, 0, bytes.Count(written, []byte(relayListLineEnd))+1)
	lines := bufio.NewScanner(bytes.NewReader(written))
	for lineNumber := 1; lines.Scan(); lineNumber++ {
		blockText, _, _ := bytes.Cut(lines.Bytes(), []byte(relayListSeparator))
		blockText = bytes.TrimSpace(blockText)
		if len(blockText) == 0 {
			continue
		}
		block, err := netip.ParsePrefix(string(blockText))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w: %w", lineNumber, errNoRelayAddress, err)
		}
		ranges = append(ranges, addressRange{first: block.Masked().Addr(), last: lastOf(block)})
	}
	if err := lines.Err(); err != nil {
		return nil, fmt.Errorf("read the list's lines: %w", err)
	}
	// a fetch that failed can leave a file of no block, which read would end the carriers' stand-in
	if len(ranges) == 0 {
		return nil, errEmptyRelayList
	}
	return merged(ranges), nil
}

// merged are runs of addresses ordered by their first address and merged in place, so none overlaps another: a run
// inside another, or overlapping it, joins it.
func merged(ranges addressRanges) addressRanges {
	slices.SortFunc(ranges, func(left, right addressRange) int { return left.first.Compare(right.first) })
	kept := ranges[:0]
	for _, next := range ranges {
		end := len(kept) - 1
		if end >= 0 && next.first.Compare(kept[end].last) <= 0 {
			kept[end].last = later(kept[end].last, next.last)
			continue
		}
		kept = append(kept, next)
	}
	return slices.Clip(kept)
}

// lastOf is the last address of a block: its first, with every bit after the block's prefix set, worked out on the
// IPv6 form of either family.
func lastOf(block netip.Prefix) netip.Addr {
	first := block.Masked().Addr()
	prefix := block.Bits()
	if first.Is4() {
		prefix += ipv4MappedPrefix
	}
	address := first.As16()
	for bit := prefix; bit < len(address)*bitsPerByte; bit++ {
		address[bit/bitsPerByte] |= 1 << (bitsPerByte - 1 - bit%bitsPerByte)
	}
	last := netip.AddrFrom16(address)
	if first.Is4() {
		return last.Unmap()
	}
	return last
}

// later is the later of two addresses.
func later(one, other netip.Addr) netip.Addr {
	if one.Less(other) {
		return other
	}
	return one
}

// contain is whether an address, an IPv4 one in its IPv6 form too, lies in a run: one that begins at it, or the last
// that begins before it.
func (ranges addressRanges) contain(address netip.Addr) bool {
	address = address.Unmap()
	place, beginsAt := slices.BinarySearchFunc(ranges, address, func(run addressRange, sought netip.Addr) int { return run.first.Compare(sought) })
	return beginsAt || (place > 0 && address.Compare(ranges[place-1].last) <= 0)
}
