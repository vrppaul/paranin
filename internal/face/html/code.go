package html

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
)

// The class of each kind of word in code the stylesheet colours (DESIGN.md, Article), of a line of it, of the spaces
// that set a line's trailing comment in a column, and of a comment's mark with the word after it
const (
	codeLineClass             = "code-line"
	codeCommentAlignmentClass = "code-comment-alignment"
	codeWholeClass            = "code-whole"
	codeKeywordClass          = "code-keyword"
	codeStringClass           = "code-string"
	codeNumberClass           = "code-number"
	codeFunctionClass         = "code-function"
	codeTypeClass             = "code-type"
	codeBuiltinClass          = "code-builtin"
	codeOperatorClass         = "code-operator"
	codeVariableClass         = "code-variable"
	codeCommentClass          = "code-comment"
	codePunctuationClass      = "code-punctuation"
	codeInsertedClass         = "code-inserted"
	codeDeletedClass          = "code-deleted"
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

// codePiece is a run of a line of code, or a part of one, as a narrow row treats it.
type codePiece struct {
	run document.CodeRun
	// the spaces that set the line's trailing comment in a column, which close up on a phone
	alignsComment bool
	// a comment's mark through the first letter of the word after it, which no row parts, so no row ends in a bare mark
	keepsWhole bool
	// a row may break after it, as a path breaks after its slashes
	breaksAfter bool
}

// What a line of code is cut at: the space before a comment, how many in a row set it in a column rather than part
// two words, and what stands between a line's words
const (
	alignmentSpace = " "
	alignmentLeast = 2
	codeWhitespace = " \t\n"
)

// textSpan is where a part of a line of code stands in its text, from its first byte to the byte after its last.
type textSpan struct {
	start int
	end   int
}

// holds is whether a span holds a part of the text, from its first byte to the byte after its last.
func (span textSpan) holds(start, end int) bool {
	return span.start <= start && end <= span.end
}

// anyHolds is whether any of spans holds a part of the text, from its first byte to the byte after its last.
func anyHolds(spans []textSpan, start, end int) bool {
	return slices.ContainsFunc(spans, func(span textSpan) bool { return span.holds(start, end) })
}

// lineCuts are where a line of code is cut for a narrow row, by bytes of its text: the spaces before its trailing
// comment, where any align it, each comment's mark with its first word's first letter, and where a path may break.
type lineCuts struct {
	commentAlignments []textSpan
	commentHeads      []textSpan
	breaks            []int
}

// codePieces are a line of code's runs cut where a narrow row treats them apart (lineCuts). The pieces' text joined
// is the line's.
func codePieces(line []document.CodeRun) []codePiece {
	var text strings.Builder
	for _, run := range line {
		text.WriteString(run.Text)
	}
	cuts := lineCuts{
		commentAlignments: commentAlignments(line, text.String()),
		commentHeads:      commentHeads(line),
		breaks:            pathBreaks(text.String()),
	}
	pieces := []codePiece{}
	offset := 0
	for _, run := range line {
		pieces = append(pieces, cuts.pieces(run, offset)...)
		offset += len(run.Text)
	}
	return pieces
}

// pieces are a run cut where the line's cuts fall inside it, its text an offset into the line's.
func (cuts lineCuts) pieces(run document.CodeRun, offset int) []codePiece {
	end := offset + len(run.Text)
	bounds := []int{offset, end}
	for _, span := range slices.Concat(cuts.commentAlignments, cuts.commentHeads) {
		bounds = append(bounds, span.start, span.end)
	}
	bounds = append(bounds, cuts.breaks...)
	bounds = slices.DeleteFunc(bounds, func(bound int) bool { return bound < offset || bound > end })
	slices.Sort(bounds)
	bounds = slices.Compact(bounds)
	pieces := []codePiece{}
	for index := range len(bounds) - 1 {
		start, stop := bounds[index], bounds[index+1]
		pieces = append(pieces, codePiece{
			run:           document.CodeRun{Kind: run.Kind, Text: run.Text[start-offset : stop-offset]},
			alignsComment: anyHolds(cuts.commentAlignments, start, stop),
			keepsWhole:    anyHolds(cuts.commentHeads, start, stop),
			breaksAfter:   slices.Contains(cuts.breaks, stop),
		})
	}
	return pieces
}

// commentAlignments are where a line of code holds two spaces or more between its words and the comment that ends it,
// one span or none: spaces that set the comment in a column with the lines around. Spaces before a comment on a line
// of its own are its indent.
func commentAlignments(line []document.CodeRun, text string) []textSpan {
	commentStart, found := trailingCommentStart(line, text)
	before := strings.TrimRight(text[:commentStart], alignmentSpace)
	if !found || commentStart-len(before) < alignmentLeast || strings.TrimSpace(before) == "" {
		return []textSpan{}
	}
	return []textSpan{{start: len(before), end: commentStart}}
}

// trailingCommentStart is where the comment that ends a line of code starts in its text, and whether a comment ends
// it: the last run with any words is a comment's.
func trailingCommentStart(line []document.CodeRun, text string) (int, bool) {
	offset := len(text)
	for _, run := range slices.Backward(line) {
		offset -= len(run.Text)
		if strings.TrimSpace(run.Text) != "" {
			commentStart := offset + len(run.Text) - len(strings.TrimLeft(run.Text, codeWhitespace))
			return commentStart, run.Kind == document.CodeComment
		}
	}
	return 0, false
}

// commentHeads are where each comment of a line of code opens with a mark, a word of no letter or digit, `#` or `//`,
// through the first letter of the word after it: what holds the mark on that word's row, while the word itself may
// still break inside where it is wider than a row.
func commentHeads(line []document.CodeRun) []textSpan {
	heads := []textSpan{}
	offset := 0
	for _, run := range line {
		if run.Kind == document.CodeComment {
			if head, found := commentHead(run.Text); found {
				heads = append(heads, textSpan{start: offset + head.start, end: offset + head.end})
			}
		}
		offset += len(run.Text)
	}
	return heads
}

// commentHead is where a comment's mark stands in its text through the first letter of the word after it, and
// whether it opens with a mark that a word follows.
func commentHead(comment string) (textSpan, bool) {
	markStart := len(comment) - len(strings.TrimLeft(comment, codeWhitespace))
	markEnd := wordEnd(comment, markStart)
	if markEnd == markStart || strings.ContainsFunc(comment[markStart:markEnd], isWordCharacter) {
		return textSpan{start: 0, end: 0}, false
	}
	wordStart := len(comment) - len(strings.TrimLeft(comment[markEnd:], alignmentSpace))
	if wordEnd(comment, wordStart) == wordStart {
		return textSpan{start: 0, end: 0}, false
	}
	_, firstLetterSize := utf8.DecodeRuneInString(comment[wordStart:])
	return textSpan{start: markStart, end: wordStart + firstLetterSize}, true
}

// isWordCharacter is whether a character is a letter or a digit, which a comment's mark has none of.
func isWordCharacter(character rune) bool {
	return unicode.IsLetter(character) || unicode.IsDigit(character)
}

// wordEnd is where the word that starts at an index of a text ends: at the next space, tab or line end, or the
// text's end.
func wordEnd(text string, start int) int {
	end := strings.IndexAny(text[start:], codeWhitespace)
	if end < 0 {
		return len(text)
	}
	return start + end
}

// pathBreaks are where a row may break inside a line of code's words: after each run of slashes inside a word, where
// a path breaks as print breaks it (compose.SplitAfterSlashes), which a browser keeps whole.
func pathBreaks(text string) []int {
	breaks := []int{}
	for start := len(text) - len(strings.TrimLeft(text, codeWhitespace)); start < len(text); {
		end := wordEnd(text, start)
		parts := compose.SplitAfterSlashes(text[start:end])
		at := start
		for _, part := range parts[:len(parts)-1] {
			at += len(part)
			breaks = append(breaks, at)
		}
		start = end + len(text[end:]) - len(strings.TrimLeft(text[end:], codeWhitespace))
	}
	return breaks
}
