package inbox

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// The fixture profile's choices: a letter about a role, which a salary is asked for, and one about a project; the
// low ends of its salary's second bracket and its open one, its currency and its period
const (
	roleChoice     = "a role"
	projectChoice  = "a project"
	secondBracket  = "3000"
	openBracket    = "9000"
	fixtureMoney   = "EUR"
	fixturePeriod  = "month"
	fixtureMail    = "jane@example.test"
	fixtureName    = "Jane Hirer"
	fixtureMessage = "We have a role for you."
)

// contactOf is the contact the fixture profile offers.
func contactOf(test *testing.T) content.Contact {
	snapshot, err := content.Load(os.DirFS(fixtures.ContentFolder(test)))
	if err != nil {
		test.Fatalf("load the fixture content: %v", err)
	}
	return snapshot.Profile.Contact
}

// fieldsOfARole are the fields of a letter about a role that reads, its salary in the second bracket.
func fieldsOfARole() Fields {
	return Fields{
		Source: SourceWeb, Mail: fixtureMail, Name: fixtureName, About: roleChoice, Salary: secondBracket,
		Currency: fixtureMoney, Message: fixtureMessage,
	}
}

// leaveAsWritten changes no field.
func leaveAsWritten(*Fields) {}

// Each field is held to its rule, and a letter's problems come back by field and kind, in the order of its fields.
func TestReadingNamesEachFieldThatDoesNotRead(test *testing.T) {
	cases := []struct {
		name   string
		change func(fields *Fields)
		want   Problems
	}{
		{name: "a letter that reads", change: leaveAsWritten, want: Problems{}},
		{name: "no mail", change: func(fields *Fields) { fields.Mail = " " }, want: Problems{{Field: FieldMail, Kind: Missing}}},
		{name: "a mail of no sign", change: func(fields *Fields) { fields.Mail = "jane.example.test" }, want: Problems{{Field: FieldMail, Kind: Malformed}}},
		{name: "a mail of two signs", change: func(fields *Fields) { fields.Mail = "jane@hirer@example.test" }, want: Problems{{Field: FieldMail, Kind: Malformed}}},
		{name: "a mail of no mailbox", change: func(fields *Fields) { fields.Mail = "@example.test" }, want: Problems{{Field: FieldMail, Kind: Malformed}}},
		{name: "a mail of a domain with no dot", change: func(fields *Fields) { fields.Mail = "jane@localhost" }, want: Problems{{Field: FieldMail, Kind: Malformed}}},
		{name: "a mail of a domain that is a dot", change: func(fields *Fields) { fields.Mail = "jane@." }, want: Problems{{Field: FieldMail, Kind: Malformed}}},
		{name: "a mail with a space", change: func(fields *Fields) { fields.Mail = "jane hirer@example.test" }, want: Problems{{Field: FieldMail, Kind: Malformed}}},
		{name: "a mail with a line of its own", change: func(fields *Fields) { fields.Mail = "jane@example.test\nName: Mallory" }, want: Problems{{Field: FieldMail, Kind: Malformed}}},
		{name: "a mail with an escape", change: func(fields *Fields) { fields.Mail = "jane\x1b[2J@example.test" }, want: Problems{{Field: FieldMail, Kind: Malformed}}},
		{name: "a mail of the longest", change: func(fields *Fields) { fields.Mail = strings.Repeat("j", 241) + "@example.test" }, want: Problems{}},
		{name: "a mail too long", change: func(fields *Fields) { fields.Mail = strings.Repeat("j", 242) + "@example.test" }, want: Problems{{Field: FieldMail, Kind: TooLong}}},
		{name: "no name", change: func(fields *Fields) { fields.Name = "" }, want: Problems{}},
		{name: "a name of the longest", change: func(fields *Fields) { fields.Name = strings.Repeat("é", 100) }, want: Problems{}},
		{name: "a name too long", change: func(fields *Fields) { fields.Name = strings.Repeat("é", 101) }, want: Problems{{Field: FieldName, Kind: TooLong}}},
		{name: "a name with a line of its own", change: func(fields *Fields) { fields.Name = "Jane\nMail: mallory@example.test" }, want: Problems{{Field: FieldName, Kind: Malformed}}},
		{name: "a name with a carriage return", change: func(fields *Fields) { fields.Name = "Jane\rMail: mallory@example.test" }, want: Problems{{Field: FieldName, Kind: Malformed}}},
		{name: "a name with a separator of lines", change: func(fields *Fields) { fields.Name = "Jane Mail: mallory@example.test" }, want: Problems{{Field: FieldName, Kind: Malformed}}},
		{name: "a name with a separator of paragraphs", change: func(fields *Fields) { fields.Name = "Jane Mail: mallory@example.test" }, want: Problems{{Field: FieldName, Kind: Malformed}}},
		{name: "a name with a mark of direction", change: func(fields *Fields) { fields.Name = "Jane‮Hirer" }, want: Problems{{Field: FieldName, Kind: Malformed}}},
		{name: "about nothing chosen", change: func(fields *Fields) { fields.About, fields.Salary = "", "" }, want: Problems{}},
		{name: "about no choice", change: func(fields *Fields) { fields.About, fields.Salary = "a job", "" }, want: Problems{{Field: FieldAbout, Kind: NotAChoice}}},
		{name: "a salary for a project", change: func(fields *Fields) { fields.About = projectChoice }, want: Problems{{Field: FieldSalary, Kind: NotAChoice}}},
		{name: "a salary of no number", change: func(fields *Fields) { fields.Salary = "a lot" }, want: Problems{{Field: FieldSalary, Kind: Malformed}}},
		{name: "a salary of no bracket", change: func(fields *Fields) { fields.Salary = "3500" }, want: Problems{{Field: FieldSalary, Kind: NotAChoice}}},
		{name: "a salary of no currency", change: func(fields *Fields) { fields.Currency = "" }, want: Problems{{Field: FieldCurrency, Kind: Missing}}},
		{name: "a salary of a currency not offered", change: func(fields *Fields) { fields.Currency = "USD" }, want: Problems{{Field: FieldCurrency, Kind: NotAChoice}}},
		{name: "no message", change: func(fields *Fields) { fields.Message = "\n" }, want: Problems{{Field: FieldMessage, Kind: Missing}}},
		{name: "a message of the longest", change: func(fields *Fields) { fields.Message = strings.Repeat("ж", 5000) }, want: Problems{}},
		{name: "a message too long", change: func(fields *Fields) { fields.Message = strings.Repeat("ж", 5001) }, want: Problems{{Field: FieldMessage, Kind: TooLong}}},
		{name: "a message of lines", change: func(fields *Fields) { fields.Message = "Hello,\nwe have a role." }, want: Problems{}},
		{name: "a message of a browser's lines", change: func(fields *Fields) { fields.Message = "Hello,\r\nwe have a role." }, want: Problems{}},
		{name: "a message with an escape", change: func(fields *Fields) { fields.Message = "Hello\x1b[2J" }, want: Problems{{Field: FieldMessage, Kind: Malformed}}},
		{name: "a message with a lone carriage return", change: func(fields *Fields) { fields.Message = "Hello\rworld" }, want: Problems{{Field: FieldMessage, Kind: Malformed}}},
		{name: "a message with a tab", change: func(fields *Fields) { fields.Message = "Role:\tengineer" }, want: Problems{}},
		{name: "a name with a tab", change: func(fields *Fields) { fields.Name = "Jane\tHirer" }, want: Problems{{Field: FieldName, Kind: Malformed}}},
		{
			name: "every field wrong",
			change: func(fields *Fields) {
				*fields = Fields{Source: SourceWeb, Mail: "jane", Name: strings.Repeat("j", 101), About: "a job", Salary: secondBracket, Currency: "", Message: ""}
			},
			want: Problems{
				{Field: FieldMail, Kind: Malformed},
				{Field: FieldName, Kind: TooLong},
				{Field: FieldAbout, Kind: NotAChoice},
				{Field: FieldSalary, Kind: NotAChoice},
				{Field: FieldMessage, Kind: Missing},
			},
		},
	}
	contact := contactOf(test)
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			fields := fieldsOfARole()
			testCase.change(&fields)
			if _, got := Read(fields, contact); !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("Read(%+v) has problems %+v, want %+v", fields, got, testCase.want)
			}
		})
	}
}
