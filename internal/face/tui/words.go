package tui

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
	"github.com/vrppaul/paranin/internal/routes"
)

// What parts words and lines
const (
	space      = " "
	spaceWidth = 1
	lineEnd    = "\n"
)

// The digits raised, from nought to nine, and the digit a number's digits count from
const (
	raisedDigits = "⁰¹²³⁴⁵⁶⁷⁸⁹"
	firstDigit   = '0'
)

// kind is what a piece of text is to its reader; the paint decides how each kind looks.
type kind int

const (
	// kindText is what a reader reads
	kindText kind = iota
	// kindMuted stands beside the text and says less
	kindMuted
	// kindFaint may be passed over: a mark, a gap still to fill
	kindFaint
	// kindStrong is a title
	kindStrong
	// kindCode is a command a reader types or copies
	kindCode
	// kindCursor is the site's cursor after the head's title
	kindCursor
	// kindName is the author's name, its colours going from the accent to the host's along it
	kindName
	// kindHeading is a tab's title over its page, which the paint draws as it draws the name, a kind of its own since
	// it is not the name
	kindHeading
	// kindLabel names what follows it in the brief
	kindLabel
	// kindMailbox is the mailbox of an address, before its at
	kindMailbox
	// kindHost is the site's host where the address names it
	kindHost
	// kindCurrent is what still goes on: the role still held on the first screen's career's line, and the site's word
	// for the present there; and the career's bar beside that role on the experience
	kindCurrent
	// kindPast is a role that ended, on the first screen's career's line, and the career's bar beside it on the
	// experience
	kindPast
	// kindOwner is whom a repository belongs to, before its name
	kindOwner
	// kindRepository is a repository's name, after its owner
	kindRepository
	// kindPrompt is the mark before a command a reader may run, as a shell's prompt ends in
	kindPrompt
	// kindEmphasis is text a post stresses, as a voice would
	kindEmphasis
	// kindChosen is the one chosen of a few ways to show a thing, as the grouping the blog's list is shown in
	kindChosen
	// kindQuietLine is a line that parts or holds a page's parts without drawing the eye: the rule over a post's
	// sources, the frame round its code
	kindQuietLine
	// kindOff is the frame of a pane that leads nowhere
	kindOff
	// kindQuoteBar is the bar beside the lines a post quotes
	kindQuoteBar
	// kindLookMark is a mark beside words that says where to look: the bar before the heading of a post's Outline the
	// reader is reading, their place in the post, and the arrow before the way from an older version to the newer
	kindLookMark
	// kindLiveMark is the dot in a widget's edge that says it runs
	kindLiveMark
	// kindStatusOpen is the dot before the author's status while he is open to offers, and kindStatusClosed the ring
	// before it while he is not looking
	kindStatusOpen
	kindStatusClosed
	// kindButton is the primary button's words, padded, which stand on the accent as the page's primary button
	kindButton
	// kindQuietButton is a quiet button's words, padded, on the quiet ground, as the form's Skip and Close; and
	// kindWaitingButton the form's Next while it waits for an answer, faint on that ground (DESIGN.md, The TUI)
	kindQuietButton
	kindWaitingButton
	// kindAskedMark is the mark before a question the form asks and before the line its answer is typed on
	kindAskedMark
	// kindDoneMark is the tick before a thing done: a question answered, a letter sent, and a card's, before a signature
	// that holds and a payment let go
	kindDoneMark
	// kindError is words that say what went wrong and what to do: a problem of an answer, a letter not sent; and the
	// cross a card shows before a signature that fails and a payment stopped
	kindError
	// kindSuggestion is the address the form offers in place of one that looks mistyped, which the reader takes
	kindSuggestion
	// kindFoldMark is the mark of the line a role's description folds under, where a point has its dash
	kindFoldMark
	// kindFilter is the technology the experience is filtered by beside a role, and kindFilterStrong where the head
	// puts it forward, bold as the head's names are
	kindFilter
	kindFilterStrong
	// kindFilteredOut is a role a view of the experience leaves out, every word of it
	kindFilteredOut
	// kindDiagramAccent is a diagram's marks the eye goes to: the box of the participant that is ours and a message's
	// arrow new in its picture; and kindDiagramNewLabel a new message's label, small text in the accent's colour
	kindDiagramAccent
	kindDiagramNewLabel
	// kindDiagramRefused is the arrow and the label of a refused message, in the error's colour
	kindDiagramRefused
	// kindCodeKeyword to kindCodeDeleted are the kinds of word in a post's code that stand in colours of their own
	// (document.CodeKind); a comment, punctuation and any other word read as muted, faint and text
	kindCodeKeyword
	kindCodeString
	kindCodeNumber
	kindCodeFunction
	kindCodeType
	kindCodeBuiltin
	kindCodeOperator
	kindCodeVariable
	kindCodeInserted
	kindCodeDeleted
)

