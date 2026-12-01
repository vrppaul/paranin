package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/letter"
)

// formStage is where the form's letter stands: asked, on its way, or sent, which the form then shows until it closes.
type formStage int

const (
	formAsking formStage = iota
	formSending
	formSent
)

// formStop is a stop of the form the keys stand on, as Tab goes round them (DESIGN.md, The TUI): the line a question
// passed leaves, the answer to the question asked, the salary's currency, Skip, or Next.
//
//sumtype:decl
type formStop interface {
	formStop()
}

// lineStop is the line a question passed leaves, by the field the question asks.
type lineStop struct {
	field letter.Field
}

// answerStop is the answer to the question asked, hintStop the address offered in place of a mistyped one,
// currencyStop the salary's currency, skipStop and nextStop the buttons.
type (
	answerStop   struct{}
	hintStop     struct{}
	currencyStop struct{}
	skipStop     struct{}
	nextStop     struct{}
)

func (lineStop) formStop()     {}
func (answerStop) formStop()   {}
func (hintStop) formStop()     {}
func (currencyStop) formStop() {}
func (skipStop) formStop()     {}
func (nextStop) formStop()     {}

// typoHint is the address the form offers where a mail looks mistyped (DESIGN.md, Form): the offer, empty while none
// stands, and the mail it was last made for, so Next on that mail unchanged passes it as typed and the hint never
// blocks.
type typoHint struct {
	offer      string
	offeredFor string
}

// formOutcome is what a key or a paste did in the form: nothing, a change to it, a paste cut to the room its answer
// had left, closing it, or sending its letter.
type formOutcome int

const (
	formKept formOutcome = iota
	formChanged
	formPasteCut
	formClosed
	formSend
)

// shownReason is why the letter last sent did not go, as the form says it: whether it says it, and the reason.
type shownReason struct {
	reason letter.NotTaken
	shown  bool
}

// letterForm is the form a reader writes to the author in, asked one question at a time as the page's script asks it
// (DESIGN.md, Form): the frame whose words and form it asks in, held by pointer as the session copies its model on
// each key; the question asked and those the reader passed, each of which stands as its line; what the reader has
// written, and where they type in the answer asked, where it is typed; where the keys stand; the problems said, the
// address offered for a typo, and why a letter was not sent, where it was not; where the letter stands, the number of
// its sending while it goes, so an answer to an older one is told apart; and the letter sent, once it is.
type letterForm struct {
	frame    *compose.Frame
	asked    letter.Field
	passed   []letter.Field
	fields   letter.Fields
	caret    int
	focus    formStop
	problems letter.Problems
	hint     typoHint
	notSent  shownReason
	stage    formStage
	sending  int
	sent     letter.Letter
}

// openedForm is the form as it opens, in a frame's words: its first question asked, nothing written.
func openedForm(frame *compose.Frame) letterForm {
	form := letterForm{
		frame:    frame,
		asked:    frame.Form.Questions[0].Field,
		passed:   nil,
		fields:   letter.Fields{Source: letter.SourceTerminal, Mail: "", Name: "", About: "", Salary: "", Currency: "", Message: ""},
		caret:    0,
		focus:    answerStop{},
		problems: nil,
		hint:     typoHint{offer: "", offeredFor: ""},
		notSent:  shownReason{reason: letter.NotKept, shown: false},
		stage:    formAsking,
		sending:  0,
		sent:     letter.Letter{},
	}
	return form.asking(form.asked)
}

// asking is the form asking a question, the keys on its answer and, where it is typed, the caret after what it holds;
// no address is offered for it yet.
func (form letterForm) asking(field letter.Field) letterForm {
	form.asked, form.focus, form.caret = field, answerStop{}, len(form.fields.ValueOf(field))
	form.hint.offer = ""
	return form
}

