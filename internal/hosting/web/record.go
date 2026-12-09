package web

import (
	"context"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/events"
	"github.com/vrppaul/paranin/internal/routes"
	"github.com/vrppaul/paranin/internal/visitors"
)

// Recorder takes what a reader did, never making them wait, and says whether a letter came too soon after its
// reader's visit began, unless its form says it was open long enough, the letter waiting on it a moment at most. The
// events package's recorder is one.
type Recorder interface {
	Record(event events.Event)
	LetterTooSoon(ctx context.Context, sending events.Event, formOpen time.Duration) bool
}

// Visitors names a reader by the address and the agent they arrive with, keeping neither. The visitors package's are
// one.
type Visitors interface {
	Of(arrival visitors.Arrival) events.Visitor
}

// The headers a browser says by that its reader asks not to be counted, and what each says then: Global Privacy
// Control's and Do Not Track's
const (
	privacyControlHeader = "Sec-GPC"
	doNotTrackHeader     = "DNT"
	notCounted           = "1"
)

// The header a browser says by that it fetches a page ahead of its reader, who may never see it, and the word it says
// so by, as in "prefetch" and "prefetch;prerender"
const (
	purposeHeader  = "Sec-Purpose"
	prefetchedWord = "prefetch"
)

// The parameters of an address that name the campaign a link belongs to
const (
	campaignSourceParameter = "utm_source"
	campaignMediumParameter = "utm_medium"
	campaignNameParameter   = "utm_campaign"
)

// The most bytes of a value of a campaign kept, and the marks it may hold beside small letters and digits: a value of
// any other form is the asker's own text, and dropped
const (
	longestCampaignValue = 64
	campaignMarks        = "._-"
)

// The marks a host's name holds beside small letters and digits, and the most bytes it has (RFC 1035)
const (
	hostMarks       = ".-"
	longestHostName = 253
)

// counted is what an answer counts as in the record of what readers do.
type counted int

const (
	// countedNever is a file a page loads, its stylesheet, script, font, icon or picture, which says nothing its page
	// did not
	countedNever counted = iota
	// countedFile is a file the site serves at its own path: a feed, a card, the CV, robots.txt or the sitemap
	countedFile
	// countedMoved is a move to another address, kept by the page of the site's own it concerns; countedMissing the
	// 404 page, which keeps no path, since the path asked for is the asker's own text
	countedMoved
	countedMissing
	// countedPage is a page read
	countedPage
)

// counting is what an answer counts as: for a page, the page as recorded, its language and the format sent; for a file
// that is a page of the content, as the CV is, the page's kind; for a move, its kind and the page it concerns.
type counting struct {
	kind     counted
	page     recordedPage
	language string
	format   events.Format
	move     events.Move
}

// recordedPage is the page of the content an event is on, as the record says it: the address it is known by, its
// kind, and whether that address is its own.
type recordedPage struct {
	path       string
	kind       events.PageKind
	ownAddress bool
}

// pageRecorded is a page of the content as recorded, at an address.
func pageRecorded(page document.Page, path string) recordedPage {
	return recordedPage{path: path, kind: events.PageKind(page.Kind), ownAddress: page.OwnAddress()}
}

// pageAt is the page of the site's own an address concerns: where the address moves, the page it sends to; otherwise
// the page served at it.
func (server *Server) pageAt(drawn *drawing, address *url.URL) recordedPage {
	if moved, isMoved := server.movedFrom(drawn, address); isMoved {
		return moved.page
	}
	return server.pageServedAt(drawn, address)
}

// pageServedAt is the page a browser reads at an address, as reading it records it, by the answer served there: a file
// of the site's own, or what the drawing serves at the path its query reaches, drawn first where it is drawn only once
// asked for, as the reader sent on asks for it next. It is nothing where the site serves nothing, since such a path is
// the asker's own text.
func (server *Server) pageServedAt(drawn *drawing, address *url.URL) recordedPage {
	path := address.Path
	if file, isSiteFile := server.siteFiles[path]; isSiteFile {
		return file.counted.recordedAt(path)
	}
	requested := drawn.filtered.Requested(path, address.Query())
	if found, isFixed := drawn.served.fixedAt(requested); isFixed {
		return found.counted.recordedAt(requested)
	}
	if found, isChosen := drawn.served.chosenAt(requested, routes.FormatChosen); isChosen {
		return found.counted.recordedAt(requested)
	}
	return recordedPage{path: "", kind: "", ownAddress: false}
}

