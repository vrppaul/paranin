package words

// Fault is one thing wrong with a catalogue: at a key, a form or a month of it, as the YAML writes it, and the line
// it is written on, nought where it is written nowhere; its kind; and what is wrong, for whoever edits the catalogue.
type Fault struct {
	Field   string
	Line    int
	Kind    FaultKind
	Problem string
}

// Faults are every fault a catalogue's decoding found.
type Faults []Fault

// FaultKind is what is wrong with a catalogue, one kind for each thing that can be.
type FaultKind int

// The kinds of fault
const (
	// FaultEmpty is a word, a form or a month left out or written empty
	FaultEmpty FaultKind = iota
	// FaultNotOneLine is a month's name of more lines than one
	FaultNotOneLine
	// FaultUnknownWord is a key the site has no word for
	FaultUnknownWord
	// FaultNotText is a word or a phrase written as no text
	FaultNotText
	// FaultNotACount is a count written as no forms of a number
	FaultNotACount
	// FaultStrayForm is a form of a count the language never gives a whole number, or one CLDR does not name
	FaultStrayForm
	// FaultNotTheMonths is the months' names written as no list of twelve
	FaultNotTheMonths
	// FaultUnknownLanguage is a catalogue's language BCP 47 does not know
	FaultUnknownLanguage
	// FaultPlaceCount is a phrase, or a form of a count, whose places its values do not fill
	FaultPlaceCount
	// FaultNamedTwice is a word, or a form of a count, written again under a key written already
	FaultNamedTwice
)

// What a fault says is wrong, as a person editing the catalogue reads it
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

// refusal is a fault a value of the words finds as it decodes itself: within the key it is written under, a form or a
// month, none where it is the value whole; the line, nought for the value's own.
type refusal struct {
	within  string
	line    int
	kind    FaultKind
	problem string
}

// refusals are every fault a value of the words found as it decoded itself, which it hands back as its error.
type refusals []refusal

// The words a refusal is written in where it reaches no catalogue's faults
const refusalsMessage = "the catalogue's value is refused"

func (refused refusals) Error() string {
	return refusalsMessage
}

// at are the refusals as faults of a catalogue, at the key the value is written under, on the value's line where a
// refusal names none.
func (refused refusals) at(key string, line int) Faults {
	faults := make(Faults, 0, len(refused))
	for _, found := range refused {
		faults = append(faults, Fault{Field: key + found.within, Line: lineOr(found.line, line), Kind: found.kind, Problem: found.problem})
	}
	return faults
}

// lineOr is a line, or a fallback where it is none.
func lineOr(line, fallback int) int {
	if line == 0 {
		return fallback
	}
	return line
}
