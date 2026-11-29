// Package overhttp is what the adapters that deliver over HTTP share: what a status says of a failed attempt, which
// the outbox, a delivery with no notion of HTTP, leaves to them.
package overhttp

import "net/http"

// Refuses is whether a status is a refusal no retry mends: a client's error but 429, which asks to wait.
func Refuses(status int) bool {
	return status >= http.StatusBadRequest && status < http.StatusInternalServerError && status != http.StatusTooManyRequests
}
