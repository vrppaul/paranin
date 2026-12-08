package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"go.yaml.in/yaml/v3"
)

// A size (a text style's size and line, or a length) is written in rem, the root's text size, which its reader set, so
// the whole page grows with it; in the fewest decimals that write it exactly, from a float of 64 bits. No size is in
// pixels.
const (
	remUnit          = "rem"
	shortestDecimals = -1
	sizeFloatBits    = 64
)

// The keys a text style's, a length's and a time's numbers are written under.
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

// cellsValue writes a length in cells in ch, a cell of the page's mono face, so a space inside a line stands on the
// face's own grid.
const cellsValue = "%dch"

// textShareUnit writes a share of the text's size in em, so code inside larger words scales with them.
const textShareUnit = "em"

// gridShareValue writes a share of a grid's room in fr, in whole shares: a project's page gives three to its text and
// two to its side.
const gridShareValue = "%dfr"

// oneUnit is how many units a length is written in, so the stylesheet never guesses which the file means.
const oneUnit = 1

// A time is written in milliseconds.
const (
	millisecondUnit  = "ms"
	millisecondValue = "%d" + millisecondUnit
)

// A text style's properties are named by the word type, the style's name, then what each sets.
const (
	typePrefix   = "type_"
	sizeSuffix   = "_size"
	lineSuffix   = "_line"
	weightSuffix = "_weight"
)

// numberValue writes a weight, a count and a layer as a number with no unit.
const numberValue = "%d"

// A layer's property is named by the word layer and the layer's name, so a layer may share its name with the length
// of the part it lifts; lowestPlace is the place of the lowest layer, over the page's own.
const (
	layerPrefix = "layer_"
	lowestPlace = 1
)

// What each of a text style's three properties is for, after what the style is for.
const (
	sizeAbout   = "%s: its size"
	lineAbout   = "%s: its line's height"
	weightAbout = "%s: its weight"
)

// The faults of a number, a length and a share of the screen.
var (
	errNotWholeNumber    = errors.New("a number that is no whole number written in digits alone")
	errNotRemNumber      = errors.New("a number that is no number of rem written in digits")
	errNotPositive       = errors.New("a number that is not more than nothing")
	errUnitCount         = errors.New("a length written in no unit or in more than one")
	errTerminalUnit      = errors.New("a length for a terminal in a unit it does not lay out by")
	errShareBeyondScreen = errors.New("a share beyond the whole screen")
)

// The YAML tags of an unquoted number, whole or with a fraction, and how a fault in a whole number or a size names its
// place.
const (
	integerTag  = "!!int"
	floatTag    = "!!float"
	numberFault = "%w: line %d: %q is no whole number written in digits alone, unquoted"
	sizeFault   = "%w: line %d: %q is no number of rem written in digits, unquoted and with no unit"
)

// typeToken is a text style as the file writes it, in the face it names or the page's first. A number the file may
// leave out is a pointer, so its absence is a fault.
type typeToken struct {
	Name   string       `yaml:"name"`
	About  string       `yaml:"about"`
	Face   string       `yaml:"face"`
	Size   *remSize     `yaml:"size"`
	Line   *remSize     `yaml:"line"`
	Weight *wholeNumber `yaml:"weight"`
}

// lengthToken is a length as the file writes it, in one unit alone: rem, the face's cells, a share of the text's size
// or a share of a grid's room. It may say that a terminal lays out by it too, in cells or whole grid shares.
type lengthToken struct {
	Name      string       `yaml:"name"`
	About     string       `yaml:"about"`
	Rem       *remSize     `yaml:"rem"`
	Cells     *wholeNumber `yaml:"cells"`
	TextShare *remSize     `yaml:"em"`
	GridShare *wholeNumber `yaml:"fr"`
	Terminal  bool         `yaml:"terminal"`
	// DrawnIn is the text style a drawing set in it lays out by the length in, in that style's ems; none where no
	// drawing does
	DrawnIn string `yaml:"drawn_in"`
	// CellsIn is the text style a drawing counts the length in whole cells of the page's first face at, rounded down;
	// none where no drawing does
	CellsIn string `yaml:"cells_in"`
}

