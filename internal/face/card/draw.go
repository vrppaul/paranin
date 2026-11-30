package card

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/look"
	"github.com/vrppaul/paranin/internal/typst"
)

// The cards' template, embedded, which Typst compiles beside the design's tokens
//
//go:embed card.typ
var templateFiles embed.FS

// The file of the template, the values it reads its card's size from, in pixels, and the density it is drawn at, 72
// ppi, so a point of the card is a pixel
const (
	templateFile  = "card.typ"
	widthKey      = "width"
	heightKey     = "height"
	pixelsPerInch = 72
)

// The kinds of card as the template tells them apart (card.typ)
const (
	kindResume  = "resume"
	kindProject = "project"
	kindList    = "list"
	kindPost    = "post"
)

// What a project's name breaks after where it does not fit on one line
const nameBreak = "-"

// errUndrawnMark is the fault of a card whose mark the block letters cannot draw.
var errUndrawnMark = errors.New("the block letters cannot draw the cards' mark")

// What a fault of drawing a card says: the facts of the card, and why
const drawFault = "draw the card of %+v: %w"

// Draw draws a card's facts with Typst, as a PNG of the size assets names.
func Draw(ctx context.Context, program typst.Program, facts Facts) ([]byte, error) {
	read, err := inputOf(facts)
	if err != nil {
		return nil, fmt.Errorf(drawFault, facts, err)
	}
	template := typst.Template{Files: templateFiles, Main: templateFile}
	inputs := typst.Inputs{Facts: read, Values: []typst.Value{
		{Name: widthKey, Text: strconv.Itoa(assets.CardWidth)},
		{Name: heightKey, Text: strconv.Itoa(assets.CardHeight)},
	}}
	drawn, err := program.Compile(ctx, template, inputs, typst.PNG{PixelsPerInch: pixelsPerInch})
	if err != nil {
		return nil, fmt.Errorf(drawFault, facts, err)
	}
	return drawn, nil
}

// sideInput is a card of the résumé's side as the template reads it: its kind, its title, its line as the parts the
// template breaks it between, and the way in. The résumé's line is the author's title, a part a part of the title; a
// project's tagline and the list's line are one part each.
type sideInput struct {
	Kind  string     `json:"kind"`
	Title titleInput `json:"title"`
	Line  []string   `json:"line"`
	WayIn string     `json:"way_in"`
}

// postInput is a post's card as the template reads it: the cards' mark in block letters, and its words.
type postInput struct {
	Kind   string      `json:"kind"`
	Mark   arrangement `json:"mark"`
	Day    string      `json:"day"`
	Series string      `json:"series"`
	Title  string      `json:"title"`
	Lead   string      `json:"lead"`
	WayIn  string      `json:"way_in"`
}

// titleInput is a title of the résumé's side: its words, and the arrangements it may stand in, in block letters, the
// first on one line, of which the template takes the first that fits; none where the font does not draw every letter
// of a name, which the template then sets in words.
type titleInput struct {
	Words        string        `json:"words"`
	Arrangements []arrangement `json:"arrangements"`
}

// arrangement is block letters on lines as the template places them (look.Drawing): the lines' words, the drawing's
// width, in cells, how far down its ink reaches, in half rows, its runs of filled cells, its cursor, none where none
// follows, and a cell's shape, as wide and as tall as these units.
type arrangement struct {
	Lines        []string    `json:"lines"`
	Width        int         `json:"width"`
	Foot         int         `json:"foot"`
	Rectangles   []rectangle `json:"rectangles"`
	Cursor       *rectangle  `json:"cursor"`
	CellUnits    int         `json:"cell_units"`
	HalfRowUnits int         `json:"half_row_units"`
}

