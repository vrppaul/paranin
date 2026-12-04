package tui

import (
	"slices"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/look"
	"github.com/vrppaul/paranin/internal/routes"
)

// The form's window (DESIGN.md, The TUI): its words held to the measure, as the page holds the form's, a cell of air
// either side of them inside its frame
const (
	formMeasure = look.Measure
	formPadding = spaceWidth
)

// The rows of a window's frame above its body, the top edge, the heading and the rule under it; and with the bottom
// edge, every row of its frame
const (
	windowHeadRows  = 3
	windowFrameRows = windowHeadRows + 1
)

// The rows of a list an answer shows, its choices or the lines of its message's box: a few of the message's at least
// before the box grows (DESIGN.md, Form), where the screen has the room; one, the keys' or the caret's, where it has
// not, the rest of the list scrolling past it
const (
	messageRowsAsked = 3
	listRowsAtLeast  = 1
)

// The rows an answer takes beside its list: a line typed; the currencies' row under the salary's brackets; the message
// box's top edge, over its lines, and with its bottom edge both its edges
const (
	lineAnswerRows  = 1
	currencyRows    = 1
	messageBoxTop   = 1
	messageBoxEdges = messageBoxTop + 1
)

// A Radio as dialog(1)'s radiolist writes it (DESIGN.md, Field, Choice, Checkbox and Radio): its brackets, and between
// them the star of the one chosen or the blank of any other
const (
	radioOpening = "("
	radioClosing = ")"
	radioChosen  = "*"
	radioBlank   = " "
)

// The keys the form's window names for the answers that choose, and what each does, as the window of keys names a key:
// the vertical keys choose among a list and the salary's brackets, the horizontal keys the salary's currency; and what
// the key that sends from the message does
const (
	chooseKeys   = "↑↓ (jk)"
	currencyKeys = "←→ (hl)"
	chooseHint   = "choose"
	bracketHint  = "bracket"
	currencyHint = "currency"
	sendHint     = "send"
	backKeys     = "⇧tab"
	backHint     = "back"
	skipHint     = "skip"
	formNextHint = "next"
	noKeyHint    = ""
)

// laidForm is a form, or a part of it, laid out in lines of its window's width: its lines; the columns of the stop the
// keys stand on, none where it shows none; and where the reader types, where they type.
type laidForm struct {
	lines  []line
	focus  groundRow
	caret  spot
	typing bool
}

// unmarked are a form's lines with no stop of the keys and no typing among them.
func unmarked(lines []line) laidForm {
	return laidForm{lines: lines, focus: groundRow{line: 0, columns: columnSpan{start: 0, end: 0}}, caret: spot{line: 0, column: 0}, typing: false}
}

// followedBy is a form's lines with a part after them, a blank row between the two where both hold lines, as stacked
// parts them.
func (laid laidForm) followedBy(part laidForm) laidForm {
	if len(laid.lines) == 0 || len(part.lines) == 0 {
		return laid.joinedWith(part)
	}
	return laid.joinedWith(part.under(blankLines()))
}

// joinedWith is a form's lines with a part's straight under them, the part's marks kept where it marks any.
func (laid laidForm) joinedWith(part laidForm) laidForm {
	moved := part.under(laid.lines)
	if part.focus.columns.end > part.focus.columns.start {
		laid.focus = moved.focus
	}
	if part.typing {
		laid.caret, laid.typing = moved.caret, true
	}
	laid.lines = moved.lines
	return laid
}

// under is a part with lines laid before its own, its marks moved down by them.
func (laid laidForm) under(above []line) laidForm {
	laid.focus.line += len(above)
	laid.caret.line += len(above)
	laid.lines = slices.Concat(above, laid.lines)
	return laid
}

// paintedForm is the form's window painted; where in it the reader types, where they type; and the message's rows as
// its box breaks them, which ↑ and ↓ move across.
type paintedForm struct {
	window      paintedWindow
	caret       spot
	typing      bool
	messageRows []textRow
}

// formTextWidth is how wide the form's words run in its window on the screen: the measure, where the screen is as wide.
func (screen screen) formTextWidth() int {
	return min(formMeasure, screen.frame.width-sides*(textWidth(frameDown)+formPadding))
}