// layerToken is a layer over the page as the file writes it. Its place among the layers, lowest first, is its height.
type layerToken struct {
	Name  string `yaml:"name"`
	About string `yaml:"about"`
}

// timeToken is a time the page waits or moves by, in milliseconds, as the file writes it.
type timeToken struct {
	Name         string       `yaml:"name"`
	About        string       `yaml:"about"`
	Milliseconds *wholeNumber `yaml:"milliseconds"`
}

// wholeNumber is a number of whole things: cells, milliseconds or a weight.
type wholeNumber uint

// remSize is a size in rem, possibly fractional: a text style's size or line, or a length.
type remSize float64

// UnmarshalYAML reads an unquoted whole number in decimal digits; the YAML library would silently cut a fraction, and
// the stylesheet would draw a number the file never wrote. Its fault names the line; readTokens marks it as the
// tokens' own.
func (number *wholeNumber) UnmarshalYAML(node *yaml.Node) error {
	parsed, err := strconv.ParseUint(node.Value, decimal, strconv.IntSize)
	if node.Tag != integerTag || err != nil {
		return fmt.Errorf(numberFault, errNotWholeNumber, node.Line, node.Value)
	}
	*number = wholeNumber(parsed)
	return nil
}

// UnmarshalYAML reads an unquoted number, its unit left to the stylesheet: a string would let a unit in, and an
// infinite or missing number draws nothing, which YAML lets through only under an explicit tag such as `!!float inf`.
// Its fault names the line; readTokens marks it as the tokens' own.
func (size *remSize) UnmarshalYAML(node *yaml.Node) error {
	parsed, err := strconv.ParseFloat(node.Value, sizeFloatBits)
	if (node.Tag != integerTag && node.Tag != floatTag) || err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return fmt.Errorf(sizeFault, errNotRemNumber, node.Line, node.Value)
	}
	*size = remSize(parsed)
	return nil
}

// stylesheetValue writes the size in rem, in the fewest decimals that write it exactly.
func (size remSize) stylesheetValue() string {
	return strconv.FormatFloat(float64(size), 'f', shortestDecimals, sizeFloatBits) + remUnit
}

// styleProperty is one property of a text style: its token name, what it is for and its stylesheet value.
type styleProperty struct {
	name  string
	about string
	value string
}

// properties returns a text style's three properties (size, line height, weight); the reader claims their names and
// the writer writes them, from this one list.
func (style readType) properties() []styleProperty {
	property := typePrefix + style.name
	return []styleProperty{
		{name: property + sizeSuffix, about: fmt.Sprintf(sizeAbout, style.about), value: style.size.stylesheetValue()},
		{name: property + lineSuffix, about: fmt.Sprintf(lineAbout, style.about), value: style.line.stylesheetValue()},
		{name: property + weightSuffix, about: fmt.Sprintf(weightAbout, style.about), value: fmt.Sprintf(numberValue, style.weight)},
	}
}

// pageTokens are the tokens the page reads besides its colours.
type pageTokens struct {
	colours      []readPageColour
	mixes        []readMix
	blends       []readLaidBlend
	faces        []readFace
	types        []readType
	lengths      []readLength
	times        []readTime
	screenShares []readScreenShare
	drawingCells []readDrawingCell
	rooms        []readRoom
	counts       []readCount
	layers       []readLayer
}

// readType is a text style read, with the name of its face; its numbers are all present and each one a face can be
// drawn at.
type readType struct {
	name   string
	about  string
	face   string
	size   remSize
	line   remSize
	weight wholeNumber
}

// readLength is a length read in the unit the file gives, with the cells or grid shares a terminal lays out by it in,
// if it does.
type readLength struct {
	name          string
	about         string
	value         lengthValue
	terminalCells cellCount
	terminalShare gridShare
	// drawnIn is the text style a drawing lays out by the length in, and drawnInSize its size; none and 0 where none
	drawnIn     string
	drawnInSize remSize
	// cellsIn is the text style a drawing counts the length in whole cells of the first face at, and cellsInSize its
	// size; none and 0 where none
	cellsIn     string
	cellsInSize remSize
}

