package html

import (
	"slices"
	"strings"

	"github.com/a-h/templ"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/face/html/clientdata"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/routes"
)

// The Dialog the primary button opens (DESIGN.md, Dialog): the part the site's script finds it by, then the ids of
// the window, its title, and its close cross's tooltip, each an id of the page's own (ownID)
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

// How the form's parts are found by the site's script: the form; the words of each problem, which the script shows
// beside the question it is with, marked by the field and the kind of problem it says; and the words of a letter not
// sent, marked by why
const (
	writeFormPart = "write-form"
	problemPart   = "problem"
	notSentPart   = "not-sent"
)

// The hidden fields the site's script fills as the letter goes, how long the form's page has been open and whether
// the form came back filled (web/src/controllers/formsigns.ts), each found by its part
const (
	formOpenPart     = "form-open"
	formRestoredPart = "form-restored"
)

// How the site's script asks the form one question at a time (web/src/controllers/form.ts): each question, by its
// field and how it is answered; the line a question passed leaves, its marks of answered and skipped, its answer and
// its skipped word; the form's foot, which a letter sent hides, and its buttons that skip a question and pass it on;
// the keys that send from the message; and what a letter sent shows, with the writer's mail in it
const (
	questionPart     = "question"
	answeredPart     = "answered"
	answeredMarkPart = "answered-mark"
	skippedMarkPart  = "skipped-mark"
	answerPart       = "answer"
	skippedWordPart  = "skipped-word"
	writeFootPart    = "write-foot"
	skipPart         = "skip"
	nextPart         = "next"
	sendKeysPart     = "send-keys"
	sentPart         = "sent"
	sentMailPart     = "sent-mail"
)

// questionMarks are what the site's script finds a question by and reads of it: its part, its field, how it is
// answered, and whether a letter must answer it.
func questionMarks(question compose.Question, kind clientdata.QuestionKind) templ.Attributes {
	return templ.Attributes{
		"data-part":     questionPart,
		"data-field":    question.Field.Name(),
		"data-kind":     string(kind),
		"data-required": letter.IsRequired(question.Field),
	}
}

// The keys that send the letter from the message, as the command line names its keys, and what they do
const (
	controlKey = "ctrl"
	sendHint   = "send"
)