// rectangle is a run of a drawing's filled cells, or its cursor, in cells across and half rows down.
type rectangle struct {
	Left   int `json:"left"`
	Top    int `json:"top"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// inputOf is a card's facts as the template reads them; a fault where the block letters cannot draw the cards' mark,
// which no card sets in words. gochecksumtype holds the switch to every kind.
func inputOf(facts Facts) (any, error) {
	switch typed := facts.(type) {
	case Resume:
		return sideInput{Kind: kindResume, Title: nameTitle(typed.Name), Line: typed.Role, WayIn: typed.WayIn}, nil
	case Project:
		return sideInput{Kind: kindProject, Title: projectTitle(typed.Name), Line: []string{typed.Line}, WayIn: typed.WayIn}, nil
	case List:
		mark, err := markArrangement(typed.Mark)
		title := titleInput{Words: typed.Mark, Arrangements: []arrangement{mark}}
		return sideInput{Kind: kindList, Title: title, Line: []string{typed.Line}, WayIn: typed.WayIn}, err
	case Post:
		mark, err := markArrangement(typed.Mark)
		return postInput{
			Kind: kindPost, Mark: mark, Day: typed.Day, Series: typed.Series, Title: typed.Title, Lead: typed.Lead, WayIn: typed.WayIn,
		}, err
	}
	return nil, nil
}

// nameTitle is the author's name in block letters with the cursor after it, as the page draws the name.
func nameTitle(name string) titleInput {
	drawing, drawn := look.NameDrawing(name)
	if !drawn {
		return titleInput{Words: name, Arrangements: []arrangement{}}
	}
	return titleInput{Words: name, Arrangements: []arrangement{arrangementOf(drawing)}}
}

// projectTitle is a project's name in block letters: on one line, then broken once after each hyphen in turn, onto two.
func projectTitle(name string) titleInput {
	words := strings.ToUpper(name)
	pieces := slices.DeleteFunc(strings.SplitAfter(words, nameBreak), func(piece string) bool { return piece == "" })
	arrangements := []arrangement{}
	for _, lines := range slices.Concat([][]string{{words}}, breaksOf(pieces)) {
		drawing, drawn := look.NameFont().Draw(lines)
		if !drawn {
			return titleInput{Words: name, Arrangements: []arrangement{}}
		}
		arrangements = append(arrangements, arrangementOf(drawing))
	}
	return titleInput{Words: name, Arrangements: arrangements}
}

// breaksOf are pieces broken once onto two lines, at each place between two of them in turn.
func breaksOf(pieces []string) [][]string {
	breaks := [][]string{}
	for at := 1; at < len(pieces); at++ {
		breaks = append(breaks, []string{strings.Join(pieces[:at], ""), strings.Join(pieces[at:], "")})
	}
	return breaks
}

// markArrangement is the cards' mark in block letters, on one line; a fault where the font does not draw every letter
// of it.
func markArrangement(mark string) (arrangement, error) {
	drawing, drawn := look.NameFont().Draw([]string{strings.ToUpper(mark)})
	if !drawn {
		return arrangementOf(drawing), fmt.Errorf("%w: %q", errUndrawnMark, mark)
	}
	return arrangementOf(drawing), nil
}

// arrangementOf is a drawing of lines of block letters as the template places it.
func arrangementOf(drawing look.Drawing) arrangement {
	placed := arrangement{
		Lines: drawing.Lines, Width: drawing.Width, Foot: drawing.Foot(), Rectangles: make([]rectangle, 0, len(drawing.Rectangles)),
		Cursor: nil, CellUnits: look.CellUnits, HalfRowUnits: look.HalfRowUnits,
	}
	for _, run := range drawing.Rectangles {
		placed.Rectangles = append(placed.Rectangles, rectangleOf(run))
	}
	if drawing.Cursor != nil {
		cursor := rectangleOf(*drawing.Cursor)
		placed.Cursor = &cursor
	}
	return placed
}

// rectangleOf is a rectangle of a drawing as the template places it.
func rectangleOf(drawn look.Rectangle) rectangle {
	return rectangle{Left: drawn.Left, Top: drawn.Top, Width: drawn.Width, Height: drawn.Height}
}
