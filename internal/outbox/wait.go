package outbox

import (
	"errors"
	"fmt"
	"time"
)

// How long an adapter waits before it tries an item again: the first wait after a failed attempt, doubled after each
// next one up to a ceiling, so an adapter that stays down is asked once an hour at the ceiling and a flood of retries
// never starts.
const (
	FirstWait   = 30 * time.Second
	waitGrowth  = 2
	WaitCeiling = time.Hour
)

// RetryAfter is a failed attempt that says when to try again: the wait the adapter asks for, in place of the one that
// doubles.
type RetryAfter struct {
	After time.Duration
	Err   error
}

func (retry *RetryAfter) Error() string {
	return fmt.Sprintf("try again in %v: %v", retry.After, retry.Err)
}

func (retry *RetryAfter) Unwrap() error {
	return retry.Err
}

// Refusal is a failed attempt no retry changes, as Telegram refuses a request it cannot read or a chat it does not
// know: the outbox logs it once, tells the store, and stops trying the item.
type Refusal struct {
	Err error
}

func (refusal *Refusal) Error() string {
	return fmt.Sprintf("refused for good: %v", refusal.Err)
}

func (refusal *Refusal) Unwrap() error {
	return refusal.Err
}

// waitAfter is how long to wait after the attempt of a number, from one, failed with an error.
func waitAfter(attempt int, err error) time.Duration {
	if retry, isAsked := errors.AsType[*RetryAfter](err); isAsked && retry.After > 0 {
		return min(retry.After, WaitCeiling)
	}
	wait := FirstWait
	for range attempt - 1 {
		wait = min(waitGrowth*wait, WaitCeiling)
	}
	return wait
}
