package tui

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
)

// The marks of every frame the TUI draws, a window over the page, the box a command stands in, the blog's tiles and a
// post's panes and code: square, as tmux draws its panes, its corners, its edges across and down, where a rule inside
// it meets the left and right edges, and where the lines between panes meet a top edge, a bottom edge or each other
const (
	frameTopLeft     = "┌"
	frameTopRight    = "┐"
	frameBottomLeft  = "└"
	frameBottomRight = "┘"
	frameAcross      = "─"
	frameDown        = "│"
	frameRuleLeft    = "├"
	frameRuleRight   = "┤"
	frameTopJoin     = "┬"
	frameBottomJoin  = "┴"
	frameCrossing    = "┼"
)

// The room between a row's keys and what they do, in a window over the page
const itemGap = 2

// The order the window's layer is drawn in, its Z, above the page's, which is none: lipgloss draws a layer of a
// higher Z over one of a lower
const windowLayerOrder = 1

// paintedWindow is a window painted: its rows, the border's first and last, the columns it takes, and the rows it
// leaves clear between its bottom edge and the footer, as the form leaves the command line in sight.
type paintedWindow struct {
	rows  []string
	width int
	clear int
}

// withWindow lays a window over the rows of a screen where it shows, at its corner.
func (screen screen) withWindow(rows []string, window paintedWindow) []string {
	if !screen.shows(window) {
		return rows
	}
	corner := screen.windowCorner(window)
	return laidOver(rows, window.rows, corner.line, corner.column, screen.frame.width)
}

// windowCorner is the row and the column of the screen a window's top left corner stands at: its bottom edge above
// the footer and the rows it leaves clear over it, its right edge by the page's right crosses, held within the screen.
func (screen screen) windowCorner(window paintedWindow) spot {
	left := screen.frame.left + screen.frame.inner + crossRoom - window.width
	return spot{line: screen.frame.height - footerRows - window.clear - len(window.rows), column: min(max(left, 0), screen.frame.width-window.width)}
}

// windowHeading is a window's heading, as wide as its inside: its title at the left, and how it closes at the right.
func (paint paint) windowHeading(title string, inner int) string {
	closing := escapeKey + space + closeHint + space
	pieces := []piece{{text: padded(space+title, inner-textWidth(closing)), part: partWindowNote}, {text: closing, part: partWindowNote}}
	return paint.cut(pieces, inner).text
}

// shows is whether a window shows whole on the screen: no wider than it, and no taller than the rows the frame
// leaves the page, but those it leaves clear.
func (screen screen) shows(window paintedWindow) bool {
	return window.width <= screen.frame.width && len(window.rows) <= screen.frame.height-screen.frame.above-footerRows-window.clear
}

// framed is a window of a heading over rows, each painted as wide as its inside, with the border round them and a
// rule between the heading and the rows that meets the border at both sides.
func (paint paint) framed(heading string, body []string, inner int) paintedWindow {
	edge := paint.parts[partEdge]
	rows := []string{
		edge.Render(frameTopLeft + strings.Repeat(frameAcross, inner) + frameTopRight),
		edge.Render(frameDown) + heading + edge.Render(frameDown),
		edge.Render(frameRuleLeft + strings.Repeat(frameAcross, inner) + frameRuleRight),
	}
	for _, row := range body {
		rows = append(rows, edge.Render(frameDown)+row+edge.Render(frameDown))
	}
	rows = append(rows, edge.Render(frameBottomLeft+strings.Repeat(frameAcross, inner)+frameBottomRight))
	return paintedWindow{rows: rows, width: textWidth(frameDown) + inner + textWidth(frameDown), clear: 0}
}

// laidOver is rows with a window laid over them from a row and a column, as lipgloss composes layers: only the
// rows the window covers are composed again, and they come back with their trailing blanks trimmed, which the
// terminal clears as Bubble Tea draws the screen.
func laidOver(rows, window []string, top, left, width int) []string {
	covered := rows[top : top+len(window)]
	page, over := lipgloss.NewLayer(strings.Join(covered, lineEnd)), lipgloss.NewLayer(strings.Join(window, lineEnd)).X(left).Z(windowLayerOrder)
	layers := lipgloss.NewCompositor(page, over)
	canvas := lipgloss.NewCanvas(width, len(window)).Compose(layers)
	return slices.Replace(slices.Clone(rows), top, top+len(window), strings.Split(canvas.Render(), lineEnd)...)
}
