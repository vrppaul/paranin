package html

import (
	"strings"

	"github.com/vrppaul/paranin/internal/document"
)

// The class of each kind of word in code the stylesheet colours (DESIGN.md, Article), and of a line of it
const (
	codeLineClass        = "code-line"
	codeKeywordClass     = "code-keyword"
	codeStringClass      = "code-string"
	codeNumberClass      = "code-number"
	codeFunctionClass    = "code-function"
	codeTypeClass        = "code-type"
	codeBuiltinClass     = "code-builtin"
	codeOperatorClass    = "code-operator"
	codeVariableClass    = "code-variable"
	codeCommentClass     = "code-comment"
	codePunctuationClass = "code-punctuation"
	codeInsertedClass    = "code-inserted"
	codeDeletedClass     = "code-deleted"
)

// codeClass is the class of a kind of word in code, and whether the kind is coloured at all: a plain word stands in
// the text's colour, as bare text. exhaustive holds the switch to every kind.
func codeClass(kind document.CodeKind) (string, bool) {
	switch kind {
	case document.CodeKeyword:
		return codeKeywordClass, true
	case document.CodeString:
		return codeStringClass, true
	case document.CodeNumber:
		return codeNumberClass, true
	case document.CodeFunction:
		return codeFunctionClass, true
	case document.CodeType:
		return codeTypeClass, true
	case document.CodeBuiltin:
		return codeBuiltinClass, true
	case document.CodeOperator:
		return codeOperatorClass, true
	case document.CodeVariable:
		return codeVariableClass, true
	case document.CodeComment:
		return codeCommentClass, true
	case document.CodePunctuation:
		return codePunctuationClass, true
	case document.CodeInserted:
		return codeInsertedClass, true
	case document.CodeDeleted:
		return codeDeletedClass, true
	case document.CodePlain:
	}
	return "", false
}

// codeLineEnd ends a line of code.
const codeLineEnd = "\n"

// codeLines are code's runs cut into the lines they make, each run cut at a line end into pieces of its own kind. A
// line keeps its end as the last of its text, so the lines' text joined is the runs' text; the last line has none
// where the code does not end in one.
func codeLines(runs []document.CodeRun) [][]document.CodeRun {
	lines := [][]document.CodeRun{}
	line := []document.CodeRun{}
	for _, run := range runs {
		for _, piece := range strings.SplitAfter(run.Text, codeLineEnd) {
			if piece == "" {
				continue
			}
			line = append(line, document.CodeRun{Kind: run.Kind, Text: piece})
			if strings.HasSuffix(piece, codeLineEnd) {
				lines = append(lines, line)
				line = []document.CodeRun{}
			}
		}
	}
	if len(line) > 0 {
		lines = append(lines, line)
	}
	return lines
}
