package tui

import (
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// How the command line says where a search stands, and that it found nothing, as Neovim says it
const (
	searchMark    = "/"
	matchOpening  = "["
	matchOf       = "/"
	matchClosing  = "]"
	notFoundError = "E486: Pattern not found: "
)

// searchMarks are the search confirmed last, which every painted tab marks and n and N go through, and the match
// each tab showed last.
type searchMarks struct {
	query string
	shown []shownMatch
}

// shownMatch is the place among a tab's matches of the one it showed last, and the scroll it left the tab at: n
// goes on from that match while the page stays there, and from the page's top once the reader scrolls it.
type shownMatch struct {
	place  int
	scroll int
	shown  bool
}

// commandMessage is what the command line says after a key, and whether it says something went wrong.
type commandMessage struct {
	text   string
	failed bool
}

// The steps n and N take through the matches: on to the next, and back to the one before
const (
	nextStep     = 1
	previousStep = -1
)

// matchWay is the way n or N goes through the matches: the step it takes from the match the tab showed last, and
// the match it goes to by the page's top line where the tab shows none.
type matchWay struct {
	step     int
	byTheTop func(matches []int, line int) int
}

// onward is n's way: to the next match, or the first at or after the page's top line.
func onward() matchWay {
	return matchWay{step: nextStep, byTheTop: matchAtOrAfter}
}

// back is N's way: to the match before, or the last before the page's top line.
func back() matchWay {
	return matchWay{step: previousStep, byTheTop: matchBefore}
}

// startSearch opens the search line, empty, after a slash: the chosen tab marks nothing until the reader types,
// where Neovim keeps the marks of the search before until then.
func (model Model) startSearch() (Model, tea.Cmd) {
	model.mode = searchMode{typed: "", begunAt: model.screen.chosenScroll()}
	return model.withScreen(model.screen.repaintedChosen(model.incsearch())), nil
}

// endSearch takes the search away, its marks and the matches it showed with it.
func (model Model) endSearch() (Model, tea.Cmd) {
	if !model.screen.searching() {
		return model, nil
	}
	return model.withScreen(model.screen.markedWith("")), nil
}

// typedInSearch is the model after a key while the reader types a search: Enter searches; any other key edits the
// line, or leaves it unsought.
func (model Model) typedInSearch(typing searchMode, key tea.KeyPressMsg) Model {
	typing, edit := typing.key(key)
	switch edit {
	case lineChanged:
		model.mode = typing
		return model.withScreen(model.screen.retyped(model.incsearch()))
	case lineLeft:
		return model.searchLeft(typing.begunAt)
	case lineEntered:
		return model.searched(typing)
	case lineKept:
	}
	return model
}

// retyped is the screen after what is typed changes, as Neovim's incsearch shows it: the chosen tab painted again
// with what is typed marked, its page at the first match at or after the line the search began at, or back at
// that line where nothing matches.
func (screen screen) retyped(typing incsearch) screen {
	screen = screen.repaintedChosen(typing)
	drawn := screen.drawn.tabs[screen.chosen]
	if named := drawn.marks.named; named.occurrence != noMatch {
		return screen.scrolledToward(named.line, drawn.spotOf(named)).withMatchLinkTop(named.line)
	}
	return screen.scrolledTo(typing.begunAt)
}

// spotOf is where a match a tab's count names stands: its line, and the column its letters start at.
func (page paintedPage) spotOf(named namedMatch) spot {
	column := 0
	for _, piece := range page.marked[named.line].runs {
		if piece.occurrence == named.occurrence {
			break
		}
		column += textWidth(piece.text)
	}
	return spot{line: named.line, column: column}
}

// searchLeft is the model after the reader leaves the search line unconfirmed: the chosen tab marks the search
// before it again, and its page is back where it stood.
func (model Model) searchLeft(begunAt int) Model {
	model.mode = backToNormal()
	return model.withScreen(model.screen.repaintedChosen(model.incsearch()).scrolledTo(begunAt))
}

// searched is the model after the search typed is confirmed: every tab painted again with its matches marked, no
// match shown yet on any, and the page at the first match at or after its top line, the one the typing showed.
// Enter on nothing typed leaves the search line as Esc does. The witness is told how many matches it found.
func (model Model) searched(typing searchMode) Model {
	if typing.typed == "" {
		return model.searchLeft(typing.begunAt)
	}
	model.mode = backToNormal()
	marked := model.screen.markedWith(typing.typed)
	model.witness.Saw(SearchRan{Found: marked.foundOn()})
	return model.matched(marked.toMatch(func(matches []int) int { return matchAtOrAfter(matches, marked.chosenScroll()) }))
}

// nextMatch goes a match on, from the one the tab showed last, or from the page's top line, as Enter does, where it
// shows none.
func (model Model) nextMatch() (Model, tea.Cmd) {
	shown := model.screen
	return model.matched(shown.toMatch(func(matches []int) int { return shown.stepped(matches, onward()) })), nil
}

// previousMatch goes a match back, from the one the tab showed last, or from the page's top line.
func (model Model) previousMatch() (Model, tea.Cmd) {
	shown := model.screen
	return model.matched(shown.toMatch(func(matches []int) int { return shown.stepped(matches, back()) })), nil
}

// matched is the model drawn on the screen a match left, the command line saying what the screen said of it.
func (model Model) matched(shown screen, said commandMessage) Model {
	model.said = said
	return model.withScreen(shown)
}

// searching is whether the screen marks a search confirmed.
func (screen screen) searching() bool {
	return screen.marks.query != ""
}

// markedWith is the screen with every tab painted again to mark a search, no match shown yet on any; none where the
// query is empty.
func (screen screen) markedWith(query string) screen {
	screen.marks = searchMarks{query: query, shown: make([]shownMatch, len(screen.tabs))}
	return screen.repaintedPages(incsearchOff())
}

// stepped is the place of the match a step one way goes to: a step from the match the tab showed last, while the page
// stays there, round from the last to the first; with none, the match the way picks by the page's top line.
func (screen screen) stepped(matches []int, way matchWay) int {
	if last, standing := screen.standingMatch(); standing {
		return wrapped(last.place+way.step, len(matches))
	}
	return way.byTheTop(matches, screen.positions[screen.chosen].scroll)
}

// standingMatch is the match the chosen tab showed last, while its page stays where the match left it, and whether
// there is one: n steps on from it, and y copies from its line.
func (screen screen) standingMatch() (shownMatch, bool) {
	last := screen.marks.shown[screen.chosen]
	return last, last.shown && last.scroll == screen.positions[screen.chosen].scroll
}

// toMatch is the screen at a match of the chosen tab, the one a choice picks among its matches, and what the command
// line says: which of how many it is, or that the search found nothing in the tab; nothing where no search is.
func (screen screen) toMatch(choose func(matches []int) int) (screen, commandMessage) {
	query, matches := screen.marks.query, screen.drawn.tabs[screen.chosen].matches
	if query == "" {
		return screen, commandMessage{text: "", failed: false}
	}
	if len(matches) == 0 {
		return screen, commandMessage{text: notFoundError + query, failed: true}
	}
	place := choose(matches)
	said := commandMessage{text: searchMark + query + space + matchCount(place, len(matches)), failed: false}
	screen = screen.scrolledToward(matches[place], screen.drawn.tabs[screen.chosen].spotOf(namedAt(matches, place))).withMatchLinkTop(matches[place])
	screen = screen.withShownMatch(screen.chosen, shownMatch{place: place, scroll: screen.positions[screen.chosen].scroll, shown: true})
	return screen.renamed(), said
}

// withShownMatch is the screen with a tab, by its place, having shown a match last.
func (screen screen) withShownMatch(place int, shown shownMatch) screen {
	screen.marks.shown = slices.Clone(screen.marks.shown)
	screen.marks.shown[place] = shown
	return screen
}

// renamed is the screen with the chosen tab's match its count names named anew, as a search confirmed, n and N name
// it once the search line is left: the line of the match named before and the line of the one named now painted
// again, and no other.
func (screen screen) renamed() screen {
	drawn := screen.drawn.tabs[screen.chosen]
	marks := drawn.marks
	marks.named = screen.namedMatchOf(screen.chosen, drawn.matches, incsearchOff())
	changed := []int{}
	for _, named := range []namedMatch{drawn.marks.named, marks.named} {
		if named.occurrence != noMatch {
			changed = append(changed, named.line)
		}
	}
	return screen.repaintedLines(changed, marks)
}

// repaintedLines is the screen with lines of the chosen tab painted again, each once, as new marks set their runs
// apart, and no other line.
func (screen screen) repaintedLines(changed []int, marks pageMarks) screen {
	drawn := screen.drawn.tabs[screen.chosen]
	lines := slices.Clone(drawn.lines)
	slices.Sort(changed)
	for _, line := range slices.Compact(changed) {
		lines[line] = screen.paint.pageLine(drawn.marked[line], screen.frame, nil, marks.on(line))
	}
	drawn.lines, drawn.marks = lines, marks
	return screen.withDrawnTab(screen.chosen, drawn)
}

// matchCount says which match of how many a place among them is, as Neovim counts them: "[2/5]".
func matchCount(place, count int) string {
	return matchOpening + strconv.Itoa(place+1) + matchOf + strconv.Itoa(count) + matchClosing
}

// incsearch is the search the reader types, as the chosen tab marks it while they type, as Neovim's incsearch does:
// what is typed, the line the search began at, and whether they type one at all.
type incsearch struct {
	typed   string
	begunAt int
	on      bool
}

// incsearch is the search the mode types, off in any mode but the search's.
func (model Model) incsearch() incsearch {
	switch typing := model.mode.(type) {
	case searchMode:
		return incsearch{typed: typing.typed, begunAt: typing.begunAt, on: true}
	case normalMode, commandMode, keysMode, formMode:
	}
	return incsearchOff()
}

// incsearchOff is the search typed where the reader types none.
func incsearchOff() incsearch {
	return incsearch{typed: "", begunAt: 0, on: false}
}

// markedQuery is the search a tab marks: what the reader types, on the chosen tab while they type it; the search
// confirmed last everywhere else.
func (screen screen) markedQuery(place int, typing incsearch) string {
	if typing.on && place == screen.chosen {
		return typing.typed
	}
	return screen.marks.query
}

// matchAtOrAfter is the place of the first match on a line or after it, or the first of all after the last.
func matchAtOrAfter(matches []int, line int) int {
	return max(slices.IndexFunc(matches, func(matching int) bool { return matching >= line }), 0)
}

// matchBefore is the place of the last match before a line, or the last of all before the first.
func matchBefore(matches []int, line int) int {
	for place, matching := range slices.Backward(matches) {
		if matching < line {
			return place
		}
	}
	return len(matches) - 1
}

// matchedRun is a run of a line, and which match of the search on its line it is part of, counted from the line's
// first, noMatch where it is none.
type matchedRun struct {
	run
	occurrence int
}

// noMatch is the occurrence of a run that is no match, and of a line's named match where its line names none.
const noMatch = -1

// namedMatch is the match a tab's count names: its place among the tab's matches, its line, and which match of the
// line it is, noMatch where the tab names none.
type namedMatch struct {
	place      int
	line       int
	occurrence int
}

// noneNamed is a tab's named match where it names none.
func noneNamed() namedMatch {
	return namedMatch{place: noMatch, line: noMatch, occurrence: noMatch}
}

// occurrenceOn is which match of a line the count names, noMatch where it names none there.
func (named namedMatch) occurrenceOn(line int) int {
	if named.occurrence == noMatch || named.line != line {
		return noMatch
	}
	return named.occurrence
}

// namedMatchOf is the match a tab's count names among its matches: on the chosen tab while the reader types, the
// first at or after the line the search began at, as the line counts it; else the one the tab showed last.
func (screen screen) namedMatchOf(place int, matches []int, typing incsearch) namedMatch {
	if typing.on && place == screen.chosen {
		return namedAt(matches, matchAtOrAfter(matches, typing.begunAt))
	}
	if place < len(screen.marks.shown) && screen.marks.shown[place].shown {
		return namedAt(matches, screen.marks.shown[place].place)
	}
	return noneNamed()
}

// namedAt is the match at a place among a tab's matches, in order, named; none where no match stands there. A line's
// matches stand side by side among them, so which of its line a match is counts from the line's first.
func namedAt(matches []int, place int) namedMatch {
	if place < 0 || place >= len(matches) {
		return noneNamed()
	}
	line := matches[place]
	return namedMatch{place: place, line: line, occurrence: place - slices.Index(matches, line)}
}

// markedLine is a line with each match of the search parted into a run of its own, and how many matches it holds.
type markedLine struct {
	runs       []matchedRun
	matchCount int
}

// markedLineOf is a line with each match of a query, whatever its case, marked; with no query, the line as it is.
func markedLineOf(shown line, query string) markedLine {
	letters := []rune{}
	for _, piece := range shown {
		letters = append(letters, []rune(piece.text)...)
	}
	queryLetters := []rune(query)
	starts := matchStarts(letters, queryLetters)
	return markedLine{runs: partedRuns(shown, matchMarks(starts, len(letters), len(queryLetters))), matchCount: len(starts)}
}

// matchStarts are the places of the letters each match of a query starts at, whatever its case. Matches never
// overlap, as Neovim's do not: the next is sought after the end of the one before.
func matchStarts(letters, query []rune) []int {
	starts := []int{}
	if len(query) == 0 {
		return starts
	}
	for start := 0; start+len(query) <= len(letters); {
		if !strings.EqualFold(string(letters[start:start+len(query)]), string(query)) {
			start++
			continue
		}
		starts = append(starts, start)
		start += len(query)
	}
	return starts
}

// matchMarks are which match each of a count of letters lies in, noMatch where none, the matches starting at places
// and each as long as the query.
func matchMarks(starts []int, letterCount, queryLength int) []int {
	marks := slices.Repeat([]int{noMatch}, letterCount)
	for occurrence, start := range starts {
		for index := range queryLength {
			marks[start+index] = occurrence
		}
	}
	return marks
}

// partedRuns are a line's runs parted where a letter's mark differs from the one before it, each part marked as
// its letters are.
func partedRuns(shown line, marks []int) []matchedRun {
	matched := []matchedRun{}
	place := 0
	for _, piece := range shown {
		pieceLetters := []rune(piece.text)
		start := 0
		for index := range pieceLetters {
			if index > start && marks[place+index] != marks[place+start] {
				matched = append(matched, partOf(piece, pieceLetters[start:index], marks[place+start]))
				start = index
			}
		}
		if start < len(pieceLetters) {
			matched = append(matched, partOf(piece, pieceLetters[start:], marks[place+start]))
		}
		place += len(pieceLetters)
	}
	return matched
}

func partOf(piece run, letters []rune, occurrence int) matchedRun {
	piece.text = string(letters)
	return matchedRun{run: piece, occurrence: occurrence}
}
