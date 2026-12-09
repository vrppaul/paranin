package html

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/routes"
)

// The attributes a test reads the form by: the way a form sends, where it sends to, a field's name and value, the
// button's command and what it runs it on, whether a field is refused, the field a problem's words are about and the
// kind of problem they say, whether a choice is chosen or a part hidden, and why a letter's words say it was not sent
const (
	methodAttribute     = "method"
	actionAttribute     = "action"
	fieldNameAttribute  = "name"
	valueAttribute      = "value"
	commandAttribute    = "command"
	commandForAttribute = "commandfor"
	invalidAttribute    = "aria-invalid"
	problemFieldKey     = "data-field"
	problemKindKey      = "data-problem"
	checkedAttribute    = "checked"
	hiddenPartAttribute = "hidden"
	reasonAttribute     = "data-reason"
	maxLengthAttribute  = "maxlength"
	patternAttribute    = "pattern"
	domainsAttribute    = "data-domains"

	neverCorrectedAttribute = "data-never-corrected"
)

// What a form sends a letter by, and what aria-invalid says of a field refused
const (
	postMethod = "post"
	refused    = "true"
)

// The tags of a form's parts: the form, a field, a message's box and the window it stands in
const (
	formTag     = "form"
	inputTag    = "input"
	textareaTag = "textarea"
	dialogTag   = "dialog"
)

// The fields a letter is read from where a test hands some in, and the project whose page a letter sent leads back to
const (
	refusedMail = "nobody"
	keptMail    = "mira@example.test"
	keptMessage = "Hello, Pavel."
	backProject = "tidy-tool"
)

// The primary button opens the Dialog on every page that shows it, the résumé's first screen, the experience and a
// project's page, and the Dialog's form posts to the contact page. Every page of a document holds the Dialog in its
// frame, one with no such button too; the 404 page, and the contact page, which draws the form itself, hold
// none.
func TestThePrimaryButtonOpensTheFormThatPostsToTheContactPage(test *testing.T) {
	pages := framedPagesOf(test)
	contactPath := routes.Path(document.PageOf(document.PageContact), routes.FormatChosen)
	cases := []struct {
		name    string
		page    string
		dialogs int
		buttons int
	}{
		{name: "the résumé's first screen", page: pages.resumeOpening, dialogs: 1, buttons: 1},
		{name: "the experience", page: pages.resumeTab, dialogs: 1, buttons: 1},
		{name: "a project's page", page: pages.project, dialogs: 1, buttons: 1},
		{name: "a post's page", page: pages.post, dialogs: 1, buttons: 0},
		{name: "the contact page", page: pages.contact, dialogs: 0, buttons: 0},
		{name: "the 404 page", page: pages.missing, dialogs: 0, buttons: 0},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			root := parsedPage(test, testCase.page)
			dialogs := partsNamed(root, writePart)
			if len(dialogs) != testCase.dialogs {
				test.Fatalf("the page holds %d dialogs, want %d", len(dialogs), testCase.dialogs)
			}
			openers := elementsWhere(root, func(node *xhtml.Node) bool { return attributeOf(node, commandAttribute) == showModalCommand })
			opened := attributesOf(openers, commandForAttribute)
			wantOpened := slices.Repeat(attributesOf(dialogs, idAttribute), testCase.buttons)
			if !slices.Equal(opened, wantOpened) {
				test.Errorf("the page's buttons open %q, want %q", opened, wantOpened)
			}
			for _, dialog := range dialogs {
				form := soleElement(test, elementsNamed(dialog, formTag), formTag)
				if method, action := attributeOf(form, methodAttribute), attributeOf(form, actionAttribute); method != postMethod || action != contactPath {
					test.Errorf("the dialog's form sends by %q to %q, want by %q to %q", method, action, postMethod, contactPath)
				}
			}
		})
	}
}

// The form names each field as a letter names it, by which a host reads the letter from what a browser sends, and the
// trap a bot fills and the fields the page's script says how the letter was written in by the names a host knows them
// by; the contact page's form as the Dialog's.
func TestTheFormNamesEachFieldAsTheLetterDoes(test *testing.T) {
	want := []string{letter.TrapName, letter.FormOpenName, letter.FormRestoredName}
	for _, field := range letter.All() {
		want = append(want, field.Name())
	}
	slices.Sort(want)
	cases := []struct {
		name string
		page string
	}{
		{name: "the dialog", page: framedPagesOf(test).resumeOpening},
		{name: "the contact page", page: contactPageOf(test).For(FormAsked{})},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			form := soleElement(test, elementsNamed(parsedPage(test, testCase.page), formTag), formTag)
			names := slices.Compact(slices.Sorted(slices.Values(attributesOf(fieldsOf(form), fieldNameAttribute))))
			if !slices.Equal(names, want) {
				test.Errorf("the form names its fields %q, want %q", names, want)
			}
		})
	}
}

