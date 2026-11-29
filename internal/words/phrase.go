package words

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// place marks where a value goes in a phrase.
const place = "{}"

// How many places a phrase has. Each count has its own type, so the compiler checks that a call hands as many values.
const (
	onePlace  = 1
	twoPlaces = 2
)

// Phrase is a phrase of the site with one place, {}, for a value.
type Phrase struct {
	text string
}

// PhraseOfTwo is a phrase with two places, filled in the order the values are given.
type PhraseOfTwo struct {
	text string
}

// UnmarshalYAML reads a phrase of one place.
func (phrase *Phrase) UnmarshalYAML(node *yaml.Node) error {
	return decodePhrase(node, onePlace, &phrase.text)
}

// UnmarshalYAML reads a phrase of two places.
func (phrase *PhraseOfTwo) UnmarshalYAML(node *yaml.Node) error {
	return decodePhrase(node, twoPlaces, &phrase.text)
}

// Fill puts the value in the phrase.
func (phrase Phrase) Fill(value string) string {
	return filled(phrase.text, value)
}

// Fill puts the values in the phrase.
func (phrase PhraseOfTwo) Fill(first, second string) string {
	return filled(phrase.text, first, second)
}

// Around returns the text before and after the place, for a face that draws the value itself (a date, a link).
func (phrase Phrase) Around() (before, after string) {
	before, after, _ = strings.Cut(phrase.text, place)
	return before, after
}

// decodePhrase reads a phrase into text, refusing a non-text, a blank one and one with the wrong number of places.
func decodePhrase(node *yaml.Node, places int, text *string) error {
	if err := node.Decode(text); err != nil {
		return refusals{{within: "", line: 0, kind: FaultNotText, problem: textProblem}}
	}
	if refused := placeRefusal(*text, places); refused != nil {
		return refusals{*refused}
	}
	return nil
}

// placeRefusal refuses a blank text, or one with other than places places; nil if it is fine.
func placeRefusal(text string, places int) *refusal {
	switch written := strings.Count(text, place); {
	case blank(text):
		return &refusal{within: "", line: 0, kind: FaultEmpty, problem: emptyProblem}
	case written != places:
		return &refusal{within: "", line: 0, kind: FaultPlaceCount, problem: fmt.Sprintf(placeProblem, text, place, written, places)}
	}
	return nil
}

// filled puts the values in the places of the text.
func filled(text string, values ...string) string {
	pieces := strings.Split(text, place)
	var builder strings.Builder
	for index, piece := range pieces {
		builder.WriteString(piece)
		if index < len(values) && index < len(pieces)-1 {
			builder.WriteString(values[index])
		}
	}
	return builder.String()
}
