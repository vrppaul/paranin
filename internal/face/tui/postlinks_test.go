package tui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/vrppaul/paranin/internal/document"
)

// The addresses of a hand-made post's two links in its text and of its picture, and the picture's alt text
const (
	firstLinkAddress  = "https://first.example.test/reading"
	secondLinkAddress = "https://second.example.test/slowly"
	pictureAddress    = "https://example.test/blog/reading-slowly/shelf.svg"
	pictureAlt        = "A shelf of books read twice"
)

// linkedParagraph is a paragraph of a post holding a link to an address among its words.
func linkedParagraph(before, linked, address string) document.Paragraph {
	return document.Paragraph{Spans: []document.Span{
		document.Text{Text: before + " "},
		document.Link{Target: document.Address{URL: address}, Spans: textOf(linked)},
		document.Text{Text: " and words after it."},
	}}
}

// handPicture is a picture of a post, by its file's name, its alt text and its caption.
func handPicture(name, alt, caption string) document.Figure {
	return document.Figure{Picture: document.File{Page: document.PostPage("reading-slowly"), Name: name}, Alt: alt, Caption: caption, Width: 1, Height: 1}
}

// linksPost is a hand-made post, on a screen that shows it whole, of a paragraph with a link, another with another,
// and a picture.
func linksPost(test *testing.T) Model {
	return handPost(test, commonWidth, tallHeight,
		linkedParagraph("Read", "the first", firstLinkAddress),
		linkedParagraph("Then", "the second", secondLinkAddress),
		handPicture("shelf.svg", pictureAlt, ""),
	)
}

// copiedBy is what the command a message to a model gives, as copying an address to the reader's clipboard gives it,
// none where no command comes.
func copiedBy(model Model, message tea.Msg) tea.Msg {
	_, command := model.Update(message)
	if command == nil {
		return nil
	}
	return command()
}

// copyOf is what the command that copies an address to the reader's clipboard gives.
func copyOf(address string) tea.Msg {
	return tea.SetClipboard(address)()
}

// In a post j and k choose its links in sight as lynx does (DESIGN.md, The TUI): j the next link below the one chosen,
// or from the page's top where none is, k the one before, or from its foot, where the way to all posts is the last.
// Enter copies the address of the link chosen, a link's in the text or a picture's; with none chosen it copies nothing.
func TestAPostsKeysChooseItsLinksInSight(test *testing.T) {
	cases := []struct {
		name   string
		keys   []string
		copied tea.Msg
	}{
		{name: "none chosen", keys: nil, copied: nil},
		{name: "j, the first link", keys: []string{"j"}, copied: copyOf(firstLinkAddress)},
		{name: "j twice, the second", keys: []string{"j", "j"}, copied: copyOf(secondLinkAddress)},
		{name: "j to the picture", keys: []string{"j", "j", "j"}, copied: copyOf(pictureAddress)},
		{name: "j past the picture and k back", keys: []string{"j", "j", "j", "j", "k"}, copied: copyOf(pictureAddress)},
		{name: "j twice and k back", keys: []string{"j", "j", "k"}, copied: copyOf(firstLinkAddress)},
		{name: "k twice from the page's foot", keys: []string{"k", "k"}, copied: copyOf(pictureAddress)},
		{name: "the arrows", keys: []string{"down", "down", "up"}, copied: copyOf(firstLinkAddress)},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := copiedBy(pressed(test, linksPost(test), testCase.keys...), keyPress(test, "enter")); got != testCase.copied {
				test.Errorf("after %q Enter gave %v, want %v", testCase.keys, got, testCase.copied)
			}
		})
	}
}

