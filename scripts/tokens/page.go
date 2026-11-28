package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"go.yaml.in/yaml/v3"
)

// How a size of the file is written in the stylesheet, a text style's size and line and a length: in rem, the root's
// text size, which is the one its reader set, so the whole page grows with it; in the fewest decimals that write it
// exactly, a float of 64 bits. No size is written in pixels
const (
	remUnit          = "rem"
	shortestDecimals = -1
	sizeFloatBits    = 64
)

// The keys a text style's, a length's and a time's numbers are written under, as their tags say
const (
	sizeKey         = "size"
	lineKey         = "line"
	weightKey       = "weight"
	remKey          = "rem"
	cellsKey        = "cells"
	textShareKey    = "em"
	gridShareKey    = "fr"
	millisecondsKey = "milliseconds"
)

// How a length in cells is written in the stylesheet: in ch, a cell of the page's mono face, so a space inside a line
// stands on the face's own grid
const cellsValue = "%dch"

// How a length that is a share of its text's size is written in the stylesheet: in em, the size of the text it stands
// in, as code inside words set larger than its own
const textShareUnit = "em"

// How a share of the room a grid's columns leave is written in the stylesheet: in fr, in whole shares, as the columns
// of a project's page part it, three for its text and two for its side
const gridShareValue = "%dfr"

// How many units a length is written in: one, so the stylesheet never guesses which the file means
const oneUnit = 1

// How a time is written in the stylesheet: its milliseconds
const (
	millisecondUnit  = "ms"
	millisecondValue = "%d" + millisecondUnit
)

// What a text style's properties are named: the word type, the style's name, then what each sets
const (
	typePrefix   = "type_"
	sizeSuffix   = "_size"
	lineSuffix   = "_line"
	weightSuffix = "_weight"
)

// How a weight, a count and a layer are written in the stylesheet: a number, with no unit
const numberValue = "%d"

// What a layer's property is named: the word layer, then the layer's name, so a layer may share its name with the
// length of the part it lifts; and the place of the lowest layer, over the page's own
const (
	layerPrefix = "layer_"
	lowestPlace = 1
)

// What each of a text style's three properties is for, after what the style is for
const (
	sizeAbout   = "%s: its size"
	lineAbout   = "%s: its line's height"
	weightAbout = "%s: its weight"
)

// The faults of a number, a length, and a share of the screen
var (
	errNotWholeNumber    = errors.New("a number that is no whole number written in digits alone")
	errNotRemNumber      = errors.New("a number that is no number of rem written in digits")
	errNotPositive       = errors.New("a number that is not more than nothing")
	errUnitCount         = errors.New("a length written in no unit or in more than one")
	errTerminalUnit      = errors.New("a length for a terminal in a unit it does not lay out by")
	errShareBeyondScreen = errors.New("a share beyond the whole screen")
)

// The tags YAML gives a number written unquoted, in digits alone or with a fraction, and how a fault in a whole
// number and in a size names its place
const (
	integerTag  = "!!int"
	floatTag    = "!!float"
	numberFault = "%w: line %d: %q is no whole number written in digits alone, unquoted"
	sizeFault   = "%w: line %d: %q is no number of rem written in digits, unquoted and with no unit"
)

// typeToken is a text style as the file writes it: its name, what it is for, the face it is drawn in where that is not
// the page's first, its size and the height of its line in rem, and its weight. A number the file may leave out unseen
// is a pointer, so its absence is a fault.
type typeToken struct {
	Name   string       `yaml:"name"`
	About  string       `yaml:"about"`
	Face   string       `yaml:"face"`
	Size   *remSize     `yaml:"size"`
	Line   *remSize     `yaml:"line"`
	Weight *wholeNumber `yaml:"weight"`
}

// lengthToken is a length the page lays out by, as the file writes it: its name, what it is for, how long it is, in
// rem, in the face's cells, as a share of its text's size or as a share of the room a grid's columns leave, in one of
// them alone, and whether a terminal lays out by it too, in cells or in a grid's whole shares.
type lengthToken struct {
	Name      string       `yaml:"name"`
	About     string       `yaml:"about"`
	Rem       *remSize     `yaml:"rem"`
	Cells     *wholeNumber `yaml:"cells"`
	TextShare *remSize     `yaml:"em"`
	GridShare *wholeNumber `yaml:"fr"`
	Terminal  bool         `yaml:"terminal"`
}

