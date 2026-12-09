// Package letter is what a hirer's letter holds and how each field is checked, with no file and no network: the form
// asks its questions and the inbox keeps and delivers a letter by the one list of fields read here.
package letter

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/vrppaul/paranin/internal/content"
)

// The longest each field may be: a mail address in bytes, as RFC 5321 bounds a path; a name and a message in
// characters, enough for any name and for a letter of a page or two
const (
	longestMail    = 254
	longestName    = 100
	longestMessage = 5000
)

// What a mail address is written with: the one sign between its mailbox and its domain, and the dot a domain has
// between its labels
const (
	mailSign  = "@"
	domainDot = "."
)

// The characters the mail pattern refuses anywhere in an address, written as \x escapes, which a browser's pattern
// attribute reads as the code point: the controls and the space, which are ASCII alone.
const (
	mailRefused = `\x00-\x20\x7f`
	// mailCharacter is one character a mailbox or a domain may hold
	mailCharacter = `[^@` + mailRefused + `]`
	// domainLetter is one that is no dot, so a domain's dot has one on each side
	domainLetter = `[^.@` + mailRefused + `]`
)

// MailPattern is what a plausible mail address is written like, for a browser's pattern attribute: one mailbox before
// one sign, then a domain with a dot that has a character other than a dot somewhere before it and after it, dots round
// the domain allowed, and no ASCII white space or control anywhere. A browser may let through an address with a
// Unicode space or a character that breaks a line, which the pattern does not name; the server refuses it at send,
// as the check of an address does (isPlausibleMail), which the page's pattern and the Go check agree with on every
// address of testdata/mails.json. The pattern is not anchored: the attribute anchors it itself.
const MailPattern = mailCharacter + `+@\.*` + domainLetter + mailCharacter + `*\.` + mailCharacter + `*` + domainLetter + `\.*`

// What a text that is no UTF-8 is read as, each of its stray bytes
const strayByte = string(utf8.RuneError)

// How a message's lines are broken: by a line feed, as the inbox keeps and sends them, and by a carriage return and a
// line feed, as a browser sends a form's text of several lines (HTML, "constructing the form data set")
const (
	lineBreak        = "\n"
	browserLineBreak = "\r\n"
)

// The one character a message may hold beyond what a value of the content may
const tab = '\t'

// Source is where a letter was written: on the web page or in the terminal, over ssh. It is written as the inbox
// keeps it.
type Source string

const (
	SourceWeb      Source = "web"
	SourceTerminal Source = "terminal"
)

// Fields are what a face hands over of a letter, each as the reader wrote or chose it, and as a host hands them to the
// part that keeps letters, in JSON.
type Fields struct {
	Source Source `json:"source"`
	Mail   string `json:"mail"`
	Name   string `json:"name"`
	About  string `json:"about"`
	// Salary is the low end of the bracket chosen, in decimal digits, as the face offers each of contact.salary's
	// brackets by its low end; empty where none is. A low end names a bracket whatever the profile adds or moves,
	// where a place among them would name another once it did.
	Salary   string `json:"salary"`
	Currency string `json:"currency"`
	Message  string `json:"message"`
}

// Field is the field of a letter a problem is with.
type Field int

const (
	FieldMail Field = iota
	FieldName
	FieldAbout
	FieldSalary
	FieldCurrency
	FieldMessage
)

// The names of a letter's fields as a face's form and a host read them, each the field in lower case
const (
	mailName     = "mail"
	nameName     = "name"
	aboutName    = "about"
	salaryName   = "salary"
	currencyName = "currency"
	messageName  = "message"
)

// Name is the field's name, which a face's form names the field's input by and a host reads the field by.
func (field Field) Name() string {
	switch field {
	case FieldMail:
		return mailName
	case FieldName:
		return nameName
	case FieldAbout:
		return aboutName
	case FieldSalary:
		return salaryName
	case FieldCurrency:
		return currencyName
	case FieldMessage:
		return messageName
	}
	return ""
}

