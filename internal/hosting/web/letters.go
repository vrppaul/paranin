package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"net/url"
	"strings"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/face/html"
	"github.com/vrppaul/paranin/internal/inbox"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/routes"
)

// LetterTaker keeps a letter written on the page, from the client it came from: nil where it is kept, an
// *inbox.Failure where it is not. The inbox is one.
type LetterTaker interface {
	Take(ctx context.Context, written letter.Letter, client netip.Addr) error
}

// The most of a letter's body read: the longest message, five thousand characters of four bytes each, written as a
// form writes them, three bytes a byte, and every other field beside it, with room to spare
const longestLetter = 64 << 10

// The header a proxy names the clients in front of it in, the client last, and what parts two of them
const (
	forwardedHeader = "X-Forwarded-For"
	forwardedEnd    = ","
)

// What the page's script asks a letter's answer in, and how a cache keeps an answer to a letter: never
const (
	jsonType    = "application/json"
	keptNowhere = "no-store"
)

// The header a browser names the page a letter was written on in
const refererHeader = "Referer"

// What the log says of a letter a bot sent
const trapLog = "a letter filled the trap and was kept nowhere"

// letterOutcome is what came of a letter posted, which one table turns into the status it is answered with.
type letterOutcome int

const (
	// letterSent is a letter kept, or one a bot sent, answered as kept
	letterSent letterOutcome = iota
	// letterRefused is a letter with problems, its reader asked to mend them
	letterRefused
	// letterTooMany is a letter past the rate of its client or of everyone's
	letterTooMany
	// letterNotKept is a letter the inbox did not keep
	letterNotKept
)

// letterStatuses are the status each outcome of a letter is answered with.
func letterStatuses() map[letterOutcome]int {
	return map[letterOutcome]int{
		letterSent:    http.StatusOK,
		letterRefused: http.StatusUnprocessableEntity,
		letterTooMany: http.StatusTooManyRequests,
		letterNotKept: http.StatusServiceUnavailable,
	}
}

// postedLetter is a letter posted and what came of it: its outcome, its fields as the reader posted them, the letter
// they read as, and its problems.
type postedLetter struct {
	outcome  letterOutcome
	fields   letter.Fields
	written  letter.Letter
	problems letter.Problems
}

// scriptAnswer is the answer to a letter the page's script reads: the problems of a letter refused, none otherwise.
type scriptAnswer struct {
	Problems []problemAnswer `json:"problems,omitempty"`
}

// problemAnswer is a problem as the script reads it: its field's name and its kind's, as the form marks its words.
type problemAnswer struct {
	Field string `json:"field"`
	Kind  string `json:"kind"`
}

// takeLetter reads a letter posted to the contact page, hands it to the inbox where it reads, and answers with what
// came of it: as JSON where the request asks for it, the page's script's, else as the contact page.
func (server *Server) takeLetter(writer http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(writer, request.Body, longestLetter)
	if err := request.ParseForm(); err != nil {
		status := http.StatusBadRequest
		if _, isPastBound := errors.AsType[*http.MaxBytesError](err); isPastBound {
			status = http.StatusRequestEntityTooLarge
		}
		http.Error(writer, http.StatusText(status), status)
		return
	}
	drawn := server.drawn.Current()
	posted := server.posted(request, drawn)
	writer.Header().Set(varyHeader, acceptHeader)
	sent := answerOf(request, drawn, posted) //nolint:contextcheck // a page is drawn in memory, waiting on nothing a request's context ends
	sent.cacheControl = keptNowhere
	send(writer, request, letterStatuses()[posted.outcome], sent)
}

// answerOf is the answer to a letter in the format its request asks: JSON for the page's script, the contact page in
// the state the letter leaves it for anyone else.
func answerOf(request *http.Request, drawn *drawing, posted postedLetter) answer {
	if acceptsJSON(request) {
		return jsonAnswer(posted.problems)
	}
	return drawnAs(routes.PageType, drawn.contact.For(stateOf(request, drawn, posted)))
}

// stateOf is the state a letter leaves the contact page's form in, by its outcome: sent, leading back to the page it
// was written on; refused, its problems said; not sent, its answers kept.
func stateOf(request *http.Request, drawn *drawing, posted postedLetter) html.FormState {
	switch posted.outcome {
	case letterSent:
		return html.FormSent{Letter: posted.written, Back: drawn.wayBack(request)}
	case letterRefused:
		return html.FormRefused{Fields: posted.fields, Problems: posted.problems}
	case letterTooMany:
		return html.FormNotSent{Fields: posted.fields, Reason: compose.NotSentTooMany}
	case letterNotKept:
		return html.FormNotSent{Fields: posted.fields, Reason: compose.NotSentNotKept}
	}
	return html.FormAsked{}
}

