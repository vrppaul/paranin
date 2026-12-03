package main

import (
	"errors"
	"fmt"
	"io/fs"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// The faults of a face's advance read from its files.
var (
	errNoOutlines      = errors.New("a face's file the generator reads no letters from")
	errCutsDisagree    = errors.New("a face whose cuts' letters stand at different advances")
	errNoMeasuredGlyph = errors.New("a face's file with no glyph of the letter its advance is read from")
)

// measuredLetter is the letter a face's advance is read from: in a monospace face every letter's advance is one
const measuredLetter = 'M'

// unreadOutlines is the fault of a face's file the font library reads no letters from, with what it says
const unreadOutlines = "%w: %w: %s: %w"

// measureAdvances reads each face's advance from the files it is measured from, in ems: the letter's advance in the
// face's units over its units to the em, which every cut must agree on, as a monospace face's grid needs.
func measureAdvances(folder fs.FS, faces []readFace) error {
	for index := range faces {
		for _, file := range faces[index].measured {
			advance, err := advanceOf(folder, file)
			if err != nil {
				return err
			}
			if faces[index].advance != 0 && faces[index].advance != advance {
				return fmt.Errorf("%w: %w: the face %q stands at %v ems in %s, and at %v in a cut before it",
					errTokens, errCutsDisagree, faces[index].name, advance, file, faces[index].advance)
			}
			faces[index].advance = advance
		}
	}
	return nil
}

// advanceOf is the advance of the measured letter in a face's file, in ems.
func advanceOf(folder fs.FS, file string) (remSize, error) {
	data, err := fs.ReadFile(folder, file)
	if err != nil {
		return 0, fmt.Errorf(missingFaceFile, errTokens, tokensPath, file, err)
	}
	parsed, err := sfnt.Parse(data)
	if err != nil {
		return 0, fmt.Errorf(unreadOutlines, errTokens, errNoOutlines, file, err)
	}
	var buffer sfnt.Buffer
	glyph, err := parsed.GlyphIndex(&buffer, measuredLetter)
	if err != nil || glyph == 0 {
		return 0, fmt.Errorf("%w: %w: %s holds no %q", errTokens, errNoMeasuredGlyph, file, measuredLetter)
	}
	units := parsed.UnitsPerEm()
	// at a size of its own units to the em, a glyph's advance is its width in those units
	advance, err := parsed.GlyphAdvance(&buffer, glyph, fixed.I(int(units)), font.HintingNone)
	if err != nil {
		return 0, fmt.Errorf(unreadOutlines, errTokens, errNoOutlines, file, err)
	}
	return remSize(float64(advance.Round()) / float64(units)), nil
}