// formWindow lays out and paints the form's window for the screen as it is, once: its words as wide as formTextWidth,
// the message broken into its box's rows once, the window's rows no more than the screen leaves it over the command
// line, which it leaves in sight, where it can.
func (screen screen) formWindow(form letterForm, site routes.Site) paintedForm {
	width := screen.formTextWidth()
	laying := layout{site: site, siteFrame: *form.frame, width: width, pageRows: screen.frame.rows, today: time.Time{}, unfolded: nil, highlightsAreTerms: false}
	room := screen.frame.height - screen.frame.above - footerRows - screen.frame.under - windowFrameRows
	messageRows := wrappedRows(tabsAsSpaces(form.fields.Message), messageInside(width))
	painted := screen.paint.formWindow(form.laidOut(laying, room, messageRows), form.frame.Words.ContactTitle, width+sides*formPadding)
	painted.window.clear, painted.messageRows = screen.frame.under, messageRows
	return painted
}

// formFit is how much of its frame the form's window lays out round the question asked: whether the command it runs,
// the blank rows between its parts and the privacy line stand. Each gives way, in that order, before the question does.
type formFit struct {
	command bool
	gaps    bool
	privacy bool
}

// formFits are the ways the window fits round the question, from its whole frame to the least of it.
func formFits() []formFit {
	return []formFit{
		{command: true, gaps: true, privacy: true},
		{command: false, gaps: true, privacy: true},
		{command: false, gaps: false, privacy: true},
		{command: false, gaps: false, privacy: false},
	}
}

// formParts are the form's parts laid out round the answer to the question asked: the command it runs, the lines of
// the questions passed, the question's head, the words of its problems and the address offered for it, why the letter
// was not sent where it was not, the keys the question takes, the privacy line and the buttons.
type formParts struct {
	command  laidForm
	lines    laidForm
	head     []line
	problems []line
	hint     laidForm
	notSent  laidForm
	keys     []line
	privacy  []line
	buttons  laidForm
}

// laidOut is the form laid out as a program in a terminal asks (DESIGN.md, Form), within a number of rows where it
// can, its message broken into rows: once sent, the command it runs, every question as its line and what happened;
// while it asks, its parts round the answer, as much of its frame as leaves the answer's list whole, else the least of
// it and the list showing as many of its rows as the rest leave it, one at least.
func (form letterForm) laidOut(laying layout, room int, messageRows []textRow) laidForm {
	command := line{gapRun(0), plainRun(look.PromptMark, kindPrompt), gapRun(spaceWidth), plainRun(form.frame.Form.Program, kindText), gapRun(spaceWidth)}
	opened := unmarked([]line{append(command, laying.mailLine(form.frame.Form.To)...)})
	if form.stage == formSent {
		return opened.followedBy(form.letterLines(laying, form.frame.Form.Lines(form.sent))).followedBy(form.sentSaid(laying))
	}
	question := form.question(form.asked)
	parts := formParts{
		command: opened, lines: form.letterLines(laying, form.lines()), head: form.askedHead(laying, question),
		problems: form.problemLines(laying, question), hint: form.hintLines(laying), notSent: unmarked(nil),
		keys:    []line{keysRow(question.Answer, form.enterDoes(), len(form.lines()) > 0)},
		privacy: laying.fill(textWords(form.frame.Words.FormPrivacy, kindMuted), 0), buttons: form.buttons(laying),
	}
	if form.notSent.shown {
		parts.notSent = unmarked(laying.fill(laying.words(notSentWords(form.frame.Form, form.notSent.reason), kindError), 0))
	}
	answerRows, listRows := answerExtent(question, messageRows)
	fits := formFits()
	fit := fits[len(fits)-1]
	for _, tried := range slices.Backward(fits) {
		if parts.rows(tried, answerRows)+listRows <= room {
			fit = tried
		}
	}
	shown := max(min(listRows, room-parts.rows(fit, answerRows)), listRowsAtLeast)
	return parts.laid(fit, form.answerLines(laying, question, shown, messageRows))
}

// rows are how many rows the parts take as a fit lays them out round an answer taking so many rows beside its list.
func (parts formParts) rows(fit formFit, answerRows int) int {
	stack := []int{len(parts.lines.lines), len(parts.head) + answerRows + len(parts.problems) + len(parts.hint.lines), len(parts.notSent.lines), len(parts.buttons.lines)}
	if fit.command {
		stack = append([]int{len(parts.command.lines)}, stack...)
	}
	stack[len(stack)-1] += len(parts.keys)
	if fit.privacy {
		stack[len(stack)-1] += len(parts.privacy)
	}
	rows, holding := 0, 0
	for _, part := range stack {
		if part > 0 {
			rows, holding = rows+part, holding+1
		}
	}
	if fit.gaps {
		rows += max(holding-1, 0) * blockGap
	}
	return rows
}

