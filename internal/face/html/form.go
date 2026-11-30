package html

import (
	"slices"
	"strings"

	"github.com/a-h/templ"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/letter"
)

// The Dialog the primary button opens (DESIGN.md, Dialog), as the site's script finds it, and the ids of the page's own
// its parts are named by (ownID): the window, its title, and the words of the tooltip of the cross that closes it
const (
	writePart     = "write"
	writeDialogID = "write"
	writeTitleID  = "write-title"
	closeKeyID    = "write-close-key"
)

// The invoker commands the primary button opens the Dialog by and its cross closes it by, which the site's script runs
// itself where the browser runs none (web/src/controllers/dialog.ts), finding each button by its part
const (
	showModalCommand = "show-modal"
	closeCommand     = "close"
	writeOpenPart    = "write-open"
	writeClosePart   = "write-close"
)

// How the form's parts are found by the site's script: the form, and the words of each problem, which the script shows
// beside the question it is with, marked by the field and the kind of problem it says
const (
	writeFormPart = "write-form"
	problemPart   = "problem"
)

// The form as a terminal program asks (DESIGN.md, Form): the program the window runs to write the letter, the mark
// before a question asked, the mark before a line typed, and the mark of a question skipped where a letter sent lists
// its lines, whose questions answered stand after the tick
const (
	mailProgram = "mail"
	askedMark   = "?"
	lineMark    = "›"
	skippedMark = "–"
)

// What the ids of a question's parts are written of (ownID): what opens them, the field's name after it, then the
// ending of its hint, or the joint before the kind of a problem's words
const (
	fieldIDOpening = "write-"
	hintIDEnding   = "-hint"
	problemIDJoint = "-"
)

// What joins the ids an aria-describedby names, and what stands between a question and the word that says it is
// optional
const (
	describedByJoint = " "
	optionalSpace    = " "
)

// answerOf is a question drawn by how it is answered, with the answers a fill hands in kept and its problems said,
// taking the focus as the form shows where it is focused.
func (writer PageWriter) answerOf(question compose.Question, fill formFill, focused bool) templ.Component {
	switch answer := question.Answer.(type) {
	case compose.LineAnswer:
		return writer.lineQuestion(question, fill, focused)
	case compose.ChoiceAnswer:
		return writer.choiceQuestion(question, answer.Choices, fill, focused)
	case compose.SalaryAnswer:
		return writer.salaryQuestion(question, answer, fill, focused)
	case compose.MessageAnswer:
		return writer.messageQuestion(question, fill, focused)
	}
	return templ.NopComponent
}

// An input of a line typed, as a browser offers to fill it: its type, and what the browser fills it with
type lineInput struct {
	kind         string
	autocomplete string
}

// The kinds of a line typed and what a browser fills each with (HTML, autofill): a mail and a name, as the browser
// knows the reader's; and what no field of a line has, the browser filling nothing
const (
	mailInputKind    = "email"
	textInputKind    = "text"
	mailAutocomplete = "email"
	nameAutocomplete = "name"
	noAutocomplete   = "off"
)

// lineInputOf is the input that asks a field on a line, as a browser offers to fill it.
func lineInputOf(field letter.Field) lineInput {
	switch field {
	case letter.FieldMail:
		return lineInput{kind: mailInputKind, autocomplete: mailAutocomplete}
	case letter.FieldName:
		return lineInput{kind: textInputKind, autocomplete: nameAutocomplete}
	case letter.FieldAbout, letter.FieldSalary, letter.FieldCurrency, letter.FieldMessage:
	}
	return lineInput{kind: textInputKind, autocomplete: noAutocomplete}
}

// fieldID is the id of the input that asks a field, which its question's label names.
func fieldID(field letter.Field) string {
	return ownID(fieldIDOpening + field.Name())
}

// hintID is the id of a question's hint, which its inputs are described by.
func hintID(field letter.Field) string {
	return fieldID(field) + hintIDEnding
}

// problemID is the id of the words of a problem, which a field refused is described by.
func problemID(problem letter.Problem) string {
	return fieldID(problem.Field) + problemIDJoint + problem.Kind.Name()
}

// FormState is where the contact form stands as the contact page shows it (DESIGN.md, Pages): asked, refused, or
// sent; a host hands the page the state its answer to a reader is in.
//
//sumtype:decl
type FormState interface {
	formState()
}

// FormAsked is the form asked, every question empty, as a reader opens the page.
type FormAsked struct{}

// FormRefused is the form handed back: the fields as the reader handed them in, and what is wrong with them.
type FormRefused struct {
	Fields   letter.Fields
	Problems letter.Problems
}

// FormSent is the letter sent, and the path from the root, one of a page the site serves, the reader goes back to.
type FormSent struct {
	Letter letter.Letter
	Back   string
}

func (FormAsked) formState()   {}
func (FormRefused) formState() {}
func (FormSent) formState()    {}

