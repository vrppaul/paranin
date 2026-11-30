package main

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

// wholeWordLetters is the fewest letters a word of a name may have and still be a word: `row`, `end`, `key`.
const wholeWordLetters = 3

// underscore separates the words of a name written with underscores.
const underscore = "_"

// plural is the small s that makes an initialism plural: `IDs`, `URLs`.
const plural = "s"

const (
	cutWordMessage   = "%q is not a whole word (in %q): name what it holds"
	mixedCaseMessage = "%q spells an initialism in mixed case: write %q"
)

const wholeNamesDescription = `refuse a name that is not made of whole words

Every name the code declares is read, in the order the files hold them: the package, variables, constants,
parameters, results, receivers, fields, types, type parameters, functions, labels, the names given to
imports and the name a type switch binds. A name is split into its words (rowIndex: row, Index;
HTTPServer: HTTP, Server; userIDs: user, IDs), and each word must have three letters or more, digits not
counted, and not be an abbreviation, in the singular or the plural (seg, segs, cfg). A few short words are
kept: alone, those of D11; inside a longer name, also the small words of English. An initialism is a word,
written as Go writes it: in capitals, or in small letters where a name or a part of it starts (ID, userID,
idList, Example_url; URLs; ETag; HTTP2Server), and refused in mixed case (userId, Urls, Http2Server). One of
two letters stands alone only as "id" (D14). A method of a type that implements an interface asking for it
keeps the name the interface gives it (RemoteAddr of a net.Conn): the interface's own name is read where it
is declared.`

// nameRule holds the tables the rule reads a word against, each keyed in lower case.
type nameRule struct {
	// keptNames are the short words that may stand as a name alone.
	keptNames map[string]bool
	// keptWords are the short words that may stand inside a longer name.
	keptWords map[string]bool
	// abbreviations are words cut short, refused whatever their length.
	abbreviations map[string]bool
	// englishWords are English words that an abbreviation's plural would be mistaken for.
	englishWords map[string]bool
	// spellings are the initialisms and names of things, each as Go and its owner write it.
	spellings map[string]string
	// mixedSpellings are the spellings with small letters in them, which a split at capitals would break.
	mixedSpellings []string
}

// verdict is what the rule finds of one word of a name.
type verdict int

const (
	// whole is a word that says what it means.
	whole verdict = iota
	// cut is a word too short, or an abbreviation.
	cut
	// mixedCase is an initialism written neither as Go writes it nor in small letters at the start.
	mixedCase
)

func wholeNamesAnalyzer() *analysis.Analyzer {
	rule := nameRule{
		keptNames:      setOf(keptShortNames()),
		keptWords:      setOf(slices.Concat(keptShortNames(), smallWords())),
		abbreviations:  setOf(refusedAbbreviations()),
		englishWords:   setOf(wordsLikeAbbreviations()),
		spellings:      spellingsByLowerCase(slices.Concat(goInitialisms(), projectInitialisms())),
		mixedSpellings: mixedSpellingsOf(projectInitialisms()),
	}
	return &analysis.Analyzer{
		Name: "wholenames",
		Doc:  wholeNamesDescription,
		Run:  func(pass *analysis.Pass) (any, error) { return runWholeNames(pass, rule) },
	}
}

// keptShortNames returns the names shorter than a word that are kept (docs/FOUNDATION.md §6.1, D11). "err" and "ctx"
// stand in for "error" and "context", which the language has taken.
func keptShortNames() []string {
	return []string{"err", "ctx", "id", "ok", "to", "at", "of", "on", "by", "is", "as"}
}

// smallWords returns the short English words that read as words inside a longer name: `oneOfAKind`, `inOrder`.
func smallWords() []string {
	return []string{"a", "an", "in", "or", "if", "no", "up", "do", "go"}
}

// goInitialisms returns the initialisms staticcheck's ST1003 knows by default, copied whole (its check is off, as this
// rule holds names whole): golangci-lint v2.15.0 carries them.
func goInitialisms() []string {
	return []string{
		"ACL", "AMQP", "API", "ASCII", "CPU", "CSS", "DB", "DNS", "EOF", "GID", "GUID", "HTML", "HTTP", "HTTPS",
		"ID", "IP", "JSON", "QPS", "RAM", "RPC", "RTP", "SIP", "SLA", "SMTP", "SQL", "SSH", "TCP", "TLS", "TS",
		"TTL", "UDP", "UI", "UID", "URI", "URL", "UTF8", "UUID", "VM", "XML", "XMPP", "XSRF", "XSS",
	}
}

