package content

import (
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// TermNode is a term where a post defines it, written between two marks, ==gateway== (docs/FOUNDATION.md §5.4): its
// words are its children.
type TermNode struct {
	ast.BaseInline
}

// KindTerm is the kind of a term's node in a post's tree.
var KindTerm = ast.NewNodeKind("Term") //nolint:gochecknoglobals // goldmark names a kind once, by a count it keeps, as its own extensions do

// Kind implements ast.Node.Kind.
func (*TermNode) Kind() ast.NodeKind {
	return KindTerm
}

// Dump implements ast.Node.Dump.
func (node *TermNode) Dump(source []byte, level int) {
	ast.DumpHelper(node, source, level, nil, nil)
}

// What opens a term and closes it: the character, twice
const (
	termMarkCharacter = '='
	termMarkLength    = 2
)

// termDelimiters pairs the marks round a term by CommonMark's rules for the marks round emphasis, as goldmark's own
// strikethrough pairs its tildes, so a term opens and closes where emphasis would and holds emphasis, a link or code.
type termDelimiters struct{}

// IsDelimiter implements parser.DelimiterProcessor.
func (termDelimiters) IsDelimiter(character byte) bool {
	return character == termMarkCharacter
}

// CanOpenCloser implements parser.DelimiterProcessor: a term's mark closes a term's mark alone.
func (termDelimiters) CanOpenCloser(opener, closer *parser.Delimiter) bool {
	return opener.Char == closer.Char
}

// OnMatch implements parser.DelimiterProcessor.
func (termDelimiters) OnMatch(int) ast.Node {
	return &TermNode{BaseInline: ast.BaseInline{}}
}

// termReading reads a term's marks as a post's paragraph is parsed, so nothing changes the tree after the load. A run
// of the character of another length, or the rest of a longer run, is left as text, which the check refuses where it
// stands outside code (bodyInspection.inspectStrayMarks).
type termReading struct{}

// Trigger implements parser.InlineParser.
func (termReading) Trigger() []byte {
	return []byte{termMarkCharacter}
}

// Parse implements parser.InlineParser: it keeps a term's mark among the marks a paragraph pairs once it is read.
func (termReading) Parse(_ ast.Node, block text.Reader, context parser.Context) ast.Node {
	before := block.PrecendingCharacter()
	line, segment := block.PeekLine()
	delimiter := parser.ScanDelimiter(line, before, termMarkLength, termDelimiters{})
	if delimiter == nil || delimiter.OriginalLength != termMarkLength || before == termMarkCharacter {
		return nil
	}
	delimiter.Segment = segment.WithStop(segment.Start + delimiter.OriginalLength)
	block.Advance(delimiter.OriginalLength)
	context.PushDelimiter(delimiter)
	return delimiter
}
