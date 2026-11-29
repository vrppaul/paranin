package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// How a colour is written in the file: a hash, then two hexadecimal digits for each of red, green and blue
const (
	colourMark   = "#"
	channelCount = 3
	redChannel   = 0
	greenChannel = 1
	blueChannel  = 2
	opaque       = math.MaxUint8
)

// The strength of a blend that lays its colour over the page whole
const strengthOfWhole = 1

// The basic colours a terminal of sixteen names, and the word for the terminal's own colour
const (
	basicColours = 16
	ownWord      = "own"
	// a basic colour is written in decimal, and read into a byte
	decimal   = 10
	basicBits = 8
	// the keys a basic colour, a blend's strength in each theme and its lean are written under, as their tags say
	basicKey = "basic"
	lightKey = "light"
	darkKey  = "dark"
	leanKey  = "indexed_lean"
	// ownBasic is the terminal's own colour: a number no colour of sixteen has; the generated file names it
	ownBasic = math.MaxUint8
)

// The faults a file of tokens can hold
var (
	errTokens  = errors.New("the tokens have a fault")
	errMissing = errors.New("a key the file must write is left out")

	errMisshapen      = errors.New("a key the file has no place for, or a value of the wrong shape")
	errBasicUnknown   = errors.New("a basic colour that is neither the terminal's own nor one of sixteen")
	errNotColour      = errors.New("a value that is no colour written #rrggbb")
	errUnknownHue     = errors.New("a colour written as a hue its theme does not name")
	errUnknownColour  = errors.New("a blend or a mix of a colour the file does not name")
	errStrengthBeyond = errors.New("a strength beyond the whole")
	errBadName        = errors.New("a name that is no words parted by underscores")
	errNamedTwice     = errors.New("a name given to two properties")
	errNoAbout        = errors.New("a token that says nothing of what it is for")
)

// tokensFile is the file as it is written.
type tokensFile struct {
	Hues         themedValue[map[string]string] `yaml:"hues"`
	Background   backgroundToken                `yaml:"background"`
	Colours      []colourToken                  `yaml:"colours"`
	Blends       []blendToken                   `yaml:"blends"`
	PageBlends   []pageBlendToken               `yaml:"page_blends"`
	Mixes        []mixToken                     `yaml:"mixes"`
	Faces        []faceToken                    `yaml:"faces"`
	Type         []typeToken                    `yaml:"type"`
	Lengths      []lengthToken                  `yaml:"lengths"`
	Times        []timeToken                    `yaml:"times"`
	ScreenShares []screenShareToken             `yaml:"screen_shares"`
	Counts       []countToken                   `yaml:"counts"`
	Layers       []layerToken                   `yaml:"layers"`
}

// themedValue is one value in each theme.
type themedValue[Value any] struct {
	Light Value `yaml:"light"`
	Dark  Value `yaml:"dark"`
}

// hues are the palette's colours by name in each theme, which the colours that play them refer to by name.
type hues = themedValue[map[string]color.RGBA]

// backgroundToken is the page's own colour as the file writes it: what it is for, and its value in each theme.
type backgroundToken struct {
	About string `yaml:"about"`
	Light string `yaml:"light"`
	Dark  string `yaml:"dark"`
}

// colourToken is a colour as the file writes it: its name, what it is for, its value in each theme, and the
// basic colour it falls back to. A value the file may leave out unseen is a pointer, so its absence is a fault.
type colourToken struct {
	Name          string         `yaml:"name"`
	About         string         `yaml:"about"`
	Light         string         `yaml:"light"`
	Dark          string         `yaml:"dark"`
	Basic         *basicValue    `yaml:"basic"`
	LeastContrast *contrastToken `yaml:"least_contrast"`
}

// blendToken is a blend as the file writes it: the colour it lays over the page, its strength in each theme, the
// basic colour it falls back to, and how far it leans toward its colour for 256 colours.
type blendToken struct {
	pageBlendToken `yaml:",inline"`
	Basic          *basicValue `yaml:"basic"`
	IndexedLean    *float64    `yaml:"indexed_lean"`
}

// pageBlendToken is a blend the page alone lays, as the file writes it: the colour it lays over the page and its
// strength in each theme; no terminal draws it, so it falls back to no basic colour and leans toward none. A blend a
// terminal draws too is one with those.
type pageBlendToken struct {
	Name  string   `yaml:"name"`
	About string   `yaml:"about"`
	Over  string   `yaml:"over"`
	Light *float64 `yaml:"light"`
	Dark  *float64 `yaml:"dark"`
}

