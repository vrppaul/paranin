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

// The rows of lines the message's box shows inside its frame: a few in sight before it grows (DESIGN.md, Form), where
// the screen has the room; one at least, where it has not
const (
	messageRowsAsked   = 3
	messageRowsAtLeast = 1
)

// A Radio as dialog(1)'s radiolist writes it (DESIGN.md, Field, Choice, Checkbox and Radio): its brackets, and between
// them the star of the one chosen or the blank of any other
const (
	radioOpening = "("
	radioClosing = ")"
	radioChosen  = "*"
	radioBlank   = " "
)

// What the form's window says the key that sends from the message does, as the window of keys names a key
const sendHint = "send"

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

// followedBy is a form's lines with a part after them, a row of nothing between where there are lines on both sides,
// as stacked parts them.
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

// paintedForm is the form's window painted, and where in it the reader types, where they type.
type paintedForm struct {
	window paintedWindow
	caret  spot
	typing bool
}

// formWindow lays out and paints the form's window for the screen as it is: as wide as the measure where the screen
// has room, its rows no more than the screen leaves it over the footer.
func (screen screen) formWindow(form letterForm, site routes.Site) paintedForm {
	inner := min(formMeasure+sides*formPadding, screen.frame.width-sides*textWidth(frameDown))
	laying := layout{site: site, siteFrame: *form.frame, width: inner - sides*formPadding, pageRows: screen.frame.rows, today: time.Time{}, unfolded: nil}
	room := screen.frame.height - screen.frame.above - footerRows - windowFrameRows
	return screen.paint.formWindow(form.laidOut(laying, room), form.frame.Words.ContactTitle, inner)
}

// laidOut is the form laid out within a number of rows, its message's box showing as many rows of what is typed in it
// as they leave it room for, a few at least where they have the room, one where they have not.
func (form letterForm) laidOut(laying layout, room int) laidForm {
	least := form.laidWith(laying, messageRowsAtLeast)
	wanted := max(len(wrappedRows(form.fields.Message, messageInside(laying.width))), messageRowsAsked)
	return form.laidWith(laying, min(wanted, messageRowsAtLeast+max(room-len(least.lines), 0)))
}

