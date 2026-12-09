package ssh

import (
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/events"
	"github.com/vrppaul/paranin/internal/letter"
)

// A letter written in a session's form reaches the letters and is recorded as sent; one the record says came too soon
// after the session's visit began is kept from them, recorded as withheld, by why, and answered as sent all the same.
func TestALetterFromTheFormTooSoonIsKeptFromTheLetters(test *testing.T) {
	cases := []struct {
		name    string
		tooSoon bool
		taken   int
		want    events.Detail
	}{
		{name: "a letter in time", tooSoon: false, taken: 1, want: events.LetterSent{}},
		{name: "a letter too soon", tooSoon: true, taken: 0, want: events.LetterWithheld{Reason: events.WithheldTooSoon}},
	}
	written := letter.Fields{Source: letter.SourceTerminal, Mail: "reader@example.test", Name: "", About: "", Salary: "", Currency: "", Message: "Hello"}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			letters := clientLetters{clients: make(chan netip.Addr, 1)}
			kept := newSessionEvents()
			kept.lettersTooSoon = testCase.tooSoon
			record := &sessionRecord{
				mutex: sync.Mutex{}, recorder: kept, visitor: events.Visitor{}, session: readerName, columns: 0, rows: 0,
				opened: time.Now(), shown: document.PageOf(document.PageResume), pages: 1,
			}
			outcome := sessionLetters{letters: letters, record: record}.Receive(test.Context(), written, letter.Offer{}, netip.MustParseAddr(loopbackClient))
			_, sent := outcome.(letter.Sent)
			if recorded := kept.next(test); recorded.Detail != testCase.want || len(letters.clients) != testCase.taken || !sent {
				test.Errorf("the letter is recorded as %+v, the letters taking %d, answered %+v; want %+v, %d taken, answered as sent",
					recorded.Detail, len(letters.clients), outcome, testCase.want, testCase.taken)
			}
		})
	}
}
