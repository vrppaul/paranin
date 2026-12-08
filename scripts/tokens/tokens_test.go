package main

import (
	"errors"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// A file of tokens with two colours and a blend, its values chosen so each shade is easy to work out
const fixtureTokens = `background:
  about: the page itself
  light: "#000000"
  dark: "#000000"
colours:
  - name: text
    about: what a reader reads
    light: "#767676"
    dark: "#000000"
    basic: own
  - name: accent
    about: what the eye goes to first
    light: "#ffffff"
    dark: "#ff8700"
    basic: 3
blends:
  - name: tint
    about: a result worth seeing first
    over: accent
    light: 0.5
    dark: 0.25
    basic: 3
    indexed_lean: 0.5
gradient:
  about: the name, letter by letter
  from: accent
  to: text
  tones: 3
page_colours:
  - name: slip
    about: the ground of a slip, the page's alone
    light: "#ffffff"
    dark: "#202020"
  - name: slip_grey
    about: what a slip says less of
    light: "#757575"
    dark: "#999999"
    least_contrast: {ratio: 4.5, over: [slip]}
page_blends:
  - name: glow
    about: the tint under the pointer
    over: accent
    light: 0.1
    dark: 0.25
  - name: fade
    about: the page behind a window, faded toward its own ground
    over: background
    light: 0.5
    dark: 0.75
print_blends:
  - name: paper_rule
    about: a hairline on paper
    over: text
    light: 0.5
    dark: 0.5
mixes:
  - name: soft
    about: the accent softened
    of: accent
    toward: text
    share: 0.2
faces:
  - name: face
    about: the one face
    families: [Mono Face, 3270, Monospace]
    measured: [fonts/mono-face.ttf]
    files:
      - weight: 400
        path: fonts/mono-face.woff2
  - name: reading_face
    about: the face words are read in
    families: [Reading Face, serif]
    files:
      - weight: 400
        path: fonts/reading.woff2
      - weight: 400
        italic: true
        path: fonts/reading-italic.woff2
type:
  - name: body
    about: the text read
    size: 1
    line: 1.5
    weight: 400
  - name: reading
    about: words read at length
    face: reading_face
    size: 1.0625
    line: 1.75
    weight: 400
lengths:
  - name: row
    about: the grid's one row
    rem: 1.5
    drawn_in: reading
  - name: room
    about: how wide a drawing may be
    rem: 20
    cells_in: reading
  - name: cell
    about: the grid's one cell
    cells: 1
  - name: gutter
    about: the room either side of the content
    rem: 1
  - name: tab_stop
    about: how far apart a tab's stops stand
    cells: 4
    terminal: true
  - name: code_in_words
    about: code among words, a share of their size
    em: 0.9375
  - name: text_share
    about: the text's share of the room its grid's columns leave
    fr: 3
    terminal: true
times:
  - name: blink
    about: a cursor's blink
    milliseconds: 1060
screen_shares:
  - name: reading_line
    about: where a heading counts as read
    percent: 33
drawing_cells:
  - name: box_air
    about: the air between two boxes of a drawing
    cells: 2
rooms:
  - name: phone_room
    about: what a block has across a phone
    screen: 24.375
    sides: [gutter, tab_stop]
    cells_in: reading
counts:
  - name: latest_posts
    about: how many posts stand in a row
    count: 3
layers:
  - name: row
    about: what sticks to the top
  - name: sheet
    about: what lies over everything
`

// A colour keeps its value whole for a terminal of full colour, falls to the nearest of xterm's 256 for one of
// 256, and to the basic colour the file names for one of sixteen, or to the terminal's own.
func TestEachColourHasAShadeForEachTerminal(test *testing.T) {
	shades := shadesOf(test, fixtureTokens)
	cases := []struct {
		name  string
		got   shade
		want  shade
		theme string
	}{
		{name: "white falls to the cube's white", theme: "light", got: shades["accent"].light, want: shade{trueColour: color.RGBA{R: 255, G: 255, B: 255, A: 255}, indexed: 231, basic: 3}},
		{name: "a colour of the cube is itself", theme: "dark", got: shades["accent"].dark, want: shade{trueColour: color.RGBA{R: 255, G: 135, B: 0, A: 255}, indexed: 208, basic: 3}},
		{name: "a grey falls to the grey ramp", theme: "light", got: shades["text"].light, want: shade{trueColour: color.RGBA{R: 118, G: 118, B: 118, A: 255}, indexed: 243, basic: ownBasic}},
		{name: "black falls to the cube's black", theme: "dark", got: shades["text"].dark, want: shade{trueColour: color.RGBA{R: 0, G: 0, B: 0, A: 255}, indexed: 16, basic: ownBasic}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if testCase.got != testCase.want {
				test.Errorf("the %s shade = %+v, want %+v", testCase.theme, testCase.got, testCase.want)
			}
		})
	}
}

// A colour that writes a hue's name takes the hue's value in each theme, the theme's own hue of that name.
func TestAColourNamedByAHueTakesItsThemesHue(test *testing.T) {
	written := strings.Replace(fixtureTokens, accentValues, "    light: peach\n    dark: peach\n", 1)
	written = strings.Replace(written, "colours:\n", fixtureHues+"colours:\n", 1)
	shades := shadesOf(test, written)
	want := themedShade{
		light: shade{trueColour: color.RGBA{R: 255, G: 255, B: 255, A: 255}, indexed: 231, basic: 3},
		dark:  shade{trueColour: color.RGBA{R: 255, G: 135, B: 0, A: 255}, indexed: 208, basic: 3},
	}
	if shades["accent"] != want {
		test.Errorf("the accent's shades = %+v, want the peach's of each theme, %+v", shades["accent"], want)
	}
}

// A colour of a hue its theme does not name is refused, as is a hue whose value is no colour.
func TestAHueTheThemeDoesNotNameIsRefused(test *testing.T) {
	cases := []struct {
		name   string
		hues   string
		values string
		want   error
	}{
		{name: "a light colour of a hue only the dark theme names", hues: fixtureHues, values: "    light: mauve\n    dark: peach\n", want: errUnknownHue},
		{name: "a dark colour of a hue only the light theme names", hues: fixtureHues, values: "    light: peach\n    dark: teal\n", want: errUnknownHue},
		{name: "a hue whose value is no colour", hues: "hues:\n  light:\n    peach: \"#fff\"\n  dark:\n    peach: \"#ff8700\"\n", values: "    light: peach\n    dark: peach\n", want: errNotColour},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := strings.Replace(fixtureTokens, accentValues, testCase.values, 1)
			written = strings.Replace(written, "colours:\n", testCase.hues+"colours:\n", 1)
			if _, err := readTokens([]byte(written)); !errors.Is(err, testCase.want) {
				test.Errorf("readTokens = %v, want a fault of kind %v", err, testCase.want)
			}
		})
	}
}

// The fixture's hues: peach in both themes, teal in the light one alone and mauve in the dark one alone
const fixtureHues = `hues:
  light:
    peach: "#ffffff"
    teal: "#008080"
  dark:
    peach: "#ff8700"
    mauve: "#800080"
`

// The fixture's accent's two values, which a test writes as hues
const accentValues = "    light: \"#ffffff\"\n    dark: \"#ff8700\"\n"

// A blend is its colour laid over the page at its strength in each theme; for 256 colours it leans toward its colour
// first, so a faint blend never rounds to a grey.
func TestABlendIsItsColourLaidOverThePage(test *testing.T) {
	shades := shadesOf(test, fixtureTokens)
	// the fixture with a white page in the dark theme, so what the blend is laid over shows in its shade
	onWhite := shadesOf(test, strings.Replace(fixtureTokens, "  dark: \"#000000\"\ncolours:", "  dark: \"#ffffff\"\ncolours:", 1))
	cases := []struct {
		name string
		got  shade
		want shade
	}{
		{name: "the light theme's strength", got: shades["tint"].light, want: shade{trueColour: color.RGBA{R: 128, G: 128, B: 128, A: 255}, indexed: 250, basic: 3}},
		{name: "the dark theme's strength", got: shades["tint"].dark, want: shade{trueColour: color.RGBA{R: 64, G: 34, B: 0, A: 255}, indexed: 130, basic: 3}},
		{name: "over a page of another colour", got: onWhite["tint"].dark, want: shade{trueColour: color.RGBA{R: 255, G: 225, B: 191, A: 255}, indexed: 215, basic: 3}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if testCase.got != testCase.want {
				test.Errorf("the blend = %+v, want %+v", testCase.got, testCase.want)
			}
		})
	}
}