// TrapName is the name of a field a face's form holds that no reader sees and a bot fills: a host takes a letter that
// fills it for a bot's. A bot fills a field named for a website most readily.
const TrapName = "website"

// FormOpenName is the name of a hidden field a face's form holds, empty, which the page's script fills as the letter
// goes: how long the page the form stands on has been open, in whole milliseconds. A host believes a long time, so a
// letter from a tab restored after a while, whose page opens a new visit, is never judged too soon; a form posted
// with no script, or a bot posting straight, says nothing.
const FormOpenName = "open_ms"

// NotTaken is why a letter that reads was not taken, which an inbox says and a face words.
type NotTaken int

const (
	// TooMany is a letter past the rate of its client or of everyone's
	TooMany NotTaken = iota
	// NotKept is a letter its file did not keep, full or not written
	NotKept
)

// Reasons are every reason a letter that reads may not be taken, in the order a face says them.
func Reasons() []NotTaken {
	return []NotTaken{TooMany, NotKept}
}

// The names of the reasons a letter was not taken, as a face marks the words of each and a host names it to a script
const (
	tooManyName = "too-many"
	notKeptName = "not-kept"
)

// Name is the reason's name, which a face marks its words by and a host names it to the page's script by.
func (reason NotTaken) Name() string {
	switch reason {
	case TooMany:
		return tooManyName
	case NotKept:
		return notKeptName
	}
	return ""
}

// Problem is what is wrong with one field of a letter: each a letter may have, in the order of its fields, and no
// other, so a face words every one.
type Problem int

const (
	MailMissing Problem = iota
	MailMalformed
	MailTooLong
	NameMalformed
	NameTooLong
	AboutNotAChoice
	SalaryMalformed
	SalaryNotAChoice
	CurrencyMissing
	CurrencyNotAChoice
	MessageMissing
	MessageMalformed
	MessageTooLong
	// problemCount ends the list, no problem itself: a problem added before it is one AllProblems counts
	problemCount
)

// AllProblems are every problem a letter may have, in the order of its fields.
func AllProblems() []Problem {
	problems := make([]Problem, 0, problemCount)
	for problem := range problemCount {
		problems = append(problems, problem)
	}
	return problems
}

// Field is the field the problem is with.
func (problem Problem) Field() Field {
	switch problem {
	case MailMissing, MailMalformed, MailTooLong:
		return FieldMail
	case NameMalformed, NameTooLong:
		return FieldName
	case AboutNotAChoice:
		return FieldAbout
	case SalaryMalformed, SalaryNotAChoice:
		return FieldSalary
	case CurrencyMissing, CurrencyNotAChoice:
		return FieldCurrency
	case MessageMissing, MessageMalformed, MessageTooLong:
		return FieldMessage
	case problemCount:
	}
	// only the list's end, which is no problem, comes here, Go asking a return after the switch
	return FieldMail
}

// Kind is what is wrong with the problem's field.
func (problem Problem) Kind() ProblemKind {
	switch problem {
	case MailMissing, CurrencyMissing, MessageMissing:
		return ProblemKindMissing
	case MailMalformed, NameMalformed, SalaryMalformed, MessageMalformed:
		return ProblemKindMalformed
	case MailTooLong, NameTooLong, MessageTooLong:
		return ProblemKindTooLong
	case AboutNotAChoice, SalaryNotAChoice, CurrencyNotAChoice:
		return ProblemKindNotAChoice
	case problemCount:
	}
	// only the list's end, which is no problem, comes here, Go asking a return after the switch
	return ProblemKindMissing
}

// problemNameJoin joins a problem's field's name and its kind's into the problem's name.
const problemNameJoin = "-"

// Name is the problem's name, its field's and its kind's, as an outcome's JSON names it: one name each, as no two
// problems are of one field and one kind.
func (problem Problem) Name() string {
	return problem.Field().Name() + problemNameJoin + string(problem.Kind())
}

