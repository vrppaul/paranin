package letter

// ProblemKindName is the name of a kind of problem, which a face marks the words of each by and the page's script finds
// them by: tygo writes its values for the script (tygo.yaml), so the two read one definition.
type ProblemKindName string

// The names of the kinds of problem. Each is named after its type, which tygo reads as the mark of the union it writes.
const (
	ProblemKindNameMissing    ProblemKindName = "missing"
	ProblemKindNameMalformed  ProblemKindName = "malformed"
	ProblemKindNameTooLong    ProblemKindName = "too-long"
	ProblemKindNameNotAChoice ProblemKindName = "not-a-choice"
)
