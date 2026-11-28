package inbox

import (
	"net/netip"
	"slices"
	"sync"
	"time"
)

// How many letters the inbox takes in a window of time: from one client, a hirer's letter and a few more to set it
// right; from everyone, far more than real mail brings at once. A flood from ten addresses or more then reaches the
// owner as up to 150 messages every ten minutes, three parts of the longest letter each; fewer would let as few
// addresses shut real hirers out sooner.
const (
	clientLetters = 5
	allLetters    = 50
	rateWindow    = 10 * time.Minute
)

// How much of an address names one client: an IPv4 address whole, an IPv6 one by its /64, the block one subscriber
// holds
const (
	ipv4ClientBits = 32
	ipv6ClientBits = 64
)

// rates are the moments of the letters taken within the window, everyone's and each client's.
type rates struct {
	mutex    sync.Mutex
	all      []time.Time
	byClient map[netip.Prefix][]time.Time
}

func newRates() *rates {
	return &rates{mutex: sync.Mutex{}, all: nil, byClient: map[netip.Prefix][]time.Time{}}
}

// admit counts a letter from a client now, where neither the client nor everyone has written as many within the
// window, and is whether it did. It forgets each moment past the window first, so a client with none left is
// forgotten whole, and everyone's rate bounds how many it knows. The moment is read under the lock, so the moments
// it keeps come in their order.
func (rates *rates) admit(address netip.Addr) bool {
	rates.mutex.Lock()
	defer rates.mutex.Unlock()
	at := time.Now()
	since := at.Add(-rateWindow)
	rates.all = within(rates.all, since)
	for client, moments := range rates.byClient {
		rates.byClient[client] = within(moments, since)
		if len(rates.byClient[client]) == 0 {
			delete(rates.byClient, client)
		}
	}
	client := clientOf(address)
	if len(rates.all) >= allLetters || len(rates.byClient[client]) >= clientLetters {
		return false
	}
	rates.all = append(rates.all, at)
	rates.byClient[client] = append(rates.byClient[client], at)
	return true
}

// within are the moments, earliest first, that come after one.
func within(moments []time.Time, since time.Time) []time.Time {
	first := slices.IndexFunc(moments, func(moment time.Time) bool { return moment.After(since) })
	if first < 0 {
		return nil
	}
	return moments[first:]
}

// clientOf is the block of addresses one client writes from; every address of no kind is one client.
func clientOf(address netip.Addr) netip.Prefix {
	address = address.Unmap()
	bits := ipv6ClientBits
	if address.Is4() {
		bits = ipv4ClientBits
	}
	block, err := address.Prefix(bits)
	if err != nil {
		return netip.Prefix{}
	}
	return block
}
