package document

import "strings"

// Span is one kind of text inside a block. A highlight, emphasis, strong text, a link and a note hold spans; text,
// code and a gap are leaves.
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

// Parts are words that stand as wholes one after another, each part its spans, as the author's title does: a face
// writes its own mark between two and breaks a line only after a mark, never inside a part.
type Parts struct {
	List [][]Span
}

// PartMark is the site's mark between two parts as plain text writes it, where a face that sets a line writes its own.
const PartMark = " · "

func (Text) span()      {}
func (Code) span()      {}
func (Gap) span()       {}
func (Parts) span()     {}
func (Highlight) span() {}
func (Emphasis) span()  {}
func (Strong) span()    {}
func (Link) span()      {}
func (Note) span()      {}

// PlainText is the text of spans, marks gone: a title where a face takes text alone, as a terminal's tab and a
// browser's title bar do. A note's words stand apart from the line that cites them, so they are none of its text.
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
		case Note:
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

// EachWhole are spans as parts a face joins, each span a part of its own: names, or links.
func EachWhole(spans []Span) [][]Span {
	parts := make([][]Span, 0, len(spans))
	for _, span := range spans {
		parts = append(parts, []Span{span})
	}
	return parts
}

// PartTexts are spans that are parts as their parts' plain texts, for a face that sets each part whole: the parts of
// the one span parts are, or the spans as one part where they are anything else.
func PartTexts(spans []Span) []string {
	if len(spans) == 1 {
		if parts, isParts := spans[0].(Parts); isParts {
			return parts.Texts()
		}
	}
	return []string{PlainText(spans)}
}
