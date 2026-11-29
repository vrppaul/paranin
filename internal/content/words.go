package content

import (
	"io/fs"
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/vrppaul/paranin/internal/words"
)

// How a language's tag is written, as ISO 639 writes a language: two or three small letters
const languagePattern = `^[a-z]{2,3}$`

// writtenCatalogue is a catalogue as its file writes it: its language, and its document.
type writtenCatalogue struct {
	language string
	document *yaml.Node
}

// catalogues are the site's words as their files write them: in English, its own language, and in each other.
type catalogues struct {
	own          writtenCatalogue
	translations []writtenCatalogue
}

// all are the catalogues in every language, English first.
func (written catalogues) all() []writtenCatalogue {
	return append([]writtenCatalogue{written.own}, written.translations...)
}

// readCatalogues reads the site's words in English, then in each other language, with their faults and the strays'.
func readCatalogues(folder fs.FS) (catalogues, Faults, Faults) {
	_, document, unreadable := readFile[yaml.Node](folder, wordsFile(words.English))
	read := catalogues{own: writtenCatalogue{language: words.English, document: document}, translations: nil}
	entries, unreadFolder := readFolder(folder, wordsFolder)
	unreadable = append(unreadable, unreadFolder...)
	languageForm := regexp.MustCompile(languagePattern)
	misplaced := Faults{}
	for _, entry := range entries {
		language, isYAML := strings.CutSuffix(entry.Name(), yamlEnding)
		switch {
		case entry.IsDir() || !isYAML || !languageForm.MatchString(language):
			misplaced = append(misplaced, fileFault(path.Join(wordsFolder, entry.Name()), FaultStrayFile, strayWordsProblem))
		case language != words.English:
			_, document, faults := readFile[yaml.Node](folder, wordsFile(language))
			read.translations = append(read.translations, writtenCatalogue{language: language, document: document})
			unreadable = append(unreadable, faults...)
		}
	}
	return read, unreadable, misplaced
}

// translatedLanguages are the languages of the catalogues but English: those a post may be translated into.
func (written catalogues) translatedLanguages() []string {
	languages := []string{}
	for _, catalogue := range written.translations {
		languages = append(languages, catalogue.language)
	}
	return languages
}

// decodeCatalogues decodes each catalogue into the site's words in its language, its faults the content's, each at
// its file, and the faults of the characters each holds.
func decodeCatalogues(written catalogues) (map[string]words.Words, Faults) {
	decoded := map[string]words.Words{}
	faults := Faults{}
	for _, catalogue := range written.all() {
		file := wordsFile(catalogue.language)
		read, wordFaults := words.Decode(catalogue.language, catalogue.document)
		decoded[catalogue.language] = read
		for _, fault := range wordFaults {
			faults = append(faults, Fault{File: file, Field: fault.Field, Line: fault.Line, Kind: wordFaultKinds()[fault.Kind], Problem: fault.Problem})
		}
		faults = append(faults, inspectCharacters(file, catalogue.document)...)
	}
	return decoded, faults
}

// wordFaultKinds are the kinds of fault of the content each kind of fault of a catalogue is. exhaustive holds the
// literal to every kind words names.
func wordFaultKinds() map[words.FaultKind]FaultKind {
	return map[words.FaultKind]FaultKind{
		words.FaultEmpty:           FaultEmpty,
		words.FaultNotOneLine:      FaultNotOneLine,
		words.FaultUnknownWord:     FaultUnknownWord,
		words.FaultNotText:         FaultNotText,
		words.FaultNotACount:       FaultNotACount,
		words.FaultStrayForm:       FaultStrayForm,
		words.FaultNotTheMonths:    FaultNotTheMonths,
		words.FaultUnknownLanguage: FaultUnknownLanguage,
		words.FaultPlaceCount:      FaultPlaceCount,
		words.FaultNamedTwice:      FaultNamedTwice,
	}
}
