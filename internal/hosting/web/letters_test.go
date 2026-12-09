package web

import (
	"cmp"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/routes"
)

// Where a letter is posted, what a browser posts it as, the header a browser says where a request comes from in, and
// what it says of one from another site, and what a browser accepts
const (
	contactPath       = "/contact"
	fetchSiteHeader   = "Sec-Fetch-Site"
	crossSite         = "cross-site"
	browserAcceptForm = "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8"
)

// The client a test's request comes from, as httptest writes its RemoteAddr, and the addresses a proxy names in front
// of it, the client last
const (
	remoteClient    = "192.0.2.1"
	forwardedFirst  = "203.0.113.5"
	forwardedClient = "198.51.100.7"
)

// What a test writes in a letter: a mail and a message that read, and a mail that does not
const (
	goodMail    = "mira@example.test"
	goodMessage = "Hello, Pavel."
	badMail     = "nobody"
)

// The length of a message that carries a letter's body past the bound the host reads
const pastTheBound = 140 << 10

// takenLetter is a letter the fake inbox was handed, and the client it came from.
type takenLetter struct {
	written letter.Letter
	client  netip.Addr
}

// fakeInbox reads each letter handed it as the inbox does, refusing one with problems, and takes every other, answering
// each as not sent for the same reason where it has one, and as sent where it has none.
type fakeInbox struct {
	refusal *letter.NotTaken
	taken   []takenLetter
}

func (fake *fakeInbox) Receive(_ context.Context, fields letter.Fields, offer letter.Offer, client netip.Addr) letter.Outcome {
	written, refusal, refused := letter.Read(fields, offer)
	if refused {
		return refusal
	}
	fake.taken = append(fake.taken, takenLetter{written: written, client: client})
	if fake.refusal != nil {
		return letter.NotSent{Reason: *fake.refusal}
	}
	return letter.Sent{Letter: written}
}

// letterServer is a server of the fixture content that hands its letters to an inbox, trusting a proxy's word for the
// client where it is told to.
func letterServer(test *testing.T, letters *fakeInbox, trustProxy bool) *Server {
	server, _ := servedWith(test, fixtures.ContentFolder(test), false, Settings{
		IndexNowKey: "", Letters: letters, TrustProxy: trustProxy, Logger: slog.New(slog.DiscardHandler),
		Recorder: newKeptEvents(), Visitors: testVisitors(test),
	})
	return server
}

// letterRequest is a letter as a test posts it: its fields, its content type, a form's where it names none, and the
// headers it is sent with, each left out where empty, X-Forwarded-For a line for each of its entries.
type letterRequest struct {
	fields      url.Values
	contentType string
	accept      string
	referer     string
	forwarded   []string
	fetchSite   string
}

// goodFields are a letter's fields that read.
func goodFields() url.Values {
	return url.Values{letter.FieldMail.Name(): {goodMail}, letter.FieldMessage.Name(): {goodMessage}}
}

// post is the server's answer to a letter posted to the contact page.
func post(server http.Handler, posted letterRequest) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, contactPath, strings.NewReader(posted.fields.Encode()))
	request.Header.Set("Content-Type", cmp.Or(posted.contentType, formType))
	headers := map[string]string{
		acceptHeader: posted.accept, refererHeader: posted.referer, fetchSiteHeader: posted.fetchSite,
	}
	for name, value := range headers {
		if value != "" {
			request.Header.Set(name, value)
		}
	}
	for _, line := range posted.forwarded {
		request.Header.Add(forwardedHeader, line)
	}
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	return response
}

