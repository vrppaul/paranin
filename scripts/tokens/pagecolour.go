package main

import (
	"fmt"
	"image/color"
)

// pageColourToken is a colour only the page draws, as the file writes it: its value in each theme and its least
// contrast. No terminal, no print and no Typst template draws it, so it has no basic fallback and takes no part in the
// colours a terminal keeps apart.
type pageColourToken struct {
	Name          string         `yaml:"name"`
	About         string         `yaml:"about"`
	Light         string         `yaml:"light"`
	Dark          string         `yaml:"dark"`
	LeastContrast *contrastToken `yaml:"least_contrast"`
}

// readPageColour is a colour only the page draws, with its values read.
type readPageColour struct {
	name          string
	about         string
	values        themedValue[color.RGBA]
	leastContrast *leastContrast
}

// readPageColourToken reads a colour only the page draws: its name and purpose, its value in each theme, a hue's name
// or #rrggbb, and the least contrast it needs, which checkContrasts holds as it holds a terminal colour's.
func readPageColourToken(token pageColourToken, known hues, named map[string]bool) (readPageColour, error) {
	if err := checkToken(token.Name, token.About, named); err != nil {
		return readPageColour{}, err
	}
	values, err := themedColour(token.Light, token.Dark, known)
	if err != nil {
		return readPageColour{}, fmt.Errorf("page colour %q: %w", token.Name, err)
	}
	least, err := readLeastContrast(token.Name, token.LeastContrast)
	if err != nil {
		return readPageColour{}, err
	}
	return readPageColour{name: token.Name, about: token.About, values: values, leastContrast: least}, nil
}
