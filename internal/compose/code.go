package compose

import (
	"slices"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
)

// The language of code whose author names none: a post's code indented
const noLanguage = ""

// Prepared is a snapshot's content as every composition of it reads it: the snapshot, and the code of each of its posts
// split into its kinds of word once, by its node. A lexer is slow, and its regexps run a clock goroutine of their own
// (regexp2's fastclock), so a site composed again at a later moment lexes nothing.
// Ways weighed: the code split as the content loads, which would take chroma into content; split each composition,
// as each moment the site changes and each check composed it again.
type Prepared struct {
	snapshot *content.Snapshot
	codes    map[ast.Node]document.CodeBlock
}

// Prepare reads a snapshot for every composition of it: the code of each post in every language and of each of its
// revisions split into its kinds of word.
func Prepare(snapshot *content.Snapshot) *Prepared {
	codes, languages := map[ast.Node]document.CodeBlock{}, lexedLanguages()
	for _, post := range allPosts(snapshot) {
		splitCode(post.Body, languages, codes)
		for _, revision := range post.Revisions {
			splitCode(revision.Body, languages, codes)
		}
	}
	return &Prepared{snapshot: snapshot, codes: codes}
}

// allPosts are a snapshot's posts in every edition: the originals, then the translations into each language in turn.
func allPosts(snapshot *content.Snapshot) []content.Post {
	posts := []content.Post{}
	for _, edition := range snapshot.Editions() {
		posts = append(posts, edition.Posts...)
	}
	return posts
}

// splitCode splits the code of a body into its kinds of word by the lexers of languages, each block by its node among
// codes.
func splitCode(body content.Markdown, languages []lexedLanguage, codes map[ast.Node]document.CodeBlock) {
	reader := codeReader{body: body, languages: languages, codes: codes}
	// readCode returns no error, so the walk ends with none
	_ = ast.Walk(body.Tree, reader.readCode)
}

// codeReader splits the code of a post's body into its kinds of word: the body, the languages it lexes, and the code
// split so far, by its node.
type codeReader struct {
	body      content.Markdown
	languages []lexedLanguage
	codes     map[ast.Node]document.CodeBlock
}

// readCode splits a block of code the walk meets, in the language its author names, or in none where the code is
// indented.
func (reader codeReader) readCode(node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	switch typed := node.(type) {
	case *ast.FencedCodeBlock:
		reader.codes[node] = codeBlock(reader.languages, codeText(reader.body, typed.Lines()), reader.body.Language(typed))
	case *ast.CodeBlock:
		reader.codes[node] = codeBlock(reader.languages, codeText(reader.body, typed.Lines()), noLanguage)
	}
	return ast.WalkContinue, nil
}

// codeText is the text of a block of code of a body, its lines as written, the last one's ending dropped.
func codeText(body content.Markdown, lines *text.Segments) string {
	var builder strings.Builder
	for index := range lines.Len() {
		line := lines.At(index)
		builder.Write(line.Value(body.Source))
	}
	return strings.TrimSuffix(builder.String(), codeLineEnd)
}

// lexedLanguage is a language compose splits code into kinds of word in: its lexer, chroma's by its name or one of our
// own, nil where chroma has none by the name, and the names a post's author writes the language by, in small letters.
type lexedLanguage struct {
	lexer chroma.Lexer
	names []string
}

// codeBlock is code in runs of its kinds of word, as chroma's lexer of its language reads them; one plain run in a
// language the languages name none of, or where its lexer fails, so the code is still shown whole.
func codeBlock(languages []lexedLanguage, text, language string) document.CodeBlock {
	plain := document.CodeBlock{Language: language, Runs: []document.CodeRun{{Kind: document.CodePlain, Text: text}}}
	named := strings.ToLower(language)
	found := slices.IndexFunc(languages, func(lexed lexedLanguage) bool { return slices.Contains(lexed.names, named) })
	if found < 0 || languages[found].lexer == nil {
		return plain
	}
	tokens, err := languages[found].lexer.Tokenise(nil, text)
	if err != nil {
		return plain
	}
	kinds := codeKinds()
	runs := []document.CodeRun{}
	unread := len(text)
	for _, token := range tokens.Tokens() {
		// a lexer may end the text with a line's end the block does not hold (EnsureNL)
		written := token.Value[:min(len(token.Value), unread)]
		unread -= len(written)
		runs = appendRun(runs, document.CodeRun{Kind: codeKindOf(kinds, token.Type), Text: written})
	}
	return document.CodeBlock{Language: language, Runs: runs}
}

