package main

import (
	"go/ast"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// testFileSuffix ends the name of a test file.
const testFileSuffix = "_test.go"

// writtenFiles returns the package's files that a person wrote, not a generator.
func writtenFiles(pass *analysis.Pass) []*ast.File {
	return slices.DeleteFunc(slices.Clone(pass.Files), ast.IsGenerated)
}

// shippedFiles returns the written files the program is built from, without the tests.
func shippedFiles(pass *analysis.Pass) []*ast.File {
	return slices.DeleteFunc(writtenFiles(pass), func(file *ast.File) bool { return isTestFile(pass, file) })
}

// isTestFile reports whether the file is a test file, by its name, as the go command does.
func isTestFile(pass *analysis.Pass, file *ast.File) bool {
	return strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), testFileSuffix)
}
