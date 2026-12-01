package main

import (
	"errors"
	"fmt"
	"image/color"
	"math"
)

// The constants of WCAG 2's relative luminance: a channel below a threshold is divided by a slope, above it raised
// along a curve, and the channels are weighted as the eye weighs them.
const (
	linearLimit   = 0.04045
	linearSlope   = 12.92
	curveOffset   = 0.055
	curveScale    = 1.055
	curveExponent = 2.4
	redWeight     = 0.2126
	greenWeight   = 0.7152
	blueWeight    = 0.0722
	// flare is the light a screen gives off at black, added to both sides of a contrast.
	flare = 0.05
)

// The least and the most contrast two colours have: none, and black on white.
const (
	noContrast   = 1
	mostContrast = 21
)

// The faults of a least contrast written wrong.
var (
	errUnknownGround = errors.New("a least contrast over a ground the file does not name")
	errNoGround      = errors.New("a least contrast over no ground")
	errRatioBeyond   = errors.New("a least contrast no two colours have")
	errUnderContrast = errors.New("a colour that reads under its least contrast")
	// at 256 colours a ground's index is picked before the colours that need a contrast over it
	errGroundsInCircle = errors.New("colours that each need a least contrast over the other, directly or through others")
)

// contrastToken is the least contrast a colour needs as the file writes it: a ratio and the grounds it must hold over,
// each the page's own colour or a colour of the file.
type contrastToken struct {
	Ratio *float64 `yaml:"ratio"`
	Over  []string `yaml:"over"`
}

// ratioKey is the key a least contrast's ratio is written under.
const ratioKey = "ratio"

// leastContrast is a least contrast read: the ratio and the names of its grounds.
type leastContrast struct {
	ratio float64
	over  []string
}

// shownIn is the colours a least contrast is held in: whole, as the page and a terminal of full colour show them, or
// the shades of xterm's 256 a terminal of 256 shows.
type shownIn string

const (
	inTrueColour shownIn = "in true colour"
	atIndexed    shownIn = "at 256 colours"
)

// contrastNeed is the least contrast a colour needs over a ground in a theme, whole or at 256 colours.
type contrastNeed struct {
	colour string
	ground string
	theme  string
	shown  shownIn
	needs  float64
}

// underContrast is a colour under its least contrast, and how far it reads.
type underContrast struct {
	contrastNeed
	reads float64
}

func (fault underContrast) Error() string {
	return fmt.Sprintf("%v: %q reads %.2f:1 over %q in the %s theme %s, under the %v:1 it needs",
		errTokens, fault.colour, fault.reads, fault.ground, fault.theme, fault.shown, fault.needs)
}

func (fault underContrast) Unwrap() []error {
	return []error{errTokens, errUnderContrast}
}

// readLeastContrast reads a colour's least contrast, nil if the file writes none. A ratio no two colours can have (0 or
// above black on white) or a missing ground is a fault.
func readLeastContrast(colour string, written *contrastToken) (*leastContrast, error) {
	if written == nil {
		return nil, nil
	}
	ratio, err := required(written.Ratio, colour, ratioKey)
	if err != nil {
		return nil, err
	}
	if ratio <= noContrast || ratio > mostContrast {
		return nil, fmt.Errorf("%w: %w: %q needs %v:1, outside %d:1 to %d:1",
			errTokens, errRatioBeyond, colour, ratio, noContrast, mostContrast)
	}
	if len(written.Over) == 0 {
		return nil, fmt.Errorf("%w: %w: %q", errTokens, errNoGround, colour)
	}
	return &leastContrast{ratio: ratio, over: written.Over}, nil
}

// contrasted is a colour or a mix whose least contrast is checked; its value in each theme also serves as a ground for
// other colours.
type contrasted struct {
	name          string
	values        themedValue[color.RGBA]
	leastContrast *leastContrast
}

// checkContrasts refuses a colour under its least contrast over a ground it names, in either theme, and a ground that
// is neither the page's own colour nor a colour of the file. It holds the whole colours; checkIndexedContrasts holds
// their shades at 256 colours.
func checkContrasts(colours []contrasted, background themedValue[color.RGBA]) error {
	grounds := map[string]themedValue[color.RGBA]{backgroundName: background}
	for _, colour := range colours {
		grounds[colour.name] = colour.values
	}
	faults := []error{}
	for _, colour := range colours {
		if colour.leastContrast == nil {
			continue
		}
		for _, groundName := range colour.leastContrast.over {
			ground, known := grounds[groundName]
			if !known {
				faults = append(faults, fmt.Errorf("%w: %w: %q over %q", errTokens, errUnknownGround, colour.name, groundName))
				continue
			}
			needs := colour.leastContrast.ratio
			faults = append(faults,
				readsOver(colour.values.Light, ground.Light, contrastNeed{colour: colour.name, ground: groundName, theme: lightKey, shown: inTrueColour, needs: needs}),
				readsOver(colour.values.Dark, ground.Dark, contrastNeed{colour: colour.name, ground: groundName, theme: darkKey, shown: inTrueColour, needs: needs}))
		}
	}
	return errors.Join(faults...)
}

// checkIndexedContrasts refuses a colour whose shade at 256 colours reads under its least contrast over a ground's
// shade there, in a theme.
func checkIndexedContrasts(palette []worked, side themeSide) error {
	grounds := indexedGrounds(palette, side)
	faults := []error{}
	for position := range palette {
		colour := &palette[position]
		for _, ground := range drawnGroundsOf(colour.leastContrast, grounds) {
			need := contrastNeed{colour: colour.name, ground: ground.name, theme: side.theme, shown: atIndexed, needs: colour.leastContrast.ratio}
			faults = append(faults, readsOver(indexedColour(side.shade(colour).indexed), ground.shade, need))
		}
	}
	return errors.Join(faults...)
}

// readsOver refuses a colour that reads under its need over a ground.
func readsOver(shade, ground color.RGBA, need contrastNeed) error {
	if reads := contrast(shade, ground); reads < need.needs {
		return underContrast{contrastNeed: need, reads: reads}
	}
	return nil
}

// contrast returns how far apart two colours read, as WCAG 2 does: from 1, none, to 21, black on white.
func contrast(first, second color.RGBA) float64 {
	firstLight, secondLight := luminance(first), luminance(second)
	return (max(firstLight, secondLight) + flare) / (min(firstLight, secondLight) + flare)
}

// luminance returns the light a colour gives off as the eye weighs it, from 0 to 1.
func luminance(colour color.RGBA) float64 {
	return redWeight*linearLight(colour.R) + greenWeight*linearLight(colour.G) + blueWeight*linearLight(colour.B)
}

// linearLight returns the light an sRGB channel gives off, from 0 to 1.
func linearLight(channel uint8) float64 {
	share := float64(channel) / math.MaxUint8
	if share <= linearLimit {
		return share / linearSlope
	}
	return math.Pow((share+curveOffset)/curveScale, curveExponent)
}