// A letter posted is answered by what came of it, the same status whether the reader's browser asks for the page or
// the page's script for JSON: kept, sent; problems, refused; too many lately or not kept, not sent, by its own status.
func TestAPostedLetterIsAnsweredByItsOutcome(test *testing.T) {
	cases := []struct {
		name    string
		fields  url.Values
		refusal *letter.NotTaken
		want    int
	}{
		{name: "a letter kept", fields: goodFields(), refusal: nil, want: http.StatusOK},
		{name: "a letter with problems", fields: url.Values{letter.FieldMail.Name(): {badMail}}, refusal: nil, want: http.StatusUnprocessableEntity},
		{name: "too many lately", fields: goodFields(), refusal: new(letter.TooMany), want: http.StatusTooManyRequests},
		{name: "a letter not kept", fields: goodFields(), refusal: new(letter.NotKept), want: http.StatusServiceUnavailable},
	}
	for _, testCase := range cases {
		for _, accept := range []string{browserAcceptForm, jsonType} {
			test.Run(testCase.name+", "+accept, func(test *testing.T) {
				server := letterServer(test, &fakeInbox{refusal: testCase.refusal, taken: nil}, false)
				if response := post(server, letterRequest{fields: testCase.fields, accept: accept}); response.Code != testCase.want {
					test.Errorf("POST %s, Accept %q = %d, want %d", contactPath, accept, response.Code, testCase.want)
				}
			})
		}
	}
}

// problemsSeen are the problems of a letter as the page's script reads them from the answer, and why it was not taken.
type problemsSeen struct {
	Problems []problemSeen `json:"problems"`
	Reason   string        `json:"reason"`
}

// A letter not taken says why, the page by the reason the words it shows are marked by, the script by its name: too
// many lately and not kept each their own.
func TestALetterNotTakenSaysWhy(test *testing.T) {
	cases := []struct {
		name   string
		reason letter.NotTaken
	}{
		{name: "too many lately", reason: letter.TooMany},
		{name: "not kept", reason: letter.NotKept},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			server := letterServer(test, &fakeInbox{refusal: &testCase.reason, taken: nil}, false)
			shown := shownReasons(test, post(server, letterRequest{fields: goodFields(), accept: browserAcceptForm}).Body.String())
			var seen problemsSeen
			if err := json.Unmarshal(post(server, letterRequest{fields: goodFields(), accept: jsonType}).Body.Bytes(), &seen); err != nil {
				test.Fatalf("read the script's answer: %v", err)
			}
			want := testCase.reason.Name()
			if !slices.Equal(shown, []string{want}) || seen.Reason != want {
				test.Errorf("a letter not taken shows %q and tells the script %q, want %q both", shown, seen.Reason, want)
			}
		})
	}
}

// problemSeen is one problem as the script reads it: the field's name and the kind's.
type problemSeen struct {
	Field string             `json:"field"`
	Kind  letter.ProblemKind `json:"kind"`
}

// The media type of the contact page as a letter is answered with it
const pageType = "text/html; charset=utf-8"

// A letter's answer is JSON where the request ranks JSON above a page, as the page's script asks, and the contact page
// otherwise, as a page is chosen.
func TestALetterIsAnsweredInTheFormatItsRequestAsks(test *testing.T) {
	cases := []struct {
		name   string
		accept string
		want   string
	}{
		{name: "the page's script", accept: jsonType, want: jsonType},
		{name: "JSON ranked above the page", accept: "text/html;q=0.5, application/json", want: jsonType},
		{name: "a browser", accept: browserAcceptForm, want: pageType},
		{name: "the page ranked above JSON", accept: "text/html, application/json;q=0.5", want: pageType},
		{name: "both ranked alike", accept: "application/json, text/html", want: pageType},
		{name: "anything", accept: "*/*", want: pageType},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			server := letterServer(test, &fakeInbox{refusal: nil, taken: nil}, false)
			response := post(server, letterRequest{fields: url.Values{letter.FieldMail.Name(): {badMail}}, accept: testCase.accept})
			if got := response.Header().Get("Content-Type"); got != testCase.want {
				test.Errorf("POST with Accept %q = %q, want %q", testCase.accept, got, testCase.want)
			}
		})
	}
}