// layerToken is a layer of what stands over the page, as the file writes it: its name and what stands on it. Its place
// among the layers, lowest first, is its height over the page.
type layerToken struct {
	Name  string `yaml:"name"`
	About string `yaml:"about"`
}

// timeToken is a time the page waits or moves by, as the file writes it: its name, what it is for, and how many
// milliseconds long it is.
type timeToken struct {
	Name         string       `yaml:"name"`
	About        string       `yaml:"about"`
	Milliseconds *wholeNumber `yaml:"milliseconds"`
}

// wholeNumber is a number of the file that counts whole things: cells, milliseconds, or a weight.
type wholeNumber uint

// remSize is a size of the file in rem, a fraction among them: a text style's size or line, or a length.
type remSize float64

// UnmarshalYAML reads a whole number written in decimal digits alone, unquoted: the YAML library would cut a
// fraction off unseen, and the stylesheet would draw a number the file never wrote. Its fault names the line;
// readTokens marks it as the tokens' own.
func (number *wholeNumber) UnmarshalYAML(node *yaml.Node) error {
	parsed, err := strconv.ParseUint(node.Value, decimal, strconv.IntSize)
	if node.Tag != integerTag || err != nil {
		return fmt.Errorf(numberFault, errNotWholeNumber, node.Line, node.Value)
	}
	*number = wholeNumber(parsed)
	return nil
}

// UnmarshalYAML reads a size written as a number, unquoted, its unit left to the stylesheet: a string would let a
// unit in, and a number with no end or none at all draws nothing, which YAML lets through only under a tag written
// out, `!!float inf`. Its fault names the line; readTokens marks it as the tokens' own.
func (size *remSize) UnmarshalYAML(node *yaml.Node) error {
	parsed, err := strconv.ParseFloat(node.Value, sizeFloatBits)
	if (node.Tag != integerTag && node.Tag != floatTag) || err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return fmt.Errorf(sizeFault, errNotRemNumber, node.Line, node.Value)
	}
	*size = remSize(parsed)
	return nil
}

// stylesheetValue is a size as the stylesheet writes it: in rem, in the fewest decimals that write it exactly.
func (size remSize) stylesheetValue() string {
	return strconv.FormatFloat(float64(size), 'f', shortestDecimals, sizeFloatBits) + remUnit
}

// styleProperty is one of the properties a text style is written as: its token's name, what it is for, and its
// value as the stylesheet writes it.
type styleProperty struct {
	name  string
	about string
	value string
}

// properties are the three properties a text style is written as, its size, its line's height and its weight: the
// reader claims their names and the writer writes them, from this one list.
func (style readType) properties() []styleProperty {
	property := typePrefix + style.name
	return []styleProperty{
		{name: property + sizeSuffix, about: fmt.Sprintf(sizeAbout, style.about), value: style.size.stylesheetValue()},
		{name: property + lineSuffix, about: fmt.Sprintf(lineAbout, style.about), value: style.line.stylesheetValue()},
		{name: property + weightSuffix, about: fmt.Sprintf(weightAbout, style.about), value: fmt.Sprintf(numberValue, style.weight)},
	}
}

// pageTokens are the tokens the page reads but its colours, read: the colours it mixes, the blends it alone lays, its
// faces, its text styles, its lengths, its times, the shares of the screen's height its script measures by, its counts,
// and its layers.
type pageTokens struct {
	mixes        []readMix
	blends       []readPageBlend
	faces        []readFace
	types        []readType
	lengths      []readLength
	times        []readTime
	screenShares []readScreenShare
	counts       []readCount
	layers       []readLayer
}

// readType is a text style read, the name of the face it is drawn in, its numbers each there and each one a face can
// be drawn at.
type readType struct {
	name   string
	about  string
	face   string
	size   remSize
	line   remSize
	weight wholeNumber
}