// laidWith is the form laid out as a program in a terminal asks (DESIGN.md, Form), its message's box showing so many
// rows: the command it runs, then, while it asks, the lines of the questions passed, the question asked, why the letter
// was not sent where it was not, and its foot; once sent, every question as its line and what happened.
func (form letterForm) laidWith(laying layout, boxRows int) laidForm {
	command := line{gapRun(0), plainRun(look.PromptMark, kindPrompt), gapRun(spaceWidth), plainRun(form.frame.Form.Program, kindText), gapRun(spaceWidth)}
	command = append(command, laying.mailLine(document.Contact{Title: nil, Mail: form.frame.Form.To})...)
	laid := unmarked([]line{command})
	if form.stage == formSent {
		return laid.followedBy(form.letterLines(laying, form.frame.Form.Lines(form.sent))).followedBy(form.sentSaid(laying))
	}
	laid = laid.followedBy(form.letterLines(laying, form.lines())).followedBy(form.askedPart(laying, boxRows))
	if form.notSent.shown {
		laid = laid.followedBy(unmarked(laying.fill(laying.words(notSentWords(form.frame.Form, form.notSent.reason), kindError), 0)))
	}
	return laid.followedBy(form.foot(laying))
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
		mark, answer := plainRun(look.DoneMark+space, kindDoneMark), plainRun(strings.ReplaceAll(written.Answer, lineEnd, space), kindText)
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

// askedPart is the question asked (DESIGN.md, Form): ? and the question bold, `optional` after it where a letter may
// lack its field, its hint under it, then its answer as it is answered, and the words of each problem said of it.
func (form letterForm) askedPart(laying layout, boxRows int) laidForm {
	question := form.question(form.asked)
	asked := textWords(question.Ask, kindStrong)
	if !letter.IsRequired(question.Field) {
		asked = append(asked, textWords(form.frame.Words.FormOptional, kindFaint)...)
	}
	head := slices.Concat(laying.continued(line{gapRun(0), plainRun(look.AskedMark+space, kindAskedMark)}, asked, 0), laying.fill(textWords(question.Hint, kindMuted), 0))
	problems := []line{}
	for _, worded := range question.Problems {
		if slices.Contains(form.problems, worded.Problem) {
			problems = append(problems, laying.fill(textWords(worded.Words, kindError), 0)...)
		}
	}
	answer := form.answerLines(laying, question, boxRows).under(head)
	answer.lines = append(answer.lines, problems...)
	return answer
}

// answerLines are the answer to a question as it is answered: a line typed after its mark, the end of it in sight;
// Radio; the salary's brackets as Radio and its currencies in a row under them; or the message in a box.
func (form letterForm) answerLines(laying layout, question compose.Question, boxRows int) laidForm {
	focused := form.focus == formStop(answerStop{})
	switch answer := question.Answer.(type) {
	case compose.LineAnswer:
		mark := plainRun(look.TypedMark+space, kindAskedMark)
		shown, shownWidth := shownTyping(form.fields.ValueOf(question.Field), laying.width-textWidth(mark.text)-cursorWidth)
		laid := unmarked([]line{{gapRun(0), mark, plainRun(shown, kindText)}})
		laid.caret, laid.typing = spot{line: 0, column: textWidth(mark.text) + shownWidth}, focused
		return laid
	case compose.ChoiceAnswer:
		return form.radios(answer.Choices, question.Field, focused)
	case compose.SalaryAnswer:
		brackets := form.radios(answer.Brackets, question.Field, focused)
		currencies := form.currencyRow(answer.Currency, form.focus == formStop(currencyStop{}))
		return brackets.joinedWith(currencies)
	case compose.MessageAnswer:
		return messageBox(form.fields.Message, laying.width, boxRows, focused)
	}
	return unmarked(nil)
}

// radios are choices as Radio, a row each, the one chosen starred; its label marked where the keys stand on it.
func (form letterForm) radios(choices []compose.Choice, field letter.Field, focused bool) laidForm {
	laid := unmarked(nil)
	for index, choice := range choices {
		chosen := choice.Value == form.fields.ValueOf(field)
		laid.lines = append(laid.lines, append(line{gapRun(0)}, radioRuns(choice.Label, chosen)...))
		if chosen && focused {
			laid.focus = groundRow{line: index, columns: columnSpan{start: radioWidth(), end: radioWidth() + textWidth(choice.Label)}}
		}
	}
	return laid
}

// currencyRow is the salary's currencies as Radio in a row (DESIGN.md, Form), after the word before them, each a
// control's gap from the one before; the one chosen marked where the keys stand on the currency.
func (form letterForm) currencyRow(currency compose.SalaryCurrency, focused bool) laidForm {
	row := line{gapRun(0), plainRun(currency.Label, kindMuted)}
	laid := unmarked(nil)
	for index, choice := range currency.Choices {
		gap := look.Cell2
		if index == 0 {
			gap = spaceWidth
		}
		row = append(row, gapRun(gap))
		chosen := choice.Value == form.fields.Currency
		if chosen && focused {
			start := runsWidth(row) + radioWidth()
			laid.focus = groundRow{line: 0, columns: columnSpan{start: start, end: start + textWidth(choice.Label)}}
		}
		row = append(row, radioRuns(choice.Label, chosen)...)
	}
	laid.lines = []line{row}
	return laid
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

// messageBox is the message in a quiet frame as wide as the form's words (DESIGN.md, The TUI): the last rows of its
// lines a box of so many rows shows, as a terminal breaks them, the reader typing after them.
func messageBox(message string, width, boxRows int, focused bool) laidForm {
	inside := messageInside(width)
	rows := wrappedRows(message, inside)
	shown := rows[max(len(rows)-boxRows, 0):]
	edge := strings.Repeat(frameAcross, max(width-sides*textWidth(frameDown), 0))
	laid := unmarked([]line{{gapRun(0), plainRun(frameTopLeft+edge+frameTopRight, kindQuietLine)}})
	for row := range boxRows {
		text := ""
		if row < len(shown) {
			text = shown[row]
		}
		laid.lines = append(laid.lines, line{
			gapRun(0), plainRun(frameDown, kindQuietLine), gapRun(formPadding), plainRun(padded(text, inside), kindText), gapRun(formPadding),
			plainRun(frameDown, kindQuietLine),
		})
	}
	laid.lines = append(laid.lines, line{gapRun(0), plainRun(frameBottomLeft+edge+frameBottomRight, kindQuietLine)})
	laid.caret = spot{line: len(shown), column: textWidth(frameDown) + formPadding + textWidth(shown[len(shown)-1])}
	laid.typing = focused
	return laid
}

// messageInside is how wide the lines of the message's box run inside its frame and its air.
func messageInside(width int) int {
	return max(width-sides*(textWidth(frameDown)+formPadding), cursorWidth)
}

// wrappedRows are a text's lines as a box of a width shows them, each broken where it reaches the box's edge, after its
// last space there, as an editor wraps a line, its spaces kept; the last has room after it for the cursor, on a row of
// its own where the last line fills its row.
func wrappedRows(text string, width int) []string {
	rows := []string{}
	for paragraph := range strings.SplitSeq(text, lineEnd) {
		rows = append(rows, brokenRows(paragraph, width)...)
	}
	if textWidth(rows[len(rows)-1]) >= width {
		rows = append(rows, "")
	}
	return rows
}

// brokenRows are a line broken into rows of a width: after the last space of a row that runs past it, or where it ends
// in a word as wide as the row; a letter whole on the row it starts on; one empty row for an empty line.
func brokenRows(paragraph string, width int) []string {
	rows, row, used := []string{}, "", 0
	for rest := paragraph; rest != ""; {
		letter, letterWidth := ansi.FirstGraphemeCluster(rest, ansi.GraphemeWidth)
		rest = rest[len(letter):]
		if used > 0 && used+letterWidth > width {
			kept, carried := row, ""
			if cut := strings.LastIndex(row, space); cut >= 0 {
				kept, carried = row[:cut+len(space)], row[cut+len(space):]
			}
			rows, row, used = append(rows, kept), carried, textWidth(carried)
		}
		row, used = row+letter, used+letterWidth
	}
	return append(rows, row)
}

// foot is the form's foot, in one place on every question (DESIGN.md, Form): the privacy line, then the buttons at
// the right, Skip on an optional question and Next, its words Send on the last question and the busy words while the
// letter goes, faint while it waits; in the message, the key that sends from it at the left.
func (form letterForm) foot(laying layout) laidForm {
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
	hint := line{gapRun(0)}
	if _, isMessage := form.question(form.asked).Answer.(compose.MessageAnswer); isMessage {
		hint = append(hint, plainRun(sendKey, kindStrong), plainRun(space+sendHint, kindFaint))
	}
	return buttonsRow(hint, append(buttons, next), laying.width).under(laying.fill(textWords(words.FormPrivacy, kindMuted), 0))
}

// sentSaid is what a letter sent says (DESIGN.md, FormStates): ✓, then what happened and where the answer goes; and
// under it Close, the keys on it.
func (form letterForm) sentSaid(laying layout) laidForm {
	words := form.frame.Words
	said := laying.continued(line{gapRun(0), plainRun(look.DoneMark+space, kindDoneMark)}, textWords(words.FormSent.Fill(form.sent.Mail()), kindText), 0)
	closing := buttonsRow(line{gapRun(0)}, []formButton{{words: words.FormClose, kind: kindQuietButton, focused: true}}, laying.width)
	return unmarked(said).followedBy(closing)
}

// formButton is a button at the form's foot: its words, the kind they are, and whether the keys stand on it.
type formButton struct {
	words   string
	kind    kind
	focused bool
}

// buttonsRow is a row of buttons at the right of a width, a control's gap between each two, after what stands at its
// left; the button the keys stand on marked.
func buttonsRow(left line, buttons []formButton, width int) laidForm {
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
	laid := unmarked([]line{append(append(slices.Clone(left), gapRun(offset-runsWidth(left))), runs...)})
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
// panel's ground, a cell of air either side, the stop the keys stand on underlined in the accent.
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
	return paintedForm{window: paint.framed(paint.windowHeading(title, inner), rows, inner), caret: caret, typing: laid.typing}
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
		if focus.holds(used) {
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

// underlined is a look underlined as the keys mark what they stand on: in the accent, or in its words' own colour
// where it stands on the accent, as the primary button does, which would hide an underline of its colour.
func (paint paint) underlined(style lipgloss.Style) lipgloss.Style {
	if style.GetBackground() == paint.pointedUnderline {
		return style.Underline(true)
	}
	return style.Underline(true).UnderlineColor(paint.pointedUnderline)
}
