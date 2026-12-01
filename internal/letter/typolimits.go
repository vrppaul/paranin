package letter

// How many edits a typed mail domain may be from a common one before it is taken as a typo of it, a letter dropped,
// added or changed, or two side by side swapped, counted as one: one in a domain of fewer letters than the short
// length, where two edits reach another real domain, and two in a longer one. tygo writes them for the page's script
// (tygo.yaml), so the two read one limit.
const (
	ShortDomainLength  = 10
	EditsInShortDomain = 1
	EditsInLongDomain  = 2
)
