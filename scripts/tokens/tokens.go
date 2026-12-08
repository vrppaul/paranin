package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"image/color"
	"maps"
	"math"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// A colour is written as a hash, then two hexadecimal digits for each of red, green and blue.
const (
	colourMark   = "#"
	channelCount = 3
	redChannel   = 0
	greenChannel = 1
	blueChannel  = 2
	opaque       = math.MaxUint8
)

// strengthOfWhole is the strength of a blend that lays its colour over the page whole.
const strengthOfWhole = 1

// The basic colours a terminal of sixteen names, and the word for the terminal's own colour.
const (
	basicColours = 16
	ownWord      = "own"
	// decimal is the base a basic colour is written in; it is read into a byte.
	decimal   = 10
	basicBits = 8
	// The keys a basic colour, a blend's strength in each theme and its lean are written under.
	basicKey = "basic"
	lightKey = "light"
	darkKey  = "dark"
	leanKey  = "indexed_lean"
	// ownBasic is the terminal's own colour: a number no colour of sixteen has; the generated file names it
	ownBasic = math.MaxUint8
)

// The faults a file of tokens can have.
var (
	errTokens  = errors.New("the tokens have a fault")
	errMissing = errors.New("a key the file must write is left out")

	errMisshapen      = errors.New("a key the file has no place for, or a value of the wrong shape")
	errBasicUnknown   = errors.New("a basic colour that is neither the terminal's own nor one of sixteen")
	errNotColour      = errors.New("a value that is no colour written #rrggbb")
	errUnknownHue     = errors.New("a colour written as a hue its theme does not name")
	errUnknownColour  = errors.New("a token that takes a colour the file does not name")
	errStrengthBeyond = errors.New("a strength beyond the whole")
	errBadName        = errors.New("a name that is no words parted by underscores")
	errNamedTwice     = errors.New("a name given to two properties")
	errNoAbout        = errors.New("a token that says nothing of what it is for")
)

// tokensFile is the file as written.
type tokensFile struct {
	Hues         themedValue[map[string]string] `yaml:"hues"`
	Background   backgroundToken                `yaml:"background"`
	Colours      []colourToken                  `yaml:"colours"`
	Blends       []blendToken                   `yaml:"blends"`
	PageColours  []pageColourToken              `yaml:"page_colours"`
	Gradient     gradientToken                  `yaml:"gradient"`
	IndexedApart []apartToken                   `yaml:"indexed_apart"`
	PageBlends   []laidBlendToken               `yaml:"page_blends"`
	PrintBlends  []laidBlendToken               `yaml:"print_blends"`
	Mixes        []mixToken                     `yaml:"mixes"`
	Faces        []faceToken                    `yaml:"faces"`
	Type         []typeToken                    `yaml:"type"`
	Lengths      []lengthToken                  `yaml:"lengths"`
	Times        []timeToken                    `yaml:"times"`
	ScreenShares []screenShareToken             `yaml:"screen_shares"`
	DrawingCells []drawingCellToken             `yaml:"drawing_cells"`
	Rooms        []roomToken                    `yaml:"rooms"`
	Counts       []countToken                   `yaml:"counts"`
	Layers       []layerToken                   `yaml:"layers"`
}

// themedValue is one value in each theme.
type themedValue[Value any] struct {
	Light Value `yaml:"light"`
	Dark  Value `yaml:"dark"`
}

// hues are the palette's colours by name in each theme; other colours refer to them by name.
type hues = themedValue[map[string]color.RGBA]

// backgroundToken is the page's own colour as the file writes it.
type backgroundToken struct {
	About string `yaml:"about"`
	Light string `yaml:"light"`
	Dark  string `yaml:"dark"`
}

// colourToken is a colour as the file writes it, with the basic colour it falls back to. A value the file may leave
// out is a pointer, so its absence is a fault.
type colourToken struct {
	Name          string         `yaml:"name"`
	About         string         `yaml:"about"`
	Light         string         `yaml:"light"`
	Dark          string         `yaml:"dark"`
	Basic         *basicValue    `yaml:"basic"`
	LeastContrast *contrastToken `yaml:"least_contrast"`
}

