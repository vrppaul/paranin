package text

import (
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/vrppaul/paranin/internal/document"
)

// How many spaces a card's YAML indents a nested mapping by
const cardIndent = 2

// writtenCard is a card as the post's format writes it back: its keys in the order the format lists them, a key the
// card leaves out left out. They are this face's own words for the format, as content's reading has its own: a face
// reads no part of content.
type writtenCard struct {
	Domain    string          `yaml:"domain"`
	Signature string          `yaml:"signature"`
	Registry  string          `yaml:"registry,omitempty"`
	Item      string          `yaml:"item,omitempty"`
	Amount    string          `yaml:"amount,omitempty"`
	Payee     string          `yaml:"payee"`
	Note      string          `yaml:"note,omitempty"`
	Tick      string          `yaml:"tick,omitempty"`
	Ticked    bool            `yaml:"ticked,omitempty"`
	Actions   []string        `yaml:"actions,omitempty"`
	Outcome   *writtenOutcome `yaml:"outcome,omitempty"`
	Alt       string          `yaml:"alt"`
	Caption   string          `yaml:"caption,omitempty"`
}

// writtenOutcome is what a card shows in place of its actions, as the format writes it.
type writtenOutcome struct {
	Kind string `yaml:"kind"`
	At   string `yaml:"at,omitempty"`
}

// signatureWords are the words the format writes each state of a card's signature by.
func signatureWords() map[document.SignatureState]string {
	return map[document.SignatureState]string{
		document.SignatureOK: "ok", document.SignatureFailed: "failed", document.SignatureNone: "none",
	}
}

// registryWords are the words the format writes each state of a payee's place in the registry by; a card that names no
// state writes none.
func registryWords() map[document.RegistryState]string {
	return map[document.RegistryState]string{
		document.RegistryListed: "listed", document.RegistryUnlisted: "unlisted", document.RegistryNone: "",
	}
}

// actionWords are the words the format writes each button of a card by.
func actionWords() map[document.CardAction]string {
	return map[document.CardAction]string{document.ActionConfirm: "confirm", document.ActionDecline: "decline"}
}

// outcomeWords are the words the format writes each outcome of a card by.
func outcomeWords() map[document.OutcomeKind]string {
	return map[document.OutcomeKind]string{document.OutcomeConfirmed: "confirmed", document.OutcomeDeclined: "declined"}
}

// cardYAML writes a card as the YAML mapping of its fenced block, which the post's format reads back as the same card.
func cardYAML(card document.Card) string {
	written := writtenCard{
		Domain: card.Domain, Signature: signatureWords()[card.Signature], Registry: registryWords()[card.Registry], Item: card.Item, Amount: card.Amount, Payee: card.Payee,
		Note: card.Note, Tick: card.Tick, Ticked: card.Ticked, Actions: nil, Outcome: nil, Alt: card.Alt, Caption: card.Caption,
	}
	switch foot := card.Foot.(type) {
	case document.CardActions:
		for _, action := range foot.Actions {
			written.Actions = append(written.Actions, actionWords()[action])
		}
	case document.CardOutcome:
		written.Outcome = &writtenOutcome{Kind: outcomeWords()[foot.Kind], At: foot.At}
	case nil:
	}
	var yamlText strings.Builder
	encoder := yaml.NewEncoder(&yamlText)
	encoder.SetIndent(cardIndent)
	// a card of strings and one list encodes with no error
	_ = encoder.Encode(written)
	_ = encoder.Close()
	return strings.TrimSuffix(yamlText.String(), lineEnd)
}
