package compose

import (
	"slices"
	"strconv"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/words"
)

// Choice is one choice of a question: the value a letter's field holds, as the profile writes it, and its label.
type Choice struct {
	Value string
	Label string
}

// Answer is how a question is answered. A face draws each kind its own way, and a switch over every kind holds a new
// kind to a face that draws it.
//
//sumtype:decl
type Answer interface {
	answer()
}

// LineAnswer is an answer typed on one line.
type LineAnswer struct{}

// ChoiceAnswer is one of a few choices.
type ChoiceAnswer struct {
	Choices []Choice
}

// SalaryAnswer is a bracket of the salary and the currency it is in, asked only of a letter whose subject is AskedOf.
type SalaryAnswer struct {
	Brackets []Choice
	Currency SalaryCurrency
	AskedOf  string
}

// MessageAnswer is an answer of several lines.
type MessageAnswer struct{}

func (LineAnswer) answer()    {}
func (ChoiceAnswer) answer()  {}
func (SalaryAnswer) answer()  {}
func (MessageAnswer) answer() {}

// SalaryCurrency is the currency a salary is asked in, which a letter's currency field holds: its label and choices.
type SalaryCurrency struct {
	Label   string
	Choices []Choice
}

// Question is a question the form asks: the field of the letter it fills, the label that also names the answer once
// given, the question asked and its hint, how it is answered and each problem its answer may have, which the form
// Says. Whether a letter may lack it is letter.IsRequired's of its field.
type Question struct {
	Field    letter.Field
	Label    string
	Ask      string
	Hint     string
	Answer   Answer
	Problems []letter.Problem
}

// Form is what a face asks a hirer, as the profile and the letter make it. The words round it are the frame's.
type Form struct {
	// Program is the program a terminal writes a letter with, which the form's window runs on To, as mail(1)
	Program string
	// To is the author's mail, where a letter goes
	To document.Mail
	// Questions are in the order the letter reads its fields
	Questions []Question
	// NotSent is what is said where a letter that reads did not go, for each reason it may not, in their order
	NotSent []NotSentWords
	// Offer is what a letter is read against
	Offer letter.Offer
	// Privacy is the privacy notice in the form's language, by its title, which the line on privacy under the form
	// leads to
	Privacy document.Link
	// said are the words of every problem a letter may have
	said map[letter.Problem]string
}

// NotSentWords are the words of a letter not taken for a reason, naming the author's mail, which always works.
type NotSentWords struct {
	Reason letter.NotTaken
	Words  []document.Span
}

// Says is the words that say what a problem of a letter is, and what to do about it.
func (form Form) Says(problem letter.Problem) string {
	return form.said[problem]
}

// Line is a question answered, as a letter's header writes it: the field it asked, its label and the answer, empty
// where the question was skipped.
type Line struct {
	Field  letter.Field
	Label  string
	Answer string
}

// Lines are a letter's answers to the questions the form asked it, in their order, each choice by its label: the salary
// is asked only of a letter about what it is asked of.
func (form Form) Lines(sent letter.Letter) []Line {
	lines := make([]Line, 0, len(form.Questions))
	for _, question := range form.Questions {
		if salary, isSalary := question.Answer.(SalaryAnswer); isSalary && sent.About() != salary.AskedOf {
			continue
		}
		lines = append(lines, Line{Field: question.Field, Label: question.Label, Answer: answerOf(question, sent)})
	}
	return lines
}

// What stands between the parts of a salary answered: its bracket, the word before its currency and the currency
const answerSpace = " "

// answerOf is what a letter answers a question with, empty where it answers nothing.
func answerOf(question Question, sent letter.Letter) string {
	switch answer := question.Answer.(type) {
	case LineAnswer, MessageAnswer:
		return sent.TextOf(question.Field)
	case ChoiceAnswer:
		return labelOf(answer.Choices, sent.TextOf(question.Field))
	case SalaryAnswer:
		salary, isAsked := sent.Salary()
		if !isAsked {
			return ""
		}
		bracket := labelOf(answer.Brackets, strconv.Itoa(salary.Low))
		return bracket + answerSpace + answer.Currency.Label + answerSpace + labelOf(answer.Currency.Choices, salary.Currency)
	}
	return ""
}

