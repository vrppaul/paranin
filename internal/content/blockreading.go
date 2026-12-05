package content

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// The keys of a block's alt text and caption, and the tag YAML gives a key that reads as text
const (
	altKey     = "alt"
	captionKey = "caption"
	textTag    = "!!str"
)

// blockReading holds the body of a block written in YAML, a widget's, a card's or a comparison's, as written, to the
// YAML its keys are written in, and keeps the faults it finds. block is the word its faults name the block by. YAML
// counts a node's line from the block's fence, since the body opens on the line after it.
type blockReading struct {
	block  string
	body   []byte
	faults readingFaults
}

// newBlockReading is a reading of the body of a block, called by a word, that has found no fault yet.
func newBlockReading(block string, body []byte) *blockReading {
	return &blockReading{block: block, body: body, faults: nil}
}

// mapping is the mapping a block's body is, one document of YAML; or a fault where the body is empty, reads as no
// YAML, holds a second document, whose keys would be dropped, or is no mapping.
func (reading *blockReading) mapping() (*yaml.Node, bool) {
	decoder := yaml.NewDecoder(bytes.NewReader(reading.body))
	var body, more yaml.Node
	err := decoder.Decode(&body)
	switch {
	case errors.Is(err, io.EOF):
		reading.faults.add(fenceOffset, FaultNotAMapping, blockMappingProblem, reading.block)
		return nil, false
	case err != nil:
		reading.faults.add(fenceOffset, FaultNotYAML, blockYAMLProblem, reading.block, err)
		return nil, false
	case !errors.Is(decoder.Decode(&more), io.EOF):
		reading.faults.add(fenceOffset, FaultNotAMapping, blockMappingProblem, reading.block)
		return nil, false
	}
	// a document decoded holds its one root
	props := body.Content[0]
	if props.Kind != yaml.MappingNode {
		reading.faults.add(props.Line, FaultNotAMapping, blockMappingProblem, reading.block)
		return nil, false
	}
	return props, true
}

// inspect holds every value of a block's body, and each mapping's keys, to the YAML a body is written in, as
// inspectOwn holds each; and each mapping's keys to text, none twice.
func (reading *blockReading) inspect(props *yaml.Node) {
	for _, node := range valueNodes("", props) {
		reading.inspectOwn(node)
		if node.Kind == yaml.MappingNode {
			reading.inspectKeys(node)
		}
	}
}

// inspectKeys holds a mapping's keys to text, none twice, each as inspectOwn holds a node.
func (reading *blockReading) inspectKeys(mapping *yaml.Node) {
	seen := map[string]bool{}
	for pair := range slices.Chunk(mapping.Content, keyAndValue) {
		key := pair[keyOffset]
		switch {
		case key.Kind != yaml.ScalarNode || key.ShortTag() != textTag:
			reading.faults.add(key.Line, FaultKeyNotText, blockKeyProblem, key.Value, reading.block)
		case seen[key.Value]:
			reading.faults.add(key.Line, FaultNamedTwice, blockTwiceProblem, key.Value)
		}
		seen[key.Value] = true
		reading.inspectOwn(key)
	}
}

// inspectOwn holds one node of a block's body, a value or a key, to the YAML a body is written in: no anchor, alias
// or tag of its own, by which a value would stand for another or read as a type of its own; and no text its escapes
// turn into a character no value may hold, which the check of the body's lines does not see.
func (reading *blockReading) inspectOwn(node *yaml.Node) {
	switch {
	case node.Anchor != "", node.Kind == yaml.AliasNode:
		reading.faults.add(node.Line, FaultAnchor, blockAnchorProblem, reading.block)
	case node.Style&yaml.TaggedStyle != 0:
		reading.faults.add(node.Line, FaultYAMLTag, blockTagProblem, node.Tag, reading.block)
	// a refused character the body holds as written faults its line already, wherever it stands
	case node.Kind == yaml.ScalarNode && referencedCharacters(reading.body, node.Value):
		reading.faults.add(node.Line, FaultActedOnCharacter, characterProblem, node.Value)
	}
}

// altText is a block's alt text, held to a line of words: written, one line, not blank.
func (reading *blockReading) altText(props *yaml.Node) string {
	alt, written := valueOf(props, altKey)
	if !written {
		reading.faults.add(fenceOffset, FaultNoAlt, blockAltProblem, reading.block)
		return ""
	}
	return reading.lineOfText(alt, altKey)
}

// optionalLine is the line of words a block's body writes under a key, none where it writes none.
func (reading *blockReading) optionalLine(props *yaml.Node, key string) string {
	line, written := valueOf(props, key)
	if !written {
		return ""
	}
	return reading.lineOfText(line, key)
}

// requiredLine is the line of words a block's body writes under a key; a fault at a line where it writes none.
func (reading *blockReading) requiredLine(props *yaml.Node, key string, missingLine int) string {
	line, written := valueOf(props, key)
	if !written {
		reading.faults.add(missingLine, FaultEmpty, blockKeyMissingProblem, reading.block, key)
		return ""
	}
	return reading.lineOfText(line, key)
}

// refuseUnknownKeys writes a fault at the line of each key of a mapping that is none of the keys its block takes.
func (reading *blockReading) refuseUnknownKeys(props *yaml.Node, known []string) {
	for pair := range slices.Chunk(props.Content, keyAndValue) {
		if key := pair[keyOffset]; !slices.Contains(known, key.Value) {
			reading.faults.add(key.Line, FaultMisshapen, blockUnknownKeyProblem, key.Value, reading.block, strings.Join(known, kindSeparator))
		}
	}
}

// lineOfText is a block's line of words, by its key, held to a line: a value a string takes, which a list or a
// mapping is not, of one line, not blank, as a null is.
func (reading *blockReading) lineOfText(value *yaml.Node, key string) string {
	var line string
	if value.Decode(&line) != nil || strings.ContainsRune(line, lineFeed) || blank(line) {
		reading.faults.add(value.Line, FaultNotOneLine, blockLineProblem, reading.block, key)
		return ""
	}
	return line
}

// choiceOf is the choice a value of a block's body names among those its key takes; a fault where the value is no
// text, or a text none of them, and then no choice.
func choiceOf[Choice ~string](reading *blockReading, value *yaml.Node, key string, choices map[Choice]bool) (Choice, bool) {
	var written string
	if value.Decode(&written) != nil {
		reading.faults.add(value.Line, FaultMisshapen, blockChoiceProblem, reading.block, key)
		return "", false
	}
	if !choices[Choice(written)] {
		reading.faults.add(value.Line, FaultNoneOfTheChoices, noneOfProblem, written, kindList(choices))
		return "", false
	}
	return Choice(written), true
}

// optionalChoiceOf is the choice a block's body writes under a key; none where it writes none or a fault stands.
func optionalChoiceOf[Choice ~string](reading *blockReading, props *yaml.Node, key string, choices map[Choice]bool) Choice {
	value, written := valueOf(props, key)
	if !written {
		return ""
	}
	choice, _ := choiceOf(reading, value, key, choices)
	return choice
}

// requiredChoiceOf is the choice a block's body writes under a key; a fault at a line where it writes none. The choice
// is the zero where a fault stands.
func requiredChoiceOf[Choice ~string](reading *blockReading, props *yaml.Node, key string, choices map[Choice]bool, missingLine int) Choice {
	value, written := valueOf(props, key)
	if !written {
		reading.faults.add(missingLine, FaultEmpty, blockKeyMissingProblem, reading.block, key)
		return ""
	}
	choice, _ := choiceOf(reading, value, key, choices)
	return choice
}