// key is the form after a key, and what the key did (DESIGN.md, The TUI): Esc or Ctrl+C closes it, the draft with
// it; while its letter goes nothing else does anything; once sent Enter closes it too; while it asks, the key does
// what it does where the keys stand, ↑ and ↓ in the message moving across the rows its box breaks it into.
func (form letterForm) key(key tea.KeyPressMsg, messageRows []textRow) (letterForm, formOutcome) {
	pressed := key.String()
	if pressed == escapeKey || pressed == interruptKey {
		return form, formClosed
	}
	switch form.stage {
	case formSending:
	case formSent:
		if pressed == enterKey {
			return form, formClosed
		}
	case formAsking:
		return form.askingKey(key, messageRows)
	}
	return form, formKept
}

// askingKey is the form after a key while it asks: Tab and Shift+Tab go round its stops; Enter presses the stop the
// keys stand on; Ctrl+D in the message does what Next does, as mail(1) ends a letter; any other key answers.
func (form letterForm) askingKey(key tea.KeyPressMsg, messageRows []textRow) (letterForm, formOutcome) {
	switch key.String() {
	case tabKey:
		return form.focusStepped(forwardStep), formChanged
	case backwardTabKey:
		return form.focusStepped(backwardStep), formChanged
	case enterKey:
		return form.entered()
	case sendKey:
		if form.typesMessage() {
			return form.next()
		}
		return form, formKept
	}
	switch form.focus.(type) {
	case answerStop:
		return form.answerKey(key, messageRows)
	case currencyStop:
		return form.chosenBy(key, letter.FieldCurrency, form.currencies())
	case lineStop, hintStop, skipStop, nextStop:
	}
	return form, formKept
}

// entered is the form after Enter: on a line its question asked again; in the message a new line at the caret; on
// Skip what Skip does; on the address offered the address taken; on Next what Next does, which waits on an optional
// question unanswered; in an answer what Next does, but skipping an optional question unanswered.
func (form letterForm) entered() (letterForm, formOutcome) {
	switch stop := form.focus.(type) {
	case lineStop:
		return form.asking(stop.field), formChanged
	case skipStop:
		return form.skipped()
	case hintStop:
		return form.offerTaken(), formChanged
	case nextStop:
		return form.next()
	case answerStop:
		if form.typesMessage() {
			if broken, whole := form.inserted(lineEnd); whole {
				return broken, formChanged
			}
			return form, formKept
		}
	case currencyStop:
	}
	return form.enteredOnQuestion()
}

// next is Next's (DESIGN.md, Form): on an optional question unanswered it waits; any other is checked as the letter's
// own rules check it, so a required one unanswered says its answer is missing, a wrong one keeps the question asked
// with what is wrong, and a right one is passed.
func (form letterForm) next() (letterForm, formOutcome) {
	if form.waits() {
		return form, formKept
	}
	question := form.question(form.asked)
	problems := letter.CheckAnswer(form.fields, fieldsAsked(question), form.frame.Form.Offer)
	if len(problems) > 0 {
		form.problems = problems
		return form, formChanged
	}
	if offered, isOffered := form.offering(question.Field); isOffered {
		return offered, formChanged
	}
	return form.passedOn()
}

// offering is the form offering the address a field may have been meant as, and whether it does: once for each answer
// the reader leaves as it is, so Next on it again passes it as typed.
func (form letterForm) offering(field letter.Field) (letterForm, bool) {
	offer, isOffer := letter.SuggestionFor(form.fields, field)
	answer := strings.TrimSpace(form.fields.ValueOf(field))
	if !isOffer || form.hint.offeredFor == answer {
		return form, false
	}
	form.hint = typoHint{offer: offer, offeredFor: answer}
	return form, true
}

// offerTaken is the form with the address offered written in the answer, the keys back on it.
func (form letterForm) offerTaken() letterForm {
	return form.changedTo(form.asked, form.hint.offer).asking(form.asked)
}

