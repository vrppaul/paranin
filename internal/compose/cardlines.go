package compose

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
	"github.com/vrppaul/paranin/internal/words"
)

// How a card is written as plain lines (DESIGN.md, The TUI): the marks round a button's words, the gap between two
// buttons, the gap a right-aligned text keeps from what stands left of it, and the blank a line is padded with.
const (
	cardButtonOpens  = "[ "
	cardButtonCloses = " ]"
	cardButtonsJoint = "  "
	cardColumnGap    = 2
	cardSpace        = " "
)

// CardLines writes an approval card as plain lines of a width, of the same layout the terminal draws: who asks and the
// state of the domain's signature, what the payment is for and its amount, the payee and its note, the checkbox and the
// foot, each part under a rule across the card. A face that has no stylesheet to draw a card by, the manual and a feed,
// writes them as they are.
func CardLines(card document.Card, siteWords words.Words, width int) []string {
	parts := [][]string{pairedLines(card.Domain, signatureText(siteWords, card.Signature), width)}
	if card.Item != "" || card.Amount != "" {
		parts = append(parts, pairedLines(card.Item, card.Amount, width))
	}
	parts = append(parts, payeeLines(siteWords, card, width))
	if card.Tick != "" {
		parts = append(parts, tickLines(card, width))
	}
	if foot := footLines(siteWords, card.Foot, width); len(foot) > 0 {
		parts = append(parts, foot)
	}
	lines := []string{}
	for place, part := range parts {
		if place > 0 {
			lines = append(lines, strings.Repeat(look.BoxAcross, width))
		}
		lines = append(lines, part...)
	}
	return lines
}

// signatureText is the state of a domain's signature: a mark, then its words; a domain that signs nothing says so in
// words alone.
func signatureText(siteWords words.Words, state document.SignatureState) string {
	switch state {
	case document.SignatureOK:
		return look.DoneMark + cardSpace + siteWords.CardSignature
	case document.SignatureFailed:
		return look.FailedMark + cardSpace + siteWords.CardSignatureFailed
	case document.SignatureNone:
		return siteWords.CardNoSignature
	}
	return ""
}

// payeeLines are the payee's label with the payee at the right, and the note under them at the right.
func payeeLines(siteWords words.Words, card document.Card, width int) []string {
	lines := pairedLines(siteWords.CardPayee, card.Payee, width)
	for _, line := range wrapped(strings.Fields(card.Note), width) {
		lines = append(lines, rightAligned(line, width))
	}
	return lines
}

// tickLines are the checkbox, ticked or not, with its words after it, going on under themselves.
func tickLines(card document.Card, width int) []string {
	ticked := cardSpace
	if card.Ticked {
		ticked = look.TickedMark
	}
	lead := look.TickBoxOpens + ticked + look.TickBoxCloses + cardSpace
	lines := []string{}
	for place, line := range wrapped(strings.Fields(card.Tick), width-cellsOf(lead)) {
		if place == 0 {
			lines = append(lines, lead+line)
			continue
		}
		lines = append(lines, strings.Repeat(cardSpace, cellsOf(lead))+line)
	}
	return lines
}

// footLines are what a card shows at its foot: its buttons at the right, or what was done with it and when; none where
// it shows nothing there.
func footLines(siteWords words.Words, foot document.CardFoot, width int) []string {
	switch typed := foot.(type) {
	case document.CardActions:
		buttons := make([]string, 0, len(typed.Actions))
		for _, action := range typed.Actions {
			buttons = append(buttons, cardButtonOpens+actionWords(siteWords, action)+cardButtonCloses)
		}
		return []string{rightAligned(strings.Join(buttons, cardButtonsJoint), width)}
	case document.CardOutcome:
		return pairedLines(outcomeText(siteWords, typed.Kind), typed.At, width)
	case nil:
	}
	return nil
}

// actionWords are the words of an action's button.
func actionWords(siteWords words.Words, action document.CardAction) string {
	switch action {
	case document.ActionConfirm:
		return siteWords.CardConfirm
	case document.ActionDecline:
		return siteWords.CardDecline
	}
	return ""
}

// outcomeText is what a human did with a card: a mark, then the word for it.
func outcomeText(siteWords words.Words, kind document.OutcomeKind) string {
	switch kind {
	case document.OutcomeConfirmed:
		return look.DoneMark + cardSpace + siteWords.CardConfirmed
	case document.OutcomeDeclined:
		return look.FailedMark + cardSpace + siteWords.CardDeclined
	}
	return ""
}

// pairedLines are a text at the left of a row and a text at its right, level with the left one's first line; where the
// right one leaves less room than the left one's widest word, it stands under the left one, at the right. The terminal
// lays a row out the same way.
func pairedLines(left, right string, width int) []string {
	leftWords := strings.Fields(left)
	if right == "" {
		return wrapped(leftWords, width)
	}
	room := width - cellsOf(right) - cardColumnGap
	if len(leftWords) == 0 {
		return []string{rightAligned(right, width)}
	}
	if room < widestWord(leftWords) {
		return slices.Concat(wrapped(leftWords, width), []string{rightAligned(right, width)})
	}
	lines := wrapped(leftWords, room)
	lines[0] += strings.Repeat(cardSpace, width-cellsOf(lines[0])-cellsOf(right)) + right
	return lines
}

// wrapped breaks words into lines of at most a width: a word whole where it fits, and a word longer than the width on a
// line of its own.
func wrapped(texts []string, width int) []string {
	lines := []string{}
	line := ""
	for _, word := range texts {
		switch {
		case line == "":
			line = word
		case cellsOf(line)+1+cellsOf(word) <= width:
			line += cardSpace + word
		default:
			lines = append(lines, line)
			line = word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

// widestWord is how many cells the widest of texts takes.
func widestWord(texts []string) int {
	widest := 0
	for _, word := range texts {
		widest = max(widest, cellsOf(word))
	}
	return widest
}

// rightAligned is a line standing at the right edge of a width.
func rightAligned(line string, width int) string {
	return strings.Repeat(cardSpace, max(width-cellsOf(line), 0)) + line
}

// cellsOf is how many terminal cells a text takes, one for each letter.
//
//wrapper:names how a text is measured in cells, which every line a card is laid out in reads
func cellsOf(text string) int {
	return utf8.RuneCountInString(text)
}