// Where no link is in sight below, j scrolls the post a line, as on text with no link, and chooses none; once a link
// comes in sight, j and k choose it, k from the foot the way to all posts first. A move that takes the link chosen out
// of sight moves the choice to the link in sight nearest where the page went: G to the foot's last.
func TestAPostsKeysScrollWhereNoLinkIsInSight(test *testing.T) {
	// the post's title, on its first row
	const title = "Coded"
	words := slices.Repeat([]document.Block{document.Paragraph{Spans: textOf("Words with no link.")}}, commonHeight)
	cases := []struct {
		name   string
		blocks []document.Block
		keys   []string
		lacks  string
		copied tea.Msg
	}{
		{name: "j scrolls a line", blocks: append(slices.Clone(words), linkedParagraph("At", "the end", secondLinkAddress)), keys: []string{"j"}, lacks: title, copied: nil},
		{name: "G and k twice choose the text's link in sight", blocks: append(slices.Clone(words), linkedParagraph("At", "the end", secondLinkAddress)), keys: []string{"G", "k", "k"}, lacks: title, copied: copyOf(secondLinkAddress)},
		{
			name: "the first chosen, then G moves the choice to the last, k to the one before", keys: []string{"j", "G", "k"}, lacks: title, copied: copyOf(secondLinkAddress),
			blocks: slices.Concat([]document.Block{linkedParagraph("At", "the start", firstLinkAddress)}, words, []document.Block{linkedParagraph("At", "the end", secondLinkAddress)}),
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := pressed(test, handPost(test, commonWidth, commonHeight, testCase.blocks...), testCase.keys...)
			if screen := screenOf(test, model); strings.Contains(aboveTheFooter(screen), testCase.lacks) {
				test.Errorf("after %q the screen =\n%s\nwant the post scrolled past %q", testCase.keys, screen, testCase.lacks)
			}
			if got := copiedBy(model, keyPress(test, "enter")); got != testCase.copied {
				test.Errorf("after %q Enter gave %v, want %v", testCase.keys, got, testCase.copied)
			}
		})
	}
}

// A move that takes the link chosen out of sight, where no other link is in sight, drops the choice: the post's first
// link chosen, going to a heading far below it leaves none chosen, so back at the top Enter copies nothing.
func TestAMoveThatLeavesNoLinkInSightDropsTheChoice(test *testing.T) {
	words := slices.Repeat([]document.Block{document.Paragraph{Spans: textOf("Words with no link.")}}, commonHeight)
	later := document.Section{Title: textOf("Later on"), Name: "later-on", Blocks: words}
	post := handPost(test, commonWidth, commonHeight, slices.Concat([]document.Block{linkedParagraph("At", "the start", firstLinkAddress)}, words, []document.Block{later})...)
	cases := []struct {
		name   string
		moved  Model
		copied tea.Msg
	}{
		{name: "the link kept in sight", moved: pressed(test, post, "j", "g", "g"), copied: copyOf(firstLinkAddress)},
		{name: "a heading gone to, and back", moved: pressed(test, commanded(test, pressed(test, post, "j"), later.Name), "g", "g"), copied: nil},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := copiedBy(testCase.moved, keyPress(test, "enter")); got != testCase.copied {
				test.Errorf("after the move Enter gave %v, want %v", got, testCase.copied)
			}
		})
	}
}

// A plain click on a link of a post's text, or anywhere inside a picture's frame, copies its address, as Enter on it
// does; a click on words of no link copies nothing.
func TestAClickOnAPostsLinkCopiesItsAddress(test *testing.T) {
	post := linksPost(test)
	screen := screenOf(test, post)
	// the row of room inside the picture's frame, over its alt text
	insideTheFrame := cellOf(test, screen, pictureAlt)
	insideTheFrame.row--
	cases := []struct {
		name    string
		clicked screenCell
		copied  tea.Msg
	}{
		{name: "a link's words", clicked: cellOf(test, screen, "the second"), copied: copyOf(secondLinkAddress)},
		{name: "a picture's alt text", clicked: cellOf(test, screen, pictureAlt), copied: copyOf(pictureAddress)},
		{name: "a picture's frame, over its alt text", clicked: insideTheFrame, copied: copyOf(pictureAddress)},
		{name: "words of no link", clicked: cellOf(test, screen, "words after it"), copied: nil},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := copiedBy(post, clickOn(testCase.clicked, tea.MouseLeft)); got != testCase.copied {
				test.Errorf("a click on %v gave %v, want %v", testCase.clicked, got, testCase.copied)
			}
		})
	}
}

// The command line says what Enter or a click copied: the address handed to the clipboard.
func TestTheCommandLineSaysTheAddressCopied(test *testing.T) {
	cases := []struct {
		name   string
		copied Model
	}{
		{name: "Enter", copied: pressed(test, linksPost(test), "j", "enter")},
		{name: "a click", copied: clickedOn(test, linksPost(test), "the first")},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if said := commandLineOf(screenOf(test, testCase.copied)); !strings.Contains(said, firstLinkAddress) {
				test.Errorf("after %s the command line = %q, want %q in it", testCase.name, said, firstLinkAddress)
			}
		})
	}
}

