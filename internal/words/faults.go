package words

// Fault is one problem in a catalogue: where (a key, a form or a month), the line there (0 where the YAML writes
// nothing), its kind and a message for whoever edits the catalogue.
type Fault struct {
	Field   string
	Line    int
	Kind    FaultKind
	Problem string
}

// Faults are the problems found decoding a catalogue.
type Faults []Fault

// FaultKind tells what kind of problem a Fault is.
type FaultKind int

// The kinds of fault.
const (
	// FaultEmpty is a word, a form or a month that is missing or blank.
	FaultEmpty FaultKind = iota
	// FaultNotOneLine is a month's name that spans several lines.
	FaultNotOneLine
	// FaultUnknownWord is a key the site has no word for.
	FaultUnknownWord
	// FaultNotText is a word or a phrase that is not text.
	FaultNotText
	// FaultNotACount is a count that is not a mapping of forms.
	FaultNotACount
	// FaultStrayForm is a form the language never gives a whole number, or one CLDR does not name.
	FaultStrayForm
	// FaultNotTheMonths is a months entry that is not a list of twelve.
	FaultNotTheMonths
	// FaultUnknownLanguage is a catalogue language BCP 47 does not know.
	FaultUnknownLanguage
	// FaultPlaceCount is a phrase, or a form of a count, with the wrong number of {}.
	FaultPlaceCount
	// FaultNamedTwice is a key written more than once.
	FaultNamedTwice
)

// The messages of the faults, read after the fault's field.
const (
	emptyProblem       = "is empty"
	lineProblem        = "holds more than one line"
	unknownWordProblem = "is no word of the site"
	namedTwiceProblem  = "is written already: the catalogue writes each key once"
	placeProblem       = "%q writes its place, %s, %d times, where its values ask for %d"
	textProblem        = "is no text: a word or a phrase of the site is written as one"
	formsProblem       = "is no count: a count is written in each form its language gives a whole number, %s, a text under each"
	strayFormProblem   = "is no form the language gives a whole number: it gives %s"
	monthsProblem      = "is no list of the %d months' names, January first"
	unknownLanguage    = "%q is no language BCP 47 knows, whose plural rule picks a count's form"
)

// refusal is a fault a value finds decoding itself. within locates it inside the value's key (a form or a month, empty
// for the value as a whole); line is 0 for the value's own line.
type refusal struct {
	within  string
	line    int
	kind    FaultKind
	problem string
}

// refusals are the faults one value found; it returns them as its error.
type refusals []refusal

// refusalsMessage is the text of the error, which no caller reads: at turns refusals into Faults.
const refusalsMessage = "the catalogue's value is refused"

func (refused refusals) Error() string {
	return refusalsMessage
}

// at turns the refusals into Faults of the key, on the value's line where a refusal has none.
func (refused refusals) at(key string, line int) Faults {
	faults := make(Faults, 0, len(refused))
	for _, found := range refused {
		faults = append(faults, Fault{Field: key + found.within, Line: lineOr(found.line, line), Kind: found.kind, Problem: found.problem})
	}
	return faults
}

// lineOr is line, or fallback when line is 0.
func lineOr(line, fallback int) int {
	if line == 0 {
		return fallback
	}
	return line
}