// laid are the parts laid out as a fit has them, round an answer.
func (parts formParts) laid(fit formFit, answer laidForm) laidForm {
	question := answer.under(parts.head)
	question.lines = append(question.lines, parts.problems...)
	question = question.joinedWith(parts.hint)
	foot := parts.buttons
	if fit.privacy {
		foot = foot.under(parts.privacy)
	}
	foot = foot.under(parts.keys)
	stack := []laidForm{parts.lines, question, parts.notSent, foot}
	if fit.command {
		stack = append([]laidForm{parts.command}, stack...)
	}
	laid := unmarked(nil)
	for _, part := range stack {
		if fit.gaps {
			laid = laid.followedBy(part)
		} else {
			laid = laid.joinedWith(part)
		}
	}
	return laid
}

// answerExtent is how many rows an answer takes beside its list, and how many rows its list would show whole: a line
// typed, none; the choices; the salary's brackets, its currencies' row beside; the message's rows, a few at least.
func answerExtent(question compose.Question, messageRows []textRow) (answerRows, listRows int) {
	switch answer := question.Answer.(type) {
	case compose.LineAnswer:
		return lineAnswerRows, 0
	case compose.ChoiceAnswer:
		return 0, len(answer.Choices)
	case compose.SalaryAnswer:
		return currencyRows, len(answer.Brackets)
	case compose.MessageAnswer:
		return messageBoxEdges, max(len(messageRows), messageRowsAsked)
	}
	return 0, 0
}

// tabsAsSpaces is a text as the screen shows it, each tab a space, which keeps every letter where it stood.
func tabsAsSpaces(text string) string {
	return strings.ReplaceAll(text, string(tabRune), space)
}

// letterLines are questions answered as a letter's header writes them (DESIGN.md, Form): ✓, its label in a column
// as wide as the widest, and the answer cut to one line; – and the words for a question skipped where it has none.
// The line the keys stand on is marked.
func (form letterForm) letterLines(laying layout, lines []compose.Line) laidForm {
	labelWidth := 0
	for _, question := range form.frame.Form.Questions {
		labelWidth = max(labelWidth, textWidth(question.Label))
	}
	laid := unmarked(nil)
	labelStart := textWidth(look.DoneMark + space)
	for index, written := range lines {
		// an answer of several lines stands on one, each break a space
		mark, answer := plainRun(look.DoneMark+space, kindDoneMark), plainRun(strings.ReplaceAll(tabsAsSpaces(written.Answer), lineEnd, space), kindText)
		if written.Answer == "" {
			mark, answer = plainRun(look.SkippedMark+space, kindFaint), plainRun(form.frame.Words.FormSkipped, kindFaint)
		}
		label := plainRun(padded(written.Label, labelWidth+spaceWidth), kindMuted)
		laid.lines = append(laid.lines, append(line{gapRun(0), mark, label}, cutRuns([]run{answer}, laying.width-labelStart-labelWidth-spaceWidth)...))
		if form.focus == formStop(lineStop{field: written.Field}) {
			laid.focus = groundRow{line: index, columns: columnSpan{start: labelStart, end: runsWidth(laid.lines[index])}}
		}
	}
	return laid
}

// askedHead is the question asked (DESIGN.md, Form): ? and the question bold, `optional` after it where a letter may
// lack its field, and its hint under it.
func (form letterForm) askedHead(laying layout, question compose.Question) []line {
	asked := textWords(question.Ask, kindStrong)
	if !letter.IsRequired(question.Field) {
		asked = append(asked, textWords(form.frame.Words.FormOptional, kindFaint)...)
	}
	return slices.Concat(laying.continued(line{gapRun(0), plainRun(look.AskedMark+space, kindAskedMark)}, asked, 0), laying.fill(textWords(question.Hint, kindMuted), 0))
}

// problemLines are the words of each problem said of the question asked.
func (form letterForm) problemLines(laying layout, question compose.Question) []line {
	problems := []line{}
	for _, problem := range question.Problems {
		if slices.Contains(form.problems, problem) {
			problems = append(problems, laying.fill(textWords(form.frame.Form.Says(problem), kindError), 0)...)
		}
	}
	return problems
}

