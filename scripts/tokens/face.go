package main

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// The faults of a face and its files.
var (
	errNoFace         = errors.New("a page with no face")
	errNoFamily       = errors.New("a face with no family")
	errBadFamily      = errors.New("a family that is no name of letters, digits, hyphens and spaces")
	errGenericFamily  = errors.New("a face's file of a generic family")
	errBadFilePath    = errors.New("a face's file that is no path inside the tokens' folder")
	errNotWoff2       = errors.New("a face's file that is no woff2")
	errBadWeight      = errors.New("a weight no face is drawn in")
	errUnknownFace    = errors.New("a text style drawn in no face of the file")
	errTwoFiles       = errors.New("two files of one weight and slant")
	errUnusedWeight   = errors.New("a file of a weight no text style is drawn in")
	errNoFileOfWeight = errors.New("a text style's weight the face has no file of")
)

// A family is written quoted, unless it is a CSS generic family, which quoted would name a face of that name; the names
// are separated by commas.
const (
	familyQuote     = `"`
	familySeparator = ", "
)

// The weights a face is drawn in: 100 to 900, in steps of 100.
const (
	lightestWeight = 100
	heaviestWeight = 900
	weightStep     = 100
)

// faceFileEnding: a face file is a woff2, which every browser the page is for reads and which is the smallest format.
const faceFileEnding = ".woff2"

// The font-style of a face file: upright, or italic.
const (
	uprightStyle = "normal"
	italicStyle  = "italic"
)

// faceFilesOpening opens the face files in the stylesheet, after the page's own tokens.
const faceFilesOpening = `
/* The faces' files, which the site serves itself, so every reader sees the faces the page is drawn and counted in */
`

// fontFaceRule writes a face file as a font face of its family at its weight and slant. Its text shows in a stand-in
// until the file arrives, then in it (swap): every line height is in rem, so the swap redraws the letters in rows as
// tall as before, where block would hide the text meanwhile and optional would keep a slow reader on the stand-in.
const fontFaceRule = `@font-face {
  font-family: %s;
  src: url("%s") format("woff2");
  font-weight: %d;
  font-style: %s;
  font-display: swap;
}
`

// genericFamilies returns CSS's generic families, which the stylesheet writes unquoted.
func genericFamilies() []string {
	return []string{
		"serif", "sans-serif", "monospace", "cursive", "fantasy", "math", "emoji", "fangsong",
		"system-ui", "ui-serif", "ui-sans-serif", "ui-monospace", "ui-rounded",
	}
}

// faceToken is a face as the file writes it: the families a browser tries in turn, by name, and the files of the
// first, which the site serves.
type faceToken struct {
	Name     string   `yaml:"name"`
	About    string   `yaml:"about"`
	Families []string `yaml:"families"`
	// Measured are the files of a monospace face's cuts the generator reads its letters' advance and baseline from,
	// which a drawing lays its cells and words by, each a TTF by its path from the tokens' folder, since a woff2's
	// outlines are compressed; none for a face of letters of many widths
	Measured []string        `yaml:"measured"`
	Files    []faceFileToken `yaml:"files"`
}

// faceFileToken is a face file as the file writes it: its weight, whether it is italic, and its path from the tokens'
// folder. A number the file may leave out is a pointer, so its absence is a fault; an upright file says nothing of
// italics.
type faceFileToken struct {
	Weight *wholeNumber `yaml:"weight"`
	Italic bool         `yaml:"italic"`
	Path   string       `yaml:"path"`
}

// readFace is a face read: its families, each a name of letters, digits, hyphens and spaces, and the files of the
// first.
type readFace struct {
	name     string
	about    string
	families []string
	// measured are the paths from the repository's root of the files its measures are read from; measure is what
	// measureFaces reads from them, none for a face measured from none
	measured []string
	measure  faceMeasure
	files    []readFaceFile
}

// readFaceFile is a face file read: its weight, whether it is italic, its path from the tokens' folder, and the same
// path from the repository's root and as the stylesheet reaches it.
type readFaceFile struct {
	weight         wholeNumber
	italic         bool
	path           string
	fromRoot       string
	fromStylesheet string
}

// cut is the weight and slant of a face that one file draws.
type cut struct {
	weight wholeNumber
	italic bool
}

// readFaces reads the page's faces; the first is used for all text unless a style names another. A page with no face
// is refused.
func readFaces(written []faceToken, named map[string]bool) ([]readFace, error) {
	faces, err := readEach(written, named, readFaceToken)
	if err != nil {
		return nil, err
	}
	if len(faces) == 0 {
		return nil, fmt.Errorf("%w: %w: the page has no face", errTokens, errNoFace)
	}
	return faces, nil
}

