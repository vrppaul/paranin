package content

import (
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// FoldNode is where a quote folds (docs/FOUNDATION.md §5.4, Layout of a post): what stands before it in the quote is
// shown, and what stands after it stays folded until the reader opens it. It holds no words of its own.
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

// inspectFold holds a fold to a quote that shows a block before it and folds one after it, a block that stands in the
// text, and to one fold: a second would leave what stands between the two to neither.
func (checked *bodyInspection) inspectFold(fold *FoldNode) {
	line := checked.lineOf(fold)
	switch {
	case !hasBlockToward(fold, ast.Node.PreviousSibling):
		checked.inspection.addAtLine(line, FaultMisplacedBlock, foldFirstProblem)
	case !hasBlockToward(fold, ast.Node.NextSibling):
		checked.inspection.addAtLine(line, FaultMisplacedBlock, foldLastProblem)
	case followsFold(fold):
		checked.inspection.addAtLine(line, FaultMisplacedBlock, foldTwiceProblem)
	}
}

// followsFold is whether a fold of a quote has another before it in the same quote.
func followsFold(fold *FoldNode) bool {
	for sibling := fold.PreviousSibling(); sibling != nil; sibling = sibling.PreviousSibling() {
		if sibling.Kind() == KindFold {
			return true
		}
	}
	return false
}
