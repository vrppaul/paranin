package html

import (
	"slices"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
)

// A line of code is cut into the pieces a narrow row treats apart: the spaces that set its words in a column with the
// lines around, which close up where the row has no room for them, and the end of each run of slashes, where a row may
// break inside a path. Its indent, the spaces inside a string, a comment or a diff's line, and a lone space between
// two words stay as they are.
func TestALineOfCodeIsCutWhereANarrowRowMayCloseUpOrBreak(test *testing.T) {
	cases := []struct {
		name   string
		line   []document.CodeRun
		pieces []codePiece
	}{
		{
			name: "spaces that align a value and a comment",
			line: []document.CodeRun{
				{Kind: document.CodeFunction, Text: "known"},
				{Kind: document.CodePunctuation, Text: ":"},
				{Kind: document.CodePlain, Text: "    pay.data.com   "},
				{Kind: document.CodeComment, Text: "# pay  without asking"},
				{Kind: document.CodePlain, Text: "\n"},
			},
			pieces: []codePiece{
				{run: document.CodeRun{Kind: document.CodeFunction, Text: "known"}, aligns: false, breaksAfter: false},
				{run: document.CodeRun{Kind: document.CodePunctuation, Text: ":"}, aligns: false, breaksAfter: false},
				{run: document.CodeRun{Kind: document.CodePlain, Text: "    "}, aligns: true, breaksAfter: false},
				{run: document.CodeRun{Kind: document.CodePlain, Text: "pay.data.com"}, aligns: false, breaksAfter: false},
				{run: document.CodeRun{Kind: document.CodePlain, Text: "   "}, aligns: true, breaksAfter: false},
				{run: document.CodeRun{Kind: document.CodeComment, Text: "# pay  without asking"}, aligns: false, breaksAfter: false},
				{run: document.CodeRun{Kind: document.CodePlain, Text: "\n"}, aligns: false, breaksAfter: false},
			},
		},
		{
			name: "an indent, a lone space and spaces before the line's end",
			line: []document.CodeRun{
				{Kind: document.CodePlain, Text: "    return value  \n"},
			},
			pieces: []codePiece{
				{run: document.CodeRun{Kind: document.CodePlain, Text: "    return value  \n"}, aligns: false, breaksAfter: false},
			},
		},
		{
			name: "spaces inside a string and a diff's line",
			line: []document.CodeRun{
				{Kind: document.CodeDeleted, Text: "-  \"note\":"},
				{Kind: document.CodeString, Text: "\"two  spaces\""},
			},
			pieces: []codePiece{
				{run: document.CodeRun{Kind: document.CodeDeleted, Text: "-  \"note\":"}, aligns: false, breaksAfter: false},
				{run: document.CodeRun{Kind: document.CodeString, Text: "\"two  spaces\""}, aligns: false, breaksAfter: false},
			},
		},
		{
			name: "an address's slashes",
			line: []document.CodeRun{
				{Kind: document.CodeFunction, Text: "Fetch"},
				{Kind: document.CodeString, Text: "(https://example.com/reports/2026-q3)"},
			},
			pieces: []codePiece{
				{run: document.CodeRun{Kind: document.CodeFunction, Text: "Fetch"}, aligns: false, breaksAfter: false},
				{run: document.CodeRun{Kind: document.CodeString, Text: "(https://"}, aligns: false, breaksAfter: true},
				{run: document.CodeRun{Kind: document.CodeString, Text: "example.com/"}, aligns: false, breaksAfter: true},
				{run: document.CodeRun{Kind: document.CodeString, Text: "reports/"}, aligns: false, breaksAfter: true},
				{run: document.CodeRun{Kind: document.CodeString, Text: "2026-q3)"}, aligns: false, breaksAfter: false},
			},
		},
		{
			name: "a run that ends in a slash",
			line: []document.CodeRun{
				{Kind: document.CodePunctuation, Text: "/"},
				{Kind: document.CodePlain, Text: "reports"},
			},
			pieces: []codePiece{
				{run: document.CodeRun{Kind: document.CodePunctuation, Text: "/"}, aligns: false, breaksAfter: true},
				{run: document.CodeRun{Kind: document.CodePlain, Text: "reports"}, aligns: false, breaksAfter: false},
			},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := codePieces(testCase.line); !slices.Equal(got, testCase.pieces) {
				test.Errorf("the line %+v is cut into %+v, want %+v", testCase.line, got, testCase.pieces)
			}
		})
	}
}
