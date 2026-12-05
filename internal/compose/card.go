package compose

import (
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
)

// card is a card of the body, and the post's page at its anchor: its caption's slug, or the word for a card where it
// has none, counted where an earlier heading, widget or block took it.
func (reader bodyReader) card(card content.Card) document.Card {
	return document.Card{
		Domain: card.Domain, Signature: signatureStates()[card.Signature], Registry: registryStates()[card.Registry], Item: card.Item, Amount: card.Amount, Payee: card.Payee,
		Note: card.Note, Tick: card.Tick, Ticked: card.Ticked, Foot: cardFootOf(card.Foot), Alt: card.Alt, Caption: card.Caption,
		Live: reader.anchorFor(card.Caption, cardAnchor),
	}
}

// signatureStates are the states of a signature a card shows, as the document names them.
func signatureStates() map[content.SignatureState]document.SignatureState {
	return map[content.SignatureState]document.SignatureState{
		content.SignatureOK: document.SignatureOK, content.SignatureFailed: document.SignatureFailed, content.SignatureNone: document.SignatureNone,
	}
}

// registryStates are the states of a payee's place in the registry, as the document names them; a card that names none
// is the document's none.
func registryStates() map[content.RegistryState]document.RegistryState {
	return map[content.RegistryState]document.RegistryState{
		content.RegistryListed: document.RegistryListed, content.RegistryUnlisted: document.RegistryUnlisted,
	}
}

// cardActions are the buttons a card offers, as the document names them.
func cardActions() map[content.CardAction]document.CardAction {
	return map[content.CardAction]document.CardAction{
		content.CardConfirm: document.ActionConfirm, content.CardDecline: document.ActionDecline,
	}
}

// outcomeKinds are what a human may have done with a card, as the document names them.
func outcomeKinds() map[content.OutcomeKind]document.OutcomeKind {
	return map[content.OutcomeKind]document.OutcomeKind{
		content.OutcomeConfirmed: document.OutcomeConfirmed, content.OutcomeDeclined: document.OutcomeDeclined,
	}
}

// cardFootOf is what a card shows at its foot, its actions or its outcome; nil where it shows nothing.
func cardFootOf(foot content.CardFoot) document.CardFoot {
	switch typed := foot.(type) {
	case content.CardActions:
		actions := make([]document.CardAction, 0, len(typed.Actions))
		for _, action := range typed.Actions {
			actions = append(actions, cardActions()[action])
		}
		return document.CardActions{Actions: actions}
	case content.CardOutcome:
		return document.CardOutcome{Kind: outcomeKinds()[typed.Kind], At: typed.At}
	case nil:
	}
	return nil
}
