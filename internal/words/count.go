package words

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
	"golang.org/x/text/feature/plural"
	"golang.org/x/text/language"
)

// Count is a phrase of the site that counts something, written in each plural form its language gives a whole number
// (CLDR), the number in its one place.
type Count struct {
	counted
}

// CountOfTwo is a counting phrase of two places: the number counted, which picks its form, then another value.
type CountOfTwo struct {
	counted
}

// counted is a count's texts by the plural form each is written for, with the line each is written on, and the
// language whose rule picks a number's form, which the count is bound to once its catalogue is decoded.
type counted struct {
	forms   []writtenForm
	plurals language.Tag
	line    int
}

// writtenForm is a count's text for one plural form, and the line it is written on.
type writtenForm struct {
	form pluralForm
	text string
	line int
}

// UnmarshalYAML reads a count of one place as its catalogue writes it.
func (count *Count) UnmarshalYAML(node *yaml.Node) error {
	return count.decode(node, onePlace)
}

// UnmarshalYAML reads a count of two places as its catalogue writes it.
func (count *CountOfTwo) UnmarshalYAML(node *yaml.Node) error {
	return count.decode(node, twoPlaces)
}

// Of is the count as its language writes a number, in the form its plural rule gives the number.
func (count Count) Of(number int) string {
	return filled(count.textFor(number), strconv.Itoa(number))
}

// Of is the count as its language writes a number, in the form its plural rule gives it, the other value after.
func (count CountOfTwo) Of(number int, other string) string {
	return filled(count.textFor(number), strconv.Itoa(number), other)
}

// textFor is the count's text in the form its language's rule gives a number.
func (count counted) textFor(number int) string {
	given := formOf(count.plurals, number)
	for _, written := range count.forms {
		if written.form.form == given {
			return written.text
		}
	}
	return ""
}

// decode reads a count as a catalogue writes it: a text under each form's name CLDR gives, each with a place for each
// of its values; a refusal where it is no mapping of texts, a form CLDR does not name, or a text of a form refused.
func (count *counted) decode(node *yaml.Node, places int) error {
	count.line = node.Line
	if node.Kind != yaml.MappingNode {
		return refusals{{within: "", line: 0, kind: FaultNotACount, problem: fmt.Sprintf(formsProblem, formNames(pluralForms()))}}
	}
	refused := refusals{}
	written, again := writtenKeys(node)
	for _, pair := range again {
		refused = append(refused, refusal{within: formPlace(pair.name), line: pair.key.Line, kind: FaultNamedTwice, problem: namedTwiceProblem})
	}
	for _, pair := range written {
		within := formPlace(pair.name)
		form, isNamed := pluralFormNamed(pair.name)
		var text string
		switch {
		case !isNamed:
			refused = append(refused, refusal{within: within, line: pair.key.Line, kind: FaultStrayForm, problem: fmt.Sprintf(strayFormProblem, formNames(pluralForms()))})
		case pair.value.Decode(&text) != nil:
			refused = append(refused, refusal{within: within, line: pair.value.Line, kind: FaultNotText, problem: textProblem})
		default:
			count.forms = append(count.forms, writtenForm{form: form, text: text, line: pair.value.Line})
			refused = appendPlaceRefusal(refused, within, pair.value.Line, text, places)
		}
	}
	if len(refused) > 0 {
		return refused
	}
	return nil
}

// appendPlaceRefusal is refusals with the refusal of a form's text, where it is refused, at the form.
func appendPlaceRefusal(refused refusals, within string, line int, text string, places int) refusals {
	if found := placeRefusal(text, places); found != nil {
		found.within, found.line = within, line
		return append(refused, *found)
	}
	return refused
}

// bind binds the count, written under a key, to its language's plural rule, and is the faults of the forms the rule
// asks of it: each form the language gives a whole number and the catalogue leaves out, and each it writes that the
// language never gives one.
func (count *counted) bind(key string, plurals language.Tag) Faults {
	count.plurals = plurals
	whole := wholeForms(plurals)
	faults := Faults{}
	for _, given := range whole {
		if !slices.ContainsFunc(count.forms, func(written writtenForm) bool { return written.form == given }) {
			faults = append(faults, Fault{Field: key + formPlace(given.name), Line: count.line, Kind: FaultEmpty, Problem: emptyProblem})
		}
	}
	for _, written := range count.forms {
		if !slices.Contains(whole, written.form) {
			faults = append(faults, Fault{Field: key + formPlace(written.form.name), Line: written.line, Kind: FaultStrayForm, Problem: fmt.Sprintf(strayFormProblem, formNames(whole))})
		}
	}
	return faults
}

