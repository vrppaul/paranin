package inbox

import (
	"crypto/sha256"
	"net/netip"
	"slices"
	"strings"
	"time"
	"unicode"
)

// How many letters the inbox takes in a window of time from one client: a hirer's letter and a few more to set it
// right. A flood shuts out only the clients that send it; the ceiling below holds everyone far above real mail.
const (
	clientLetters = 5
	rateWindow    = 10 * time.Minute
)

// The ceiling on letters from everyone together, a fuse against a site broken into, which names any client it likes to
// the keep (docs/ARCHITECTURE.md, ADR-0006), so no rate by client or allocation holds what it sends, as the owner
// decided. Three hundred an hour is ten times the busiest day of real mail one could imagine, thirty hirers' letters,
// in an hour, so no hirer meets it; and it bounds what the owner's Telegram is sent, a message every twelve seconds at
// most.
const (
	everyoneLetters = 300
	ceilingWindow   = time.Hour
)

// allocationLetters is how many letters the clients of one allocation write together in the window: three clients'
// worth, room for the few hirers an office or a provider's block holds at once, while one holder of a /48's 65,536
// client blocks, or of a /24's addresses, writes no more than three clients do.
const allocationLetters = 3 * clientLetters

// How many letters of one wording, their letters and digits alone, the inbox takes in a window from all clients
// together, as the owner decided: a hirer may send the same lines again from a second device, but three in an hour is
// past what one hirer sends, and a flood from many allocations pastes one text.
//
// The cap stops a pasted flood alone: a letter that looks like another, as a Cyrillic а for a Latin a, makes another
// wording, which only a table of characters that look alike would undo, not taken.
const (
	identicalLetters = 3
	identicalWindow  = time.Hour
)

// recentWindow is how long a letter kept stays in the record the rates are read off: the longest of their windows.
const recentWindow = max(rateWindow, identicalWindow, ceilingWindow)

// limit is the rule that refuses a letter: none, the client's rate, its allocation's, the cap on one wording, or the
// ceiling on everyone.
type limit int

// The rules, in the order a letter is held to them
const (
	noLimit limit = iota
	clientLimit
	allocationLimit
	wordingLimit
	everyoneLimit
)

// recentHeld is the most letters the record holds, its oldest dropped past it, so a flood from many allocations holds
// no more than some 2.5 MB of it: a letter's record takes some 150 bytes, two prefixes, two fingerprints and a moment,
// and no text.
const recentHeld = 16 << 10

// fingerprint is a hash of a text the record compares letters by, which holds none of the text.
type fingerprint [sha256.Size]byte

// recentLetter is a letter kept within the window: the client who wrote it and the allocation that holds the client,
// the fingerprints of the letter whole and of its message's wording, and when it was kept.
type recentLetter struct {
	client       netip.Prefix
	allocation   netip.Prefix
	letterPrint  fingerprint
	wordingPrint fingerprint
	keptAt       time.Time
}

// recentLetters are the letters kept within the longest window, oldest first, the one record the rates and the
// resent letters are read off, and when the ceiling last raised an alert. The caller serialises its calls.
type recentLetters struct {
	kept           []recentLetter
	ceilingAlerted time.Time
}

// notInWording is what wordingCharacter maps a character a wording leaves out to, which strings.Map drops.
const notInWording = -1

// wordingOf is a message's wording as the cap on one wording compares it: its letters and digits alone, in small
// letters, so its punctuation, its spaces and the characters no one sees make no other wording. An accent written as a
// mark of its own after its letter makes another wording than one written in the letter, as undoing it needs Unicode's
// normalisation, which x/text holds and the layers keep to the words part; and every message of no letter or digit is
// one wording.
//
//wrapper:names a message's wording, which a map of its characters does not
func wordingOf(message string) string {
	return strings.Map(wordingCharacter, message)
}

// wordingCharacter is a character of a message as its wording holds it: a letter or a digit in small letters, and
// any other dropped.
func wordingCharacter(character rune) rune {
	if unicode.IsLetter(character) || unicode.IsNumber(character) {
		return unicode.ToLower(character)
	}
	return notInWording
}

// forget drops each letter kept before the longest window.
func (recent *recentLetters) forget(now time.Time) {
	since := now.Add(-recentWindow)
	recent.kept = slices.DeleteFunc(recent.kept, func(letter recentLetter) bool { return !letter.keptAt.After(since) })
}

// isResent is whether the client had this letter kept within the rates' window.
func (recent *recentLetters) isResent(incoming recentLetter) bool {
	since := incoming.keptAt.Add(-rateWindow)
	return slices.ContainsFunc(recent.kept, func(letter recentLetter) bool {
		return letter.keptAt.After(since) && letter.client == incoming.client && letter.letterPrint == incoming.letterPrint
	})
}

// passedLimit is the first rule a letter would pass: as many letters kept as the client may write, or its allocation,
// within the rates' window; as many of one wording as everyone may within the cap's; or as many from everyone as the
// ceiling takes within its window. None where it passes no rule.
func (recent *recentLetters) passedLimit(incoming recentLetter) limit {
	rateSince := incoming.keptAt.Add(-rateWindow)
	switch {
	case recent.countSince(rateSince, func(letter recentLetter) bool { return letter.client == incoming.client }) >= clientLetters:
		return clientLimit
	case recent.countSince(rateSince, func(letter recentLetter) bool { return letter.allocation == incoming.allocation }) >= allocationLetters:
		return allocationLimit
	case recent.countSince(incoming.keptAt.Add(-identicalWindow), func(letter recentLetter) bool {
		return letter.wordingPrint == incoming.wordingPrint
	}) >= identicalLetters:
		return wordingLimit
	case recent.countSince(incoming.keptAt.Add(-ceilingWindow), func(recentLetter) bool { return true }) >= everyoneLetters:
		return everyoneLimit
	default:
		return noLimit
	}
}

// isCeilingAlertDue is whether the ceiling, refusing a letter at a moment, raises an alert: the first time it refuses
// in its window, not once for each letter; it holds that it did.
func (recent *recentLetters) isCeilingAlertDue(now time.Time) bool {
	if !recent.ceilingAlerted.IsZero() && now.Sub(recent.ceilingAlerted) < ceilingWindow {
		return false
	}
	recent.ceilingAlerted = now
	return true
}

// countSince is how many letters kept after a moment a rule holds alike.
func (recent *recentLetters) countSince(since time.Time, isAlike func(letter recentLetter) bool) int {
	count := 0
	for _, letter := range recent.kept {
		if letter.keptAt.After(since) && isAlike(letter) {
			count++
		}
	}
	return count
}

// add takes in a letter kept, dropping the oldest past the most the record holds.
func (recent *recentLetters) add(kept recentLetter) {
	recent.kept = append(recent.kept, kept)
	if past := len(recent.kept) - recentHeld; past > 0 {
		recent.kept = slices.Delete(recent.kept, 0, past)
	}
}