// run is a piece of text of one kind: highlighted where it is a result worth seeing first, leading to an address
// where it is a link, and carrying the value y copies from its line where it is part of a fact's value or a link;
// and, for a kind painted in several colours, its tone: which of them it takes, going along the name's gradient; and
// where it is a note's number citing the note, the note's number, by which a post's source stands beside the line that
// cites it; and what the link it is part of does on Enter, the spaces between the link's words too, where the keys
// stand on it on a tab that walks its links, none on any other run, and what part of that link it is; and whether it
// opens its line going on the link the line before ends in, a line breaking that link's words.
type run struct {
	text        string
	kind        kind
	highlighted bool
	address     string
	copied      string
	tone        int
	cites       int
	action      linkAction
	linkPart    linkPart
	goesOnLink  bool
}

// linkPart is what a run of a link is to it, which says how the paint marks it.
type linkPart int

const (
	// notLink is a run of no link a key goes to
	notLink linkPart = iota
	// linkWord is a word of the link, or a space between two, underlined where the keys stand on it
	linkWord
	// textLinkWord is a word of a link in a post's text, underlined always, as the page's Link
	textLinkWord
	// linkGround is room the link takes beside its words, as the inside of an image block's frame: on the panel's
	// ground where the keys stand on it, and never underlined
	linkGround
)

// isWord is whether a run of the part is one of its link's words, which the keys standing on the link underline.
func (part linkPart) isWord() bool {
	switch part {
	case linkWord, textLinkWord:
		return true
	case notLink, linkGround:
		return false
	}
	return false
}

// The note a run that cites none names, since a note's number counts from one
const noCitation = 0

// plainRun is a text of a kind, as one run with no mark of its own.
func plainRun(text string, shown kind) run {
	return run{text: text, kind: shown, highlighted: false, address: "", copied: "", tone: 0, cites: noCitation, action: nil, linkPart: notLink, goesOnLink: false}
}

// linkRun is a text of a kind as one run of a link's words that does an action where the keys stand on it, none where
// the action is none.
func linkRun(text string, shown kind, action linkAction) run {
	linked := plainRun(text, shown)
	linked.action, linked.linkPart = action, linkWord
	return linked
}

// isLink is whether a run is part of a link a key goes to, which Enter follows.
func (piece run) isLink() bool {
	return piece.action != nil
}

// line is one line of a tab, the runs it is made of; every line a layout makes opens with its indent.
type line []run

// word is text no line breaks inside: its runs, and the space between it and the word before.
type word struct {
	runs        []run
	spaceBefore wordSpace
}

// wordSpace is the space between two words, one column wide: of the text's kind but inside words shown as one, as a
// filter chosen, reversed whole, which may break at its spaces; highlighted where it lay in a highlight; doing what
// the link it lay in does, none outside a link, and what part of the link it is; and whether it lies inside a part,
// where a line breaks only when the part is wider than the line.
type wordSpace struct {
	kind        kind
	highlighted bool
	action      linkAction
	linkPart    linkPart
	inPart      bool
}

// textSpace is the space between two words that lay in no mark and no link.
func textSpace() wordSpace {
	return wordSpace{kind: kindText, highlighted: false, action: nil, linkPart: notLink, inPart: false}
}