// recordedAt is the page an answer of this counting records, served at a path: a file by that path, a page read by the
// address it is known by, and nothing for an answer that counts as no page.
func (answered counting) recordedAt(path string) recordedPage {
	recorded := answered.page
	if answered.kind == countedFile {
		recorded.path = path
	}
	return recorded
}

// countedAs is the counting of an answer that is no page and no move.
func countedAs(kind counted) counting {
	return counting{kind: kind, page: recordedPage{path: "", kind: "", ownAddress: false}, language: "", format: events.FormatNone, move: events.MoveNone}
}

// movedTo is the counting of a move of a kind, by the page of the site's own it concerns.
func movedTo(move events.Move, page recordedPage) counting {
	return counting{kind: countedMoved, page: page, language: "", format: events.FormatNone, move: move}
}

// fileOf is the counting of a file the site serves that is a page of the content of a kind, the CV or the index, at
// the path asked for.
func fileOf(kind document.PageKind) counting {
	return counting{kind: countedFile, page: pageRecorded(document.PageOf(kind), ""), language: "", format: events.FormatNone, move: events.MoveNone}
}

// readAs is an answer counted as a page read in a format, by the address the page is known by, and in a language.
func (sent answer) readAs(page document.Page, language string, format events.Format) answer {
	sent.counted = counting{
		kind: countedPage, page: pageRecorded(page, routes.Path(page, routes.FormatChosen)), language: language, format: format,
		move: events.MoveNone,
	}
	return sent
}

// countedAsFileOf is an answer counted as a file the site serves that is a page of the content of a kind.
func (sent answer) countedAsFileOf(kind document.PageKind) answer {
	sent.counted = fileOf(kind)
	return sent
}

// countedAs is an answer counted as an answer of a kind that is no page.
func (sent answer) countedAs(kind counted) answer {
	sent.counted = countedAs(kind)
	return sent
}

// statusWriter is a writer of an answer that keeps the status it wrote, which the record reads once it is written: a
// conditional request a page answers 304, a range 206.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (writer *statusWriter) WriteHeader(status int) {
	writer.status = status
	writer.ResponseWriter.WriteHeader(status)
}

// Unwrap is the writer it wraps, which net/http's ResponseController reaches through it.
func (writer *statusWriter) Unwrap() http.ResponseWriter {
	return writer.ResponseWriter
}

// recordAnswer records what a request was answered with, where it counts, and how long the answer took: a page read; a
// page asked for its head alone, or a file the site serves, by its address and status; a move by its status, its kind
// and the page it concerns; the 404 page by its status alone.
func (server *Server) recordAnswer(request *http.Request, drawn *drawing, status int, took events.AnswerTime, answered counting) {
	prefetch := strings.Contains(request.Header.Get(purposeHeader), prefetchedWord)
	switch answered.kind {
	case countedNever:
	case countedFile:
		server.record(request, drawn, eventOf(events.FormatNone, answered.recordedAt(request.URL.Path), "", events.Request{Status: status, Answer: events.AnswerFile, Move: events.MoveNone, Prefetch: prefetch, Took: took}))
	case countedMoved:
		server.record(request, drawn, eventOf(events.FormatNone, answered.page, "", events.Request{Status: status, Answer: events.AnswerMoved, Move: answered.move, Prefetch: prefetch, Took: took}))
	case countedMissing:
		server.record(request, drawn, eventOf(events.FormatNone, answered.page, "", events.Request{Status: status, Answer: events.AnswerMissing, Move: events.MoveNone, Prefetch: prefetch, Took: took}))
	case countedPage:
		server.record(request, drawn, eventOf(answered.format, answered.page, answered.language, pageDetailOf(request, status, prefetch, took)))
	}
}

// pageDetailOf is what a request answered with a page did: read it, or, asking for its head alone, read nothing of it.
func pageDetailOf(request *http.Request, status int, prefetch bool, took events.AnswerTime) events.Detail {
	if request.Method == http.MethodHead {
		return events.Request{Status: status, Answer: events.AnswerHead, Move: events.MoveNone, Prefetch: prefetch, Took: took}
	}
	return events.PageView{Prefetch: prefetch, Took: took}
}

