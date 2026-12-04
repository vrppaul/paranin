package compose

import "github.com/alecthomas/chroma/v2"

// The language a post's author writes the transcript of an agent's session in, as a terminal draws one: the human's
// lines, the agent's turns and tool calls, and what each call returned
const sessionLanguage = "session"

// The rules of a session's lexer, in the order they are tried at each place, each at a line's start: the human's line,
// a tool call, the mark of any other turn of the agent's, a result under a call, the agent's status while it works,
// a line's end, and any other words
const (
	sessionHumanPattern    = `^(❯)( ?)(.*)`
	sessionToolCallPattern = `^(⏺)( )([A-Za-z]+)(\()([^\n]*)(\))`
	sessionAgentPattern    = `^⏺`
	sessionResultPattern   = `^( +)(⎿)( ?)(.*)`
	sessionStatusPattern   = `^✻.*`
	sessionLineEndPattern  = `\n`
	sessionWordsPattern    = `[^\n]+`
)

// sessionLexer is a lexer of a session's lines: the marks as punctuation, the human's words as a keyword so the task
// stands out, a tool call's name as a function and its argument as a string, a result's words as a comment, muted
// under the call, the agent's status line after `✻` a comment whole, since it passes, and any other words as text.
// Ways weighed for the human's words: chroma's strong type, which no face colours or sets bold; a keyword, which the
// page and the TUI draw in the code's accent colour.
func sessionLexer() *chroma.RegexLexer {
	return chroma.MustNewLexer(
		&chroma.Config{
			Name: sessionLanguage, Aliases: []string{sessionLanguage}, Filenames: nil, AliasFilenames: nil, MimeTypes: nil, CaseInsensitive: false,
			DotAll: false, NotMultiline: false, EnsureNL: false, Priority: 0, Analyse: nil,
		},
		sessionRules,
	)
}

// sessionRules are the rules of a session's lexer.
func sessionRules() chroma.Rules {
	return chroma.Rules{
		rootState: {
			{Pattern: sessionHumanPattern, Type: chroma.ByGroups(chroma.Punctuation, chroma.Text, chroma.Keyword), Mutator: nil},
			{Pattern: sessionToolCallPattern, Type: chroma.ByGroups(
				chroma.Punctuation, chroma.Text, chroma.NameFunction, chroma.Punctuation, chroma.LiteralString, chroma.Punctuation,
			), Mutator: nil},
			{Pattern: sessionAgentPattern, Type: chroma.Punctuation, Mutator: nil},
			{Pattern: sessionResultPattern, Type: chroma.ByGroups(chroma.Text, chroma.Punctuation, chroma.Text, chroma.Comment), Mutator: nil},
			{Pattern: sessionStatusPattern, Type: chroma.Comment, Mutator: nil},
			{Pattern: sessionLineEndPattern, Type: chroma.Text, Mutator: nil},
			{Pattern: sessionWordsPattern, Type: chroma.Text, Mutator: nil},
		},
	}
}
