// Command tokens writes the design's tokens, design/tokens.yaml, into the files the faces read them from
// (docs/FOUNDATION.md §5.5), and checks that those files are the ones the tokens make:
//
//   - internal/look/fonts.go, for the TUI, the page and the cards: the block fonts of
//     design/letters.yaml, checked as they are read (readLetters);
//   - internal/look/palette.go, cells.go, grid.go, shares.go and counts.go, for the TUI: the colours as constants and
//     shades per theme and terminal kind (whole, nearest of xterm's 256, one of sixteen), and the lengths, grid
//     shares, screen shares and counts a terminal lays out by;
//   - web/src/tokens/tokens.css, for the page: custom properties for the colours, blends, mixes, faces, text styles,
//     lengths, times, counts and layers, and a font face for each face file under design/;
//   - web/src/tokens/times.ts, shares.ts and colours.ts, for the page's scripts: the times in milliseconds and the
//     screen shares in percent, which the stylesheet cannot give them, and the colours as #rrggbb for a canvas;
//   - internal/face/card/tokens.typ, for the cards' template: the face, the colours in the dark theme as #rrggbb, and
//     the lengths in rem.
//
// Its usage:
//
//	go run ./scripts/tokens           checks every file against the tokens: the pre-commit hook
//	go run ./scripts/tokens -write    writes them, as `go generate ./internal/look` does
//
// It refuses, as a fault of the tokens, a colour that reads under the least contrast it needs over a ground it names,
// and a face file the repository lacks.
//
// Run it in the repository's root. It prints a fault of the tokens, or which generated file is out of step, and exits
// 0 when the files match the tokens or have just been written, 1 when one does not or the tokens have a fault, and 2
// when the command is written wrong.
package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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
	gridPath          = "internal/look/grid.go"
	sharesPath        = "internal/look/shares.go"
	countsPath        = "internal/look/counts.go"
	stylesheetPath    = "web/src/tokens/tokens.css"
	timesPath         = "web/src/tokens/times.ts"
	sharesScriptPath  = "web/src/tokens/shares.ts"
	coloursScriptPath = "web/src/tokens/colours.ts"
	cardTokensPath    = "internal/face/card/tokens.typ"
	// generatedMode lets anyone read a generated file, as the rest of the tree.
	generatedMode = 0o644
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

// generate returns every file the folder's tokens make.
func generate(folder fs.FS) ([]generatedFile, error) {
	data, err := fs.ReadFile(folder, tokensPath)
	if err != nil {
		return nil, fmt.Errorf("read the tokens: %w", err)
	}
	read, err := readTokens(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", tokensPath, err)
	}
	if err := checkFaceFiles(folder, read.page.faces); err != nil {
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
		{path: gridPath, body: grid},
		{path: sharesPath, body: shares},
		{path: countsPath, body: counts},
		{path: stylesheetPath, body: stylesheet(read)},
		{path: timesPath, body: timesScript(read)},
		{path: sharesScriptPath, body: sharesScript(read)},
		{path: coloursScriptPath, body: coloursScript(read)},
		{path: cardTokensPath, body: cardTokens(read)},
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
	if err := os.WriteFile(target, generated, generatedMode); err != nil {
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
