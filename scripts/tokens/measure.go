package main

import (
	"errors"
	"fmt"
	"io/fs"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// The faults of a face's measures read from its files.
var (
	errNoOutlines      = errors.New("a face's file the generator reads no letters from")
	errCutsDisagree    = errors.New("a face whose cuts' letters stand at different measures")
	errNoMeasuredGlyph = errors.New("a face's file with no glyph of the letter its advance is read from")
)

// measuredLetter is the letter a face's advance is read from: in a monospace face every letter's advance is one
const measuredLetter = 'M'

// unreadOutlines is the fault of a face's file the font library reads no letters from, with what it says
const unreadOutlines = "%w: %w: %s: %w"

// A line box centres a face's ascent and descent, so its baseline stands half their difference below the line's middle
const lineHalves = 2

// faceMeasure is what a drawing lays a monospace face's letters out by, in ems: the advance, each letter's width, and
// how far below the middle of a line the face's baseline stands, as a line box sets it.
type faceMeasure struct {
	advance  remSize
	baseline remSize
}

// measureFaces reads each face's measures from the files it is measured from, in ems of the face's units to the em,
// which every cut must agree on, as a monospace face's grid needs.
func measureFaces(folder fs.FS, faces []readFace) error {
	for index := range faces {
		for cut, file := range faces[index].measured {
			measure, err := measureOf(folder, file)
			if err != nil {
				return err
			}
			if cut > 0 && faces[index].measure != measure {
				return fmt.Errorf("%w: %w: the face %q measures %+v ems in %s, and %+v in a cut before it",
					errTokens, errCutsDisagree, faces[index].name, measure, file, faces[index].measure)
			}
			faces[index].measure = measure
		}
	}
	return nil
}

// measureOf is the measures of a face's file: the measured letter's advance, and the baseline's place under a line's
// middle, in ems.
func measureOf(folder fs.FS, file string) (faceMeasure, error) {
	data, err := fs.ReadFile(folder, file)
	if err != nil {
		return faceMeasure{}, fmt.Errorf(missingFaceFile, errTokens, tokensPath, file, err)
	}
	parsed, err := sfnt.Parse(data)
	if err != nil {
		return faceMeasure{}, fmt.Errorf(unreadOutlines, errTokens, errNoOutlines, file, err)
	}
	var buffer sfnt.Buffer
	glyph, err := parsed.GlyphIndex(&buffer, measuredLetter)
	if err != nil || glyph == 0 {
		return faceMeasure{}, fmt.Errorf("%w: %w: %s holds no %q", errTokens, errNoMeasuredGlyph, file, measuredLetter)
	}
	units := parsed.UnitsPerEm()
	// at a size of its own units to the em, a glyph's advance and the face's metrics are in those units
	size := fixed.I(int(units))
	advance, err := parsed.GlyphAdvance(&buffer, glyph, size, font.HintingNone)
	if err != nil {
		return faceMeasure{}, fmt.Errorf(unreadOutlines, errTokens, errNoOutlines, file, err)
	}
	metrics, err := parsed.Metrics(&buffer, size, font.HintingNone)
	if err != nil {
		return faceMeasure{}, fmt.Errorf(unreadOutlines, errTokens, errNoOutlines, file, err)
	}
	baseline := float64(metrics.Ascent.Round()-metrics.Descent.Round()) / lineHalves
	return faceMeasure{advance: remSize(float64(advance.Round()) / float64(units)), baseline: remSize(baseline / float64(units))}, nil
}
