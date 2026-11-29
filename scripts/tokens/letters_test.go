package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// A file of one font of two rows, with a glyph drawn as another
const fixtureLetters = `fonts:
  - font: block
    about: a font of two rows
    rows: 2
    glyphs:
      "A":
        - "█▀█"
        - "█▀█"
      "O":
        - "█▀█"
        - "█▄█"
      "-":
        - "   "
        - "▄▄▄"
    same:
      "0": "O"
`

// A glyph of a file is refused where it has a fault, the fault named; nothing is written from letters the faces would
// draw wrong.
func TestAFaultyFileOfLettersIsRefused(test *testing.T) {
	cases := []struct {
		name        string
		original    string
		replacement string
		want        error
	}{
		{name: "a key the file has no place for", original: "    rows: 2\n", replacement: "    rows: 2\n    height: 2\n", want: errLetters},
		{name: "a font with no name", original: "font: block", replacement: `font: ""`, want: errBadName},
		{name: "a font that says nothing of what it is for", original: "    about: a font of two rows\n", replacement: "", want: errNoAbout},
		{name: "a font with no rows", original: "    rows: 2\n", replacement: "    rows: 0\n", want: errNoRows},
		{name: "a glyph of fewer rows than its font", original: "        - \"█▀█\"\n        - \"█▄█\"\n", replacement: "        - \"█▀█\"\n", want: errGlyphRows},
		{name: "a glyph of more rows than its font", original: "        - \"   \"\n        - \"▄▄▄\"\n", replacement: "        - \"   \"\n        - \"▄▄▄\"\n        - \"▄▄▄\"\n", want: errGlyphRows},
		{name: "a glyph whose rows differ in width", original: "        - \"█▄█\"\n", replacement: "        - \"█▄\"\n", want: errRowWidths},
		{name: "a cell no font draws", original: "        - \"▄▄▄\"\n", replacement: "        - \"▄=▄\"\n", want: errBadCell},
		{name: "a key of two letters", original: `"A":`, replacement: `"AB":`, want: errKeyNotOneLetter},
		{name: "a key of no letter", original: `"A":`, replacement: `"":`, want: errKeyNotOneLetter},
		{name: "a key beyond ASCII of two letters", original: `"A":`, replacement: `"ЖЖ":`, want: errKeyNotOneLetter},
		{name: "a lower-case letter", original: `"A":`, replacement: `"a":`, want: errLowerCaseKey},
		{name: "a lower-case letter beyond ASCII", original: `"A":`, replacement: `"ж":`, want: errLowerCaseKey},
		{name: "a letter drawn as one the font does not draw", original: `"0": "O"`, replacement: `"0": "Q"`, want: errAliasOfUndrawn},
		{name: "a letter drawn as a letter itself drawn as another", original: `"0": "O"`, replacement: "\"0\": \"O\"\n      \"5\": \"0\"", want: errAliasOfUndrawn},
		{name: "a letter both drawn and drawn as another", original: `"0": "O"`, replacement: `"A": "O"`, want: errDrawnAndAliased},
		{name: "a letter drawn as a lower-case one", original: `"0": "O"`, replacement: `"0": "o"`, want: errLowerCaseKey},
		{name: "two fonts of one name", original: "fonts:\n", replacement: "fonts:\n" + strings.TrimPrefix(fixtureLetters, "fonts:\n"), want: errNamedTwice},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if !strings.Contains(fixtureLetters, testCase.original) {
				test.Fatalf("the fixture lacks %q", testCase.original)
			}
			faulty := strings.Replace(fixtureLetters, testCase.original, testCase.replacement, 1)
			_, err := readLetters([]byte(faulty))
			if !errors.Is(err, testCase.want) {
				test.Errorf("readLetters(%s) = %v, want %v", testCase.name, err, testCase.want)
			}
		})
	}
}

// A letter drawn as another is the other's glyph, in the font that draws it.
func TestALetterDrawnAsAnotherTakesItsGlyph(test *testing.T) {
	fonts, err := readLetters([]byte(fixtureLetters))
	if err != nil {
		test.Fatalf("readLetters(fixture) = %v, want no fault", err)
	}
	if got, want := fonts[0].glyphs['0'], fonts[0].glyphs['O']; !slices.Equal(got, want) {
		test.Errorf("the glyph of 0 = %q, want %q", got, want)
	}
}