// run is the space laid on a line.
func (gap wordSpace) run() run {
	laid := linkRun(space, gap.kind, gap.action)
	laid.highlighted, laid.linkPart = gap.highlighted, gap.linkPart
	return laid
}

// words are the words of spans read as a kind of text: marks become runs of their own kind, a link carries its
// address and, to a page of the site, the page, and a command stays one word, its spaces and all, so it never breaks.
func (layout layout) words(spans []document.Span, base kind) []word {
	return layout.formWords(spans, plainRun("", base))
}

// valueWords are the words of a fact's value, read as text, each run carrying the value they read as, which y
// copies from any line of them.
func (layout layout) valueWords(value []document.Span) []word {
	form := plainRun("", kindText)
	form.copied = document.PlainText(value)
	return layout.formWords(value, form)
}

// formWords are the words of spans read in the form a run gives them.
func (layout layout) formWords(spans []document.Span, form run) []word {
	reader := wordReader{site: layout.site, place: layout.place, words: []word{}, current: word{runs: nil, spaceBefore: textSpace()}}
	reader.read(spans, form)
	return reader.done()
}

// textWords are the words of a text with no marks, all of one kind: a place, a tag, a period.
func textWords(text string, base kind) []word {
	words := []word{}
	for written := range strings.FieldsSeq(text) {
		words = append(words, wordOf(written, base))
	}
	return words
}

// wordOf is a text as one word of a kind, which no line breaks inside, its spaces and all: a check's cell, a count.
func wordOf(text string, shown kind) word {
	return word{runs: []run{plainRun(text, shown)}, spaceBefore: textSpace()}
}

// wordReader gathers words from spans read one by one: a word goes on until a space ends it; its highlights and links
// read as the place on the page the words stand in says.
type wordReader struct {
	site    routes.Site
	place   wordPlace
	words   []word
	current word
}

// read takes spans in the form a run gives them, each kind of span changing a copy of it as the span stands for.
func (reader *wordReader) read(spans []document.Span, form run) {
	for _, span := range spans {
		switch typed := span.(type) {
		case document.Text:
			reader.letters(typed.Text, form)
		case document.Code:
			code := form
			code.kind = kindCode
			reader.keep(typed.Text, code)
		case document.Gap:
			gap := form
			gap.kind = kindFaint
			reader.letters(typed.Text, gap)
		case document.Parts:
			reader.parts(typed, form)
		case document.Highlight:
			reader.read(typed.Spans, reader.highlighted(form))
		case document.Link:
			linked := form
			linked.address = reader.site.Address(typed.Target, routes.FormatChosen)
			// a link in a fact's value copies the value, as its line shows it; any other its address
			if linked.copied == "" {
				linked.copied = linked.address
			}
			if action, part := reader.linkOf(typed.Target, linked.address); action != nil {
				linked.action, linked.linkPart = action, part
			}
			reader.read(typed.Spans, linked)
		case document.Emphasis:
			stressed := form
			stressed.kind = kindEmphasis
			reader.read(typed.Spans, stressed)
		case document.Strong:
			strong := form
			strong.kind = kindStrong
			reader.read(typed.Spans, strong)
		case document.Note:
			// a note cites its source by its number raised after the word, as the page sets it; its words stand with the
			// post's sources
			cited := form
			cited.kind, cited.cites = kindLabel, typed.Number
			reader.keep(raised(typed.Number), cited)
		case document.KnownMonth:
			reader.letters(monthText(typed), form)
		case document.StatusMark:
			marked := form
			glyph, shown := statusMark(typed)
			marked.kind = shown
			// the mark is a word of its own, a space apart from the words that say the status
			reader.end()
			reader.keep(glyph, marked)
			reader.end()
		}
	}
}

