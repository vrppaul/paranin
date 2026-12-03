package text

import (
	"strings"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// card writes an approval card from an indent as the lines compose writes it, the same layout the terminal draws, with
// no colour; its caption under it.
func (writer manualWriter) card(indent int, card document.Card) []string {
	lines := compose.CardLines(card, writer.siteWords, min(look.Card, pageWidth-indent))
	for place := range lines {
		lines[place] = strings.Repeat(space, indent) + lines[place]
	}
	return append(lines, paragraph(indent, 0, fieldWords(card.Caption))...)
}