// A link a line breaks beside a source with a link of its own stays one link, and so does the source's: on a screen
// with the sources beside the text, j chooses the text's link, the next j the source's, and k back from the link after
// it the source's again.
func TestALinkBesideASourceStaysOneLink(test *testing.T) {
	const sourceAddress = "https://source.example.test/reading"
	// words enough that each link runs on over several lines of its column
	longWords := strings.TrimSpace(strings.Repeat("the words of a link that runs on ", 6))
	source := document.Note{Number: 1, Spans: []document.Span{
		document.Text{Text: "See "},
		document.Link{Target: document.Address{URL: sourceAddress}, Spans: textOf(longWords)},
	}}
	paragraph := document.Paragraph{Spans: []document.Span{
		document.Text{Text: "Read"},
		source,
		document.Text{Text: " "},
		document.Link{Target: document.Address{URL: firstLinkAddress}, Spans: textOf(longWords)},
	}}
	post := handPost(test, sourcedWidth, tallHeight, paragraph)
	cases := []struct {
		name   string
		keys   []string
		copied tea.Msg
	}{
		{name: "j, the text's link", keys: []string{"j"}, copied: copyOf(firstLinkAddress)},
		{name: "j twice, the source's", keys: []string{"j", "j"}, copied: copyOf(sourceAddress)},
		{name: "j past the source's and k back", keys: []string{"j", "j", "j", "k"}, copied: copyOf(sourceAddress)},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := copiedBy(pressed(test, post, testCase.keys...), keyPress(test, "enter")); got != testCase.copied {
				test.Errorf("after %q Enter gave %v, want %v", testCase.keys, got, testCase.copied)
			}
		})
	}
}

// A post's link to a page of the site opens that page, as :e does, where a link off the site copies its address.
func TestAPostsLinkToThePagesOfTheSiteOpensThem(test *testing.T) {
	resume := document.Page{Kind: document.PageResume, Slug: "", Tab: "", Filter: "", Revision: "", Translation: ""}
	post := handPost(test, commonWidth, tallHeight, document.Paragraph{Spans: []document.Span{
		document.Text{Text: "Back to "}, document.Link{Target: resume, Spans: textOf("the résumé")},
	}})
	// the footer's window of the hand-made résumé, named as handPost names it
	const resumeShown = "1:home*"
	if footer := footerOf(screenOf(test, pressed(test, post, "j", "enter"))); !strings.Contains(footer, resumeShown) {
		test.Errorf("after j and Enter on a link to the résumé the footer = %q, want %q", footer, resumeShown)
	}
}

// j and k reach a post's every link, its head's and its foot's too, so the way on is found without a mouse: j from the
// top the head's first, the translation's, and then its tag, which Enter opens; from the foot k the pane of the post
// before, then the way to all posts, the blog's list, or to all parts, the series' group on the list by series.
func TestAPostsKeysReachItsHeadAndItsFoot(test *testing.T) {
	// what tells the lists apart: the older post's tile, which the list of the newer post's tag lacks, and the title
	// of a part to come, which only the list by series holds
	const (
		olderPost  = "Reading slowly"
		seriesOnly = "Reading aloud"
	)
	drawing := sessionDrawing(contentWith(test, secondPost()), false)
	cases := []struct {
		name    string
		opening string
		keys    []string
		footer  string
		holds   string
	}{
		{name: "the head's translation", opening: "blog/1", keys: []string{"j", "enter"}, footer: russianListBesidePost, holds: ""},
		{name: "the head's tag", opening: "blog/1", keys: []string{"j", "j", "enter"}, footer: listAlone, holds: olderPost},
		{name: "the foot's pane", opening: "blog/3", keys: []string{"G", "k", "enter"}, footer: postRead, holds: ""},
		{name: "the way to all posts", opening: "blog/3", keys: []string{"G", "k", "k", "enter"}, footer: listAlone, holds: olderPost},
		{name: "the way to all parts", opening: "blog/1", keys: []string{"G", "k", "k", "enter"}, footer: listAlone, holds: seriesOnly},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			screen := screenOf(test, pressed(test, New(HoldingsOf(drawing), sessionOf(testCase.opening, roomyWidth, roomyHeight)), testCase.keys...))
			if footer := footerOf(screen); !strings.Contains(footer, testCase.footer) || !strings.Contains(screen, testCase.holds) {
				test.Errorf("on %s after %q the screen =\n%s\nwant %q in the footer and %q on it", testCase.opening, testCase.keys, screen, testCase.footer, testCase.holds)
			}
		})
	}
}

// The code of a hand-made post's two blocks: one of a line, and one of several, a tab and a line wider than any frame
// among them, as written
const (
	oneLineCode  = "go install example.test/tidy@latest"
	severalLines = "func slowly(page string) int {\n\treturn len(page) * 2 // " + "a comment that runs on past the frame's right edge, wrapped on the screen\n}"
	// how many lines the block of several lines holds
	severalLinesCount = 3
)