// eventOf is an event of the web, in a format, on a page, in a language, of a detail, whose reader record names.
func eventOf(format events.Format, page recordedPage, language string, detail events.Detail) events.Event {
	return events.Event{
		Face: events.FaceWeb, Format: format, Page: page.path, PageKind: page.kind, OwnAddress: page.ownAddress,
		Language: language, Detail: detail,
		Visitor: events.Visitor{
			ID: "", Place: events.Place{Country: "", City: ""}, Network: events.Network{Number: 0, Organization: "", Kind: events.NetworkUnlisted},
			Agent: events.Agent{Kind: events.AgentUnknown, Name: "", Verification: events.Unchecked},
		},
		Referrer: events.Referrer{Host: "", Page: ""}, Campaign: events.Campaign{Source: "", Medium: "", Name: ""}, Session: "",
	}
}

// record records an event of a request, as its reader's, unless the reader is the host's own check over loopback.
func (server *Server) record(request *http.Request, drawn *drawing, event events.Event) {
	if readers, counted := server.readersEvent(request, drawn, event); counted {
		server.recorder.Record(readers)
	}
}

// readersEvent is an event of a request with its reader, where they came from and the campaign they follow named, by
// the drawing that answered it; not counted where the reader is the host's own check over loopback. The reader's
// address goes no further than the visitor it names.
func (server *Server) readersEvent(request *http.Request, drawn *drawing, event events.Event) (events.Event, bool) {
	client := server.clientOf(request)
	if client.IsLoopback() {
		return event, false
	}
	event.Visitor = server.visitors.Of(visitors.Arrival{Address: client, Agent: request.UserAgent(), OptedOut: refusesCounting(request.Header)})
	event.Referrer, event.Campaign = drawn.referrerOf(request), campaignOf(request.URL)
	return event, true
}

// refusesCounting is whether a reader's browser says they ask not to be counted.
func refusesCounting(header http.Header) bool {
	return header.Get(privacyControlHeader) == notCounted || header.Get(doNotTrackHeader) == notCounted
}

// referrerOf is where a request came from, as its Referer names it: another site by its host's name alone; on this
// site, the page it names, by the path a reader reaches it at; nothing where it names a page not served, a host by its
// address, which is a person's as often as a site's, or nothing that reads.
func (drawn *drawing) referrerOf(request *http.Request) events.Referrer {
	var nowhere events.Referrer
	referred, err := url.Parse(request.Header.Get(refererHeader))
	if err != nil || referred.Host == "" {
		return nowhere
	}
	if host := strings.ToLower(referred.Hostname()); referred.Host != request.Host && isHostName(host) {
		return events.Referrer{Host: host, Page: ""}
	}
	if _, isServed := drawn.pages[referred.Path]; isServed && referred.Host == request.Host {
		return events.Referrer{Host: "", Page: referred.Path}
	}
	return nowhere
}

// isHostName is whether a host, in small letters, is a name and no address: small letters, digits, dots and dashes,
// within the length a name has, that no address reads as.
func isHostName(host string) bool {
	return !isAddress(host) && len(host) <= longestHostName && isWrittenOf(host, hostMarks)
}

// isAddress is whether a text reads as an address, which is a person's as often as a site's.
func isAddress(text string) bool {
	_, err := netip.ParseAddr(text)
	return err == nil
}

// campaignOf is the campaign an address names, by its utm_ parameters, each kept where it has a campaign's form.
func campaignOf(address *url.URL) events.Campaign {
	query := address.Query()
	return events.Campaign{
		Source: campaignValue(query.Get(campaignSourceParameter)), Medium: campaignValue(query.Get(campaignMediumParameter)),
		Name: campaignValue(query.Get(campaignNameParameter)),
	}
}

// campaignValue is a value of a campaign where it has a campaign's form, small letters, digits and a few marks, and
// none otherwise: a value of any other form, a mail, a sentence or an address, is the asker's own text.
func campaignValue(value string) string {
	if len(value) > longestCampaignValue || !isWrittenOf(value, campaignMarks) || isAddress(value) {
		return ""
	}
	return value
}

// isWrittenOf is whether a text holds something, and nothing but small ASCII letters, digits and the marks given.
func isWrittenOf(text, marks string) bool {
	if text == "" {
		return false
	}
	for _, character := range text {
		isSmallOrDigit := character <= unicode.MaxASCII && (unicode.IsLower(character) || unicode.IsDigit(character))
		if !isSmallOrDigit && !strings.ContainsRune(marks, character) {
			return false
		}
	}
	return true
}
