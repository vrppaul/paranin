package ssh

import (
	"context"
	"net/netip"

	"github.com/vrppaul/paranin/internal/events"
	"github.com/vrppaul/paranin/internal/face/tui"
	"github.com/vrppaul/paranin/internal/letter"
)

// sessionLetters take the letters a session's form writes, judged by the session's record: one that came sooner after
// the session's visit began than a person writes one is a bot's, kept from the letters, recorded as withheld and
// answered as if taken, so its sender learns nothing; any other goes to the letters, and is recorded as sent where they
// take it.
type sessionLetters struct {
	letters tui.LetterTaker
	record  *sessionRecord
}

func (taking sessionLetters) Receive(ctx context.Context, fields letter.Fields, offer letter.Offer, client netip.Addr) letter.Outcome {
	if taking.record.recorder.LetterTooSoon(ctx, taking.record.letterSending()) {
		taking.record.letterRecorded(events.LetterWithheld{Reason: events.WithheldTooSoon})
		return letter.AsIfTaken(fields, offer)
	}
	outcome := taking.letters.Receive(ctx, fields, offer, client)
	if _, isSent := outcome.(letter.Sent); isSent {
		taking.record.letterRecorded(events.LetterSent{})
	}
	return outcome
}