// posted reads a letter posted against the offer of the release served, and says what came of it.
func (server *Server) posted(request *http.Request, drawn *drawing) postedLetter {
	fields := fieldsOf(request.PostForm)
	written, problems := letter.Read(fields, drawn.offer)
	return postedLetter{outcome: server.outcome(request, written, problems), fields: fields, written: written, problems: problems}
}

// outcome is what came of a letter read: one filling the trap answered as sent and kept nowhere; one with problems
// refused; any other handed to the inbox, and as the inbox answers.
func (server *Server) outcome(request *http.Request, written letter.Letter, problems letter.Problems) letterOutcome {
	switch {
	case request.PostForm.Get(letter.TrapName) != "":
		server.logger.InfoContext(request.Context(), trapLog)
		return letterSent
	case len(problems) > 0:
		return letterRefused
	}
	return outcomeOf(server.letters.Take(request.Context(), written, server.clientOf(request)))
}

// outcomeOf is what came of a letter by the inbox's answer: sent where it is kept, past the rate or not kept as the
// inbox says, and not kept for a fault it names no kind of.
func outcomeOf(err error) letterOutcome {
	if err == nil {
		return letterSent
	}
	failure, isFailure := errors.AsType[*inbox.Failure](err)
	if !isFailure {
		return letterNotKept
	}
	switch failure.Kind {
	case inbox.TooMany:
		return letterTooMany
	case inbox.NotKept:
		return letterNotKept
	}
	return letterNotKept
}

// fieldsOf are a letter's fields as a browser posts them, each by the name the form names it by.
func fieldsOf(form url.Values) letter.Fields {
	return letter.Fields{
		Source:   letter.SourceWeb,
		Mail:     form.Get(letter.FieldMail.Name()),
		Name:     form.Get(letter.FieldName.Name()),
		About:    form.Get(letter.FieldAbout.Name()),
		Salary:   form.Get(letter.FieldSalary.Name()),
		Currency: form.Get(letter.FieldCurrency.Name()),
		Message:  form.Get(letter.FieldMessage.Name()),
	}
}

// clientOf is the client a letter came from: the connection's address, or, where the server trusts the proxy in front
// of it, the last address the proxy names, which the proxy wrote itself; the unspecified address where neither reads.
func (server *Server) clientOf(request *http.Request) netip.Addr {
	if forwarded := request.Header.Get(forwardedHeader); server.trustProxy && forwarded != "" {
		named := strings.Split(forwarded, forwardedEnd)
		if client, err := netip.ParseAddr(strings.TrimSpace(named[len(named)-1])); err == nil {
			return client.Unmap()
		}
	}
	connected, err := netip.ParseAddrPort(request.RemoteAddr)
	if err != nil {
		return netip.IPv6Unspecified()
	}
	return connected.Addr().Unmap()
}

// acceptsJSON is whether a request names JSON among what it accepts, as the page's script does; a browser's wildcard
// names it not.
func acceptsJSON(request *http.Request) bool {
	for _, accepted := range mediaRangesOf(request.Header.Get(acceptHeader)) {
		if accepted.name == jsonType && accepted.quality > refusedQuality {
			return true
		}
	}
	return false
}

// jsonAnswer is the answer to a letter the page's script reads: each of its problems by its field and its kind.
func jsonAnswer(problems letter.Problems) answer {
	answered := scriptAnswer{Problems: make([]problemAnswer, 0, len(problems))}
	for _, problem := range problems {
		answered.Problems = append(answered.Problems, problemAnswer{Field: problem.Field.Name(), Kind: problem.Kind.Name()})
	}
	// strings and a slice of them, which JSON always encodes
	body, _ := json.Marshal(answered)
	return answer{contentType: jsonType, link: "", robots: "", cacheControl: "", policy: "", body: body, validator: ""}
}

// wayBack is the page a letter sent leads back to: the page of the site its Referer names, but the contact page; where
// the site begins otherwise.
func (drawn *drawing) wayBack(request *http.Request) document.Page {
	start := document.PageOf(document.PageResume)
	referred, err := url.Parse(request.Header.Get(refererHeader))
	if err != nil || referred.Host != request.Host {
		return start
	}
	page, isServed := drawn.pages[referred.Path]
	if !isServed || page.Kind == document.PageContact {
		return start
	}
	return page
}
