package document

import (
	"reflect"
	"testing"
)

// The profiles are the ways that are one link outside the site, each a link by the way's label: the mail, a link with
// words after it and a command to run are none of them.
func TestTheProfilesAreTheWaysOneLinkOutside(test *testing.T) {
	github := Address{URL: "https://github.test/mira"}
	ways := []Fact{
		{Label: "mail", Value: []Span{Link{Target: Mail{Address: "mira@example.test"}, Spans: []Span{Text{Text: "mira@example.test"}}}}},
		{Label: "GitHub", Value: []Span{Link{Target: github, Spans: []Span{Text{Text: "github.test/mira"}}}}},
		{Label: "blog", Value: []Span{Link{Target: Address{URL: "https://blog.test"}, Spans: []Span{Text{Text: "blog.test"}}}, Text{Text: ", in Czech"}}},
		{Label: "ssh", Value: []Span{Code{Text: "ssh example.test"}}},
	}
	want := []Link{{Target: github, Spans: []Span{Text{Text: "GitHub"}}}}
	if got := ProfilesOf(ways); !reflect.DeepEqual(got, want) {
		test.Errorf("ProfilesOf(%+v) = %+v, want %+v", ways, got, want)
	}
}