// The colours of a group the file keeps apart at 256 colours keep one index each there, in each theme: of two that
// fall to one index, the first keeps it and the next takes the nearest index no colour of its group has. A colour of
// no group keeps the nearest index, whoever else has it.
func TestTheColoursOfAGroupKeepOneIndexEachOnAnIndexedTerminal(test *testing.T) {
	const similarColours = "" +
		"  - name: first\n    about: a colour of the group\n    light: \"#ff0000\"\n    dark: \"#ff0000\"\n    basic: 1\n" +
		"  - name: second\n    about: a colour of the group\n    light: \"#fe0000\"\n    dark: \"#fe0000\"\n    basic: 1\n" +
		"  - name: plain\n    about: a colour of no group\n    light: \"#fd0000\"\n    dark: \"#fd0000\"\n    basic: 1\n"
	const group = "indexed_apart:\n  - about: two colours a reader tells apart\n    colours: [first, second]\n"
	written := writtenAfter(test, fixtureTokens, accentLast, similarColours)
	shades := shadesOf(test, strings.Replace(written, "page_blends:\n", group+"page_blends:\n", 1))
	const nearestIndex = 196
	cases := []struct {
		name  string
		got   uint8
		wants bool // whether the index is the nearest one
	}{
		{name: "the group's first keeps the nearest, in light", got: shades["first"].light.indexed, wants: true},
		{name: "the group's first keeps the nearest, in dark", got: shades["first"].dark.indexed, wants: true},
		{name: "the group's second takes another, in light", got: shades["second"].light.indexed, wants: false},
		{name: "the group's second takes another, in dark", got: shades["second"].dark.indexed, wants: false},
		{name: "a colour of no group keeps it, in light", got: shades["plain"].light.indexed, wants: true},
		{name: "a colour of no group keeps it, in dark", got: shades["plain"].dark.indexed, wants: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if isNearest := testCase.got == nearestIndex; isNearest != testCase.wants {
				test.Errorf("index = %d, nearest %d: is the nearest = %t, want %t", testCase.got, nearestIndex, isNearest, testCase.wants)
			}
		})
	}
}

// The gradient runs through as many tones as the file writes, from its first colour's shade to its last's, whole and
// at 256 colours, in each theme, every tone falling back to its first colour's basic colour.
func TestTheGradientRunsFromItsFirstColourToItsLast(test *testing.T) {
	shades := shadesOf(test, fixtureTokens)
	tones := gradientTonesOf(test, fixtureTokens)
	const fixtureTones = 3
	if len(tones) != fixtureTones {
		test.Fatalf("the gradient has %d tones, want %d", len(tones), fixtureTones)
	}
	first, last := shades["accent"], shades["text"]
	lastTone := tones[len(tones)-1]
	cases := []struct {
		name string
		got  shade
		want shade
	}{
		{name: "the first tone, in light", got: tones[0].light, want: first.light},
		{name: "the first tone, in dark", got: tones[0].dark, want: first.dark},
		{name: "the last tone, in light", got: lastTone.light, want: shade{trueColour: last.light.trueColour, indexed: last.light.indexed, basic: first.light.basic}},
		{name: "the last tone, in dark", got: lastTone.dark, want: shade{trueColour: last.dark.trueColour, indexed: last.dark.indexed, basic: first.dark.basic}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if testCase.got != testCase.want {
				test.Errorf("the tone = %+v, want %+v", testCase.got, testCase.want)
			}
		})
	}
}

// A tone of the gradient with a hue keeps one at 256 colours, in each theme: between #00005f and #00af87 the middle
// tone, #2f5775, lies nearest the grey of 88, and takes a colour of the cube.
func TestAToneOfTheGradientWithAHueIsNeverPickedAsAGrey(test *testing.T) {
	written := strings.Replace(fixtureTokens, accentValues, "    light: \"#00005f\"\n    dark: \"#00005f\"\n", 1)
	middle := gradientTonesOf(test, strings.Replace(written, textValues, "    light: \"#00af87\"\n    dark: \"#00af87\"\n", 1))[1]
	cases := []struct {
		theme string
		got   uint8
	}{
		{theme: lightKey, got: middle.light.indexed},
		{theme: darkKey, got: middle.dark.indexed},
	}
	for _, testCase := range cases {
		test.Run(testCase.theme, func(test *testing.T) {
			if picked := indexedColour(testCase.got); picked.R == picked.G && picked.G == picked.B {
				test.Errorf("the middle tone's index = %d, the grey %v, want a colour of a hue", testCase.got, picked)
			}
		})
	}
}

// A blend the page alone lays is no colour of a terminal's: the TUI's palette names none of it.
func TestABlendOfThePageAloneIsNoColourOfATerminal(test *testing.T) {
	if shade, isShaded := shadesOf(test, fixtureTokens)["glow"]; isShaded {
		test.Errorf("the palette holds the page's blend glow: %+v", shade)
	}
}