// The form bounds each field the letter holds to a length as the letter does, so a browser stops a reader before the
// letter would be refused for it; a field held to the choices offered has no bound of length.
func TestTheFormBoundsEachFieldAsTheLetterDoes(test *testing.T) {
	form := soleElement(test, elementsNamed(parsedPage(test, contactPageOf(test).For(FormAsked{})), formTag), formTag)
	for _, field := range letter.All() {
		test.Run(field.Name(), func(test *testing.T) {
			longest, isBounded := letter.Longest(field)
			want := slices.Repeat([]string{strconv.Itoa(longest)}, len(fieldsNamed(form, field.Name())))
			bounds := attributesOf(fieldsNamed(form, field.Name()), maxLengthAttribute)
			wantBounds := map[bool][]string{true: want, false: slices.Repeat([]string{""}, len(want))}[isBounded]
			if !slices.Equal(bounds, wantBounds) {
				test.Errorf("the form bounds %q to %q, want %q", field.Name(), bounds, wantBounds)
			}
		})
	}
}

// The form holds the mail to the pattern the letter holds it to, so the site's script finds a wrong address as the host
// would; no other field has one.
func TestTheFormWritesTheMailPatternOfTheLetter(test *testing.T) {
	form := soleElement(test, elementsNamed(parsedPage(test, contactPageOf(test).For(FormAsked{})), formTag), formTag)
	for _, field := range letter.All() {
		test.Run(field.Name(), func(test *testing.T) {
			patterns := attributesOf(fieldsNamed(form, field.Name()), patternAttribute)
			want := slices.Repeat([]string{""}, len(patterns))
			if field == letter.FieldMail {
				want = []string{letter.MailPattern}
			}
			if !slices.Equal(patterns, want) {
				test.Errorf("the form writes the patterns %q for %q, want %q", patterns, field.Name(), want)
			}
		})
	}
}

// The form hands the site's script the mail domains its typo hint compares a mail with, the common ones and those never
// corrected, once, under the mail.
func TestTheFormHandsTheScriptTheMailDomains(test *testing.T) {
	root := parsedPage(test, contactPageOf(test).For(FormAsked{}))
	hints := partsNamed(root, typoPart)
	if len(hints) != 1 {
		test.Fatalf("the form has %d typo hints, want 1", len(hints))
	}
	if got, want := strings.Fields(attributeOf(hints[0], domainsAttribute)), letter.CommonMailDomains(); !slices.Equal(got, want) {
		test.Errorf("the typo hint holds the domains %q, want %q", got, want)
	}
	if got, want := strings.Fields(attributeOf(hints[0], neverCorrectedAttribute)), letter.NeverCorrectedMailDomains(); !slices.Equal(got, want) {
		test.Errorf("the typo hint holds the domains never corrected %q, want %q", got, want)
	}
}