// hintLines are the address offered for the answer to the question asked, under its problems (DESIGN.md, Form): the
// phrase's words muted, the address after them as a link, the keys on it marked where they stand on it; none while no
// address is offered.
func (form letterForm) hintLines(laying layout) laidForm {
	if form.hint.offer == "" {
		return unmarked(nil)
	}
	before, after := form.frame.Words.FormMailTypo.Around()
	// what follows the address up to its first space, the question mark, stands against it; the rest flows as words,
	// a space after the mark since the first word of a continuation takes none
	closing, rest, hasRest := strings.Cut(after, space)
	if hasRest {
		closing += space
	}
	room := laying.width - textWidth(before) - textWidth(closing)
	address := cutRuns([]run{plainRun(form.hint.offer, kindSuggestion)}, room)
	shown := line{gapRun(0), plainRun(before, kindMuted)}
	start := runsWidth(shown)
	opening := append(append(shown, address...), plainRun(closing, kindMuted))
	laid := unmarked(laying.continued(opening, textWords(rest, kindMuted), 0))
	if form.focus == formStop(hintStop{}) {
		laid.focus = groundRow{line: 0, columns: columnSpan{start: start, end: start + runsWidth(address)}}
	}
	return laid
}

// answerLines are the answer to a question as it is answered, its list showing so many rows: a line typed after its
// mark, the caret in sight; Radio; the salary's brackets as Radio and its currencies in a row under them; or the
// message in its rows in a box.
func (form letterForm) answerLines(laying layout, question compose.Question, listRows int, messageRows []textRow) laidForm {
	focused := form.focus == formStop(answerStop{})
	switch answer := question.Answer.(type) {
	case compose.LineAnswer:
		mark := plainRun(look.TypedMark+space, kindAskedMark)
		shown, caretColumn := shownAround(form.fields.ValueOf(question.Field), form.caret, laying.width-textWidth(mark.text)-cursorWidth)
		laid := unmarked([]line{{gapRun(0), mark, plainRun(shown, kindText)}})
		laid.caret, laid.typing = spot{line: 0, column: textWidth(mark.text) + caretColumn}, focused
		return laid
	case compose.ChoiceAnswer:
		return form.radios(answer.Choices, question.Field, focused, listRows)
	case compose.SalaryAnswer:
		brackets := form.radios(answer.Brackets, question.Field, focused, listRows)
		return brackets.joinedWith(form.currencyRow(answer.Currency))
	case compose.MessageAnswer:
		return messageBox(form.typing(), messageRows, laying.width, listRows, focused)
	}
	return unmarked(nil)
}

// radios are choices as Radio, a row each, the one chosen starred, as many rows as a list shows: those round the row
// the keys stand on, the one chosen or, where none is, the first. Its label is marked where the keys are on the
// answer.
func (form letterForm) radios(choices []compose.Choice, field letter.Field, focused bool, listRows int) laidForm {
	standing := max(slices.IndexFunc(choices, func(choice compose.Choice) bool { return choice.Value == form.fields.ValueOf(field) }), 0)
	first := firstShown(standing, listRows, len(choices))
	laid := unmarked(nil)
	for index, choice := range choices[first:min(first+listRows, len(choices))] {
		laid.lines = append(laid.lines, append(line{gapRun(0)}, radioRuns(choice.Label, choice.Value == form.fields.ValueOf(field))...))
		if focused && first+index == standing {
			laid.focus = groundRow{line: index, columns: columnSpan{start: radioWidth(), end: radioWidth() + textWidth(choice.Label)}}
		}
	}
	return laid
}

// firstShown is the first row a list of some rows shows when it shows so many, the row it must keep in sight at the
// last it shows, or nearer its top.
func firstShown(kept, shown, rows int) int {
	return min(max(kept-shown+1, 0), max(rows-shown, 0))
}

// currencyRow is the salary's currencies as Radio in a row (DESIGN.md, Form), after the word before them, each a
// control's gap from the one before. The keys' mark stays on the brackets: the answer's keys choose both.
func (form letterForm) currencyRow(currency compose.SalaryCurrency) laidForm {
	row := line{gapRun(0), plainRun(currency.Label, kindMuted)}
	for index, choice := range currency.Choices {
		gap := look.Cell2
		if index == 0 {
			gap = spaceWidth
		}
		row = append(row, gapRun(gap))
		row = append(row, radioRuns(choice.Label, choice.Value == form.fields.Currency)...)
	}
	return unmarked([]line{row})
}

