package main

import (
	"errors"
	"fmt"
	"image/color"
	"math"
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

// worked is one colour of the palette with its shade in each theme, whose index pickIndices alone writes, and the
// least contrast that index must read, nil if none.
type worked struct {
	name   string
	about  string
	shades themedShade
	// leaned is a blend leaned toward its colour, which its index is picked for; nil for a colour, whose index is
	// picked for its whole value
	leaned        *themedValue[color.RGBA]
	leastContrast *leastContrast
}

// themeSide is the palette in one theme: the theme's name, its page's colour, where a colour's shade is, and a
// themed value's colour in it.
type themeSide struct {
	theme      string
	background color.RGBA
	shade      func(colour *worked) *shade
	inTheme    func(themed themedValue[color.RGBA]) color.RGBA
}

// themeSides are the palette's two themes.
func themeSides(background themedValue[color.RGBA]) []themeSide {
	return []themeSide{
		{
			theme: lightKey, background: background.Light,
			shade:   func(colour *worked) *shade { return &colour.shades.light },
			inTheme: func(themed themedValue[color.RGBA]) color.RGBA { return themed.Light },
		},
		{
			theme: darkKey, background: background.Dark,
			shade:   func(colour *worked) *shade { return &colour.shades.dark },
			inTheme: func(themed themedValue[color.RGBA]) color.RGBA { return themed.Dark },
		},
	}
}

// forIndexed is the colour a colour's index is picked for in the theme: a blend's leaned value, else its whole one.
func (side themeSide) forIndexed(colour *worked) color.RGBA {
	if colour.leaned != nil {
		return side.inTheme(*colour.leaned)
	}
	return side.shade(colour).trueColour
}

// paletteOf works out every colour, then every blend, and picks each one's index at 256 colours, in the file's order.
// It refuses a least contrast over a ground listed after its colour, and a shade under its colour's least contrast
// over its grounds' shades, as checkContrasts refuses a whole colour.
func paletteOf(read tokens) ([]worked, error) {
	palette := make([]worked, 0, len(read.colours)+len(read.blends))
	for _, colour := range read.colours {
		palette = append(palette, worked{
			name:          colour.name,
			about:         colour.about,
			shades:        themedShade{light: unpicked(colour.values.Light, colour.basic), dark: unpicked(colour.values.Dark, colour.basic)},
			leaned:        nil,
			leastContrast: colour.leastContrast,
		})
	}
	for _, blend := range read.blends {
		laid := laidOverPage(read.background, blend.readLaidBlend)
		leaned := themedValue[color.RGBA]{
			Light: mixed(laid.Light, blend.over.Light, blend.indexedLean),
			Dark:  mixed(laid.Dark, blend.over.Dark, blend.indexedLean),
		}
		palette = append(palette, worked{
			name:          blend.name,
			about:         blend.about,
			shades:        themedShade{light: unpicked(laid.Light, blend.basic), dark: unpicked(laid.Dark, blend.basic)},
			leaned:        &leaned,
			leastContrast: nil,
		})
	}
	if err := checkGroundsListedBefore(palette); err != nil {
		return nil, err
	}
	sides := themeSides(read.background)
	faults := make([]error, 0, len(sides))
	for _, side := range sides {
		faults = append(faults, pickIndices(palette, read.apart, side))
	}
	if err := errors.Join(faults...); err != nil {
		return nil, err
	}
	return palette, nil
}

// unpicked is a shade whose index pickIndices has still to pick.
func unpicked(whole color.RGBA, basic basicValue) shade {
	return shade{trueColour: whole, indexed: 0, basic: basic}
}

// checkGroundsListedBefore refuses a least contrast over a colour of the palette listed at or after its own: the
// shades are picked in the file's order, and that ground's would not be picked yet.
func checkGroundsListedBefore(palette []worked) error {
	notYetListed := make(map[string]bool, len(palette))
	for _, colour := range palette {
		notYetListed[colour.name] = true
	}
	for _, colour := range palette {
		if ground, isLate := firstNamed(colour.leastContrast, notYetListed); isLate {
			return fmt.Errorf("%w: %w: %q needs a contrast over %q, listed after it", errTokens, errGroundListedAfter, colour.name, ground)
		}
		delete(notYetListed, colour.name)
	}
	return nil
}

// firstNamed returns the first ground a least contrast names among the names given, and whether it names one.
func firstNamed(least *leastContrast, names map[string]bool) (string, bool) {
	if least == nil {
		return "", false
	}
	for _, ground := range least.over {
		if names[ground] {
			return ground, true
		}
	}
	return "", false
}

// pickIndices picks each colour's index at 256 colours in a theme, in the file's order, its needs being its least
// contrast over its grounds' shades, its hue where it has one, and an index no colour before it in a group of its has.
// It refuses a shade under its least contrast, where no index holds every need.
func pickIndices(palette []worked, apart []apartGroup, side themeSide) error {
	// the page's nearest stands for the terminal's own ground, which the reader's theme sets near the page's
	background, _ := nearestIndexed(side.background, anyIndex, channelDistance)
	picked := map[string]color.RGBA{backgroundName: indexedColour(background)}
	takenInGroup := make([]map[uint8]bool, len(apart))
	for group := range takenInGroup {
		takenInGroup[group] = map[uint8]bool{}
	}
	faults := []error{}
	for position := range palette {
		colour := &palette[position]
		groups := groupsOf(colour.name, apart)
		needs := indexedNeeds{
			ratio:   0,
			grounds: drawnGroundsOf(colour.leastContrast, picked),
			hued:    hasHue(side.forIndexed(colour)),
			taken:   takenIn(groups, takenInGroup),
		}
		if colour.leastContrast != nil {
			needs.ratio = colour.leastContrast.ratio
		}
		index := pickIndexed(side.forIndexed(colour), needs)
		side.shade(colour).indexed = index
		picked[colour.name] = indexedColour(index)
		for _, group := range groups {
			takenInGroup[group][index] = true
		}
		for _, ground := range needs.grounds {
			need := contrastNeed{colour: colour.name, ground: ground.name, theme: side.theme, shown: atIndexed, needs: needs.ratio}
			faults = append(faults, readsOver(indexedColour(index), ground.shade, need))
		}
	}
	return errors.Join(faults...)
}

// groupsOf are the positions of the groups kept apart that hold a colour.
func groupsOf(name string, apart []apartGroup) []int {
	groups := []int{}
	for position, group := range apart {
		for _, member := range group.colours {
			if member == name {
				groups = append(groups, position)
			}
		}
	}
	return groups
}

// takenIn are the indices the colours picked so far in any of the groups hold.
func takenIn(groups []int, takenInGroup []map[uint8]bool) map[uint8]bool {
	taken := map[uint8]bool{}
	for _, group := range groups {
		for index := range takenInGroup[group] {
			taken[index] = true
		}
	}
	return taken
}

// drawnGround is a ground a least contrast names, with its shade at 256 colours.
type drawnGround struct {
	name  string
	shade color.RGBA
}

// drawnGroundsOf are the grounds a least contrast names that have a shade among those given, none for no least
// contrast. A mix is the page's alone, which no terminal draws, and has none.
func drawnGroundsOf(least *leastContrast, shades map[string]color.RGBA) []drawnGround {
	if least == nil {
		return nil
	}
	drawn := make([]drawnGround, 0, len(least.over))
	for _, name := range least.over {
		if ground, isDrawn := shades[name]; isDrawn {
			drawn = append(drawn, drawnGround{name: name, shade: ground})
		}
	}
	return drawn
}

// indexedNeeds is what a colour's index at 256 colours must hold: a least contrast over its grounds' shades, a hue
// where the colour has one, and an index none of the taken have.
type indexedNeeds struct {
	ratio   float64
	grounds []drawnGround
	hued    bool
	taken   map[uint8]bool
}

// meets reports whether an index holds every need.
func (needs indexedNeeds) meets(index uint8) bool {
	return needs.keeps(index) && needs.reads(index)
}

// reads reports whether an index reads the least contrast over every ground.
func (needs indexedNeeds) reads(index uint8) bool {
	for _, ground := range needs.grounds {
		if contrast(indexedColour(index), ground.shade) < needs.ratio {
			return false
		}
	}
	return true
}

// keeps reports whether an index is free and keeps the colour's hue, if it has one.
func (needs indexedNeeds) keeps(index uint8) bool {
	return !needs.taken[index] && (!needs.hued || !isGrey(indexedColour(index)))
}

// pickIndexed returns the index nearest the colour of those that hold every need: by its channels, as a colour takes
// with no needs, or by the eye where its nearest misses its contrast, so a colour its contrast moves keeps its look.
// Where none holds them, the nearest that is free and keeps its hue, which pickIndices then refuses.
func pickIndexed(colour color.RGBA, needs indexedNeeds) uint8 {
	distance := colourDistance(channelDistance)
	if nearest, _ := nearestIndexed(colour, anyIndex, channelDistance); !needs.reads(nearest) {
		distance = eyeDistance
	}
	if index, found := nearestIndexed(colour, needs.meets, distance); found {
		return index
	}
	index, _ := nearestIndexed(colour, needs.keeps, distance)
	return index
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

// colourDistance measures how far apart two colours stand, the nearer the smaller.
type colourDistance func(first, second color.RGBA) float64

// nearestIndexed returns the index of the colour of xterm's 256 past the first sixteen, which a terminal may set its
// own way, closest to the colour by a distance among those allowed, and whether any is.
func nearestIndexed(colour color.RGBA, allowed func(index uint8) bool, distance colourDistance) (uint8, bool) {
	nearest, nearestDistance, found := uint8(firstCubeIndex), math.Inf(1), false
	for index := uint8(firstCubeIndex); ; index++ {
		if away := distance(colour, indexedColour(index)); away < nearestDistance && allowed(index) {
			nearest, nearestDistance, found = index, away, true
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

// channelDistance returns the squared distance between two colours, channel by channel.
func channelDistance(first, second color.RGBA) float64 {
	red, green, blue := float64(first.R)-float64(second.R), float64(first.G)-float64(second.G), float64(first.B)-float64(second.B)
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