// A letter's answer is drawn for that letter alone, as the page or as JSON, so it carries no validator.
func TestALettersAnswerCarriesNoValidator(test *testing.T) {
	for _, accept := range []string{browserAcceptForm, jsonType} {
		test.Run(accept, func(test *testing.T) {
			server := letterServer(test, &fakeInbox{refusal: nil, taken: nil}, false)
			response := post(server, letterRequest{fields: goodFields(), accept: accept})
			if got := response.Header().Get("ETag"); got != "" {
				test.Errorf("POST with Accept %q: ETag = %q, want none", accept, got)
			}
		})
	}
}

// A letter refused names each refused field to the page's script, as the form names the field.
func TestARefusedLetterNamesItsFieldsToTheScript(test *testing.T) {
	server := letterServer(test, &fakeInbox{refusal: nil, taken: nil}, false)
	response := post(server, letterRequest{fields: url.Values{letter.FieldMail.Name(): {badMail}}, accept: jsonType})
	var seen problemsSeen
	if err := json.Unmarshal(response.Body.Bytes(), &seen); err != nil {
		test.Fatalf("read the answer %q: %v", response.Body.String(), err)
	}
	refusedFields := []string{}
	for _, problem := range seen.Problems {
		refusedFields = append(refusedFields, problem.Field)
	}
	want := []string{letter.FieldMail.Name(), letter.FieldMessage.Name()}
	if !slices.Equal(refusedFields, want) {
		test.Errorf("the answer refuses the fields %q, want %q", refusedFields, want)
	}
}

// A letter that reads reaches the inbox with the client it came from: the connection's address, or, where the server
// trusts the proxy in front of it, the last address the proxy names, across every line of the header.
func TestALetterReachesTheInboxWithItsClient(test *testing.T) {
	oneLine := []string{forwardedFirst + ", " + forwardedClient}
	cases := []struct {
		name       string
		trustProxy bool
		forwarded  []string
		want       string
	}{
		{name: "no proxy trusted", trustProxy: false, forwarded: oneLine, want: remoteClient},
		{name: "the proxy trusted", trustProxy: true, forwarded: oneLine, want: forwardedClient},
		{name: "the proxy trusted, naming each on a line", trustProxy: true, forwarded: []string{forwardedFirst, forwardedClient}, want: forwardedClient},
		{name: "the proxy trusted, naming none", trustProxy: true, forwarded: nil, want: remoteClient},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			letters := &fakeInbox{refusal: nil, taken: nil}
			post(letterServer(test, letters, testCase.trustProxy), letterRequest{fields: goodFields(), forwarded: testCase.forwarded})
			want := []takenLetter{{written: readLetter(test), client: netip.MustParseAddr(testCase.want)}}
			if !slices.EqualFunc(letters.taken, want, sameTaking) {
				test.Errorf("the inbox took %+v, want %+v", letters.taken, want)
			}
		})
	}
}

// What a bot fills the trap with
const trapFilled = "https://spam.example"

// trapped are a letter's fields with the trap filled.
func trapped(fields url.Values) url.Values {
	fields.Set(letter.TrapName, trapFilled)
	return fields
}

// judgingServer is a server of the fixture content that hands its letters to an inbox, its record saying every letter
// came too soon after its visit began, or none did.
func judgingServer(test *testing.T, letters *fakeInbox, tooSoon bool) *Server {
	recorded := newKeptEvents()
	recorded.lettersTooSoon = tooSoon
	server, _ := servedWith(test, fixtures.ContentFolder(test), false, Settings{
		IndexNowKey: "", Letters: letters, TrustProxy: false, Logger: slog.New(slog.DiscardHandler), Recorder: recorded,
		Visitors: testVisitors(test),
	})
	return server
}