// radioRuns are a choice as Radio: its brackets muted, the star bold in them where it is chosen, then its label.
func radioRuns(label string, chosen bool) []run {
	mark := radioBlank
	if chosen {
		mark = radioChosen
	}
	return []run{plainRun(radioOpening, kindMuted), plainRun(mark, kindStrong), plainRun(radioClosing, kindMuted), gapRun(spaceWidth), plainRun(label, kindText)}
}

// radioWidth is how wide a Radio's mark stands before its label.
func radioWidth() int {
	return textWidth(radioOpening+radioBlank+radioClosing) + spaceWidth
}

// messageBox is the message in a quiet frame as wide as the form's words (DESIGN.md, The TUI): so many of the rows the
// box breaks it into, those round the caret's, each tab a space, the caret in its row where the reader types.
func messageBox(typing typedLine, rows []textRow, width, boxRows int, focused bool) laidForm {
	inside, shown := messageInside(width), tabsAsSpaces(typing.text)
	caretRow := rowOf(rows, typing.caret)
	first := firstShown(caretRow, boxRows, len(rows))
	edge := strings.Repeat(frameAcross, max(width-sides*textWidth(frameDown), 0))
	laid := unmarked([]line{{gapRun(0), plainRun(frameTopLeft+edge+frameTopRight, kindQuietLine)}})
	for row := first; row < first+boxRows; row++ {
		text := ""
		if row < len(rows) {
			text = shown[rows[row].start:rows[row].end]
		}
		laid.lines = append(laid.lines, line{
			gapRun(0), plainRun(frameDown, kindQuietLine), gapRun(formPadding), plainRun(padded(text, inside), kindText), gapRun(formPadding),
			plainRun(frameDown, kindQuietLine),
		})
	}
	laid.lines = append(laid.lines, line{gapRun(0), plainRun(frameBottomLeft+edge+frameBottomRight, kindQuietLine)})
	column := textWidth(frameDown) + formPadding + textWidth(shown[rows[caretRow].start:typing.caret])
	laid.caret, laid.typing = spot{line: messageBoxTop + caretRow - first, column: column}, focused
	return laid
}

// messageInside is how wide the lines of the message's box run inside its frame and its air.
func messageInside(width int) int {
	return max(width-sides*(textWidth(frameDown)+formPadding), cursorWidth)
}

// textRow is a row a box shows of a text's line: the bytes of the text from its start to its end, and whether the line
// goes on in the next row, the box having broken it there.
type textRow struct {
	start  int
	end    int
	broken bool
}

// wrappedRows are a text's lines as a box of a width shows them, each broken where it reaches the box's edge, after its
// last space there, as an editor wraps a line, its spaces kept; the last has room after it for the cursor, on a row of
// its own where the last line fills its row.
func wrappedRows(text string, width int) []textRow {
	rows, start := []textRow{}, 0
	for paragraph := range strings.SplitSeq(text, lineEnd) {
		rows = append(rows, brokenRows(text, start, start+len(paragraph), width)...)
		start += len(paragraph) + len(lineEnd)
	}
	if last := rows[len(rows)-1]; textWidth(text[last.start:last.end]) >= width {
		rows[len(rows)-1].broken = true
		rows = append(rows, textRow{start: last.end, end: last.end, broken: false})
	}
	return rows
}

// brokenRows are a line of a text, from a start to an end, broken into rows of a width: after the last space of a row
// that runs past it, or where it ends in a word as wide as the row; a letter whole on the row it starts on; one empty
// row for an empty line.
func brokenRows(text string, start, end, width int) []textRow {
	rows, rowStart, used := []textRow{}, start, 0
	for at := start; at < end; {
		cluster, clusterWidth := ansi.FirstGraphemeCluster(text[at:end], ansi.GraphemeWidth)
		if used > 0 && used+clusterWidth > width {
			breakAt := at
			if lastSpace := strings.LastIndex(text[rowStart:at], space); lastSpace >= 0 {
				breakAt = rowStart + lastSpace + len(space)
			}
			rows = append(rows, textRow{start: rowStart, end: breakAt, broken: true})
			rowStart, used = breakAt, textWidth(text[breakAt:at])
		}
		at, used = at+len(cluster), used+clusterWidth
	}
	return append(rows, textRow{start: rowStart, end: end, broken: false})
}