// linkOf is what a link to a target at an address does on Enter, as the place its words stand in says, and what part
// of the link its words are, underlined always in a post's text: a link to a page of the site opens it; in a post a
// link to a section opens its page, and any other link, which leads off the site, to a file, a feed or a mailbox,
// copies its address; elsewhere such a link does nothing a key reaches, none.
func (reader *wordReader) linkOf(target document.Target, address string) (linkAction, linkPart) {
	part := linkWord
	if reader.place == wordsInPostText {
		part = textLinkWord
	}
	if page, isPage := target.(document.Page); reader.place == wordsOnPage {
		if !isPage {
			return nil, notLink
		}
		return pageAction(page), part
	}
	if opens := pageAction(sitePageOf(target)); opens != nil {
		return opens, part
	}
	return copyingWhole(address), part
}

// sitePageOf is the page of the site a link to a target opens in a post, as :e opens it: the page, or the page a
// section stands in; none for an address off the site, a file, a feed or a mailbox, which no tab shows.
func sitePageOf(target document.Target) document.Page {
	switch typed := target.(type) {
	case document.Page:
		return typed
	case document.Anchor:
		return typed.Page
	case document.Address, document.File, document.Feed, document.Mail:
		return document.PageOf(document.PageNone)
	}
	return document.PageOf(document.PageNone)
}

// highlighted is the form a highlight's words take: highlighted, and strong as well in a post's text, where a highlight
// is a term the post defines (DESIGN.md, Article).
func (reader *wordReader) highlighted(form run) run {
	form.highlighted = true
	if reader.place == wordsInPostText {
		form.kind = kindStrong
	}
	return form
}

// statusMark is the mark the author's status opens with, and its kind: a dot while he is open to offers, a ring while
// he is not looking.
func statusMark(mark document.StatusMark) (string, kind) {
	if mark.Open {
		return look.StatusOpenMark, kindStatusOpen
	}
	return look.StatusClosedMark, kindStatusClosed
}

// raised is a number in raised digits, as a note's number stands after the word that cites it.
func raised(number int) string {
	digits := []rune(raisedDigits)
	var builder strings.Builder
	for _, digit := range strconv.Itoa(number) {
		builder.WriteRune(digits[digit-firstDigit])
	}
	return builder.String()
}

// letters takes text letter by letter, ending a word at each space.
func (reader *wordReader) letters(text string, form run) {
	for _, letter := range text {
		if unicode.IsSpace(letter) {
			reader.end()
			before := &reader.current.spaceBefore
			before.highlighted, before.action, before.linkPart = form.highlighted, form.action, form.linkPart
			continue
		}
		reader.keep(string(letter), form)
	}
}

// keep takes text into the word in hand whole, in a run of its own where its form differs from the last one.
func (reader *wordReader) keep(text string, form run) {
	runs := reader.current.runs
	if last := len(runs) - 1; last >= 0 && sameForm(runs[last], form) {
		runs[last].text += text
		return
	}
	form.text = text
	reader.current.runs = append(runs, form)
}

// parts takes parts, each read in the form a run gives them, the place mark between two muted, as the place's.
func (reader *wordReader) parts(parts document.Parts, form run) {
	groups := make([][]word, 0, len(parts.List))
	for _, part := range parts.List {
		inside := wordReader{site: reader.site, place: reader.place, words: []word{}, current: word{runs: nil, spaceBefore: textSpace()}}
		inside.read(part, form)
		groups = append(groups, inside.done())
	}
	reader.end()
	reader.words = append(reader.words, markedParts(groups, kindMuted)...)
}

// markedParts are parts in a row, each part's words held by spaces inside it, and the place mark of a kind on the last
// word of each part but the last, so a mark ends a line and never opens one: the author's title, what tells about a
// project, a role's technologies, the profiles. The lines they fill break inside a part only where it is wider than
// the line (packed).
func markedParts(parts [][]word, mark kind) []word {
	words := []word{}
	for index, part := range parts {
		inPart := slices.Clone(part)
		for wordIndex := 1; wordIndex < len(inPart); wordIndex++ {
			inPart[wordIndex].spaceBefore.inPart = true
		}
		if last := len(inPart) - 1; last >= 0 && index < len(parts)-1 {
			inPart[last].runs = append(slices.Clone(inPart[last].runs), textSpace().run(), plainRun(placeMark, mark))
		}
		words = append(words, inPart...)
	}
	return words
}

