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

// allocationLetters is how many letters the clients of one allocation write together in the window: three clients'
// worth, room for the few hirers an office or a provider's block holds at once, while one holder of a /48's 65,536
// client blocks, or of a /24's addresses, takes under a third of everyone's rate and leaves the rest to other hirers.
const allocationLetters = 3 * clientLetters

// recentLetter is a letter kept within the window, by the client who wrote it and the allocation that holds the client.
type recentLetter struct {
	client     netip.Prefix
	allocation netip.Prefix
	encoded    string
	keptAt     time.Time
}

// recentLetters are the letters kept within the window, the one record the rates and the resent letters are read off:
// everyone's rate, each allocation's and each client's are counted from it, and its length is bounded by allLetters.
// The caller serialises its calls.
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

// isFull is whether as many letters have been kept within the window as everyone, the client's allocation, or the
// client may write.
func (recent *recentLetters) isFull(client, allocation netip.Prefix) bool {
	fromClient, fromAllocation := 0, 0
	for _, letter := range recent.kept {
		if letter.client == client {
			fromClient++
		}
		if letter.allocation == allocation {
			fromAllocation++
		}
	}
	return len(recent.kept) >= allLetters || fromAllocation >= allocationLetters || fromClient >= clientLetters
}

// add takes in a letter kept within the window.
func (recent *recentLetters) add(kept recentLetter) {
	recent.kept = append(recent.kept, kept)
}