// readFaceToken refuses a face with no stated purpose, a wrongly written family, and a wrongly written file or one of
// a generic family, which CSS gives no face of its own.
func readFaceToken(token faceToken, named map[string]bool) (readFace, error) {
	if err := checkToken(token.Name, token.About, named); err != nil {
		return readFace{}, err
	}
	if err := checkFamilies(token.Name, token.Families); err != nil {
		return readFace{}, err
	}
	if first := token.Families[0]; len(token.Files) > 0 && isGenericFamily(first) {
		return readFace{}, fmt.Errorf("%w: %w: %q is a generic family, which no file is a face of", errTokens, errGenericFamily, first)
	}
	files := make([]readFaceFile, 0, len(token.Files))
	for _, written := range token.Files {
		file, err := readFaceFileToken(written)
		if err != nil {
			return readFace{}, err
		}
		files = append(files, file)
	}
	measured := make([]string, 0, len(token.Measured))
	for _, written := range token.Measured {
		if !fs.ValidPath(written) {
			return readFace{}, fmt.Errorf("%w: %w: the face's file %q is no path inside the tokens' folder", errTokens, errBadFilePath, written)
		}
		measured = append(measured, path.Join(path.Dir(tokensPath), written))
	}
	return readFace{name: token.Name, about: token.About, families: token.Families, measured: measured, measure: faceMeasure{advance: 0, baseline: 0}, files: files}, nil
}

// checkFamilies refuses a face with no family, or a family name with anything but letters, digits, hyphens and spaces,
// so no name can close the quotes the stylesheet writes it in.
func checkFamilies(face string, families []string) error {
	if len(families) == 0 {
		return fmt.Errorf("%w: %w: the face %q has no family", errTokens, errNoFamily, face)
	}
	for _, family := range families {
		if family == "" || strings.ContainsFunc(family, isNoFamilyLetter) {
			return fmt.Errorf("%w: %w: the face's family %q is no name of letters, digits, hyphens and spaces", errTokens, errBadFamily, family)
		}
	}
	return nil
}

// readFaceFileToken refuses a file with a weight no face is drawn in, one that is no woff2, and one whose path leaves
// the tokens' folder or holds anything but letters, digits, hyphens, underscores, dots and slashes, so no path can
// close the quotes the stylesheet writes it in.
func readFaceFileToken(token faceFileToken) (readFaceFile, error) {
	weight, err := required(token.Weight, token.Path, weightKey)
	if err != nil {
		return readFaceFile{}, err
	}
	if err := checkWeight(weight, token.Path); err != nil {
		return readFaceFile{}, err
	}
	if !fs.ValidPath(token.Path) || strings.ContainsFunc(token.Path, isNoPathLetter) {
		return readFaceFile{}, fmt.Errorf("%w: %w: the face's file %q is no path inside the tokens' folder of letters, digits, "+
			"hyphens, underscores, dots and slashes", errTokens, errBadFilePath, token.Path)
	}
	if path.Ext(token.Path) != faceFileEnding {
		return readFaceFile{}, fmt.Errorf("%w: %w: the face's file %q is no woff2", errTokens, errNotWoff2, token.Path)
	}
	fromRoot := path.Join(path.Dir(tokensPath), token.Path)
	fromStylesheet, err := filepath.Rel(path.Dir(stylesheetPath), fromRoot)
	if err != nil {
		return readFaceFile{}, fmt.Errorf("%w: the face's file %q from %s: %w", errTokens, token.Path, stylesheetPath, err)
	}
	return readFaceFile{
		weight: weight, italic: token.Italic, path: token.Path, fromRoot: fromRoot, fromStylesheet: filepath.ToSlash(fromStylesheet),
	}, nil
}

// isNoFamilyLetter reports whether the letter is not allowed in a family name.
func isNoFamilyLetter(letter rune) bool {
	return !unicode.IsLetter(letter) && !unicode.IsDigit(letter) && letter != '-' && letter != ' '
}

// isNoPathLetter reports whether the letter is not allowed in a face file's path.
func isNoPathLetter(letter rune) bool {
	return !unicode.IsLetter(letter) && !unicode.IsDigit(letter) && !strings.ContainsRune("-_./", letter)
}

// isGenericFamily reports whether the family is a CSS generic family, known by its bare word in any case.
func isGenericFamily(family string) bool {
	return slices.Contains(genericFamilies(), strings.ToLower(family))
}

