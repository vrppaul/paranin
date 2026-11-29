package outbox

import (
	"errors"
	"fmt"
	"time"
)

// The wait after a failed attempt starts at FirstWait and doubles up to WaitCeiling, so a failing adapter is asked at
// most once an hour.
const (
	FirstWait   = 30 * time.Second
	waitGrowth  = 2
	WaitCeiling = time.Hour
)

// RetryAfter is a failure that asks for the next attempt after a given wait, in place of the doubling one.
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

// Refusal is a failure no retry changes, as when Telegram rejects a request it cannot read. The outbox logs it once,
// tells the store and stops trying the item.
type Refusal struct {
	Err error
}

func (refusal *Refusal) Error() string {
	return fmt.Sprintf("refused for good: %v", refusal.Err)
}

func (refusal *Refusal) Unwrap() error {
	return refusal.Err
}

// waitAfter is the wait after the failed attempt, counted from 1.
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
