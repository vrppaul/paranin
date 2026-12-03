package compose

import (
	"slices"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
)

// An http block is split as HTTP is written, its request line coloured, and its body as the type its
// Content-Type names: a JSON body's keys and numbers are JSON's.
func TestAnHTTPBlocksBodyIsSplitAsItsContentTypeNames(test *testing.T) {
	text := "POST /pay HTTP/1.1\nContent-Type: application/json\n\n{\"amount\": 1}"
	runs := codeBlock(lexedLanguages(), text, "http").Runs
	for _, want := range []document.CodeRun{
		{Kind: document.CodeFunction, Text: "POST"},
		{Kind: document.CodeKeyword, Text: "HTTP"},
		{Kind: document.CodeFunction, Text: `"amount"`},
		{Kind: document.CodeNumber, Text: "1"},
	} {
		if !slices.Contains(runs, want) {
			test.Errorf("the http block %q splits into %+v, want the run %+v among them", text, runs, want)
		}
	}
}
