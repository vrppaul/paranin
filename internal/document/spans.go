package document

import "strings"

// Span is one kind of text inside a block. A highlight, emphasis, strong text, a link and a note hold spans; text,
// code, a gap, a known month and the status's mark are leaves.
//
//sumtype:decl
type Span interface {
	span()
}

// Text is text as it reads.
type Text struct {
	Text string
}

// Code is text a reader types or copies as it is: a command.
type Code struct {
	Text string
}

// Gap is a place the author has still to fill, written as the content writes it.
type Gap struct {
	Text string
}

// Highlight is a result worth seeing first.
type Highlight struct {
	Spans []Span
}

// Emphasis is text a post stresses, as a voice would.
type Emphasis struct {
	Spans []Span
}

// Strong is text a post holds up as weightier than the words round it.
type Strong struct {
	Spans []Span
}

// Link is text that leads to its target.
type Link struct {
	Target Target
	Spans  []Span
}

// Note is a post's footnote where a line cites it: its number, the order its first citation gives it, and its
// words, so a face sets it beside the line or gathers the notes at the end (NotesOf), with no list to keep in step.
// A note cited twice stands twice, alike.
type Note struct {
	Number int
	Spans  []Span
}

// Parts are words that stand as wholes one after another, each part its spans: the author's title, what a project is
// made of, the technologies of a role. A face writes its own mark between two and breaks a line only after a mark,
// inside a part only where the part is wider than the line, its mark kept on its last word.
type Parts struct {
	List [][]Span
}

// PartMark is the site's mark between two parts as plain text writes it, where a face that sets a line writes its own.
const PartMark = " · "

// StatusMark is the mark before the author's status, a dot while he is open to offers and a ring while he is not
// looking, as a chat's status shows; the words after it say the same, so a face that draws no mark writes nothing.
type StatusMark struct {
	Open bool
}

func (Text) span()       {}
func (Code) span()       {}
func (Gap) span()        {}
func (Parts) span()      {}
func (Highlight) span()  {}
func (Emphasis) span()   {}
func (Strong) span()     {}
func (Link) span()       {}
func (Note) span()       {}
func (StatusMark) span() {}

// A known month stands among words too, as the month the author is free from, which each face writes as it writes a
// period's.
func (KnownMonth) span() {}

// PlainText is the text of spans, marks gone: a title where a face takes text alone, as a terminal's tab and a
// browser's title bar do. A note's words stand apart from the line that cites them, so they are none of its text; nor
// is the status's mark, whose words follow it.
func PlainText(spans []Span) string {
	var builder strings.Builder
	for _, span := range spans {
		switch typed := span.(type) {
		case Text:
			builder.WriteString(typed.Text)
		case Code:
			builder.WriteString(typed.Text)
		case Gap:
			builder.WriteString(typed.Text)
		case Parts:
			builder.WriteString(strings.Join(typed.Texts(), PartMark))
		case Highlight:
			builder.WriteString(PlainText(typed.Spans))
		case Emphasis:
			builder.WriteString(PlainText(typed.Spans))
		case Strong:
			builder.WriteString(PlainText(typed.Spans))
		case Link:
			builder.WriteString(PlainText(typed.Spans))
		case KnownMonth:
			builder.WriteString(typed.Start.Format(MonthLayout))
		case Note, StatusMark:
		}
	}
	return builder.String()
}

// Texts are the parts as plain text, each whole, for a face that writes them as words.
func (parts Parts) Texts() []string {
	texts := make([]string, 0, len(parts.List))
	for _, part := range parts.List {
		texts = append(texts, PlainText(part))
	}
	return texts
}

// Spans are the parts as the one span they make, for a value or a line of spans; none where there is no part.
func (parts Parts) Spans() []Span {
	if len(parts.List) == 0 {
		return nil
	}
	return []Span{parts}
}
