package content

import (
	"slices"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// FoldNode is where a quote folds or closes its fold (docs/FOUNDATION.md §5.4, Layout of a post): what stands before
// the first in the quote is shown, what stands between it and the second stays folded until the reader opens it, and
// what stands after the second is shown again. It holds no words of its own.
type FoldNode struct {
	ast.BaseBlock
}

// KindFold is the kind of a fold's node in a post's tree.
var KindFold = ast.NewNodeKind("Fold") //nolint:gochecknoglobals // goldmark names a kind once, by a count it keeps, as its own extensions do

// Kind implements ast.Node.Kind.
func (*FoldNode) Kind() ast.NodeKind {
	return KindFold
}

// Dump implements ast.Node.Dump.
func (node *FoldNode) Dump(source []byte, level int) {
	ast.DumpHelper(node, source, level, nil, nil)
}

// What a paragraph of nothing else but an ellipsis writes, which makes it the fold of the quote that holds it: the
// character, or three dots
const (
	ellipsisCharacter = "…"
	ellipsisDots      = "..."
)

// foldReading reads each paragraph of nothing but an ellipsis, a block of a quote's own, into a fold's node as the post
// is parsed, so nothing changes the tree after the load.
type foldReading struct{}

// Transform implements parser.ASTTransformer: each such paragraph, wherever its quote stands, becomes a fold.
func (foldReading) Transform(tree *ast.Document, reader text.Reader, _ parser.Context) {
	for _, paragraph := range ellipsesIn(tree, reader.Source()) {
		fold := &FoldNode{BaseBlock: ast.BaseBlock{}}
		fold.SetPos(paragraph.Pos())
		paragraph.Parent().ReplaceChild(paragraph.Parent(), paragraph, fold)
	}
}

// ellipsesIn are the paragraphs a node holds, at any depth, that are an ellipsis alone and a block of a quote's own, in
// reading order.
func ellipsesIn(parent ast.Node, source []byte) []*ast.Paragraph {
	paragraphs := []*ast.Paragraph{}
	for child := parent.FirstChild(); child != nil; child = child.NextSibling() {
		if paragraph, isParagraph := child.(*ast.Paragraph); isParagraph && parent.Kind() == ast.KindBlockquote && isEllipsis(paragraph, source) {
			paragraphs = append(paragraphs, paragraph)
		}
		paragraphs = append(paragraphs, ellipsesIn(child, source)...)
	}
	return paragraphs
}

// isEllipsis is whether a paragraph is an ellipsis and no more words.
func isEllipsis(paragraph *ast.Paragraph, source []byte) bool {
	written := strings.TrimSpace(string(paragraph.Lines().Value(source)))
	return written == ellipsisCharacter || written == ellipsisDots
}

// inspectFold holds a fold to a quote that shows a block before it and has a block after it. A quote folds once and may
// close its fold once: the second fold ends it, with a block folded between the two and what follows shown again; a
// third would end nothing. A fold that opens the quote, ends it, or closes a fold with nothing in it is refused too.
func (checked *bodyInspection) inspectFold(fold *FoldNode) {
	line := checked.lineOf(fold)
	folds := foldsBefore(fold)
	switch {
	case folds == 0 && !hasBlockToward(fold, ast.Node.PreviousSibling):
		checked.inspection.addAtLine(line, FaultMisplacedBlock, foldFirstProblem)
	case folds > 0 && !hasBlockToward(fold, ast.Node.NextSibling):
		checked.inspection.addAtLine(line, FaultMisplacedBlock, foldClosingLastProblem)
	case !hasBlockToward(fold, ast.Node.NextSibling):
		checked.inspection.addAtLine(line, FaultMisplacedBlock, foldLastProblem)
	case folds >= mostFolds:
		checked.inspection.addAtLine(line, FaultMisplacedBlock, foldThirdProblem)
	case folds == 1 && closesEmptyFold(fold):
		checked.inspection.addAtLine(line, FaultMisplacedBlock, foldEmptyProblem)
	}
}

// mostFolds is how many folds a quote holds: the one that opens its fold and the one that closes it.
const mostFolds = 2

// foldsBefore is how many folds a fold's quote has before it.
func foldsBefore(fold *FoldNode) int {
	folds := 0
	for sibling := fold.PreviousSibling(); sibling != nil; sibling = sibling.PreviousSibling() {
		if sibling.Kind() == KindFold {
			folds++
		}
	}
	return folds
}

// closesEmptyFold is whether the block before a fold is a fold, so nothing stands between the two.
func closesEmptyFold(fold *FoldNode) bool {
	previous := fold.PreviousSibling()
	for previous != nil && slices.Contains(placelessKinds(), previous.Kind()) {
		previous = previous.PreviousSibling()
	}
	return previous != nil && previous.Kind() == KindFold
}