// formFill is what the form shows in its fields: the answers handed in and what is wrong with them, none of either
// where it is asked; and whether its first question takes the focus as it shows, as in the Dialog, which a browser
// would otherwise focus by what scrolls in it rather than by what it asks.
type formFill struct {
	fields       letter.Fields
	problems     letter.Problems
	focusesFirst bool
}

// The place of the form's first question among its questions, and of a question's first choice among its choices
const (
	firstQuestion = 0
	firstChoice   = 0
)

// radioMarks are what a choice's input says of itself: whether the salary is asked of it, and whether it takes the
// focus as the form shows.
type radioMarks struct {
	asksSalary bool
	focused    bool
}

// askedFill is the form asked: no answer handed in and nothing wrong, its first question taking the focus as it shows
// or not.
func askedFill(focusesFirst bool) formFill {
	nothingHanded := letter.Fields{Source: "", Mail: "", Name: "", About: "", Salary: "", Currency: "", Message: ""}
	return formFill{fields: nothingHanded, problems: nil, focusesFirst: focusesFirst}
}

// refuses is whether a field has a problem.
func (fill formFill) refuses(field letter.Field) bool {
	return slices.ContainsFunc(fill.problems, func(problem letter.Problem) bool { return problem.Field == field })
}

// chose is whether a choice of a field is the one handed in.
func (fill formFill) chose(field letter.Field, choice compose.Choice) bool {
	return fill.fields.ValueOf(field) == choice.Value
}

// describedBy is what describes an input of a field of a question: the question's hint, then the words of each problem
// of the field shown.
func (fill formFill) describedBy(question compose.Question, field letter.Field) string {
	ids := []string{hintID(question.Field)}
	for _, problem := range fill.problems {
		if problem.Field == field {
			ids = append(ids, problemID(problem))
		}
	}
	return strings.Join(ids, describedByJoint)
}

// writesFrom is whether blocks hold the experience, whose end holds the primary button that opens the form.
//
//wrapper:names a page's blocks holding the primary button, which the experience's end draws
func writesFrom(blocks []document.Block) bool {
	return slices.ContainsFunc(blocks, isExperience)
}

// isExperience is whether a block is the experience.
func isExperience(block document.Block) bool {
	_, isExperience := block.(document.Experience)
	return isExperience
}

// dialogFor is the Dialog a page holds: the form's, once, where it shows the primary button that opens it, however many
// times; none elsewhere.
func (writer PageWriter) dialogFor(opensForm bool) templ.Component {
	if opensForm {
		return writer.writeDialog()
	}
	return templ.NopComponent
}

// ContactPage is the contact page for a browser (DESIGN.md, Pages), drawn in each state of its form from the parts the
// same in every state, worked out once: what the page says of itself, its foot line with one window, its title in block
// letters and the lead of a face that draws the form.
type ContactPage struct {
	writer   PageWriter
	language string
	metadata pageMetadata
	foot     footLine
	heading  templ.Component
	lead     []document.Span
}

// ContactPage is the contact page composed, as the writer draws it in its frame. Its one window is named by the page's
// title as it reads, `write me` (DESIGN.md, Pages), where a project's is named by its slug.
func (writer PageWriter) ContactPage(contact compose.Headed[document.HeadContact]) ContactPage {
	composed := contact.Document
	head := composed.Head
	around := writer.frame
	windows := []window{around.windowOf(firstWindowNumber, document.PlainText(head.Title), head.Page, head.Page)}
	return ContactPage{
		writer:   writer,
		language: head.Language,
		metadata: writer.metadataOf(head, head.Title, nil),
		foot:     footLineOf(around, around.SSHWayTo(head), around.sessionsOf(head.Page), windows, head.Page, document.PlacesOf(composed)),
		heading:  writer.drawnTitle(head),
		lead:     contact.Kind.FormLead,
	}
}

// For is the contact page with its form in a state: asked, as a reader opens the page; refused, its answers kept and
// what is wrong with them said; sent, the letter's lines and the way back.
func (contact ContactPage) For(state FormState) string {
	return rendered(contact.writer.page(contact.language, contact.metadata, contact.main(state), contact.foot, templ.NopComponent))
}

// main is the contact page's main part with its form in a state.
func (contact ContactPage) main(state FormState) templ.Component {
	writer := contact.writer
	switch typed := state.(type) {
	case FormAsked:
		return contact.mainOf(writer.askedForm(askedFill(false)))
	case FormRefused:
		return contact.mainOf(writer.askedForm(formFill{fields: typed.Fields, problems: typed.Problems, focusesFirst: false}))
	case FormSent:
		return contact.mainOf(writer.sentLetter(typed))
	}
	return templ.NopComponent
}

// backWords are the words of the way back from a letter sent to a path: the site's host and the path, the host alone
// for the site's start.
func (writer PageWriter) backWords(back string) string {
	host := writer.frame.site.Host()
	if back == writer.frame.start {
		return writer.frame.Words.FormBack.Fill(host)
	}
	return writer.frame.Words.FormBack.Fill(host + back)
}
