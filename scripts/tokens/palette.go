package main

import (
	"errors"
	"image/color"
	"math"
	"strings"
)

// xterm's 256 colours past its first sixteen: a cube of six levels per channel from index 16, its levels 0 and then 95
// rising by 40, then a ramp of greys from index 232, starting at 8 and rising by 10.
const (
	firstCubeIndex  = 16
	firstGreyIndex  = 232
	lastIndex       = 255
	cubeSide        = 6
	cubeLevelOffset = 55
	cubeLevelStep   = 40
	firstGreyLevel  = 8
	greyStep        = 10
)

// leastHueChroma is the chroma, the largest channel less the smallest, from which a colour has a hue a reader sees:
// Catppuccin's greys, text to crust, stay under 45 in both themes, its hues above 64.
const leastHueChroma = 60

// shade is one colour as each kind of terminal shows it: whole, as one of xterm's 256, and as one of the sixteen or the
// terminal's own.
type shade struct {
	trueColour color.RGBA
	indexed    uint8
	basic      basicValue
}

// themedShade is a shade in each theme.
type themedShade struct {
	light shade
	dark  shade
}

// worked is one colour of the palette with its shade in each theme, the colour each theme's shade at 256 colours is
// picked for, and the least contrast that shade must read, nil if none.
type worked struct {
	name          string
	about         string
	shades        themedShade
	forIndexed    themedValue[color.RGBA]
	leastContrast *leastContrast
}

// themeSide is the palette in one theme: the theme's name, its page's colour, and where a colour's shade and the
// colour its shade at 256 colours is picked for are found in it.
type themeSide struct {
	theme      string
	background color.RGBA
	shade      func(colour *worked) *shade
	forIndexed func(colour *worked) color.RGBA
}

// themeSides are the palette's two themes.
func themeSides(background themedValue[color.RGBA]) []themeSide {
	return []themeSide{
		{
			theme: lightKey, background: background.Light,
			shade:      func(colour *worked) *shade { return &colour.shades.light },
			forIndexed: func(colour *worked) color.RGBA { return colour.forIndexed.Light },
		},
		{
			theme: darkKey, background: background.Dark,
			shade:      func(colour *worked) *shade { return &colour.shades.dark },
			forIndexed: func(colour *worked) color.RGBA { return colour.forIndexed.Dark },
		},
	}
}

// codePrefix opens the name of each colour that draws a kind of word in code.
const codePrefix = "code_"

// paletteOf works out every colour, then every blend, in the file's order, and picks each one's shade at 256 colours.
// It refuses a shade there under its colour's least contrast over its grounds' shades, as checkContrasts refuses a
// whole colour.
func paletteOf(read tokens) ([]worked, error) {
	palette := make([]worked, 0, len(read.colours)+len(read.blends))
	for _, colour := range read.colours {
		palette = append(palette, worked{
			name:  colour.name,
			about: colour.about,
			shades: themedShade{
				light: shadeOf(colour.values.Light, colour.values.Light, colour.basic),
				dark:  shadeOf(colour.values.Dark, colour.values.Dark, colour.basic),
			},
			forIndexed:    colour.values,
			leastContrast: colour.leastContrast,
		})
	}
	for _, blend := range read.blends {
		light := blendShade(read.background.Light, blend.over.Light, blend.strengths.Light, blend.indexedLean, blend.basic)
		dark := blendShade(read.background.Dark, blend.over.Dark, blend.strengths.Dark, blend.indexedLean, blend.basic)
		palette = append(palette, worked{
			name:          blend.name,
			about:         blend.about,
			shades:        themedShade{light: light.shade, dark: dark.shade},
			forIndexed:    themedValue[color.RGBA]{Light: light.forIndexed, Dark: dark.forIndexed},
			leastContrast: nil,
		})
	}
	sides := themeSides(read.background)
	faults := make([]error, 0, len(sides))
	for _, side := range sides {
		pickIndices(palette, side)
		faults = append(faults, checkIndexedContrasts(palette, side))
	}
	if err := errors.Join(faults...); err != nil {
		return nil, err
	}
	return palette, nil
}

// pickIndices picks each colour's shade at 256 colours in a theme, in the file's order: the nearest of xterm's 256
// that reads its least contrast over its grounds' shades, keeps its hue where it has one, and, for a kind of code, is
// no earlier kind's, so code reads in kinds there.
func pickIndices(palette []worked, side themeSide) {
	grounds := indexedGrounds(palette, side)
	takenByCode := map[uint8]bool{}
	for position := range palette {
		colour := &palette[position]
		needs := indexedNeeds{ratio: 0, grounds: nil, hued: hasHue(side.forIndexed(colour)), taken: nil}
		if colour.leastContrast != nil {
			needs.ratio, needs.grounds = colour.leastContrast.ratio, drawnGrounds(colour.leastContrast.over, grounds)
		}
		isCode := strings.HasPrefix(colour.name, codePrefix)
		if isCode {
			needs.taken = takenByCode
		}
		picked := pickIndexed(side.forIndexed(colour), needs)
		side.shade(colour).indexed = picked
		grounds[colour.name] = indexedColour(picked)
		if isCode {
			takenByCode[picked] = true
		}
	}
}

// indexedGrounds are the shades at 256 colours of the grounds a least contrast may name in a theme, by name: each
// colour's, and the page's, whose nearest stands for the terminal's own ground, which the reader's theme sets near it.
func indexedGrounds(palette []worked, side themeSide) map[string]color.RGBA {
	background, _ := nearestIndexed(side.background, anyIndex)
	grounds := map[string]color.RGBA{backgroundName: indexedColour(background)}
	for position := range palette {
		colour := &palette[position]
		grounds[colour.name] = indexedColour(side.shade(colour).indexed)
	}
	return grounds
}