// A letter refused comes back on the contact page with each field refused marked and its problem's words shown, and
// every answer as it was handed in.
func TestARefusedLetterMarksItsFieldsAndKeepsItsAnswers(test *testing.T) {
	contact := contactPageOf(test)
	offer := siteOnTheDay(fixtures.LoadedContent(test)).Own.Frame.Form.Offer
	fields := letter.Fields{
		Source: letter.SourceWeb, Mail: refusedMail, Name: "", About: offer.About[0], Salary: "", Currency: "", Message: keptMessage,
	}
	_, refusal, _ := letter.Read(fields, offer)
	form := soleElement(test, elementsNamed(parsedPage(test, contact.For(FormRefused{Fields: fields, Refusal: refusal})), formTag), formTag)
	mail := soleElement(test, fieldsNamed(form, letter.FieldMail.Name()), letter.FieldMail.Name())
	if value, invalid := attributeOf(mail, valueAttribute), attributeOf(mail, invalidAttribute); value != refusedMail || invalid != refused {
		test.Errorf("the mail refused reads %q, refused %q, want %q, refused %q", value, invalid, refusedMail, refused)
	}
	message := soleElement(test, fieldsNamed(form, letter.FieldMessage.Name()), letter.FieldMessage.Name())
	if text, invalid := textContent(message), attributeOf(message, invalidAttribute); text != keptMessage || invalid == refused {
		test.Errorf("the message reads %q, refused %q, want %q, not refused", text, invalid, keptMessage)
	}
	chosen := attributesOf(elementsWhere(form, func(node *xhtml.Node) bool {
		return attributeOf(node, fieldNameAttribute) == letter.FieldAbout.Name() && hasAttribute(node, checkedAttribute)
	}), valueAttribute)
	if !slices.Equal(chosen, []string{fields.About}) {
		test.Errorf("the form keeps %q chosen of what it is about, want %q", chosen, []string{fields.About})
	}
	for _, problem := range refusal.Problems() {
		said := soleElement(test, elementsWhere(form, func(node *xhtml.Node) bool {
			return attributeOf(node, problemFieldKey) == problem.Field().Name() && attributeOf(node, problemKindKey) == string(problem.Kind())
		}), "the words of "+problem.Field().Name()+" "+string(problem.Kind()))
		if hasAttribute(said, hiddenPartAttribute) {
			test.Errorf("the words of the problem %+v stand hidden, want them shown", problem)
		}
	}
}

// A letter read but not sent comes back on the contact page with every answer as it was handed in, under the words of
// why it was not, the others hidden, as the form asked holds them all.
func TestALetterNotSentKeepsItsAnswersUnderItsWords(test *testing.T) {
	fields := letter.Fields{Source: letter.SourceWeb, Mail: keptMail, Name: "", About: "", Salary: "", Currency: "", Message: keptMessage}
	cases := []struct {
		name  string
		state FormState
		value string
		shown []string
	}{
		{name: "too many", state: FormNotSent{Fields: fields, Reason: letter.TooMany}, value: keptMail, shown: []string{letter.TooMany.Name()}},
		{name: "not kept", state: FormNotSent{Fields: fields, Reason: letter.NotKept}, value: keptMail, shown: []string{letter.NotKept.Name()}},
		{name: "asked", state: FormAsked{}, value: "", shown: []string{}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			form := soleElement(test, elementsNamed(parsedPage(test, contactPageOf(test).For(testCase.state)), formTag), formTag)
			mail := soleElement(test, fieldsNamed(form, letter.FieldMail.Name()), letter.FieldMail.Name())
			shown := attributesOf(slices.DeleteFunc(partsNamed(form, notSentPart), func(said *xhtml.Node) bool {
				return hasAttribute(said, hiddenPartAttribute)
			}), reasonAttribute)
			if value := attributeOf(mail, valueAttribute); value != testCase.value || !slices.Equal(shown, testCase.shown) {
				test.Errorf("the mail reads %q and the words of %q show, want %q and %q", value, shown, testCase.value, testCase.shown)
			}
		})
	}
}

// A letter sent shows on the contact page with a way back to the page the host hands it.
func TestASentLetterLeadsBackToThePageHanded(test *testing.T) {
	offer := siteOnTheDay(fixtures.LoadedContent(test)).Own.Frame.Form.Offer
	sent, _, _ := letter.Read(letter.Fields{Source: letter.SourceWeb, Mail: "mira@example.test", Message: keptMessage}, offer)
	back := projectPage(backProject)
	main := mainOf(test, contactPageOf(test).For(FormSent{Letter: sent, Back: back}))
	want := routes.Path(back, routes.FormatChosen)
	if links := addressesOf(main); !slices.Contains(links, want) {
		test.Errorf("the page of a letter sent leads to %q, want %q among them", links, want)
	}
}

// contactPageOf is the fixture site's contact page, as the HTML face writes it.
func contactPageOf(test *testing.T) ContactPage {
	return fixtureWriter(test).ContactPage(siteOnTheDay(fixtures.LoadedContent(test)).Contact)
}

// fieldsOf are the fields of a form a browser sends, in document order.
func fieldsOf(form *xhtml.Node) []*xhtml.Node {
	return elementsWhere(form, func(node *xhtml.Node) bool { return node.Data == inputTag || node.Data == textareaTag })
}

// fieldsNamed are the fields of a form by a name, in document order.
func fieldsNamed(form *xhtml.Node, name string) []*xhtml.Node {
	return slices.DeleteFunc(fieldsOf(form), func(node *xhtml.Node) bool { return attributeOf(node, fieldNameAttribute) != name })
}
