package words

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// How a phrase writes the place of a value
const place = "{}"

// The count of places a phrase holds: one, or two. One type for each count, so a call that fills a phrase hands it as
// many values as its places, which the compiler holds, and its decoding knows the count it holds the catalogue to.
const (
	onePlace  = 1
	twoPlaces = 2
)

// Phrase is a phrase of the site with one place, {}, for the value the site fills in where its language puts it.
type Phrase struct {
	text string
}

// PhraseOfTwo is a phrase of the site with two places, filled in the order the site hands the values.
type PhraseOfTwo struct {
	text string
}

// UnmarshalYAML reads a phrase of one place as its catalogue writes it.
func (phrase *Phrase) UnmarshalYAML(node *yaml.Node) error {
	return decodePhrase(node, onePlace, &phrase.text)
}

// UnmarshalYAML reads a phrase of two places as its catalogue writes it.
func (phrase *PhraseOfTwo) UnmarshalYAML(node *yaml.Node) error {
	return decodePhrase(node, twoPlaces, &phrase.text)
}

// Fill is the phrase with the value in its place.
func (phrase Phrase) Fill(value string) string {
	return filled(phrase.text, value)
}

// Fill is the phrase with the values in their places, in their order.
func (phrase PhraseOfTwo) Fill(first, second string) string {
	return filled(phrase.text, first, second)
}

// Around are the words the phrase sets before its place and after it, for a value a face writes its own way, as a
// day or a link.
func (phrase Phrase) Around() (before, after string) {
	before, after, _ = strings.Cut(phrase.text, place)
	return before, after
}

// decodePhrase reads a phrase as a catalogue writes it into a text: some text, with a place for each of its values; a
// refusal where it is no text, an empty one, or one of another count of places.
func decodePhrase(node *yaml.Node, places int, text *string) error {
	if err := node.Decode(text); err != nil {
		return refusals{{within: "", line: 0, kind: FaultNotText, problem: textProblem}}
	}
	if refused := placeRefusal(*text, places); refused != nil {
		return refusals{*refused}
	}
	return nil
}

// placeRefusal is the refusal of a written text a phrase or a count's form takes: an empty one, or one holding another
// count of places than its values; none where it holds as many.
func placeRefusal(text string, places int) *refusal {
	switch written := strings.Count(text, place); {
	case blank(text):
		return &refusal{within: "", line: 0, kind: FaultEmpty, problem: emptyProblem}
	case written != places:
		return &refusal{within: "", line: 0, kind: FaultPlaceCount, problem: fmt.Sprintf(placeProblem, text, place, written, places)}
	}
	return nil
}

// filled is a text with each value in its place, in their order.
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
