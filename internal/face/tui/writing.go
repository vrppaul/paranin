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

// letterAnswered is what came of a letter the form sent.
type letterAnswered struct {
	outcome letter.Outcome
}

// formOpened is the model with the form open, as :hire, or Enter or a click on the primary button, opens it, in the
// words of the session's language.
func (model Model) formOpened() Model {
	frame := model.sessionFrame()
	return model.withForm(openedForm(&frame))
}

// withForm is the model showing the form as it stands, its window laid out and painted for the screen, where the
// screen shows it whole; where it does not, the form closed and the command line saying there is no room, as Neovim
// says it of a window, so no mode stays open unseen.
func (model Model) withForm(form letterForm) Model {
	window := model.screen.formWindow(form, model.held.site)
	if !model.screen.shows(window.window) {
		model.mode, model.said = backToNormal(), commandMessage{text: notEnoughRoom, failed: true}
		return model
	}
	model.mode = formMode{form: form, window: window}
	return model
}

// formAfter is the model after a key or a paste in the form, as it left the form: nothing done, the form drawn again
// as it changed, closed with what was written in it, or drawn busy while its letter goes.
func (model Model) formAfter(form letterForm, outcome formOutcome) (Model, tea.Cmd) {
	switch outcome {
	case formKept:
	case formClosed:
		model.mode = backToNormal()
	case formChanged:
		return model.withForm(form), nil
	case formSend:
		return model.withForm(form), model.sending(form.fields, form.frame.Form.Offer)
	}
	return model, nil
}

// pasted is the model after a text pasted, which only the form takes.
func (model Model) pasted(text string) (Model, tea.Cmd) {
	typing, writing := model.mode.(formMode)
	if !writing {
		return model, nil
	}
	return model.formAfter(typing.form.pasted(text))
}

// sending sends a letter to where the session's letters go, from its client, and answers with what came of it. It
// runs to its end whatever becomes of the session, as a letter posted from the page does once it has gone: a reader
// who closes the form or the terminal after Send has still sent it.
func (model Model) sending(fields letter.Fields, offer letter.Offer) tea.Cmd {
	letters, client := model.letters, model.client
	return func() tea.Msg {
		return letterAnswered{outcome: letters.Receive(context.Background(), fields, offer, client)}
	}
}

// answered is the model as what came of a letter leaves it: the form that sent it shows it, where it is still open
// and waiting; where it was closed, the command line says it.
func (model Model) answered(outcome letter.Outcome) Model {
	if typing, writing := model.mode.(formMode); writing && typing.form.stage == formSending {
		return model.withForm(typing.form.answered(outcome))
	}
	model.said = saidOf(outcome, model.sessionFrame())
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
// screen; none where they type nowhere.
func (screen screen) formCursor(window paintedForm) *tea.Cursor {
	if !window.typing {
		return nil
	}
	corner := screen.windowCorner(window.window)
	return screen.paint.cursorAt(tea.Position{X: corner.column + window.caret.column, Y: corner.line + window.caret.line})
}
