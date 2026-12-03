package main

import "image/color"

// shareKey is the key a mix's share is written under.
const shareKey = "share"

// mixToken is a colour the page mixes from two of the file's, as the file writes it: the colour it starts from, the one
// it is mixed toward, how far toward it (0 to 1), and the least contrast it needs, as a colour's.
type mixToken struct {
	Name          string         `yaml:"name"`
	About         string         `yaml:"about"`
	Of            string         `yaml:"of"`
	Toward        string         `yaml:"toward"`
	Share         *float64       `yaml:"share"`
	LeastContrast *contrastToken `yaml:"least_contrast"`
}

// readMix is a mix read, its colour in each theme worked out once, so the stylesheet writes it as any colour.
type readMix struct {
	name          string
	about         string
	values        themedValue[color.RGBA]
	leastContrast *leastContrast
}

// readMixToken refuses a mix of a colour the file does not name, mixed beyond the whole, or with a least contrast
// written wrong. Each theme's colour is the starting colour with the share of the other laid over it.
func readMixToken(token mixToken, colours colourValues, named map[string]bool) (readMix, error) {
	if err := checkToken(token.Name, token.About, named); err != nil {
		return readMix{}, err
	}
	of, err := colours.named(token.Of, token.Name)
	if err != nil {
		return readMix{}, err
	}
	toward, err := colours.named(token.Toward, token.Name)
	if err != nil {
		return readMix{}, err
	}
	share, err := strength(token.Share, token.Name, shareKey)
	if err != nil {
		return readMix{}, err
	}
	least, err := readLeastContrast(token.Name, token.LeastContrast)
	if err != nil {
		return readMix{}, err
	}
	values := themedValue[color.RGBA]{Light: mixed(of.Light, toward.Light, share), Dark: mixed(of.Dark, toward.Dark, share)}
	return readMix{name: token.Name, about: token.About, values: values, leastContrast: least}, nil
}

// contrastedOf returns the colours, mixes and page colours to check for contrast, each a ground for the others.
func contrastedOf(colours []readColour, mixes []readMix, pageColours []readPageColour) []contrasted {
	all := make([]contrasted, 0, len(colours)+len(mixes)+len(pageColours))
	for _, colour := range colours {
		all = append(all, contrasted{name: colour.name, values: colour.values, leastContrast: colour.leastContrast})
	}
	for _, mix := range mixes {
		all = append(all, contrasted{name: mix.name, values: mix.values, leastContrast: mix.leastContrast})
	}
	for _, colour := range pageColours {
		all = append(all, contrasted{name: colour.name, values: colour.values, leastContrast: colour.leastContrast})
	}
	return all
}