// codeBlockOf is a post's block of code, as written.
func codeBlockOf(code string) document.CodeBlock {
	return document.CodeBlock{Language: "go", Runs: []document.CodeRun{{Kind: document.CodePlain, Text: code}}}
}

// codePost is a hand-made post, on a screen that shows it whole, of a paragraph, a block of code of a line and one of
// several.
func codePost(test *testing.T) Model {
	return handPost(test, commonWidth, tallHeight, document.Paragraph{Spans: textOf("Words before the code.")}, codeBlockOf(oneLineCode), codeBlockOf(severalLines))
}

// A post's block of code is a stop as a link is: j chooses it, and Enter on it, or a plain click inside its frame,
// copies its code as written, whole, whatever the frame wrapped of it on the screen.
func TestAPostsCodeIsChosenAndCopied(test *testing.T) {
	post := codePost(test)
	screen := screenOf(test, post)
	cases := []struct {
		name    string
		message tea.Msg
		shown   Model
		copied  tea.Msg
	}{
		{name: "j and Enter, a line", shown: pressed(test, post, "j"), message: keyPress(test, "enter"), copied: copyOf(oneLineCode)},
		{name: "j twice and Enter, several lines", shown: pressed(test, post, "j", "j"), message: keyPress(test, "enter"), copied: copyOf(severalLines)},
		{name: "a click on a line's code", shown: post, message: clickOn(cellOf(test, screen, "go install"), tea.MouseLeft), copied: copyOf(oneLineCode)},
		{name: "a click on several lines' code", shown: post, message: clickOn(cellOf(test, screen, "func slowly"), tea.MouseLeft), copied: copyOf(severalLines)},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := copiedBy(testCase.shown, testCase.message); got != testCase.copied {
				test.Errorf("after %v the command gave %v, want %v", testCase.message, got, testCase.copied)
			}
		})
	}
}

// The command line says what copying a block of code copied: a line's code itself, and of several lines how many.
func TestTheCommandLineSaysTheCodeCopied(test *testing.T) {
	cases := []struct {
		name string
		keys []string
		said string
	}{
		{name: "a line", keys: []string{"j", "enter"}, said: oneLineCode},
		{name: "several lines", keys: []string{"j", "j", "enter"}, said: fixtureFrame(test).Words.CopiedLines.Of(severalLinesCount)},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if said := commandLineOf(screenOf(test, pressed(test, codePost(test), testCase.keys...))); !strings.Contains(said, testCase.said) {
				test.Errorf("after %q the command line = %q, want %q in it", testCase.keys, said, testCase.said)
			}
		})
	}
}

// A picture in a post stands in a frame as its alt text whole, its address whole, a link to the picture, and its
// caption: on a screen of 100 cells and of 80, with a short alt text and a long one, and an address wider than the
// frame.
func TestAPictureHoldsItsAltTextAndItsAddress(test *testing.T) {
	const (
		narrowScreen = 80
		caption      = "The shelf by the window"
		longName     = "a-picture-whose-name-runs-on-past-the-frame-of-a-narrow-screen/shelf.svg"
	)
	longAlt := strings.Repeat("a shelf of books read twice and again, ", 4) + "slowly"
	cases := []struct {
		name    string
		screen  int
		alt     string
		file    string
		address string
	}{
		{name: "100 cells", screen: commonWidth, alt: pictureAlt, file: "shelf.svg", address: pictureAddress},
		{name: "80 cells", screen: narrowScreen, alt: pictureAlt, file: "shelf.svg", address: pictureAddress},
		{name: "a long alt text", screen: narrowScreen, alt: longAlt, file: "shelf.svg", address: pictureAddress},
		{name: "an address wider than the frame", screen: narrowScreen, alt: pictureAlt, file: longName, address: "https://example.test/blog/reading-slowly/" + longName},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			model := handPost(test, testCase.screen, tallHeight, handPicture(testCase.file, testCase.alt, caption))
			// the frame's words read joined, without its sides, so a text broken across its rows reads whole
			read := strings.Join(strings.Fields(strings.ReplaceAll(aboveTheFooter(screenOf(test, model)), frameDown, "")), "")
			for _, want := range []string{testCase.alt, testCase.address, caption} {
				if !strings.Contains(read, strings.Join(strings.Fields(want), "")) {
					test.Errorf("the post read joined = %q, want %q in it", read, want)
				}
			}
			if leads := strings.Count(model.View().Content, ansi.SetHyperlink(testCase.address)); leads == 0 {
				test.Errorf("the post =\n%q\nwant its rows leading to %q", model.View().Content, testCase.address)
			}
		})
	}
}
