// Package clientdata is what the web host sends the page's script, as typed structs: tygo writes the script's
// TypeScript types from it (tygo.yaml, scripts/clientdata), so the host and the script read one shape, and a hook fails
// where the two drift.
package clientdata

//go:generate go -C ../../../.. run ./scripts/clientdata -write

// LetterAnswer is the answer to a letter the page's script reads: the problems of a letter refused, and why a letter
// that reads was not taken, by the name the page marks its words by; neither where the letter was sent.
type LetterAnswer struct {
	Problems []Problem `json:"problems,omitempty"`
	Reason   string    `json:"reason,omitempty"`
}

// Problem is a problem of a letter as the script reads it: its field's name and its kind's, as the form marks its
// words.
type Problem struct {
	Field string `json:"field"`
	Kind  string `json:"kind"`
}