// basicValue is one of a terminal's sixteen colours, or ownBasic.
type basicValue uint8

// UnmarshalYAML reads a basic colour: a number below sixteen, or the word for the terminal's own. Its fault names
// the line; readTokens marks it as the tokens' own.
func (basic *basicValue) UnmarshalYAML(node *yaml.Node) error {
	if node.Value == ownWord {
		*basic = ownBasic
		return nil
	}
	number, err := strconv.ParseUint(node.Value, decimal, basicBits)
	if err != nil || number >= basicColours {
		return fmt.Errorf("%w: line %d: basic %q is neither %s nor a colour of 0 to %d", errBasicUnknown, node.Line, node.Value, ownWord, basicColours-1)
	}
	*basic = basicValue(number)
	return nil
}

// tokens are the tokens of the file read: every value there, each a colour, a strength, a family or a number, every
// property a name of its own, every blend over a colour the file names.
type tokens struct {
	background      themedValue[color.RGBA]
	backgroundAbout string
	colours         []readColour
	blends          []readBlend
	page            pageTokens
}

// readColour is a colour of the file with its values read.
type readColour struct {
	name   string
	about  string
	values themedValue[color.RGBA]
	basic  basicValue
	// the least contrast it needs over grounds, none where it need not read
	leastContrast *leastContrast
}

// readBlend is a blend of the file with its colour found and its strengths read.
type readBlend struct {
	readPageBlend
	basic       basicValue
	indexedLean float64
}

// readPageBlend is a blend the page alone lays, with its colour found and its strengths read; a blend a terminal
// draws too, its basic colour and its lean beside it.
type readPageBlend struct {
	name      string
	about     string
	over      themedValue[color.RGBA]
	strengths themedValue[float64]
}

// decodeTokens decodes the file into what it is written as, refusing a key it has no place for; a fault of the
// file's shape is of the kind errMisshapen.
func decodeTokens(data []byte) (tokensFile, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	var written tokensFile
	err := decoder.Decode(&written)
	if _, isMisshapen := errors.AsType[*yaml.TypeError](err); isMisshapen {
		return tokensFile{}, fmt.Errorf("%w: %w: %w", errTokens, errMisshapen, err)
	}
	if err != nil {
		return tokensFile{}, fmt.Errorf("%w: %w", errTokens, err)
	}
	return written, nil
}

// readTokens reads the file strictly: a key it has no place for or one it leaves out, a value that is no colour,
// a strength beyond the whole, a weight no face has, a size that is no number of rem, a name that is no word or written
// twice, and a blend or a mix of a colour the file does not name are each a fault.
func readTokens(data []byte) (tokens, error) {
	written, err := decodeTokens(data)
	if err != nil {
		return tokens{}, err
	}
	known, err := readHues(written.Hues)
	if err != nil {
		return tokens{}, err
	}
	named := map[string]bool{}
	background, err := readBackground(written.Background, known, named)
	if err != nil {
		return tokens{}, err
	}
	colours, err := readEach(written.Colours, named, func(token colourToken, named map[string]bool) (readColour, error) {
		return readColourToken(token, known, named)
	})
	if err != nil {
		return tokens{}, err
	}
	mixes, err := readEach(written.Mixes, named, func(token mixToken, named map[string]bool) (readMix, error) {
		return readMixToken(token, colours, named)
	})
	if err != nil {
		return tokens{}, err
	}
	if err := checkContrasts(contrastedOf(colours, mixes), background); err != nil {
		return tokens{}, err
	}
	blends, err := readEach(written.Blends, named, func(token blendToken, named map[string]bool) (readBlend, error) {
		return readBlendToken(token, colours, named)
	})
	if err != nil {
		return tokens{}, err
	}
	pageBlends, err := readEach(written.PageBlends, named, func(token pageBlendToken, named map[string]bool) (readPageBlend, error) {
		return readPageBlendToken(token, colours, named)
	})
	if err != nil {
		return tokens{}, err
	}
	page, err := readPageTokens(written, mixes, pageBlends, named)
	if err != nil {
		return tokens{}, err
	}
	return tokens{background: background, backgroundAbout: written.Background.About, colours: colours, blends: blends, page: page}, nil
}