// enteredOnQuestion is Enter's in the answer: what Next does, but on an optional question unanswered what Skip does,
// since a key in the answer has no button to wait on (DESIGN.md, Form).
func (form letterForm) enteredOnQuestion() (letterForm, formOutcome) {
	if form.waits() {
		return form.skipped()
	}
	return form.next()
}

// skipped is Skip's: nothing on a required question; on an optional one what it holds forgotten, so a skip never sends
// an answer, and the question passed.
func (form letterForm) skipped() (letterForm, formOutcome) {
	question := form.question(form.asked)
	if letter.IsRequired(question.Field) {
		return form, formKept
	}
	for _, field := range fieldsAsked(question) {
		form.fields = form.fields.With(field, "")
	}
	return form.passedOn()
}

// passedOn is the form with the question asked passed: the next question the reader has not passed asked, or, where
// none is left, the letter sent.
func (form letterForm) passedOn() (letterForm, formOutcome) {
	onward, found := form.onward()
	if !found {
		form.stage = formSending
		form.problems, form.notSent.shown = nil, false
		return form, formSend
	}
	if !slices.Contains(form.passed, form.asked) {
		form.passed = append(slices.Clone(form.passed), form.asked)
	}
	return form.asking(onward), formChanged
}

// onward is the first question after the one asked that is asked and that the reader has not passed: the next, or,
// from one asked again, where they had got to; and whether there is one before the end.
func (form letterForm) onward() (letter.Field, bool) {
	questions := form.frame.Form.Questions
	asked := slices.IndexFunc(questions, func(question compose.Question) bool { return question.Field == form.asked })
	for _, later := range questions[asked+1:] {
		if form.isAsked(later) && !slices.Contains(form.passed, later.Field) {
			return later.Field, true
		}
	}
	return form.asked, false
}

// answerKey is the form after a key on the answer to the question asked: typed, as edited or its caret moved, or
// chosen, as it is answered.
func (form letterForm) answerKey(key tea.KeyPressMsg, messageRows []textRow) (letterForm, formOutcome) {
	question := form.question(form.asked)
	switch answer := question.Answer.(type) {
	case compose.LineAnswer:
		return form.typedBy(key)
	case compose.MessageAnswer:
		if moved, isMove := rowMoved(form.typing(), key.String(), messageRows); isMove {
			return form.typedTo(moved, false), formChanged
		}
		return form.typedBy(key)
	case compose.ChoiceAnswer:
		return form.chosenBy(key, question.Field, answer.Choices)
	case compose.SalaryAnswer:
		return form.chosenBy(key, question.Field, answer.Brackets)
	}
	return form, formKept
}

// typing is the answer asked as the reader types it: what it holds, and the caret.
func (form letterForm) typing() typedLine {
	return typedLine{text: form.fields.ValueOf(form.asked), caret: form.caret}
}

// typedBy is the form after a key in an answer typed: its caret moved, or the answer edited as far as its field holds
// it.
func (form letterForm) typedBy(key tea.KeyPressMsg) (letterForm, formOutcome) {
	if moved, isMove := form.typing().moved(key); isMove {
		return form.typedTo(moved, false), formChanged
	}
	longest, bounded := letter.Longest(form.asked)
	if !bounded {
		return form, formKept
	}
	edited, edit := form.typing().edited(key, longest)
	if edit != lineChanged {
		return form, formKept
	}
	return form.typedTo(edited, true), formChanged
}

// inserted is the form with a text in at the caret of the answer typed, as much of it as its field holds, and whether
// it went in whole.
func (form letterForm) inserted(text string) (letterForm, bool) {
	longest, bounded := letter.Longest(form.asked)
	if !bounded {
		return form, false
	}
	typed, whole := form.typing().inserted(text, longest)
	return form.typedTo(typed, true), whole
}

// typedTo is the form with the answer typed as a line holds it, caret and all; where its text changed, what was wrong
// with the field said no more.
func (form letterForm) typedTo(typed typedLine, changed bool) letterForm {
	form.caret = typed.caret
	if changed {
		form = form.changedTo(form.asked, typed.text)
	}
	return form
}