// checkWeight refuses a weight no face is drawn in; the fault names its owner.
func checkWeight(weight wholeNumber, owner string) error {
	if weight < lightestWeight || weight > heaviestWeight || weight%weightStep != 0 {
		return fmt.Errorf("%w: %w: %q has the weight %d, no weight of %d to %d in steps of %d",
			errTokens, errBadWeight, owner, weight, lightestWeight, heaviestWeight, weightStep)
	}
	return nil
}

// faceOf returns the face a text style is drawn in: the one it names, or the page's first; a fault if it names a face
// the file lacks.
func faceOf(faces []readFace, name, style string) (readFace, error) {
	if name == "" {
		return faces[0], nil
	}
	found := slices.IndexFunc(faces, func(face readFace) bool { return face.name == name })
	if found < 0 {
		return readFace{}, fmt.Errorf("%w: %w: the text style %q is drawn in %q, which is no face of the file", errTokens, errUnknownFace, style, name)
	}
	return faces[found], nil
}

// checkFaceCuts refuses a face without an upright file for each weight a style drawn in it uses, and a file of a weight
// no style is drawn in or a second file of one weight and slant. A browser draws a missing weight in the nearest it
// has, or thickens one, and never fetches a weight no style uses. Text may be made strong or italic in a weight of
// another style, as an article's words are.
func checkFaceCuts(faces []readFace, types []readType) error {
	drawnAnywhere := make(map[wholeNumber]bool, len(types))
	for _, style := range types {
		drawnAnywhere[style.weight] = true
	}
	faults := make([]error, 0, len(faces))
	for _, face := range faces {
		faults = append(faults, checkCutsOf(face, types, drawnAnywhere))
	}
	return errors.Join(faults...)
}

// checkCutsOf refuses a face whose files omit an upright weight a style needs, have a weight no style uses, or repeat
// a cut.
func checkCutsOf(face readFace, types []readType, drawnAnywhere map[wholeNumber]bool) error {
	filed := make(map[cut]bool, len(face.files))
	for _, file := range face.files {
		drawn := cut{weight: file.weight, italic: file.italic}
		if filed[drawn] {
			return fmt.Errorf("%w: %w: the face %q has two files of the weight %d, italic %t", errTokens, errTwoFiles, face.name, file.weight, file.italic)
		}
		filed[drawn] = true
		if !drawnAnywhere[file.weight] {
			return fmt.Errorf("%w: %w: no text style is drawn in the weight %d, which the face's file %q draws", errTokens, errUnusedWeight, file.weight, file.path)
		}
	}
	for _, style := range types {
		if style.face == face.name && !filed[cut{weight: style.weight, italic: false}] {
			return fmt.Errorf("%w: %w: the face %q has no file of the weight %d, which %q is drawn in", errTokens, errNoFileOfWeight, face.name, style.weight, style.name)
		}
	}
	return nil
}

// missingFaceFile is the fault of a face's file the tokens name and the repository lacks or cannot read
const missingFaceFile = "%w: %s names the face's file %q: %w"

// checkFaceFiles refuses a face whose file the repository lacks, since the page would ask for a file its build lacks.
func checkFaceFiles(folder fs.FS, faces []readFace) error {
	for _, face := range faces {
		for _, file := range face.files {
			if _, err := fs.Stat(folder, file.fromRoot); err != nil {
				return fmt.Errorf(missingFaceFile, errTokens, tokensPath, file.path, err)
			}
		}
	}
	return nil
}

// familyList writes a face's families as CSS does: each quoted, so the browser reads it as a face name whatever it is
// made of, except a generic family, which CSS knows by its bare word in any case.
func familyList(families []string) string {
	written := make([]string, 0, len(families))
	for _, family := range families {
		if !isGenericFamily(family) {
			family = familyQuote + family + familyQuote
		}
		written = append(written, family)
	}
	return strings.Join(written, familySeparator)
}

// writeFaceFiles writes each face file as a font face of the face's first family, which the reader ensures is no
// generic family.
func writeFaceFiles(builder *strings.Builder, faces []readFace) {
	builder.WriteString(faceFilesOpening)
	for _, face := range faces {
		family := familyQuote + face.families[0] + familyQuote
		for _, file := range face.files {
			fmt.Fprintf(builder, fontFaceRule, family, file.fromStylesheet, file.weight, slantOf(file.italic))
		}
	}
}

// slantOf returns CSS's name for a file's slant.
func slantOf(italic bool) string {
	if italic {
		return italicStyle
	}
	return uprightStyle
}
