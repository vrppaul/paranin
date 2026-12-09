package content

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Fault is one thing wrong with the content: in a file, at a field of it, its path from the file's root as the YAML
// writes it, and the line the field is written on, or at a line of a post's body. A line counts from the file's first,
// as an editor does; nought is none.
type Fault struct {
	File  string
	Field string
	Line  int
	Kind  FaultKind
	// Problem says what is wrong to whoever edits the content; what acts on a fault reads its kind
	Problem string
}

// FaultKind is what is wrong, one kind for each thing that can be, whatever words a fault says it in.
type FaultKind string

// The kinds of fault
const (
	FaultUnreadable            FaultKind = "unreadable"              // a file or a folder that cannot be read
	FaultNotYAML               FaultKind = "not-yaml"                // a file or a block's body that read as no YAML
	FaultMisshapen             FaultKind = "misshapen"               // a key no field takes, or a value of the wrong shape
	FaultEmpty                 FaultKind = "empty"                   // nothing where something must stand
	FaultNotOneLine            FaultKind = "not-one-line"            // a value of more lines than one, or of none
	FaultNamedTwice            FaultKind = "named-twice"             // a name, a number or a key given where it is given already
	FaultRepeatsLanguage       FaultKind = "repeats-language"        // a stack name that is the project's language already
	FaultNamesNothing          FaultKind = "names-nothing"           // a name of nothing there is: a skill, a post, a widget's code, a chart's part
	FaultNoneOfTheChoices      FaultKind = "none-of-the-choices"     // a value none of those its field takes
	FaultNotAnAddress          FaultKind = "not-an-address"          // a link or an address that leads nowhere it can
	FaultNotSecure             FaultKind = "not-secure"              // a web address of no https
	FaultTrailingSlash         FaultKind = "trailing-slash"          // the site's address ending in a slash
	FaultNotAMail              FaultKind = "not-a-mail"              // no bare mail address
	FaultNotAHost              FaultKind = "not-a-host"              // the ssh host that is no domain alone
	FaultNotATagAuthority      FaultKind = "not-a-tag-authority"     // the tag authority of no form RFC 4151's the site takes
	FaultNotInHeadline         FaultKind = "not-in-headline"         // a link's words the headline does not hold
	FaultTwiceInHeadline       FaultKind = "twice-in-headline"       // a link's words the headline holds more than once
	FaultHeadlineOverlap       FaultKind = "headline-overlap"        // two links' words sharing words of the headline
	FaultNotAMonth             FaultKind = "not-a-month"             // a month that reads as none
	FaultNotADay               FaultKind = "not-a-day"               // a day that reads as none
	FaultNotAMoment            FaultKind = "not-a-moment"            // a moment that reads as none
	FaultTooEarly              FaultKind = "too-early"               // a day or a month before the one it follows
	FaultTooLate               FaultKind = "too-late"                // a revision's day no earlier than the version after it
	FaultNotASlug              FaultKind = "not-a-slug"              // a slug or a tag of other letters than a slug's
	FaultNumberName            FaultKind = "number-name"             // a name of digits alone, which an address reads as a number
	FaultNotPositive           FaultKind = "not-positive"            // a number not above nought
	FaultNotAboveMin           FaultKind = "not-above-min"           // the salary's soft maximum not above its minimum
	FaultTooNarrow             FaultKind = "too-narrow"              // the salary's range too narrow for its brackets
	FaultUnknownWord           FaultKind = "unknown-word"            // a word a catalogue holds and the site has not
	FaultNotText               FaultKind = "not-text"                // a word of the site written as no text
	FaultNotACount             FaultKind = "not-a-count"             // a count written as no forms of a number
	FaultStrayForm             FaultKind = "stray-form"              // a form of a count the language never gives a whole number
	FaultNotTheMonths          FaultKind = "not-the-months"          // the months' names that are no list of twelve
	FaultUnknownLanguage       FaultKind = "unknown-language"        // a catalogue's language BCP 47 does not know
	FaultPlaceCount            FaultKind = "place-count"             // a phrase whose places its values do not fill
	FaultActedOnCharacter      FaultKind = "acted-on-character"      // a character a reader acts on rather than shows
	FaultStrayFile             FaultKind = "stray-file"              // a file or a folder where its folder holds none of its kind
	FaultNoWords               FaultKind = "no-words"                // a text in a language the site has no words for
	FaultInOtherSeries         FaultKind = "in-other-series"         // a post that is a part of another series already
	FaultNoOriginal            FaultKind = "no-original"             // a translation or a revision of a text there is not
	FaultTranslatedIntoEnglish FaultKind = "translated-into-english" // a series translated into its own language
	FaultNoFrontMatter         FaultKind = "no-front-matter"         // a post that opens with no front matter
	FaultUnclosedFrontMatter   FaultKind = "unclosed-front-matter"   // a post's front matter no line closes
	FaultUnpairedTermMark      FaultKind = "unpaired-term-mark"      // a term's mark that pairs with no other
	FaultRawHTML               FaultKind = "raw-html"                // raw HTML in a post
	FaultTitleLevel            FaultKind = "title-level"             // a heading of the title's level
	FaultSkippedLevel          FaultKind = "skipped-level"           // a heading that skips a level
	FaultMisplacedBlock        FaultKind = "misplaced-block"         // a heading, a widget, a diagram, a chart, a card, a fold, a picture or a pause where it may not stand
	FaultMisplacedCitation     FaultKind = "misplaced-citation"      // a footnote cited where no note stands beside it
	FaultNotAWidgetName        FaultKind = "not-a-widget-name"       // a widget's name that names no component
	FaultNotAMapping           FaultKind = "not-a-mapping"           // a block's body that is no one mapping
	FaultUnknownDiagram        FaultKind = "unknown-diagram"         // a mermaid block of no kind the site draws: no sequenceDiagram, no flowchart LR
	FaultUnknownDiagramLine    FaultKind = "unknown-diagram-line"    // a line of a diagram or a chart of no form the site draws
	FaultNotAChain             FaultKind = "not-a-chain"             // a chart's edge that is no step of its chain: to the next part, to itself, or the one return from the last to the first
	FaultOtherArrow            FaultKind = "other-arrow"             // a diagram's message drawn by an arrow other than ->>
	FaultMermaidCharacter      FaultKind = "mermaid-character"       // a character of a diagram's line mermaid reads as a mark, not a word
	FaultMermaidKeyword        FaultKind = "mermaid-keyword"         // an id of a diagram or a chart mermaid reads as a word of its own
	FaultInBox                 FaultKind = "in-box"                  // a line inside a diagram's box that declares no participant: a message, a title, an alt text, another box
	FaultUnmatchedBox          FaultKind = "unmatched-box"           // a diagram's box no end closes, or an end that closes no box
	FaultNoComparison          FaultKind = "no-comparison"           // a compare block not followed by the table of its variants
	FaultNoAlt                 FaultKind = "no-alt"                  // a picture, a widget, a diagram, a chart, a card or a comparison with no alt text
	FaultMarkInAlt             FaultKind = "mark-in-alt"             // alt text holding a mark
	FaultAnchor                FaultKind = "anchor"                  // an anchor or an alias in a block's body
	FaultYAMLTag               FaultKind = "yaml-tag"                // a tag of its own in a block's body
	FaultKeyNotText            FaultKind = "key-not-text"            // a key of a block's body that is no text
	FaultInexactNumber         FaultKind = "inexact-number"          // a number of a widget's props the page reads no exact value of
	FaultUncited               FaultKind = "uncited"                 // a footnote no reference cites
	FaultUnanswered            FaultKind = "unanswered"              // a reference that cites no footnote
	FaultNotOneParagraph       FaultKind = "not-one-paragraph"       // a footnote of more than one paragraph
	FaultUnknownNode           FaultKind = "unknown-node"            // a node of Markdown no face draws
	FaultUnservedType          FaultKind = "unserved-type"           // a file of no type the site serves it as
	FaultBadFileName           FaultKind = "bad-file-name"           // a file of no name its folder takes
	FaultNotPlainFile          FaultKind = "not-plain-file"          // a picture that is no plain file
	FaultTooLarge              FaultKind = "too-large"               // a file larger than it may be
	FaultNotAPicture           FaultKind = "not-a-picture"           // a picture that does not read as one of its type
	FaultExtraCells            FaultKind = "extra-cells"             // a table's row of more cells than its header
	FaultHardBreak             FaultKind = "hard-break"              // a line broken hard
	FaultOwnAddress            FaultKind = "own-address"             // a link to the site written with its own address
	FaultLinkTitle             FaultKind = "link-title"              // a link's title, which no face shows
	FaultIdleMark              FaultKind = "idle-mark"               // a mark that changes nothing: an auxiliary project's in the CV, a closed status's work or month, a diagram's %% before no line it marks, releases of a post no series about a project holds
	FaultNotASource            FaultKind = "not-a-source"            // a translation's source that names no text of its original
	FaultStale                 FaultKind = "stale"                   // a translation made from an older text than its original's
	FaultLaterPost             FaultKind = "later-post"              // a link to a post that comes out after the post linking it
	FaultNoPage                FaultKind = "no-page"                 // a link inside the site to no page it serves, or a series about a project with no page
	FaultNoSection             FaultKind = "no-section"              // a link to a section its page has not
	FaultRefusedProps          FaultKind = "refused-props"           // a widget's props its schema refuses
)