func (reader *wordReader) end() {
	if len(reader.current.runs) > 0 {
		reader.words = append(reader.words, reader.current)
	}
	reader.current = word{runs: nil, spaceBefore: textSpace()}
}

func (reader *wordReader) done() []word {
	reader.end()
	return reader.words
}

// sameForm is whether two runs read alike, so one may take the other's text: two notes cited side by side stay two
// runs. The runs of one reading carry one value for y to copy, so it is no part of their form.
func sameForm(first, second run) bool {
	return first.kind == second.kind && first.highlighted == second.highlighted && first.address == second.address && first.cites == second.cites
}

// fill lays words out in lines of the layout's width, each from an indent; no line where there are no words.
func (layout layout) fill(words []word, indent int) []line {
	if len(words) == 0 {
		return []line{}
	}
	return layout.continued(line{gapRun(indent)}, words, indent)
}

// continued lays out words after a lead already on the line, in lines of the layout's width: each line takes as many
// words as its room holds, a space between each two, the first line the room the lead leaves, the later ones
// standing in at a column. A word that opens a line and is wider than its room breaks where the line ends, as a
// terminal breaks it, so none of it is lost.
func (layout layout) continued(lead line, words []word, column int) []line {
	return packed(lead, line{gapRun(column)}, words, layout.width)
}

// packed are words laid after a lead in lines of a width, each line after the first opening with the onward runs.
func packed(lead, onward line, words []word, width int) []line {
	packing := packing{width: width, onward: onward, lines: []line{}, current: lead, used: runsWidth(lead), holdsWord: false}
	for _, next := range laidWords(words, width-runsWidth(onward)) {
		packing.add(next)
	}
	return append(packing.lines, packing.current)
}

// laidWords are words as lines of a room lay them: a part's words, held by the spaces inside it, as one word where the
// part fits the room, and apart where it is wider.
func laidWords(words []word, room int) []word {
	laid := make([]word, 0, len(words))
	for start := 0; start < len(words); {
		end := start + 1
		for end < len(words) && words[end].spaceBefore.inPart {
			end++
		}
		part := words[start:end]
		if len(part) > 1 && runsWidth(wordRuns(part)) <= room {
			laid = append(laid, word{runs: wordRuns(part), spaceBefore: part[0].spaceBefore})
		} else {
			laid = append(laid, part...)
		}
		start = end
	}
	return laid
}

// packing is words being laid in lines of a width, each line after the first opening with the same runs, a gap that
// stands it in at a column or a mark: the lines filled, the line being laid and how many columns it takes, and whether
// it holds a word yet, which only the first line, a lead alone, may not, since every line opened after it takes its
// word at once.
type packing struct {
	width     int
	onward    line
	lines     []line
	current   line
	used      int
	holdsWord bool
}

// add lays a word on the line being laid, a space before it, where it fits; else on a line of its own, broken
// across lines where it is wider than one.
func (packing *packing) add(next word) {
	width := wordsWidth([]word{next})
	if packing.holdsWord && packing.used+spaceWidth+width <= packing.width {
		packing.current = append(append(packing.current, next.spaceBefore.run()), next.runs...)
		packing.used += spaceWidth + width
		return
	}
	if packing.holdsWord {
		packing.open()
		next = goingOn(next, next.spaceBefore.action)
	}
	// a line holds a letter at least, where its lead or its column leaves it no room
	for room := max(packing.width-packing.used, 1); width > room; room = max(packing.width-packing.used, 1) {
		piece, rest := cutWord(next, room)
		// a piece that took the whole word, its last letter wider than the room, stays on the line as it is
		if len(rest.runs) == 0 {
			next, width = piece, wordsWidth([]word{piece})
			break
		}
		packing.current = append(packing.current, piece.runs...)
		packing.open()
		next, width = goingOn(rest, piece.runs[len(piece.runs)-1].action), wordsWidth([]word{rest})
	}
	packing.current = append(packing.current, next.runs...)
	packing.used += width
	packing.holdsWord = true
}

