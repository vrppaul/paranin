package card

import (
	"bytes"
	"errors"
	"image/png"
	"testing"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// A card is drawn as a PNG of Open Graph's size for a page's image.
func TestACardIsDrawnAsAPictureOfItsSize(test *testing.T) {
	drawn, err := Draw(test.Context(), fixtures.TypstProgram(test), Resume{Name: "Mira Example", Title: []string{"Software Engineer", "Go"}, WayIn: fixtureWayIn})
	if err != nil {
		test.Fatalf("Draw = %v, want a picture", err)
	}
	size, err := png.DecodeConfig(bytes.NewReader(drawn))
	if err != nil || size.Width != assets.CardWidth || size.Height != assets.CardHeight {
		test.Errorf("the card drawn = %d×%d (%v), want a PNG %d×%d", size.Width, size.Height, err, assets.CardWidth, assets.CardHeight)
	}
}

// The cards' mark stands in block letters on every card, so a mark with a letter they cannot draw is refused, on the
// list's card as on a post's, before Typst is run.
func TestAMarkTheBlockLettersCannotDrawIsRefused(test *testing.T) {
	cases := []struct {
		name  string
		facts Facts
	}{
		{name: "the list", facts: List{Mark: "блог", Line: "Что читает автор, и как.", WayIn: fixtureWayIn}},
		{name: "a post", facts: Post{Mark: "блог", Day: "15 нояб. 2026", Series: "", Title: "Медленное чтение", Lead: "", WayIn: fixtureWayIn}},
	}
	program := fixtures.TypstProgram(test)
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if _, err := Draw(test.Context(), program, testCase.facts); !errors.Is(err, errUndrawnMark) {
				test.Errorf("Draw(%+v) = %v, want %v", testCase.facts, err, errUndrawnMark)
			}
		})
	}
}
