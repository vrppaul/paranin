package main

import (
	"fmt"
	"go/ast"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

// widestComment is the widest a comment line may be, a tab counted as lll counts it; the other constants are the
// characters the width check scans for.
const (
	widestComment  = 120
	commentOpening = "/"
	lineEnd        = "\n"
	indentation    = " \t"
	// templateGoSuffix ends the name of the Go file templ writes from a template; it copies the template's comments as
	// written.
	templateGoSuffix = "_templ.go"
)

const commentMessage = "a comment's line is %d columns wide, over the %d a line of prose may take: wrap it"

const commentWidthDescription = `refuse a comment's line wider than prose may run

A line that a comment opens is at most 120 columns wide, a tab counted as one, as golangci-lint's lll counts
it: prose wrapped where the rest of the code's prose is, so a diff reads it and an editor shows it whole. A
line of code may run wider, as a struct literal with every field written does; a comment after it is the
code's. A block comment is held by its first line. Test files are held too, and so is the Go templ writes from a
template, whose comments are the template's own, copied as written; any other generated file is passed over.`

func commentWidthAnalyzer() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "commentwidth",
		Doc:  commentWidthDescription,
		Run:  runCommentWidth,
	}
}

// runCommentWidth reports each line a comment opens, in a written file or a templ-generated one, that is wider than
// prose may be.
func runCommentWidth(pass *analysis.Pass) (any, error) {
	for _, file := range slices.Concat(writtenFiles(pass), templateFiles(pass)) {
		name := pass.Fset.File(file.Pos()).Name()
		source, err := pass.ReadFile(name)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		lines := strings.Split(string(source), lineEnd)
		for _, group := range file.Comments {
			for _, comment := range group.List {
				reportWideComment(pass, lines, comment)
			}
		}
	}
	return nil, nil
}

// templateFiles returns the package's files templ wrote from templates.
func templateFiles(pass *analysis.Pass) []*ast.File {
	return slices.DeleteFunc(slices.Clone(pass.Files), func(file *ast.File) bool {
		return !ast.IsGenerated(file) || !strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), templateGoSuffix)
	})
}

// reportWideComment reports a comment that opens a line wider than prose may be.
func reportWideComment(pass *analysis.Pass, lines []string, comment *ast.Comment) {
	line := lines[pass.Fset.Position(comment.Pos()).Line-1]
	if !strings.HasPrefix(strings.TrimLeft(line, indentation), commentOpening) {
		return
	}
	if width := utf8.RuneCountInString(line); width > widestComment {
		pass.Reportf(comment.Pos(), commentMessage, width, widestComment)
	}
}
