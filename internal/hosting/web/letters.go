package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"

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

// The most of a letter's body read, twice the most a letter that reads takes as a browser posts it, each byte past
// ASCII written %XX in three: its message and its name, as many characters of up to four bytes as letter.Longest
// allows each, and its mail, as many bytes, and its choices and the fields' names a few hundred bytes more, some 62 KB
// in all
const longestLetter = 128 << 10

// The one kind of body a letter is read from, a form as a browser posts it
const formType = "application/x-www-form-urlencoded"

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

// letterOutcome is what came of a letter posted, which the contact page's state is drawn by.
type letterOutcome int

const (
	// letterSent is a letter kept, or one a bot sent, answered as kept
	letterSent letterOutcome = iota
	// letterRefused is a letter with problems, its reader asked to mend them
	letterRefused
	// letterNotTaken is a letter that reads and the inbox did not take, for the reason it says
	letterNotTaken
)

// takenStatuses are the status a letter that reads is answered with, by why it was not taken, none where it was.
func takenStatuses() map[letter.NotTaken]int {
	return map[letter.NotTaken]int{
		letter.Taken:   http.StatusOK,
		letter.TooMany: http.StatusTooManyRequests,
		letter.NotKept: http.StatusServiceUnavailable,
	}
}

// statusOf is the status a letter posted is answered with: refused, as its problems ask; else as it was taken or not.
func statusOf(posted postedLetter) int {
	if posted.outcome == letterRefused {
		return http.StatusUnprocessableEntity
	}
	return takenStatuses()[posted.notTaken]
}

// postedLetter is a letter posted and what came of it: its outcome, why it was not taken, none where it was or was
// refused, its fields as the reader posted them, the letter they read as, and its problems.
type postedLetter struct {
	outcome  letterOutcome
	notTaken letter.NotTaken
	fields   letter.Fields
	written  letter.Letter
	problems letter.Problems
}

// scriptAnswer is the answer to a letter the page's script reads: the problems of a letter refused, and why a letter
// was not taken, by the name the page marks its words by; neither where the letter was sent.
type scriptAnswer struct {
	Problems []problemAnswer `json:"problems,omitempty"`
	Reason   string          `json:"reason,omitempty"`
}

// problemAnswer is a problem as the script reads it: its field's name and its kind's, as the form marks its words.
type problemAnswer struct {
	Field string `json:"field"`
	Kind  string `json:"kind"`
}

// takeLetter reads a letter posted to the contact page, hands it to the inbox where it reads, and answers with what
// came of it: as JSON where the request asks for it, the page's script's, else as the contact page.
func (server *Server) takeLetter(writer http.ResponseWriter, request *http.Request) {
	form, err := formOf(request)
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	drawn := server.drawn.Current()
	posted := server.posted(request, drawn, form)
	writer.Header().Set(varyHeader, acceptHeader)
	sent := answerOf(request, drawn, posted) //nolint:contextcheck // a page is drawn in memory, waiting on nothing a request's context ends
	sent.cacheControl = keptNowhere
	send(writer, request, statusOf(posted), sent)
}

// answerOf is the answer to a letter in the format its request asks: JSON for the page's script, the contact page in
// the state the letter leaves it for anyone else.
func answerOf(request *http.Request, drawn *drawing, posted postedLetter) answer {
	if chosenFormat(request, letterFormats(), letterAsPage) == letterAsJSON {
		return jsonAnswer(posted)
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
	case letterNotTaken:
		return html.FormNotSent{Fields: posted.fields, Reason: posted.notTaken}
	}
	return html.FormAsked{}
}

// postedForm is a letter's body as the host reads it: its fields, and whether the body ran past the bound, the fields
// then those read before it.
type postedForm struct {
	fields    url.Values
	pastBound bool
}

