// Package typst runs Typst, the program the site's drawings are made with (ADR-0005): at the one version pinned, set
// in the repository's faces alone, on a template laid out beside the design's tokens, with its facts handed in as
// data, into a PNG or a PDF. It knows no face and no document, so the cards and the CV run one Typst and neither face
// builds on the other.
package typst

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Version is the version of Typst the site's templates are drawn with: another can move what a template lays out, so a
// drawing is made by this one alone, and a bump of it is looked at on every card and on the PDF.
const Version = "0.15.1"

// ProgramName is the name Typst's program goes by, on the path and in its release.
const ProgramName = "typst"

// FacesFolder is the folder of the faces the templates are set in, from the repository's root, where the build draws.
const FacesFolder = "design/fonts/jetbrains-mono"

// faceFiles are the faces of the folder the templates set their words and their titles in, as Typst reads them: it
// reads no woff2.
func faceFiles() []string {
	return []string{"JetBrainsMono-Regular.ttf", "JetBrainsMono-Bold.ttf"}
}

// What every template is laid out beside, embedded: the design's tokens, read as tokens.typ, and how a line sets parts,
// read as parts.typ
//
//go:embed tokens.typ parts.typ
var sharedFiles embed.FS

// How Typst is run: the folder a template is laid out in, the input that carries its facts, and the words of its
// command, from how it says its version to what every compilation names
const (
	compileFolder    = "paranin-typst-*"
	factsKey         = "facts"
	inputJoint       = "="
	versionCommand   = "--version"
	versionWordIndex = 1
	compileCommand   = "compile"
	standardOutput   = "-"
	rootOption       = "--root"
	fontsOption      = "--font-path"
	inputOption      = "--input"
	noSystemFonts    = "--ignore-system-fonts"
	noEmbeddedFonts  = "--ignore-embedded-fonts"
)

// The words that choose the format Typst writes, and a picture's density
const (
	formatOption   = "--format"
	pixelsOption   = "--ppi"
	pictureFormat  = "png"
	documentFormat = "pdf"
)

// The faults of a program refused
var (
	ErrVersion = errors.New("typst is not the version the site's templates are drawn with")
	ErrNoFaces = errors.New("a face the site's templates are set in is missing")
)

// Program is Typst at Version, set in the faces of a folder, which alone it reads, so no face of the machine's reaches
// a drawing.
type Program struct {
	name  string
	faces string
}

// NewProgram is the Typst a name calls, a program the path finds or a path to one, set in the faces of a folder. It
// asks the program its version and refuses another than Version, and checks the folder holds each face the templates
// set, where Typst would set another.
func NewProgram(ctx context.Context, name, faces string) (Program, error) {
	noProgram := Program{name: "", faces: ""}
	said, err := run(ctx, name, versionCommand)
	if err != nil {
		return noProgram, fmt.Errorf("ask %s its version: %w", name, err)
	}
	if words := strings.Fields(string(said)); len(words) <= versionWordIndex || words[versionWordIndex] != Version {
		return noProgram, fmt.Errorf("%w: %s says %q, want %s", ErrVersion, name, strings.TrimSpace(string(said)), Version)
	}
	for _, face := range faceFiles() {
		if info, err := os.Stat(filepath.Join(faces, face)); err != nil || !info.Mode().IsRegular() {
			return noProgram, fmt.Errorf("%w: %q holds no %s", ErrNoFaces, faces, face)
		}
	}
	return Program{name: name, faces: faces}, nil
}

// Template is a template to compile: its files, laid out at the root of the folder it is compiled in, and the one of
// them Typst starts from.
type Template struct {
	Files fs.FS
	Main  string
}

// Inputs are what a template is handed: its facts, which it reads as JSON from sys.inputs.facts, so no author's word is
// ever written into Typst's markup, and plain values, each read from sys.inputs by its name.
type Inputs struct {
	Facts  any
	Values []Value
}

// Value is a plain value a template reads from sys.inputs by its name.
type Value struct {
	Name string
	Text string
}

// Output is a format Typst writes a compiled template in.
//
//sumtype:decl
type Output interface {
	formatArguments() []string
}

// PNG is a picture of a template's one page, at a density in pixels per inch.
type PNG struct {
	PixelsPerInch int
}

// PDF is a template's pages as a PDF.
type PDF struct{}

func (picture PNG) formatArguments() []string {
	return []string{pixelsOption, strconv.Itoa(picture.PixelsPerInch), formatOption, pictureFormat}
}

func (PDF) formatArguments() []string {
	return []string{formatOption, documentFormat}
}

// Compile compiles a template with its inputs into an output, which Typst writes to its standard output.
func (program Program) Compile(ctx context.Context, template Template, inputs Inputs, output Output) ([]byte, error) {
	facts, err := json.Marshal(inputs.Facts)
	if err != nil {
		return nil, fmt.Errorf("write the facts of %s as JSON: %w", template.Main, err)
	}
	folder, err := os.MkdirTemp("", compileFolder)
	if err != nil {
		return nil, fmt.Errorf("make a folder to compile %s in: %w", template.Main, err)
	}
	defer func() { _ = os.RemoveAll(folder) }()
	if err := layOut(folder, template.Files); err != nil {
		return nil, err
	}
	arguments := slices.Concat(
		[]string{
			compileCommand, filepath.Join(folder, template.Main), standardOutput,
			rootOption, folder, noSystemFonts, noEmbeddedFonts, fontsOption, program.faces,
		},
		inputArguments(facts, inputs.Values),
		output.formatArguments(),
	)
	compiled, err := run(ctx, program.name, arguments...)
	if err != nil {
		return nil, fmt.Errorf("compile %s: %w", template.Main, err)
	}
	return compiled, nil
}

// layOut lays a template's files out in a folder, beside the files every template shares.
func layOut(folder string, template fs.FS) error {
	if err := os.CopyFS(folder, sharedFiles); err != nil {
		return fmt.Errorf("lay the templates' shared files out in %s: %w", folder, err)
	}
	if err := os.CopyFS(folder, template); err != nil {
		return fmt.Errorf("lay the template out in %s: %w", folder, err)
	}
	return nil
}

// inputArguments are the arguments that hand a template its facts, as JSON, and its plain values.
func inputArguments(facts []byte, values []Value) []string {
	arguments := []string{inputOption, factsKey + inputJoint + string(facts)}
	for _, value := range values {
		arguments = append(arguments, inputOption, value.Name+inputJoint+value.Text)
	}
	return arguments
}

// run runs a program with arguments, and is what it writes to its standard output; a fault says what it wrote to its
// standard error.
func run(ctx context.Context, program string, arguments ...string) ([]byte, error) {
	var written, said bytes.Buffer
	command := exec.CommandContext(ctx, program, arguments...) //nolint:gosec // Typst, as its caller names it, run with no shell
	command.Stdout, command.Stderr = &written, &said
	if err := command.Run(); err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(said.String()))
	}
	return written.Bytes(), nil
}
