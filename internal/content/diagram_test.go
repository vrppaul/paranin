package content

import (
	"reflect"
	"testing"
)

// A mermaid block reads as a sequence diagram: its alt text and caption, its participants in their order across,
// declared or first named by a message, each with its id, its name and whether it is ours, and its messages in order,
// each from and to its participants' ids, with its label and whether it is new.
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
					Messages: []Message{
						{From: "Agent", To: "Wrapper", Label: "run a tool", New: false},
						{From: "Wrapper", To: "Gateway", Label: "may it? Yes: it may", New: true},
						{From: "Gateway", To: "Gateway", Label: "thinks", New: false},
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
					Messages: []Message{
						{From: "Мира Ли", To: "Bob", Label: "", New: false},
						{From: "Bob", To: "Мира Ли", Label: "hi", New: false},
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
