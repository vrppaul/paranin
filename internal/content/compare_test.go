package content

import (
	"reflect"
	"slices"
	"testing"

	"github.com/yuin/goldmark/ast"
	extensionast "github.com/yuin/goldmark/extension/ast"
)

// The parts of a comparison a case of the tables below writes, and the table that follows it
const (
	compareAltLine     = "alt: Two ways to ask.\n"
	compareCaptionLine = "caption: Before and after.\n"
	compareBefore      = "  - title: Before\n    diagram: |\n      sequenceDiagram\n        A->>B: ask\n"
	compareAfter       = "  - title: After\n    diagram: |\n      sequenceDiagram\n      A->>B: ask\n"
	compareVariants    = "variants:\n" + compareBefore + compareAfter
	compareTable       = "\n\n| | **Before** | After |\n| --- | --- | --- |\n| Cost | High | Low |"
	compareBody        = compareAltLine + compareVariants
)

// A compare block reads as the comparison of its variants: its alt text and caption, and each variant's title with the
// sequence diagram written under it, read as a mermaid block's body is.
func TestACompareBlockReadsAsItsVariantsAndTheirDiagrams(test *testing.T) {
	written := sampleWith(test, samplePost, "Its text.", "```compare\n"+compareAltLine+compareCaptionLine+compareVariants+"```"+compareTable)
	snapshot, err := Load(writtenFile(fixtureFolder(test), samplePostFile, written))
	if err != nil {
		test.Fatalf("Load with a compare block = %v, want no error", err)
	}
	// the comparison stands in place of the sample's last paragraph, and holds the table that followed its block
	last := postNamed(test, snapshot, "", samplePostSlug).Body.Tree.LastChild()
	node, isCompare := last.(*CompareNode)
	if !isCompare {
		test.Fatalf("the last block reads as a %v, want a comparison", last.Kind())
	}
	if kinds := kindsOf(node)[1:3]; !slices.Equal(kinds, []ast.NodeKind{extensionast.KindTable, extensionast.KindTableHeader}) {
		test.Errorf("the comparison holds the kinds %v first, want its table", kinds)
	}
	drawing := Drawing{
		Participants: []Participant{{ID: "A", Name: "A", Ours: false}, {ID: "B", Name: "B", Ours: false}},
		Boxes:        []Box{},
		Messages:     []Message{{From: "A", To: "B", Label: "ask", New: false, Refused: false}},
	}
	want := Compare{
		Alt: "Two ways to ask.", Caption: "Before and after.",
		Variants: []Variant{{Title: "Before", Drawing: drawing}, {Title: "After", Drawing: drawing}},
	}
	if !reflect.DeepEqual(node.Compare, want) {
		test.Errorf("the compare block reads as\n%+v\nwant\n%+v", node.Compare, want)
	}
}

// A compare block the format refuses is a fault at the post's line: its fence where the block as a whole is, the line
// of a key or a value, and a line of a variant's diagram at the line the post writes it on.
func TestACompareBlockWithAFaultIsRefusedAtItsLine(test *testing.T) {
	cases := []struct {
		name        string
		replacement string
		want        placedFault
	}{
		{name: "a line of a diagram of no form", replacement: "```compare\n" + compareAltLine + "variants:\n" + compareBefore + "  - title: After\n    diagram: |\n      sequenceDiagram\n      Note over A: hi\n```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 22, kind: FaultUnknownDiagramLine}},
		{name: "a diagram holding an alt text of its own", replacement: "```compare\n" + compareAltLine + "variants:\n" + compareBefore + "  - title: After\n    diagram: |\n      sequenceDiagram\n      accDescr: Asking.\n      A->>B: ask\n```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 22, kind: FaultUnknownDiagramLine}},
		{name: "a diagram holding a caption of its own", replacement: "```compare\n" + compareAltLine + "variants:\n" + compareBefore + "  - title: After\n    diagram: |\n      sequenceDiagram\n      accTitle: After\n      A->>B: ask\n```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 22, kind: FaultUnknownDiagramLine}},
		{name: "a body that is no YAML", replacement: "```compare\nalt: [a\n```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotYAML}},
		{name: "an empty body", replacement: "```compare\n```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNotAMapping}},
		{name: "a key no comparison has", replacement: "```compare\n" + compareBody + "price: 4\n```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 23, kind: FaultMisshapen}},
		{name: "no alt text", replacement: "```compare\n" + compareVariants + "```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNoAlt}},
		{name: "a caption of two lines", replacement: "```compare\n" + compareBody + "caption: \"One\\ntwo.\"\n```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 23, kind: FaultNotOneLine}},
		{name: "no variants", replacement: "```compare\n" + compareAltLine + "```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultEmpty}},
		{name: "variants that are no list", replacement: "```compare\n" + compareAltLine + "variants: two\n```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultMisshapen}},
		{name: "one variant", replacement: "```compare\n" + compareAltLine + "variants:\n" + compareBefore + "```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultMisshapen}},
		{name: "three variants", replacement: "```compare\n" + compareAltLine + "variants:\n" + compareBefore + "  - title: After\n    diagram: |\n      sequenceDiagram\n      A->>B: ask\n  - title: Later\n    diagram: |\n      sequenceDiagram\n      A->>B: ask\n```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 15, kind: FaultMisshapen}},
		{name: "a variant that is no mapping", replacement: "```compare\n" + compareAltLine + "variants:\n" + compareBefore + "  - After\n```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 19, kind: FaultMisshapen}},
		{name: "a key no variant has", replacement: "```compare\n" + compareAltLine + "variants:\n" + compareBefore + "  - title: After\n    mood: calm\n    diagram: |\n      sequenceDiagram\n      A->>B: ask\n```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 20, kind: FaultMisshapen}},
		{name: "a variant with no title", replacement: "```compare\n" + compareAltLine + "variants:\n" + compareBefore + "  - diagram: |\n      sequenceDiagram\n```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 19, kind: FaultEmpty}},
		{name: "a variant with no diagram", replacement: "```compare\n" + compareAltLine + "variants:\n" + compareBefore + "  - title: After\n```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 19, kind: FaultEmpty}},
		{name: "a diagram written on one line", replacement: "```compare\n" + compareAltLine + "variants:\n" + compareBefore + "  - title: After\n    diagram: \"sequenceDiagram\"\n```" + compareTable, want: placedFault{file: samplePostFile, field: "", line: 20, kind: FaultMisshapen}},
		{name: "no table after the block", replacement: "```compare\n" + compareBody + "```\n\nAfter it.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNoComparison}},
		{name: "a table whose header names other variants", replacement: "```compare\n" + compareBody + "```\n\n| | Before | Later |\n| --- | --- | --- |\n| Cost | High | Low |", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNoComparison}},
		{name: "a table whose header lacks a variant", replacement: "```compare\n" + compareBody + "```\n\n| | Before |\n| --- | --- |\n| Cost | High |", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNoComparison}},
		{name: "a table whose variants stand in another order", replacement: "```compare\n" + compareBody + "```\n\n| | After | Before |\n| --- | --- | --- |\n| Cost | High | Low |", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultNoComparison}},
		{name: "a compare block in a quote", replacement: "> ```compare\n> " + compareAltLine + "> ```", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultMisplacedBlock}},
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
				test.Errorf("faults with the block %q = %q, want one at %+v", testCase.replacement, faults, testCase.want)
			}
		})
	}
}
