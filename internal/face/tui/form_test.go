package tui

import (
	"context"
	"net/netip"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
	"github.com/vrppaul/paranin/internal/letter"
)

// The client a test's session comes from, and what a test writes in the form: a mail, and a message of two lines
const (
	testClient    = "192.0.2.7"
	writtenMail   = "reader@example.test"
	messageOpens  = "Hello"
	messageCloses = "there"
)

// fakeLetters takes each letter a session's form sends, from the client it came from, and answers each with one
// outcome.
type fakeLetters struct {
	outcome  letter.Outcome
	received []receivedLetter
}

// receivedLetter is a letter the fake was handed, and the client it came from.
type receivedLetter struct {
	fields letter.Fields
	client netip.Addr
}

func (fake *fakeLetters) Receive(_ context.Context, fields letter.Fields, _ letter.Offer, client netip.Addr) letter.Outcome {
	fake.received = append(fake.received, receivedLetter{fields: fields, client: client})
	return fake.outcome
}

// sessionOf is a session a test opens, reached by a name, in a terminal of a size, on the tests' day, its letters
// answered as sent.
func sessionOf(reachedBy string, width, height int) Session {
	return sessionWith(reachedBy, width, height, &fakeLetters{outcome: letter.Sent{Letter: letter.Letter{}}, received: nil})
}

// sessionWith is a session a test opens whose letters go to a fake, from the tests' client.
func sessionWith(reachedBy string, width, height int, letters *fakeLetters) Session {
	return Session{ReachedBy: reachedBy, Width: width, Height: height, Today: fixturesite.Day(), Letters: letters, Client: netip.MustParseAddr(testClient)}
}

// writer is a session on the fixture's résumé, at a common size, whose letters go to a fake, with the form open.
func writer(test *testing.T, letters *fakeLetters) Model {
	opened := New(HoldingsOf(sessionDrawing(fixtures.LoadedContent(test), false)), sessionWith("", commonWidth, commonHeight, letters))
	return commanded(test, opened, hireCommand)
}

// fixtureFrame is the frame of the fixture site's own language, whose form a session asks.
func fixtureFrame(test *testing.T) compose.Frame {
	return sessionDrawing(fixtures.LoadedContent(test), false).Frames[document.Untranslated]
}

// askOf is the question of the fixture's form that asks a field, as the form asks it.
func askOf(test *testing.T, field letter.Field) string {
	questions := fixtureFrame(test).Form.Questions
	found := slices.IndexFunc(questions, func(question compose.Question) bool { return question.Field == field })
	if found < 0 {
		test.Fatalf("the fixture's form asks no %s", field.Name())
	}
	return questions[found].Ask
}

// wordsOf are the words the fixture's form says of a problem.
func wordsOf(test *testing.T, problem letter.Problem) string {
	words, says := fixtureFrame(test).Form.Says(problem)
	if !says {
		test.Fatalf("the fixture's form says nothing of %+v", problem)
	}
	return words
}

// toMessage is the keys that answer the mail, skip the name and what the letter is about, and write the message's
// first line, so the message is asked and holds it.
func toMessage(test *testing.T, model Model) Model {
	return typed(test, pressed(test, typed(test, model, writtenMail), "enter", "tab", "enter", "tab", "enter"), messageOpens)
}

// sentBy is a model after a key that sends the form's letter, and the message what came of it brings back, which the
// key's command answers with.
func sentBy(test *testing.T, model Model, key string) (Model, tea.Msg) {
	next, command := model.Update(keyPress(test, key))
	if command == nil {
		test.Fatalf("%s in the form sent nothing", key)
	}
	return as[Model](test, next), command()
}

// The form opens by :hire, by Tab completing it, and by a click or Enter on the primary button (DESIGN.md, The TUI),
// asking its first question.
func TestTheFormOpensByHireAndByThePrimaryButton(test *testing.T) {
	button := fixtureFrame(test).Words.WriteTo
	cases := []struct {
		name string
		open func(*testing.T, Model) Model
	}{
		{name: ":hire", open: func(test *testing.T, model Model) Model { return commanded(test, model, hireCommand) }},
		{name: "Tab completing :hire", open: func(test *testing.T, model Model) Model {
			return pressed(test, typed(test, pressed(test, model, ":"), hireCommand[:len(hireCommand)-1]), "tab", "enter")
		}},
		{name: "a click on the primary button", open: func(test *testing.T, model Model) Model { return clickedOn(test, model, button) }},
		{name: "Enter on the primary button", open: func(test *testing.T, model Model) Model {
			return pressed(test, clickedOn(test, model, button), "esc", "enter")
		}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			screen := screenOf(test, testCase.open(test, fixtureModel(test, commonWidth, commonHeight)))
			if ask := askOf(test, letter.FieldMail); !strings.Contains(screen, ask) {
				test.Errorf("after %s the screen =\n%s\nwant the form asking %q", testCase.name, screen, ask)
			}
		})
	}
}

