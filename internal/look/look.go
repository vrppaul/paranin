// Package look is the design's tokens as the faces read them (docs/FOUNDATION.md §5.5), so no colour of the design is
// written anywhere else in Go.
//
// Its generate, scripts/tokens, writes from design/tokens.yaml palette.go, each colour's shade in each theme and the
// gradient's tones; cells.go, the lengths a terminal lays out by, in cells; drawn.go, the lengths a drawing in the
// page's text lays out by, in ems; grid.go, the shares of a grid's room, in
// whole shares; shares.go, the shares of the screen's height, in percent; and counts.go, how many of a thing stand
// side by side. From the same file it writes the page's tokens.css, times.ts, shares.ts and colours.ts under
// web/src/tokens, and from design/letters.yaml fonts.go, the block fonts the author's name and the titles are drawn
// in. Written by hand: letters.go draws those fonts, as rows for the TUI and as shapes the page and the cards lay out;
// glyphs.go holds the terminal's glyphs both faces draw; neovim.go the words Neovim answers a file it cannot find
// with; measure.go how many cells a text takes; this file the types the palette fills.
package look

import (
	"image/color"
	"math"
)

//go:generate go -C ../.. run ./scripts/tokens -write

// Theme is the light theme or the dark one, chosen by the reader's background.
type Theme int

const (
	// ThemeLight is for a light background: Catppuccin Latte
	ThemeLight Theme = iota
	// ThemeDark is for a dark background: Catppuccin Macchiato
	ThemeDark
)

// Colour is one of the design's colours, named for what it does; palette.go declares them.
type Colour int

// Shade is one colour as each kind of terminal shows it: whole, as the nearest of xterm's 256 colours that reads as
// the colour must, and as one of the sixteen a basic terminal names, or the terminal's own.
type Shade struct {
	TrueColour color.RGBA
	Indexed    uint8
	Basic      Basic
}

// Basic is one of a terminal's sixteen colours, 0 to 15, or BasicOwn.
type Basic uint8

// BasicOwn is the terminal's own colour, where no basic colour serves: a number no colour of sixteen has
const BasicOwn Basic = math.MaxUint8
