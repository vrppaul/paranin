package letter

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// How many edits a typed mail domain may be from a common one before it is taken as a typo of it, a letter dropped,
// added or changed, or two side by side swapped, counted as one: one in a domain of fewer letters than the short
// length, where two edits reach another real domain, and two in a longer one
const (
	shortDomainLength  = 10
	editsInShortDomain = 1
	editsInLongDomain  = 2
)

// What one edit costs, and how many letters two side by side are
const (
	oneEdit   = 1
	swapWidth = 2
)

// CommonMailDomains are the mail domains a reader's address most likely ends in, which a typed domain a few edits from
// one of them but not on the list is taken as a typo of. The list is data: the page's script reads it from the page's
// markup, never from a copy of its own.
func CommonMailDomains() []string {
	return []string{
		"gmail.com", "googlemail.com", "outlook.com", "hotmail.com", "live.com", "yahoo.com", "icloud.com", "me.com",
		"proton.me", "protonmail.com", "gmx.com", "gmx.de", "seznam.cz", "email.cz", "centrum.cz", "yandex.ru", "mail.ru",
	}
}

// NeverCorrectedMailDomains are real mail providers within reach of the rule of a common domain, which a reader who
// writes one means: a typed domain on this list is never offered a correction. Each is one the rule would otherwise
// correct, which a test holds. Like the common domains, the list reaches the page's script in the page's markup.
func NeverCorrectedMailDomains() []string {
	return []string{
		"mail.com", "ymail.com", "email.com", "protonmail.ch", "hotmail.ca", "outlook.cz", "centrum.sk",
	}
}

// mostEditsIn is how many edits a typed domain may be from a common one to be taken as a typo of it.
func mostEditsIn(domain string) int {
	if utf8.RuneCountInString(domain) < shortDomainLength {
		return editsInShortDomain
	}
	return editsInLongDomain
}

// SuggestionFor is the value a reader may have meant to write in a field, and whether there is one: for a mail
// address, the address with a common domain in place of one it is a typo of. No other field has one. It is a hint the
// reader may take: a letter is never refused for it, and Read never looks at it.
func SuggestionFor(fields Fields, field Field) (string, bool) {
	if field != FieldMail {
		return "", false
	}
	return suggestedMail(cleaned(fields.Mail))
}

// suggestedMail is the address with the common domain nearest its own in place of it, none where its domain is on
// either list or is farther than mostEditsIn it from every common domain.
func suggestedMail(address string) (string, bool) {
	mailbox, domain, hasDomain := strings.Cut(address, mailSign)
	if !hasDomain {
		return "", false
	}
	domain = strings.ToLower(domain)
	common := CommonMailDomains()
	if slices.Contains(common, domain) || slices.Contains(NeverCorrectedMailDomains(), domain) {
		return "", false
	}
	nearest, isTypo := nearestCommonDomain(domain)
	if !isTypo {
		return "", false
	}
	return mailbox + mailSign + nearest, true
}

// nearestCommonDomain is the common domain a typed domain is within mostEditsIn of, the nearest, the first listed where
// two are as near, and whether there is one; the lists of domains that are right as typed are not looked at.
func nearestCommonDomain(domain string) (string, bool) {
	most := mostEditsIn(domain)
	nearest, nearestEdits := "", most+1
	for _, candidate := range CommonMailDomains() {
		if edits := editsBetween([]rune(domain), []rune(candidate)); edits < nearestEdits {
			nearest, nearestEdits = candidate, edits
		}
	}
	return nearest, nearestEdits <= most
}

// editsBetween is the number of edits that turn one text into another, a letter dropped, added or changed, or two
// letters side by side swapped, counted as one each (the optimal string alignment distance, Damerau-Levenshtein's).
func editsBetween(from, to []rune) int {
	// each row holds the distances from the letters of `from` so far to each prefix of `to`; the row before it, and the
	// one before that, serve the swap
	beforePrevious, previous, current := make([]int, len(to)+1), make([]int, len(to)+1), make([]int, len(to)+1)
	for column := range previous {
		previous[column] = column
	}
	for row := 1; row <= len(from); row++ {
		current[0] = row
		for column := 1; column <= len(to); column++ {
			dropped, added := previous[column]+oneEdit, current[column-1]+oneEdit
			changed := previous[column-1] + substitutionCost(from[row-1], to[column-1])
			current[column] = min(dropped, added, changed)
			if isSwapped(from, to, row, column) {
				current[column] = min(current[column], beforePrevious[column-swapWidth]+oneEdit)
			}
		}
		beforePrevious, previous, current = previous, current, beforePrevious
	}
	return previous[len(to)]
}

// isSwapped is whether the letters before a place in two texts are the same two in the other order: the pair at the
// place of `from` is the pair at the place of `to` reversed.
func isSwapped(from, to []rune, row, column int) bool {
	return row >= swapWidth && column >= swapWidth &&
		from[row-1] == to[column-swapWidth] && from[row-swapWidth] == to[column-1]
}

// substitutionCost is what changing one letter into another costs: nothing where they are the same.
func substitutionCost(from, to rune) int {
	if from == to {
		return 0
	}
	return oneEdit
}
