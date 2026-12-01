package main

import (
	"errors"
	"fmt"
	"image/color"

	"charm.land/lipgloss/v2"
)

// The name a gradient's faults call it by, the key its count of tones is written under, and the names of its two ends
// where the page and the cards read them.
const (
	gradientName      = "gradient"
	tonesKey          = "tones"
	gradientStartName = "gradient_start"
	gradientEndName   = "gradient_end"
)

// gradientToken is the gradient the author's name and the titles in block letters take, as the file writes it: the
// colour it starts from, the one it ends at, and how many tones a terminal steps through between them.
type gradientToken struct {
	About string       `yaml:"about"`
	From  string       `yaml:"from"`
	To    string       `yaml:"to"`
	Tones *wholeNumber `yaml:"tones"`
}

// gradientColour is a colour the gradient runs from or to: its name, whose shades the palette works out, and its
// value in each theme.
type gradientColour struct {
	name   string
	values themedValue[color.RGBA]
}

// readGradient is the gradient read, with its two colours.
type readGradient struct {
	about string
	from  gradientColour
	to    gradientColour
	tones wholeNumber
}

// readGradientToken refuses a gradient that says nothing of what it is for, runs between colours the file does not
// name, or leaves out its tones; it claims the names its ends go by.
func readGradientToken(token gradientToken, colours colourValues, named map[string]bool) (readGradient, error) {
	if token.About == "" {
		return readGradient{}, fmt.Errorf("%w: %w: the gradient says nothing of what it is for", errTokens, errNoAbout)
	}
	from, fromErr := colours.named(token.From, gradientName)
	to, toErr := colours.named(token.To, gradientName)
	tones, tonesErr := counted(token.Tones, gradientName, tonesKey)
	if err := errors.Join(fromErr, toErr, tonesErr, claim(gradientStartName, named), claim(gradientEndName, named)); err != nil {
		return readGradient{}, err
	}
	return readGradient{
		about: token.About,
		from:  gradientColour{name: token.From, values: from},
		to:    gradientColour{name: token.To, values: to},
		tones: tones,
	}, nil
}

// gradientEnd is an end of the gradient as the page and the cards read it: its name there, what it is, and its colour.
type gradientEnd struct {
	name   string
	about  string
	values themedValue[color.RGBA]
}

// ends are the gradient's start and its end.
func (gradient readGradient) ends() []gradientEnd {
	return []gradientEnd{
		{name: gradientStartName, about: fmt.Sprintf(gradientStartAbout, gradient.about), values: gradient.from.values},
		{name: gradientEndName, about: fmt.Sprintf(gradientEndAbout, gradient.about), values: gradient.to.values},
	}
}

// How the page and the cards say what each end of the gradient is, before what the gradient is
const (
	gradientStartAbout = "the start of %s"
	gradientEndAbout   = "the end of %s"
)

// gradientShades are the gradient's tones in each theme: whole, blended between its colours' whole values, and at 256
// colours picked as a colour's shade is, from the blend of its colours' shades there, so its two ends are theirs. Each
// tone falls back to its first colour's basic colour, since blending would only round to a few of sixteen.
func gradientShades(gradient readGradient, palette []worked) []themedShade {
	shades := make(map[string]themedShade, len(palette))
	for _, colour := range palette {
		shades[colour.name] = colour.shades
	}
	from, to := shades[gradient.from.name], shades[gradient.to.name]
	light, dark := toneShades(from.light, to.light, gradient.tones), toneShades(from.dark, to.dark, gradient.tones)
	tones := make([]themedShade, 0, len(light))
	for position := range light {
		tones = append(tones, themedShade{light: light[position], dark: dark[position]})
	}
	return tones
}

// toneShades are the gradient's tones in one theme, blended in CIELAB, as Lip Gloss blends, so they step evenly to the
// eye.
func toneShades(from, to shade, tones wholeNumber) []shade {
	whole := lipgloss.Blend1D(int(tones), from.trueColour, to.trueColour)
	forIndexed := lipgloss.Blend1D(int(tones), indexedColour(from.indexed), indexedColour(to.indexed))
	shades := make([]shade, 0, len(whole))
	for position := range whole {
		toneForIndexed := sentColour(forIndexed[position])
		needs := indexedNeeds{ratio: 0, grounds: nil, hued: hasHue(toneForIndexed), taken: nil}
		shades = append(shades, shade{trueColour: sentColour(whole[position]), indexed: pickIndexed(toneForIndexed, needs), basic: from.basic})
	}
	return shades
}

// sentColour is a colour as a terminal is sent it, eight bits a channel.
func sentColour(colour color.Color) color.RGBA {
	converted, _ := color.RGBAModel.Convert(colour).(color.RGBA)
	return converted
}
