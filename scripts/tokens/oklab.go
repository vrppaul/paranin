package main

import (
	"image/color"
	"math"
)

// OKLab's first matrix, as Björn Ottosson publishes it: how much of each linear sRGB channel each kind of cone, long,
// medium and short, takes in.
const (
	longOfRed, longOfGreen, longOfBlue       = 0.4122214708, 0.5363325363, 0.0514459929
	mediumOfRed, mediumOfGreen, mediumOfBlue = 0.2119034982, 0.6806995451, 0.1073969566
	shortOfRed, shortOfGreen, shortOfBlue    = 0.0883024619, 0.2817188376, 0.6299787005
)

// OKLab's second matrix: how much of each cone's response, cube-rooted, goes into its lightness and its two axes of
// hue, green to red and blue to yellow.
const (
	lightnessOfLong, lightnessOfMedium, lightnessOfShort    = 0.2104542553, 0.7936177850, -0.0040720468
	greenRedOfLong, greenRedOfMedium, greenRedOfShort       = 1.9779984951, -2.4285922050, 0.4505937099
	blueYellowOfLong, blueYellowOfMedium, blueYellowOfShort = 0.0259040371, 0.7827717662, -0.8086757660
)

// oklab is a colour in OKLab, where a distance reads as far as the eye sees it.
type oklab struct {
	lightness  float64
	greenRed   float64
	blueYellow float64
}

// oklabOf returns a colour in OKLab.
func oklabOf(colour color.RGBA) oklab {
	red, green, blue := linearLight(colour.R), linearLight(colour.G), linearLight(colour.B)
	long := math.Cbrt(longOfRed*red + longOfGreen*green + longOfBlue*blue)
	medium := math.Cbrt(mediumOfRed*red + mediumOfGreen*green + mediumOfBlue*blue)
	short := math.Cbrt(shortOfRed*red + shortOfGreen*green + shortOfBlue*blue)
	return oklab{
		lightness:  lightnessOfLong*long + lightnessOfMedium*medium + lightnessOfShort*short,
		greenRed:   greenRedOfLong*long + greenRedOfMedium*medium + greenRedOfShort*short,
		blueYellow: blueYellowOfLong*long + blueYellowOfMedium*medium + blueYellowOfShort*short,
	}
}

// eyeDistance returns the squared distance between two colours in OKLab, as far apart as the eye sees them.
func eyeDistance(first, second color.RGBA) float64 {
	firstLab, secondLab := oklabOf(first), oklabOf(second)
	lightness := firstLab.lightness - secondLab.lightness
	greenRed := firstLab.greenRed - secondLab.greenRed
	blueYellow := firstLab.blueYellow - secondLab.blueYellow
	return lightness*lightness + greenRed*greenRed + blueYellow*blueYellow
}