// Problems are what is wrong with a letter, in the order of its fields; none where it reads.
type Problems []Problem

// Outcome is what came of a letter a hirer wrote, which an inbox says and a host or a face answers them by: sent,
// refused for its problems, or not sent for a reason. A letter kept is sent, whatever comes of its delivery.
//
//sumtype:decl
type Outcome interface {
	outcome()
}

// Sent is a letter kept, which the adapters deliver.
type Sent struct {
	Letter Letter
}

// Refused is a letter with problems, which its writer mends: the first, in the order of its fields, and the others
// after it, so a letter refused has one at least.
type Refused struct {
	First  Problem
	Others Problems
}

// Problems are every problem of a letter refused, the first first.
func (refused Refused) Problems() Problems {
	return append(Problems{refused.First}, refused.Others...)
}

// NotSent is a letter that reads and was not kept, and why.
type NotSent struct {
	Reason NotTaken
}

func (Sent) outcome()    {}
func (Refused) outcome() {}
func (NotSent) outcome() {}

// Bracket is one step of the salary offered: a Salary's low and high ends, a zero high end being open as Salary says.
type Bracket struct {
	Low  int `json:"low"`
	High int `json:"high"`
}

// Offer is what the form offers, which a letter is held to, and which a host hands the part that keeps letters, in
// JSON, with the letter.
type Offer struct {
	About       []string  `json:"about"`
	SalaryAbout string    `json:"salaryAbout"`
	Brackets    []Bracket `json:"brackets"`
	Currencies  []string  `json:"currencies"`
	Period      string    `json:"period"`
}

// OfferOf is what the profile's contact offers, the salary's range in steps.
func OfferOf(contact content.Contact) Offer {
	salary := contact.Salary
	return Offer{
		About: contact.About, SalaryAbout: salary.For, Brackets: bracketsOf(salary),
		Currencies: salary.Currencies, Period: salary.Period,
	}
}

// bracketsOf are the steps a salary's range is offered in, lowest first: content.ClosedBrackets of equal width from
// its minimum to its soft maximum, and one open past it.
func bracketsOf(salary content.Salary) []Bracket {
	span := salary.SoftMax - salary.Min
	brackets := make([]Bracket, 0, content.ClosedBrackets+1)
	for step := range content.ClosedBrackets {
		low := salary.Min + span*step/content.ClosedBrackets
		high := salary.Min + span*(step+1)/content.ClosedBrackets
		brackets = append(brackets, Bracket{Low: low, High: high})
	}
	return append(brackets, Bracket{Low: salary.SoftMax, High: 0})
}

// All are the fields of a letter in the order it reads them, so an adapter writes a letter by walking them through a
// switch that names each: a field added is a fault of every adapter that does not say what it does with it.
func All() []Field {
	return []Field{FieldMail, FieldName, FieldAbout, FieldSalary, FieldCurrency, FieldMessage}
}

// Longest is the most a field may hold before Read finds it too long, a mail in bytes, a name and a message in
// characters; and whether the field is held so, where the others are held to the choices offered.
func Longest(field Field) (int, bool) {
	switch field {
	case FieldMail:
		return longestMail, true
	case FieldName:
		return longestName, true
	case FieldMessage:
		return longestMessage, true
	case FieldAbout, FieldSalary, FieldCurrency:
	}
	return 0, false
}

// MissingOf is the problem a field has that a letter must hold, where it is empty, and whether a letter must hold it:
// Read finds it missing. A salary's currency is asked only once a salary is chosen, so no letter requires it of
// itself.
func MissingOf(field Field) (Problem, bool) {
	switch field {
	case FieldMail:
		return MailMissing, true
	case FieldMessage:
		return MessageMissing, true
	case FieldName, FieldAbout, FieldSalary, FieldCurrency:
	}
	var notRequired Problem
	return notRequired, false
}

