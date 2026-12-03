package compose

import (
	"slices"
	"strings"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// The halves a box's lifeline cuts it into: the left one, rounded down, before the lifeline, the rest after it
const boxHalves = 2

// The words of a text are held by one space: a wrapped line's cells count it
const wordSpaceCells = 1

// LaidDrawing is a drawing laid out on a grid of cells for the room a face has: where each lifeline and label stands,
// each name and label wrapped to lines, and the cells the whole takes across, its margins among them. A drawing no
// wrapping brings into its room is wider than it, which a face stands in for or lets scroll.
type LaidDrawing struct {
	Participants []LaidParticipant
	Messages     []LaidMessage
	Width        int
	// BoxRows is the most lines any name takes, how many rows every box has between its top and its bottom
	BoxRows int
}

// LaidParticipant is a participant at its place on the grid.
type LaidParticipant struct {
	document.Participant
	// Column is the cell its lifeline stands at. Its box, Box cells wide, takes the cells from Column − ⌊Box/2⌋ to
	// Column − ⌊Box/2⌋ + Box − 1
	Column int
	// Box is how many cells its box takes across: its widest line of the name, and the padding either side
	Box int
	// Lines are its name wrapped, one line at least
	Lines []string
}

// LaidMessage is a message at its place on the grid.
type LaidMessage struct {
	document.Message
	// LabelColumn is the cell its label starts at
	LabelColumn int
	// Lines are its label wrapped, one line at least
	Lines []string
}

// LayOut lays a drawing out in a room of cells: wrapped by words where it is wider than the room, never a word broken,
// and as little as the room asks.
func LayOut(drawing document.Drawing, room int) LaidDrawing {
	return layOutGrid(drawing.Participants, [][]document.Message{drawing.Messages}, room)[0]
}

// LayOutVariants lays a comparison's variants out, each in the room of one variant, and is the cells the comparison
// takes across, the widest variant's. Variants whose participants are the same, by id and name in the same order,
// share one grid, so each participant stands at the same column in every variant, each gap as wide as the widest of
// them needs, and the wrapping goes by all their labels at once; any others are laid out each alone.
func LayOutVariants(variants []document.Variant, room int) ([]LaidDrawing, int) {
	if len(variants) == 0 {
		return nil, 0
	}
	if sharesParticipants(variants) {
		messageLists := make([][]document.Message, 0, len(variants))
		for _, variant := range variants {
			messageLists = append(messageLists, variant.Messages)
		}
		laid := layOutGrid(variants[0].Participants, messageLists, room)
		return laid, laid[0].Width
	}
	laid, width := make([]LaidDrawing, 0, len(variants)), 0
	for _, variant := range variants {
		alone := LayOut(variant.Drawing, room)
		laid = append(laid, alone)
		width = max(width, alone.Width)
	}
	return laid, width
}

// sharesParticipants is whether every variant has the participants of the first, by id and name, in its order.
func sharesParticipants(variants []document.Variant) bool {
	first := variants[0].Participants
	for _, variant := range variants[1:] {
		if !slices.EqualFunc(first, variant.Participants, isSameParticipant) {
			return false
		}
	}
	return true
}

// isSameParticipant is whether two participants have one id and one name, so one box on the grid.
func isSameParticipant(left, right document.Participant) bool {
	return left.ID == right.ID && left.Name == right.Name
}

// layOutGrid lays several lists of messages out over one list of participants, one drawing each, sharing the grid,
// wrapped as little as the room asks: while the grid is wider than the room, a text is narrowed; then every text takes
// back the lines the room can spare. A grid no wrapping brings into the room is laid out as narrow as it gets.
func layOutGrid(participants []document.Participant, messageLists [][]document.Message, room int) []LaidDrawing {
	plan := newWrapPlan(participants, messageLists)
	for plan.width() > room {
		if !plan.narrowOne() {
			return plan.layOut()
		}
	}
	plan.relax(room)
	return plan.layOut()
}

// wrapPlan is how every name and label of a grid is wrapped, the names by their participant's place across and the
// labels by their message's place in its list, over the participants and messages they belong to.
type wrapPlan struct {
	participants []document.Participant
	messageLists [][]document.Message
	names        []wrappedText
	labels       [][]wrappedText
}

// newWrapPlan is a plan that wraps nothing: each text on one line.
func newWrapPlan(participants []document.Participant, messageLists [][]document.Message) wrapPlan {
	plan := wrapPlan{
		participants: participants, messageLists: messageLists,
		names: make([]wrappedText, 0, len(participants)), labels: make([][]wrappedText, 0, len(messageLists)),
	}
	for _, participant := range participants {
		plan.names = append(plan.names, unwrapped(participant.Name))
	}
	for _, messages := range messageLists {
		labels := make([]wrappedText, 0, len(messages))
		for _, message := range messages {
			labels = append(labels, unwrapped(message.Label))
		}
		plan.labels = append(plan.labels, labels)
	}
	return plan
}

// narrowOne narrows one text by one step, and is whether any could be: the widest text whose narrowing makes the grid
// narrower, tried one by one; where none does alone, as two equal labels in one gap hold it together, the widest
// anyway, for relax to take back what the room did not need. It ends: a text narrows only as far as its longest word.
func (plan *wrapPlan) narrowOne() bool {
	candidates := plan.narrowable()
	if len(candidates) == 0 {
		return false
	}
	before := plan.width()
	for _, text := range candidates {
		previous := *text
		*text = previous.narrowed()
		if plan.width() < before {
			return true
		}
		*text = previous
	}
	*candidates[0] = candidates[0].narrowed()
	return true
}

// narrowable are the texts that can be narrowed, the widest first, the first in the plan's order where two are as wide.
func (plan *wrapPlan) narrowable() []*wrappedText {
	candidates := []*wrappedText{}
	for _, text := range plan.texts() {
		if text.canNarrow() {
			candidates = append(candidates, text)
		}
	}
	slices.SortStableFunc(candidates, func(left, right *wrappedText) int { return widestCells(right.lines) - widestCells(left.lines) })
	return candidates
}

// relax gives each wrapped text back one line at a time while the grid stays within the room, until none can take one.
func (plan *wrapPlan) relax(room int) {
	for changed := true; changed; {
		changed = false
		for _, text := range plan.texts() {
			changed = plan.takeBackLine(text, room) || changed
		}
	}
}

// takeBackLine wraps a text to fewer lines and is whether it did, where the grid stays within the room.
func (plan *wrapPlan) takeBackLine(text *wrappedText, room int) bool {
	previous := *text
	for lineCount := len(previous.lines) - 1; lineCount >= 1; lineCount-- {
		lines := wrapWords(previous.words, lineCount)
		if len(lines) >= len(previous.lines) {
			continue
		}
		text.lines = lines
		if plan.width() <= room {
			return true
		}
		*text = previous
		return false
	}
	return false
}

// texts are the plan's texts, the names then each list's labels, as pointers into the plan, so that a step changes the
// one it picks in place.
func (plan *wrapPlan) texts() []*wrappedText {
	texts := make([]*wrappedText, 0, len(plan.names))
	for place := range plan.names {
		texts = append(texts, &plan.names[place])
	}
	for _, labels := range plan.labels {
		for place := range labels {
			texts = append(texts, &labels[place])
		}
	}
	return texts
}

// width is the cells the grid takes as the plan wraps it.
func (plan *wrapPlan) width() int {
	return plan.layOut()[0].Width
}

// layOut lays the grid out as the plan wraps it: one drawing for each list of messages, all on the same columns.
func (plan *wrapPlan) layOut() []LaidDrawing {
	laidParticipants, boxRows := make([]LaidParticipant, 0, len(plan.participants)), 1
	for place, participant := range plan.participants {
		lines := plan.names[place].lines
		laidParticipants = append(laidParticipants, LaidParticipant{Participant: participant, Column: 0, Box: boxWidth(lines), Lines: lines})
		boxRows = max(boxRows, len(lines))
	}
	laidLists := make([][]LaidMessage, 0, len(plan.messageLists))
	for list, messages := range plan.messageLists {
		laidMessages := make([]LaidMessage, 0, len(messages))
		for place, message := range messages {
			laidMessages = append(laidMessages, LaidMessage{Message: message, LabelColumn: 0, Lines: plan.labels[list][place].lines})
		}
		laidLists = append(laidLists, laidMessages)
	}
	width := placeOnGrid(laidParticipants, laidLists)
	laid := make([]LaidDrawing, 0, len(laidLists))
	for _, messages := range laidLists {
		laid = append(laid, LaidDrawing{Participants: laidParticipants, Messages: messages, Width: width, BoxRows: boxRows})
	}
	return laid
}

// placeOnGrid sets each participant's column and each message's label's, and is the width of the grid in cells: the
// first lifeline its box's left reach and the margin from the edge, each next one its gap after the one before; each
// label its offset past the lesser lifeline of its message; and the width past the last lifeline as far as its box or
// a message it sends itself reaches, then the margin. A grid of no participant takes no cells. Several lists of
// messages over the one list of participants share the grid, each gap as wide as the widest of them needs.
func placeOnGrid(participants []LaidParticipant, messageLists [][]LaidMessage) int {
	if len(participants) == 0 {
		return 0
	}
	gaps := diagramGaps(participants, messageLists)
	columns := map[string]int{}
	column := leftReach(participants[0].Box) + look.DiagramMargin
	for place := range participants {
		if place > 0 {
			column += gaps[place-1]
		}
		participants[place].Column = column
		columns[participants[place].ID] = column
	}
	for _, messages := range messageLists {
		for index, message := range messages {
			messages[index].LabelColumn = min(columns[message.From], columns[message.To]) + look.DiagramLabelOffset
		}
	}
	last := participants[len(participants)-1]
	return column + max(rightReach(last.Box)+1, selfRoom(messageLists, last.ID)) + look.DiagramMargin
}

// diagramGaps are the cells from each lifeline to the next, by the participant's place across: as far as its box
// reaches right, then the air between two boxes, then as far as the next box reaches left; and at least the room each
// label in the gap needs, a spanning label's room shared evenly among the gaps it spans, and the room of a message to
// itself in the gap right of its lifeline.
func diagramGaps(participants []LaidParticipant, messageLists [][]LaidMessage) []int {
	places := map[string]int{}
	gaps := make([]int, 0, len(participants)-1)
	for place, participant := range participants {
		places[participant.ID] = place
		if place > 0 {
			gaps = append(gaps, rightReach(participants[place-1].Box)+1+look.DiagramBoxAir+leftReach(participant.Box))
		}
	}
	for _, messages := range messageLists {
		widenGaps(gaps, places, messages)
	}
	return gaps
}

// widenGaps widens each gap of a diagram to the room the messages need, by the places of the participants they name:
// a spanning label's room is shared evenly among the gaps it spans, and a message to itself takes the gap right of its
// lifeline.
func widenGaps(gaps []int, places map[string]int, messages []LaidMessage) {
	for _, message := range messages {
		first, past := min(places[message.From], places[message.To]), max(places[message.From], places[message.To])
		switch {
		case first != past:
			share := ceilingQuotient(look.DiagramLabelOffset+widestCells(message.Lines)+look.DiagramLabelAir, past-first)
			for gap := first; gap < past; gap++ {
				gaps[gap] = max(gaps[gap], share)
			}
		case first < len(gaps):
			// a message to itself loops into the gap right of its lifeline; on the last participant, which has none,
			// the diagram's width holds it
			gaps[first] = max(gaps[first], loopRoom(message))
		}
	}
}

// selfRoom is the cells right of a participant's lifeline, by its id, the widest message it sends itself needs, in any
// of the lists; none where it sends itself none.
func selfRoom(messageLists [][]LaidMessage, id string) int {
	room := 0
	for _, messages := range messageLists {
		for _, message := range messages {
			if message.From == id && message.To == id {
				room = max(room, loopRoom(message))
			}
		}
	}
	return room
}

// loopRoom is the cells right of its lifeline a message to itself needs: to its label's start, then its label, or its
// loop where that reaches further, its turn's cell among them, then the air before what follows.
func loopRoom(message LaidMessage) int {
	return look.DiagramLabelOffset + max(widestCells(message.Lines), look.DiagramSelfRoom+1) + look.DiagramLabelAir
}

// boxWidth is the cells a participant's box takes across: its widest line of the name, and the padding either side.
func boxWidth(lines []string) int {
	return look.DiagramBoxPadding + widestCells(lines) + look.DiagramBoxPadding
}

// leftReach is how many cells of a box stand left of its lifeline, half its width rounded down.
func leftReach(width int) int {
	return width / boxHalves
}

// rightReach is how many cells of a box stand right of its lifeline: the rest but the lifeline's own.
func rightReach(width int) int {
	return width - leftReach(width) - 1
}

// ceilingQuotient is a count of cells shared among parts, each part's share rounded up.
func ceilingQuotient(cells, parts int) int {
	return (cells + parts - 1) / parts
}

// wrappedText is a name or a label: its words, and the lines they are wrapped to, one at least.
type wrappedText struct {
	words string
	lines []string
}

// unwrapped is a text on one line.
func unwrapped(words string) wrappedText {
	return wrappedText{words: words, lines: []string{words}}
}

// canNarrow is whether its widest line is wider than its longest word, so that wrapping it to more lines makes it
// narrower; a line of one word, or a tie of it with a line of several, cannot.
func (text wrappedText) canNarrow() bool {
	return widestCells(text.lines) > longestWordCells(text.words)
}

// narrowed is the text wrapped to as few more lines as make its widest line narrower. It ends: with a line for each
// cell of the words the balanced width is one cell, the target is the longest word's, every line is that wide at most,
// and a text that can narrow is wider than that.
func (text wrappedText) narrowed() wrappedText {
	widest := widestCells(text.lines)
	for lineCount := len(text.lines) + 1; ; lineCount++ {
		lines := wrapWords(text.words, lineCount)
		if widestCells(lines) < widest {
			return wrappedText{words: text.words, lines: lines}
		}
	}
}

// wrapWords wraps words to lines of a balanced width, the cells of the whole shared among the lines asked for, widened
// to the longest word where a word is wider; each line takes as many words as fit, and none is broken.
func wrapWords(words string, lineCount int) []string {
	target := max(ceilingQuotient(look.CellsOf(words), lineCount), longestWordCells(words))
	lines, line, lineCells := []string{}, "", 0
	for field := range strings.FieldsSeq(words) {
		fieldCells := look.CellsOf(field)
		switch {
		case line == "":
			line, lineCells = field, fieldCells
		case lineCells+wordSpaceCells+fieldCells <= target:
			line, lineCells = line+" "+field, lineCells+wordSpaceCells+fieldCells
		default:
			lines = append(lines, line)
			line, lineCells = field, fieldCells
		}
	}
	return append(lines, line)
}

// longestWordCells is how many cells the longest word of words takes.
func longestWordCells(words string) int {
	longest := 0
	for word := range strings.FieldsSeq(words) {
		longest = max(longest, look.CellsOf(word))
	}
	return longest
}

// widestCells is how many cells the widest of lines takes.
func widestCells(lines []string) int {
	widest := 0
	for _, line := range lines {
		widest = max(widest, look.CellsOf(line))
	}
	return widest
}
