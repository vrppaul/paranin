package letter

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// An outcome of every kind reads back from its JSON as it was: a letter sent with every field it holds, a letter
// refused with every problem in order, and a letter not sent for each reason.
func TestAnOutcomeReadsBackFromItsJSON(test *testing.T) {
	sent, _, _ := Read(fieldsOfARole(), offerOf(test))
	cases := []struct {
		name    string
		outcome Outcome
	}{
		{name: "sent", outcome: Sent{Letter: sent}},
		{name: "refused for one problem", outcome: Refused{First: MailMissing, Others: Problems{}}},
		{name: "refused for many", outcome: Refused{First: MailMalformed, Others: Problems{SalaryNotAChoice, MessageTooLong}}},
		{name: "not sent, too many", outcome: NotSent{Reason: TooMany}},
		{name: "not sent, not kept", outcome: NotSent{Reason: NotKept}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written, err := EncodeOutcome(testCase.outcome)
			if err != nil {
				test.Fatalf("EncodeOutcome(%+v) = %v", testCase.outcome, err)
			}
			if read, err := DecodeOutcome(written); err != nil || !reflect.DeepEqual(read, testCase.outcome) {
				test.Errorf("DecodeOutcome(%s) = %+v, %v; want %+v", written, read, err, testCase.outcome)
			}
		})
	}
}

// JSON that names no outcome, or one without what its kind holds, reads as a fault, never as an outcome; the fault
// never quotes a letter's words the JSON holds, as it reaches the site's log.
func TestJSONOfNoOutcomeIsAFault(test *testing.T) {
	cases := []struct {
		name    string
		written string
	}{
		{name: "an unknown kind", written: `{"kind":"lost","letter":{"mail":"` + fixtureMail + `"}}`},
		{name: "sent with no letter", written: `{"kind":"sent"}`},
		{name: "a letter of another form", written: `{"kind":"sent","letter":"` + fixtureMail + `"}`},
		{name: "no JSON", written: `{"kind":"sent","letter":{"mail":"` + fixtureMail},
		{name: "refused for no problem", written: `{"kind":"refused","problems":[]}`},
		{name: "refused for an unknown problem", written: `{"kind":"refused","problems":["mail-lost"]}`},
		{name: "not sent for an unknown reason", written: `{"kind":"not-sent","reason":"lost"}`},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			read, err := DecodeOutcome([]byte(testCase.written))
			if !errors.Is(err, errUnknownOutcome) || strings.Contains(err.Error(), fixtureMail) {
				test.Errorf("DecodeOutcome(%s) = %+v, %v; want %v, quoting no %q", testCase.written, read, err, errUnknownOutcome, fixtureMail)
			}
		})
	}
}
