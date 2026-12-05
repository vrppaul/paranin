package content

import (
	"slices"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"go.yaml.in/yaml/v3"
)

// Card is the approval card a human sees before an agent's payment, a post shows as a block of its own
// (docs/FOUNDATION.md §5.4, Layout of a post): who asks and whether the domain's signature holds, what the payment is
// for, its amount and its payee, and at its foot either the actions the human may take or the outcome of the one taken.
type Card struct {
	// Domain is who asks for the payment
	Domain    string
	Signature SignatureState
	// Registry is whether the payee stands in a registry of trusted payees; none where the card names no state
	Registry RegistryState
	// Item is what the payment is for; none where the card names none
	Item string
	// Amount is written as the author writes it, 0.50 USD; none where the card shows none
	Amount string
	Payee  string
	// Note stands under the payee, "new, never paid before"; none where the card has none
	Note string
	// Tick is a checkbox's words; none where the card has no checkbox
	Tick string
	// Ticked is whether the checkbox is ticked, a card with a Tick alone
	Ticked bool
	// Foot is what the card shows at its foot, its actions or its outcome; nil where it shows nothing there
	Foot CardFoot
	// Alt is the words that stand for the card wherever it is not drawn
	Alt string
	// Caption is the line under the card; none where it writes none
	Caption string
}

// CardFoot is what a card shows at its foot, one of its kinds.
//
//sumtype:decl
type CardFoot interface {
	cardFoot()
}

// CardActions are the buttons a card offers, in the author's order.
type CardActions struct {
	Actions []CardAction
}

// CardOutcome is what a human did with a card: the kind of it, and the time as the author writes it, none where the
// card writes none.
type CardOutcome struct {
	Kind OutcomeKind
	At   string
}

func (CardActions) cardFoot() {}
func (CardOutcome) cardFoot() {}

// SignatureState is the state of the domain's signature a card shows.
type SignatureState string

// The states of a domain's signature
const (
	SignatureOK     SignatureState = "ok"
	SignatureFailed SignatureState = "failed"
	SignatureNone   SignatureState = "none"
)

// signatureStates are the states of a signature a card may show, each named once.
func signatureStates() map[SignatureState]bool {
	return map[SignatureState]bool{SignatureOK: true, SignatureFailed: true, SignatureNone: true}
}

// RegistryState is whether the payee of a card stands in a registry of trusted payees.
type RegistryState string

// The states of a payee's place in the registry; a card that says nothing of it holds the empty state
const (
	RegistryListed   RegistryState = "listed"
	RegistryUnlisted RegistryState = "unlisted"
)

// registryStates are the states of the registry a card may name, each named once.
func registryStates() map[RegistryState]bool {
	return map[RegistryState]bool{RegistryListed: true, RegistryUnlisted: true}
}

// CardAction is a button a card offers.
type CardAction string

// The buttons a card may offer
const (
	CardConfirm CardAction = "confirm"
	CardDecline CardAction = "decline"
)

// cardActions are the buttons a card may offer, each named once.
func cardActions() map[CardAction]bool {
	return map[CardAction]bool{CardConfirm: true, CardDecline: true}
}

// OutcomeKind is what a human did with a card.
type OutcomeKind string

// The outcomes a card may show
const (
	OutcomeConfirmed OutcomeKind = "confirmed"
	OutcomeDeclined  OutcomeKind = "declined"
)

// outcomeKinds are the outcomes a card may show, each named once.
func outcomeKinds() map[OutcomeKind]bool {
	return map[OutcomeKind]bool{OutcomeConfirmed: true, OutcomeDeclined: true}
}

// KindCard is the kind of a card's node in a post's tree.
var KindCard = ast.NewNodeKind("Card") //nolint:gochecknoglobals // goldmark names a kind once, by a count it keeps, as its own extensions do

// CardNode is a card where a post's tree holds it, read from its fenced block as the post is parsed: the card, and the
// faults its reading found, each at its line counted from the block's fence, which the load writes at the post's
// lines.
type CardNode struct {
	ast.BaseBlock
	Card   Card
	faults readingFaults
}

// Kind implements ast.Node.Kind.
func (*CardNode) Kind() ast.NodeKind {
	return KindCard
}

// Dump implements ast.Node.Dump.
func (node *CardNode) Dump(source []byte, level int) {
	ast.DumpHelper(node, source, level, nil, nil)
}

// The language a card's fenced block names
const cardLanguage = "card"

// The keys of a card's body, and of its outcome's
const (
	domainKey    = "domain"
	signatureKey = "signature"
	registryKey  = "registry"
	itemKey      = "item"
	amountKey    = "amount"
	payeeKey     = "payee"
	noteKey      = "note"
	tickKey      = "tick"
	tickedKey    = "ticked"
	actionsKey   = "actions"
	outcomeKey   = "outcome"
	kindKey      = "kind"
	atKey        = "at"
)

// cardKeys are the keys a card's body takes, alt text and caption among them.
func cardKeys() []string {
	return []string{
		domainKey, signatureKey, registryKey, itemKey, amountKey, payeeKey, noteKey, tickKey, tickedKey, actionsKey, outcomeKey, altKey,
		captionKey,
	}
}

// outcomeKeys are the keys a card's outcome takes.
func outcomeKeys() []string {
	return []string{kindKey, atKey}
}

// cardReading reads each fenced block of a post's tree whose language is card into a card's node as the post is
// parsed, so nothing changes the tree after the load: never a block of code, whatever its body holds.
type cardReading struct{}

