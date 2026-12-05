package content

import (
	"reflect"
	"slices"
	"testing"
)

// The keys every card needs, which a case of the tables below writes on, or leaves one of out
const (
	cardDomainLine    = "domain: shop.example\n"
	cardSignatureLine = "signature: ok\n"
	cardPayeeLine     = "payee: Shop Ltd\n"
	cardAltLine       = "alt: An approval card.\n"
	cardRequired      = cardDomainLine + cardSignatureLine + cardPayeeLine + cardAltLine
)

// A card block reads as its card: the domain asking and the state of its signature, what the payment is for, its
// amount and its payee, a note under the payee, a checkbox and whether it is ticked, the actions in the author's order
// or the outcome in their place, and the alt text and the caption.
func TestACardBlockReadsAsItsCard(test *testing.T) {
	cases := []struct {
		name string
		body string
		want Card
	}{
		{
			name: "a card at rest, every key written",
			body: "domain: shop.example\nsignature: failed\nregistry: unlisted\nitem: A pair of shoes\namount: 0.50 USD\npayee: Shop Ltd\n" +
				"note: new, never paid before\ntick: Remember this payee\nticked: true\nactions: [decline, confirm]\n" +
				"alt: An approval card.\ncaption: What the human sees.\n",
			want: Card{
				Domain: "shop.example", Signature: SignatureFailed, Registry: RegistryUnlisted, Item: "A pair of shoes", Amount: "0.50 USD", Payee: "Shop Ltd",
				Note: "new, never paid before", Tick: "Remember this payee", Ticked: true,
				Foot: CardActions{Actions: []CardAction{CardDecline, CardConfirm}}, Alt: "An approval card.", Caption: "What the human sees.",
			},
		},
		{
			name: "a card with its required keys alone",
			body: cardRequired,
			want: Card{
				Domain: "shop.example", Signature: SignatureOK, Registry: "", Item: "", Amount: "", Payee: "Shop Ltd", Note: "", Tick: "", Ticked: false,
				Foot: nil, Alt: "An approval card.", Caption: "",
			},
		},
		{
			name: "a card whose payee stands in the registry",
			body: cardRequired + "registry: listed\n",
			want: Card{
				Domain: "shop.example", Signature: SignatureOK, Registry: RegistryListed, Item: "", Amount: "", Payee: "Shop Ltd", Note: "", Tick: "",
				Ticked: false, Foot: nil, Alt: "An approval card.", Caption: "",
			},
		},
		{
			name: "a card with one action and no signature",
			body: "domain: shop.example\nsignature: none\npayee: Shop Ltd\nactions:\n  - decline\nalt: An approval card.\n",
			want: Card{
				Domain: "shop.example", Signature: SignatureNone, Registry: "", Item: "", Amount: "", Payee: "Shop Ltd", Note: "", Tick: "", Ticked: false,
				Foot: CardActions{Actions: []CardAction{CardDecline}}, Alt: "An approval card.", Caption: "",
			},
		},
		{
			name: "a card with an outcome and the time of it",
			body: cardRequired + "outcome:\n  kind: confirmed\n  at: 12:04\n",
			want: Card{
				Domain: "shop.example", Signature: SignatureOK, Registry: "", Item: "", Amount: "", Payee: "Shop Ltd", Note: "", Tick: "", Ticked: false,
				Foot: CardOutcome{Kind: OutcomeConfirmed, At: "12:04"}, Alt: "An approval card.", Caption: "",
			},
		},
		{
			name: "a card with an outcome and no time",
			body: cardRequired + "outcome: {kind: declined}\n",
			want: Card{
				Domain: "shop.example", Signature: SignatureOK, Registry: "", Item: "", Amount: "", Payee: "Shop Ltd", Note: "", Tick: "", Ticked: false,
				Foot: CardOutcome{Kind: OutcomeDeclined, At: ""}, Alt: "An approval card.", Caption: "",
			},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := sampleWith(test, samplePost, "Its text.", "```card\n"+testCase.body+"```")
			snapshot, err := Load(writtenFile(fixtureFolder(test), samplePostFile, written))
			if err != nil {
				test.Fatalf("Load with the card %q = %v, want no error", testCase.body, err)
			}
			// the card stands in place of the sample's last paragraph
			last := postNamed(test, snapshot, "", samplePostSlug).Body.Tree.LastChild()
			node, isCard := last.(*CardNode)
			if !isCard {
				test.Fatalf("the card %q reads as a %v, want a card", testCase.body, last.Kind())
			}
			if !reflect.DeepEqual(node.Card, testCase.want) {
				test.Errorf("the card %q reads as\n%+v\nwant\n%+v", testCase.body, node.Card, testCase.want)
			}
		})
	}
}