// drawnGrounds are the shades of the named grounds a terminal draws; a mix is the page's alone and has none.
func drawnGrounds(names []string, grounds map[string]color.RGBA) []color.RGBA {
	drawn := make([]color.RGBA, 0, len(names))
	for _, name := range names {
		if ground, isDrawn := grounds[name]; isDrawn {
			drawn = append(drawn, ground)
		}
	}
	return drawn
}

// indexedNeeds is what a colour's shade at 256 colours must hold: a least contrast over its grounds' shades, a hue
// where the colour has one, and an index none of the taken have.
type indexedNeeds struct {
	ratio   float64
	grounds []color.RGBA
	hued    bool
	taken   map[uint8]bool
}

// meets reports whether an index holds every need.
func (needs indexedNeeds) meets(index uint8) bool {
	if !needs.keeps(index) {
		return false
	}
	for _, ground := range needs.grounds {
		if contrast(indexedColour(index), ground) < needs.ratio {
			return false
		}
	}
	return true
}

// keeps reports whether an index is free and keeps the colour's hue, if it has one.
func (needs indexedNeeds) keeps(index uint8) bool {
	return !needs.taken[index] && (!needs.hued || !isGrey(indexedColour(index)))
}

// pickIndexed returns the index nearest the colour that holds every need; where none does, the nearest that is free
// and keeps its hue, which checkIndexedContrasts then refuses.
func pickIndexed(colour color.RGBA, needs indexedNeeds) uint8 {
	if index, found := nearestIndexed(colour, needs.meets); found {
		return index
	}
	index, _ := nearestIndexed(colour, needs.keeps)
	return index
}

// laidShade is a blend's shade in a theme and the colour its shade at 256 colours is picked for.
type laidShade struct {
	shade      shade
	forIndexed color.RGBA
}

// blendShade lays a colour over another at a strength; for 256 colours it first leans toward its colour.
func blendShade(under, over color.RGBA, strength, lean float64, basic basicValue) laidShade {
	laid := mixed(under, over, strength)
	forIndexed := mixed(laid, over, lean)
	return laidShade{shade: shadeOf(laid, forIndexed, basic), forIndexed: forIndexed}
}

// shadeOf returns a colour's shade: whole, the nearest of xterm's 256 to forIndexed, and the basic colour.
func shadeOf(whole, forIndexed color.RGBA, basic basicValue) shade {
	nearest, _ := nearestIndexed(forIndexed, anyIndex)
	return shade{trueColour: whole, indexed: nearest, basic: basic}
}

// mixed lays one colour over another at a strength, rounding each channel.
func mixed(base, over color.RGBA, strength float64) color.RGBA {
	return color.RGBA{
		R: mixedChannel(base.R, over.R, strength),
		G: mixedChannel(base.G, over.G, strength),
		B: mixedChannel(base.B, over.B, strength),
		A: opaque,
	}
}

func mixedChannel(base, over uint8, strength float64) uint8 {
	return uint8(math.Round(float64(base)*(strengthOfWhole-strength) + float64(over)*strength))
}

// anyIndex lets every index of xterm's 256 be picked.
func anyIndex(uint8) bool {
	return true
}

// nearestIndexed returns the index of the colour of xterm's 256 past the first sixteen, which a terminal may set its
// own way, closest to the colour among those allowed, and whether any is.
func nearestIndexed(colour color.RGBA, allowed func(index uint8) bool) (uint8, bool) {
	nearest, nearestDistance, found := uint8(firstCubeIndex), math.MaxInt, false
	for index := uint8(firstCubeIndex); ; index++ {
		if distance := distanceBetween(colour, indexedColour(index)); distance < nearestDistance && allowed(index) {
			nearest, nearestDistance, found = index, distance, true
		}
		if index == lastIndex {
			return nearest, found
		}
	}
}

// indexedColour returns the colour of an index of xterm's cube or ramp of greys.
func indexedColour(index uint8) color.RGBA {
	if index >= firstGreyIndex {
		level := firstGreyLevel + (index-firstGreyIndex)*greyStep
		return color.RGBA{R: level, G: level, B: level, A: opaque}
	}
	place := index - firstCubeIndex
	return color.RGBA{
		R: cubeLevel(place / (cubeSide * cubeSide)),
		G: cubeLevel(place / cubeSide % cubeSide),
		B: cubeLevel(place % cubeSide),
		A: opaque,
	}
}

// cubeLevel returns the level of a step along a side of xterm's cube: 0, then 95 rising by 40.
func cubeLevel(step uint8) uint8 {
	if step == 0 {
		return 0
	}
	return cubeLevelOffset + step*cubeLevelStep
}

// distanceBetween returns the squared distance between two colours, channel by channel.
func distanceBetween(first, second color.RGBA) int {
	red, green, blue := int(first.R)-int(second.R), int(first.G)-int(second.G), int(first.B)-int(second.B)
	return red*red + green*green + blue*blue
}

// hasHue reports whether a reader sees a hue in a colour.
func hasHue(colour color.RGBA) bool {
	return chroma(colour) >= leastHueChroma
}

// isGrey reports whether a colour is a grey, its channels equal: a shade of xterm's ramp or of its cube's diagonal.
func isGrey(colour color.RGBA) bool {
	return chroma(colour) == 0
}

// chroma returns how far a colour stands from the grey of its lightness: its largest channel less its smallest.
func chroma(colour color.RGBA) int {
	return int(max(colour.R, colour.G, colour.B)) - int(min(colour.R, colour.G, colour.B))
}
