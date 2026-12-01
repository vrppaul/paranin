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

// groundShade is the shade at 256 colours of the page's colour, which stands for the terminal's own ground, as the
// reader's theme sets it near the page's: its nearest.
func (side themeSide) groundShade() color.RGBA {
	nearest, _ := nearestIndexed(side.background, anyIndex, channelDistance)
	return indexedColour(nearest)
}

// paletteOf works out every colour, then every blend, in the file's order, and picks each one's index at 256 colours.
// It refuses a shade there under its colour's least contrast over its grounds' shades, as checkContrasts refuses a
// whole colour, and colours that each need a contrast over the other.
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
	order, err := pickOrder(palette)
	if err != nil {
		return nil, err
	}
	sides := themeSides(read.background)
	faults := make([]error, 0, len(sides))
	for _, side := range sides {
		pickIndices(palette, order, read.apart, side)
		faults = append(faults, checkIndexedContrasts(palette, side))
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

// visitState is where a colour stands while the order its index is picked in is worked out.
type visitState int

const (
	unvisited visitState = iota
	visiting
	ordered
)

// pickOrdering works out the order the palette's indices are picked in.
type pickOrdering struct {
	palette   []worked
	positions map[string]int
	states    []visitState
	order     []int
}

// pickOrder returns the palette's positions in the order their indices are picked in: the file's, but each ground
// before the colours that need a contrast over it.
func pickOrder(palette []worked) ([]int, error) {
	ordering := pickOrdering{
		palette:   palette,
		positions: make(map[string]int, len(palette)),
		states:    make([]visitState, len(palette)),
		order:     make([]int, 0, len(palette)),
	}
	for position, colour := range palette {
		ordering.positions[colour.name] = position
	}
	for position := range palette {
		if err := ordering.visit(position); err != nil {
			return nil, err
		}
	}
	return ordering.order, nil
}

// visit orders a colour after each colour of the palette it needs a contrast over, and refuses one reached again on
// the way, which needs a contrast over a colour that needs one over it.
func (ordering *pickOrdering) visit(position int) error {
	switch ordering.states[position] {
	case ordered:
		return nil
	case visiting:
		return fmt.Errorf("%w: %w: %q is reached again from its own grounds", errTokens, errGroundsInCircle, ordering.palette[position].name)
	case unvisited:
	}
	ordering.states[position] = visiting
	if err := ordering.visitGrounds(ordering.palette[position].leastContrast); err != nil {
		return err
	}
	ordering.states[position] = ordered
	ordering.order = append(ordering.order, position)
	return nil
}

// visitGrounds orders each colour of the palette a least contrast names, none for no least contrast.
func (ordering *pickOrdering) visitGrounds(least *leastContrast) error {
	if least == nil {
		return nil
	}
	for _, ground := range least.over {
		// the page's own colour, or a mix, is no colour of the palette and is picked by nothing
		if groundPosition, isPalettes := ordering.positions[ground]; isPalettes {
			if err := ordering.visit(groundPosition); err != nil {
				return err
			}
		}
	}
	return nil
}

// pickIndices picks each colour's index at 256 colours in a theme, in the order given, its needs being its least
// contrast over its grounds' shades, its hue where it has one, and an index no colour picked before it in a group of
// its has.
func pickIndices(palette []worked, order []int, apart []apartGroup, side themeSide) {
	picked := map[string]color.RGBA{backgroundName: side.groundShade()}
	takenInGroup := make([]map[uint8]bool, len(apart))
	for group := range takenInGroup {
		takenInGroup[group] = map[uint8]bool{}
	}
	for _, position := range order {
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
	}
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

// indexedGrounds are the shades at 256 colours of the grounds a least contrast may name in a theme, by name: each
// colour's, and the page's.
func indexedGrounds(palette []worked, side themeSide) map[string]color.RGBA {
	grounds := map[string]color.RGBA{backgroundName: side.groundShade()}
	for position := range palette {
		colour := &palette[position]
		grounds[colour.name] = indexedColour(side.shade(colour).indexed)
	}
	return grounds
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
	if !needs.keeps(index) {
		return false
	}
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

// pickIndexed returns the index nearest the colour by its channels where that index holds every need, so a colour its
// needs leave alone keeps the index it would have; else the nearest to the eye of those that hold them, so a colour
// moved keeps its look; else the nearest to the eye that is free and keeps its hue, which checkIndexedContrasts then
// refuses.
func pickIndexed(colour color.RGBA, needs indexedNeeds) uint8 {
	if nearest, _ := nearestIndexed(colour, anyIndex, channelDistance); needs.meets(nearest) {
		return nearest
	}
	if index, found := nearestIndexed(colour, needs.meets, eyeDistance); found {
		return index
	}
	index, _ := nearestIndexed(colour, needs.keeps, eyeDistance)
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
