package visitors

import (
	"bytes"
	"errors"
	"fmt"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/vrppaul/paranin/internal/events"
)

// listedNetworks is the table of networks as its file writes it: the numbers of autonomous systems under each kind.
type listedNetworks map[events.NetworkKind][]uint32

// networkKinds are the kinds of the networks a table lists, by their autonomous systems' numbers; a number it does not
// list reads as no kind, events.NetworkUnlisted.
type networkKinds map[uint32]events.NetworkKind

// The number DB-IP's database gives a network it does not know, which the table cannot list
const unknownNumber = 0

// The faults of a table of networks
var (
	errNoSuchNetworkKind = errors.New("names a kind of network there is none of")
	errUnknownNumber     = errors.New("lists the number of no network")
	errListedTwice       = errors.New("lists a network twice")
)

// networksOf are the kinds of the networks a table writes, each checked: a kind of events.ListedNetworkKinds, and a
// number of a network listed once; a fault naming the first that is not.
func networksOf(written []byte) (networkKinds, error) {
	var table listedNetworks
	decoder := yaml.NewDecoder(bytes.NewReader(written))
	decoder.KnownFields(true)
	if err := decoder.Decode(&table); err != nil {
		return nil, fmt.Errorf("read the table of networks: %w", err)
	}
	kinds := networkKinds{}
	for kind, numbers := range table {
		if !slices.Contains(events.ListedNetworkKinds(), kind) {
			return nil, fmt.Errorf(faultOfValue, errNoSuchNetworkKind, kind)
		}
		for _, number := range numbers {
			if err := kinds.add(number, kind); err != nil {
				return nil, fmt.Errorf("the table's network %d: %w", number, err)
			}
		}
	}
	return kinds, nil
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
