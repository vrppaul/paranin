package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/letter"
)

// The command that opens the form, as the page's primary button does (DESIGN.md, The TUI)
const hireCommand = "hire"

// letterAnswered is what came of a letter the form sent, by the number of its sending.
type letterAnswered struct {
	sending int
	outcome letter.Outcome
}

// formOpened is the model with the form open, as :hire, or Enter or a click on the primary button, opens it, in the
// words of the session's language.
func (model Model) formOpened() Model {
	frame := model.sessionFrame()
	return model.withForm(openedForm(&frame))
}

// withForm is the model writing in the form as it stands, its window laid out and painted for the screen. Where the
// screen does not show the window whole the form stays open all the same, its draft kept (formLine).
func (model Model) withForm(form letterForm) Model {
	model.mode = formMode{form: form, window: model.screen.formWindow(form, model.held.site)}
	return model
}

// formLine is the command line while the form is open: what the last key said, under the form's window; where the
// screen has no room for the window, that there is none, as Neovim says it of a window, until a screen has the room.
func (model Model) formLine(window paintedForm) commandLine {
	if !model.screen.shows(window.window) {
		return model.screen.saidLine(commandMessage{text: notEnoughRoom, failed: true})
	}
	return model.screen.saidLine(model.said)
}

// What the command line says of a paste the answer had no room for whole, which went in as far as it fit
const pasteCut = "Pasted text cut to fit"

// keyInForm is the model after a key in the form, its message's rows as its window broke them, what the command line
// said before it cleared, as any key in normal mode clears it. A form the screen has no room to show takes no key but
// Esc, which closes it: nothing reaches a letter the reader cannot see.
func (model Model) keyInForm(typing formMode, key tea.KeyPressMsg) (Model, tea.Cmd) {
	if !model.screen.shows(typing.window.window) && key.String() != escapeKey {
		return model, nil
	}
	model.said = commandMessage{text: "", failed: false}
	return model.formAfter(typing.form.key(key, typing.window.messageRows))
}

// formAfter is the model after a key or a paste in the form, as it left the form: nothing done, the form drawn again
// as it changed, closed with what was written in it, or drawn busy while its letter goes, numbered as the session's
// latest sending.
func (model Model) formAfter(form letterForm, outcome formOutcome) (Model, tea.Cmd) {
	switch outcome {
	case formKept:
	case formClosed:
		model.mode = backToNormal()
	case formChanged:
		return model.withForm(form), nil
	case formPasteCut:
		model.said = commandMessage{text: pasteCut, failed: true}
		return model.withForm(form), nil
	case formSend:
		model.sendings++
		form.sending = model.sendings
		return model.withForm(form), model.sent(form)
	}
	return model, nil
}

// pasted is the model after a text pasted, which only the form takes, where the screen shows it.
func (model Model) pasted(text string) (Model, tea.Cmd) {
	typing, writing := model.mode.(formMode)
	if !writing || !model.screen.shows(typing.window.window) {
		return model, nil
	}
	return model.formAfter(typing.form.pasted(text))
}

// sent sends the form's letter to where the session's letters go, from its client, and answers with what came of it,
// by the sending's number. It runs to its end whatever becomes of the session, as a letter posted from the page does
// once it has gone: a reader who closes the form or the terminal after Send has still sent it.
func (model Model) sent(form letterForm) tea.Cmd {
	letters, client, fields, offer, sending := model.letters, model.client, form.fields, form.frame.Form.Offer, form.sending
	return func() tea.Msg {
		return letterAnswered{sending: sending, outcome: letters.Receive(context.Background(), fields, offer, client)}
	}
}

// answered is the model as what came of a letter leaves it: the form that sent it shows it, where it is open and waits
// for that sending; anywhere else, a form closed or one sending again, the command line says it.
func (model Model) answered(answer letterAnswered) Model {
	if typing, writing := model.mode.(formMode); writing && typing.form.stage == formSending && typing.form.sending == answer.sending {
		return model.withForm(typing.form.answered(answer.outcome))
	}
	model.said = saidOf(answer.outcome, model.sessionFrame())
	return model
}

// saidOf is what the command line says of what came of a letter, in a frame's words: where the answer goes, once it
// is sent; the words of its first problem, where it is refused; why, where it was not sent.
func saidOf(outcome letter.Outcome, frame compose.Frame) commandMessage {
	notKept := commandMessage{text: document.PlainText(notSentWords(frame.Form, letter.NotKept)), failed: true}
	switch typed := outcome.(type) {
	case letter.Sent:
		return commandMessage{text: frame.Words.FormSent.Fill(typed.Letter.Mail()), failed: false}
	case letter.Refused:
		for _, problem := range typed.Problems {
			if words, says := frame.Form.Says(problem); says {
				return commandMessage{text: words, failed: true}
			}
		}
	case letter.NotSent:
		return commandMessage{text: document.PlainText(notSentWords(frame.Form, typed.Reason)), failed: true}
	}
	return notKept
}

// formCursor is the terminal's cursor where the reader types in the form's window, as the window stands on the
// screen; none where they type nowhere, or the screen does not show the window.
func (screen screen) formCursor(window paintedForm) *tea.Cursor {
	if !window.typing || !screen.shows(window.window) {
		return nil
	}
	corner := screen.windowCorner(window.window)
	return screen.paint.cursorAt(tea.Position{X: corner.column + window.caret.column, Y: corner.line + window.caret.line})
}