// readLength is a length read, in any unit the file writes one in, and the cells or the shares of a grid's room a
// terminal lays out by it in, none where the page alone does.
type readLength struct {
	name          string
	about         string
	value         lengthValue
	terminalCells cellCount
	terminalShare gridShare
}

// lengthValue is a length in one of the units the file writes one in, each written in the stylesheet its own way.
//
//sumtype:decl
type lengthValue interface {
	stylesheetValue() string
}

// cellCount is a length in whole cells of the page's mono face.
type cellCount uint

// stylesheetValue is a length in cells as the stylesheet writes it: in ch.
func (cells cellCount) stylesheetValue() string {
	return fmt.Sprintf(cellsValue, cells)
}

// textShare is a length that is a share of the size of the text it stands in.
type textShare float64

// stylesheetValue is a share of a text's size as the stylesheet writes it: in em, in the fewest decimals that write it
// exactly.
func (share textShare) stylesheetValue() string {
	return strconv.FormatFloat(float64(share), 'f', shortestDecimals, sizeFloatBits) + textShareUnit
}

// gridShare is a length that is a share of the room a grid's columns leave, in whole shares.
type gridShare uint

// stylesheetValue is a share of a grid's room as the stylesheet writes it: in fr.
func (share gridShare) stylesheetValue() string {
	return fmt.Sprintf(gridShareValue, share)
}

// readTime is a time read, in milliseconds.
type readTime struct {
	name         string
	about        string
	milliseconds wholeNumber
}

// readLayer is a layer read: its property's name, what stands on it, and its place among the layers, the lowest
// first, over the page's own.
type readLayer struct {
	name  string
	about string
	place int
}

// readPageTokens reads the faces, the text styles, the lengths, the times, the shares of the screen's height, the
// counts and the layers of the file beside the mixes of its colours and the blends the page alone lays, read with the
// colours, each a name of its own beside every property named already.
func readPageTokens(written tokensFile, mixes []readMix, blends []readPageBlend, named map[string]bool) (pageTokens, error) {
	faces, err := readFaces(written.Faces, named)
	if err != nil {
		return pageTokens{}, err
	}
	types, err := readEach(written.Type, named, func(token typeToken, named map[string]bool) (readType, error) {
		return readTypeToken(token, faces, named)
	})
	if err != nil {
		return pageTokens{}, err
	}
	if err := checkFaceCuts(faces, types); err != nil {
		return pageTokens{}, err
	}
	lengths, err := readEach(written.Lengths, named, readLengthToken)
	if err != nil {
		return pageTokens{}, err
	}
	times, err := readEach(written.Times, named, readTimeToken)
	if err != nil {
		return pageTokens{}, err
	}
	screenShares, err := readEach(written.ScreenShares, named, readScreenShareToken)
	if err != nil {
		return pageTokens{}, err
	}
	counts, err := readEach(written.Counts, named, readCountToken)
	if err != nil {
		return pageTokens{}, err
	}
	layers, err := readLayerTokens(written.Layers, named)
	if err != nil {
		return pageTokens{}, err
	}
	return pageTokens{
		mixes: mixes, blends: blends, faces: faces, types: types, lengths: lengths, times: times, screenShares: screenShares,
		counts: counts, layers: layers,
	}, nil
}

// readLayerTokens reads the layers, each in its place, the lowest first; a layer's property is named by the word layer
// and its name, which no other property may hold.
func readLayerTokens(written []layerToken, named map[string]bool) ([]readLayer, error) {
	layers := make([]readLayer, 0, len(written))
	for index, token := range written {
		if err := checkName(token.Name, token.About); err != nil {
			return nil, err
		}
		layer := readLayer{name: layerPrefix + token.Name, about: token.About, place: lowestPlace + index}
		if err := claim(layer.name, named); err != nil {
			return nil, err
		}
		layers = append(layers, layer)
	}
	return layers, nil
}

