// Package inbox takes the letters a hirer writes to the owner, on the web page or in the terminal: it reads a letter's
// fields against what the profile's contact offers, holds each client and everyone to a rate, keeps each letter a year
// in a file of the owner's alone, and delivers it to him through Telegram. It returns what came of each, and logs
// nothing: the hosts word it for the reader and log it.
package inbox

import (
	"context"
	"errors"
	"net/netip"
	"sync"
)

// Inbox takes letters into one file and delivers them to one chat. A process holds one for its file, since the
// inbox alone knows when it writes there.
type Inbox struct {
	path string
	// writing is held while the file is written, so a letter kept and a prune never meet
	writing  sync.Mutex
	rates    *rates
	telegram Telegram
}

// New is an inbox that keeps its letters in the file at a path, made where there is none, and delivers them through
// Telegram.
func New(path string, telegram Telegram) *Inbox {
	return &Inbox{path: path, writing: sync.Mutex{}, rates: newRates(), telegram: telegram}
}

// FailureKind is how Take fell short of a letter kept and delivered: a host turns each into what the reader is told.
// A letter kept or delivered is sent, since the owner reads it in the file or in Telegram.
type FailureKind int

const (
	// TooMany is a letter past the rate of its client or of everyone's, neither kept nor delivered
	TooMany FailureKind = iota
	// Undelivered is a letter kept that Telegram did not take: sent
	Undelivered
	// Unkept is a letter delivered that the file did not keep, full or not written: sent
	Unkept
	// Unsent is a letter neither kept nor delivered
	Unsent
)

// Failure is why Take fell short, and the faults under it where there are any.
type Failure struct {
	Kind FailureKind
	Err  error
}

// failureWords say what each kind of failure is, for a log.
func failureWords() map[FailureKind]string {
	return map[FailureKind]string{
		TooMany:     "too many letters lately",
		Undelivered: "the letter was kept but not delivered",
		Unkept:      "the letter was delivered but not kept",
		Unsent:      "the letter was neither kept nor delivered",
	}
}

func (failure *Failure) Error() string {
	if failure.Err == nil {
		return failureWords()[failure.Kind]
	}
	return failureWords()[failure.Kind] + ": " + failure.Err.Error()
}

func (failure *Failure) Unwrap() error {
	return failure.Err
}

// Take takes a letter Read made from a client: it holds the client to its rate, keeps the letter and delivers it, the
// delivery whether the keeping went through or not. It is nil where all three did, and a *Failure otherwise. The
// client is the address the host trusts as the writer's; an IPv6 one is counted by its /64. The context bounds the
// delivery alone.
func (inbox *Inbox) Take(ctx context.Context, letter Letter, client netip.Addr) error {
	if !inbox.rates.admit(client) {
		return &Failure{Kind: TooMany, Err: nil}
	}
	keepErr := inbox.keep(letter)
	deliverErr := inbox.telegram.deliver(ctx, letter.text())
	return failureOf(keepErr, deliverErr)
}

// failureOf is how a letter fell short by what came of its keeping and its delivery; nil where both went through.
func failureOf(keepErr, deliverErr error) error {
	switch {
	case keepErr == nil && deliverErr == nil:
		return nil
	case keepErr == nil:
		return &Failure{Kind: Undelivered, Err: deliverErr}
	case deliverErr == nil:
		return &Failure{Kind: Unkept, Err: keepErr}
	default:
		return &Failure{Kind: Unsent, Err: errors.Join(keepErr, deliverErr)}
	}
}
