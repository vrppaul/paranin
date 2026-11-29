// Package overhttp is what adapters that deliver over HTTP share: reading a status as a failure. The outbox itself
// knows nothing of HTTP.
package overhttp

import "net/http"

// Refuses reports whether a status is a refusal no retry mends: a 4xx other than 429, which asks to wait.
func Refuses(status int) bool {
	return status >= http.StatusBadRequest && status < http.StatusInternalServerError && status != http.StatusTooManyRequests
}