// labelOf is the label of the choice of a value, empty where none has it, as a value left empty.
func labelOf(choices []Choice, value string) string {
	for _, choice := range choices {
		if choice.Value == value {
			return choice.Label
		}
	}
	return ""
}

// formOf is the form of a profile in a language's words, leading to the privacy notice in that language.
func formOf(profile content.Profile, siteWords words.Words, privacy document.Link) Form {
	offer := letter.OfferOf(profile.Contact)
	mail := profile.Person.Email
	notSent := make([]NotSentWords, 0, len(letter.Reasons()))
	for _, reason := range letter.Reasons() {
		said := notSentPhrase(siteWords, reason)
		notSent = append(notSent, NotSentWords{Reason: reason, Words: spansAround(said, document.Mail{Address: mail}, mail)})
	}
	return Form{
		Program: mailProgram, To: document.Mail{Address: mail}, Questions: questionsOf(offer, siteWords), NotSent: notSent, Offer: offer,
		Privacy: privacy, said: problemsSaid(siteWords),
	}
}

// problemsSaid are the words of every problem a letter may have, in a language's words: a table that names every
// problem (exhaustive), so a problem added to the letter is worded here before any face shows it.
func problemsSaid(siteWords words.Words) map[letter.Problem]string {
	return map[letter.Problem]string{
		letter.MailMissing:        siteWords.FormMailMissing,
		letter.MailMalformed:      siteWords.FormMailMalformed,
		letter.MailTooLong:        siteWords.FormMailTooLong,
		letter.NameMalformed:      siteWords.FormNameMalformed,
		letter.NameTooLong:        siteWords.FormNameTooLong,
		letter.AboutNotAChoice:    siteWords.FormAboutNotAChoice,
		letter.SalaryMalformed:    siteWords.FormSalaryMalformed,
		letter.SalaryNotAChoice:   siteWords.FormSalaryNotAChoice,
		letter.CurrencyMissing:    siteWords.FormCurrencyMissing,
		letter.CurrencyNotAChoice: siteWords.FormCurrencyNotAChoice,
		letter.MessageMissing:     siteWords.FormMessageMissing,
		letter.MessageMalformed:   siteWords.FormMessageMalformed,
		letter.MessageTooLong:     siteWords.FormMessageTooLong,
	}
}

// The program the form's window runs to write a letter
const mailProgram = "mail"

// notSentPhrase is what a letter not taken for a reason says, in a language's words.
func notSentPhrase(siteWords words.Words, reason letter.NotTaken) words.Phrase {
	switch reason {
	case letter.TooMany:
		return siteWords.FormTooMany
	case letter.NotKept:
		return siteWords.FormNotKept
	}
	return siteWords.FormNotKept
}

// questionsOf are the questions of a form, one for each field of a letter in the order the letter reads them, but
// the currency's, which the salary asks.
func questionsOf(offer letter.Offer, siteWords words.Words) []Question {
	questions := make([]Question, 0, len(letter.All()))
	for _, field := range letter.All() {
		if question, isAsked := questionOf(field, offer, siteWords); isAsked {
			questions = append(questions, question)
		}
	}
	return questions
}

// questionOf is the question that asks a field of a letter, and whether the field has one of its own. A switch over
// every field holds a field added to a question of its own, or to none.
func questionOf(field letter.Field, offer letter.Offer, siteWords words.Words) (Question, bool) {
	switch field {
	case letter.FieldMail:
		return Question{
			Field: field, Label: siteWords.FormMailLabel, Ask: siteWords.FormMailQuestion, Hint: siteWords.FormMailHint,
			Answer: LineAnswer{}, Problems: problemsAskedIn(field),
		}, true
	case letter.FieldName:
		return Question{
			Field: field, Label: siteWords.FormNameLabel, Ask: siteWords.FormNameQuestion, Hint: siteWords.FormNameHint,
			Answer: LineAnswer{}, Problems: problemsAskedIn(field),
		}, true
	case letter.FieldAbout:
		return Question{
			Field: field, Label: siteWords.FormAboutLabel, Ask: siteWords.FormAboutQuestion, Hint: siteWords.FormAboutHint,
			Answer: ChoiceAnswer{Choices: choicesOf(offer.About)}, Problems: problemsAskedIn(field),
		}, true
	case letter.FieldSalary:
		return salaryQuestion(offer, siteWords), true
	case letter.FieldMessage:
		return Question{
			Field: field, Label: siteWords.FormMessageLabel, Ask: siteWords.FormMessageQuestion, Hint: siteWords.FormMessageHint,
			Answer: MessageAnswer{}, Problems: problemsAskedIn(field),
		}, true
	case letter.FieldCurrency:
	}
	var unasked Question
	return unasked, false
}