// blendToken is a blend as the file writes it: the colour it lays over the page, its strength per theme, its basic
// fallback, and how far it leans toward its colour at 256 colours.
type blendToken struct {
	laidBlendToken `yaml:",inline"`
	Basic          *basicValue `yaml:"basic"`
	IndexedLean    *float64    `yaml:"indexed_lean"`
}

// laidBlendToken is a blend only the page or only print lays, as the file writes it: a colour and its strength per
// theme. No terminal draws it, so it has no basic fallback and no lean.
type laidBlendToken struct {
	Name  string   `yaml:"name"`
	About string   `yaml:"about"`
	Over  string   `yaml:"over"`
	Light *float64 `yaml:"light"`
	Dark  *float64 `yaml:"dark"`
}

// basicValue is one of a terminal's sixteen colours, or ownBasic.
type basicValue uint8

// UnmarshalYAML reads a basic colour: a number below 16, or the word for the terminal's own. Its fault names the line;
// readTokens marks it as the tokens' own.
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

// tokens are the file's tokens read: every value present and valid, every property named once, every blend over a
// colour the file names.
type tokens struct {
	background      themedValue[color.RGBA]
	backgroundAbout string
	colours         []readColour
	blends          []readBlend
	gradient        readGradient
	// apart are the groups of colours a terminal of 256 colours shows apart
	apart []apartGroup
	page  pageTokens
	// printBlends are the blends only print lays, which Typst alone takes
	printBlends []readLaidBlend
}

// readColour is a colour with its values read.
type readColour struct {
	name   string
	about  string
	values themedValue[color.RGBA]
	basic  basicValue
	// leastContrast is the contrast it needs over its grounds; nil if none.
	leastContrast *leastContrast
}

// readBlend is a blend with its colour found and its strengths read.
type readBlend struct {
	readLaidBlend
	basic       basicValue
	indexedLean float64
}

// readLaidBlend is a blend no terminal draws with its colour found and its strengths read.
type readLaidBlend struct {
	name      string
	about     string
	over      themedValue[color.RGBA]
	strengths themedValue[float64]
}

// decodeTokens decodes the file, refusing an unknown key; a fault in its shape is of kind errMisshapen.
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

// readTokens reads the file strictly. Each of these is a fault: an unknown or missing key, a value that is no colour, a
// strength beyond the whole, a weight no face has, a size that is no number of rem, a name that is no word or is
// repeated, and a blend or mix of a colour the file does not name.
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
	coloursByName := valuesOf(colours)
	gradient, mixes, err := readGradientAndMixes(written, coloursByName, named)
	if err != nil {
		return tokens{}, err
	}
	pageColours, err := readEach(written.PageColours, named, func(token pageColourToken, named map[string]bool) (readPageColour, error) {
		return readPageColourToken(token, known, named)
	})
	if err != nil {
		return tokens{}, err
	}
	if err := checkContrasts(contrastedOf(colours, mixes, pageColours), background); err != nil {
		return tokens{}, err
	}
	terminal, err := readTerminalColours(written, colours, named)
	if err != nil {
		return tokens{}, err
	}
	pageBlends, printBlends, err := readLaidBlends(written, coloursByName, background, named)
	if err != nil {
		return tokens{}, err
	}
	page, err := readPageTokens(written, pageColours, mixes, pageBlends, named)
	if err != nil {
		return tokens{}, err
	}
	return tokens{
		background: background, backgroundAbout: written.Background.About, colours: colours, blends: terminal.blends,
		gradient: gradient, apart: terminal.apart, page: page, printBlends: printBlends,
	}, nil
}