// rowOf is the row a caret stands in: the last that starts at it or before, so a caret where a broken row ends stands
// at the start of the next.
func rowOf(rows []textRow, caret int) int {
	found := 0
	for index, row := range rows {
		if row.start <= caret {
			found = index
		}
	}
	return found
}

// messageRowSteps are the keys that move the message's caret a row up or down, and the step each takes.
func messageRowSteps() map[string]int {
	return map[string]int{upArrow: backwardStep, downArrow: forwardStep}
}

// rowMoved is a message's caret moved a row up or down by a key, across the rows its box breaks it into, to the column
// it stood at, or the end of the row where it is shorter; and whether the key moves it.
func rowMoved(typing typedLine, key string, rows []textRow) (typedLine, bool) {
	step, isStep := messageRowSteps()[key]
	at := rowOf(rows, typing.caret)
	if !isStep || at+step < 0 || at+step >= len(rows) {
		return typing, false
	}
	shown := tabsAsSpaces(typing.text)
	column, target := textWidth(shown[rows[at].start:typing.caret]), rows[at+step]
	caret := target.start
	for caret < target.end {
		next := letterAfter(shown, caret)
		if (target.broken && next >= target.end) || textWidth(shown[target.start:next]) > column {
			break
		}
		caret = next
	}
	return typedLine{text: typing.text, caret: caret}, true
}

// buttons are the form's buttons, in one place on every question under the privacy line (DESIGN.md, Form): at the
// right, Skip on an optional question and Next, its words Send on the last question and the busy words while the
// letter goes, faint while it waits; in the message, the key that sends from it at the left.
func (form letterForm) buttons(laying layout) laidForm {
	words := form.frame.Words
	buttons := []formButton{}
	if form.stage == formAsking && !letter.IsRequired(form.asked) {
		buttons = append(buttons, formButton{words: words.FormSkip, kind: kindQuietButton, focused: form.focus == formStop(skipStop{})})
	}
	next := formButton{words: words.FormNext, kind: kindButton, focused: form.focus == formStop(nextStop{})}
	switch {
	case form.stage == formSending:
		next.words = words.FormBusy
	case form.sends():
		next.words = words.FormSend
	}
	if form.stage == formAsking && form.waits() {
		next.kind = kindWaitingButton
	}
	return buttonsRow(append(buttons, next), laying.width)
}

// enterDoes is what Enter does where the keys stand, as the keys row says it: skips an optional question unanswered, in
// its answer or on Skip; goes on otherwise; and nothing on Next while it waits, which the row leaves unnamed.
func (form letterForm) enterDoes() string {
	switch {
	case !form.waits():
		return formNextHint
	case form.focus == formStop(nextStop{}):
		return noKeyHint
	}
	return skipHint
}

// keysRow is the keys an answer takes, over the privacy line, each as the window of keys names its keys: the key bold,
// what it does faint after it; the way back at its end where a question passed stands as a line to go back to.
func keysRow(answer compose.Answer, enterDoes string, canGoBack bool) line {
	row := line{gapRun(0)}
	hints := keyHints(answer, enterDoes)
	if canGoBack {
		hints = append(hints, hint{key: backKeys, does: backHint})
	}
	for index, named := range hints {
		if index > 0 {
			row = append(row, gapRun(hintGap))
		}
		row = append(row, plainRun(named.key, kindStrong), plainRun(space+named.does, kindFaint))
	}
	return row
}

// keyHints are the keys a question's answer takes, and what each does: the keys that choose, and Enter, which goes on;
// in the message only the key that sends, as Enter there starts a new line.
func keyHints(answer compose.Answer, enterDoes string) []hint {
	enter := []hint{}
	if enterDoes != noKeyHint {
		enter = append(enter, hint{key: enterMark, does: enterDoes})
	}
	switch answer.(type) {
	case compose.ChoiceAnswer:
		return append([]hint{{key: chooseKeys, does: chooseHint}}, enter...)
	case compose.SalaryAnswer:
		return append([]hint{{key: chooseKeys, does: bracketHint}, {key: currencyKeys, does: currencyHint}}, enter...)
	case compose.MessageAnswer:
		return []hint{{key: sendKey, does: sendHint}}
	case compose.LineAnswer:
		return enter
	}
	return nil
}

