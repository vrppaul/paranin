// Package clientdata is what the server hands the page's script beside the markup, as typed Go: tygo writes the
// script's TypeScript types from it (tygo.yaml, scripts/clientdata), so the page and its script read one shape, and a
// hook fails where the two drift.
package clientdata

import "github.com/vrppaul/paranin/internal/letter"

//go:generate go -C ../../../.. run ./scripts/clientdata -write

// QuestionKind is how a question of the form is answered, which the page marks each question with and the script asks
// it by.
type QuestionKind string

// The kinds of question: a line typed, one choice of a few, the salary's bracket and currency, and the message's box.
// Each is named after its type, which tygo reads as the mark of the union it writes.
const (
	QuestionKindLine    QuestionKind = "line"
	QuestionKindChoice  QuestionKind = "choice"
	QuestionKindSalary  QuestionKind = "salary"
	QuestionKindMessage QuestionKind = "message"
)

// LetterAnswer is the web host's answer to a letter the page's script posts: the problems of a letter refused, and why
// a letter that reads was not taken, by the name the page marks its words by; neither where the letter was sent.
type LetterAnswer struct {
	Problems []Problem `json:"problems,omitempty"`
	Reason   string    `json:"reason,omitempty"`
}

// Problem is a problem of a letter as the script reads it: its field's name and its kind's, as the form marks its
// words.
type Problem struct {
	Field string             `json:"field"`
	Kind  letter.ProblemKind `json:"kind"`
}
