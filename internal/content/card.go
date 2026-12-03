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
// for, its amount and its payee, and either the actions the human may take or the outcome of the one taken.
type Card struct {
	// Domain is who asks for the payment
	Domain    string
	Signature SignatureState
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
	// Actions are the buttons the card offers, in the author's order; none where it shows an outcome
	Actions []CardAction
	// Outcome is what the human did, in place of the actions; nil where the card offers them
	Outcome *CardOutcome
	// Alt is the words that stand for the card wherever it is not drawn
	Alt string
	// Caption is the line under the card; none where it writes none
	Caption string
}

// CardOutcome is what a human did with a card: the kind of it, and the time, none where the card writes none.
type CardOutcome struct {
	Kind OutcomeKind
	At   string
}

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
		domainKey, signatureKey, itemKey, amountKey, payeeKey, noteKey, tickKey, tickedKey, actionsKey, outcomeKey, altKey, captionKey,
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
	props := &propsReading{block: cardWord, body: fencedBody(source, fence.Lines()), faults: nil}
	card := Card{
		Domain: "", Signature: "", Item: "", Amount: "", Payee: "", Note: "", Tick: "", Ticked: false,
		Actions: []CardAction{}, Outcome: nil, Alt: "", Caption: "",
	}
	if mapping, isMapping := props.mapping(); isMapping {
		props.inspect(mapping)
		props.refuseUnknownKeys(mapping, cardKeys())
		card = props.card(mapping)
	}
	node := &CardNode{BaseBlock: ast.BaseBlock{}, Card: card, faults: props.faults}
	node.SetPos(fence.Pos())
	return node
}

// card is the card a body's mapping writes, each key held to its form; a card shows its actions or its outcome.
func (reading *propsReading) card(props *yaml.Node) Card {
	card := Card{
		Domain:    reading.requiredLine(props, domainKey, fenceOffset),
		Signature: requiredChoiceOf(reading, props, signatureKey, signatureStates(), fenceOffset),
		Item:      reading.optionalLine(props, itemKey),
		Amount:    reading.optionalLine(props, amountKey),
		Payee:     reading.requiredLine(props, payeeKey, fenceOffset),
		Note:      reading.optionalLine(props, noteKey),
		Tick:      reading.optionalLine(props, tickKey),
		Ticked:    reading.ticked(props),
		Actions:   reading.actions(props),
		Outcome:   reading.outcome(props),
		Alt:       reading.altText(props),
		Caption:   reading.optionalLine(props, captionKey),
	}
	if outcome, written := valueOf(props, outcomeKey); written && len(card.Actions) > 0 {
		reading.faults.add(outcome.Line, FaultMisshapen, cardOutcomeProblem)
	}
	return card
}

// ticked is whether a card's checkbox is ticked: true or false, written beside the checkbox's words alone.
func (reading *propsReading) ticked(props *yaml.Node) bool {
	value, written := valueOf(props, tickedKey)
	if !written {
		return false
	}
	var ticked bool
	_, hasCheckbox := valueOf(props, tickKey)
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

// actions are the buttons a card offers, a list of the choices cardActions names, each once, in the order written.
func (reading *propsReading) actions(props *yaml.Node) []CardAction {
	actions := []CardAction{}
	list, written := valueOf(props, actionsKey)
	if !written {
		return actions
	}
	if list.Kind != yaml.SequenceNode {
		reading.faults.add(list.Line, FaultMisshapen, blockListProblem, reading.block, actionsKey)
		return actions
	}
	for _, item := range list.Content {
		action, isChoice := choiceOf(reading, item, actionsKey, cardActions())
		switch {
		case !isChoice:
		case slices.Contains(actions, action):
			reading.faults.add(item.Line, FaultNamedTwice, cardActionTwiceProblem, action)
		default:
			actions = append(actions, action)
		}
	}
	return actions
}

// outcome is what a card shows in place of its actions: a mapping of its kind and its time; nil where the card writes
// none.
func (reading *propsReading) outcome(props *yaml.Node) *CardOutcome {
	value, written := valueOf(props, outcomeKey)
	if !written {
		return nil
	}
	if value.Kind != yaml.MappingNode {
		reading.faults.add(value.Line, FaultMisshapen, blockMappingKeyProblem, reading.block, outcomeKey)
		return nil
	}
	reading.refuseUnknownKeys(value, outcomeKeys())
	return &CardOutcome{
		Kind: requiredChoiceOf(reading, value, kindKey, outcomeKinds(), value.Line),
		At:   reading.optionalLine(value, atKey),
	}
}
