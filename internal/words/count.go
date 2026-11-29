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

// Count is a phrase that counts something, written once for each plural form (CLDR) its language has; {} takes the
// number.
type Count struct {
	counted
}

// CountOfTwo is a Count with a second {}, which takes another value; the first takes the number.
type CountOfTwo struct {
	counted
}

// counted holds a count's texts and the language whose plural rule picks one.
type counted struct {
	forms   []writtenForm
	plurals language.Tag
}

type writtenForm struct {
	form pluralForm
	text string
}

// decodeIn reads a count of one place from the catalogue.
func (count *Count) decodeIn(node *yaml.Node, plurals language.Tag) refusals {
	return count.decode(node, plurals, onePlace)
}

// decodeIn reads a count of two places from the catalogue.
func (count *CountOfTwo) decodeIn(node *yaml.Node, plurals language.Tag) refusals {
	return count.decode(node, plurals, twoPlaces)
}

// Of is the count's text for the number, in the form its language gives that number.
func (count Count) Of(number int) string {
	return filled(count.textFor(number), strconv.Itoa(number))
}

// Of is the count's text for the number, with the other value in the second place.
func (count CountOfTwo) Of(number int, other string) string {
	return filled(count.textFor(number), strconv.Itoa(number), other)
}

func (count counted) textFor(number int) string {
	given := formOf(count.plurals, number)
	for _, written := range count.forms {
		if written.form.form == given {
			return written.text
		}
	}
	return ""
}

// decode reads the count's texts, one under each form the language gives a whole number and under no other. A refused
// count keeps no texts.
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

// appendPlaceRefusal adds the refusal of a form's text, located at that form, when the text has one.
func appendPlaceRefusal(refused refusals, within string, line int, text string, places int) refusals {
	if found := placeRefusal(text, places); found != nil {
		found.within, found.line = within, line
		return append(refused, *found)
	}
	return refused
}

// formJoint joins a count's key to a form in a fault's field: posts_count.few
const formJoint = "."

// pluralForm is a plural form with the name a catalogue writes it by.
type pluralForm struct {
	name string
	form plural.Form
}

// pluralForms are all plural forms, in CLDR order.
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

// pluralFormNamed finds the plural form of a name, and reports whether there is one.
func pluralFormNamed(name string) (pluralForm, bool) {
	forms := pluralForms()
	if index := slices.IndexFunc(forms, func(form pluralForm) bool { return form.name == name }); index >= 0 {
		return forms[index], true
	}
	var none pluralForm
	return none, false
}

// lastNumberRead is the highest number tried to find a language's forms: every form shows below 1000. Breton's rule
// reaches multiples of a million, which a Breton catalogue would have to leave out.
const lastNumberRead = 1000

// noFraction is the value of CLDR's operands v, w, f and t for a whole number.
const noFraction = 0

// formSeparator separates the form names in a fault.
const formSeparator = ", "

// formOf is the plural form a language gives a whole number.
//
//wrapper:names the form of a whole number, where CLDR's rule asks for the operands of a fraction
func formOf(plurals language.Tag, number int) plural.Form {
	return plural.Cardinal.MatchPlural(plurals, number, noFraction, noFraction, noFraction, noFraction)
}

// wholeForms are the plural forms a language gives whole numbers, in CLDR order.
func wholeForms(plurals language.Tag) []pluralForm {
	given := make([]plural.Form, 0, lastNumberRead+1)
	for number := range lastNumberRead + 1 {
		given = append(given, formOf(plurals, number))
	}
	return slices.DeleteFunc(pluralForms(), func(form pluralForm) bool { return !slices.Contains(given, form.form) })
}

// formNames lists the forms' names for a fault.
func formNames(forms []pluralForm) string {
	names := make([]string, 0, len(forms))
	for _, form := range forms {
		names = append(names, form.name)
	}
	return strings.Join(names, formSeparator)
}

// Months are the names of the twelve months in a language, January first.
type Months struct {
	names []string
}

// yearMonths is how many names a catalogue holds; monthFormat names one in a fault's field: months[3]
const (
	yearMonths  = 12
	monthFormat = "[%d]"
)

// UnmarshalYAML reads a list of twelve names, each on one line.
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

// lineFeed ends a line.
const lineFeed = '\n'

// Of is the name of a month.
func (months Months) Of(month time.Month) string {
	return months.names[month-time.January]
}
