package inbox

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/vrppaul/paranin/internal/letter"
)

// How long an adapter waits before it tries a letter again: the first wait after a failed attempt, doubled after each
// next one up to a ceiling, so an adapter that stays down is asked once an hour at the ceiling and a flood of retries
// never starts.
const (
	firstWait   = 30 * time.Second
	waitGrowth  = 2
	waitCeiling = time.Hour
)

// Adapter is one way to deliver a letter to the owner: a name the inbox keeps a letter's pending adapters by, and one
// attempt to deliver. The inbox retries a failed attempt; an adapter never does.
type Adapter interface {
	// Name is what the file's pending lists name the adapter by; it never changes
	Name() string
	// Deliver makes one attempt, bounded by the context, and is nil where the owner has the letter
	Deliver(ctx context.Context, letter letter.Letter) error
}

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
// know: the inbox logs it once and stops trying the letter until the next start, when a mended adapter delivers it.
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
		return min(retry.After, waitCeiling)
	}
	wait := firstWait
	for range attempt - 1 {
		wait = min(waitGrowth*wait, waitCeiling)
	}
	return wait
}
