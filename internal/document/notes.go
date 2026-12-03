package document

// NotesOf are the notes blocks cite, each once, in the order of their first citation, which their numbers count: what
// a face that gathers the notes at the end lists there.
func NotesOf(blocks []Block) []Note {
	gathering := noteGathering{notes: []Note{}, cited: map[int]bool{}}
	gathering.blocks(blocks)
	return gathering.notes
}

// noteGathering is the notes met so far, and the numbers among them, which a note cited again is known by.
type noteGathering struct {
	notes []Note
	cited map[int]bool
}

func (gathering *noteGathering) blocks(blocks []Block) {
	for _, block := range blocks {
		gathering.block(block)
	}
}

func (gathering *noteGathering) block(block Block) {
	switch typed := block.(type) {
	case Section:
		gathering.spans(typed.Title)
		gathering.blocks(typed.Blocks)
	case Paragraph:
		gathering.spans(typed.Spans)
	case Table:
		gathering.table(typed)
	case Compare:
		gathering.table(typed.Table)
	case List:
		for _, item := range typed.Items {
			gathering.blocks(item.Blocks)
		}
	case Quote:
		gathering.blocks(typed.Blocks)
		gathering.blocks(typed.Folded)
	case Reference:
		gathering.blocks(typed.Blocks())
	case CodeBlock, Pause, Figure, Widget, Diagram, Card, Facts, Experience, Points, Side, Clip, ProjectList, Contents,
		Posts:
		// a post's body alone cites notes, and it is made of none of these but code, pauses, figures, widgets,
		// diagrams and cards, which hold no spans
	}
}

// table gathers the notes the cells of a table cite, its header's first.
func (gathering *noteGathering) table(table Table) {
	for _, row := range append([]Row{table.Header}, table.Rows...) {
		for _, cell := range row.Cells {
			gathering.spans(cell.Spans)
		}
	}
}

func (gathering *noteGathering) spans(spans []Span) {
	for _, span := range spans {
		switch typed := span.(type) {
		case Highlight:
			gathering.spans(typed.Spans)
		case Emphasis:
			gathering.spans(typed.Spans)
		case Strong:
			gathering.spans(typed.Spans)
		case Link:
			gathering.spans(typed.Spans)
		case Parts:
			for _, part := range typed.List {
				gathering.spans(part)
			}
		case Note:
			if !gathering.cited[typed.Number] {
				gathering.cited[typed.Number] = true
				gathering.notes = append(gathering.notes, typed)
			}
		case Text, Code, Gap, KnownMonth, StatusMark:
		}
	}
}
