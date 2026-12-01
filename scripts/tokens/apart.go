package main

import "fmt"

// apartToken is a group of colours a terminal of 256 colours must show apart, as the file writes it: what the group
// is, and the colours and blends in it.
type apartToken struct {
	About   string   `yaml:"about"`
	Colours []string `yaml:"colours"`
}

// apartGroup is a group read: names of colours or blends, no two of which share an index in a theme at 256 colours.
type apartGroup struct {
	about   string
	colours []string
}

// readApartToken refuses a group that says nothing of what it is for, or names neither a colour nor a blend of the
// file.
func readApartToken(token apartToken, drawn map[string]bool) (apartGroup, error) {
	if token.About == "" {
		return apartGroup{}, fmt.Errorf("%w: %w: a group kept apart at 256 colours, %q, says nothing of what it is for", errTokens, errNoAbout, token.Colours)
	}
	for _, name := range token.Colours {
		if !drawn[name] {
			return apartGroup{}, fmt.Errorf("%w: %w: a group kept apart at 256 colours takes %q, which is no colour of a terminal's", errTokens, errUnknownColour, name)
		}
	}
	return apartGroup{about: token.About, colours: token.Colours}, nil
}