// A letter judged a bot's, for filling the trap or for coming too soon after its visit began, reaches no inbox, and its
// sender is answered as the sender of a letter the inbox takes is, in either format: sent where it reads, refused for
// its problems where not, so a bot learns nothing of it.
func TestALetterJudgedABotsIsAnsweredAsATakenOneAndKeptFromTheInbox(test *testing.T) {
	badFields := url.Values{letter.FieldMail.Name(): {badMail}}
	cases := []struct {
		name    string
		fields  url.Values
		tooSoon bool
		sent    url.Values
	}{
		{name: "a letter in the trap", fields: trapped(goodFields()), tooSoon: false, sent: goodFields()},
		{name: "a letter too soon", fields: goodFields(), tooSoon: true, sent: goodFields()},
		{name: "a letter too soon with problems", fields: badFields, tooSoon: true, sent: badFields},
	}
	for _, testCase := range cases {
		for _, accept := range []string{browserAcceptForm, jsonType} {
			test.Run(testCase.name+", "+accept, func(test *testing.T) {
				withheld := &fakeInbox{refusal: nil, taken: nil}
				answered := post(judgingServer(test, withheld, testCase.tooSoon), letterRequest{fields: testCase.fields, accept: accept})
				taken := post(judgingServer(test, &fakeInbox{refusal: nil, taken: nil}, false), letterRequest{fields: testCase.sent, accept: accept})
				sameBody := answered.Body.String() == taken.Body.String()
				if answered.Code != taken.Code || !sameBody || len(withheld.taken) != 0 {
					test.Errorf("the letter is answered %d, its body a taken letter's: %t, the inbox taking %d; want %d, the same body, and none taken",
						answered.Code, sameBody, len(withheld.taken), taken.Code)
				}
			})
		}
	}
}

// A letter is refused before it is read where a browser says it comes from another site, or its body is no form a
// browser posts; it reaches no inbox.
func TestALetterFromElsewhereOrOfNoFormIsRefused(test *testing.T) {
	cases := []struct {
		name   string
		posted letterRequest
		want   int
	}{
		{name: "from another site", posted: letterRequest{fields: goodFields(), fetchSite: crossSite}, want: http.StatusForbidden},
		{name: "of no form", posted: letterRequest{fields: goodFields(), contentType: routes.PlainType}, want: http.StatusBadRequest},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			letters := &fakeInbox{refusal: nil, taken: nil}
			response := post(letterServer(test, letters, false), testCase.posted)
			if response.Code != testCase.want || len(letters.taken) != 0 {
				test.Errorf("POST %s = %d, the inbox taking %d; want %d and none", contactPath, response.Code, len(letters.taken), testCase.want)
			}
		})
	}
}

// pastTheBoundFields are a letter's fields that read but for a message longer than the body the host reads.
func pastTheBoundFields() url.Values {
	fields := goodFields()
	fields.Set(letter.FieldMessage.Name(), strings.Repeat("a", pastTheBound))
	return fields
}

// A letter whose body runs past the bound is refused, its message too long, and reaches no inbox; the script is told
// so by the field's name and the kind's.
func TestALetterPastTheBoundIsRefusedItsMessageTooLong(test *testing.T) {
	letters := &fakeInbox{refusal: nil, taken: nil}
	response := post(letterServer(test, letters, false), letterRequest{fields: pastTheBoundFields(), accept: jsonType})
	var seen problemsSeen
	if err := json.Unmarshal(response.Body.Bytes(), &seen); err != nil {
		test.Fatalf("read the answer %q: %v", response.Body.String(), err)
	}
	tooLong := problemSeen{Field: letter.FieldMessage.Name(), Kind: letter.ProblemKindTooLong}
	if response.Code != http.StatusUnprocessableEntity || !slices.Contains(seen.Problems, tooLong) || len(letters.taken) != 0 {
		test.Errorf("a letter past the bound = %d %+v, the inbox taking %d; want %d naming %+v, and none taken", response.Code,
			seen.Problems, len(letters.taken), http.StatusUnprocessableEntity, tooLong)
	}
}

