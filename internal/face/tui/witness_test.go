package tui

import (
	"image/color"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/look"
)

// seenHappenings keeps every happening a session's witness is told, in order.
type seenHappenings struct {
	seen []Happening
}

func (witness *seenHappenings) Saw(happening Happening) {
	witness.seen = append(witness.seen, happening)
}

// happeningsOf are what a test's session has told its witness so far.
func happeningsOf(test *testing.T, model Model) []Happening {
	return slices.Clone(as[*seenHappenings](test, model.witness).seen)
}

// sinceNow is a model whose witness forgets what it was told, so a test reads what comes after.
func sinceNow(test *testing.T, model Model) Model {
	as[*seenHappenings](test, model.witness).seen = nil
	return model
}

// The witness is told the page a session opens on, and each page or tab shown after, and nothing where the page shown
// stays.
func TestTheWitnessIsToldEachPageShown(test *testing.T) {
	opened := openedModel(test, "", commonWidth, commonHeight)
	resume := document.PageOf(document.PageResume)
	if got := happeningsOf(test, opened); !slices.Equal(got, []Happening{PageShown{Page: resume}}) {
		test.Fatalf("a session on the résumé told %+v; want the résumé shown", got)
	}
	second := pressed(test, sinceNow(test, opened), "2")
	shownTab := second.screen.chosenTab()
	stayed := resized(test, second, commonWidth+1, commonHeight)
	want := []Happening{PageShown{Page: resume.InTab(shownTab.slug)}}
	if got := happeningsOf(test, stayed); !slices.Equal(got, want) {
		test.Errorf("the second tab, then a resize, told %+v; want %+v", got, want)
	}
}

// A command run is told by its own name, never what was typed after it, nor a name it does not know.
func TestACommandIsToldByItsNameAlone(test *testing.T) {
	cases := []struct {
		name  string
		typed string
		want  Happening
	}{
		{name: "a command and its argument", typed: "e no-such-project", want: CommandRan{Command: CommandEdit}},
		{name: "a command by another of its names", typed: "edit no-such-project", want: CommandRan{Command: CommandEdit}},
		{name: "a name the line does not know", typed: "frobnicate the letters", want: CommandRan{Command: CommandUnknown}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			ran := commanded(test, sinceNow(test, openedModel(test, "", commonWidth, commonHeight)), testCase.typed)
			if got := happeningsOf(test, ran); len(got) == 0 || got[0] != testCase.want {
				test.Errorf(":%s told %+v; want it first to tell %+v", testCase.typed, got, testCase.want)
			}
		})
	}
}

// A search is told by how many matches it found, never what it searched for.
func TestASearchIsToldByItsCount(test *testing.T) {
	searched := pressed(test, typed(test, pressed(test, sinceNow(test, openedModel(test, "", commonWidth, commonHeight)), "/"), "qqqzzz"), "enter")
	if got := happeningsOf(test, searched); !slices.Equal(got, []Happening{SearchRan{Found: 0}}) {
		test.Errorf("a search that finds nothing told %+v; want a search of no match", got)
	}
}

// y is told by whether it found a value to copy, never the value.
func TestACopyIsToldByWhetherAValueWasFound(test *testing.T) {
	copied := pressed(test, sinceNow(test, openedModel(test, "", commonWidth, commonHeight)), "y")
	if got := happeningsOf(test, copied); !slices.Equal(got, []Happening{Copied{Found: false}}) {
		test.Errorf("y with no search told %+v; want a copy that found nothing", got)
	}
}

// The theme the terminal says it shows is told.
func TestTheThemeTheTerminalShowsIsTold(test *testing.T) {
	themed := updated(test, sinceNow(test, openedModel(test, "", commonWidth, commonHeight)), tea.BackgroundColorMsg{Color: color.White})
	if got := happeningsOf(test, themed); !slices.Equal(got, []Happening{ThemeSet{Theme: look.ThemeLight}}) {
		test.Errorf("a light background told %+v; want the light theme", got)
	}
}

// The form's steps are told, each question asked by its field, and a letter the inbox took; never what was written.
func TestTheFormsStepsAreTold(test *testing.T) {
	letters := &fakeLetters{outcome: letter.Sent{Letter: letter.Letter{}}, received: nil}
	opened := writer(test, letters)
	first := fixtureFrame(test).Form.Questions[0].Field
	if got := happeningsOf(test, opened); !slices.Contains(got, Happening(FormStepped{Step: FormOpened, Field: first})) {
		test.Fatalf("the form opened told %+v; want it opened on %s", got, first.Name())
	}
	sending, answer := sentBy(test, toMessage(test, sinceNow(test, opened)), sendKey)
	answered := updated(test, sending, answer)
	got := happeningsOf(test, answered)
	want := []Happening{
		FormStepped{Step: FormAsked, Field: letter.FieldName},
		FormStepped{Step: FormAsked, Field: letter.FieldAbout},
		FormStepped{Step: FormAsked, Field: letter.FieldMessage},
		FormStepped{Step: FormSending, Field: letter.FieldMessage},
		LetterSent{},
	}
	if !slices.Equal(got, want) {
		test.Errorf("the form written and sent told %+v; want %+v", got, want)
	}
}
