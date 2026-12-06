package tui

import (
	"context"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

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
	return Session{
		ReachedBy: reachedBy, Width: width, Height: height, Today: fixturesite.Day(), Letters: letters, Client: netip.MustParseAddr(testClient),
		Witness: &seenHappenings{seen: nil},
	}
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

// messageAsked is the keys that answer the mail and skip the name and what the letter is about, so the message is
// asked, empty.
func messageAsked(test *testing.T, model Model) Model {
	return pressed(test, typed(test, model, writtenMail), "enter", "tab", "enter", "tab", "enter")
}

// toMessage is the message asked, its first line written.
func toMessage(test *testing.T, model Model) Model {
	return typed(test, messageAsked(test, model), messageOpens)
}

// sentBy is a model after a key that sends the form's letter, and the message what came of it brings back, which the
// key's command answers with.
func sentBy(test *testing.T, model Model, key string) (Model, tea.Msg) {
	sending, command := sendingBy(test, model, key)
	return sending, command()
}

// sendingBy is a model after a key that sends the form's letter, and the command that answers with what came of it,
// not yet run.
func sendingBy(test *testing.T, model Model, key string) (Model, tea.Cmd) {
	next, command := model.Update(keyPress(test, key))
	if command == nil {
		test.Fatalf("%s in the form sent nothing", key)
	}
	return as[Model](test, next), command
}

// resized is a model after its terminal took a size.
func resized(test *testing.T, model Model, width, height int) Model {
	return updated(test, model, tea.WindowSizeMsg{Width: width, Height: height})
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

// The key that switches the session is a letter like any other in the form's window: typed on a line or in the message
// it is written, and the session stays as it was.
func TestTheSessionKeyTypedInTheFormIsWrittenAndSwitchesNothing(test *testing.T) {
	cases := []struct {
		name    string
		asking  func(*testing.T, Model) Model
		written string
	}{
		{name: "on a line", asking: func(test *testing.T, model Model) Model { return typed(test, model, writtenMail) }, written: writtenMail + "s"},
		{name: "in the message", asking: toMessage, written: messageOpens + "s"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			screen := screenOf(test, typed(test, testCase.asking(test, writer(test, &fakeLetters{outcome: nil, received: nil})), "s"))
			if footer := footerOf(screen); !strings.Contains(footer, resumeOpened) || !strings.Contains(screen, testCase.written) {
				test.Errorf("after s typed %s the footer = %q, want %q kept, and the screen =\n%s\nwant %q written", testCase.name, footer, resumeOpened, screen, testCase.written)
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
	missing := fixtureFrame(test).Form.Says(letter.MailMissing)
	if ask := askOf(test, letter.FieldMail); !strings.Contains(screen, missing) || !strings.Contains(screen, ask) {
		test.Errorf("Next on the mail unanswered =\n%s\nwant %q under %q", screen, missing, ask)
	}
}

// enterDoesOf is the word the keys row gives Enter on the screen: the one after its mark, none where no row names it.
func enterDoesOf(test *testing.T, model Model) string {
	test.Helper()
	for _, screenLine := range strings.Split(screenOf(test, model), "\n") {
		if _, afterMark, marked := strings.Cut(screenLine, enterMark); marked {
			return strings.Join(strings.Fields(afterMark)[:1], "")
		}
	}
	return ""
}

// The keys row names nothing for Enter on Next while an optional question waits, where Enter does nothing, and names
// what it does on Skip.
func TestTheKeysRowNamesNoEnterOnNextWhileTheQuestionWaits(test *testing.T) {
	nameAsked := pressed(test, typed(test, writer(test, &fakeLetters{outcome: nil, received: nil}), writtenMail), "enter")
	inAnswer, onSkip, onNext := enterDoesOf(test, nameAsked), enterDoesOf(test, pressed(test, nameAsked, "tab")), enterDoesOf(test, pressed(test, nameAsked, "tab", "tab"))
	if inAnswer == "" || onSkip != inAnswer || onNext != "" {
		test.Errorf("Enter does %q in the name's answer, %q on Skip, %q on Next; want the first two alike and none on Next", inAnswer, onSkip, onNext)
	}
}

// The keys row names what Enter does: on an optional question unanswered it skips, which it does not on one answered
// or on a required one.
func TestTheKeysRowNamesWhatEnterDoesOnAnOptionalQuestionUnanswered(test *testing.T) {
	mailAsked := writer(test, &fakeLetters{outcome: nil, received: nil})
	nameAsked := pressed(test, typed(test, mailAsked, writtenMail), "enter")
	nameAnswered := typed(test, nameAsked, "Ann")
	required, unanswered, answered := enterDoesOf(test, mailAsked), enterDoesOf(test, nameAsked), enterDoesOf(test, nameAnswered)
	if unanswered == answered || required != answered {
		test.Errorf("Enter does %q on the mail, %q on the name unanswered, %q on the name answered; want the unanswered one alone apart", required, unanswered, answered)
	}
}

// Skip and Enter in the answer pass an optional question unanswered, where Enter on the Next button waits; on a
// required one there is no Skip, and Tab and Enter press Next, which refuses it.
func TestSkipPassesOnlyAnOptionalQuestion(test *testing.T) {
	cases := []struct {
		name    string
		written string
		keys    []string
		asking  letter.Field
	}{
		{name: "Tab and Enter on the mail unanswered", written: "", keys: []string{"tab", "enter"}, asking: letter.FieldMail},
		{name: "Enter on the name unanswered", written: writtenMail, keys: []string{"enter", "enter"}, asking: letter.FieldAbout},
		{name: "Enter on the Next button of the name unanswered", written: writtenMail, keys: []string{"enter", "tab", "tab", "enter"}, asking: letter.FieldName},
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

// Next on a mail that is none keeps the question asked and says it is malformed; typing on takes the words away.
func TestNextOnAMalformedMailKeepsTheQuestionAskedUntilTheReaderTypes(test *testing.T) {
	malformed := fixtureFrame(test).Form.Says(letter.MailMalformed)
	refused := pressed(test, typed(test, writer(test, &fakeLetters{outcome: nil, received: nil}), "reader"), "enter")
	if screen, ask := screenOf(test, refused), askOf(test, letter.FieldMail); !strings.Contains(screen, malformed) || !strings.Contains(screen, ask) {
		test.Errorf("Next on the mail %q =\n%s\nwant %q under %q", "reader", screen, malformed, ask)
	}
	if screen := screenOf(test, typed(test, refused, "@")); strings.Contains(screen, malformed) {
		test.Errorf("after typing on =\n%s\nwant %q gone", screen, malformed)
	}
}

// The mistyped mail and the address a reader may have meant by it, which the form offers on Next
const (
	typoMail    = "reader@gmial.com"
	typoOffer   = "reader@gmail.com"
	typoRetyped = "reader@gmial.comx"
)

// Next on a mail whose domain is a typo of a common one keeps the question asked and offers the address; Next again
// on the mail unchanged passes it as typed.
func TestNextOnAMailTypoOffersTheAddressOnceAndNeverBlocks(test *testing.T) {
	offered := pressed(test, typed(test, writer(test, &fakeLetters{outcome: nil, received: nil}), typoMail), "enter")
	screen, mailAsk := screenOf(test, offered), askOf(test, letter.FieldMail)
	if !strings.Contains(screen, typoOffer) || !strings.Contains(screen, mailAsk) {
		test.Errorf("Next on %q =\n%s\nwant %q offered under %q", typoMail, screen, typoOffer, mailAsk)
	}
	passed := screenOf(test, pressed(test, offered, "enter"))
	if nameAsk := askOf(test, letter.FieldName); !strings.Contains(passed, nameAsk) || !strings.Contains(passed, typoMail) {
		test.Errorf("Next again on %q =\n%s\nwant the name asked, the mail passed as typed", typoMail, passed)
	}
}

// The words after the address offered stand a space off the mark that closes the question, as a sentence does.
func TestTheWordsAfterTheAddressOfferedStandASpaceOffItsClosingMark(test *testing.T) {
	offered := pressed(test, typed(test, writer(test, &fakeLetters{outcome: nil, received: nil}), typoMail), "enter")
	hintLine := ""
	for _, screenLine := range strings.Split(screenOf(test, offered), "\n") {
		if strings.Contains(screenLine, typoOffer) {
			hintLine = screenLine
		}
	}
	_, afterOffer, _ := strings.Cut(hintLine, typoOffer)
	afterMark := []rune(afterOffer)
	if len(afterMark) < 2 || !unicode.IsPunct(afterMark[0]) || afterMark[1] != ' ' {
		test.Errorf("the line of the offer %q: after the address %q, want a closing mark, then a space", hintLine, afterOffer)
	}
}

// Enter on the address offered takes it into the answer, and the question is passed by Next; typing takes the offer
// away.
func TestTheAddressOfferedForATypoIsTakenByEnterAndGoneByTyping(test *testing.T) {
	offered := pressed(test, typed(test, writer(test, &fakeLetters{outcome: nil, received: nil}), typoMail), "enter")
	taken := pressed(test, offered, "tab", "enter")
	nextAsked := screenOf(test, pressed(test, taken, "enter"))
	if !strings.Contains(nextAsked, typoOffer) || strings.Contains(nextAsked, typoMail) || !strings.Contains(nextAsked, askOf(test, letter.FieldName)) {
		test.Errorf("Enter on the offer, then Next =\n%s\nwant %q passed, the name asked", nextAsked, typoOffer)
	}
	if screen := screenOf(test, typed(test, offered, "x")); strings.Contains(screen, typoOffer) || !strings.Contains(screen, typoRetyped) {
		test.Errorf("after typing on =\n%s\nwant the offer of %q gone", screen, typoOffer)
	}
}

// Next on a salary's bracket chosen with no currency keeps the salary asked and says to choose a currency.
func TestNextOnABracketWithNoCurrencySaysToChooseOne(test *testing.T) {
	missing := fixtureFrame(test).Form.Says(letter.CurrencyMissing)
	salaryAsked := pressed(test, typed(test, writer(test, &fakeLetters{outcome: nil, received: nil}), writtenMail), "enter", "tab", "enter", "j", "enter")
	refused := pressed(test, salaryAsked, "j", "enter")
	if screen, ask := screenOf(test, refused), askOf(test, letter.FieldSalary); !strings.Contains(screen, missing) || !strings.Contains(screen, ask) {
		test.Errorf("Next on a bracket and no currency =\n%s\nwant %q under %q", screen, missing, ask)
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
	sent, _, _ := letter.Read(letter.Fields{Source: letter.SourceTerminal, Mail: writtenMail, Name: "", About: "", Salary: "", Currency: "", Message: messageOpens}, frame.Form.Offer)
	cases := []struct {
		name    string
		outcome letter.Outcome
		holds   []string
	}{
		{name: "sent", outcome: letter.Sent{Letter: sent}, holds: []string{frame.Words.FormSent.Fill(writtenMail)}},
		{
			name: "refused", outcome: letter.Refused{First: letter.MailMalformed, Others: letter.Problems{}},
			holds: []string{frame.Form.Says(letter.MailMalformed), askOf(test, letter.FieldMail)},
		},
		{name: "not sent, too many", outcome: letter.NotSent{Reason: letter.TooMany}, holds: []string{document.PlainText(notSentWords(frame.Form, letter.TooMany))}},
		{name: "not sent, not kept", outcome: letter.NotSent{Reason: letter.NotKept}, holds: []string{document.PlainText(notSentWords(frame.Form, letter.NotKept))}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			sending, answer := sentBy(test, toMessage(test, writer(test, &fakeLetters{outcome: testCase.outcome, received: nil})), sendKey)
			shown := windowText(test, updated(test, sending, answer))
			for _, want := range testCase.holds {
				if !strings.Contains(shown, spaced(want)) {
					test.Errorf("a letter %s shows %q in the form, want %q", testCase.name, shown, want)
				}
			}
		})
	}
}

// windowText is the words of the form's window as the model lays it out for the screen, which shows it, its rows under
// its heading joined as spaced joins them.
func windowText(test *testing.T, model Model) string {
	test.Helper()
	typing, writing := model.mode.(formMode)
	if !writing || !model.screen.shows(typing.window.window) {
		test.Fatalf("the screen =\n%s\nshows no form's window", screenOf(test, model))
	}
	window := typing.window.window
	words := []string{}
	for _, row := range window.rows[windowHeadRows : len(window.rows)-1] {
		words = append(words, ansi.Cut(ansi.Strip(row), textWidth(frameDown), window.width-textWidth(frameDown)))
	}
	return spaced(strings.Join(words, space))
}

// spaced is a text with each run of spaces and breaks in it one space, as words read across rows.
func spaced(text string) string {
	return strings.Join(strings.Fields(text), space)
}

// What came of a letter the reader closed the form on reaches the command line.
func TestAnAnswerAfterTheFormClosedReachesTheCommandLine(test *testing.T) {
	frame := fixtureFrame(test)
	sent, _, _ := letter.Read(letter.Fields{Source: letter.SourceTerminal, Mail: writtenMail, Name: "", About: "", Salary: "", Currency: "", Message: messageOpens}, frame.Form.Offer)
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

// A common terminal; the shortest the form asks its message in whatever the letter holds; and one too short for any
// of the form's window
const (
	commonTerminalWidth  = 80
	commonTerminalHeight = 24
	lowTerminalHeight    = 19
	shortTerminalHeight  = 8
)

// writerOfHeight is a session on the fixture's résumé in a terminal of a common width and a height, whose letters go
// to a fake, with the form open and the mail written.
func writerOfHeight(test *testing.T, letters *fakeLetters, height int) Model {
	opened := New(HoldingsOf(sessionDrawing(fixtures.LoadedContent(test), false)), sessionWith("", commonTerminalWidth, height, letters))
	return typed(test, commanded(test, opened, hireCommand), writtenMail)
}

// salaryAskedAgainAfterNotSent is the letter not sent after every question, the salary asked again by its line, and
// Next back at the message.
func salaryAskedAgainAfterNotSent(test *testing.T, model Model) Model {
	writing := typed(test, pressed(test, model, "enter", "tab", "enter", "j", "enter", "j", "tab", "j", "enter"), messageOpens)
	sending, answer := sentBy(test, writing, sendKey)
	return pressed(test, updated(test, sending, answer), "shift+tab", "enter", "enter")
}

// The draft outlives a screen with no room for the form's window: the form stays open and shows what was written as
// the room comes back, whatever the window held when it lost it.
func TestTheDraftOutlivesAScreenWithNoRoomForTheForm(test *testing.T) {
	cases := []struct {
		name  string
		write func(*testing.T, Model) Model
		holds []string
	}{
		{name: "a resize too short and back", write: func(test *testing.T, model Model) Model {
			return resized(test, resized(test, model, commonTerminalWidth, shortTerminalHeight), commonTerminalWidth, commonTerminalHeight)
		}, holds: []string{writtenMail, askOf(test, letter.FieldMail)}},
		{name: "the salary asked again after a letter not sent", write: salaryAskedAgainAfterNotSent, holds: []string{messageOpens, askOf(test, letter.FieldMessage)}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := testCase.write(test, writerOfHeight(test, &fakeLetters{outcome: letter.NotSent{Reason: letter.TooMany}, received: nil}, commonTerminalHeight))
			shown := windowText(test, model)
			for _, want := range testCase.holds {
				if !strings.Contains(shown, want) {
					test.Errorf("after %s the form shows %q, want %q", testCase.name, shown, want)
				}
			}
		})
	}
}

// A key or a paste on a form the screen has no room to show changes nothing and sends nothing: the window shows as it
// stood once the room comes back.
func TestAKeyOnAFormUnseenChangesNothing(test *testing.T) {
	letters := &fakeLetters{outcome: letter.Sent{Letter: letter.Letter{}}, received: nil}
	writing := toMessage(test, writerOfHeight(test, letters, commonTerminalHeight))
	unseen := updated(test, typed(test, resized(test, writing, commonTerminalWidth, shortTerminalHeight), "jjjj"), tea.PasteMsg{Content: "pasted"})
	_, command := unseen.Update(keyPress(test, sendKey))
	if before, after := windowText(test, writing), windowText(test, resized(test, unseen, commonTerminalWidth, commonTerminalHeight)); after != before || command != nil {
		test.Errorf("keys on the form unseen left it showing %q and sending %t, want %q and nothing sent", after, command != nil, before)
	}
}

// The form asks its message, every question before it answered, on a terminal 19 rows high: its frame's rows give way
// before the question does.
func TestTheMessageIsAskedOnALowTerminal(test *testing.T) {
	writing := pressed(test, writerOfHeight(test, &fakeLetters{outcome: nil, received: nil}, lowTerminalHeight), "enter", "tab", "enter", "j", "enter", "j", "tab", "j", "enter")
	if shown, ask := windowText(test, writing), askOf(test, letter.FieldMessage); !strings.Contains(shown, ask) {
		test.Errorf("the form on a terminal of %d rows shows %q, want it asking %q", lowTerminalHeight, shown, ask)
	}
}

// A screen too short for the form's window says so on the command line, as Neovim says it of a window.
func TestAScreenTooShortForTheFormSaysThereIsNoRoom(test *testing.T) {
	model := resized(test, writerOfHeight(test, &fakeLetters{outcome: nil, received: nil}, commonTerminalHeight), commonTerminalWidth, shortTerminalHeight)
	if line := commandLineOf(screenOf(test, model)); line != notEnoughRoom {
		test.Errorf("the command line on a screen too short for the form = %q, want %q", line, notEnoughRoom)
	}
}

// A paste goes into the answer the keys stand on as it reads: each letter a terminal shows as it is, a control
// character dropped; in the message each break, a carriage return and a line feed, a carriage return alone or a line
// feed, one line break, and a tab kept; on a line each break and each tab one space.
func TestAPasteGoesInAsTheReaderReadsThePaste(test *testing.T) {
	letters := &fakeLetters{outcome: letter.Sent{Letter: letter.Letter{}}, received: nil}
	model := pressed(test, updated(test, writer(test, letters), tea.PasteMsg{Content: "reader\x07@example.test"}), "enter")
	model = pressed(test, updated(test, model, tea.PasteMsg{Content: "Ann\r\nLee\tJr"}), "enter", "tab", "enter")
	sentBy(test, updated(test, model, tea.PasteMsg{Content: "one\r\ntwo\rthree\nfour\tfive"}), sendKey)
	want := []receivedLetter{{
		fields: letter.Fields{
			Source: letter.SourceTerminal, Mail: writtenMail, Name: "Ann Lee Jr", About: "", Salary: "", Currency: "",
			Message: "one" + lineEnd + "two" + lineEnd + "three" + lineEnd + "four" + string(tabRune) + "five",
		},
		client: netip.MustParseAddr(testClient),
	}}
	if !slices.Equal(letters.received, want) {
		test.Errorf("the pasted letter handed over %+v, want %+v", letters.received, want)
	}
}

// A paste past what its answer holds goes in as far as it fits, as a browser's maxlength takes it, and the command
// line says it was cut.
func TestAPastePastTheLimitGoesInAsFarAsTheLimit(test *testing.T) {
	longest, _ := letter.Longest(letter.FieldName)
	letters := &fakeLetters{outcome: letter.Sent{Letter: letter.Letter{}}, received: nil}
	nameAsked := pressed(test, typed(test, writer(test, letters), writtenMail), "enter")
	pasted := updated(test, nameAsked, tea.PasteMsg{Content: strings.Repeat(writtenMail[:1], longest+1)})
	if line := commandLineOf(screenOf(test, pasted)); line != pasteCut {
		test.Errorf("the command line after a paste past the limit = %q, want %q", line, pasteCut)
	}
	sentBy(test, typed(test, pressed(test, pasted, "enter", "tab", "enter"), messageOpens), sendKey)
	if got := letters.received; len(got) != 1 || got[0].fields.Name != strings.Repeat(writtenMail[:1], longest) {
		test.Errorf("the name pasted past the limit handed over %+v, want %d letters of it", got, longest)
	}
}

// A click does nothing while the form is open, so none drops what the reader wrote: the footer's tab stays, the form
// asks on.
func TestAClickDoesNothingWhileTheFormIsOpen(test *testing.T) {
	model := writer(test, &fakeLetters{outcome: nil, received: nil})
	screen := screenOf(test, updated(test, model, clickOn(cellOf(test, screenOf(test, model), experienceTab), tea.MouseLeft)))
	if footer, ask := footerOf(screen), askOf(test, letter.FieldMail); !strings.Contains(footer, resumeOpened) || !strings.Contains(screen, ask) {
		test.Errorf("a click on the footer with the form open shows\n%s\nwant %q still shown and the form asking %q", screen, resumeOpened, ask)
	}
}

// The window the experience tab stands in, on the footer
const experienceTab = "2:experience"

// In the salary's answer the vertical keys choose the bracket and the horizontal keys the currency, wherever the keys
// stand in it, with no Tab between; a currency none chosen is taken first by → and last by ←. Tab goes on to Skip,
// which forgets the bracket and the currency chosen.
func TestTheSalaryIsChosenByItsVerticalAndHorizontalKeysOrSkippedWhole(test *testing.T) {
	offer := fixtureFrame(test).Form.Offer
	lastCurrency := offer.Currencies[len(offer.Currencies)-1]
	cases := []struct {
		name     string
		keys     []string
		salary   string
		currency string
	}{
		{name: "a bracket, a currency, Next", keys: []string{"j", "l", "enter"}, salary: strconv.Itoa(offer.Brackets[0].Low), currency: offer.Currencies[0]},
		{name: "← takes the last currency", keys: []string{"j", "left", "enter"}, salary: strconv.Itoa(offer.Brackets[0].Low), currency: lastCurrency},
		{name: "→ then ← round to the last currency", keys: []string{"j", "right", "left", "enter"}, salary: strconv.Itoa(offer.Brackets[0].Low), currency: lastCurrency},
		{name: "↓ takes the next bracket after a currency", keys: []string{"j", "l", "down", "enter"}, salary: strconv.Itoa(offer.Brackets[1].Low), currency: offer.Currencies[0]},
		{name: "a bracket and a currency, then Skip", keys: []string{"j", "l", "tab", "enter"}, salary: "", currency: ""},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			letters := &fakeLetters{outcome: letter.Sent{Letter: letter.Letter{}}, received: nil}
			salaryAsked := pressed(test, typed(test, writer(test, letters), writtenMail), "enter", "tab", "enter", "j", "enter")
			sentBy(test, typed(test, pressed(test, salaryAsked, testCase.keys...), messageOpens), sendKey)
			if got := letters.received; len(got) != 1 || got[0].fields.Salary != testCase.salary || got[0].fields.Currency != testCase.currency {
				test.Errorf("after %v on the salary the letter handed over %+v, want the salary %q in %q", testCase.keys, got, testCase.salary, testCase.currency)
			}
		})
	}
}

// A line asked again by Shift+Tab and Enter, Next goes back to where the reader had got to.
func TestALineAskedAgainGoesBackToWhereTheReaderHadGotTo(test *testing.T) {
	aboutAsked := pressed(test, typed(test, writer(test, &fakeLetters{outcome: nil, received: nil}), writtenMail), "enter", "tab", "enter")
	screen := screenOf(test, pressed(test, aboutAsked, "shift+tab", "shift+tab", "enter", "enter"))
	if ask := askOf(test, letter.FieldAbout); !strings.Contains(screen, ask) {
		test.Errorf("Next on the mail asked again shows\n%s\nwant the form asking %q", screen, ask)
	}
}

// What came of an older sending never lands on the form that sends again: the older answer reaches the command line,
// under the form's window, and the form waits for its own.
func TestAnAnswerToAnOlderSendingReachesTheCommandLine(test *testing.T) {
	frame := fixtureFrame(test)
	letters := &fakeLetters{outcome: nil, received: nil}
	model, olderSending := sendingBy(test, toMessage(test, writer(test, letters)), sendKey)
	model, newerSending := sendingBy(test, toMessage(test, commanded(test, pressed(test, model, "esc"), hireCommand)), sendKey)
	sent, _, _ := letter.Read(letter.Fields{Source: letter.SourceTerminal, Mail: writtenMail, Name: "", About: "", Salary: "", Currency: "", Message: messageOpens}, frame.Form.Offer)
	letters.outcome = letter.Sent{Letter: sent}
	newer := newerSending()
	letters.outcome = letter.NotSent{Reason: letter.TooMany}
	model = updated(test, model, olderSending())
	if line, want := commandLineOf(screenOf(test, model)), document.PlainText(notSentWords(frame.Form, letter.TooMany)); line != want {
		test.Errorf("the command line after the older answer = %q, want it, %q", line, want)
	}
	if shown, want := windowText(test, updated(test, model, newer)), frame.Words.FormSent.Fill(writtenMail); !strings.Contains(shown, want) {
		test.Errorf("the form after an older answer and its own shows %q, want %q", shown, want)
	}
}

// The caret reaches a typo anywhere in what is typed: ← and → a letter, Home and End the line's ends, ↑ and ↓ the
// message's rows; a letter goes in at the caret, Delete takes the one after it.
func TestTheCaretReachesATypoAnywhere(test *testing.T) {
	cases := []struct {
		name    string
		edit    func(*testing.T, Model) Model
		message string
	}{
		{name: "← and a letter", edit: func(test *testing.T, model Model) Model {
			return typed(test, pressed(test, typed(test, model, "Hllo"), "left", "left", "left"), "e")
		}, message: "Hello"},
		{name: "Home and Delete", edit: func(test *testing.T, model Model) Model {
			return pressed(test, typed(test, model, "xHello"), "home", "delete")
		}, message: "Hello"},
		{name: "End after ←", edit: func(test *testing.T, model Model) Model {
			return typed(test, pressed(test, typed(test, model, "Hell"), "left", "left", "end"), "o")
		}, message: "Hello"},
		{name: "↑ to the line above", edit: func(test *testing.T, model Model) Model {
			return typed(test, pressed(test, typed(test, pressed(test, typed(test, model, "one"), "enter"), "two"), "up"), "!")
		}, message: "one!" + lineEnd + "two"},
		{name: "↓ back", edit: func(test *testing.T, model Model) Model {
			return typed(test, pressed(test, typed(test, pressed(test, typed(test, model, "one"), "enter"), "two"), "up", "down"), "!")
		}, message: "one" + lineEnd + "two!"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			letters := &fakeLetters{outcome: letter.Sent{Letter: letter.Letter{}}, received: nil}
			sentBy(test, testCase.edit(test, messageAsked(test, writer(test, letters))), sendKey)
			if got := letters.received; len(got) != 1 || got[0].fields.Message != testCase.message {
				test.Errorf("after %s the letter handed over %+v, want the message %q", testCase.name, got, testCase.message)
			}
		})
	}
}

// The caret reaches a typo in a line: Home, → and a letter mend the mail.
func TestTheCaretReachesATypoInALine(test *testing.T) {
	letters := &fakeLetters{outcome: letter.Sent{Letter: letter.Letter{}}, received: nil}
	mended := pressed(test, typed(test, pressed(test, typed(test, writer(test, letters), "rader@example.test"), "home", "right"), "e"), "enter", "tab", "enter", "tab", "enter")
	sentBy(test, typed(test, mended, messageOpens), sendKey)
	if got := letters.received; len(got) != 1 || got[0].fields.Mail != writtenMail {
		test.Errorf("the mail mended handed over %+v, want %q", got, writtenMail)
	}
}
