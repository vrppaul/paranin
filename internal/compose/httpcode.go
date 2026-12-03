package compose

import (
	"fmt"
	"strings"

	"github.com/alecthomas/chroma/v2"
)

// The language a post's author writes an HTTP message in, and the header that names the type of its body
const (
	httpLanguage      = "http"
	contentTypeHeader = "content-type"
)

// What ends a message's head, a blank line, as the lines of a message end: by a line feed, or by a carriage return
// and a line feed
const (
	lineFeedBlank       = "\n\n"
	carriageReturnBlank = "\r\n\r\n"
)

// What a header's value holds after the type of its body: parameters, after a semicolon
const mimeParameterMark = ";"

// bodyLanguages are the languages a message's body is split in, by the MIME type its Content-Type header names; a
// type not here leaves the body plain.
func bodyLanguages() map[string]string {
	return map[string]string{"application/json": jsonLanguage}
}

// The rules of an HTTP message's head, in the order they are tried at each place: a request's line, a status line, a
// header, a line's end, and any other words
const (
	httpRequestPattern = `^([A-Z]+)( +)(\S+)( +)(HTTP/[\d.]+)`
	httpStatusPattern  = `^(HTTP/[\d.]+)( +)(\d{3})( *)([^\r\n]*)`
	httpHeaderPattern  = `^([^\s:][^:\r\n]*)(:)( *)([^\r\n]*)`
	httpLineEndPattern = `\r?\n`
	httpRestPattern    = `[^\r\n]+`
)

// httpLexing splits an HTTP message: its head by a lexer of ours, its body by the language its Content-Type names.
type httpLexing struct {
	head *chroma.RegexLexer
}

// newHTTPLexing is the way an HTTP message is split, its head's lexer built once.
func newHTTPLexing() httpLexing {
	return httpLexing{head: chroma.MustNewLexer(
		&chroma.Config{
			Name: httpLanguage, Aliases: nil, Filenames: nil, AliasFilenames: nil, MimeTypes: nil, CaseInsensitive: false,
			DotAll: false, NotMultiline: false, EnsureNL: false, Priority: 0, Analyse: nil,
		},
		httpHeadRules,
	)}
}

// httpHeadRules are the rules of the lexer of a message's head: a request's method and version as keywords, its path
// as text; a status line's version as a keyword, its code as a number, its reason as text; a header's name as a
// function's name is, as a key of data, and its value as a string.
func httpHeadRules() chroma.Rules {
	return chroma.Rules{
		rootState: {
			{Pattern: httpRequestPattern, Type: chroma.ByGroups(chroma.Keyword, chroma.Text, chroma.Text, chroma.Text, chroma.Keyword), Mutator: nil},
			{Pattern: httpStatusPattern, Type: chroma.ByGroups(chroma.Keyword, chroma.Text, chroma.LiteralNumber, chroma.Text, chroma.Text), Mutator: nil},
			{Pattern: httpHeaderPattern, Type: chroma.ByGroups(chroma.NameFunction, chroma.Punctuation, chroma.Text, chroma.LiteralString), Mutator: nil},
			{Pattern: httpLineEndPattern, Type: chroma.Text, Mutator: nil},
			{Pattern: httpRestPattern, Type: chroma.Text, Mutator: nil},
		},
	}
}

// tokens implements languageLexing: the head's tokens, then the body's, in the language the head's Content-Type names
// among the languages, or plain where it names none the languages hold.
func (lexing httpLexing) tokens(text string, languages []lexedLanguage) ([]chroma.Token, error) {
	head, body := splitAtBlankLine(text)
	iterator, err := lexing.head.Tokenise(nil, head)
	if err != nil {
		return nil, fmt.Errorf("lex the head of an http message: %w", err)
	}
	tokens := iterator.Tokens()
	if body == "" {
		return tokens, nil
	}
	if bodyTokens, isSplit := lexedTokens(languages, body, bodyLanguages()[contentTypeOf(head)]); isSplit {
		return append(tokens, bodyTokens...), nil
	}
	return append(tokens, chroma.Token{Type: chroma.Text, Value: body}), nil
}

// splitAtBlankLine parts a message into its head, the blank line that ends it with it, and its body.
func splitAtBlankLine(text string) (string, string) {
	end := len(text)
	for _, blank := range []string{lineFeedBlank, carriageReturnBlank} {
		if at := strings.Index(text, blank); at >= 0 && at+len(blank) < end {
			end = at + len(blank)
		}
	}
	return text[:end], text[end:]
}

// contentTypeOf is the MIME type a head's Content-Type header names, in small letters, its parameters left out; none
// where the head has no such header.
func contentTypeOf(head string) string {
	for line := range strings.Lines(head) {
		name, value, isHeader := strings.Cut(line, ":")
		if isHeader && strings.EqualFold(strings.TrimSpace(name), contentTypeHeader) {
			mime, _, _ := strings.Cut(value, mimeParameterMark)
			return strings.ToLower(strings.TrimSpace(mime))
		}
	}
	return ""
}