// sentSaid is what a letter sent says (DESIGN.md, FormStates): ✓, then what happened and where the answer goes; and
// under it Close, the keys on it.
func (form letterForm) sentSaid(laying layout) laidForm {
	words := form.frame.Words
	said := laying.continued(line{gapRun(0), plainRun(look.DoneMark+space, kindDoneMark)}, textWords(words.FormSent.Fill(form.sent.Mail()), kindText), 0)
	closing := buttonsRow([]formButton{{words: words.FormClose, kind: kindQuietButton, focused: true}}, laying.width)
	return unmarked(said).followedBy(closing)
}

// formButton is a button at the form's foot: its words, the kind they are, and whether the keys stand on it.
type formButton struct {
	words   string
	kind    kind
	focused bool
}

// buttonsRow is a row of buttons at the right of a width, a control's gap between each two; the button the keys stand
// on marked.
func buttonsRow(buttons []formButton, width int) laidForm {
	runs, focus := []run{}, columnSpan{start: 0, end: 0}
	for _, button := range buttons {
		if len(runs) > 0 {
			runs = append(runs, gapRun(look.Cell2))
		}
		shown, start := buttonRun(button.words, button.kind), runsWidth(runs)
		if button.focused {
			focus = columnSpan{start: start, end: start + textWidth(shown.text)}
		}
		runs = append(runs, shown)
	}
	offset := width - runsWidth(runs)
	laid := unmarked([]line{append(line{gapRun(0), gapRun(offset)}, runs...)})
	laid.focus.columns = columnSpan{start: focus.start + offset, end: focus.end + offset}
	return laid
}

// notSentWords are the words of a letter not sent for a reason, naming the author's mail, which always works.
func notSentWords(form compose.Form, reason letter.NotTaken) []document.Span {
	for _, said := range form.NotSent {
		if said.Reason == reason {
			return said.Words
		}
	}
	return nil
}

// formWindow paints the form's window: its title, and how it closes, at the right; a rule; then its lines on the
// panel's ground, a cell of air either side, the stop the keys stand on underlined.
func (paint paint) formWindow(laid laidForm, title string, inner int) paintedForm {
	rows := make([]string, 0, len(laid.lines))
	for index, shown := range laid.lines {
		focus := columnSpan{start: 0, end: 0}
		if laid.focus.line == index {
			focus = laid.focus.columns
		}
		rows = append(rows, paint.windowRow(shown, inner, focus))
	}
	caret := spot{line: windowHeadRows + laid.caret.line, column: textWidth(frameDown) + formPadding + laid.caret.column}
	return paintedForm{window: paint.framed(paint.windowHeading(title, inner), rows, inner), caret: caret, typing: laid.typing, messageRows: nil}
}

// windowRow paints a line of a window as wide as its inside, on the panel's ground, each run of a kind of no ground of
// its own laid on it, a cell of air either side, the runs in the columns of the keys' stop underlined.
func (paint paint) windowRow(shown line, inner int, focus columnSpan) string {
	ground := paint.parts[partPanel]
	width := inner - sides*formPadding
	var builder strings.Builder
	builder.WriteString(ground.Render(strings.Repeat(space, formPadding)))
	used := 0
	for _, piece := range shown {
		text := ansi.Truncate(piece.text, width-used, "")
		if text == "" {
			continue
		}
		style := paint.kinds[piece.kind]
		switch {
		case focus.holds(used) && piece.kind == kindButton:
			style = paint.pointedButton
		case focus.holds(used):
			style = paint.underlined(style)
		}
		style = paint.onPanel(style)
		if piece.address != "" {
			style = style.Hyperlink(piece.address)
		}
		builder.WriteString(style.Render(text))
		used += textWidth(text)
	}
	builder.WriteString(ground.Render(strings.Repeat(space, inner-formPadding-used)))
	return builder.String()
}

// onPanel is a look laid on the panel's ground, where it has no ground of its own, as a button has.
func (paint paint) onPanel(style lipgloss.Style) lipgloss.Style {
	if _, unset := style.GetBackground().(lipgloss.NoColor); unset {
		return style.Background(paint.parts[partPanel].GetBackground())
	}
	return style
}

// underlined is a look underlined in the accent as the keys mark what they stand on; the primary button, whose ground
// is the accent, is shown reversed instead (pointedButton).
func (paint paint) underlined(style lipgloss.Style) lipgloss.Style {
	return style.Underline(true).UnderlineColor(paint.pointedUnderline)
}