// A colour the page alone draws is a custom property of the page and no colour of a terminal's.
func TestAColourOfThePageAloneIsNoColourOfATerminal(test *testing.T) {
	const pageProperty = "--slip:"
	read, err := readTokens([]byte(fixtureTokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	if written := string(stylesheet(read)); !strings.Contains(written, pageProperty) {
		test.Errorf("the stylesheet = %q, want %q", written, pageProperty)
	}
	if shade, isShaded := shadesOf(test, fixtureTokens)["slip"]; isShaded {
		test.Errorf("the palette holds the page's colour slip: %+v", shade)
	}
}

// A colour the page alone draws is held to its least contrast as a terminal's is.
func TestAColourOfThePageAloneUnderItsLeastContrastIsRefused(test *testing.T) {
	written := strings.Replace(fixtureTokens, `light: "#757575"`, `light: "#aaaaaa"`, 1)
	if _, err := readTokens([]byte(written)); !errors.Is(err, errUnderContrast) {
		test.Errorf("readTokens(a page colour under its least contrast) = %v, want %v", err, errUnderContrast)
	}
}

// A blend print alone lays is no custom property of the page: the stylesheet names none of it.
func TestABlendOfPrintAloneIsNoPropertyOfThePage(test *testing.T) {
	// the fixture's print blend as the stylesheet would name it
	const printProperty = "--paper-rule"
	read, err := readTokens([]byte(fixtureTokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	if written := string(stylesheet(read)); strings.Contains(written, printProperty) {
		test.Errorf("the stylesheet = %q, want no %q", written, printProperty)
	}
}

// The page reads each colour as a custom property, its value in the light theme and the dark one, which theme
// the page's color-scheme says, the reader's system unless one is chosen; a blend is its colour at its strength,
// laid over whatever the page puts under it.
func TestEachColourIsACustomPropertyOfBothThemes(test *testing.T) {
	read, err := readTokens([]byte(fixtureTokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	written := string(stylesheet(read))
	cases := []struct {
		name string
		want string
	}{
		{name: "the system's theme until one is chosen", want: "color-scheme: light dark;"},
		{name: "the page itself", want: "--background: light-dark(#000000, #000000);"},
		{name: "a colour", want: "--accent: light-dark(#ffffff, #ff8700);"},
		{name: "a blend at its strength", want: "--tint: light-dark(#ffffff80, #ff870040);"},
		{name: "a blend of the page itself", want: "--fade: light-dark(#00000080, #000000bf);"},
		{name: "the gradient's start, its first colour", want: "--gradient-start: light-dark(#ffffff, #ff8700);"},
		{name: "the gradient's end, its last colour", want: "--gradient-end: light-dark(#767676, #000000);"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if !strings.Contains(written, testCase.want) {
				test.Errorf("the stylesheet = %q, want it to hold %q", written, testCase.want)
			}
		})
	}
}

// A length a terminal lays out by as well as the page reaches the faces' Go as a number of cells, under what it is
// for; a length of the page alone reaches none.
func TestALengthOfTheTerminalsIsAConstantOfCells(test *testing.T) {
	read, err := readTokens([]byte(fixtureTokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	written, err := cellsSource(read)
	if err != nil {
		test.Fatalf("cellsSource(fixture) = %v, want no fault", err)
	}
	cases := []struct {
		name string
		want string
		held bool
	}{
		{name: "the length in cells", want: "TabStop = 4", held: true},
		{name: "a length of the page alone", want: "Cell =", held: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if held := strings.Contains(string(written), testCase.want); held != testCase.held {
				test.Errorf("the Go = %q, want it to hold %q: %t", written, testCase.want, testCase.held)
			}
		})
	}
}

// A drawing's cell reaches the faces' Go as a number of cells, and no stylesheet, which lays out no drawing on the
// grid.
func TestADrawingsCellReachesTheGoAndNoStylesheet(test *testing.T) {
	read, err := readTokens([]byte(fixtureTokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	written, err := cellsSource(read)
	if err != nil {
		test.Fatalf("cellsSource(fixture) = %v, want no fault", err)
	}
	cases := []struct {
		name    string
		written string
		want    string
		held    bool
	}{
		{name: "the Go", written: string(written), want: "BoxAir = 2", held: true},
		{name: "the stylesheet", written: string(stylesheet(read)), want: "--box-air", held: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if held := strings.Contains(testCase.written, testCase.want); held != testCase.held {
				test.Errorf("the generated file = %q, want it to hold %q: %t", testCase.written, testCase.want, testCase.held)
			}
		})
	}
}

// A share of a grid's room a terminal lays out by as well as the page reaches the faces' Go as a number of whole
// shares; a length of the page alone reaches none.
func TestAShareOfTheTerminalsIsAConstantOfShares(test *testing.T) {
	read, err := readTokens([]byte(fixtureTokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	written, err := gridSource(read)
	if err != nil {
		test.Fatalf("gridSource(fixture) = %v, want no fault", err)
	}
	cases := []struct {
		name string
		want string
		held bool
	}{
		{name: "the share in whole shares", want: "TextShare = 3", held: true},
		{name: "a length of the page alone", want: "CodeInWords =", held: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if held := strings.Contains(string(written), testCase.want); held != testCase.held {
				test.Errorf("the Go = %q, want it to hold %q: %t", written, testCase.want, testCase.held)
			}
		})
	}
}

// The page reads its face, each text style and each length as custom properties of the page's root, the same in
// both themes: the face's families each by name, a text style as its size, its line's height and its weight, each
// size in rem.
func TestThePagesOwnTokensAreCustomPropertiesOfItsRoot(test *testing.T) {
	read, err := readTokens([]byte(fixtureTokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	written := string(stylesheet(read))
	opening := strings.LastIndex(written, ":root {")
	rule := written[opening : opening+strings.Index(written[opening:], "}")]
	cases := []struct {
		name string
		want string
	}{
		{name: "the face, each name quoted but a generic family in any case", want: `--face: "Mono Face", "3270", Monospace;`},
		{name: "another face, under its own name", want: `--reading-face: "Reading Face", serif;`},
		{name: "a mix, its colour moved its share toward the other in each theme", want: "--soft: light-dark(#e4e4e4, #cc6c00);"},
		{name: "a blend the page alone lays, its colour at its strength in each theme", want: "--glow: light-dark(#ffffff1a, #ff870040);"},
		{name: "a text style's size", want: "--type-body-size: 1rem;"},
		{name: "a text style's line, a fraction of a rem written in full", want: "--type-body-line: 1.5rem;"},
		{name: "a text style's weight", want: "--type-body-weight: 400;"},
		{name: "a length", want: "--row: 1.5rem;"},
		{name: "a length in cells, a mono face's ch", want: "--cell: 1ch;"},
		{name: "a length that is a share of its text's size, in em", want: "--code-in-words: 0.9375em;"},
		{name: "a share of the room a grid's columns leave, in fr", want: "--text-share: 3fr;"},
		{name: "a time, in milliseconds", want: "--blink: 1060ms;"},
		{name: "a layer, its place among the layers counted from one, named apart from a length", want: "--layer-row: 1;"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if !strings.Contains(rule, testCase.want) {
				test.Errorf("the root's last rule = %q, want it to hold %q", rule, testCase.want)
			}
		})
	}
}

// Each file of a face is a face of its first family that the page loads from the repository, at its weight and slant,
// its path from the tokens' folder as the stylesheet reaches it, its text shown in a stand-in until the file has come.
func TestEachFileOfAFaceIsAFontFaceOfItsFirstFamily(test *testing.T) {
	read, err := readTokens([]byte(fixtureTokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	written := string(stylesheet(read))
	cases := []struct {
		name         string
		declarations []string
	}{
		{
			name: "an upright file of the first face",
			declarations: []string{
				`font-family: "Mono Face";`, `src: url("../../../design/fonts/mono-face.woff2") format("woff2");`, "font-weight: 400;",
				"font-style: normal;", "font-display: swap;",
			},
		},
		{
			name: "an italic file of another face",
			declarations: []string{
				`font-family: "Reading Face";`, `src: url("../../../design/fonts/reading-italic.woff2") format("woff2");`, "font-weight: 400;",
				"font-style: italic;", "font-display: swap;",
			},
		},
	}
	rules := fontFaceRulesOf(written)
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if !slices.ContainsFunc(rules, func(rule []string) bool { return slices.Equal(rule, testCase.declarations) }) {
				test.Errorf("the stylesheet's font faces = %q, want one of %q", rules, testCase.declarations)
			}
		})
	}
}

// fontFaceRulesOf are the declarations of each @font-face rule of a stylesheet, each rule's in the order written.
func fontFaceRulesOf(sheet string) [][]string {
	rules := [][]string{}
	for _, rule := range strings.Split(sheet, fontFaceOpening)[1:] {
		body, _, _ := strings.Cut(rule, "}")
		declarations := []string{}
		for line := range strings.SplitSeq(strings.TrimSpace(body), "\n") {
			declarations = append(declarations, strings.TrimSpace(line))
		}
		rules = append(rules, declarations)
	}
	return rules
}

// fontFaceOpening is how a font face rule opens in the stylesheet.
const fontFaceOpening = "@font-face {"

// Each time reaches the page's script as a number of milliseconds, named as a script names a
// property: a name of two words in camel case.
func TestEachTimeReachesThePagesScriptInMilliseconds(test *testing.T) {
	cases := []struct {
		name   string
		tokens string
		want   string
	}{
		{name: "a time, in milliseconds", tokens: fixtureTokens, want: "blink: 1060,"},
		{name: "a time of two words", tokens: strings.Replace(fixtureTokens, "name: blink", "name: slow_blink", 1), want: "  slowBlink: 1060,\n"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			read, err := readTokens([]byte(testCase.tokens))
			if err != nil {
				test.Fatalf("readTokens = %v, want no fault", err)
			}
			if got := string(timesScript(read)); !strings.Contains(got, testCase.want) {
				test.Errorf("the times' script = %q, want it to hold %q", got, testCase.want)
			}
		})
	}
}

// Each colour reaches the page's script, which draws on a canvas, in an object of each theme: its value #rrggbb in the
// theme's own object, named as a script names a property.
func TestEachColourReachesThePagesScriptInEachTheme(test *testing.T) {
	cases := []struct {
		name   string
		tokens string
		theme  string
		want   string
	}{
		{name: "the page's own colour in the light theme", tokens: fixtureTokens, theme: "light", want: "background: \"#000000\","},
		{name: "the page's own colour in the dark theme", tokens: fixtureTokens, theme: "dark", want: "background: \"#000000\","},
		{name: "a colour in the light theme", tokens: fixtureTokens, theme: "light", want: "text: \"#767676\","},
		{name: "a colour in the dark theme", tokens: fixtureTokens, theme: "dark", want: "text: \"#000000\","},
		{name: "a colour with a value of its own in the dark theme", tokens: fixtureTokens, theme: "dark", want: "accent: \"#ff8700\","},
		{name: "a colour of two words", tokens: strings.ReplaceAll(fixtureTokens, ": accent\n", ": on_accent\n"), theme: "dark", want: "onAccent: \"#ff8700\","},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			read, err := readTokens([]byte(testCase.tokens))
			if err != nil {
				test.Fatalf("readTokens = %v, want no fault", err)
			}
			if got := themeObjectOf(string(coloursScript(read)), testCase.theme); !strings.Contains(got, testCase.want) {
				test.Errorf("the %s theme of the colours' script = %q, want it to hold %q", testCase.theme, got, testCase.want)
			}
		})
	}
}

// themeObjectOf is the object a colours' script writes a theme's colours in, from its name to its closing brace.
func themeObjectOf(script, theme string) string {
	opening := strings.Index(script, theme+": {")
	return script[opening : opening+strings.Index(script[opening:], "}")]
}

// The page's face reaches the Typst templates by its first family; each colour in each theme, the dark one the cards
// are drawn in and the light one the CV prints in, each a palette named for its theme, the page's own colour first,
// each blend after the colours laid at its strength over the page's colour, and each mix after them: its value
// #rrggbb, under what it is for, named as the token is; and each length in rem, which a template scales by its own rem.
func TestThePagesFaceAndEachColourReachTheCards(test *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{name: "the page's face, by its first family", want: "#let face = \"Mono Face\""},
		{name: "the light theme's palette", want: "#let light = ("},
		{name: "the dark theme's palette", want: "#let dark = ("},
		{name: "the page's own colour", want: "background: \"#000000\","},
		{name: "a colour in the light theme", want: "accent: \"#ffffff\","},
		{name: "a colour in the dark theme", want: "accent: \"#ff8700\","},
		{name: "a blend, laid over the page's colour", want: "tint: \"#808080\","},
		{name: "the page's own blend, laid over the page's colour", want: "glow: \"#402200\","},
		{name: "a blend of print alone, laid over the page's colour", want: "paper_rule: \"#3b3b3b\","},
		{name: "a mix in the dark theme", want: "soft: \"#cc6c00\","},
		{name: "the gradient's start in the dark theme, its first colour", want: "gradient_start: \"#ff8700\","},
		{name: "the gradient's end in the light theme, its last colour", want: "gradient_end: \"#767676\","},
		{name: "a length in rem, a number of rems", want: "row: 1.5,"},
	}
	read, err := readTokens([]byte(fixtureTokens))
	if err != nil {
		test.Fatalf("readTokens = %v, want no fault", err)
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := string(typstTokens(read)); !strings.Contains(got, testCase.want) {
				test.Errorf("Typst's tokens = %q, want them to hold %q", got, testCase.want)
			}
		})
	}
}

// A share of the screen's height reaches both the faces' Go and the page's script as its whole percent, under what it
// is for, each named as its language names a constant.
func TestAShareOfTheScreenReachesTheTerminalAndThePagesScript(test *testing.T) {
	read, err := readTokens([]byte(fixtureTokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	source, err := sharesSource(read)
	if err != nil {
		test.Fatalf("sharesSource(fixture) = %v, want no fault", err)
	}
	cases := []struct {
		name    string
		written string
		want    string
	}{
		{name: "the Go", written: string(source), want: "ReadingLine = 33"},
		{name: "the script", written: string(sharesScript(read)), want: "readingLine: 33,"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if !strings.Contains(testCase.written, testCase.want) {
				test.Errorf("the generated file = %q, want it to hold %q", testCase.written, testCase.want)
			}
		})
	}
}

// A count reaches both the faces' Go and the page's stylesheet as its whole number, each named as
// its language names a constant or a custom property.
func TestACountReachesTheTerminalAndThePage(test *testing.T) {
	read, err := readTokens([]byte(fixtureTokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	source, err := countsSource(read)
	if err != nil {
		test.Fatalf("countsSource(fixture) = %v, want no fault", err)
	}
	cases := []struct {
		name    string
		written string
		want    string
	}{
		{name: "the Go", written: string(source), want: "LatestPosts = 3"},
		{name: "the stylesheet", written: string(stylesheet(read)), want: "--latest-posts: 3;"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if !strings.Contains(testCase.written, testCase.want) {
				test.Errorf("the generated file = %q, want it to hold %q", testCase.written, testCase.want)
			}
		})
	}
}

// A drawing set in a text style lays out by the face's advance, a cell, and its baseline, both read from the face's own
// file, and by each length drawn in that style, all in ems of its size, which reach the faces' Go; a length of the page
// alone reaches none.
func TestADrawingsCellAndRowsReachTheGoInEmsOfItsText(test *testing.T) {
	read, err := readTokens([]byte(fixtureTokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	if err := measureFaces(os.DirFS(fixtureRoot(test)), read.page.faces); err != nil {
		test.Fatalf("measureFaces(fixture) = %v, want no fault", err)
	}
	written, err := drawnSource(read)
	if err != nil {
		test.Fatalf("drawnSource(fixture) = %v, want no fault", err)
	}
	cases := []struct {
		name string
		want string
		held bool
	}{
		{name: "the face's advance", want: "FaceAdvance = 0.6", held: true},
		{name: "how far the face's baseline stands below its line's middle", want: "FaceBaseline = 0.36", held: true},
		{name: "a length in ems of the style it is drawn in", want: "RowInReading = 1.5 / 1.0625", held: true},
		{name: "a length counted in whole cells, rounded down", want: "RoomInReadingCells = 31", held: true},
		// a screen of 24.375rem less 1rem either side is 35.1 cells of 0.6375rem, 35 whole, less 4 either side
		{name: "a room across a screen, less what stands either side of it", want: "PhoneRoomInReadingCells = 27", held: true},
		{name: "no ems of a length only counted in cells", want: "RoomInReading = ", held: false},
		{name: "a length of the page alone", want: "TabStop", held: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if held := strings.Contains(string(written), testCase.want); held != testCase.held {
				test.Errorf("the Go = %q, want it to hold %q: %t", written, testCase.want, testCase.held)
			}
		})
	}
}

// A face measured from a file that holds no font is refused, and nothing is written: its cells would be counted wrong.
func TestAFaceMeasuredFromNoFontIsRefused(test *testing.T) {
	read, err := readTokens([]byte(fixtureTokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	folder := fstest.MapFS{measuredFixture: &fstest.MapFile{Data: []byte("no font")}}
	if err := measureFaces(folder, read.page.faces); !errors.Is(err, errNoOutlines) {
		test.Errorf("measureFaces of a file of no font = %v, want %v", err, errNoOutlines)
	}
}

// A name of words parted by underscores is a custom property's, parted by hyphens.
func TestATokenOfTwoWordsIsAPropertyOfTwoWords(test *testing.T) {
	read, err := readTokens([]byte(strings.ReplaceAll(fixtureTokens, ": accent\n", ": on_accent\n")))
	if err != nil {
		test.Fatalf("readTokens = %v, want no fault", err)
	}
	if got := string(stylesheet(read)); !strings.Contains(got, "--on-accent: ") {
		test.Errorf("the stylesheet = %q, want it to hold %q", got, "--on-accent: ")
	}
}

// A word of a name may be a number, as a length counted in the grid's steps is named: row_2 is --row-2.
func TestANameMayHoldANumber(test *testing.T) {
	read, err := readTokens([]byte(strings.Replace(fixtureTokens, "name: row", "name: row_2", 1)))
	if err != nil {
		test.Fatalf("readTokens = %v, want no fault", err)
	}
	if got := string(stylesheet(read)); !strings.Contains(got, "--row-2: 1.5rem;") {
		test.Errorf("the stylesheet = %q, want it to hold %q", got, "--row-2: 1.5rem;")
	}
}

// A length may take a text style's name: the style's properties are named for their kind, so the two never meet.
func TestALengthMayTakeATextStylesName(test *testing.T) {
	read, err := readTokens([]byte(strings.Replace(fixtureTokens, "name: row", "name: body", 1)))
	if err != nil {
		test.Fatalf("readTokens = %v, want no fault", err)
	}
	if got := string(stylesheet(read)); !strings.Contains(got, "--body: 1.5rem;") {
		test.Errorf("the stylesheet = %q, want it to hold %q", got, "--body: 1.5rem;")
	}
}

// A file of tokens with a fault is refused, the fault named: nothing is written from tokens the faces would
// read wrong.
func TestAFaultyFileOfTokensIsRefused(test *testing.T) {
	// the fixture's faces, every line of them, which a test takes away whole
	faces := fixtureTokens[strings.Index(fixtureTokens, "faces:\n"):strings.Index(fixtureTokens, "type:\n")]
	cases := []struct {
		name        string
		original    string
		replacement string
		want        error
	}{
		{name: "a key the file has no place for", original: "    basic: own\n", replacement: "    basic: own\n    weight: 2\n", want: errMisshapen},
		{name: "a value that is no colour", original: `dark: "#ff8700"`, replacement: `dark: "#ff87"`, want: errNotColour},
		{name: "a basic colour beyond sixteen", original: "    basic: own\n", replacement: "    basic: 16\n", want: errBasicUnknown},
		{name: "a blend over a colour the file does not name", original: "over: accent", replacement: "over: border", want: errUnknownColour},
		{name: "a colour named twice", original: "name: text", replacement: "name: accent", want: errNamedTwice},
		{name: "a basic colour left out", original: "    basic: own\n", replacement: "", want: errMissing},
		{name: "a colour that says nothing of what it is for", original: "    about: what a reader reads\n", replacement: "", want: errNoAbout},
		{name: "a background that says nothing of what it is for", original: "  about: the page itself\n", replacement: "", want: errNoAbout},
		{name: "a blend's strength left out", original: "    light: 0.5\n", replacement: "", want: errMissing},
		{name: "a blend named as a colour is", original: "name: tint", replacement: "name: accent", want: errNamedTwice},
		{name: "a colour with no name", original: "name: text", replacement: `name: ""`, want: errBadName},
		{name: "a name that is no word", original: "name: text", replacement: "name: Text-2", want: errBadName},
		{name: "a strength beyond the whole", original: "    dark: 0.25\n    basic: 3\n", replacement: "    dark: 1.5\n    basic: 3\n", want: errStrengthBeyond},
		{name: "a face with no family", original: "    families: [Mono Face, 3270, Monospace]\n", replacement: "", want: errNoFamily},
		{name: "a page with no face", original: faces, replacement: "faces: []\n", want: errNoFace},
		{name: "a length drawn in no text style of the file", original: "    drawn_in: reading\n", replacement: "    drawn_in: caption\n", want: errNoDrawingStyle},
		{name: "a length drawn in a style in no rem", original: "    cells: 4\n    terminal: true\n", replacement: "    cells: 4\n    terminal: true\n    drawn_in: body\n", want: errDrawnUnit},
		{name: "a length counted in cells at no text style of the file", original: "    cells_in: reading\n", replacement: "    cells_in: caption\n", want: errNoDrawingStyle},
		{name: "a length counted in cells at a style in no rem", original: "    cells: 4\n    terminal: true\n", replacement: "    cells: 4\n    terminal: true\n    cells_in: body\n", want: errDrawnUnit},
		{name: "a room less a side the file names no length", original: "sides: [gutter, tab_stop]", replacement: "sides: [gutter, margin]", want: errUnknownSide},
		{name: "a room less a side in neither rem nor cells", original: "sides: [gutter, tab_stop]", replacement: "sides: [gutter, code_in_words]", want: errSideUnit},
		{name: "a room counted in cells at no text style of the file", original: "    cells_in: reading\ncounts:", replacement: "    cells_in: caption\ncounts:", want: errNoDrawingStyle},
		{name: "a room across no screen", original: "    screen: 24.375\n", replacement: "", want: errMissing},
		{name: "a face named as a colour is", original: "name: reading_face", replacement: "name: accent", want: errNamedTwice},
		{name: "a text style drawn in no face of the file", original: "face: reading_face\n", replacement: "face: other_face\n", want: errUnknownFace},
		{
			name: "a text style drawn in a face with no upright file of its weight", original: readingFileLines, replacement: "",
			want: errNoFileOfWeight,
		},
		{
			name: "two files of one weight and slant", original: readingFileLines, replacement: readingFileLines + "      - weight: 400\n        italic: true\n        path: fonts/other.woff2\n",
			want: errTwoFiles,
		},
		{name: "a gradient from a colour the file does not name", original: "  from: accent\n", replacement: "  from: border\n", want: errUnknownColour},
		{name: "a gradient to a colour the file does not name", original: "  to: text\n", replacement: "  to: border\n", want: errUnknownColour},
		{name: "a gradient that says nothing of what it is for", original: "  about: the name, letter by letter\n", replacement: "", want: errNoAbout},
		{name: "a gradient's tones left out", original: "  tones: 3\n", replacement: "", want: errMissing},
		{name: "a gradient of no tones", original: "  tones: 3\n", replacement: "  tones: 0\n", want: errNotPositive},
		{name: "a group kept apart at 256 colours of a colour the file does not name", original: "page_blends:\n", replacement: "indexed_apart:\n  - about: two colours\n    colours: [text, border]\npage_blends:\n", want: errUnknownColour},
		{name: "a group kept apart at 256 colours that says nothing of what it is for", original: "page_blends:\n", replacement: "indexed_apart:\n  - colours: [text, accent]\npage_blends:\n", want: errNoAbout},
		{name: "a mix of a colour the file does not name", original: "toward: text", replacement: "toward: border", want: errUnknownColour},
		{name: "a mix beyond the whole", original: "share: 0.2", replacement: "share: 1.5", want: errStrengthBeyond},
		{name: "a mix's share left out", original: "    share: 0.2\n", replacement: "", want: errMissing},
		{name: "a mix named as a colour is", original: "name: soft", replacement: "name: text", want: errNamedTwice},
		{name: "a family of no name", original: "[Mono Face, 3270, Monospace]", replacement: `["", monospace]`, want: errBadFamily},
		{name: "a family that would close its quotes", original: "[Mono Face, 3270, Monospace]", replacement: `["Mono\"; } body {", monospace]`, want: errBadFamily},
		{name: "a face that says nothing of what it is for", original: "    about: the one face\n", replacement: "", want: errNoAbout},
		{name: "a text style's size left out", original: "    size: 1\n", replacement: "", want: errMissing},
		{name: "a text style of no size", original: "    size: 1\n", replacement: "    size: 0\n", want: errNotPositive},
		{name: "a weight between a face's", original: "    weight: 400\n", replacement: "    weight: 450\n", want: errBadWeight},
		{name: "a weight beyond the heaviest", original: "    weight: 400\n", replacement: "    weight: 1000\n", want: errBadWeight},
		{name: "a weight of none", original: "    weight: 400\n", replacement: "    weight: 0\n", want: errBadWeight},
		{name: "a length with its unit written", original: "rem: 1.5", replacement: "rem: 1.5rem", want: errNotRemNumber},
		{name: "a length written as a string", original: "rem: 1.5", replacement: `rem: "1.5"`, want: errNotRemNumber},
		{name: "a length of no number", original: "rem: 1.5", replacement: "rem: !!float nan", want: errNotRemNumber},
		{name: "a length of no end", original: "rem: 1.5", replacement: "rem: !!float inf", want: errNotRemNumber},
		{name: "a length named as a text style's line is", original: "name: row", replacement: "name: type_body_line", want: errNamedTwice},
		{name: "a length named as a text style's weight is", original: "name: row", replacement: "name: type_body_weight", want: errNamedTwice},
		{name: "a length of no rem", original: "rem: 1.5", replacement: "rem: 0", want: errNotPositive},
		{name: "a length less than none", original: "rem: 1.5", replacement: "rem: -1.5", want: errNotPositive},
		{name: "a length's rem left out", original: "    rem: 1.5\n", replacement: "", want: errUnitCount},
		{name: "a length in rem and in cells", original: "    rem: 1.5\n", replacement: "    rem: 1.5\n    cells: 2\n", want: errUnitCount},
		{name: "a length in cells and in em", original: "    cells: 1\n", replacement: "    cells: 1\n    em: 1\n", want: errUnitCount},
		{name: "a share of a grid in rem too", original: "    fr: 3\n", replacement: "    fr: 3\n    rem: 1\n", want: errUnitCount},
		{name: "a length of no share of its text", original: "em: 0.9375", replacement: "em: 0", want: errNotPositive},
		{name: "a share of none of a grid", original: "fr: 3", replacement: "fr: 0", want: errNotPositive},
		{name: "a share of part of a grid's room", original: "fr: 3", replacement: "fr: 1.5", want: errNotWholeNumber},
		{name: "a mix under its least contrast", original: "    share: 0.2\n", replacement: "    share: 0.2\n    least_contrast: {ratio: 21, over: [background]}\n", want: errUnderContrast},
		{name: "a length of no cells", original: "cells: 1", replacement: "cells: 0", want: errNotPositive},
		{name: "a length in rem a terminal lays out by", original: "    rem: 1.5\n", replacement: "    rem: 1.5\n    terminal: true\n", want: errTerminalUnit},
		{name: "a length in em a terminal lays out by", original: "    em: 0.9375\n", replacement: "    em: 0.9375\n    terminal: true\n", want: errTerminalUnit},
		{name: "a length of part of a cell", original: "cells: 1", replacement: "cells: 1.5", want: errNotWholeNumber},
		{name: "a length named as a colour is", original: "name: row", replacement: "name: text", want: errNamedTwice},
		{name: "a length named as the face's property is", original: "name: row", replacement: "name: face", want: errNamedTwice},
		{name: "a length named as a text style's property is", original: "name: row", replacement: "name: type_body_size", want: errNamedTwice},
		{name: "a time that takes none", original: "milliseconds: 1060", replacement: "milliseconds: 0", want: errNotPositive},
		{name: "a time with its unit written", original: "milliseconds: 1060", replacement: "milliseconds: 1060ms", want: errNotWholeNumber},
		{name: "a time written as a string", original: "milliseconds: 1060", replacement: `milliseconds: "1060"`, want: errNotWholeNumber},
		{name: "a time's milliseconds left out", original: "    milliseconds: 1060\n", replacement: "", want: errMissing},
		{name: "a time named as a length is", original: "name: blink", replacement: "name: row", want: errNamedTwice},
		{name: "a share of none of the screen", original: "percent: 33", replacement: "percent: 0", want: errNotPositive},
		{name: "a share beyond the screen", original: "percent: 33", replacement: "percent: 101", want: errShareBeyondScreen},
		{name: "a share of part of a percent", original: "percent: 33", replacement: "percent: 33.5", want: errNotWholeNumber},
		{name: "a share's percent left out", original: "    percent: 33\n", replacement: "", want: errMissing},
		{name: "a count of none", original: "count: 3", replacement: "count: 0", want: errNotPositive},
		{name: "a count of part of a thing", original: "count: 3", replacement: "count: 2.5", want: errNotWholeNumber},
		{name: "a count left out", original: "    count: 3\n", replacement: "", want: errMissing},
		{name: "a share named as a length is", original: "name: reading_line", replacement: "name: row", want: errNamedTwice},
		{name: "a blend named as the face's property is", original: "name: tint", replacement: "name: face", want: errNamedTwice},
		{name: "a weight of part of a hundred", original: "    weight: 400\n", replacement: "    weight: 400.5\n", want: errNotWholeNumber},
		{name: "a blend named as the page's own colour is", original: "name: tint", replacement: "name: background", want: errNamedTwice},
		{name: "a layer that says nothing of what it is for", original: "    about: what sticks to the top\n", replacement: "", want: errNoAbout},
		{name: "a layer named twice", original: "name: sheet", replacement: "name: row", want: errNamedTwice},
		{name: "a layer whose name is no word", original: "name: sheet", replacement: "name: Sheet-2", want: errBadName},
		{name: "a file of a weight no text style is drawn in", original: faceFileLines, replacement: faceFileLines + "      - weight: 700\n        path: fonts/mono-face-bold.woff2\n", want: errUnusedWeight},
		{name: "a file's weight between a face's", original: "    - weight: 400\n", replacement: "    - weight: 450\n", want: errBadWeight},
		{name: "a file's weight left out", original: "      - weight: 400\n        path:", replacement: "      - path:", want: errMissing},
		{name: "a file of the face that is no woff2", original: "mono-face.woff2", replacement: "mono-face.ttf", want: errNotWoff2},
		{name: "a file's path that would close its quotes", original: "fonts/mono-face.woff2", replacement: `'fonts/mono"); } body {.woff2'`, want: errBadFilePath},
		{name: "a file out of the tokens' folder", original: "fonts/mono-face.woff2", replacement: "../mono-face.woff2", want: errBadFilePath},
		{name: "files of a generic family", original: "[Mono Face, 3270, Monospace]", replacement: "[Monospace, Mono Face]", want: errGenericFamily},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := strings.Replace(fixtureTokens, testCase.original, testCase.replacement, 1)
			if written == fixtureTokens {
				test.Fatalf("the fixture holds no %q", testCase.original)
			}
			_, err := readTokens([]byte(written))
			if !errors.Is(err, testCase.want) {
				test.Errorf("readTokens = %v, want %v", err, testCase.want)
			}
		})
	}
}

// The fixture's file of its first face, at its weight, after which a test writes another; and the upright file of its
// face for reading
const (
	faceFileLines    = "      - weight: 400\n        path: fonts/mono-face.woff2\n"
	readingFileLines = "      - weight: 400\n        path: fonts/reading.woff2\n"
)

// The fixture's files of its faces, from the repository's root
// Where the fixture's face is measured from in a fixture's root, and the repository's own face a test writes there, a
// monospace one of letters 600 units wide of 1000 to the em
const (
	measuredFixture  = "design/fonts/mono-face.ttf"
	realMeasuredFace = "../../design/fonts/jetbrains-mono/JetBrainsMono-Regular.ttf"
)

func faceFilePaths() []string {
	return []string{"design/fonts/mono-face.woff2", "design/fonts/reading.woff2", "design/fonts/reading-italic.woff2"}
}

// The fixture's last lines of its colours text and accent, after which a test writes the least contrast each needs
const (
	textLast   = "    basic: own\n"
	accentLast = "    dark: \"#ff8700\"\n    basic: 3\n"
)

// needing is the fixture with the least contrast its colours text and accent each need written under them.
func needing(test *testing.T, text, accent string) []byte {
	test.Helper()
	return []byte(writtenAfter(test, writtenAfter(test, fixtureTokens, textLast, text), accentLast, accent))
}

// writtenAfter is a file of tokens with lines written after the lines that end a colour.
func writtenAfter(test *testing.T, tokens, last, lines string) string {
	test.Helper()
	if !strings.Contains(tokens, last) {
		test.Fatalf("the fixture holds no %q", last)
	}
	return strings.Replace(tokens, last, last+lines, 1)
}

// leastContrastLine is a least contrast as the file writes it under a colour.
func leastContrastLine(written string) string {
	return "    least_contrast: " + written + "\n"
}

// refusal is what a fault of a colour under its least contrast names: the colour, the ground, the theme and the
// terminal's colours.
type refusal struct {
	colour string
	ground string
	theme  string
	shown  shownIn
}

// A colour under its least contrast over a ground it names, in either theme, is refused, the fault naming the
// colour, the ground and the theme; every colour that needs one is checked, and one that reads its least passes.
func TestAColourUnderItsLeastContrastIsRefused(test *testing.T) {
	cases := []struct {
		name   string
		text   string
		accent string
		want   refusal
	}{
		{
			name: "a grey over black in the dark theme", text: leastContrastLine("{ratio: 3, over: [background]}"),
			want: refusal{colour: "text", ground: "background", theme: darkKey, shown: inTrueColour},
		},
		{
			name: "a grey over black in the light theme", text: leastContrastLine("{ratio: 4.7, over: [background]}"),
			want: refusal{colour: "text", ground: "background", theme: lightKey, shown: inTrueColour},
		},
		{
			name: "a colour that needs one after a colour that needs none", accent: leastContrastLine("{ratio: 21, over: [background]}"),
			want: refusal{colour: "accent", ground: "background", theme: darkKey, shown: inTrueColour},
		},
		{
			name: "the second colour that needs one, the first passing, a ratio of 21:1 taken",
			text: leastContrastLine("{ratio: 1.5, over: [accent]}"), accent: leastContrastLine("{ratio: 21, over: [background]}"),
			want: refusal{colour: "accent", ground: "background", theme: darkKey, shown: inTrueColour},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			_, err := readTokens(needing(test, testCase.text, testCase.accent))
			var fault underContrast
			if !errors.As(err, &fault) {
				test.Fatalf("readTokens = %v, want %q under its least contrast", err, testCase.want.colour)
			}
			if got := (refusal{colour: fault.colour, ground: fault.ground, theme: fault.theme, shown: fault.shown}); got != testCase.want {
				test.Errorf("readTokens refused %+v, want %+v", got, testCase.want)
			}
		})
	}
}

// A colour that reads its least contrast over each ground it names, each theme's over that theme's ground, passes:
// the fixture's accent over text, which reads in the dark theme only over the dark theme's black.
func TestAColourAtItsLeastContrastPasses(test *testing.T) {
	if _, err := readTokens(needing(test, "", leastContrastLine("{ratio: 4.5, over: [background, text]}"))); err != nil {
		test.Errorf("readTokens = %v, want no fault", err)
	}
}

// The fixture's text's two values, and its page's black in the light theme with the line before it
const (
	textValues      = "    light: \"#767676\"\n    dark: \"#000000\"\n"
	lightBackground = "  about: the page itself\n  light: \"#000000\"\n"
)

// A colour whose shade at 256 colours reads under its least contrast over its ground's shade there is refused, though
// its whole colour reads it, the fault naming the colour, the ground, the theme and 256 colours: white over the near
// black #070707 reads 20.14:1, but 256 colours show that black as #080808, and no shade reads whiter.
func TestAShadeUnderItsLeastContrastOnAnIndexedTerminalIsRefused(test *testing.T) {
	written := string(needing(test, "", leastContrastLine("{ratio: 20.1, over: [background]}")))
	written = strings.Replace(written, accentValues, "    light: \"#ffffff\"\n    dark: \"#ffffff\"\n", 1)
	written = strings.Replace(written, lightBackground, "  about: the page itself\n  light: \"#070707\"\n", 1)
	read, err := readTokens([]byte(written))
	if err != nil {
		test.Fatalf("readTokens = %v, want no fault in true colour", err)
	}
	_, err = paletteOf(read)
	var fault underContrast
	if !errors.As(err, &fault) {
		test.Fatalf("paletteOf = %v, want the accent under its least contrast", err)
	}
	want := refusal{colour: "accent", ground: backgroundName, theme: lightKey, shown: atIndexed}
	if got := (refusal{colour: fault.colour, ground: fault.ground, theme: fault.theme, shown: fault.shown}); got != want {
		test.Errorf("paletteOf refused %+v, want %+v", got, want)
	}
}

// The fixture's page, black in each theme
const fixtureBackground = "background:\n  about: the page itself\n  light: \"#000000\"\n  dark: \"#000000\"\n"

// A colour takes the nearest of xterm's 256 where it reads the colour's least contrast; where it does not, the
// nearest to the eye of those that do, in each theme.
func TestAColourTakesTheNearestShadeThatReadsItsLeastContrast(test *testing.T) {
	cases := []struct {
		name       string
		background string
		text       string
		least      string
		want       uint8
	}{
		{
			// 121 needs 4.7:1 over black, which the nearest, the grey of 118, misses at 4.62:1; the grey of 128 holds it
			name: "a grey a step lighter", background: fixtureBackground, text: "\"#797979\"", least: "{ratio: 4.7, over: [background]}", want: 244,
		},
		{
			// the teal needs 4.5:1 over the grey of 238, which its nearest, #008787, misses; of those that read it the
			// nearest to the eye is the teal #005f5f, where the nearest by channels is the blue #005f87
			name: "a teal that stays teal", background: "background:\n  about: the page itself\n  light: \"#eeeeee\"\n  dark: \"#eeeeee\"\n",
			text: "\"#00757c\"", least: "{ratio: 4.5, over: [background]}", want: 23,
		},
		{
			// the nearest by channels, #875fd7, where the nearest to the eye would be #8700ff
			name: "a colour that needs nothing keeps its nearest", background: fixtureBackground, text: "\"#8230e7\"", least: "{ratio: 1.5, over: [background]}", want: 98,
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := string(needing(test, leastContrastLine(testCase.least), ""))
			written = strings.Replace(written, textValues, "    light: "+testCase.text+"\n    dark: "+testCase.text+"\n", 1)
			shades := shadesOf(test, strings.Replace(written, fixtureBackground, testCase.background, 1))
			if got := shades["text"]; got.light.indexed != testCase.want || got.dark.indexed != testCase.want {
				test.Errorf("the text's indices = %d in light, %d in dark, want %d", got.light.indexed, got.dark.indexed, testCase.want)
			}
		})
	}
}

// A least contrast over a ground the file lists after its colour is refused at 256 colours, though it reads whole: the
// shades are picked in the file's order, so a ground's must be picked before the colours that need a contrast over it.
func TestAContrastOverAGroundListedAfterItsColourIsRefused(test *testing.T) {
	read, err := readTokens(needing(test, leastContrastLine("{ratio: 1.5, over: [accent]}"), ""))
	if err != nil {
		test.Fatalf("readTokens = %v, want no fault in true colour", err)
	}
	if _, err := paletteOf(read); !errors.Is(err, errGroundListedAfter) {
		test.Errorf("paletteOf = %v, want %v", err, errGroundListedAfter)
	}
}

// A colour of a group whose nearest index an earlier colour of the group holds, and which needs nothing else, takes
// the nearest free index by its channels, as it would with none taken: of #8bd5ca and #91d7e3, both nearest #87d7d7,
// the second takes #87d7ff, where the nearest to the eye would be the greyer #afd7d7.
func TestAColourMovedByItsGroupAloneTakesTheNearestFreeByItsChannels(test *testing.T) {
	const cyans = "" +
		"  - name: first\n    about: a colour of the group\n    light: \"#8bd5ca\"\n    dark: \"#8bd5ca\"\n    basic: 6\n" +
		"  - name: second\n    about: a colour of the group\n    light: \"#91d7e3\"\n    dark: \"#91d7e3\"\n    basic: 6\n"
	const group = "indexed_apart:\n  - about: two colours a reader tells apart\n    colours: [first, second]\n"
	written := writtenAfter(test, fixtureTokens, accentLast, cyans)
	second := shadesOf(test, strings.Replace(written, "page_blends:\n", group+"page_blends:\n", 1))["second"]
	const nearestFree = 117
	if second.light.indexed != nearestFree || second.dark.indexed != nearestFree {
		test.Errorf("the second's indices = %d in light, %d in dark, want %d", second.light.indexed, second.dark.indexed, nearestFree)
	}
}

// A mix may start from an end of the gradient, and is then the mix of the colour that end is: the fixture's soft mix
// of the gradient's start is the one of the accent.
func TestAMixOfAnEndOfTheGradientIsTheMixOfItsColour(test *testing.T) {
	ofAccent, err := readTokens([]byte(fixtureTokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	ofStart, err := readTokens([]byte(strings.Replace(fixtureTokens, "    of: accent\n", "    of: gradient_start\n", 1)))
	if err != nil {
		test.Fatalf("readTokens(a mix of the gradient's start) = %v, want no fault", err)
	}
	if got, want := ofStart.page.mixes[0].values, ofAccent.page.mixes[0].values; got != want {
		test.Errorf("the mix of the gradient's start = %v, want the accent's, %v", got, want)
	}
}

// A colour with a hue keeps one at 256 colours, in each theme, though a grey lies nearer: #4b2d6e, nearest the grey of
// 78, takes a colour of the cube.
func TestAColourWithAHueIsNeverPickedAsAGrey(test *testing.T) {
	shades := shadesOf(test, strings.Replace(fixtureTokens, accentValues, "    light: \"#4b2d6e\"\n    dark: \"#4b2d6e\"\n", 1))
	cases := []struct {
		theme string
		got   uint8
	}{
		{theme: lightKey, got: shades["accent"].light.indexed},
		{theme: darkKey, got: shades["accent"].dark.indexed},
	}
	for _, testCase := range cases {
		test.Run(testCase.theme, func(test *testing.T) {
			if picked := indexedColour(testCase.got); picked.R == picked.G && picked.G == picked.B {
				test.Errorf("the accent's index = %d, the grey %v, want a colour of a hue", testCase.got, picked)
			}
		})
	}
}

// A least contrast written wrong is refused: over a ground the file does not name, over none, and a ratio no two
// colours have, left out among them.
func TestALeastContrastWrittenWrongIsRefused(test *testing.T) {
	cases := []struct {
		name string
		text string
		want error
	}{
		{name: "a ground the file does not name", text: "{ratio: 3, over: [border]}", want: errUnknownGround},
		{name: "no ground", text: "{ratio: 3, over: []}", want: errNoGround},
		{name: "a ratio of none", text: "{ratio: 1, over: [accent]}", want: errRatioBeyond},
		{name: "a ratio beyond black on white", text: "{ratio: 22, over: [accent]}", want: errRatioBeyond},
		{name: "a ratio left out", text: "{over: [accent]}", want: errMissing},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			_, err := readTokens(needing(test, leastContrastLine(testCase.text), ""))
			if !errors.Is(err, testCase.want) {
				test.Errorf("readTokens = %v, want %v", err, testCase.want)
			}
		})
	}
}

// Contrast is read as WCAG 2 reads it, whichever colour is first: on the line of sRGB near black, on its curve above.
func TestContrastIsWCAGs(test *testing.T) {
	// the contrast is read to the hundredth, as WCAG's examples write it
	const hundredths = 100
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	black := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	cases := []struct {
		name   string
		first  color.RGBA
		second color.RGBA
		want   float64
	}{
		{name: "white on black", first: white, second: black, want: 21},
		{name: "black on white", first: black, second: white, want: 21},
		{name: "the grey that reads 4.54:1 on white", first: color.RGBA{R: 118, G: 118, B: 118, A: 255}, second: white, want: 4.54},
		{name: "a dark grey on black, on the curve", first: color.RGBA{R: 51, G: 51, B: 51, A: 255}, second: black, want: 1.66},
		{name: "a near black on black, on the line", first: color.RGBA{R: 10, G: 10, B: 10, A: 255}, second: black, want: 1.06},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := math.Round(contrast(testCase.first, testCase.second)*hundredths) / hundredths; got != testCase.want {
				test.Errorf("contrast(%v, %v) = %v, want %v", testCase.first, testCase.second, got, testCase.want)
			}
		})
	}
}

// The check finds a generated file out of step with its tokens, the palette or the stylesheet, and passes the
// files the tokens make.
func TestTheCheckFindsAGeneratedFileOutOfStep(test *testing.T) {
	root := fixtureRoot(test)
	for _, path := range faceFilePaths() {
		writeFixture(test, filepath.Join(root, path), "")
	}
	if code := run([]string{writeFlag}, root); code != succeeded {
		test.Fatalf("writing = exit %d, want %d", code, succeeded)
	}
	cases := []struct {
		name   string
		path   string
		change func(generated string) string
		want   int
	}{
		{name: "the files the tokens make", path: palettePath, change: func(generated string) string { return generated }, want: succeeded},
		{name: "a palette edited by hand", path: palettePath, change: func(generated string) string { return generated + "\n// edited\n" }, want: failed},
		{name: "the fonts edited by hand", path: fontsPath, change: func(generated string) string { return generated + "\n// edited\n" }, want: failed},
		{name: "a stylesheet edited by hand", path: stylesheetPath, change: func(generated string) string { return generated + "\n/* edited */\n" }, want: failed},
		{name: "the terminal's lengths edited by hand", path: cellsPath, change: func(generated string) string { return generated + "\n// edited\n" }, want: failed},
		{name: "a drawing's lengths edited by hand", path: drawnPath, change: func(generated string) string { return generated + "\n// edited\n" }, want: failed},
		{name: "the terminal's shares of a grid edited by hand", path: gridPath, change: func(generated string) string { return generated + "\n// edited\n" }, want: failed},
		{name: "the terminal's counts edited by hand", path: countsPath, change: func(generated string) string { return generated + "\n// edited\n" }, want: failed},
		{name: "the terminal's shares edited by hand", path: sharesPath, change: func(generated string) string { return generated + "\n// edited\n" }, want: failed},
		{name: "the script's shares edited by hand", path: sharesScriptPath, change: func(generated string) string { return generated + "\n// edited\n" }, want: failed},
		{name: "the script's times edited by hand", path: timesPath, change: func(generated string) string { return generated + "\n// edited\n" }, want: failed},
		{name: "the script's colours edited by hand", path: coloursScriptPath, change: func(generated string) string { return generated + "\n// edited\n" }, want: failed},
		{name: "Typst's tokens edited by hand", path: typstTokensPath, change: func(generated string) string { return generated + "\n// edited\n" }, want: failed},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			generatedPath := filepath.Join(root, testCase.path)
			generated, err := os.ReadFile(generatedPath)
			if err != nil {
				test.Fatalf("read %s: %v", generatedPath, err)
			}
			writeFixture(test, generatedPath, testCase.change(string(generated)))
			if code := run(nil, root); code != testCase.want {
				test.Errorf("the check = exit %d, want %d", code, testCase.want)
			}
			writeFixture(test, generatedPath, string(generated))
		})
	}
}