// IsRequired is whether a letter must hold the field, which a face marks as it asks.
//
//wrapper:names a field's being required, which a face asks by, apart from the problem an empty one has
func IsRequired(field Field) bool {
	_, required := MissingOf(field)
	return required
}

// Salary is the salary a letter asks for: a bracket of the profile's range from its low end to its high end, or from
// its low end up where the high end is zero, in a currency, over a period.
type Salary struct {
	Low      int    `json:"low"`
	High     int    `json:"high,omitzero"`
	Currency string `json:"currency"`
	Period   string `json:"period"`
}

// IsOpen is whether the salary runs from its low end up with no end.
func (salary Salary) IsOpen() bool {
	return salary.High == 0
}

// Letter is a letter read and checked, which an inbox keeps and its adapters deliver.
type Letter struct {
	facts facts
}

// facts are what a letter holds, written once, with the names it is kept under as JSON.
type facts struct {
	Source  Source  `json:"source"`
	Mail    string  `json:"mail"`
	Name    string  `json:"name,omitempty"`
	About   string  `json:"about,omitempty"`
	Salary  *Salary `json:"salary,omitempty"`
	Message string  `json:"message"`
}

// Source is where the letter was written.
func (letter Letter) Source() Source {
	return letter.facts.Source
}

// Mail is the address a reply reaches the writer at.
func (letter Letter) Mail() string {
	return letter.facts.Mail
}

// Name is the writer's name, empty where none is given.
func (letter Letter) Name() string {
	return letter.facts.Name
}

// About is what the letter is about, empty where the writer chose nothing.
func (letter Letter) About() string {
	return letter.facts.About
}

// Salary is the salary the letter asks for, and whether it asks for one.
func (letter Letter) Salary() (Salary, bool) {
	if letter.facts.Salary == nil {
		return Salary{Low: 0, High: 0, Currency: "", Period: ""}, false
	}
	return *letter.facts.Salary, true
}

// Message is what the writer says.
func (letter Letter) Message() string {
	return letter.facts.Message
}

// TextOf is what the letter holds of a field it holds as text; empty for the salary and its currency, which it holds
// as a Salary.
func (letter Letter) TextOf(field Field) string {
	switch field {
	case FieldMail:
		return letter.facts.Mail
	case FieldName:
		return letter.facts.Name
	case FieldAbout:
		return letter.facts.About
	case FieldMessage:
		return letter.facts.Message
	case FieldSalary, FieldCurrency:
	}
	return ""
}

// MarshalJSON writes the letter's facts, each as it is held.
func (letter Letter) MarshalJSON() ([]byte, error) {
	encoded, err := json.Marshal(letter.facts)
	if err != nil {
		return nil, fmt.Errorf("write the letter as JSON: %w", err)
	}
	return encoded, nil
}

// UnmarshalJSON reads a letter an inbox kept. It checks nothing: the inbox wrote the letter from one Read checked, and
// a check made stricter later must never strand a letter kept.
func (letter *Letter) UnmarshalJSON(encoded []byte) error {
	if err := json.Unmarshal(encoded, &letter.facts); err != nil {
		return fmt.Errorf("read a letter from JSON: %w", err)
	}
	return nil
}

// Read is the letter of the fields a face hands over, each trimmed, held to what the offer holds it to: its refusal
// for what is wrong with it, and whether anything is. A host hands an inbox a letter only where nothing is.
func Read(fields Fields, offer Offer) (Letter, Refused, bool) {
	fields = cleanedFields(fields)
	problems, salary := checkFields(fields, All(), offer)
	letter := Letter{facts: facts{
		Source: fields.Source, Mail: fields.Mail, Name: fields.Name, About: fields.About, Salary: salary,
		Message: fields.Message,
	}}
	if len(problems) == 0 {
		// a letter that reads is refused for nothing, so its refusal is never read
		var nothingRefused Refused
		return letter, nothingRefused, false
	}
	return letter, Refused{First: problems[0], Others: problems[1:]}, true
}