// lexedLanguages are the languages a post's code is split into kinds of word in. Any other stays plain: a page is
// drawn on the first request after a snapshot, so a lexer that never ends would hang its readers, and only lexers a
// test runs on code of their language are trusted. Each lexer is got once, as the languages are read, and the lexer of
// our own built, since building one compiles its rules.
func lexedLanguages() []lexedLanguage {
	return []lexedLanguage{
		{lexer: lexers.Get("Go"), names: []string{"go"}},
		{lexer: lexers.Get("Bash"), names: []string{"sh", "bash", "shell"}},
		{lexer: lexers.Get("Bash Session"), names: []string{"console", "shell-session"}},
		{lexer: lexers.Get("YAML"), names: []string{"yaml", "yml"}},
		{lexer: lexers.Get("JSON"), names: []string{"json"}},
		{lexer: lexers.Get("TOML"), names: []string{"toml"}},
		{lexer: lexers.Get("Python"), names: []string{"python", "py"}},
		{lexer: lexers.Get("Rust"), names: []string{"rust", "rs"}},
		{lexer: lexers.Get("TypeScript"), names: []string{"typescript", "ts"}},
		{lexer: lexers.Get("JavaScript"), names: []string{"javascript", "js"}},
		{lexer: lexers.Get("SQL"), names: []string{"sql"}},
		{lexer: lexers.Get("Docker"), names: []string{"dockerfile"}},
		{lexer: lexers.Get("Makefile"), names: []string{"makefile", "make"}},
		{lexer: lexers.Get("HTML"), names: []string{"html"}},
		{lexer: lexers.Get("CSS"), names: []string{"css"}},
		{lexer: lexers.Get("C"), names: []string{"c"}},
		{lexer: lexers.Get("Diff"), names: []string{"diff", "patch"}},
		// the wire between an agent and a gateway, which a post about one shows
		{lexer: lexers.Get("HTTP"), names: []string{"http"}},
		{lexer: logLexer(), names: []string{logLanguage}},
		// a widget's own language, which a post about one shows
		{lexer: lexers.Get("Svelte"), names: []string{"svelte"}},
	}
}

// appendRun adds a run to runs, joined to the last where the two are of one kind; a run of no text adds nothing.
func appendRun(runs []document.CodeRun, run document.CodeRun) []document.CodeRun {
	if run.Text == "" {
		return runs
	}
	if last := len(runs) - 1; last >= 0 && runs[last].Kind == run.Kind {
		runs[last].Text += run.Text
		return runs
	}
	return append(runs, run)
}

// codeKindOf is the kind of word a type of chroma's token is: its own among the kinds, else its nearest parent's
// there, as chroma's styles inherit a colour, a string's double quotes a string's; plain where none is.
func codeKindOf(kinds map[chroma.TokenType]document.CodeKind, tokenType chroma.TokenType) document.CodeKind {
	for named := tokenType; ; named = named.Parent() {
		if kind, known := kinds[named]; known {
			return kind
		}
		if named == chroma.EOFType {
			return document.CodePlain
		}
	}
}

// codeKinds names the kind of word each type of chroma's token is that a face colours, a parent standing for every
// type under it; every other type, a name a program gives among them, is plain.
func codeKinds() map[chroma.TokenType]document.CodeKind {
	return map[chroma.TokenType]document.CodeKind{ //nolint:exhaustive // chroma's types stand under parents; one left out is its parent's kind
		chroma.Keyword:         document.CodeKeyword,
		chroma.KeywordConstant: document.CodeNumber,
		chroma.KeywordType:     document.CodeType,
		chroma.NameClass:       document.CodeType,
		chroma.NameConstant:    document.CodeNumber,
		chroma.NameBuiltin:     document.CodeBuiltin,
		chroma.NameFunction:    document.CodeFunction,
		// a key of data, as YAML's
		chroma.NameTag:       document.CodeFunction,
		chroma.NameVariable:  document.CodeVariable,
		chroma.LiteralString: document.CodeString,
		// a date written into data, as YAML's, is text written in as a string is
		chroma.LiteralDate:   document.CodeString,
		chroma.LiteralNumber: document.CodeNumber,
		chroma.Operator:      document.CodeOperator,
		// an operator written as a word, as Python's and, reads among the words round it
		chroma.OperatorWord:    document.CodePlain,
		chroma.Punctuation:     document.CodePunctuation,
		chroma.Comment:         document.CodeComment,
		chroma.GenericInserted: document.CodeInserted,
		chroma.GenericDeleted:  document.CodeDeleted,
		// a diff's diff, index and @@ lines say where a change stands, not what it is, and read muted as a comment does;
		// chroma reads its --- and +++ lines as a line removed and one added
		chroma.GenericHeading:    document.CodeComment,
		chroma.GenericSubheading: document.CodeComment,
	}
}