// A generated file that stands no more is found out of step too, not read as empty.
func TestTheCheckFindsAGeneratedFileMissing(test *testing.T) {
	root := fixtureRoot(test)
	for _, path := range faceFilePaths() {
		writeFixture(test, filepath.Join(root, path), "")
	}
	if code := run([]string{writeFlag}, root); code != succeeded {
		test.Fatalf("writing = exit %d, want %d", code, succeeded)
	}
	if err := os.Remove(filepath.Join(root, timesPath)); err != nil {
		test.Fatalf("remove %s: %v", timesPath, err)
	}
	if code := run(nil, root); code != failed {
		test.Errorf("the check with no %s = exit %d, want %d", timesPath, code, failed)
	}
}

// A file of a face the tokens name and the repository lacks is refused, any face's, and nothing is written: the page
// would ask for a file the build never holds, and show a stand-in face.
func TestAFileOfAFaceMissingIsRefused(test *testing.T) {
	for _, missing := range faceFilePaths() {
		test.Run(missing, func(test *testing.T) {
			root := fixtureRoot(test)
			for _, path := range slices.DeleteFunc(faceFilePaths(), func(path string) bool { return path == missing }) {
				writeFixture(test, filepath.Join(root, path), "")
			}
			if code := run([]string{writeFlag}, root); code != failed {
				test.Errorf("writing with no %s = exit %d, want %d", missing, code, failed)
			}
			if _, err := os.Stat(filepath.Join(root, stylesheetPath)); !errors.Is(err, os.ErrNotExist) {
				test.Errorf("stat %s = %v, want it not written", stylesheetPath, err)
			}
		})
	}
}