// readLaidBlends reads the blends no terminal draws: the page's, which may lay the page's own ground too, as a scrim
// does, and print's.
func readLaidBlends(written tokensFile, colours colourValues, background themedValue[color.RGBA], named map[string]bool) ([]readLaidBlend, []readLaidBlend, error) {
	laidByThePage := maps.Clone(colours)
	laidByThePage[backgroundName] = background
	pageBlends, err := readEach(written.PageBlends, named, func(token laidBlendToken, named map[string]bool) (readLaidBlend, error) {
		return readLaidBlendToken(token, laidByThePage, named)
	})
	if err != nil {
		return nil, nil, err
	}
	printBlends, err := readEach(written.PrintBlends, named, func(token laidBlendToken, named map[string]bool) (readLaidBlend, error) {
		return readLaidBlendToken(token, colours, named)
	})
	if err != nil {
		return nil, nil, err
	}
	return pageBlends, printBlends, nil
}

// readGradientAndMixes reads the gradient, then the mixes, each of which may start from or go toward an end of the
// gradient as from or toward a colour, so the end it takes moves it.
func readGradientAndMixes(written tokensFile, colours colourValues, named map[string]bool) (readGradient, []readMix, error) {
	gradient, err := readGradientToken(written.Gradient, colours, named)
	if err != nil {
		return readGradient{}, nil, err
	}
	mixable := maps.Clone(colours)
	for _, end := range gradient.ends() {
		mixable[end.name] = end.values
	}
	mixes, err := readEach(written.Mixes, named, func(token mixToken, named map[string]bool) (readMix, error) {
		return readMixToken(token, mixable, named)
	})
	if err != nil {
		return readGradient{}, nil, err
	}
	return gradient, mixes, nil
}

// terminalColours is what a terminal draws beside the colours and the gradient, and the groups of them it shows apart
// at 256 colours.
type terminalColours struct {
	blends []readBlend
	apart  []apartGroup
}

// readTerminalColours reads what a terminal draws beside the colours and the gradient: the blends, then the groups
// kept apart at 256 colours, each of the colours and blends.
func readTerminalColours(written tokensFile, colours []readColour, named map[string]bool) (terminalColours, error) {
	values := valuesOf(colours)
	blends, err := readEach(written.Blends, named, func(token blendToken, named map[string]bool) (readBlend, error) {
		return readBlendToken(token, values, named)
	})
	if err != nil {
		return terminalColours{}, err
	}
	drawn := make(map[string]bool, len(colours)+len(blends))
	for _, colour := range colours {
		drawn[colour.name] = true
	}
	for _, blend := range blends {
		drawn[blend.name] = true
	}
	apart := make([]apartGroup, 0, len(written.IndexedApart))
	for _, token := range written.IndexedApart {
		group, err := readApartToken(token, drawn)
		if err != nil {
			return terminalColours{}, err
		}
		apart = append(apart, group)
	}
	return terminalColours{blends: blends, apart: apart}, nil
}

// readEach reads tokens of one kind in order with their reader, stopping at the first fault.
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

// readBackground reads the page's own colour, which must say what it is for, and claims its name so no other token
// becomes the same property.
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

// readBlendToken reads a blend a terminal draws too: as one no terminal draws, then the basic colour and lean a
// terminal needs.
func readBlendToken(token blendToken, colours colourValues, named map[string]bool) (readBlend, error) {
	laid, laidErr := readLaidBlendToken(token.laidBlendToken, colours, named)
	lean, leanErr := strength(token.IndexedLean, token.Name, leanKey)
	basic, basicErr := required(token.Basic, token.Name, basicKey)
	if err := errors.Join(laidErr, leanErr, basicErr); err != nil {
		return readBlend{}, err
	}
	return readBlend{readLaidBlend: laid, basic: basic, indexedLean: lean}, nil
}

// readLaidBlendToken reads a blend no terminal draws: its colour and its strength per theme.
func readLaidBlendToken(token laidBlendToken, colours colourValues, named map[string]bool) (readLaidBlend, error) {
	if err := checkToken(token.Name, token.About, named); err != nil {
		return readLaidBlend{}, err
	}
	over, overErr := colours.named(token.Over, token.Name)
	light, lightErr := strength(token.Light, token.Name, lightKey)
	dark, darkErr := strength(token.Dark, token.Name, darkKey)
	if err := errors.Join(overErr, lightErr, darkErr); err != nil {
		return readLaidBlend{}, err
	}
	return readLaidBlend{name: token.Name, about: token.About, over: over, strengths: themedValue[float64]{Light: light, Dark: dark}}, nil
}

