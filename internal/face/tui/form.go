package tui

import (
	"slices"
	"strings"
	"unicode/utf8"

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

// answerStop is the answer to the question asked, currencyStop the salary's currency, skipStop and nextStop the
// buttons.
type (
	answerStop   struct{}
	currencyStop struct{}
	skipStop     struct{}
	nextStop     struct{}
)

func (lineStop) formStop()     {}
func (answerStop) formStop()   {}
func (currencyStop) formStop() {}
func (skipStop) formStop()     {}
func (nextStop) formStop()     {}

// formOutcome is what a key did in the form: nothing, a change to it, closing it, or sending its letter.
type formOutcome int

const (
	formKept formOutcome = iota
	formChanged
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
// written; where the keys stand; the problems said and why a letter was not sent, where it was not; where the letter
// stands; and the letter sent, once it is.
type letterForm struct {
	frame    *compose.Frame
	asked    letter.Field
	passed   []letter.Field
	fields   letter.Fields
	focus    formStop
	problems letter.Problems
	notSent  shownReason
	stage    formStage
	sent     letter.Letter
}

// openedForm is the form as it opens, in a frame's words: its first question asked, nothing written.
func openedForm(frame *compose.Frame) letterForm {
	return letterForm{
		frame:    frame,
		asked:    frame.Form.Questions[0].Field,
		passed:   nil,
		fields:   letter.Fields{Source: letter.SourceTerminal, Mail: "", Name: "", About: "", Salary: "", Currency: "", Message: ""},
		focus:    answerStop{},
		problems: nil,
		notSent:  shownReason{reason: letter.NotKept, shown: false},
		stage:    formAsking,
		sent:     letter.Letter{},
	}
}

// key is the form after a key, and what the key did (DESIGN.md, The TUI): Esc or Ctrl+C closes it, the draft with
// it; while its letter goes nothing else does anything; once sent Enter closes it too; while it asks, the key does
// what it does where the keys stand.
func (form letterForm) key(key tea.KeyPressMsg) (letterForm, formOutcome) {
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
		return form.askingKey(key)
	}
	return form, formKept
}

// askingKey is the form after a key while it asks: Tab and Shift+Tab go round its stops; Enter presses the stop the
// keys stand on; Ctrl+D in the message does what Next does, as mail(1) ends a letter; any other key answers.
func (form letterForm) askingKey(key tea.KeyPressMsg) (letterForm, formOutcome) {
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
		return form.answerKey(key)
	case currencyStop:
		return form.chosenBy(key, letter.FieldCurrency, form.currencies())
	case lineStop, skipStop, nextStop:
	}
	return form, formKept
}

// entered is the form after Enter: on a line its question asked again; in the message a new line; on Skip what Skip
// does; anywhere else what Next does.
func (form letterForm) entered() (letterForm, formOutcome) {
	switch stop := form.focus.(type) {
	case lineStop:
		return form.askedAgain(stop.field), formChanged
	case skipStop:
		return form.skipped()
	case answerStop:
		if form.typesMessage() {
			return form.typed(lineEnd)
		}
	case currencyStop, nextStop:
	}
	return form.next()
}

// next is Next's (DESIGN.md, Form): on a question unanswered, a required one says its answer is missing and an
// optional one waits; an answered one is passed.
func (form letterForm) next() (letterForm, formOutcome) {
	question := form.question(form.asked)
	if form.answers(question) {
		return form.passedOn()
	}
	if !letter.IsRequired(question.Field) {
		return form, formKept
	}
	form.problems = letter.Problems{{Field: question.Field, Kind: letter.Missing}}
	return form, formChanged
}

