package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/vrppaul/paranin/internal/clients"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/events"
	"github.com/vrppaul/paranin/internal/face/html"
	"github.com/vrppaul/paranin/internal/face/html/clientdata"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/routes"
)

// LetterTaker reads a letter written on the page against the offer and takes it from the client it came from, saying
// what came of it. The inbox is one.
type LetterTaker interface {
	Receive(ctx context.Context, fields letter.Fields, offer letter.Offer, client netip.Addr) letter.Outcome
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

// What the log says of a letter judged a bot's, and the key it says why under
const (
	withheldLog = "a letter judged a bot's was kept from the inbox"
	withheldKey = "reason"
)

// How a form's time open is written, decimal milliseconds, and the bits of the most it may say: 2^43 ms, some 278
// years, which a time.Duration still holds in nanoseconds
const (
	decimalBase      = 10
	millisecondsBits = 44
)

// notTakenStatuses are the status a letter that reads and was not taken is answered with, by why.
func notTakenStatuses() map[letter.NotTaken]int {
	return map[letter.NotTaken]int{
		letter.TooMany: http.StatusTooManyRequests,
		letter.NotKept: http.StatusServiceUnavailable,
	}
}

// statusOf is the status a letter posted is answered with, by what came of it.
func statusOf(outcome letter.Outcome) int {
	switch typed := outcome.(type) {
	case letter.Sent:
		return http.StatusOK
	case letter.Refused:
		return http.StatusUnprocessableEntity
	case letter.NotSent:
		return notTakenStatuses()[typed.Reason]
	}
	return http.StatusInternalServerError
}

// postedLetter is a letter posted: its fields as the reader posted them, and what came of it.
type postedLetter struct {
	fields  letter.Fields
	outcome letter.Outcome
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
	send(writer, request, statusOf(posted.outcome), sent)
}

// answerOf is the answer to a letter in the format its request asks: JSON for the page's script, the contact page in
// the state the letter leaves it for anyone else.
func answerOf(request *http.Request, drawn *drawing, posted postedLetter) answer {
	if chosenFormat(request, letterFormats(), letterAsPage) == letterAsJSON {
		return jsonAnswer(posted.outcome)
	}
	return drawnPerRequestAs(routes.PageType, drawn.contact.For(formStateOf(request, drawn, posted)))
}

// formStateOf is the state a letter leaves the contact page's form in, by what came of it: sent, leading back to the
// page it was written on; refused, its problems said; not sent, its answers kept.
func formStateOf(request *http.Request, drawn *drawing, posted postedLetter) html.FormState {
	switch typed := posted.outcome.(type) {
	case letter.Sent:
		return html.FormSent{Letter: typed.Letter, Back: drawn.wayBack(request)}
	case letter.Refused:
		return html.FormRefused{Fields: posted.fields, Refusal: typed}
	case letter.NotSent:
		return html.FormNotSent{Fields: posted.fields, Reason: typed.Reason}
	}
	// no outcome but those above comes here, Go asking a return after the switch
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

// posted is a letter posted and what came of it: one whose body ran past the bound refused, as it holds a message too
// long whatever the rest of it says; one judged a bot's kept from the inbox, logged and recorded as withheld, and
// answered as if the inbox took it, so its sender learns nothing; any other handed to the inbox against the offer of
// the release served, answered as the inbox answers, and recorded where the inbox took it. The log notes every bot's
// letter, so one from the host's own address, which the record leaves out, leaves a trace too.
func (server *Server) posted(request *http.Request, drawn *drawing, form postedForm) postedLetter {
	fields := fieldsOf(form.fields)
	if form.pastBound {
		return postedLetter{fields: fields, outcome: letter.Refused{First: letter.MessageTooLong, Others: letter.Problems{}}}
	}
	// a letter is posted to the contact page's address alone, from the page or from its dialog on any other
	sending, counted := server.readersEvent(request, drawn, eventOf(events.FormatNone, pageRecorded(document.PageOf(document.PageContact), request.URL.Path), "", events.LetterSent{}))
	if withheld := server.withholding(request.Context(), form, sending); withheld != events.WithheldNone {
		server.logger.InfoContext(request.Context(), withheldLog, slog.String(withheldKey, string(withheld)))
		sending.Detail = events.LetterWithheld{Reason: withheld}
		if counted {
			server.recorder.Record(sending)
		}
		return postedLetter{fields: fields, outcome: letter.AsIfTaken(fields, drawn.offer)}
	}
	outcome := server.letters.Receive(request.Context(), fields, drawn.offer, server.clientOf(request))
	if _, isSent := outcome.(letter.Sent); isSent && counted {
		server.recorder.Record(sending)
	}
	return postedLetter{fields: fields, outcome: outcome}
}

// withholding is why a letter posted is judged a bot's, and none where it goes on to the inbox: it fills the trap a
// bot fills, or its reader sent it sooner after their visit began than a person writes one, its form saying nothing
// that a person's says.
func (server *Server) withholding(ctx context.Context, form postedForm, sending events.Event) events.Withholding {
	switch {
	case form.fields.Get(letter.TrapName) != "":
		return events.WithheldTrap
	case server.recorder.LetterTooSoon(ctx, sending, writingOf(form.fields)):
		return events.WithheldTooSoon
	}
	return events.WithheldNone
}

// writingOf is what a letter's form says of its writing, as the page's script writes it: how long its page was open,
// in whole milliseconds, none where it says nothing that reads as a time a page was open; and whether it came back
// filled.
func writingOf(form url.Values) events.Writing {
	said := events.Writing{Open: 0, Restored: form.Get(letter.FormRestoredName) == letter.FormRestoredSaid}
	milliseconds, err := strconv.ParseInt(form.Get(letter.FormOpenName), decimalBase, millisecondsBits)
	if err == nil && milliseconds > 0 {
		said.Open = time.Duration(milliseconds) * time.Millisecond
	}
	return said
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
	return clients.AddressOf(request.RemoteAddr)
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

// jsonAnswer is the answer to a letter the page's script reads: nothing of one sent, each problem of one refused by its
// field and its kind, and why one was not taken.
func jsonAnswer(outcome letter.Outcome) answer {
	answered := clientdata.LetterAnswer{Problems: nil, Reason: ""}
	switch typed := outcome.(type) {
	case letter.Sent:
	case letter.Refused:
		for _, problem := range typed.Problems() {
			answered.Problems = append(answered.Problems, clientdata.Problem{Field: problem.Field().Name(), Kind: problem.Kind()})
		}
	case letter.NotSent:
		answered.Reason = typed.Reason.Name()
	}
	// strings and a slice of them, which JSON always encodes
	body, _ := json.Marshal(answered)
	return answer{contentType: jsonType, links: nil, robots: "", cacheControl: "", policy: "", body: body, validator: "", counted: countedAs(countedNever)}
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