// A letter whose body runs past the bound comes back on the contact page with the answers read before it kept.
func TestALetterPastTheBoundKeepsItsAnswers(test *testing.T) {
	response := post(letterServer(test, &fakeInbox{refusal: nil, taken: nil}, false), letterRequest{fields: pastTheBoundFields(), accept: browserAcceptForm})
	kept := []string{}
	for _, input := range elementsNamed(parsedPage(test, response.Body.String()), "input") {
		kept = append(kept, attributeOf(input, "name")+"="+attributeOf(input, "value"))
	}
	if want := letter.FieldMail.Name() + "=" + goodMail; !slices.Contains(kept, want) {
		test.Errorf("the page of a letter past the bound keeps %q, want %q among them", kept, want)
	}
}

// A letter sent leads back to the page of the site its Referer names; to where the site begins from a page elsewhere,
// from the contact page itself, or from a path the site serves no page at.
func TestALetterSentLeadsBackToThePageWrittenOn(test *testing.T) {
	cases := []struct {
		name    string
		referer string
		want    string
	}{
		{name: "a page of the site", referer: "http://example.com/projects/tidy-tool", want: "/projects/tidy-tool"},
		{name: "a page elsewhere", referer: "https://elsewhere.example/projects/tidy-tool", want: "/"},
		{name: "the contact page", referer: "http://example.com/contact", want: "/"},
		{name: "no page", referer: "http://example.com/nothing", want: "/"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			server := letterServer(test, &fakeInbox{refusal: nil, taken: nil}, false)
			response := post(server, letterRequest{fields: goodFields(), accept: browserAcceptForm, referer: testCase.referer})
			if links := linksOfMain(test, response.Body.String()); !slices.Contains(links, testCase.want) {
				test.Errorf("a letter sent from %q leads to %q, want back to %q among them", testCase.referer, links, testCase.want)
			}
		})
	}
}

// shownReasons are the reasons a contact page shows the words of, of a letter not taken: those of its parts not
// hidden.
func shownReasons(test *testing.T, body string) []string {
	test.Helper()
	reasons := []string{}
	for _, said := range elementsNamed(parsedPage(test, body), "p") {
		if attributeOf(said, "data-part") == "not-sent" && !isHidden(said) {
			reasons = append(reasons, attributeOf(said, "data-reason"))
		}
	}
	return reasons
}

// isHidden is whether a part of a page is hidden, by its attribute, whatever its value.
func isHidden(element *html.Node) bool {
	return slices.ContainsFunc(element.Attr, func(attribute html.Attribute) bool { return attribute.Key == "hidden" })
}

// readLetter is the letter of the good fields, as the web page writes it.
func readLetter(test *testing.T) letter.Letter {
	test.Helper()
	offer := letter.OfferOf(fixtures.LoadedContent(test).Profile.Contact)
	fields := goodFields()
	written, refusal, refused := letter.Read(letter.Fields{
		Source: letter.SourceWeb, Mail: fields.Get(letter.FieldMail.Name()), Name: "", About: "", Salary: "", Currency: "",
		Message: fields.Get(letter.FieldMessage.Name()),
	}, offer)
	if refused {
		test.Fatalf("the good fields are refused for %+v", refusal)
	}
	return written
}

// sameTaking is whether two letters taken hold the same facts from the same client.
func sameTaking(first, second takenLetter) bool {
	firstFacts, firstErr := json.Marshal(first.written)
	secondFacts, secondErr := json.Marshal(second.written)
	return firstErr == nil && secondErr == nil && string(firstFacts) == string(secondFacts) && first.client == second.client
}

// linksOfMain are where the links of a page's main part lead, in document order.
func linksOfMain(test *testing.T, body string) []string {
	test.Helper()
	main := elementsNamed(parsedPage(test, body), "main")
	if len(main) != 1 {
		test.Fatalf("the page holds %d main parts, want one", len(main))
	}
	addresses := []string{}
	for _, link := range elementsNamed(main[0], "a") {
		addresses = append(addresses, attributeOf(link, "href"))
	}
	return addresses
}
