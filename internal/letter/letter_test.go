package letter

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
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

// offerOf is what the fixture profile's contact offers.
func offerOf(test *testing.T) Offer {
	snapshot, err := content.Load(os.DirFS(fixtures.ContentFolder(test)))
	if err != nil {
		test.Fatalf("load the fixture content: %v", err)
	}
	return OfferOf(snapshot.Profile.Contact)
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
		{name: "a salary for a project is passed over", change: func(fields *Fields) { fields.About = projectChoice }, want: Problems{}},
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
				{Field: FieldMessage, Kind: Missing},
			},
		},
	}
	offer := offerOf(test)
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			fields := fieldsOfARole()
			testCase.change(&fields)
			if _, got := Read(fields, offer); !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("Read(%+v) has problems %+v, want %+v", fields, got, testCase.want)
			}
		})
	}
}

// A letter hands over each field as it was written, and its salary as the bracket chosen with the currency and
// period; none where the writer left the field empty or chose no salary.
func TestALetterHandsOverEachFieldHeld(test *testing.T) {
	cases := []struct {
		name       string
		fields     Fields
		wantSalary Salary
		wantAsked  bool
	}{
		{
			name:       "a role with a salary",
			fields:     fieldsOfARole(),
			wantSalary: Salary{Low: 3000, High: 5000, Currency: fixtureMoney, Period: fixturePeriod}, wantAsked: true,
		},
		{
			name:       "a role past the soft maximum",
			fields:     Fields{Source: SourceTerminal, Mail: fixtureMail, Name: "", About: roleChoice, Salary: openBracket, Currency: fixtureMoney, Message: fixtureMessage},
			wantSalary: Salary{Low: 9000, High: 0, Currency: fixtureMoney, Period: fixturePeriod}, wantAsked: true,
		},
		{
			name:       "a project, whose salary the form hides",
			fields:     Fields{Source: SourceWeb, Mail: fixtureMail, Name: "", About: projectChoice, Salary: secondBracket, Currency: fixtureMoney, Message: fixtureMessage},
			wantSalary: Salary{},
		},
		{
			name:       "a mail and a message alone",
			fields:     Fields{Source: SourceWeb, Mail: fixtureMail, Name: "", About: "", Salary: "", Currency: "", Message: fixtureMessage},
			wantSalary: Salary{},
		},
		{
			name:       "a role with no salary chosen",
			fields:     Fields{Source: SourceWeb, Mail: fixtureMail, Name: "", About: roleChoice, Salary: "", Currency: "", Message: fixtureMessage},
			wantSalary: Salary{},
		},
		{
			name:       "a currency sent with no salary",
			fields:     Fields{Source: SourceWeb, Mail: fixtureMail, Name: "", About: roleChoice, Salary: "", Currency: fixtureMoney, Message: fixtureMessage},
			wantSalary: Salary{},
		},
	}
	offer := offerOf(test)
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			letter, problems := Read(testCase.fields, offer)
			if len(problems) > 0 {
				test.Fatalf("Read(%+v) has problems %+v, want none", testCase.fields, problems)
			}
			want := handedOver{
				source: testCase.fields.Source, mail: testCase.fields.Mail, name: testCase.fields.Name,
				about: testCase.fields.About, message: testCase.fields.Message, salary: testCase.wantSalary,
				isAsked: testCase.wantAsked,
			}
			if got := handedOverBy(letter); got != want {
				test.Errorf("Read(%+v) hands over %+v, want %+v", testCase.fields, got, want)
			}
		})
	}
}

// handedOver is what a letter's getters give, its salary as a bracket chosen or none.
type handedOver struct {
	source  Source
	mail    string
	name    string
	about   string
	message string
	salary  Salary
	isAsked bool
}

func handedOverBy(letter Letter) handedOver {
	salary, isAsked := letter.Salary()
	return handedOver{
		source: letter.Source(), mail: letter.Mail(), name: letter.Name(), about: letter.About(),
		message: letter.Message(), salary: salary, isAsked: isAsked,
	}
}

// A value a face fills a field with reads back from that field alone, each other field kept.
func TestAFieldFilledReadsBackAlone(test *testing.T) {
	const filled = "filled"
	cases := []struct {
		field Field
		want  Fields
	}{
		{field: FieldMail, want: Fields{Source: SourceWeb, Mail: filled, Name: fixtureName, About: roleChoice, Salary: secondBracket, Currency: fixtureMoney, Message: fixtureMessage}},
		{field: FieldName, want: Fields{Source: SourceWeb, Mail: fixtureMail, Name: filled, About: roleChoice, Salary: secondBracket, Currency: fixtureMoney, Message: fixtureMessage}},
		{field: FieldAbout, want: Fields{Source: SourceWeb, Mail: fixtureMail, Name: fixtureName, About: filled, Salary: secondBracket, Currency: fixtureMoney, Message: fixtureMessage}},
		{field: FieldSalary, want: Fields{Source: SourceWeb, Mail: fixtureMail, Name: fixtureName, About: roleChoice, Salary: filled, Currency: fixtureMoney, Message: fixtureMessage}},
		{field: FieldCurrency, want: Fields{Source: SourceWeb, Mail: fixtureMail, Name: fixtureName, About: roleChoice, Salary: secondBracket, Currency: filled, Message: fixtureMessage}},
		{field: FieldMessage, want: Fields{Source: SourceWeb, Mail: fixtureMail, Name: fixtureName, About: roleChoice, Salary: secondBracket, Currency: fixtureMoney, Message: filled}},
	}
	for _, testCase := range cases {
		test.Run(testCase.field.Name(), func(test *testing.T) {
			if got := fieldsOfARole().With(testCase.field, filled); got != testCase.want {
				test.Errorf("With(%s, %q) = %+v, want %+v", testCase.field.Name(), filled, got, testCase.want)
			}
		})
	}
}