// Esc closes the form and drops what was written in it: the form opened again asks its first question empty.
func TestEscClosesTheFormAndDropsTheDraft(test *testing.T) {
	letters := &fakeLetters{outcome: letter.Sent{Letter: letter.Letter{}}, received: nil}
	closed := pressed(test, typed(test, writer(test, letters), writtenMail), "esc")
	if screen, ask := screenOf(test, closed), askOf(test, letter.FieldMail); strings.Contains(screen, ask) {
		test.Errorf("after Esc the screen =\n%s\nwant the form closed", screen)
	}
	if screen := screenOf(test, commanded(test, closed, hireCommand)); strings.Contains(screen, writtenMail) {
		test.Errorf("the form opened again =\n%s\nwant %q dropped", screen, writtenMail)
	}
}

// Next on a required question unanswered says its answer is missing, and the question stays asked.
func TestNextOnAnEmptyRequiredQuestionSaysTheAnswerIsMissing(test *testing.T) {
	screen := screenOf(test, pressed(test, writer(test, &fakeLetters{outcome: nil, received: nil}), "enter"))
	missing := wordsOf(test, letter.Problem{Field: letter.FieldMail, Kind: letter.Missing})
	if ask := askOf(test, letter.FieldMail); !strings.Contains(screen, missing) || !strings.Contains(screen, ask) {
		test.Errorf("Next on the mail unanswered =\n%s\nwant %q under %q", screen, missing, ask)
	}
}

// Skip passes an optional question unanswered, where Next waits on it; on a required one there is no Skip, and Tab and
// Enter press Next, which refuses it.
func TestSkipPassesOnlyAnOptionalQuestion(test *testing.T) {
	cases := []struct {
		name    string
		written string
		keys    []string
		asking  letter.Field
	}{
		{name: "Tab and Enter on the mail unanswered", written: "", keys: []string{"tab", "enter"}, asking: letter.FieldMail},
		{name: "Next on the name unanswered", written: writtenMail, keys: []string{"enter", "enter"}, asking: letter.FieldName},
		{name: "Skip on the name", written: writtenMail, keys: []string{"enter", "tab", "enter"}, asking: letter.FieldAbout},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, typed(test, writer(test, &fakeLetters{outcome: nil, received: nil}), testCase.written), testCase.keys...)
			if screen, ask := screenOf(test, model), askOf(test, testCase.asking); !strings.Contains(screen, ask) {
				test.Errorf("after %s the screen =\n%s\nwant the form asking %q", testCase.name, screen, ask)
			}
		})
	}
}

// The salary is asked of the subject it is asked of alone: chosen by j, the first, it follows what the letter is about;
// any other subject goes on to the message.
func TestTheSalaryIsAskedOfItsSubjectAlone(test *testing.T) {
	cases := []struct {
		name    string
		choices []string
		asking  letter.Field
	}{
		{name: "the subject the salary is asked of", choices: []string{"j"}, asking: letter.FieldSalary},
		{name: "another subject", choices: []string{"j", "j"}, asking: letter.FieldMessage},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			aboutAsked := pressed(test, typed(test, writer(test, &fakeLetters{outcome: nil, received: nil}), writtenMail), "enter", "tab", "enter")
			screen := screenOf(test, pressed(test, pressed(test, aboutAsked, testCase.choices...), "enter"))
			if ask := askOf(test, testCase.asking); !strings.Contains(screen, ask) {
				test.Errorf("after %v on what it is about the screen =\n%s\nwant the form asking %q", testCase.choices, screen, ask)
			}
		})
	}
}

// Ctrl+D in the message sends the letter, as mail(1) ends one, where Enter starts a new line: the letter reaches where
// the session's letters go as written, from the session's client.
func TestTheSendKeyInTheMessageSendsTheLetter(test *testing.T) {
	letters := &fakeLetters{outcome: letter.Sent{Letter: letter.Letter{}}, received: nil}
	sentBy(test, typed(test, pressed(test, toMessage(test, writer(test, letters)), "enter"), messageCloses), sendKey)
	want := []receivedLetter{{
		fields: letter.Fields{
			Source: letter.SourceTerminal, Mail: writtenMail, Name: "", About: "", Salary: "", Currency: "",
			Message: messageOpens + lineEnd + messageCloses,
		},
		client: netip.MustParseAddr(testClient),
	}}
	if !slices.Equal(letters.received, want) {
		test.Errorf("Ctrl+D in the message handed over %+v, want %+v", letters.received, want)
	}
}