// The breaks a pasted text may end its lines with, as terminals paste them: a carriage return and a line feed, a
// carriage return alone, and a line feed
const carriageReturn = "\r"

// pasted is the form with a text pasted in at the caret of the line or the message the keys stand on, as much of it
// as the answer's field holds, as a browser's maxlength takes a paste, and what the paste did. Each of its breaks is
// one: the message keeps them as its lines, and its tabs, as a letter keeps them; a line takes each break and each tab
// as a space, as a name wrapped where it was copied from reads. Each other letter is kept where a terminal shows it as
// it is. Nothing is pasted anywhere else.
func (form letterForm) pasted(text string) (letterForm, formOutcome) {
	if form.stage != formAsking || form.focus != formStop(answerStop{}) || !typedAnswer(form.question(form.asked).Answer) {
		return form, formKept
	}
	breaks := strings.NewReplacer(carriageReturn+lineEnd, lineEnd, carriageReturn, lineEnd)
	joint, kept := space, shownLetterTabAsSpace
	if form.typesMessage() {
		joint, kept = lineEnd, shownLetterOrTab
	}
	lines := strings.Split(breaks.Replace(text), lineEnd)
	for index, line := range lines {
		lines[index] = strings.Map(kept, line)
	}
	pasted, whole := form.inserted(strings.Join(lines, joint))
	if !whole {
		return pasted, formPasteCut
	}
	return pasted, formChanged
}

// chosenBy is the form after a key on a choice: j and k, or the arrows, choose the choice after the one chosen, or
// before it, round from the last to the first; where none is chosen, the keys standing on the first, j chooses it and
// k the last.
func (form letterForm) chosenBy(key tea.KeyPressMsg, field letter.Field, choices []compose.Choice) (letterForm, formOutcome) {
	step, isStep := choiceSteps()[key.String()]
	if !isStep || len(choices) == 0 {
		return form, formKept
	}
	chosen := slices.IndexFunc(choices, func(choice compose.Choice) bool { return choice.Value == form.fields.ValueOf(field) })
	if chosen == noChoice && step == backwardStep {
		chosen = 0
	}
	return form.changedTo(field, choices[wrapped(chosen+step, len(choices))].Value), formChanged
}

// The place among a question's choices of the one chosen, where none is
const noChoice = -1

// choiceSteps are the keys that choose among a question's choices, and the step each takes.
func choiceSteps() map[string]int {
	return map[string]int{
		downKey: forwardStep, downArrow: forwardStep, rightArrow: forwardStep,
		upKey: backwardStep, upArrow: backwardStep, leftArrow: backwardStep,
	}
}

// changedTo is the form with a field holding a value, what was wrong with the field said no more.
func (form letterForm) changedTo(field letter.Field, value string) letterForm {
	form.fields = form.fields.With(field, value)
	form.hint.offer = ""
	form.problems = slices.DeleteFunc(slices.Clone(form.problems), func(problem letter.Problem) bool { return problem.Field() == field })
	return form
}

// answered is the form as what came of its letter leaves it (DESIGN.md, FormStates): sent, which it shows until it
// closes; refused, the words of each problem shown and the question of its first problem asked again; or not sent, the
// words for why shown, and Next sending again.
func (form letterForm) answered(outcome letter.Outcome) letterForm {
	form.stage = formAsking
	switch typed := outcome.(type) {
	case letter.Sent:
		form.stage, form.sent = formSent, typed.Letter
	case letter.Refused:
		form.problems = typed.Problems()
		return form.asking(compose.AskedIn(typed.First))
	case letter.NotSent:
		form.notSent = shownReason{reason: typed.Reason, shown: true}
	}
	return form
}

// focusStepped is the form with the keys a stop on or back, round its stops.
func (form letterForm) focusStepped(step int) letterForm {
	stops := form.stops()
	at := max(slices.Index(stops, form.focus), 0)
	form.focus = stops[wrapped(at+step, len(stops))]
	return form
}

