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

// counted is a count's texts by the plural form each is written for, and the language whose rule picks a number's
// form.
type counted struct {
	forms   []writtenForm
	plurals language.Tag
}

// writtenForm is a count's text for one plural form.
type writtenForm struct {
	form pluralForm
	text string
}

// decodeIn reads a count of one place as its catalogue writes it, held to its language's plural rule.
func (count *Count) decodeIn(node *yaml.Node, plurals language.Tag) refusals {
	return count.decode(node, plurals, onePlace)
}

// decodeIn reads a count of two places as its catalogue writes it, held to its language's plural rule.
func (count *CountOfTwo) decodeIn(node *yaml.Node, plurals language.Tag) refusals {
	return count.decode(node, plurals, twoPlaces)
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

// decode reads a count as a catalogue writes it in a language: a text under each form the language's rule gives a
// whole number and under no other, each with a place for each of its values; the refusals where it is no mapping of
// texts, a form is left out, stray or written twice, or a form's text is refused. A count refused takes no texts, so
// no reader picks a form of it.
func (count *counted) decode(node *yaml.Node, plurals language.Tag, places int) refusals {
	whole := wholeForms(plurals)
	if node.Kind != yaml.MappingNode {
		return refusals{{within: "", line: 0, kind: FaultNotACount, problem: fmt.Sprintf(formsProblem, formNames(whole))}}
	}
	written, again := writtenKeys(node)
	refused := refusals{}
	for _, pair := range again {
		refused = append(refused, refusal{within: formJoint + pair.name, line: pair.key.Line, kind: FaultNamedTwice, problem: namedTwiceProblem})
	}
	forms, named := []writtenForm{}, []pluralForm{}
	for _, pair := range written {
		within := formJoint + pair.name
		form, isNamed := pluralFormNamed(pair.name)
		var text string
		switch {
		case !isNamed || !slices.Contains(whole, form):
			refused = append(refused, refusal{within: within, line: pair.key.Line, kind: FaultStrayForm, problem: fmt.Sprintf(strayFormProblem, formNames(whole))})
		case pair.value.Decode(&text) != nil:
			named = append(named, form)
			refused = append(refused, refusal{within: within, line: pair.value.Line, kind: FaultNotText, problem: textProblem})
		default:
			named, forms = append(named, form), append(forms, writtenForm{form: form, text: text})
			refused = appendPlaceRefusal(refused, within, pair.value.Line, text, places)
		}
	}
	for _, given := range whole {
		if !slices.Contains(named, given) {
			refused = append(refused, refusal{within: formJoint + given.name, line: 0, kind: FaultEmpty, problem: emptyProblem})
		}
	}
	if len(refused) == 0 {
		count.forms, count.plurals = forms, plurals
	}
	return refused
}

// appendPlaceRefusal is refusals with the refusal of a form's text, where it is refused, at the form.
func appendPlaceRefusal(refused refusals, within string, line int, text string, places int) refusals {
	if found := placeRefusal(text, places); found != nil {
		found.within, found.line = within, line
		return append(refused, *found)
	}
	return refused
}

// How a fault names a form of a count after the count's key: posts_count.few
const formJoint = "."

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
