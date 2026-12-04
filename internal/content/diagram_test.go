package content

import (
	"reflect"
	"testing"
)

// A mermaid block reads as a sequence diagram: its alt text and caption, its participants in their order across,
// declared or first named by a message, each with its id, its name and whether it is ours, and its messages in order,
// each from and to its participants' ids, with its label and whether it is new and whether it is refused.
func TestAMermaidBlockReadsAsASequenceDiagram(test *testing.T) {
	cases := []struct {
		name string
		body string
		want Diagram
	}{
		{
			name: "participants declared, ours and new marked, a message to itself",
			body: "sequenceDiagram\n" +
				"    accTitle: An agent asks\n" +
				"    accDescr: The agent asks the wrapper, which asks the gateway.\n" +
				"\n" +
				"    %% ours\n" +
				"    participant Wrapper as Our wrapper\n" +
				"    participant Agent\n" +
				"    %% the wrapper stands first\n" +
				"    Agent->>Wrapper: run a tool\n" +
				"    %% new\n" +
				"    Wrapper->>Gateway: may it? Yes: it may\n" +
				"    Gateway->>Gateway: thinks\n",
			want: Diagram{
				Alt: "The agent asks the wrapper, which asks the gateway.", Caption: "An agent asks",
				Drawing: Drawing{
					Participants: []Participant{
						{ID: "Wrapper", Name: "Our wrapper", Ours: true},
						{ID: "Agent", Name: "Agent", Ours: false},
						{ID: "Gateway", Name: "Gateway", Ours: false},
					},
					Boxes: []Box{},
					Messages: []Message{
						{From: "Agent", To: "Wrapper", Label: "run a tool", New: false, Refused: false},
						{From: "Wrapper", To: "Gateway", Label: "may it? Yes: it may", New: true, Refused: false},
						{From: "Gateway", To: "Gateway", Label: "thinks", New: false, Refused: false},
					},
				},
			},
		},
		{
			name: "a refused message, one new too",
			body: "sequenceDiagram\naccDescr: Two talk.\n%% refused\nA->>B: no\n%% new\n%% refused\nB->>A: no again\nA->>B: ok\n",
			want: Diagram{
				Alt: "Two talk.", Caption: "",
				Drawing: Drawing{
					Participants: []Participant{{ID: "A", Name: "A", Ours: false}, {ID: "B", Name: "B", Ours: false}},
					Boxes:        []Box{},
					Messages: []Message{
						{From: "A", To: "B", Label: "no", New: false, Refused: true},
						{From: "B", To: "A", Label: "no again", New: true, Refused: true},
						{From: "A", To: "B", Label: "ok", New: false, Refused: false},
					},
				},
			},
		},
		{
			name: "boxes by their first and last participants, ours among them, transparent dropped, as a word and as the run " +
				"a mark ends, a later colour's word kept, two of one name, one declared by use in none",
			body: "sequenceDiagram\n" +
				"    accDescr: The agent asks the bank.\n" +
				"    box Агент\n" +
				"        participant LLM\n" +
				"        %% ours\n" +
				"        participant Wrapper as Обёртка\n" +
				"    end\n" +
				"    box transparent Aqua side\n" +
				"        participant Gateway\n" +
				"    end\n" +
				"    box Team Red\n" +
				"        participant Bank\n" +
				"    end\n" +
				"    box Агент\n" +
				"        participant Second\n" +
				"    end\n" +
				"    box transparent-ish x\n" +
				"        participant Ish\n" +
				"    end\n" +
				"    LLM->>Wrapper: run\n" +
				"    Wrapper->>Shop: pay\n",
			want: Diagram{
				Alt: "The agent asks the bank.", Caption: "",
				Drawing: Drawing{
					Participants: []Participant{
						{ID: "LLM", Name: "LLM", Ours: false},
						{ID: "Wrapper", Name: "Обёртка", Ours: true},
						{ID: "Gateway", Name: "Gateway", Ours: false},
						{ID: "Bank", Name: "Bank", Ours: false},
						{ID: "Second", Name: "Second", Ours: false},
						{ID: "Ish", Name: "Ish", Ours: false},
						{ID: "Shop", Name: "Shop", Ours: false},
					},
					Boxes: []Box{
						{Name: "Агент", First: "LLM", Last: "Wrapper"},
						{Name: "Aqua side", First: "Gateway", Last: "Gateway"},
						{Name: "Team Red", First: "Bank", Last: "Bank"},
						{Name: "Агент", First: "Second", Last: "Second"},
						{Name: "-ish x", First: "Ish", Last: "Ish"},
					},
					Messages: []Message{
						{From: "LLM", To: "Wrapper", Label: "run", New: false, Refused: false},
						{From: "Wrapper", To: "Shop", Label: "pay", New: false, Refused: false},
					},
				},
			},
		},
		{
			name: "participants declared by their first use, a name of two words, an empty label",
			body: "sequenceDiagram\naccDescr: Two talk.\nМира Ли->>Bob:\nBob->>Мира Ли: hi\n",
			want: Diagram{
				Alt: "Two talk.", Caption: "",
				Drawing: Drawing{
					Participants: []Participant{{ID: "Мира Ли", Name: "Мира Ли", Ours: false}, {ID: "Bob", Name: "Bob", Ours: false}},
					Boxes:        []Box{},
					Messages: []Message{
						{From: "Мира Ли", To: "Bob", Label: "", New: false, Refused: false},
						{From: "Bob", To: "Мира Ли", Label: "hi", New: false, Refused: false},
					},
				},
			},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := sampleWith(test, samplePost, "Its text.", "```mermaid\n"+testCase.body+"```")
			snapshot, err := Load(writtenFile(fixtureFolder(test), samplePostFile, written))
			if err != nil {
				test.Fatalf("Load with the diagram %q = %v, want no error", testCase.body, err)
			}
			// the diagram stands in place of the sample's last paragraph
			last := postNamed(test, snapshot, "", samplePostSlug).Body.Tree.LastChild()
			node, isDiagram := last.(*DiagramNode)
			if !isDiagram {
				test.Fatalf("the diagram %q reads as a %v, want a diagram", testCase.body, last.Kind())
			}
			if !reflect.DeepEqual(node.Diagram, testCase.want) {
				test.Errorf("the diagram %q reads as\n%+v\nwant\n%+v", testCase.body, node.Diagram, testCase.want)
			}
		})
	}
}

// A line refused for a mark mermaid reads otherwise is its one fault: the new before it did stand before a message.
func TestALineRefusedForAMermaidMarkIsItsOneFault(test *testing.T) {
	written := sampleWith(test, samplePost, "Its text.", "```mermaid\nsequenceDiagram\naccDescr: Two talk.\n%% new\nA->>B: hi; more\n```")
	faults := faultsOf(test, writtenFile(fixtureFolder(test), samplePostFile, written))
	places := []placedFault{}
	for _, fault := range faults {
		places = append(places, placedOf(fault))
	}
	if want := []placedFault{{file: samplePostFile, field: "", line: 16, kind: FaultMermaidCharacter}}; !reflect.DeepEqual(places, want) {
		test.Errorf("faults with a new before a line holding a semicolon = %q, want one at %+v alone", faults, want)
	}
}
