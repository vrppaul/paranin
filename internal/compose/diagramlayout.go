package compose

import (
	"slices"
	"strings"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/look"
)

// The halves a box's lifeline cuts it into: the left one, rounded down, before the lifeline, the rest after it
const boxHalves = 2

// The words of a text are held by one space on a line
const wordSeparator = " "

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

// LayOut lays a drawing out in a room of cells: wrapped where it is wider than the room, by words and a path after its
// slashes, never a word broken, and as little as the room asks.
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
// wrapped as little as the room asks: texts are narrowed, the widest first, while the grid is wider than the room or
// until none can be; then every text takes back the lines that leave the grid within the room, or, where no wrapping
// brought it there, no wider than the narrowest width reached, so a text that does not hold that width stands on one
// line.
func layOutGrid(participants []document.Participant, messageLists [][]document.Message, room int) []LaidDrawing {
	plan := newWrapPlan(participants, messageLists)
	for plan.width() > room {
		if !plan.narrowOne() {
			break
		}
	}
	plan.relax(max(room, plan.width()))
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

// narrowOne narrows the widest text that can narrow by one step, the first in the plan's order where two are as wide,
// and is whether there was one. It ends: a text narrows only as far as its longest piece.
func (plan *wrapPlan) narrowOne() bool {
	var widest *wrappedText
	for _, text := range plan.texts() {
		if text.canNarrow() && (widest == nil || widestCells(text.lines) > widestCells(widest.lines)) {
			widest = text
		}
	}
	if widest == nil {
		return false
	}
	*widest = widest.narrowed()
	return true
}

// relax gives each wrapped text back one line at a time while the grid stays within a bound of cells, until none can
// take one.
func (plan *wrapPlan) relax(bound int) {
	for changed := true; changed; {
		changed = false
		for _, text := range plan.texts() {
			changed = plan.takeBackLine(text, bound) || changed
		}
	}
}

// takeBackLine wraps a text to fewer lines and is whether it did, where the grid stays within a bound of cells.
func (plan *wrapPlan) takeBackLine(text *wrappedText, bound int) bool {
	previous := *text
	for lineCount := len(previous.lines) - 1; lineCount >= 1; lineCount-- {
		lines := wrapPieces(previous.pieces, lineCount)
		if len(lines) >= len(previous.lines) {
			continue
		}
		text.lines = lines
		if plan.width() <= bound {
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

// wrappedText is a name or a label: its pieces, and the lines they are wrapped to, one at least.
type wrappedText struct {
	pieces []piece
	lines  []string
}

// unwrapped is a text on one line.
func unwrapped(words string) wrappedText {
	return wrappedText{pieces: piecesOf(words), lines: []string{words}}
}

// canNarrow is whether its widest line is wider than its longest piece, so that wrapping it to more lines makes it
// narrower; a line of one piece, or a tie of it with a line of several, cannot.
func (text wrappedText) canNarrow() bool {
	return widestCells(text.lines) > longestPieceCells(text.pieces)
}

// narrowed is the text wrapped to as few more lines as make its widest line narrower. It ends: with a line for each
// cell of the words the balanced width is one cell, the target is the longest piece's, every line is that wide at most,
// and a text that can narrow is wider than that.
func (text wrappedText) narrowed() wrappedText {
	widest := widestCells(text.lines)
	for lineCount := len(text.lines) + 1; ; lineCount++ {
		lines := wrapPieces(text.pieces, lineCount)
		if widestCells(lines) < widest {
			return wrappedText{pieces: text.pieces, lines: lines}
		}
	}
}

// piece is a part of a text that wrapping may put on a line of its own, and never breaks.
type piece struct {
	text  string
	cells int
	// separator is what stands before it when it follows another piece on a line: a space between words, nothing
	// between the parts of a path, nothing before the first piece of a text
	separator      string
	separatorCells int
}

// piecesOf are the pieces of a text: each of its words, split after every run of slashes, so that a path breaks as
// print breaks it. A run stays with the piece before it and a leading run with the piece after it, so no piece is a
// bare run of slashes unless a word is one.
func piecesOf(words string) []piece {
	pieces := []piece{}
	for field := range strings.FieldsSeq(words) {
		separator := wordSeparator
		if len(pieces) == 0 {
			separator = ""
		}
		for _, part := range splitAfterSlashes(field) {
			pieces = append(pieces, piece{text: part, cells: look.CellsOf(part), separator: separator, separatorCells: look.CellsOf(separator)})
			separator = ""
		}
	}
	return pieces
}

// splitAfterSlashes splits a word after each run of slashes that has something before it and something after it.
func splitAfterSlashes(word string) []string {
	parts, start := []string{}, 0
	for index := range len(word) - 1 {
		endsRun := word[index] == '/' && word[index+1] != '/'
		if endsRun && strings.Trim(word[start:index+1], "/") != "" {
			parts = append(parts, word[start:index+1])
			start = index + 1
		}
	}
	return append(parts, word[start:])
}

// wrapPieces wraps pieces to lines of a balanced width, the cells of the whole shared among the lines asked for,
// widened to the longest piece where a piece is wider; each line takes as many pieces as fit, and none is broken.
func wrapPieces(pieces []piece, lineCount int) []string {
	whole := 0
	for _, next := range pieces {
		whole += next.separatorCells + next.cells
	}
	target := max(ceilingQuotient(whole, lineCount), longestPieceCells(pieces))
	lines, line, lineCells := []string{}, "", 0
	for _, next := range pieces {
		switch {
		case line == "":
			line, lineCells = next.text, next.cells
		case lineCells+next.separatorCells+next.cells <= target:
			line, lineCells = line+next.separator+next.text, lineCells+next.separatorCells+next.cells
		default:
			lines = append(lines, line)
			line, lineCells = next.text, next.cells
		}
	}
	return append(lines, line)
}

// longestPieceCells is how many cells the widest of pieces takes.
func longestPieceCells(pieces []piece) int {
	longest := 0
	for _, next := range pieces {
		longest = max(longest, next.cells)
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
