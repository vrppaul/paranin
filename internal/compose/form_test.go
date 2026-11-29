package compose

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/letter"
)

// formOfTheFixtures is the form of the fixture site in its own language, and the profile's offer it reads.
func formOfTheFixtures(test *testing.T) Form {
	test.Helper()
	return SiteOf(Prepare(fixtures.LoadedContent(test)), publicOnTheDay()).Own.Frame.Form
}

// The form asks the fields of a letter in the order the letter reads them, the currency's among the salary's.
func TestTheFormAsksInTheOrderTheLetterReads(test *testing.T) {
	asked := []letter.Field{}
	for _, question := range formOfTheFixtures(test).Questions {
		asked = append(asked, question.Field)
	}
	want := slices.DeleteFunc(letter.All(), func(field letter.Field) bool { return field == letter.FieldCurrency })
	if !slices.Equal(asked, want) {
		test.Errorf("the form asks %v, want %v", asked, want)
	}
}

// The salary is asked by the offer's brackets, each by its low end as a letter holds it, of a letter about the offer's
// subject, then in the offer's currencies.
func TestTheSalaryIsAskedByTheOffersSteps(test *testing.T) {
	form := formOfTheFixtures(test)
	asked := form.Questions[slices.IndexFunc(form.Questions, func(question Question) bool { return question.Field == letter.FieldSalary })]
	salary, isSalary := asked.Answer.(SalaryAnswer)
	if !isSalary {
		test.Fatalf("the salary is answered by %T, want a SalaryAnswer", asked.Answer)
	}
	if salary.AskedOf != form.Offer.SalaryAbout {
		test.Errorf("the salary is asked of %q, want the offer's %q", salary.AskedOf, form.Offer.SalaryAbout)
	}
	values := []string{}
	for _, choice := range salary.Brackets {
		values = append(values, choice.Value)
	}
	wantValues := []string{}
	for _, bracket := range form.Offer.Brackets {
		wantValues = append(wantValues, strconv.Itoa(bracket.Low))
	}
	if !slices.Equal(values, wantValues) {
		test.Errorf("the salary is asked by the values %q, want the offer's low ends %q", values, wantValues)
	}
	currencies := []string{}
	for _, choice := range salary.Currency.Choices {
		currencies = append(currencies, choice.Value)
	}
	if !slices.Equal(currencies, form.Offer.Currencies) {
		test.Errorf("the salary is asked in %q, want the offer's currencies %q", currencies, form.Offer.Currencies)
	}
}

// Every problem a letter can have has words of the form's to say it, whatever field it is with.
func TestTheFormSaysEveryProblemALetterHas(test *testing.T) {
	form := formOfTheFixtures(test)
	aboutSalary := form.Offer.SalaryAbout
	cases := []struct {
		name   string
		fields letter.Fields
	}{
		{name: "nothing written", fields: letter.Fields{}},
		{name: "a mail that is none", fields: letter.Fields{Mail: "nobody"}},
		{name: "a mail too long", fields: letter.Fields{Mail: stringOf(300) + "@example.test"}},
		{name: "a name of two lines", fields: letter.Fields{Name: "two\nlines"}},
		{name: "a name too long", fields: letter.Fields{Name: stringOf(300)}},
		{name: "a subject not offered", fields: letter.Fields{About: "nothing offered"}},
		{name: "a salary that is no number", fields: letter.Fields{About: aboutSalary, Salary: "many", Currency: form.Offer.Currencies[0]}},
		{name: "a salary of no bracket", fields: letter.Fields{About: aboutSalary, Salary: "1", Currency: form.Offer.Currencies[0]}},
		{name: "a salary in no currency", fields: letter.Fields{About: aboutSalary, Salary: "1000"}},
		{name: "a salary in a currency not offered", fields: letter.Fields{About: aboutSalary, Salary: "1000", Currency: "none"}},
		{name: "a message with an escape", fields: letter.Fields{Message: "\x1b[2J"}},
		{name: "a message too long", fields: letter.Fields{Message: stringOf(6000)}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			_, problems := letter.Read(testCase.fields, form.Offer)
			if len(problems) == 0 {
				test.Errorf("the letter %+v has no problem, which the case is to say words for", testCase.fields)
			}
			for _, problem := range problems {
				if words, isSaid := form.Says(problem); !isSaid || words == "" {
					test.Errorf("the form has no words for the problem %+v of %+v", problem, testCase.fields)
				}
			}
		})
	}
}

// What a letter not sent says leads to the author's mail, which always works.
func TestALetterNotSentLeadsToTheAuthorsMail(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	form := SiteOf(Prepare(snapshot), publicOnTheDay()).Own.Frame.Form
	wantMail := document.Mail{Address: snapshot.Profile.Person.Email}
	if !linksTo(form.NotSent, wantMail) {
		test.Errorf("the words of a letter not sent = %+v, want a link to %+v", form.NotSent, wantMail)
	}
}

// The salary's hint names the period the offer's brackets are for.
func TestTheSalaryHintNamesTheOffersPeriod(test *testing.T) {
	form := formOfTheFixtures(test)
	asked := form.Questions[slices.IndexFunc(form.Questions, func(question Question) bool { return question.Field == letter.FieldSalary })]
	if !strings.Contains(asked.Hint, form.Offer.Period) {
		test.Errorf("the salary's hint = %q, want it to name the period %q", asked.Hint, form.Offer.Period)
	}
}

// linksTo is whether spans hold a link to a target.
func linksTo(spans []document.Span, target document.Target) bool {
	for _, span := range spans {
		if link, isLink := span.(document.Link); isLink && link.Target == target {
			return true
		}
	}
	return false
}

// stringOf is a text of a letter's length, one character repeated.
func stringOf(length int) string {
	return string(slices.Repeat([]byte("a"), length))
}