// readTypeToken reads a text style, drawn in one of the faces, each of its three properties a name of its own.
func readTypeToken(token typeToken, faces []readFace, named map[string]bool) (readType, error) {
	if err := checkName(token.Name, token.About); err != nil {
		return readType{}, err
	}
	face, err := faceOf(faces, token.Face, token.Name)
	if err != nil {
		return readType{}, err
	}
	size, err := counted(token.Size, token.Name, sizeKey)
	if err != nil {
		return readType{}, err
	}
	line, err := counted(token.Line, token.Name, lineKey)
	if err != nil {
		return readType{}, err
	}
	weight, err := required(token.Weight, token.Name, weightKey)
	if err != nil {
		return readType{}, err
	}
	if err := checkWeight(weight, token.Name); err != nil {
		return readType{}, err
	}
	style := readType{name: token.Name, about: token.About, face: face.name, size: size, line: line, weight: weight}
	for _, property := range style.properties() {
		if err := claim(property.name, named); err != nil {
			return readType{}, err
		}
	}
	return style, nil
}

// readLengthToken reads a length, more than nothing long, in rem, in cells, in em or in fr: one of them, since a
// length written in two would leave the stylesheet to guess which the file means; and in cells or in fr where a
// terminal lays out by it, since a terminal has no other unit.
func readLengthToken(token lengthToken, named map[string]bool) (readLength, error) {
	if err := checkToken(token.Name, token.About, named); err != nil {
		return readLength{}, err
	}
	written := 0
	for _, unit := range []bool{token.Rem != nil, token.Cells != nil, token.TextShare != nil, token.GridShare != nil} {
		if unit {
			written++
		}
	}
	if written != oneUnit {
		return readLength{}, fmt.Errorf("%w: %w: %q has %d of %s, %s, %s and %s, where it takes one",
			errTokens, errUnitCount, token.Name, written, remKey, cellsKey, textShareKey, gridShareKey)
	}
	if token.Terminal && token.Cells == nil && token.GridShare == nil {
		return readLength{}, fmt.Errorf("%w: %w: %q is for a terminal, which lays out in cells and in shares of a grid alone", errTokens, errTerminalUnit, token.Name)
	}
	return readLengthValue(token)
}

// readLengthValue reads the one unit a length is written in, and the cells or the shares of a grid a terminal lays out
// by it in where it does.
func readLengthValue(token lengthToken) (readLength, error) {
	read := readLength{name: token.Name, about: token.About, value: nil, terminalCells: 0, terminalShare: 0}
	var err error
	switch {
	case token.Rem != nil:
		read.value, err = counted(token.Rem, token.Name, remKey)
	case token.Cells != nil:
		var cells wholeNumber
		cells, err = counted(token.Cells, token.Name, cellsKey)
		read.value = cellCount(cells)
		if token.Terminal {
			read.terminalCells = cellCount(cells)
		}
	case token.TextShare != nil:
		var share remSize
		share, err = counted(token.TextShare, token.Name, textShareKey)
		read.value = textShare(share)
	default:
		var shares wholeNumber
		shares, err = counted(token.GridShare, token.Name, gridShareKey)
		read.value = gridShare(shares)
		if token.Terminal {
			read.terminalShare = gridShare(shares)
		}
	}
	return read, err
}

// readTimeToken reads a time, more than no milliseconds long.
func readTimeToken(token timeToken, named map[string]bool) (readTime, error) {
	if err := checkToken(token.Name, token.About, named); err != nil {
		return readTime{}, err
	}
	milliseconds, err := counted(token.Milliseconds, token.Name, millisecondsKey)
	if err != nil {
		return readTime{}, err
	}
	return readTime{name: token.Name, about: token.About, milliseconds: milliseconds}, nil
}

// counted is a number the file must write, a size or milliseconds, more than none.
func counted[Number remSize | wholeNumber](written *Number, token, key string) (Number, error) {
	value, err := required(written, token, key)
	if err != nil {
		return 0, err
	}
	if value <= 0 {
		return 0, fmt.Errorf("%w: %w: %q has the %s %v, which is not more than nothing", errTokens, errNotPositive, token, key, value)
	}
	return value, nil
}