// Transform implements parser.ASTTransformer: each card's fenced block, wherever it stands, becomes its node.
func (cardReading) Transform(tree *ast.Document, reader text.Reader, _ parser.Context) {
	written := Markdown{Source: reader.Source(), Tree: tree}
	for _, fence := range fencesIn(written, tree, cardLanguage) {
		fence.Parent().ReplaceChild(fence.Parent(), fence, readCard(written.Source, fence))
	}
}

// readCard reads a card's fenced block into its node at the block's place: a body that is a mapping of the keys a card
// takes, none else.
func readCard(source []byte, fence *ast.FencedCodeBlock) *CardNode {
	reading := newBlockReading(cardWord, fencedBody(source, fence.Lines()))
	card := Card{
		Domain: "", Signature: "", Registry: "", Item: "", Amount: "", Payee: "", Note: "", Tick: "", Ticked: false, Foot: nil,
		Alt: "", Caption: "",
	}
	if mapping, isMapping := reading.mapping(); isMapping {
		reading.inspect(mapping)
		reading.refuseUnknownKeys(mapping, cardKeys())
		card = reading.card(mapping)
	}
	node := &CardNode{BaseBlock: ast.BaseBlock{}, Card: card, faults: reading.faults}
	node.SetPos(fence.Pos())
	return node
}

// card is the card a body's mapping writes, each key held to its form.
func (reading *blockReading) card(mapping *yaml.Node) Card {
	return Card{
		Domain:    reading.requiredLine(mapping, domainKey, fenceOffset),
		Signature: requiredChoiceOf(reading, mapping, signatureKey, signatureStates(), fenceOffset),
		Registry:  optionalChoiceOf(reading, mapping, registryKey, registryStates()),
		Item:      reading.optionalLine(mapping, itemKey),
		Amount:    reading.optionalLine(mapping, amountKey),
		Payee:     reading.requiredLine(mapping, payeeKey, fenceOffset),
		Note:      reading.optionalLine(mapping, noteKey),
		Tick:      reading.optionalLine(mapping, tickKey),
		Ticked:    reading.ticked(mapping),
		Foot:      reading.foot(mapping),
		Alt:       reading.altText(mapping),
		Caption:   reading.optionalLine(mapping, captionKey),
	}
}

// ticked is whether a card's checkbox is ticked: true or false, written beside the checkbox's words alone.
func (reading *blockReading) ticked(mapping *yaml.Node) bool {
	value, written := valueOf(mapping, tickedKey)
	if !written {
		return false
	}
	var ticked bool
	_, hasCheckbox := valueOf(mapping, tickKey)
	switch {
	case value.Decode(&ticked) != nil:
		reading.faults.add(value.Line, FaultMisshapen, cardTruthProblem)
		return false
	case !hasCheckbox:
		reading.faults.add(value.Line, FaultMisshapen, cardTickedProblem)
		return false
	}
	return ticked
}

// foot is what a card shows at its foot: its actions or its outcome, which it writes one of; nil where it writes
// none. A card that writes both is a fault at the line of the key written second.
func (reading *blockReading) foot(mapping *yaml.Node) CardFoot {
	actions, hasActions := reading.actions(mapping)
	outcome, hasOutcome := reading.outcome(mapping)
	switch {
	case hasActions && hasOutcome:
		reading.faults.add(max(keyOf(mapping, actionsKey).Line, keyOf(mapping, outcomeKey).Line), FaultMisshapen, cardFootProblem)
		return nil
	case hasActions:
		return actions
	case hasOutcome:
		return outcome
	}
	return nil
}

// actions are the buttons a card offers, a list of the choices cardActions names, each once, in the order written, and
// at least one: a list of none says nothing, and its key is left out; and whether the card writes them.
func (reading *blockReading) actions(mapping *yaml.Node) (CardActions, bool) {
	actions := CardActions{Actions: []CardAction{}}
	list, written := valueOf(mapping, actionsKey)
	switch {
	case !written:
		return actions, false
	case list.Kind != yaml.SequenceNode:
		reading.faults.add(list.Line, FaultMisshapen, blockListProblem, reading.block, actionsKey)
		return actions, true
	case len(list.Content) == 0:
		reading.faults.add(list.Line, FaultEmpty, cardNoActionsProblem)
		return actions, true
	}
	for _, item := range list.Content {
		action, isChoice := choiceOf(reading, item, actionsKey, cardActions())
		switch {
		case !isChoice:
		case slices.Contains(actions.Actions, action):
			reading.faults.add(item.Line, FaultNamedTwice, cardActionTwiceProblem, action)
		default:
			actions.Actions = append(actions.Actions, action)
		}
	}
	return actions, true
}

// outcome is what a card shows in place of its actions: a mapping of its kind and its time; and whether the card
// writes it.
func (reading *blockReading) outcome(mapping *yaml.Node) (CardOutcome, bool) {
	value, written := valueOf(mapping, outcomeKey)
	if !written {
		return CardOutcome{Kind: "", At: ""}, false
	}
	if value.Kind != yaml.MappingNode {
		reading.faults.add(value.Line, FaultMisshapen, blockMappingKeyProblem, reading.block, outcomeKey)
		return CardOutcome{Kind: "", At: ""}, true
	}
	reading.refuseUnknownKeys(value, outcomeKeys())
	return CardOutcome{
		Kind: requiredChoiceOf(reading, value, kindKey, outcomeKinds(), value.Line),
		At:   reading.optionalLine(value, atKey),
	}, true
}
