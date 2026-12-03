package compose

import "github.com/alecthomas/chroma/v2"

// The language a post's author writes a log's lines in: the time a line opens with, a tree of what it did drawn in box
// marks, and an arrow before what came of it
const logLanguage = "log"

// The rules of a log's lexer, in the order they are tried at each place: a time at the start of a line, an arrow and
// the words after it to the line's end, the marks of a tree, a line's end, and any other words
const (
	logTimePattern     = `^\d{2}:\d{2}`
	logResultPattern   = `(→)( ?)(.*)`
	logTreeMarkPattern = `[├└]─|│`
	logLineEndPattern  = `\n`
	logWordsPattern    = `[^\n→├└│]+`
)

// logLexer is a lexer of a log's lines: a leading time reads as a number, the arrow and the marks of a tree as
// punctuation, the words after an arrow as a string, and any other as text.
func logLexer() *chroma.RegexLexer {
	return chroma.MustNewLexer(
		&chroma.Config{
			Name: logLanguage, Aliases: []string{logLanguage}, Filenames: nil, AliasFilenames: nil, MimeTypes: nil, CaseInsensitive: false,
			DotAll: false, NotMultiline: false, EnsureNL: false, Priority: 0, Analyse: nil,
		},
		logRules,
	)
}

// logRules are the rules of a log's lexer.
func logRules() chroma.Rules {
	return chroma.Rules{
		rootState: {
			{Pattern: logTimePattern, Type: chroma.LiteralNumber, Mutator: nil},
			{Pattern: logResultPattern, Type: chroma.ByGroups(chroma.Punctuation, chroma.Text, chroma.LiteralString), Mutator: nil},
			{Pattern: logTreeMarkPattern, Type: chroma.Punctuation, Mutator: nil},
			{Pattern: logLineEndPattern, Type: chroma.Text, Mutator: nil},
			{Pattern: logWordsPattern, Type: chroma.Text, Mutator: nil},
		},
	}
}