// fixtureRoot is a repository holding the fixture's tokens and letters and the folders the generated files go to, and
// no file of a face.
func fixtureRoot(test *testing.T) string {
	test.Helper()
	root := test.TempDir()
	writeFixture(test, filepath.Join(root, tokensPath), fixtureTokens)
	writeFixture(test, filepath.Join(root, lettersPath), fixtureLetters)
	measured, err := os.ReadFile(realMeasuredFace)
	if err != nil {
		test.Fatalf("read the face measured: %v", err)
	}
	writeFixture(test, filepath.Join(root, measuredFixture), string(measured))
	for _, folder := range []string{filepath.Dir(palettePath), filepath.Dir(stylesheetPath), filepath.Dir(typstTokensPath)} {
		if err := os.MkdirAll(filepath.Join(root, folder), 0o750); err != nil {
			test.Fatalf("make the folder %s: %v", folder, err)
		}
	}
	return root
}

// shadesOf are the shades of a file's colours and blends, by name.
func shadesOf(test *testing.T, tokens string) map[string]themedShade {
	read, err := readTokens([]byte(tokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	palette, err := paletteOf(read)
	if err != nil {
		test.Fatalf("paletteOf(fixture) = %v, want no fault", err)
	}
	shades := map[string]themedShade{}
	for _, worked := range palette {
		shades[worked.name] = worked.shades
	}
	return shades
}

// gradientTonesOf are the tones of a file's gradient, in order.
func gradientTonesOf(test *testing.T, tokens string) []themedShade {
	test.Helper()
	read, err := readTokens([]byte(tokens))
	if err != nil {
		test.Fatalf("readTokens(fixture) = %v, want no fault", err)
	}
	palette, err := paletteOf(read)
	if err != nil {
		test.Fatalf("paletteOf(fixture) = %v, want no fault", err)
	}
	return gradientShades(read.gradient, palette)
}

func writeFixture(test *testing.T, path, text string) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		test.Fatalf("make the folder of %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		test.Fatalf("write %s: %v", path, err)
	}
}