// stops are the stops of the form, in the order Tab goes round them, as the page's focus goes: the line of each
// question passed, the answer to the question asked, the address offered for it, its currency where it is the salary,
// Skip on an optional question, and Next.
func (form letterForm) stops() []formStop {
	stops := []formStop{}
	for _, line := range form.lines() {
		stops = append(stops, lineStop{field: line.Field})
	}
	stops = append(stops, answerStop{})
	if form.hint.offer != "" {
		stops = append(stops, hintStop{})
	}
	question := form.question(form.asked)
	if _, isSalary := question.Answer.(compose.SalaryAnswer); isSalary {
		stops = append(stops, currencyStop{})
	}
	if !letter.IsRequired(question.Field) {
		stops = append(stops, skipStop{})
	}
	return append(stops, nextStop{})
}

// lines are the lines of the questions that stand as their lines, each passed and asked, but the one asked again now,
// as the letter written so far answers them.
func (form letterForm) lines() []compose.Line {
	lines := form.frame.Form.Lines(form.written())
	return slices.DeleteFunc(lines, func(line compose.Line) bool {
		return line.Field == form.asked || !slices.Contains(form.passed, line.Field)
	})
}

// written is the letter as the reader has written it so far, read against the offer, whatever is wrong with it.
func (form letterForm) written() letter.Letter {
	written, _, _ := letter.Read(form.fields, form.frame.Form.Offer)
	return written
}

// question is the question of the form that asks a field.
func (form letterForm) question(field letter.Field) compose.Question {
	questions := form.frame.Form.Questions
	return questions[slices.IndexFunc(questions, func(question compose.Question) bool { return question.Field == field })]
}

// isAsked is whether the form asks a question at all: the salary only of the subject it is asked of.
func (form letterForm) isAsked(question compose.Question) bool {
	salary, isSalary := question.Answer.(compose.SalaryAnswer)
	return !isSalary || form.fields.About == salary.AskedOf
}

// answers is whether the reader has answered a question: the field it asks holds more than spaces. A salary's bracket
// answers it, a currency chosen with none is no answer, as the letter reads it.
func (form letterForm) answers(question compose.Question) bool {
	return strings.TrimSpace(form.fields.ValueOf(question.Field)) != ""
}

// waits is whether Next waits, its words faint: on an optional question unanswered, so Skip and Next never do one
// thing (DESIGN.md, Form).
func (form letterForm) waits() bool {
	question := form.question(form.asked)
	return !letter.IsRequired(question.Field) && !form.answers(question)
}

// sends is whether Next sends the letter: where no question follows the one asked.
func (form letterForm) sends() bool {
	_, follows := form.onward()
	return !follows
}

// typesMessage is whether the keys stand in the message, where Enter starts a new line.
func (form letterForm) typesMessage() bool {
	_, isMessage := form.question(form.asked).Answer.(compose.MessageAnswer)
	return isMessage && form.focus == formStop(answerStop{})
}

// currencies are the currencies the salary is offered in.
func (form letterForm) currencies() []compose.Choice {
	salary, _ := form.question(letter.FieldSalary).Answer.(compose.SalaryAnswer)
	return salary.Currency.Choices
}

// fieldsAsked are the fields of a letter a question asks: the salary's bracket and its currency, or its one field.
func fieldsAsked(question compose.Question) []letter.Field {
	if _, isSalary := question.Answer.(compose.SalaryAnswer); isSalary {
		return []letter.Field{letter.FieldSalary, letter.FieldCurrency}
	}
	return []letter.Field{question.Field}
}

// typedAnswer is whether a question is answered by typing: on a line or in lines.
func typedAnswer(answer compose.Answer) bool {
	switch answer.(type) {
	case compose.LineAnswer, compose.MessageAnswer:
		return true
	case compose.ChoiceAnswer, compose.SalaryAnswer:
	}
	return false
}
