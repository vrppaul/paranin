// Command tokens makes the files every face reads the design from, so the TUI, the page and the cards draw from one
// source (docs/FOUNDATION.md §5.5). It writes them from design/tokens.yaml and design/letters.yaml, and checks them.
//
//	go run ./scripts/tokens           checks every file against the sources: the pre-commit hook
//	go run ./scripts/tokens -write    writes them, as `go generate ./internal/look` does
//
// Run it in the repository's root. It refuses a fault of the sources, a colour under the contrast it needs over its
// ground, whole or at 256 colours, or a face file the repository lacks, and names a generated file out of step. It
// exits 0 when the files match or have just been written, 1 when one does not or a source has a fault, and 2 when the
// command is written wrong.
package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/vrppaul/paranin/internal/atomicfile"
)

// The exit codes.
const (
	succeeded     = 0
	failed        = 1
	usageMistaken = 2
)

// The flag and usage text, and the paths of the files read and written, from the repository's root.
const (
	writeFlag         = "-write"
	usage             = "usage: go run ./scripts/tokens [-write]"
	tokensPath        = "design/tokens.yaml"
	lettersPath       = "design/letters.yaml"
	fontsPath         = "internal/look/fonts.go"
	palettePath       = "internal/look/palette.go"
	cellsPath         = "internal/look/cells.go"
	drawnPath         = "internal/look/drawn.go"
	gridPath          = "internal/look/grid.go"
	sharesPath        = "internal/look/shares.go"
	countsPath        = "internal/look/counts.go"
	stylesheetPath    = "web/src/tokens/tokens.css"
	timesPath         = "web/src/tokens/times.ts"
	sharesScriptPath  = "web/src/tokens/shares.ts"
	coloursScriptPath = "web/src/tokens/colours.ts"
	typstTokensPath   = "internal/typst/tokens.typ" //nolint:gosec // a path of the repository, not a credential
)

// outOfStep is the message for a generated file that does not match the tokens.
const outOfStep = "%s is out of step with its source under design/: run go generate ./internal/look\n"

// generatedFile is a file the tokens make, with its path from the repository's root.
type generatedFile struct {
	path string
	body []byte
}

func main() {
	os.Exit(run(os.Args[1:], "."))
}

// run checks or writes the generated files under a root, as the arguments say.
func run(arguments []string, root string) int {
	writing, understood := modeOf(arguments)
	if !understood {
		fmt.Fprintln(os.Stderr, usage)
		return usageMistaken
	}
	folder := os.DirFS(root)
	generated, err := generate(folder)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	code := succeeded
	for _, file := range generated {
		if writing {
			code = max(code, write(filepath.Join(root, file.path), file.body))
			continue
		}
		code = max(code, check(folder, file))
	}
	return code
}

// modeOf reports whether the arguments ask to write the files, and whether they are understood.
func modeOf(arguments []string) (writing, understood bool) {
	switch len(arguments) {
	case 0:
		return false, true
	case 1:
		return arguments[0] == writeFlag, arguments[0] == writeFlag
	default:
		return false, false
	}
}

// readFolderTokens reads the folder's tokens, the faces' files they name checked and their advances read from them.
func readFolderTokens(folder fs.FS) (tokens, error) {
	data, err := fs.ReadFile(folder, tokensPath)
	if err != nil {
		return tokens{}, fmt.Errorf("read the tokens: %w", err)
	}
	read, err := readTokens(data)
	if err != nil {
		return tokens{}, fmt.Errorf("%s: %w", tokensPath, err)
	}
	if err := checkFaceFiles(folder, read.page.faces); err != nil {
		return tokens{}, err
	}
	return read, measureAdvances(folder, read.page.faces)
}

// generate returns every file the folder's tokens make.
func generate(folder fs.FS) ([]generatedFile, error) {
	read, err := readFolderTokens(folder)
	if err != nil {
		return nil, err
	}
	palette, err := source(read)
	if err != nil {
		return nil, err
	}
	cells, err := cellsSource(read)
	if err != nil {
		return nil, err
	}
	drawn, err := drawnSource(read)
	if err != nil {
		return nil, err
	}
	grid, err := gridSource(read)
	if err != nil {
		return nil, err
	}
	shares, err := sharesSource(read)
	if err != nil {
		return nil, err
	}
	counts, err := countsSource(read)
	if err != nil {
		return nil, err
	}
	fonts, err := fontsFile(folder)
	if err != nil {
		return nil, err
	}
	return []generatedFile{
		fonts,
		{path: palettePath, body: palette},
		{path: cellsPath, body: cells},
		{path: drawnPath, body: drawn},
		{path: gridPath, body: grid},
		{path: sharesPath, body: shares},
		{path: countsPath, body: counts},
		{path: stylesheetPath, body: stylesheet(read)},
		{path: timesPath, body: timesScript(read)},
		{path: sharesScriptPath, body: sharesScript(read)},
		{path: coloursScriptPath, body: coloursScript(read)},
		{path: typstTokensPath, body: typstTokens(read)},
	}, nil
}

// fontsFile returns the file of the block fonts the folder's letters make.
func fontsFile(folder fs.FS) (generatedFile, error) {
	data, err := fs.ReadFile(folder, lettersPath)
	if err != nil {
		return generatedFile{}, fmt.Errorf("read the block letters: %w", err)
	}
	fonts, err := readLetters(data)
	if err != nil {
		return generatedFile{}, fmt.Errorf("read the block letters of %s: %w", lettersPath, err)
	}
	body, err := fontsSource(fonts)
	if err != nil {
		return generatedFile{}, err
	}
	return generatedFile{path: fontsPath, body: body}, nil
}

func write(target string, generated []byte) int {
	if err := os.WriteFile(target, generated, atomicfile.FileMode); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	return succeeded
}

func check(folder fs.FS, generated generatedFile) int {
	written, err := fs.ReadFile(folder, generated.path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	if !bytes.Equal(written, generated.body) {
		fmt.Fprintf(os.Stderr, outOfStep, generated.path)
		return failed
	}
	return succeeded
}
