package content

import (
	"slices"
	"testing"

	"github.com/yuin/goldmark/ast"
)

// A paragraph of an ellipsis alone, between two blocks of a quote, reads as the quote's fold: the node stands between
// the blocks; the same paragraph anywhere but the quote's own blocks is words and no fold.
func TestAnEllipsisBetweenTheBlocksOfAQuoteReadsAsItsFold(test *testing.T) {
	cases := []struct {
		name string
		body string
		want []ast.NodeKind
	}{
		{
			name: "an ellipsis character",
			body: "> Shown.\n>\n> …\n>\n> Folded.",
			want: []ast.NodeKind{ast.KindBlockquote, ast.KindParagraph, ast.KindText, KindFold, ast.KindParagraph, ast.KindText},
		},
		{
			name: "a second ellipsis, which closes the fold",
			body: "> Shown.\n>\n> …\n>\n> Folded.\n>\n> …\n>\n> Shown again.",
			want: []ast.NodeKind{
				ast.KindBlockquote, ast.KindParagraph, ast.KindText, KindFold, ast.KindParagraph, ast.KindText, KindFold, ast.KindParagraph, ast.KindText,
			},
		},
		{
			name: "three dots",
			body: "> Shown.\n>\n> ...\n>\n> Folded.",
			want: []ast.NodeKind{ast.KindBlockquote, ast.KindParagraph, ast.KindText, KindFold, ast.KindParagraph, ast.KindText},
		},
		{
			name: "an ellipsis in a paragraph of other words",
			body: "> Shown.\n>\n> … and more\n>\n> Folded.",
			want: []ast.NodeKind{
				ast.KindBlockquote, ast.KindParagraph, ast.KindText, ast.KindParagraph, ast.KindText, ast.KindParagraph, ast.KindText,
			},
		},
		{name: "an ellipsis outside a quote", body: "…", want: []ast.NodeKind{ast.KindParagraph, ast.KindText}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := sampleWith(test, samplePost, "Its text.", testCase.body)
			snapshot, err := Load(writtenFile(fixtureFolder(test), samplePostFile, written))
			if err != nil {
				test.Fatalf("Load with the body %q = %v, want no error", testCase.body, err)
			}
			// the body stands in place of the sample's last paragraph
			last := postNamed(test, snapshot, "", samplePostSlug).Body.Tree.LastChild()
			if got := kindsOf(last); !slices.Equal(got, testCase.want) {
				test.Errorf("the body %q reads as the kinds %v, want %v", testCase.body, got, testCase.want)
			}
		})
	}
}

// A fold a quote cannot use is a fault at its line: a third one, a second with nothing between it and the first or
// nothing after it, one with nothing shown before it and one with nothing folded after it.
func TestAFoldThatShowsOrFoldsNothingIsRefusedAtItsLine(test *testing.T) {
	cases := []struct {
		name        string
		replacement string
		want        placedFault
	}{
		{name: "a third fold", replacement: "> Shown.\n>\n> …\n>\n> More.\n>\n> …\n>\n> End.\n>\n> …\n>\n> Last.", want: placedFault{file: samplePostFile, field: "", line: 22, kind: FaultMisplacedBlock}},
		{name: "a second fold with nothing between", replacement: "> Shown.\n>\n> …\n>\n> …\n>\n> End.", want: placedFault{file: samplePostFile, field: "", line: 16, kind: FaultMisplacedBlock}},
		{name: "a second fold last in its quote", replacement: "> Shown.\n>\n> …\n>\n> More.\n>\n> …", want: placedFault{file: samplePostFile, field: "", line: 18, kind: FaultMisplacedBlock}},
		{name: "a fold first in its quote", replacement: "> …\n>\n> Folded.", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultMisplacedBlock}},
		{name: "a fold last in its quote", replacement: "> Shown.\n>\n> …", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultMisplacedBlock}},
		{name: "a fold under a link's definition alone", replacement: "> [defined]: https://other.test\n>\n> …\n>\n> Folded.", want: placedFault{file: samplePostFile, field: "", line: 14, kind: FaultMisplacedBlock}},
		{name: "a fold alone in its quote", replacement: "> ...", want: placedFault{file: samplePostFile, field: "", line: 12, kind: FaultMisplacedBlock}},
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
				test.Errorf("faults with the quote %q = %q, want one at %+v", testCase.replacement, faults, testCase.want)
			}
		})
	}
}