// AsIfTaken is what a letter kept from the inbox as a bot's is answered with: refused for its problems, as the inbox
// refuses a letter, else sent, so its sender cannot tell it from a letter the inbox took.
func AsIfTaken(fields Fields, offer Offer) Outcome {
	written, refusal, refused := Read(fields, offer)
	if refused {
		return refusal
	}
	return Sent{Letter: written}
}

// CheckAnswer is what is wrong with the fields of the questions asked, in the order asked, none where they read: the
// check Read makes of each field, made when a face's reader passes a question rather than when the letter is sent. The
// salary's question is asked as FieldSalary, which holds the currency it belongs to.
func CheckAnswer(fields Fields, asked []Field, offer Offer) Problems {
	problems, _ := checkFields(cleanedFields(fields), asked, offer)
	return problems
}

// checkFields is what is wrong with the asked fields of cleaned fields, and the salary they ask for where FieldSalary
// is asked and reads.
func checkFields(fields Fields, asked []Field, offer Offer) (Problems, *Salary) {
	problems := Problems{}
	var salary *Salary
	for _, field := range asked {
		if field == FieldSalary {
			var salaryProblems Problems
			salary, salaryProblems = salaryOf(fields, offer)
			problems = append(problems, salaryProblems...)
			continue
		}
		problems.check(fields, field, offer)
	}
	return problems, salary
}

// check adds what is wrong with one field of cleaned fields but the salary, which salaryOf reads with its currency.
func (problems *Problems) check(fields Fields, field Field, offer Offer) {
	if missing, required := MissingOf(field); required && fields.ValueOf(field) == "" {
		problems.add(missing)
		return
	}
	switch field {
	case FieldMail:
		problems.checkMail(fields.Mail)
	case FieldName:
		problems.checkName(fields.Name)
	case FieldAbout:
		problems.checkAbout(fields.About, offer.About)
	case FieldMessage:
		problems.checkMessage(fields.Message)
	case FieldSalary, FieldCurrency:
		// read with the salary, which the currency belongs to
	}
}

// ValueOf is what a face handed over for a field, which a face's form shows again where the letter is refused.
func (fields Fields) ValueOf(field Field) string {
	switch field {
	case FieldMail:
		return fields.Mail
	case FieldName:
		return fields.Name
	case FieldAbout:
		return fields.About
	case FieldSalary:
		return fields.Salary
	case FieldCurrency:
		return fields.Currency
	case FieldMessage:
		return fields.Message
	}
	return ""
}

// With is the fields with one of them holding a value, as a face's form fills them in one by one.
func (fields Fields) With(field Field, value string) Fields {
	switch field {
	case FieldMail:
		fields.Mail = value
	case FieldName:
		fields.Name = value
	case FieldAbout:
		fields.About = value
	case FieldSalary:
		fields.Salary = value
	case FieldCurrency:
		fields.Currency = value
	case FieldMessage:
		fields.Message = value
	}
	return fields
}

// cleanedFields are the fields as they are read: each cleaned, a message's lines a line feed's each.
func cleanedFields(fields Fields) Fields {
	return Fields{
		Source:   fields.Source,
		Mail:     cleaned(fields.Mail),
		Name:     cleaned(fields.Name),
		About:    cleaned(fields.About),
		Salary:   cleaned(fields.Salary),
		Currency: cleaned(fields.Currency),
		Message:  cleaned(strings.ReplaceAll(fields.Message, browserLineBreak, lineBreak)),
	}
}

// cleaned is a field as it is read: its stray bytes read as no character, its spaces round it cut.
func cleaned(field string) string {
	return strings.TrimSpace(strings.ToValidUTF8(field, strayByte))
}

func (problems *Problems) add(problem Problem) {
	*problems = append(*problems, problem)
}