// A card the format refuses is a fault of its kind at the post's line of what is wrong: its fence where the card as a
// whole is, or a key it lacks, and the line of a value or a key where one stands.
func TestACardWithAFaultIsRefusedAtItsLine(test *testing.T) {
	cases := []struct {
		name        string
		replacement string
		want        placedFault
	}{
		{name: "a body that is no YAML", replacement: "```card\ndomain: [a\n```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotYAML}},
		{name: "an empty body", replacement: "```card\n```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotAMapping}},
		{name: "two documents", replacement: "```card\n" + cardRequired + "---\n" + cardRequired + "```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotAMapping}},
		{name: "a body that is a list", replacement: "```card\n- domain\n```", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultNotAMapping}},
		{name: "a key no card has", replacement: "```card\n" + cardRequired + "price: 4\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultMisshapen}},
		{name: "a key twice", replacement: "```card\n" + cardRequired + "payee: Other\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultNamedTwice}},
		{name: "an anchor", replacement: "```card\n" + cardRequired + "item: &shoes Shoes\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultAnchor}},
		{name: "an escape in a value", replacement: "```card\n" + cardRequired + "item: \"A \\e[2J item\"\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultActedOnCharacter}},
		{name: "no domain", replacement: "```card\n" + cardSignatureLine + cardPayeeLine + cardAltLine + "```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultEmpty}},
		{name: "a domain of two lines", replacement: "```card\ndomain: |\n  shop\n  example\n" + cardSignatureLine + cardPayeeLine + cardAltLine + "```", want: placedFault{file: samplePostFile, field: "", line: 13, kind: FaultNotOneLine}},
		{name: "a payee of spaces", replacement: "```card\n" + cardDomainLine + cardSignatureLine + "payee: \"  \"\n" + cardAltLine + "```", want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultNotOneLine}},
		{name: "an amount that is a list", replacement: "```card\n" + cardRequired + "amount: [1, 2]\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultNotOneLine}},
		{name: "no signature", replacement: "```card\n" + cardDomainLine + cardPayeeLine + cardAltLine + "```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultEmpty}},
		{name: "a signature of no state", replacement: "```card\n" + cardDomainLine + "signature: maybe\n" + cardPayeeLine + cardAltLine + "```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultNoneOfTheChoices}},
		{name: "a signature that is a list", replacement: "```card\n" + cardDomainLine + "signature: [ok]\n" + cardPayeeLine + cardAltLine + "```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultMisshapen}},
		{name: "a registry of no state", replacement: "```card\n" + cardRequired + "registry: maybe\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultNoneOfTheChoices}},
		{name: "a registry that is a list", replacement: "```card\n" + cardRequired + "registry: [listed]\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultMisshapen}},
		{name: "no payee", replacement: "```card\n" + cardDomainLine + cardSignatureLine + cardAltLine + "```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultEmpty}},
		{name: "no alt text", replacement: "```card\n" + cardDomainLine + cardSignatureLine + cardPayeeLine + "```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNoAlt}},
		{name: "a caption of two lines", replacement: "```card\n" + cardRequired + "caption: \"One\\ntwo.\"\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultNotOneLine}},
		{name: "ticked with no checkbox", replacement: "```card\n" + cardRequired + "ticked: true\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultMisshapen}},
		{name: "ticked as no truth", replacement: "```card\n" + cardRequired + "tick: Remember\nticked: soon\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultMisshapen}},
		{name: "an action of no kind", replacement: "```card\n" + cardRequired + "actions:\n  - confirm\n  - pay\n```", want: placedFault{file: samplePostFile, field: "", line: 19, kind: FaultNoneOfTheChoices}},
		{name: "an action twice", replacement: "```card\n" + cardRequired + "actions:\n  - confirm\n  - confirm\n```", want: placedFault{file: samplePostFile, field: "", line: 19, kind: FaultNamedTwice}},
		{name: "actions that are no list", replacement: "```card\n" + cardRequired + "actions: confirm\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultMisshapen}},
		{name: "an outcome that is no mapping", replacement: "```card\n" + cardRequired + "outcome: confirmed\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultMisshapen}},
		{name: "an outcome of no kind", replacement: "```card\n" + cardRequired + "outcome:\n  kind: paid\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultNoneOfTheChoices}},
		{name: "an outcome with no kind", replacement: "```card\n" + cardRequired + "outcome:\n  at: 12:04\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultEmpty}},
		{name: "a key no outcome has", replacement: "```card\n" + cardRequired + "outcome:\n  kind: declined\n  by: Mira\n```", want: placedFault{file: samplePostFile, field: "", line: 19, kind: FaultMisshapen}},
		{name: "an outcome of two lines of time", replacement: "```card\n" + cardRequired + "outcome:\n  kind: declined\n  at: [1, 2]\n```", want: placedFault{file: samplePostFile, field: "", line: 19, kind: FaultNotOneLine}},
		{name: "actions of none", replacement: "```card\n" + cardRequired + "actions: []\n```", want: placedFault{file: samplePostFile, field: "", line: 17, kind: FaultEmpty}},
		{name: "actions written after an outcome", replacement: "```card\n" + cardRequired + "outcome: {kind: confirmed}\nactions: [confirm]\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultMisshapen}},
		{name: "an outcome beside actions", replacement: "```card\n" + cardRequired + "actions: [confirm]\noutcome: {kind: confirmed}\n```", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultMisshapen}},
		{name: "a card in a quote", replacement: "> ```card\n> " + cardRequired + "> ```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultMisplacedBlock}},
		{name: "a card in a list's item", replacement: "- one\n\n  ```card\n  domain: shop.example\n  ```", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultMisplacedBlock}},
		{name: "a card in a footnote", replacement: "Its text.[^note]\n\n[^note]: A note.\n\n    ```card\n    domain: shop.example\n    ```", want: placedFault{file: samplePostFile, field: "", line: 16, kind: FaultMisplacedBlock}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := sampleWith(test, samplePost, "Its text.", testCase.replacement)
			faults := faultsOf(test, writtenFile(fixtureFolder(test), samplePostFile, written))
			places := []placedFault{}
			for _, fault := range faults {
				places = append(places, placedOf(fault))
			}
			if !slices.Contains(places, testCase.want) {
				test.Errorf("faults with the card %q = %q, want one at %+v", testCase.replacement, faults, testCase.want)
			}
		})
	}
}