// goingOn is a word a line break put first on its line, its first run marked as going on the link the line before ends
// in, where the break lay inside a link, a space or a word of it, and the run is part of that link too.
func goingOn(next word, brokenIn linkAction) word {
	if brokenIn == nil || len(next.runs) == 0 || next.runs[0].action != brokenIn {
		return next
	}
	runs := slices.Clone(next.runs)
	runs[0].goesOnLink = true
	next.runs = runs
	return next
}

// open ends the line being laid and opens the next with the onward runs.
func (packing *packing) open() {
	packing.lines = append(packing.lines, packing.current)
	packing.current, packing.used = slices.Clone(packing.onward), runsWidth(packing.onward)
}

// cutWord parts a word after a width: the piece that fills it, and the rest, with no space before it. The piece holds
// at least the word's first letter, as the screen shows it, though that letter be wider than the width, so the rest
// is always narrower than the word.
func cutWord(whole word, width int) (word, word) {
	piece := word{runs: nil, spaceBefore: whole.spaceBefore}
	rest := word{runs: nil, spaceBefore: textSpace()}
	used := 0
	for _, part := range whole.runs {
		partWidth := textWidth(part.text)
		switch {
		case used >= width:
			rest.runs = append(rest.runs, part)
		case used+partWidth <= width:
			piece.runs = append(piece.runs, part)
		default:
			cut := width - used
			if used == 0 {
				_, letterWidth := ansi.FirstGraphemeCluster(part.text, ansi.GraphemeWidth)
				cut = max(cut, letterWidth)
			}
			head, tail := part, part
			head.text, tail.text = ansi.Cut(part.text, 0, cut), ansi.Cut(part.text, cut, partWidth)
			piece.runs = append(piece.runs, head)
			// a letter wider than the width, taken whole, may leave nothing of the run for the rest
			if tail.text != "" {
				rest.runs = append(rest.runs, tail)
			}
		}
		used += partWidth
	}
	return piece, rest
}

// wordRuns are words laid in one line, a space between each two.
func wordRuns(words []word) line {
	runs := line{}
	for index, next := range words {
		if index > 0 {
			runs = append(runs, next.spaceBefore.run())
		}
		runs = append(runs, next.runs...)
	}
	return runs
}

// wordsWidth is how many columns words take on one line, a space between each two.
func wordsWidth(words []word) int {
	return runsWidth(wordRuns(words))
}

// runsText is the text of runs, one after another.
func runsText(runs []run) string {
	var builder strings.Builder
	for _, piece := range runs {
		builder.WriteString(piece.text)
	}
	return builder.String()
}

// runsWidth is how many columns runs take.
func runsWidth(runs []run) int {
	width := 0
	for _, piece := range runs {
		width += textWidth(piece.text)
	}
	return width
}

// cutRuns is runs held to a width: the run that does not fit is cut where the TUI cuts its other words, with the
// cut mark, and the runs after it are dropped.
func cutRuns(runs []run, width int) []run {
	kept := []run{}
	used := 0
	for _, piece := range runs {
		if used+textWidth(piece.text) > width {
			piece.text = ansi.Truncate(piece.text, max(width-used, 0), cutMark)
		}
		if piece.text == "" {
			break
		}
		kept = append(kept, piece)
		used += textWidth(piece.text)
	}
	return kept
}

// linesWidth is how many columns the widest of lines takes.
func linesWidth(lines []line) int {
	width := 0
	for _, shown := range lines {
		width = max(width, runsWidth(shown))
	}
	return width
}

// gapRun is a run of blanks a width wide: an indent, or the room between two columns.
func gapRun(width int) run {
	return plainRun(strings.Repeat(space, max(width, 0)), kindText)
}

// padded is a text with spaces after it to a width.
func padded(text string, width int) string {
	return text + strings.Repeat(space, max(width-textWidth(text), 0))
}

// textWidth is how many columns of a terminal a text takes.
//
//wrapper:the one place the tui says how it measures a text, which every layout and the cursor read
func textWidth(text string) int {
	return ansi.StringWidth(text)
}
