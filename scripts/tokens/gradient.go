package main

import (
	"errors"
	"fmt"
	"image/color"

	"charm.land/lipgloss/v2"
)

// The name a gradient's faults call it by, and the key its count of tones is written under.
const (
	gradientName = "gradient"
	tonesKey     = "tones"
)

// gradientToken is the gradient a terminal draws the author's name and a tab's title in, as the file writes it: the
// colour it starts from, the one it ends at, how many tones it goes through, and the one of sixteen each tone falls
// back to.
type gradientToken struct {
	About string       `yaml:"about"`
	From  string       `yaml:"from"`
	To    string       `yaml:"to"`
	Tones *wholeNumber `yaml:"tones"`
	Basic *basicValue  `yaml:"basic"`
}

// readGradient is the gradient read: the names of its two colours, whose shades the palette works out.
type readGradient struct {
	about string
	from  string
	to    string
	tones wholeNumber
	basic basicValue
}

// readGradientToken refuses a gradient that says nothing of what it is for, runs between colours the file does not
// name, or leaves out its tones or its basic colour.
func readGradientToken(token gradientToken, colours colourValues) (readGradient, error) {
	if token.About == "" {
		return readGradient{}, fmt.Errorf("%w: %w: the gradient says nothing of what it is for", errTokens, errNoAbout)
	}
	_, fromErr := colours.named(token.From, gradientName)
	_, toErr := colours.named(token.To, gradientName)
	tones, tonesErr := counted(token.Tones, gradientName, tonesKey)
	basic, basicErr := required(token.Basic, gradientName, basicKey)
	if err := errors.Join(fromErr, toErr, tonesErr, basicErr); err != nil {
		return readGradient{}, err
	}
	return readGradient{about: token.About, from: token.From, to: token.To, tones: tones, basic: basic}, nil
}

// gradientShades are the gradient's tones in each theme: whole, blended between its colours' whole values, and at 256
// colours picked as a colour's shade is, from the blend of its colours' shades there, so its two ends are theirs.
func gradientShades(gradient readGradient, palette []worked) []themedShade {
	shades := make(map[string]themedShade, len(palette))
	for _, colour := range palette {
		shades[colour.name] = colour.shades
	}
	from, to := shades[gradient.from], shades[gradient.to]
	light, dark := toneShades(from.light, to.light, gradient), toneShades(from.dark, to.dark, gradient)
	tones := make([]themedShade, 0, len(light))
	for position := range light {
		tones = append(tones, themedShade{light: light[position], dark: dark[position]})
	}
	return tones
}

// toneShades are the gradient's tones in one theme, blended in CIELAB, as Lip Gloss blends, so they step evenly to the
// eye.
func toneShades(from, to shade, gradient readGradient) []shade {
	whole := lipgloss.Blend1D(int(gradient.tones), from.trueColour, to.trueColour)
	forIndexed := lipgloss.Blend1D(int(gradient.tones), indexedColour(from.indexed), indexedColour(to.indexed))
	tones := make([]shade, 0, len(whole))
	for position := range whole {
		toneForIndexed := sentColour(forIndexed[position])
		needs := indexedNeeds{ratio: 0, grounds: nil, hued: hasHue(toneForIndexed), taken: nil}
		tones = append(tones, shade{trueColour: sentColour(whole[position]), indexed: pickIndexed(toneForIndexed, needs), basic: gradient.basic})
	}
	return tones
}

// sentColour is a colour as a terminal is sent it, eight bits a channel.
func sentColour(colour color.Color) color.RGBA {
	converted, _ := color.RGBAModel.Convert(colour).(color.RGBA)
	return converted
}