// formOf reads a letter's fields from a request's body, no more of it than the bound; a fault where the body is no
// form a browser posts, or a form that does not read within the bound.
func formOf(request *http.Request) (postedForm, error) {
	posted := postedForm{fields: url.Values{}, pastBound: false}
	mediaType, _, err := mime.ParseMediaType(request.Header.Get(contentType))
	if err != nil || mediaType != formType {
		return posted, fmt.Errorf("read a letter's body of the type %q: %w", mediaType, errNoForm)
	}
	body, err := io.ReadAll(io.LimitReader(request.Body, longestLetter+1))
	if err != nil {
		return posted, fmt.Errorf("read a letter's body: %w", err)
	}
	posted.pastBound = len(body) > longestLetter
	// a body cut at the bound may end in a field cut short; the fields before it read all the same
	fields, err := url.ParseQuery(string(body[:min(len(body), longestLetter)]))
	if err != nil && !posted.pastBound {
		return posted, fmt.Errorf("read a letter's fields: %w", err)
	}
	posted.fields = fields
	return posted, nil
}

// errNoForm is a letter's body of a kind no browser posts a form as.
var errNoForm = errors.New("a letter's body is no form")

// posted reads a letter posted against the offer of the release served, and says what came of it. A body past the
// bound holds a message too long, whatever the rest of it says.
func (server *Server) posted(request *http.Request, drawn *drawing, form postedForm) postedLetter {
	fields := fieldsOf(form.fields)
	written, problems := letter.Read(fields, drawn.offer)
	tooLong := letter.Problem{Field: letter.FieldMessage, Kind: letter.TooLong}
	if form.pastBound && !slices.Contains(problems, tooLong) {
		problems = append(problems, tooLong)
	}
	outcome, notTaken := server.outcome(request, form.fields, written, problems)
	return postedLetter{outcome: outcome, notTaken: notTaken, fields: fields, written: written, problems: problems}
}

// outcome is what came of a letter read, and why it was not taken where it was not: one filling the trap answered as
// sent and kept nowhere; one with problems refused; any other handed to the inbox, and as the inbox answers.
func (server *Server) outcome(request *http.Request, form url.Values, written letter.Letter, problems letter.Problems) (letterOutcome, letter.NotTaken) {
	switch {
	case form.Get(letter.TrapName) != "":
		server.logger.InfoContext(request.Context(), trapLog)
		return letterSent, letter.Taken
	case len(problems) > 0:
		return letterRefused, letter.Taken
	}
	return outcomeOf(server.letters.Take(request.Context(), written, server.clientOf(request)))
}

// outcomeOf is what came of a letter by the inbox's answer: sent where it is kept, else not taken for the reason the
// inbox says, or as not kept for a fault it names no reason of.
func outcomeOf(err error) (letterOutcome, letter.NotTaken) {
	if err == nil {
		return letterSent, letter.Taken
	}
	if failure, isFailure := errors.AsType[*inbox.Failure](err); isFailure {
		return letterNotTaken, failure.Kind
	}
	return letterNotTaken, letter.NotKept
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
	// the lines of the header read as one list, as a proxy reads them that adds a line of its own
	if forwarded := request.Header.Values(forwardedHeader); server.trustProxy && len(forwarded) > 0 {
		named := strings.Split(strings.Join(forwarded, forwardedEnd), forwardedEnd)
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

// letterFormat is a format a letter is answered in: the contact page, every agent's own, or JSON, which the page's
// script reads.
type letterFormat int

const (
	letterAsPage letterFormat = iota
	letterAsJSON
)

// letterFormats are the formats a letter is answered in, the page first, so a request that ranks the two alike gets the
// page: a browser's wildcard reaches JSON as it reaches the page.
func letterFormats() []negotiable[letterFormat] {
	return []negotiable[letterFormat]{{format: letterAsPage, mediaType: routes.PageType}, {format: letterAsJSON, mediaType: jsonType}}
}

// jsonAnswer is the answer to a letter the page's script reads: each of its problems by its field and its kind.
func jsonAnswer(posted postedLetter) answer {
	answered := scriptAnswer{Problems: make([]problemAnswer, 0, len(posted.problems)), Reason: posted.notTaken.Name()}
	for _, problem := range posted.problems {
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