// How a question's parts are named, each an id of the page's own (ownID): its input `write-mail`, its hint
// `write-mail-hint`, the address offered for it `write-mail-typo`, and the words of a problem `write-mail-missing`
const (
	fieldIDOpening = "write-"
	hintIDEnding   = "-hint"
	typoIDEnding   = "-typo"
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

// An input of a line typed, as a browser offers to fill it: its type, what the browser fills it with, and the pattern
// its text is written by, none where the letter holds the field to none, which the site's script checks as the letter
// does (letter.MailPattern); and the domains its text may be a typo of, none where the field has no typo to offer
// (letter.SuggestionFor)
type lineInput struct {
	kind         string
	autocomplete string
	pattern      string
	domains      typoDomains
}

// typoDomains are the mail domains the site's script compares a typed mail with: the common ones a typed domain may be
// a typo of, and the real providers it is never corrected to, as the letter holds them.
type typoDomains struct {
	common         []string
	neverCorrected []string
}

// hasAny is whether there are domains to compare with.
func (domains typoDomains) hasAny() bool {
	return len(domains.common) > 0
}

// What stands between the domains the markup hands the script, and the parts the script finds the typo hint by: the
// hint, and the button in it that takes the address
const (
	domainsJoint = " "
	typoPart     = "typo"
	typoTakePart = "typo-take"
)

// The kinds of a line typed and what a browser fills each with (HTML, autofill): a mail and a name, as the browser
// knows the reader's; and what no field of a line has, the browser filling nothing
const (
	mailInputKind    = "email"
	textInputKind    = "text"
	mailAutocomplete = "email"
	nameAutocomplete = "name"
	noAutocomplete   = "off"
	noPattern        = ""
)

// lineInputOf is the input that asks a field on a line, as a browser offers to fill it.
func lineInputOf(field letter.Field) lineInput {
	switch field {
	case letter.FieldMail:
		return lineInput{kind: mailInputKind, autocomplete: mailAutocomplete, pattern: letter.MailPattern, domains: typoDomains{common: letter.CommonMailDomains(), neverCorrected: letter.NeverCorrectedMailDomains()}}
	case letter.FieldName:
		return lineInput{kind: textInputKind, autocomplete: nameAutocomplete, pattern: noPattern, domains: typoDomains{common: nil, neverCorrected: nil}}
	case letter.FieldAbout, letter.FieldSalary, letter.FieldCurrency, letter.FieldMessage:
	}
	return lineInput{kind: textInputKind, autocomplete: noAutocomplete, pattern: noPattern, domains: typoDomains{common: nil, neverCorrected: nil}}
}

// fieldID is the id of the input that asks a field, which its question's label names.
func fieldID(field letter.Field) string {
	return ownID(fieldIDOpening + field.Name())
}

// typoID is the id of the address offered for a question's answer, which its input is described by while it shows.
func typoID(field letter.Field) string {
	return fieldID(field) + typoIDEnding
}

// hintID is the id of a question's hint, which its inputs are described by.
func hintID(field letter.Field) string {
	return fieldID(field) + hintIDEnding
}

// problemID is the id of the words of a problem, which a field refused is described by.
func problemID(problem letter.Problem) string {
	return fieldID(problem.Field()) + problemIDJoint + string(problem.Kind())
}

// FormState is where the contact form stands as the contact page shows it (DESIGN.md, Pages): asked, sent, refused,
// or not sent; a host hands the page the state its answer to a reader is in.
//
//sumtype:decl
type FormState interface {
	formState()
}

// FormAsked is the form asked, every question empty, as a reader opens the page.
type FormAsked struct{}

// FormSent is the letter sent, and the page the reader goes back to.
type FormSent struct {
	Letter letter.Letter
	Back   document.Page
}

// FormRefused is the form handed back: the fields as the reader handed them in, and what is wrong with them.
type FormRefused struct {
	Fields  letter.Fields
	Refusal letter.Refused
}

// FormNotSent is the form handed back where its letter read but was not sent: the fields as the reader handed them
// in, and why it was not, which its words say, naming the author's mail, which always works (DESIGN.md, FormStates).
type FormNotSent struct {
	Fields letter.Fields
	Reason letter.NotTaken
}

func (FormAsked) formState()   {}
func (FormSent) formState()    {}
func (FormRefused) formState() {}
func (FormNotSent) formState() {}

// formFill is what the form shows in its fields: the answers handed in and what is wrong with them, none of either
// where it is asked; why it says its letter was not taken, none where it was or is yet to be; and whether its first
// question takes the focus as it shows, as in the Dialog, which a browser would otherwise focus by what scrolls in it
// rather than by what it asks.
type formFill struct {
	fields       letter.Fields
	problems     letter.Problems
	notSent      *letter.NotTaken
	focusesFirst bool
}

// says is whether the form says its letter was not taken for a reason.
func (fill formFill) says(reason letter.NotTaken) bool {
	return fill.notSent != nil && *fill.notSent == reason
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
	return formFill{fields: nothingHanded, problems: nil, notSent: nil, focusesFirst: focusesFirst}
}

// refuses is whether a field has a problem.
func (fill formFill) refuses(field letter.Field) bool {
	return slices.ContainsFunc(fill.problems, func(problem letter.Problem) bool { return problem.Field() == field })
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
		if problem.Field() == field {
			ids = append(ids, problemID(problem))
		}
	}
	return strings.Join(ids, describedByJoint)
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
		metadata: writer.metadataOf(head, []document.Span{document.Text{Text: around.Words.ContactPageTitle}}, nil),
		foot:     footLineOf(around, around.SSHWayTo(head), around.sessionsOf(head.Page), windows, head.Page, document.PlacesOf(composed)),
		heading:  writer.drawnTitle(head),
		lead:     contact.Kind.FormLead,
	}
}

// For is the contact page with its form in a state: asked, as a reader opens the page; refused, its answers kept and
// what is wrong with them said; sent, the letter's lines and the way back; not sent, its answers kept under the words
// that say so.
func (contact ContactPage) For(state FormState) string {
	return rendered(contact.page(contact.main(state)))
}

// main is the contact page's main part with its form in a state.
func (contact ContactPage) main(state FormState) templ.Component {
	writer := contact.writer
	switch typed := state.(type) {
	case FormAsked:
		return contact.mainOf(writer.askedForm(askedFill(false)))
	case FormSent:
		return contact.mainOf(writer.sentLetter(typed))
	case FormRefused:
		return contact.mainOf(writer.askedForm(formFill{fields: typed.Fields, problems: typed.Refusal.Problems(), notSent: nil, focusesFirst: false}))
	case FormNotSent:
		return contact.mainOf(writer.askedForm(formFill{fields: typed.Fields, problems: nil, notSent: &typed.Reason, focusesFirst: false}))
	}
	// no state but those above comes here, Go asking a return after the switch
	return templ.NopComponent
}

// backWords are the words of the way back from a letter sent to a page: the page's address, whole.
func (writer PageWriter) backWords(back document.Page) string {
	return writer.frame.Words.FormBack.Fill(writer.frame.site.Address(back, routes.FormatChosen))
}