// The quotes strconv writes a character and a string between
const (
	characterQuote = "'"
	stringQuote    = `"`
)

// How many bytes utf8 reads for a byte of no character, which it decodes as the replacement character: the
// replacement character itself takes three
const byteOfNoCharacter = 1

// String writes a fault as a person reads it, on a line of its own: the file, the field or the line as a compiler
// writes one, so an editor opens the file there, and what is wrong.
func (fault Fault) String() string {
	switch {
	case fault.Line > 0 && fault.Field != "":
		return escaped(fmt.Sprintf("%s:%d: %s %s", fault.File, fault.Line, fault.Field, fault.Problem))
	case fault.Line > 0:
		return escaped(fmt.Sprintf("%s:%d: %s", fault.File, fault.Line, fault.Problem))
	case fault.Field == "":
		return escaped(fmt.Sprintf("%s: %s", fault.File, fault.Problem))
	default:
		return escaped(fmt.Sprintf("%s: %s %s", fault.File, fault.Field, fault.Problem))
	}
}

// escaped writes a fault's line with every character a reader acts on, and every byte of no character, as %q writes
// it, and the rest as it is: a key and the decoder's words come from the file, and reach a terminal.
func escaped(line string) string {
	var written strings.Builder
	for remaining := line; remaining != ""; {
		character, width := utf8.DecodeRuneInString(remaining)
		switch {
		case character == utf8.RuneError && width == byteOfNoCharacter:
			written.WriteString(strings.Trim(strconv.Quote(remaining[:width]), stringQuote))
		case ActedOn(character):
			written.WriteString(strings.Trim(strconv.QuoteRune(character), characterQuote))
		default:
			written.WriteRune(character)
		}
		remaining = remaining[width:]
	}
	return written.String()
}

// Faults are every fault a load found. As an error it lists them, one a line.
type Faults []Fault

func (faults Faults) Error() string {
	lines := make([]string, 0, len(faults))
	for _, fault := range faults {
		lines = append(lines, fault.String())
	}
	return strings.Join(lines, "\n")
}
