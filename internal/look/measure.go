package look

import "github.com/clipperhouse/displaywidth"

// CellsOf is how many cells of a monospace grid a text takes, a wide glyph two: a terminal's measure, as the TUI's
// terminal library takes it, displaywidth's with its default options. It measures plain text: a text holding escapes,
// or measured where RUNEWIDTH_EASTASIAN counts ambiguous letters wide, is not its case.
//
//wrapper:the one place a text is measured in cells outside the TUI, so a diagram's layout and its drawing agree
func CellsOf(text string) int {
	return displaywidth.String(text)
}

// Cluster is a grapheme cluster of a text, what a terminal draws in one place, a letter with its accents or an emoji of
// several joined, and the cells it takes.
type Cluster struct {
	Text  string
	Cells int
}

// ClustersOf are a text's grapheme clusters in order, each with the cells it takes, cut and counted as CellsOf counts
// the text whole, so a drawing that writes them cell by cell stands where its layout measured it.
func ClustersOf(text string) []Cluster {
	clusters := []Cluster{}
	graphemes := displaywidth.StringGraphemes(text)
	for graphemes.Next() {
		clusters = append(clusters, Cluster{Text: graphemes.Value(), Cells: graphemes.Width()})
	}
	return clusters
}