// colourValues are the values of the colours a blend may lay or a mix take, by their names.
type colourValues map[string]themedValue[color.RGBA]

// valuesOf are colours' values by their names.
func valuesOf(colours []readColour) colourValues {
	values := make(colourValues, len(colours))
	for _, colour := range colours {
		values[colour.name] = colour.values
	}
	return values
}

// named returns the values of the colour a blend lays or a mix takes, or a fault if none has that name.
func (values colourValues) named(name, taker string) (themedValue[color.RGBA], error) {
	found, isNamed := values[name]
	if !isNamed {
		return themedValue[color.RGBA]{}, fmt.Errorf("%w: %w: %q takes %q, which is no colour of the file", errTokens, errUnknownColour, taker, name)
	}
	return found, nil
}

// checkToken refuses a token whose name is not words joined by underscores, repeats a property, or says nothing of what
// it is for; it claims the name as its property.
func checkToken(name, about string, named map[string]bool) error {
	if err := checkName(name, about); err != nil {
		return err
	}
	return claim(name, named)
}

// checkName refuses a name that is not words joined by underscores, and a token that says nothing of what it is for.
func checkName(name, about string) error {
	if !isTokenName(name) {
		return fmt.Errorf("%w: %w: %q is no name of small words and numbers parted by underscores", errTokens, errBadName, name)
	}
	if about == "" {
		return fmt.Errorf("%w: %w: %q says nothing of what it is for", errTokens, errNoAbout, name)
	}
	return nil
}

// claim marks a property name as taken and refuses one taken already: every token becomes a property of one
// stylesheet, so no two may share a name.
func claim(property string, named map[string]bool) error {
	if named[property] {
		return fmt.Errorf("%w: %w: %q is named twice", errTokens, errNamedTwice, property)
	}
	named[property] = true
	return nil
}

// isTokenName reports whether the name is small words joined by underscores, numbers included: on_accent, row_2.
func isTokenName(name string) bool {
	for word := range strings.SplitSeq(name, wordSeparator) {
		if word == "" || strings.ContainsFunc(word, isNoNameLetter) {
			return false
		}
	}
	return true
}

// isNoNameLetter reports whether the letter is not allowed in a token name: anything but a small letter or a digit.
func isNoNameLetter(letter rune) bool {
	return (letter < 'a' || letter > 'z') && (letter < '0' || letter > '9')
}

// required returns a value the file must write, or a fault naming the token and the missing key.
func required[Value any](written *Value, token, key string) (Value, error) {
	if written == nil {
		var none Value
		return none, fmt.Errorf("%w: %w: %q has no %s", errTokens, errMissing, token, key)
	}
	return *written, nil
}

// strength returns a strength the file must write, from 0 to the whole.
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

// readHues reads the palette's hues per theme, each #rrggbb.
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

// readThemeHues reads one theme's hues: each a name of small words and a #rrggbb colour.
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

// themedColour reads a colour's value per theme, each #rrggbb or the name of one of the theme's hues.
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

// resolveColour reads a colour written #rrggbb or as the name of one of a theme's hues.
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

// parseColour reads a #rrggbb colour.
func parseColour(written string) (color.RGBA, error) {
	digits, marked := strings.CutPrefix(written, colourMark)
	channels, err := hex.DecodeString(digits)
	if !marked || len(channels) != channelCount || err != nil {
		return color.RGBA{}, fmt.Errorf("%w: %w: %q is no colour written #rrggbb", errTokens, errNotColour, written)
	}
	return color.RGBA{R: channels[redChannel], G: channels[greenChannel], B: channels[blueChannel], A: opaque}, nil
}
