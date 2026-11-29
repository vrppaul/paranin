package main

import (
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

// shade is one colour as each kind of terminal shows it: whole, as the nearest of xterm's 256, and as one of the
// sixteen or the terminal's own.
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

// worked is one colour of the palette with its shade in each theme.
type worked struct {
	name   string
	about  string
	shades themedShade
}

// codePrefix opens the name of each colour that draws a kind of word in code.
const codePrefix = "code_"

// paletteOf works out every colour, then every blend, in the file's order. Each kind of code keeps an index of its own
// at 256 colours, so code reads in kinds there.
func paletteOf(read tokens) []worked {
	palette := make([]worked, 0, len(read.colours)+len(read.blends))
	for _, colour := range read.colours {
		palette = append(palette, worked{
			name:  colour.name,
			about: colour.about,
			shades: themedShade{
				light: shadeOf(colour.values.Light, colour.values.Light, colour.basic),
				dark:  shadeOf(colour.values.Dark, colour.values.Dark, colour.basic),
			},
		})
	}
	for _, blend := range read.blends {
		palette = append(palette, worked{
			name:  blend.name,
			about: blend.about,
			shades: themedShade{
				light: blendShade(read.background.Light, blend.over.Light, blend.strengths.Light, blend.indexedLean, blend.basic),
				dark:  blendShade(read.background.Dark, blend.over.Dark, blend.strengths.Dark, blend.indexedLean, blend.basic),
			},
		})
	}
	partCodeIndices(palette)
	return palette
}

// partCodeIndices gives each kind of code an index of its own in each theme: where two meet, the later takes the
// nearest index no kind of code has.
func partCodeIndices(palette []worked) {
	var light, dark []*shade
	for position := range palette {
		if strings.HasPrefix(palette[position].name, codePrefix) {
			light = append(light, &palette[position].shades.light)
			dark = append(dark, &palette[position].shades.dark)
		}
	}
	partIndices(light)
	partIndices(dark)
}

// partIndices moves each shade whose index an earlier one has to the nearest index none has.
func partIndices(shades []*shade) {
	taken := map[uint8]bool{}
	for _, each := range shades {
		if taken[each.indexed] {
			each.indexed = nearestIndexed(each.trueColour, taken)
		}
		taken[each.indexed] = true
	}
}

// blendShade lays a colour over another at a strength; for 256 colours it first leans toward its colour.
func blendShade(under, over color.RGBA, strength, lean float64, basic basicValue) shade {
	laid := mixed(under, over, strength)
	return shadeOf(laid, mixed(laid, over, lean), basic)
}

// shadeOf returns a colour's shade: whole, the nearest of xterm's 256 to forIndexed, and the basic colour.
func shadeOf(whole, forIndexed color.RGBA, basic basicValue) shade {
	return shade{trueColour: whole, indexed: nearestIndexed(forIndexed, nil), basic: basic}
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

// nearestIndexed returns the index of the colour of xterm's 256 past the first sixteen, which a terminal may set its
// own way, closest to the colour and not in taken.
func nearestIndexed(colour color.RGBA, taken map[uint8]bool) uint8 {
	nearest, nearestDistance := uint8(firstCubeIndex), math.MaxInt
	for index := uint8(firstCubeIndex); ; index++ {
		if distance := distanceBetween(colour, indexedColour(index)); distance < nearestDistance && !taken[index] {
			nearest, nearestDistance = index, distance
		}
		if index == lastIndex {
			return nearest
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