// readEach reads tokens of one kind in their order, each by the reader of its kind; nothing past the first fault.
func readEach[Token, Read any](written []Token, named map[string]bool, read func(Token, map[string]bool) (Read, error)) ([]Read, error) {
	all := make([]Read, 0, len(written))
	for _, token := range written {
		one, err := read(token, named)
		if err != nil {
			return nil, err
		}
		all = append(all, one)
	}
	return all, nil
}

// readBackground reads the page's own colour, which must say what it is for, and claims its name, so no other token
// is written as the same property.
func readBackground(token backgroundToken, known hues, named map[string]bool) (themedValue[color.RGBA], error) {
	background, err := themedColour(token.Light, token.Dark, known)
	if err != nil {
		return themedValue[color.RGBA]{}, fmt.Errorf("background: %w", err)
	}
	if token.About == "" {
		return themedValue[color.RGBA]{}, fmt.Errorf("%w: %w: the background says nothing of what it is for", errTokens, errNoAbout)
	}
	return background, claim(backgroundName, named)
}

func readColourToken(token colourToken, known hues, named map[string]bool) (readColour, error) {
	if err := checkToken(token.Name, token.About, named); err != nil {
		return readColour{}, err
	}
	values, err := themedColour(token.Light, token.Dark, known)
	if err != nil {
		return readColour{}, fmt.Errorf("colour %q: %w", token.Name, err)
	}
	basic, err := required(token.Basic, token.Name, basicKey)
	if err != nil {
		return readColour{}, err
	}
	least, err := readLeastContrast(token.Name, token.LeastContrast)
	if err != nil {
		return readColour{}, err
	}
	return readColour{name: token.Name, about: token.About, values: values, basic: basic, leastContrast: least}, nil
}

// readBlendToken reads a blend a terminal draws too: as the page's alone, then the basic colour and the lean a terminal
// needs.
func readBlendToken(token blendToken, colours []readColour, named map[string]bool) (readBlend, error) {
	laid, laidErr := readPageBlendToken(token.pageBlendToken, colours, named)
	lean, leanErr := strength(token.IndexedLean, token.Name, leanKey)
	basic, basicErr := required(token.Basic, token.Name, basicKey)
	if err := errors.Join(laidErr, leanErr, basicErr); err != nil {
		return readBlend{}, err
	}
	return readBlend{readPageBlend: laid, basic: basic, indexedLean: lean}, nil
}

// readPageBlendToken reads a blend the page alone lays: its name and what it is for, the colour it lays and its
// strength in each theme.
func readPageBlendToken(token pageBlendToken, colours []readColour, named map[string]bool) (readPageBlend, error) {
	if err := checkToken(token.Name, token.About, named); err != nil {
		return readPageBlend{}, err
	}
	over, overErr := namedColour(colours, token.Over, token.Name)
	light, lightErr := strength(token.Light, token.Name, lightKey)
	dark, darkErr := strength(token.Dark, token.Name, darkKey)
	if err := errors.Join(overErr, lightErr, darkErr); err != nil {
		return readPageBlend{}, err
	}
	return readPageBlend{name: token.Name, about: token.About, over: over, strengths: themedValue[float64]{Light: light, Dark: dark}}, nil
}

// namedColour is the values of the colour of a name a blend lays or a mix takes, or a fault where the file has no
// colour of that name.
func namedColour(colours []readColour, name, taker string) (themedValue[color.RGBA], error) {
	found := slices.IndexFunc(colours, func(known readColour) bool { return known.name == name })
	if found < 0 {
		return themedValue[color.RGBA]{}, fmt.Errorf("%w: %w: %q takes %q, which is no colour of the file", errTokens, errUnknownColour, taker, name)
	}
	return colours[found].values, nil
}

// checkToken refuses a token whose name is no word, or words parted by underscores, or is a property the file has
// named already, and one that says nothing of what it is for; it claims the name as the property it is written as.
func checkToken(name, about string, named map[string]bool) error {
	if err := checkName(name, about); err != nil {
		return err
	}
	return claim(name, named)
}

// checkName refuses a name that is no word, or words parted by underscores, and a token that says nothing of what
// it is for.
func checkName(name, about string) error {
	if !isTokenName(name) {
		return fmt.Errorf("%w: %w: %q is no name of small words and numbers parted by underscores", errTokens, errBadName, name)
	}
	if about == "" {
		return fmt.Errorf("%w: %w: %q says nothing of what it is for", errTokens, errNoAbout, name)
	}
	return nil
}

