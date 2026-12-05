package tui

import (
	"slices"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// card lays out an approval card from a column as lines of the text's column (DESIGN.md, The TUI): who asks and the
// state of the domain's signature, what the payment is for and its amount, the payee and its note, the checkbox and
// the foot, each part under a quiet rule across the card; its caption under it, muted, as a picture's.
func (layout layout) card(card document.Card, column int) []line {
	inside := layout
	inside.width = min(look.Card, layout.width-column)
	parts := [][]line{inside.cardHead(card)}
	if card.Item != "" || card.Amount != "" {
		parts = append(parts, inside.pairedRows(textWords(card.Item, kindText), textWords(card.Amount, kindStrong)))
	}
	parts = append(parts, inside.cardPayee(card))
	if card.Tick != "" {
		parts = append(parts, inside.cardTick(card))
	}
	if foot := inside.cardFootLines(card.Foot); len(foot) > 0 {
		parts = append(parts, foot)
	}
	lines := []line{}
	for place, part := range parts {
		if place > 0 {
			lines = append(lines, quietRule(0, inside.width))
		}
		lines = append(lines, part...)
	}
	return append(shiftedLines(lines, column), layout.fill(textWords(card.Caption, kindMuted), column)...)
}

// cardHead is who asks, bold, and at the right the state of the domain's signature, with under it the payee's place in
// the registry where the card names one.
func (layout layout) cardHead(card document.Card) []line {
	return layout.pairedRows(textWords(card.Domain, kindStrong), layout.signatureWords(card.Signature), layout.registryWords(card.Registry))
}

// registryWords are the state of a payee's place in the registry: a mark of the colour of a thing passed or failed,
// then its words muted; none where the card names no state.
func (layout layout) registryWords(state document.RegistryState) []word {
	words := layout.siteFrame.Words
	switch state {
	case document.RegistryListed:
		return slices.Concat([]word{wordOf(look.DoneMark, kindDoneMark)}, textWords(words.CardRegistryListed, kindMuted))
	case document.RegistryUnlisted:
		return slices.Concat([]word{wordOf(look.FailedMark, kindError)}, textWords(words.CardRegistryUnlisted, kindMuted))
	case document.RegistryNone:
	}
	return nil
}

// signatureWords are the state of a domain's signature: a mark of the colour of a thing passed or failed, then its
// words muted; a domain that signs nothing says so in words alone. The two marks differ in shape, so each needs no
// colour to be told.
func (layout layout) signatureWords(state document.SignatureState) []word {
	words := layout.siteFrame.Words
	switch state {
	case document.SignatureOK:
		return slices.Concat([]word{wordOf(look.DoneMark, kindDoneMark)}, textWords(words.CardSignature, kindMuted))
	case document.SignatureFailed:
		return slices.Concat([]word{wordOf(look.FailedMark, kindError)}, textWords(words.CardSignatureFailed, kindMuted))
	case document.SignatureNone:
		return textWords(words.CardNoSignature, kindMuted)
	}
	return nil
}

// cardPayee is the payee's label, muted, with the payee at the right, and the note under them, muted, at the right.
func (layout layout) cardPayee(card document.Card) []line {
	payee := layout.pairedRows(textWords(layout.siteFrame.Words.CardPayee, kindMuted), textWords(card.Payee, kindText))
	return append(payee, layout.rightAligned(layout.fill(textWords(card.Note, kindMuted), 0))...)
}

// cardTick is the checkbox, its brackets muted, with its words after it, going on under themselves.
func (layout layout) cardTick(card document.Card) []line {
	ticked := space
	if card.Ticked {
		ticked = look.TickedMark
	}
	lead := line{gapRun(0), plainRun(look.TickBoxOpens, kindMuted), plainRun(ticked, kindText), plainRun(look.TickBoxCloses, kindMuted), gapRun(spaceWidth)}
	return layout.continued(lead, textWords(card.Tick, kindText), runsWidth(lead))
}

// cardFootLines is what a card shows at its foot: its buttons at the right, or what was done with it; none where it
// shows nothing there.
func (layout layout) cardFootLines(foot document.CardFoot) []line {
	switch typed := foot.(type) {
	case document.CardActions:
		buttons := make([]formButton, 0, len(typed.Actions))
		for _, action := range typed.Actions {
			buttons = append(buttons, layout.cardButton(action))
		}
		return buttonsRow(buttons, layout.width).lines
	case document.CardOutcome:
		return layout.cardOutcome(typed)
	case nil:
	}
	return nil
}

// cardButton is the button of an action: the one that lets the payment go on the accent, as the form's Next, the one
// that stops it on the quiet ground, as its Skip.
func (layout layout) cardButton(action document.CardAction) formButton {
	words := layout.siteFrame.Words
	switch action {
	case document.ActionConfirm:
		return formButton{words: words.CardConfirm, kind: kindButton, focused: false}
	case document.ActionDecline:
		return formButton{words: words.CardDecline, kind: kindQuietButton, focused: false}
	}
	return formButton{words: "", kind: kindText, focused: false}
}

// cardOutcome is what a human did with the card: a mark of the colour of a thing passed or failed and the word for it,
// and the time, muted, at the right.
func (layout layout) cardOutcome(outcome document.CardOutcome) []line {
	words := layout.siteFrame.Words
	var done []word
	switch outcome.Kind {
	case document.OutcomeConfirmed:
		done = slices.Concat([]word{wordOf(look.DoneMark, kindDoneMark)}, textWords(words.CardConfirmed, kindText))
	case document.OutcomeDeclined:
		done = slices.Concat([]word{wordOf(look.FailedMark, kindError)}, textWords(words.CardDeclined, kindText))
	}
	return layout.pairedRows(done, textWords(outcome.At, kindMuted))
}

// pairedRows are words at the left of a row and the words at its right, each standing in lines of its own at the right
// edge, the first level with the left's first line; none where the words are none. Where the widest leaves less room
// than the left's widest word, they stand under the left ones.
func (layout layout) pairedRows(left []word, rights ...[]word) []line {
	right := []line{}
	for _, shown := range rights {
		right = append(right, layout.fill(shown, 0)...)
	}
	if len(right) == 0 {
		return layout.fill(left, 0)
	}
	rightWidth := widestRun(right)
	beside := layout
	beside.width = layout.width - rightWidth - columnGap
	if beside.width < widestWord(left) {
		return append(layout.fill(left, 0), layout.rightAligned(right)...)
	}
	column := layout
	column.width = rightWidth
	return besideLines(beside.fill(left, 0), layout.width-rightWidth, column.rightAligned(right))
}

// widestRun is how many columns the widest of lines takes.
func widestRun(lines []line) int {
	widest := 0
	for _, shown := range lines {
		widest = max(widest, runsWidth(shown))
	}
	return widest
}

// rightAligned are lines each standing at the right edge of the layout's width.
func (layout layout) rightAligned(lines []line) []line {
	aligned := make([]line, 0, len(lines))
	for _, shown := range lines {
		aligned = append(aligned, slices.Concat(line{gapRun(layout.width - runsWidth(shown))}, shown))
	}
	return aligned
}

// widestWord is how many columns the widest of words takes.
func widestWord(words []word) int {
	widest := 0
	for _, next := range words {
		widest = max(widest, wordsWidth([]word{next}))
	}
	return widest
}