// How a fault names a form of a count after the count's key: posts_count.few
const formJoint = "."

// formPlace is where a form stands after its count's key.
func formPlace(name string) string {
	return formJoint + name
}

// pluralForm is a plural form as a catalogue names it, by CLDR's name for it.
type pluralForm struct {
	name string
	form plural.Form
}

// pluralForms are CLDR's plural forms, in CLDR's order.
func pluralForms() []pluralForm {
	return []pluralForm{
		{name: "zero", form: plural.Zero},
		{name: "one", form: plural.One},
		{name: "two", form: plural.Two},
		{name: "few", form: plural.Few},
		{name: "many", form: plural.Many},
		{name: "other", form: plural.Other},
	}
}

// pluralFormNamed is the plural form CLDR names so, and whether it names one.
func pluralFormNamed(name string) (pluralForm, bool) {
	forms := pluralForms()
	if index := slices.IndexFunc(forms, func(form pluralForm) bool { return form.name == name }); index >= 0 {
		return forms[index], true
	}
	var none pluralForm
	return none, false
}

// The numbers a language's forms are read off, from nought: CLDR's rule for a whole number reads the number below a
// thousand, its last digit and its last two, so every form it gives a whole number shows by a thousand. Breton's alone
// reads a million's multiples, which a catalogue in it would have to leave out
const lastNumberRead = 1000

// A whole number has no digits after its point, which CLDR's rule reads as its operands v, w, f and t
const noFraction = 0

// What separates the forms a fault names
const formSeparator = ", "

// formOf is the plural form a language's rule gives a whole number.
//
//wrapper:names a whole number's form, where CLDR's rule asks for the operands of a number with a fraction
func formOf(plurals language.Tag, number int) plural.Form {
	return plural.Cardinal.MatchPlural(plurals, number, noFraction, noFraction, noFraction, noFraction)
}

// wholeForms are the plural forms a language gives a whole number, in CLDR's order.
func wholeForms(plurals language.Tag) []pluralForm {
	given := make([]plural.Form, 0, lastNumberRead+1)
	for number := range lastNumberRead + 1 {
		given = append(given, formOf(plurals, number))
	}
	return slices.DeleteFunc(pluralForms(), func(form pluralForm) bool { return !slices.Contains(given, form.form) })
}

// formNames are plural forms by their names, as a fault lists them.
func formNames(forms []pluralForm) string {
	names := make([]string, 0, len(forms))
	for _, form := range forms {
		names = append(names, form.name)
	}
	return strings.Join(names, formSeparator)
}

// Months are the months' names as a day in a language writes them, January first: 21 Nov 2026.
type Months struct {
	names []string
}

// How many months a catalogue names, and how a fault names one of them after its key: months[3]
const (
	yearMonths  = 12
	monthFormat = "[%d]"
)

// UnmarshalYAML reads the months' names as a catalogue writes them: a list of twelve, each a name on one line.
func (months *Months) UnmarshalYAML(node *yaml.Node) error {
	if err := node.Decode(&months.names); err != nil || len(months.names) != yearMonths {
		return refusals{{within: "", line: 0, kind: FaultNotTheMonths, problem: fmt.Sprintf(monthsProblem, yearMonths)}}
	}
	refused := refusals{}
	for index, name := range months.names {
		within, line := fmt.Sprintf(monthFormat, index), node.Content[index].Line
		switch {
		case blank(name):
			refused = append(refused, refusal{within: within, line: line, kind: FaultEmpty, problem: emptyProblem})
		case strings.ContainsRune(name, lineFeed):
			refused = append(refused, refusal{within: within, line: line, kind: FaultNotOneLine, problem: lineProblem})
		}
	}
	if len(refused) > 0 {
		return refused
	}
	return nil
}

// The character that ends a line
const lineFeed = '\n'

// Of is a month's name as a day writes it.
func (months Months) Of(month time.Month) string {
	return months.names[month-time.January]
}
