package inbox

import (
	"net/netip"
	"slices"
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

// recentLetter is a letter kept within the window, by the client who wrote it.
type recentLetter struct {
	client  netip.Prefix
	encoded string
	keptAt  time.Time
}

// recentLetters are the letters kept within the window, the one record the rates and the resent letters are read off:
// everyone's rate and each client's are counted from it, and its length is bounded by allLetters. The caller
// serialises its calls.
type recentLetters struct {
	kept []recentLetter
}

// forget drops each letter kept before the window.
func (recent *recentLetters) forget(now time.Time) {
	since := now.Add(-rateWindow)
	recent.kept = slices.DeleteFunc(recent.kept, func(letter recentLetter) bool { return !letter.keptAt.After(since) })
}

// isResent is whether the client had this letter kept within the window.
func (recent *recentLetters) isResent(client netip.Prefix, encoded string) bool {
	return slices.ContainsFunc(recent.kept, func(letter recentLetter) bool {
		return letter.client == client && letter.encoded == encoded
	})
}

// isFull is whether as many letters have been kept within the window as everyone, or the client, may write.
func (recent *recentLetters) isFull(client netip.Prefix) bool {
	fromClient := 0
	for _, letter := range recent.kept {
		if letter.client == client {
			fromClient++
		}
	}
	return len(recent.kept) >= allLetters || fromClient >= clientLetters
}

// add takes in a letter a client had kept at a moment.
func (recent *recentLetters) add(client netip.Prefix, encoded string, keptAt time.Time) {
	recent.kept = append(recent.kept, recentLetter{client: client, encoded: encoded, keptAt: keptAt})
}

// RemoteClient is the address of the client a connection came from, by its remote address, host and port, as a host
// is handed it; the unspecified address where it reads as none.
func RemoteClient(remote string) netip.Addr {
	connected, err := netip.ParseAddrPort(remote)
	if err != nil {
		return netip.IPv6Unspecified()
	}
	return connected.Addr().Unmap()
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