// projectInitialisms returns this project's own: its trade's initialisms; the standard library's names for hashes, a
// certificate format, a signature scheme and an encoding (crypto/md5, crypto/sha256, crypto/x509, crypto/ed25519,
// unicode/utf16), SHA standing for each length (SHA256); and the names of things as their owners spell them (D14).
func projectInitialisms() []string {
	return []string{
		"CLI", "CSP", "CV", "IO", "MD5", "OS", "OSC", "PDF", "PNG", "PTY", "SHA", "SVG", "TUI", "UTF16", "X509",
		"Ed25519", "ETag", "IPv4", "IPv6", "OAuth",
	}
}

// wordsLikeAbbreviations returns English words that look like an abbreviation's plural: `lens` is no `len`.
func wordsLikeAbbreviations() []string {
	return []string{"lens", "curs"}
}

// refusedAbbreviations returns the abbreviations long enough to pass for a word, in the singular, and the plurals of
// kept short names, which no English word excuses.
func refusedAbbreviations() []string {
	return []string{
		"errs", "ctxs",
		"addr", "arg", "arr", "attr", "btn", "buf", "calc", "cfg", "cmd", "cnt", "col", "conf", "conn", "ctrl", "cur",
		"curr", "dec", "def", "desc", "dict", "dir", "doc", "dst", "elem", "env", "fmt", "fsys", "idx",
		"impl", "lbl", "len", "loc", "lst", "mgr", "msg", "num", "obj", "opt", "para", "param", "pkg", "pos",
		"prev", "proj", "ptr", "rec", "ref", "req", "res", "resp", "seg", "sep", "seq", "src", "srv", "str",
		"svc", "tmp", "tpl", "tmpl", "util", "val",
	}
}

// mixedSpellingsOf returns the spellings with a small letter in them.
func mixedSpellingsOf(spellings []string) []string {
	return slices.DeleteFunc(slices.Clone(spellings), func(spelling string) bool { return strings.ToUpper(spelling) == spelling })
}

func setOf(words []string) map[string]bool {
	set := make(map[string]bool, len(words))
	for _, word := range words {
		set[word] = true
	}
	return set
}

func spellingsByLowerCase(spellings []string) map[string]string {
	byLowerCase := make(map[string]string, len(spellings))
	for _, spelling := range spellings {
		byLowerCase[strings.ToLower(spelling)] = spelling
	}
	return byLowerCase
}

func runWholeNames(pass *analysis.Pass, rule nameRule) (any, error) {
	interfaces := interfacesInScope(pass.Pkg)
	for _, file := range writtenFiles(pass) {
		ast.Inspect(file, func(node ast.Node) bool { return visitForNames(pass, rule, interfaces, node) })
	}
	return nil, nil
}

func visitForNames(pass *analysis.Pass, rule nameRule, interfaces []*types.Interface, node ast.Node) bool {
	switch typed := node.(type) {
	case *ast.File:
		reportName(pass, rule, typed.Name)
	case *ast.Ident:
		if declared := pass.TypesInfo.Defs[typed]; declared != nil && !isAskedFor(declared, interfaces) {
			reportName(pass, rule, typed)
		}
	case *ast.TypeSwitchStmt:
		reportSwitchedName(pass, rule, typed)
	}
	return true
}

// reportSwitchedName reports the name a type switch binds, which the type checker records in each case and never as a
// definition.
func reportSwitchedName(pass *analysis.Pass, rule nameRule, statement *ast.TypeSwitchStmt) {
	assignment, isAssignment := statement.Assign.(*ast.AssignStmt)
	if !isAssignment {
		return
	}
	for _, target := range assignment.Lhs {
		if identifier, isIdentifier := target.(*ast.Ident); isIdentifier {
			reportName(pass, rule, identifier)
		}
	}
}

// reportName reports the first word of a name that is not whole. A one-word name is read against the names kept alone;
// a word in a longer name against the words kept there.
func reportName(pass *analysis.Pass, rule nameRule, identifier *ast.Ident) {
	words := wordsOf(identifier.Name, rule.mixedSpellings)
	alone := len(words) == 1
	for _, word := range words {
		switch judgeWord(rule, word, alone) {
		case whole:
		case cut:
			pass.Reportf(identifier.Pos(), cutWordMessage, word, identifier.Name)
			return
		case mixedCase:
			pass.Reportf(identifier.Pos(), mixedCaseMessage, identifier.Name, spellingOf(rule, word))
			return
		}
	}
}