// lengthValue is a length in one of the file's units, each written its own way in the stylesheet.
//
//sumtype:decl
type lengthValue interface {
	stylesheetValue() string
}

// cellCount is a length in whole cells of the page's mono face.
type cellCount uint

// stylesheetValue writes the length in ch.
func (cells cellCount) stylesheetValue() string {
	return fmt.Sprintf(cellsValue, cells)
}

// textShare is a length that is a share of the size of the text it stands in.
type textShare float64

// stylesheetValue writes the share in em, in the fewest decimals that write it exactly.
func (share textShare) stylesheetValue() string {
	return strconv.FormatFloat(float64(share), 'f', shortestDecimals, sizeFloatBits) + textShareUnit
}

// gridShare is a length that is a share of the room a grid's columns leave, in whole shares.
type gridShare uint

// stylesheetValue writes the share in fr.
func (share gridShare) stylesheetValue() string {
	return fmt.Sprintf(gridShareValue, share)
}

// readTime is a time read, in milliseconds.
type readTime struct {
	name         string
	about        string
	milliseconds wholeNumber
}

// readLayer is a layer read, with its place among the layers, lowest first, over the page's own.
type readLayer struct {
	name  string
	about string
	place int
}

// readPageTokens reads the page's tokens besides the colours a terminal draws, each named differently from every
// property named already; the page's colours, mixes and blends, read before, it hands on.
func readPageTokens(written tokensFile, colours []readPageColour, mixes []readMix, blends []readLaidBlend, named map[string]bool) (pageTokens, error) {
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
	lengths, err := readEach(written.Lengths, named, func(token lengthToken, named map[string]bool) (readLength, error) {
		return readLengthToken(token, types, named)
	})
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
	drawingCells, err := readEach(written.DrawingCells, named, readDrawingCellToken)
	if err != nil {
		return pageTokens{}, err
	}
	rooms, err := readEach(written.Rooms, named, func(token roomToken, named map[string]bool) (readRoom, error) {
		return readRoomToken(token, lengths, types, named)
	})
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
		colours: colours, mixes: mixes, blends: blends, faces: faces, types: types, lengths: lengths, times: times,
		screenShares: screenShares,
		drawingCells: drawingCells, rooms: rooms, counts: counts, layers: layers,
	}, nil
}

// readLayerTokens reads the layers, lowest first; a layer's property is the word layer and its name, which no other
// property may have.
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

// readTypeToken reads a text style, drawn in one of the faces, each of its three properties named.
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

// readLengthToken reads a length above 0 in exactly one of rem, cells, em or fr: two would leave the stylesheet to
// guess which the file means. A length a terminal lays out by must be in cells or fr, the only units it has; one a
// drawing lays out by in a text style's ems, in rem, and the style one of the file's.
func readLengthToken(token lengthToken, types []readType, named map[string]bool) (readLength, error) {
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
	drawnInSize, err := readStyleSize(token, token.DrawnIn, types)
	if err != nil {
		return readLength{}, err
	}
	cellsInSize, err := readStyleSize(token, token.CellsIn, types)
	if err != nil {
		return readLength{}, err
	}
	read, err := readLengthValue(token)
	read.drawnIn, read.drawnInSize, read.cellsIn, read.cellsInSize = token.DrawnIn, drawnInSize, token.CellsIn, cellsInSize
	return read, err
}

// readLengthValue reads the one unit a length is written in, and its cells or grid shares for a terminal.
func readLengthValue(token lengthToken) (readLength, error) {
	read := readLength{
		name: token.Name, about: token.About, value: nil, terminalCells: 0, terminalShare: 0,
		drawnIn: "", drawnInSize: 0, cellsIn: "", cellsInSize: 0,
	}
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

// readTimeToken reads a time of more than 0 milliseconds.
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

// counted returns a number the file must write, a size or milliseconds, above 0.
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