// A letter holds each field as it was written but trimmed, its stray bytes read as no character and the lines of its
// message a line feed's each, a tab kept.
func TestALetterHoldsEachFieldCleaned(test *testing.T) {
	cases := []struct {
		name        string
		mail        string
		author      string
		message     string
		wantAuthor  string
		wantMessage string
	}{
		{name: "spaces round each field", mail: " jane@example.test\n", author: " Jane Hirer ", message: "\n We have a role for you. \n", wantAuthor: fixtureName, wantMessage: fixtureMessage},
		{name: "bytes of no character", mail: fixtureMail, author: "Jane\xffHirer", message: "Hello\xc3", wantAuthor: "Jane�Hirer", wantMessage: "Hello�"},
		{name: "a browser's lines", mail: fixtureMail, author: "", message: "Hello,\r\nwe have a role.", wantAuthor: "", wantMessage: "Hello,\nwe have a role."},
		{name: "a message pasted with tabs", mail: fixtureMail, author: "", message: "Role:\tengineer\nPlace:\tremote", wantAuthor: "", wantMessage: "Role:\tengineer\nPlace:\tremote"},
	}
	offer := offerOf(test)
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			fields := Fields{Source: SourceWeb, Mail: testCase.mail, Name: testCase.author, About: "", Salary: "", Currency: "", Message: testCase.message}
			letter, problems := Read(fields, offer)
			if len(problems) > 0 {
				test.Fatalf("Read(%+v) has problems %+v, want none", fields, problems)
			}
			if letter.Mail() != fixtureMail || letter.Name() != testCase.wantAuthor || letter.Message() != testCase.wantMessage {
				test.Errorf("Read(%+v) holds %q, %q, %q; want %q, %q, %q", fields, letter.Mail(), letter.Name(), letter.Message(),
					fixtureMail, testCase.wantAuthor, testCase.wantMessage)
			}
		})
	}
}

// A letter written as JSON reads back as the same letter, and a record a check would refuse reads back as written,
// since a check made stricter later must never strand a letter kept.
func TestALetterReadsBackFromItsJSON(test *testing.T) {
	written, problems := Read(fieldsOfARole(), offerOf(test))
	if len(problems) > 0 {
		test.Fatalf("Read has problems %+v, want none", problems)
	}
	encoded, err := json.Marshal(written)
	if err != nil {
		test.Fatalf("write %+v as JSON: %v", written, err)
	}
	var back Letter
	if err := json.Unmarshal(encoded, &back); err != nil || !reflect.DeepEqual(back, written) {
		test.Errorf("%q reads back as %+v, %v; want %+v", encoded, back, err, written)
	}
	openFields := fieldsOfARole().With(FieldSalary, openBracket)
	open, problems := Read(openFields, offerOf(test))
	if len(problems) > 0 {
		test.Fatalf("Read(%+v) has problems %+v, want none", openFields, problems)
	}
	encodedOpen, err := json.Marshal(open)
	if err != nil {
		test.Fatalf("write %+v as JSON: %v", open, err)
	}
	var openBack Letter
	if err := json.Unmarshal(encodedOpen, &openBack); err != nil || !reflect.DeepEqual(openBack, open) {
		test.Errorf("%q reads back as %+v, %v; want %+v", encodedOpen, openBack, err, open)
	}
	var stricter Letter
	if err := json.Unmarshal([]byte(`{"source":"web","mail":"jane","message":""}`), &stricter); err != nil || stricter.Mail() != "jane" {
		test.Errorf("a record a check would refuse reads as %+v, %v; want it read as written", stricter, err)
	}
}

// The salary's range is offered in four steps of equal width from its minimum to its soft maximum, and one open past
// it, each step's top the next one's bottom.
func TestTheSalaryStepsEvenlyFromItsMinimumAndOpensPastItsSoftMaximum(test *testing.T) {
	cases := []struct {
		name    string
		softMax int
		want    []Bracket
	}{
		{
			name: "a span four steps divide", softMax: 9000,
			want: []Bracket{{Low: 1000, High: 3000}, {Low: 3000, High: 5000}, {Low: 5000, High: 7000}, {Low: 7000, High: 9000}, {Low: 9000, High: 0}},
		},
		{
			name: "a span four steps do not divide", softMax: 2001,
			want: []Bracket{{Low: 1000, High: 1250}, {Low: 1250, High: 1500}, {Low: 1500, High: 1750}, {Low: 1750, High: 2001}, {Low: 2001, High: 0}},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			contact := content.Contact{About: nil, Salary: content.Salary{For: roleChoice, Min: 1000, SoftMax: testCase.softMax, Currencies: nil, Period: ""}}
			if got := OfferOf(contact).Brackets; !slices.Equal(got, testCase.want) {
				test.Errorf("the brackets of a range up to %d are %+v, want %+v", testCase.softMax, got, testCase.want)
			}
		})
	}
}
