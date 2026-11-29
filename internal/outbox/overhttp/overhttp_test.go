package overhttp

import (
	"net/http"
	"testing"
)

// A 4xx other than 429 is a refusal no retry mends; a 429, which asks to wait, a server fault and any answer that is no
// fault are not, at the edges of each range.
func TestOnlyAClientErrorOtherThanTooManyRequestsRefusesForGood(test *testing.T) {
	cases := []struct {
		name    string
		status  int
		refuses bool
	}{
		{name: "the last of a success", status: 299, refuses: false},
		{name: "a redirect", status: http.StatusMovedPermanently, refuses: false},
		{name: "the last below the client errors", status: 399, refuses: false},
		{name: "the first client error", status: http.StatusBadRequest, refuses: true},
		{name: "a forbidden", status: http.StatusForbidden, refuses: true},
		{name: "too many requests", status: http.StatusTooManyRequests, refuses: false},
		{name: "the last client error", status: 499, refuses: true},
		{name: "the first server error", status: http.StatusInternalServerError, refuses: false},
		{name: "a service unavailable", status: http.StatusServiceUnavailable, refuses: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := Refuses(testCase.status); got != testCase.refuses {
				test.Errorf("Refuses(%d) = %t, want %t", testCase.status, got, testCase.refuses)
			}
		})
	}
}