// salaryQuestion is the question of the salary: its brackets, then the currency it is in. Its hint names the period the
// brackets are for.
func salaryQuestion(offer letter.Offer, siteWords words.Words) Question {
	currency := SalaryCurrency{Label: siteWords.FormCurrencyLabel, Choices: choicesOf(offer.Currencies)}
	return Question{
		Field: letter.FieldSalary, Label: siteWords.FormSalaryLabel, Ask: siteWords.FormSalaryQuestion,
		Hint:     siteWords.FormSalaryHint.Fill(offer.Period),
		Answer:   SalaryAnswer{Brackets: bracketChoices(offer.Brackets, siteWords), Currency: currency, AskedOf: offer.SalaryAbout},
		Problems: problemsAskedIn(letter.FieldSalary),
	}
}

// problemsAskedIn are the problems that stand under the question of a field, in the letter's order of them.
func problemsAskedIn(field letter.Field) []letter.Problem {
	return slices.DeleteFunc(letter.AllProblems(), func(problem letter.Problem) bool { return AskedIn(problem) != field })
}

// AskedIn is the field of the question a problem stands under, which the form asks again where a letter has it: its
// own field's, the currency's the salary's, which asks the currency.
func AskedIn(problem letter.Problem) letter.Field {
	switch field := problem.Field(); field {
	case letter.FieldCurrency:
		return letter.FieldSalary
	case letter.FieldMail, letter.FieldName, letter.FieldAbout, letter.FieldSalary, letter.FieldMessage:
		return field
	}
	// no field but those above comes here, Go asking a return after the switch
	return problem.Field()
}

// choicesOf are values the profile writes as the choices that name themselves.
func choicesOf(values []string) []Choice {
	choices := make([]Choice, 0, len(values))
	for _, value := range values {
		choices = append(choices, Choice{Value: value, Label: value})
	}
	return choices
}

// bracketChoices are the salary's brackets as choices: each by its low end, which a letter's salary holds, labelled in
// the language's words.
func bracketChoices(brackets []letter.Bracket, siteWords words.Words) []Choice {
	choices := make([]Choice, 0, len(brackets))
	for _, bracket := range brackets {
		choices = append(choices, Choice{Value: strconv.Itoa(bracket.Low), Label: bracketLabel(bracket, siteWords)})
	}
	return choices
}

// bracketLabel is a bracket as the language writes it: both its ends, or its low end alone where it has no high end.
func bracketLabel(bracket letter.Bracket, siteWords words.Words) string {
	low := siteWords.FormSalaryThousands.Fill(thousandsOf(bracket.Low))
	if bracket.High == 0 {
		return siteWords.FormSalaryOpen.Fill(low)
	}
	return siteWords.FormSalaryRange.Fill(low, siteWords.FormSalaryThousands.Fill(thousandsOf(bracket.High)))
}

// perThousand is how many units a thousand holds.
const perThousand = 1000

// How an amount in thousands is written: no exponent, as few digits as show it whole, from a 64-bit float
const (
	thousandsFormat    = 'f'
	thousandsPrecision = -1
	thousandsBits      = 64
)

// thousandsOf is an amount in thousands, with no fraction where it has none: 150000 is 150.
func thousandsOf(amount int) string {
	return strconv.FormatFloat(float64(amount)/perThousand, thousandsFormat, thousandsPrecision, thousandsBits)
}
