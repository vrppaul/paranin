package letter

// ProblemKind is what is wrong with a field, which a face marks a problem's words by and the page's script finds them
// by: its value is its name, and tygo writes the values for the script (tygo.yaml), so the two read one definition.
type ProblemKind string

// The kinds of problem. Each is named after its type, which tygo reads as the mark of the union it writes.
const (
	// ProblemKindMissing is a field required and left empty
	ProblemKindMissing ProblemKind = "missing"
	// ProblemKindMalformed is a field of no form it takes: a mail address that is none, a salary that is no number, or
	// a text with a character a terminal or a browser acts on, a line break among them in a field of one line
	ProblemKindMalformed ProblemKind = "malformed"
	// ProblemKindTooLong is a field longer than it may be
	ProblemKindTooLong ProblemKind = "too-long"
	// ProblemKindNotAChoice is a field none of the choices offered: what a letter is about, a salary's bracket or
	// currency
	ProblemKindNotAChoice ProblemKind = "not-a-choice"
)