// skipped is Skip's: nothing on a required question; on an optional one what it holds forgotten, so a skip never sends
// an answer, and the question passed.
func (form letterForm) skipped() (letterForm, formOutcome) {
	question := form.question(form.asked)
	if letter.IsRequired(question.Field) {
		return form, formKept
	}
	for _, field := range fieldsAsked(question) {
		form = form.withValue(field, "")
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
	form.asked, form.focus = onward, answerStop{}
	return form, formChanged
}

// askedAgain is the form with a question it passed asked again, the keys on its answer; the next press goes back to
// where the reader had got to.
func (form letterForm) askedAgain(field letter.Field) letterForm {
	form.asked, form.focus = field, answerStop{}
	return form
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

// answerKey is the form after a key on the answer to the question asked: a line typed or chosen, as it is answered.
func (form letterForm) answerKey(key tea.KeyPressMsg) (letterForm, formOutcome) {
	question := form.question(form.asked)
	switch answer := question.Answer.(type) {
	case compose.LineAnswer, compose.MessageAnswer:
		typed, changed := typedInto(form.fields.ValueOf(question.Field), key, longestOf(question.Field))
		return form.changedTo(question.Field, typed, changed)
	case compose.ChoiceAnswer:
		return form.chosenBy(key, question.Field, answer.Choices)
	case compose.SalaryAnswer:
		return form.chosenBy(key, question.Field, answer.Brackets)
	}
	return form, formKept
}

// typed is the form with a text added to the answer the keys stand on, as far as the field holds it.
func (form letterForm) typed(text string) (letterForm, formOutcome) {
	field := form.asked
	written := form.fields.ValueOf(field)
	if utf8.RuneCountInString(written)+utf8.RuneCountInString(text) > longestOf(field) {
		return form, formKept
	}
	return form.changedTo(field, written+text, true)
}

// pasted is the form with a text pasted into the line or the message the keys stand on, each letter a terminal shows as
// it is kept, and the breaks between its lines in the message alone; nothing anywhere else.
func (form letterForm) pasted(text string) (letterForm, formOutcome) {
	if form.stage != formAsking || form.focus != formStop(answerStop{}) || !typedAnswer(form.question(form.asked).Answer) {
		return form, formKept
	}
	lines := strings.Split(strings.ReplaceAll(text, carriageReturn+lineEnd, lineEnd), lineEnd)
	for index, line := range lines {
		lines[index] = strings.Map(shownLetter, line)
	}
	joint := space
	if form.typesMessage() {
		joint = lineEnd
	}
	return form.typed(strings.Join(lines, joint))
}

// chosenBy is the form after a key on a choice: j and k, or the arrows, choose the choice after the one chosen, or
// before it, round from the last to the first, the first or the last where none is chosen.
func (form letterForm) chosenBy(key tea.KeyPressMsg, field letter.Field, choices []compose.Choice) (letterForm, formOutcome) {
	step, isStep := choiceSteps()[key.String()]
	if !isStep || len(choices) == 0 {
		return form, formKept
	}
	chosen := slices.IndexFunc(choices, func(choice compose.Choice) bool { return choice.Value == form.fields.ValueOf(field) })
	if chosen == noChoice && step == backwardStep {
		chosen = 0
	}
	return form.changedTo(field, choices[wrapped(chosen+step, len(choices))].Value, true)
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

// changedTo is the form with a field holding a value, where a key changed it, what was wrong with the field said no
// more.
func (form letterForm) changedTo(field letter.Field, value string, changed bool) (letterForm, formOutcome) {
	if !changed {
		return form, formKept
	}
	form = form.withValue(field, value)
	form.problems = slices.DeleteFunc(slices.Clone(form.problems), func(problem letter.Problem) bool { return problem.Field == field })
	return form, formChanged
}

// withValue is the form with a field of its letter holding a value.
func (form letterForm) withValue(field letter.Field, value string) letterForm {
	switch field {
	case letter.FieldMail:
		form.fields.Mail = value
	case letter.FieldName:
		form.fields.Name = value
	case letter.FieldAbout:
		form.fields.About = value
	case letter.FieldSalary:
		form.fields.Salary = value
	case letter.FieldCurrency:
		form.fields.Currency = value
	case letter.FieldMessage:
		form.fields.Message = value
	}
	return form
}

// answered is the form as what came of its letter leaves it (DESIGN.md, FormStates): sent, which it shows until it
// closes; refused, the words of each problem shown and the first question refused asked again; or not sent, the words
// for why shown, and Next sending again.
func (form letterForm) answered(outcome letter.Outcome) letterForm {
	form.stage = formAsking
	switch typed := outcome.(type) {
	case letter.Sent:
		form.stage, form.sent = formSent, typed.Letter
	case letter.Refused:
		form.problems = typed.Problems
		first := slices.IndexFunc(form.frame.Form.Questions, func(question compose.Question) bool { return saysAny(question, typed.Problems) })
		if first < 0 {
			form.notSent = shownReason{reason: letter.NotKept, shown: true}
			return form
		}
		return form.askedAgain(form.frame.Form.Questions[first].Field)
	case letter.NotSent:
		form.notSent = shownReason{reason: typed.Reason, shown: true}
	}
	return form
}

// saysAny is whether a question has words for any of the problems.
func saysAny(question compose.Question, problems letter.Problems) bool {
	return slices.ContainsFunc(question.Problems, func(worded compose.ProblemWords) bool { return slices.Contains(problems, worded.Problem) })
}

// focusStepped is the form with the keys a stop on or back, round its stops.
func (form letterForm) focusStepped(step int) letterForm {
	stops := form.stops()
	at := max(slices.Index(stops, form.focus), 0)
	form.focus = stops[wrapped(at+step, len(stops))]
	return form
}

// stops are the stops of the form, in the order Tab goes round them, as the page's focus goes: the line of each
// question passed, the answer to the question asked, its currency where it is the salary, Skip on an optional
// question, and Next.
func (form letterForm) stops() []formStop {
	stops := []formStop{}
	for _, line := range form.lines() {
		stops = append(stops, lineStop{field: line.Field})
	}
	stops = append(stops, answerStop{})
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
	written, _ := letter.Read(form.fields, form.frame.Form.Offer)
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

// answers is whether the reader has answered a question: every field it asks holds more than spaces.
func (form letterForm) answers(question compose.Question) bool {
	return !slices.ContainsFunc(fieldsAsked(question), func(field letter.Field) bool { return strings.TrimSpace(form.fields.ValueOf(field)) == "" })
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

// longestOf is the most letters a field takes typed: the letter's bound, where it holds the field to one.
func longestOf(field letter.Field) int {
	longest, _ := letter.Longest(field)
	return longest
}

// What a pasted text may break its lines with beside a line feed, as a terminal pastes them
const carriageReturn = "\r"

// typedInto is a text after a key typed into it, and whether the key changed it: a backspace takes the last letter
// back, whole as the terminal shows it; a letter a terminal shows as it is adds itself, up to the most letters the text
// takes. Anything else, a control character among it, is passed over, so it never reaches the screen.
func typedInto(text string, key tea.KeyPressMsg, longest int) (string, bool) {
	if key.String() == backspaceKey {
		return withoutLastLetter(text), text != ""
	}
	if !printable(key.Text) || utf8.RuneCountInString(text)+utf8.RuneCountInString(key.Text) > longest {
		return text, false
	}
	return text + key.Text, true
}