// What came of a letter shows in the form (DESIGN.md, FormStates): sent, where the answer goes; refused, the words of
// its problem and its question asked again; not sent, the words for why.
func TestWhatCameOfTheLetterShowsInTheForm(test *testing.T) {
	frame := fixtureFrame(test)
	malformed := letter.Problem{Field: letter.FieldMail, Kind: letter.Malformed}
	sent, _ := letter.Read(letter.Fields{Source: letter.SourceTerminal, Mail: writtenMail, Name: "", About: "", Salary: "", Currency: "", Message: messageOpens}, frame.Form.Offer)
	cases := []struct {
		name    string
		outcome letter.Outcome
		holds   []string
	}{
		{name: "sent", outcome: letter.Sent{Letter: sent}, holds: []string{frame.Words.FormSent.Fill(writtenMail)}},
		{name: "refused", outcome: letter.Refused{Problems: letter.Problems{malformed}}, holds: []string{wordsOf(test, malformed), askOf(test, letter.FieldMail)}},
		{name: "not sent, too many", outcome: letter.NotSent{Reason: letter.TooMany}, holds: []string{firstWordsOf(notSentWords(frame.Form, letter.TooMany))}},
		{name: "not sent, not kept", outcome: letter.NotSent{Reason: letter.NotKept}, holds: []string{firstWordsOf(notSentWords(frame.Form, letter.NotKept))}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			sending, answer := sentBy(test, toMessage(test, writer(test, &fakeLetters{outcome: testCase.outcome, received: nil})), sendKey)
			screen := screenOf(test, updated(test, sending, answer))
			for _, want := range testCase.holds {
				if !strings.Contains(screen, want) {
					test.Errorf("a letter %s shows\n%s\nwant %q", testCase.name, screen, want)
				}
			}
		})
	}
}

// On a common terminal of 80 columns and 24 rows the form keeps its tallest state in sight, the letter not sent after
// every question was asked: the message's box gives up rows for the words of why, and the form stays open.
func TestTheFormStaysOpenInItsTallestStateOnACommonTerminal(test *testing.T) {
	const commonTerminalWidth, commonTerminalHeight = 80, 24
	letters := &fakeLetters{outcome: letter.NotSent{Reason: letter.TooMany}, received: nil}
	opened := New(HoldingsOf(sessionDrawing(fixtures.LoadedContent(test), false)), sessionWith("", commonTerminalWidth, commonTerminalHeight, letters))
	writing := pressed(test, typed(test, commanded(test, opened, hireCommand), writtenMail), "enter", "tab", "enter", "j", "enter", "j", "tab", "j", "enter")
	sending, answer := sentBy(test, typed(test, writing, messageOpens), sendKey)
	screen := screenOf(test, updated(test, sending, answer))
	if ask := askOf(test, letter.FieldMessage); !strings.Contains(screen, ask) {
		test.Errorf("a letter not sent after every question on a terminal of %d×%d shows\n%s\nwant the form still asking %q",
			commonTerminalWidth, commonTerminalHeight, screen, ask)
	}
}

// firstWordsOf are the words of spans before the first that is no text, which stand on one line of the form.
func firstWordsOf(spans []document.Span) string {
	return strings.TrimSpace(document.PlainText(spans[:1]))
}

// What came of a letter the reader closed the form on reaches the command line.
func TestAnAnswerAfterTheFormClosedReachesTheCommandLine(test *testing.T) {
	frame := fixtureFrame(test)
	sent, _ := letter.Read(letter.Fields{Source: letter.SourceTerminal, Mail: writtenMail, Name: "", About: "", Salary: "", Currency: "", Message: messageOpens}, frame.Form.Offer)
	sending, answer := sentBy(test, toMessage(test, writer(test, &fakeLetters{outcome: letter.Sent{Letter: sent}, received: nil})), sendKey)
	screen := screenOf(test, updated(test, pressed(test, sending, "esc"), answer))
	if line, want := commandLineOf(screen), frame.Words.FormSent.Fill(writtenMail); line != want {
		test.Errorf("the command line after the form closed and its letter came back sent = %q, want %q", line, want)
	}
}

// The cursor stands where the next letter typed in the form goes: a letter more puts it a column on.
func TestTheCursorStandsWhereTheFormIsTyped(test *testing.T) {
	model := typed(test, writer(test, &fakeLetters{outcome: nil, received: nil}), writtenMail)
	before := model.View().Cursor
	after := typed(test, model, writtenMail[:1]).View().Cursor
	if before == nil || after == nil || after.X != before.X+1 || after.Y != before.Y {
		test.Errorf("the cursor after a letter typed in the form = %+v, before it %+v; want it a column on", after, before)
	}
}
