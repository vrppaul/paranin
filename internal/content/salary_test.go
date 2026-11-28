package content

import (
	"reflect"
	"testing"
)

// The salary's range is offered in four steps of equal width from its minimum to its soft maximum, and one open past
// it, each step's top the next one's bottom.
func TestTheSalaryStepsEvenlyFromItsMinimumAndOpensPastItsSoftMaximum(test *testing.T) {
	cases := []struct {
		name        string
		original    string
		replacement string
		want        []Bracket
	}{
		{
			name: "a span four steps divide", original: "soft_max: 9000", replacement: "soft_max: 9000",
			want: []Bracket{{Low: 1000, High: 3000}, {Low: 3000, High: 5000}, {Low: 5000, High: 7000}, {Low: 7000, High: 9000}, {Low: 9000, High: 0}},
		},
		{
			name: "a span four steps do not divide", original: "soft_max: 9000", replacement: "soft_max: 2001",
			want: []Bracket{{Low: 1000, High: 1250}, {Low: 1250, High: 1500}, {Low: 1500, High: 1750}, {Low: 1750, High: 2001}, {Low: 2001, High: 0}},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot, err := Load(changedProfile(test, testCase.original, testCase.replacement))
			if err != nil {
				test.Fatalf("Load with %q = %v, want no error", testCase.replacement, err)
			}
			if got := snapshot.Profile.Contact.Salary.Brackets; !reflect.DeepEqual(got, testCase.want) {
				test.Errorf("the salary's brackets with %q = %+v, want %+v", testCase.replacement, got, testCase.want)
			}
		})
	}
}