// judgeWord judges one word, in this order: an English word, an abbreviation (singular or plural), an initialism
// spelled as Go spells it (alone only if kept), a kept word, then its letters.
func judgeWord(rule nameRule, word string, alone bool) verdict {
	lower := strings.ToLower(word)
	singular := strings.TrimSuffix(lower, plural)
	kept := rule.keptWords
	if alone {
		kept = rule.keptNames
	}
	switch {
	case rule.englishWords[lower]:
		return whole
	case rule.abbreviations[lower] || rule.abbreviations[singular]:
		return cut
	case spellingOf(rule, word) != "":
		return judgeInitialism(rule, word, alone)
	case kept[lower]:
		return whole
	case letterCount(word) < wholeWordLetters:
		return cut
	default:
		return whole
	}
}

// judgeInitialism holds an initialism to Go's spelling, or to small letters where a camel-cased name or part of it
// starts; one shorter than a word, standing alone, must be a kept name.
func judgeInitialism(rule nameRule, word string, alone bool) verdict {
	singular := strings.ToLower(word)
	if _, isSpelling := rule.spellings[singular]; !isSpelling {
		singular = strings.TrimSuffix(singular, plural)
	}
	if alone && letterCount(singular) < wholeWordLetters && !rule.keptNames[singular] {
		return cut
	}
	if word == spellingOf(rule, word) || word == strings.ToLower(word) {
		return whole
	}
	return mixedCase
}

// letterCount counts the letters of a word, not its digits: `p99` has one.
func letterCount(word string) int {
	count := 0
	for _, letter := range word {
		if unicode.IsLetter(letter) {
			count++
		}
	}
	return count
}

// spellingOf returns how Go writes an initialism, plural or not, with its digits (HTTP2), or "" if the word is none. A
// spelling with digits of its own (UTF8, MD5) is found whole, before its digits are split off.
func spellingOf(rule nameRule, word string) string {
	lower := strings.ToLower(word)
	if spelling, isInitialism := rule.spellings[lower]; isInitialism {
		return spelling
	}
	if spelling, isInitialism := rule.spellings[strings.TrimSuffix(lower, plural)]; isInitialism {
		return spelling + plural
	}
	letters := strings.TrimRightFunc(lower, unicode.IsDigit)
	if spelling, isInitialism := rule.spellings[letters]; isInitialism {
		return spelling + strings.TrimPrefix(lower, letters)
	}
	return ""
}

// wordsOf splits a name into words at an underscore; where a capital follows a small letter or a digit; before the
// last capital of a run that a small letter follows (HTTPServer: HTTP, Server), except a plural's small s (userIDs:
// user, IDs); and round a mixed spelling, kept whole (ETagValue: ETag, Value). A digit stays with the word before it
// and counts as no letter of it.
func wordsOf(name string, mixedSpellings []string) []string {
	words := []string{}
	for part := range strings.SplitSeq(name, underscore) {
		letters := []rune(part)
		for len(letters) > 0 {
			length := wordLength(letters, mixedSpellings)
			words = append(words, string(letters[:length]))
			letters = letters[length:]
		}
	}
	return words
}

// wordLength returns how many letters the word at the start of letters holds.
func wordLength(letters []rune, mixedSpellings []string) int {
	for _, spelling := range mixedSpellings {
		if length := spelledLength(letters, spelling); length > 0 {
			return length
		}
	}
	for position := 1; position < len(letters); position++ {
		if startsWord(letters, position) {
			return position
		}
	}
	return len(letters)
}

// spelledLength returns how many letters a mixed spelling takes at the start of letters, with a plural's small s
// (staticETags); 0 if letters do not open with it, or it runs on into a longer word.
func spelledLength(letters []rune, spelling string) int {
	length := utf8.RuneCountInString(spelling)
	switch {
	case len(letters) < length || string(letters[:length]) != spelling:
		return 0
	case len(letters) == length || !unicode.IsLower(letters[length]):
		return length
	case isPluralEnding(letters, length):
		return length + 1
	default:
		return 0
	}
}

// startsWord reports whether the letter at the position, not the first of its word, begins a new word.
func startsWord(letters []rune, position int) bool {
	if !unicode.IsUpper(letters[position]) {
		return false
	}
	if !unicode.IsUpper(letters[position-1]) {
		return true
	}
	next := position + 1
	return next < len(letters) && unicode.IsLower(letters[next]) && !isPluralEnding(letters, next)
}

// isPluralEnding reports whether the letter is a plural's small s, the last letter of its word.
func isPluralEnding(letters []rune, position int) bool {
	ending := position + 1
	return string(letters[position]) == plural && (ending == len(letters) || !unicode.IsLower(letters[ending]))
}
