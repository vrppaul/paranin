package html

import (
	"strings"

	"github.com/vrppaul/paranin/internal/document"
)

// The class of each kind of word in code the stylesheet colours (DESIGN.md, Article), of a line of it, and of the
// spaces that align a line's words
const (
	codeLineClass        = "code-line"
	codeAlignmentClass   = "code-alignment"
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

// codePiece is a run of a line of code, or a part of one, as a narrow row treats it: spaces that set the words after
// them in a column with the lines around, which the stylesheet closes up on a phone, or text a row may break after,
// as a path breaks after its slashes.
type codePiece struct {
	run         document.CodeRun
	aligns      bool
	breaksAfter bool
}

// What a line of code is cut at: the space that aligns its words, how many in a row align them rather than part two
// words, what may stand before a line's first word and after its last, and the slash a path breaks after
const (
	alignmentSpace = " "
	alignmentLeast = 2
	codeWhitespace = " \t\n"
	pathSlash      = "/"
)

// textSpan is where a part of a line of code stands in its text, from its first byte to the byte after its last.
type textSpan struct {
	start int
	end   int
}

// codePieces are a line of code's runs cut where a narrow row treats them apart: at the spaces that align its words
// and after each run of slashes. The pieces' text joined is the line's.
func codePieces(line []document.CodeRun) []codePiece {
	var text strings.Builder
	for _, run := range line {
		text.WriteString(run.Text)
	}
	gaps := alignmentGaps(text.String())
	pieces := []codePiece{}
	offset := 0
	for _, run := range line {
		for _, piece := range alignedCuts(run, offset, gaps) {
			pieces = append(pieces, slashCuts(piece)...)
		}
		offset += len(run.Text)
	}
	return pieces
}

// alignmentGaps are where a line of code holds two spaces or more between its first word and its last: spaces that
// set what follows in a column with the lines around it. The indent before the first word is the code's structure,
// and spaces after the last align nothing.
func alignmentGaps(text string) []textSpan {
	first := len(text) - len(strings.TrimLeft(text, codeWhitespace))
	last := len(strings.TrimRight(text, codeWhitespace))
	gaps := []textSpan{}
	for index := first; index < last; {
		rest := text[index:]
		if !strings.HasPrefix(rest, alignmentSpace) {
			index++
			continue
		}
		end := index + len(rest) - len(strings.TrimLeft(rest, alignmentSpace))
		if end-index >= alignmentLeast {
			gaps = append(gaps, textSpan{start: index, end: end})
		}
		index = end
	}
	return gaps
}

// alignedCuts are a run cut at the alignment gaps of its line, which its text starts an offset into, each gap a piece
// that aligns. A run whose spaces are its own words is not cut (spacesAlignIn).
func alignedCuts(run document.CodeRun, offset int, gaps []textSpan) []codePiece {
	if !spacesAlignIn(run.Kind) {
		return []codePiece{{run: run, aligns: false, breaksAfter: false}}
	}
	pieces := []codePiece{}
	from := 0
	for _, gap := range gaps {
		gapStart, gapEnd := max(gap.start-offset, 0), min(gap.end-offset, len(run.Text))
		if gapStart >= gapEnd {
			continue
		}
		pieces = withText(pieces, run.Kind, run.Text[from:gapStart], false)
		pieces = withText(pieces, run.Kind, run.Text[gapStart:gapEnd], true)
		from = gapEnd
	}
	return withText(pieces, run.Kind, run.Text[from:], false)
}

// withText is pieces with one more of a kind of word, aligning or not, where it has any text.
func withText(pieces []codePiece, kind document.CodeKind, text string, aligns bool) []codePiece {
	if text == "" {
		return pieces
	}
	return append(pieces, codePiece{run: document.CodeRun{Kind: kind, Text: text}, aligns: aligns, breaksAfter: false})
}

// slashCuts are a piece cut after each run of slashes in it, where a row may break, as inside a path or an address,
// which a browser keeps whole.
func slashCuts(piece codePiece) []codePiece {
	pieces := []codePiece{}
	rest := piece.run.Text
	for slash := strings.Index(rest, pathSlash); slash >= 0; slash = strings.Index(rest, pathSlash) {
		end := len(rest) - len(strings.TrimLeft(rest[slash:], pathSlash))
		cut := document.CodeRun{Kind: piece.run.Kind, Text: rest[:end]}
		pieces = append(pieces, codePiece{run: cut, aligns: piece.aligns, breaksAfter: true})
		rest = rest[end:]
	}
	if rest == "" {
		return pieces
	}
	return append(pieces, codePiece{run: document.CodeRun{Kind: piece.run.Kind, Text: rest}, aligns: piece.aligns, breaksAfter: false})
}

// spacesAlignIn is whether spaces in a kind of word may align a line's words: a string's and a comment's spaces are
// their own words, and a diff's line holds the code's indent after its sign. exhaustive holds the switch to every
// kind.
func spacesAlignIn(kind document.CodeKind) bool {
	switch kind {
	case document.CodeString, document.CodeComment, document.CodeInserted, document.CodeDeleted:
		return false
	case document.CodePlain, document.CodeKeyword, document.CodeNumber, document.CodeFunction, document.CodeType,
		document.CodeBuiltin, document.CodeOperator, document.CodeVariable, document.CodePunctuation:
	}
	return true
}
