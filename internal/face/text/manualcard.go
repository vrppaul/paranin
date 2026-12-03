package text

import (
	"slices"
	"strings"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// How a card is written in the manual (DESIGN.md, The TUI): the marks round a
// button's words.
const (
	buttonOpens  = "[ "
	buttonCloses = " ]"
	buttonsJoint = "  "
)

// card writes an approval card from an indent as lines of the same layout the terminal draws, with no colour: who asks
// and the state of the domain's signature, what the payment is for and its amount, the payee and its note, the
// checkbox and the foot, each part under a rule across the card; its caption under it.
func (writer manualWriter) card(indent int, card document.Card) []string {
	width := min(look.Card, pageWidth-indent)
	parts := [][]string{pairedLines(card.Domain, writer.signatureText(card.Signature), width)}
	if card.Item != "" || card.Amount != "" {
		parts = append(parts, pairedLines(card.Item, card.Amount, width))
	}
	parts = append(parts, writer.payeeLines(card, width))
	if card.Tick != "" {
		parts = append(parts, tickLines(card, width))
	}
	if foot := writer.footLines(card.Foot, width); len(foot) > 0 {
		parts = append(parts, foot)
	}
	lines := []string{}
	for place, part := range parts {
		if place > 0 {
			lines = append(lines, strings.Repeat(look.BoxAcross, width))
		}
		lines = append(lines, part...)
	}
	for place := range lines {
		lines[place] = strings.Repeat(space, indent) + lines[place]
	}
	return append(lines, paragraph(indent, 0, fieldWords(card.Caption))...)
}

// signatureText is the state of a domain's signature: a mark, then its words; a domain that signs nothing says so in
// words alone.
func (writer manualWriter) signatureText(state document.SignatureState) string {
	words := writer.siteWords
	switch state {
	case document.SignatureOK:
		return look.DoneMark + space + words.CardSignature
	case document.SignatureFailed:
		return look.FailedMark + space + words.CardSignatureFailed
	case document.SignatureNone:
		return words.CardNoSignature
	}
	return ""
}

// payeeLines are the payee's label with the payee at the right, and the note under them at the right.
func (writer manualWriter) payeeLines(card document.Card, width int) []string {
	lines := pairedLines(writer.siteWords.CardPayee, card.Payee, width)
	for _, line := range wrap(fieldWords(card.Note), width) {
		lines = append(lines, rightAligned(line, width))
	}
	return lines
}

// tickLines are the checkbox, ticked or not, with its words after it, going on under themselves.
func tickLines(card document.Card, width int) []string {
	ticked := space
	if card.Ticked {
		ticked = look.TickedMark
	}
	lead := look.TickBoxOpens + ticked + look.TickBoxCloses + space
	lines := []string{}
	for place, line := range wrap(fieldWords(card.Tick), width-textWidth(lead)) {
		if place == 0 {
			lines = append(lines, lead+line)
			continue
		}
		lines = append(lines, strings.Repeat(space, textWidth(lead))+line)
	}
	return lines
}

// footLines are what a card shows at its foot: its buttons at the right, or what was done with it and when; none where
// it shows nothing there.
func (writer manualWriter) footLines(foot document.CardFoot, width int) []string {
	switch typed := foot.(type) {
	case document.CardActions:
		buttons := make([]string, 0, len(typed.Actions))
		for _, action := range typed.Actions {
			buttons = append(buttons, buttonOpens+writer.actionWords(action)+buttonCloses)
		}
		return []string{rightAligned(strings.Join(buttons, buttonsJoint), width)}
	case document.CardOutcome:
		return pairedLines(writer.outcomeText(typed.Kind), typed.At, width)
	case nil:
	}
	return nil
}

// actionWords are the words of an action's button.
func (writer manualWriter) actionWords(action document.CardAction) string {
	switch action {
	case document.ActionConfirm:
		return writer.siteWords.CardConfirm
	case document.ActionDecline:
		return writer.siteWords.CardDecline
	}
	return ""
}

// outcomeText is what a human did with a card: a mark, then the word for it.
func (writer manualWriter) outcomeText(kind document.OutcomeKind) string {
	switch kind {
	case document.OutcomeConfirmed:
		return look.DoneMark + space + writer.siteWords.CardConfirmed
	case document.OutcomeDeclined:
		return look.FailedMark + space + writer.siteWords.CardDeclined
	}
	return ""
}

// pairedLines are a text at the left of a row and a text at its right, level with the left one's first line; where the
// right one leaves less room than the left one's widest word, it stands under the left one, at the right. The terminal
// lays a row out the same way.
func pairedLines(left, right string, width int) []string {
	leftWords := fieldWords(left)
	if right == "" {
		return wrap(leftWords, width)
	}
	room := width - textWidth(right) - columnGap
	if len(leftWords) == 0 {
		return []string{rightAligned(right, width)}
	}
	if room < widestWord(leftWords) {
		return slices.Concat(wrap(leftWords, width), []string{rightAligned(right, width)})
	}
	lines := wrap(leftWords, room)
	lines[0] += strings.Repeat(space, width-textWidth(lines[0])-textWidth(right)) + right
	return lines
}

// widestWord is how many cells the widest of words takes.
func widestWord(words []manualWord) int {
	widest := 0
	for _, written := range words {
		widest = max(widest, textWidth(written.text()))
	}
	return widest
}

// rightAligned is a line standing at the right edge of a width.
func rightAligned(line string, width int) string {
	return strings.Repeat(space, max(width-textWidth(line), 0)) + line
}