// claim marks a property's name as given, and refuses one given already: every token of the file is written as
// properties of one stylesheet, so no two may share a name.
func claim(property string, named map[string]bool) error {
	if named[property] {
		return fmt.Errorf("%w: %w: %q is named twice", errTokens, errNamedTwice, property)
	}
	named[property] = true
	return nil
}

// isTokenName is whether a name is small words parted by underscores, a number among them: on_accent, row_2.
func isTokenName(name string) bool {
	for word := range strings.SplitSeq(name, wordSeparator) {
		if word == "" || strings.ContainsFunc(word, isNoNameLetter) {
			return false
		}
	}
	return true
}

// isNoNameLetter is whether a letter has no place in a token's name: anything but a small letter or a digit.
func isNoNameLetter(letter rune) bool {
	return (letter < 'a' || letter > 'z') && (letter < '0' || letter > '9')
}

// required is a value the file must write, or a fault naming the token and the key it left out.
func required[Value any](written *Value, token, key string) (Value, error) {
	if written == nil {
		var none Value
		return none, fmt.Errorf("%w: %w: %q has no %s", errTokens, errMissing, token, key)
	}
	return *written, nil
}

// strength is a strength the file must write, from nothing to the whole.
func strength(written *float64, token, key string) (float64, error) {
	value, err := required(written, token, key)
	if err != nil {
		return 0, err
	}
	if value < 0 || value > strengthOfWhole {
		return 0, fmt.Errorf("%w: %w: %q has the %s %v, beyond 0 to 1", errTokens, errStrengthBeyond, token, key, value)
	}
	return value, nil
}

// readHues reads the palette's hues of each theme, each written #rrggbb.
func readHues(written themedValue[map[string]string]) (hues, error) {
	light, err := readThemeHues(written.Light)
	if err != nil {
		return hues{}, fmt.Errorf("the light hues: %w", err)
	}
	dark, err := readThemeHues(written.Dark)
	if err != nil {
		return hues{}, fmt.Errorf("the dark hues: %w", err)
	}
	return hues{Light: light, Dark: dark}, nil
}

// readThemeHues reads one theme's hues: each a name of small words and a colour written #rrggbb.
func readThemeHues(written map[string]string) (map[string]color.RGBA, error) {
	read := make(map[string]color.RGBA, len(written))
	for name, value := range written {
		if !isTokenName(name) {
			return nil, fmt.Errorf("%w: %w: the hue %q is no name of small words and numbers parted by underscores", errTokens, errBadName, name)
		}
		colour, err := parseColour(value)
		if err != nil {
			return nil, fmt.Errorf("hue %q: %w", name, err)
		}
		read[name] = colour
	}
	return read, nil
}

// themedColour is a colour's value in each theme, each written #rrggbb or as the name of one of the theme's hues.
func themedColour(light, dark string, known hues) (themedValue[color.RGBA], error) {
	lightColour, err := resolveColour(light, known.Light)
	if err != nil {
		return themedValue[color.RGBA]{}, err
	}
	darkColour, err := resolveColour(dark, known.Dark)
	if err != nil {
		return themedValue[color.RGBA]{}, err
	}
	return themedValue[color.RGBA]{Light: lightColour, Dark: darkColour}, nil
}

// resolveColour reads a colour written #rrggbb, or as the name of one of a theme's hues.
func resolveColour(written string, themeHues map[string]color.RGBA) (color.RGBA, error) {
	if strings.HasPrefix(written, colourMark) {
		return parseColour(written)
	}
	hue, found := themeHues[written]
	if !found {
		return color.RGBA{}, fmt.Errorf("%w: %w: %q is neither #rrggbb nor a hue its theme names", errTokens, errUnknownHue, written)
	}
	return hue, nil
}

// parseColour reads a colour written #rrggbb.
func parseColour(written string) (color.RGBA, error) {
	digits, marked := strings.CutPrefix(written, colourMark)
	channels, err := hex.DecodeString(digits)
	if !marked || len(channels) != channelCount || err != nil {
		return color.RGBA{}, fmt.Errorf("%w: %w: %q is no colour written #rrggbb", errTokens, errNotColour, written)
	}
	return color.RGBA{R: channels[redChannel], G: channels[greenChannel], B: channels[blueChannel], A: opaque}, nil
}
