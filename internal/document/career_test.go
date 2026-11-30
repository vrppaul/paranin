package document

import (
	"slices"
	"testing"
	"time"
)

// monthOf is the first moment of a month of a year.
//
//wrapper:a month by its year and name, which every role of the cases is written by
func monthOf(year int, month time.Month) time.Time {
	return time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
}

// A career is the roles on one line of months, in the order of their starts: a role that ended runs to the end of its
// last month, one still held to the day, and the line runs from the first start to the last end.
func TestACareerLaysRolesOnOneLineOfMonths(test *testing.T) {
	today := time.Date(2026, time.November, 15, 0, 0, 0, 0, time.UTC)
	const present = "present"
	roles := []Entry{
		{Period: Period{Start: KnownMonth{Start: monthOf(2022, time.March)}, End: CurrentMonth{Text: present}}, Title: []Span{Text{Text: "Second Co"}}},
		{Period: Period{Start: KnownMonth{Start: monthOf(2019, time.January)}, End: KnownMonth{Start: monthOf(2021, time.December)}}, Title: []Span{Text{Text: "First Co"}}},
	}
	career := CareerOf(roles, today)
	companies := []string{}
	for _, span := range career.Spans {
		companies = append(companies, span.Company)
	}
	if want := []string{"First Co", "Second Co"}; !slices.Equal(companies, want) {
		test.Errorf("the roles on the line = %q, want %q in the order of their starts", companies, want)
	}
	if first, want := career.Spans[0], monthOf(2022, time.January); !first.End.Equal(want) || first.Current {
		test.Errorf("the ended role runs to %v, current: %t; want %v, not current", first.End, first.Current, want)
	}
	if second := career.Spans[1]; !second.End.Equal(today) || !second.Current || career.Present != present {
		test.Errorf("the role still held runs to %v, current: %t, present %q; want %v, current, %q", second.End, second.Current, career.Present, today, present)
	}
	if want := monthOf(2019, time.January); !career.First.Equal(want) {
		test.Errorf("the line begins at %v, want %v", career.First, want)
	}
	const monthsFromFirstStartToToday = 94
	if career.Months() != monthsFromFirstStartToToday {
		test.Errorf("the line runs %d months, want %d", career.Months(), monthsFromFirstStartToToday)
	}
}