// checkMail holds a mail address to one a reply could plausibly reach. net/mail's ParseAddress would take a display
// name and comments, which a reply has no use for. An empty one is Read's to find missing.
func (problems *Problems) checkMail(address string) {
	switch {
	case address == "":
		return
	case len(address) > longestMail:
		problems.add(MailTooLong)
	case !isPlausibleMail(address):
		problems.add(MailMalformed)
	}
}

// isPlausibleMail is whether an address is written as MailPattern says and holds no white space nor a character a
// reader acts on or breaks a line at, anywhere. It is code, not the pattern compiled, which would be worked out again
// by each Read and each Next, and it states the Unicode rule by unicode.IsSpace and content.BreaksLine, where a
// pattern would list the characters.
func isPlausibleMail(address string) bool {
	mailbox, domain, _ := strings.Cut(address, mailSign)
	return strings.Count(address, mailSign) == 1 && mailbox != "" &&
		strings.Contains(strings.Trim(domain, domainDot), domainDot) &&
		!strings.ContainsFunc(address, unicode.IsSpace) && !strings.ContainsFunc(address, content.BreaksLine)
}

// checkName holds a name to one line of what a reader is shown alone, so it never writes a line of its own into the
// letter the owner reads.
func (problems *Problems) checkName(name string) {
	switch {
	case utf8.RuneCountInString(name) > longestName:
		problems.add(NameTooLong)
	case strings.ContainsFunc(name, content.BreaksLine):
		problems.add(NameMalformed)
	}
}

func (problems *Problems) checkAbout(about string, choices []string) {
	if about != "" && !slices.Contains(choices, about) {
		problems.add(AboutNotAChoice)
	}
}

// checkMessage holds a message to lines of what a reader is shown alone, as the content's values of several lines
// are held, tabs among them.
func (problems *Problems) checkMessage(message string) {
	switch {
	case message == "":
		return
	case utf8.RuneCountInString(message) > longestMessage:
		problems.add(MessageTooLong)
	case strings.ContainsFunc(message, refusedInMessage):
		problems.add(MessageMalformed)
	}
}

// refusedInMessage is whether a message may not hold a character: one the content's values may not hold, but the
// tab, which a letter pasted in brings and which a terminal and Telegram only move past, breaking no line.
func refusedInMessage(character rune) bool {
	return character != tab && content.RefusedCharacter(character)
}

// salaryOf is the salary a letter asks for, none where it has a problem or the letter is about anything else, whose
// salary the form hides: it is passed over, not refused, or a reader would be refused in a field they cannot see. Its
// problems come with it: of the bracket, and of the currency a bracket chosen needs.
func salaryOf(fields Fields, offer Offer) (*Salary, Problems) {
	problems := Problems{}
	if fields.Salary == "" || fields.About != offer.SalaryAbout {
		return nil, problems
	}
	bracket, isKnown := problems.bracketOf(fields.Salary, offer.Brackets)
	isOffered := problems.checkCurrency(fields.Currency, offer.Currencies)
	if !isKnown || !isOffered {
		return nil, problems
	}
	return &Salary{Low: bracket.Low, High: bracket.High, Currency: fields.Currency, Period: offer.Period}, problems
}

// bracketOf is the bracket whose low end is written, and whether there is one.
func (problems *Problems) bracketOf(low string, brackets []Bracket) (Bracket, bool) {
	value, err := strconv.Atoi(low)
	if err != nil {
		problems.add(SalaryMalformed)
		return Bracket{Low: 0, High: 0}, false
	}
	place := slices.IndexFunc(brackets, func(bracket Bracket) bool { return bracket.Low == value })
	if place < 0 {
		problems.add(SalaryNotAChoice)
		return Bracket{Low: 0, High: 0}, false
	}
	return brackets[place], true
}

// checkCurrency is whether a salary's currency is one offered.
func (problems *Problems) checkCurrency(currency string, offered []string) bool {
	switch {
	case currency == "":
		problems.add(CurrencyMissing)
	case !slices.Contains(offered, currency):
		problems.add(CurrencyNotAChoice)
	default:
		return true
	}
	return false
}
