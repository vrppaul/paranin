// Package web serves the site over HTTP (docs/ARCHITECTURE.md, ADR-0003, ADR-0004). It registers its drawing on the
// release's store, which draws the pages of each release's composition before it serves the release, as a reload
// takes or a post dated later comes out, so no request composes the site or draws it; a filtered list, a view of a tab
// and an older version, few of them read, are each drawn once, the first time a request asks for one, so its reader
// waits for that page alone. A draft it serves only where its author runs it to read them. Beside the pages it serves
// every file of the snapshot's build at its path and each card of its pages at its address, from memory, for a cache
// to keep for good, each picture of a post served, beside it, for a cache to ask for again, and each picture of the
// site, which the HTML face draws once and a cache asks for again. Each page, and each of its tabs alone, is served at
// the path routes writes for it in each format, and at its own address in the format the reader's request asks for:
// HTML for a browser and a request that names no format, crawlers and link previews among them, markdown for an agent
// that asks for it, and the manual for whoever asks for plain text and a terminal's client, `curl` among them; the
// index at llms.txt, sent as plain text, as a name ending in .txt promises. A post served is drawn whole in every
// format, each of its older versions at its revision's address, and its number sends the reader on to its address; so
// is the blog's list, in each of its groupings and filtered by each tag, and the experience's tab filtered by each
// technology a role names, at the address the request's query names (routes.Filtered). The blog's feeds, its own and
// each series', are drawn with the pages, in Atom, each post's body as the HTML face draws it for a feed reader, and
// served at the path routes writes for each, for a reader to poll and ask again; so are robots.txt and the sitemap, at
// the paths a crawler asks for them by, whatever the request asks. Each format of a page names in a Link header the
// address the page is known by, the one where the reader chooses, so a search engine counts its markdown and its
// manual as the page; a page no search engine indexes names none and tells one so (document.Head's Indexed): a
// filtered list or tab, an older version and an unlisted post. A path with a slash at its end sends its reader on to
// the path without it, where that is served, so a search engine counts one address. Any other address is answered
// with the 404 page, in text or in HTML, chosen as a page's format is: drawn for each request, since it quotes
// the address asked for, in the chosen format alone. Every answer, a refusal net/http writes among them, tells a
// browser not to guess its type and to load nothing but the site's own files, so markup slipped into a page runs no
// script but the site's own; a post's picture, to load and run nothing at all. Where the site has an IndexNow key, it
// serves the key's file at the site's root, as plain text whatever the request asks: a search engine reads it to trust
// what IndexNow is told of the site. A letter posted to the contact page, but one a browser says another site sent,
// is read, no more of it than its bound, and handed to the inbox against the offer of the release served
// (letters.go); it is answered with the contact page in the state it leaves, or as JSON where the page's script asks,
// each outcome by its own status. What each reader reads is recorded where it counts (record.go): a page read, any
// other answer by its status, a letter the inbox took; never a file a page loads, nor the host's own check.
package web

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/base64"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/clients"
	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/events"
	"github.com/vrppaul/paranin/internal/face/feed"
	"github.com/vrppaul/paranin/internal/face/html"
	"github.com/vrppaul/paranin/internal/face/text"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/release"
	"github.com/vrppaul/paranin/internal/routes"
)

// The headers every page is sent with: what it is, text of UTF-8 whatever its media type, and that a cache asks
// again, since a reload can change any page
const (
	utf8Text     = "; charset=utf-8"
	askEveryTime = "no-cache"
	contentType  = "Content-Type"
	cacheControl = "Cache-Control"
)

// How long a cache keeps a built file: a year, which caches read as for good, and with no need to ask again, since
// a file changed is built under another name
const keptForGood = "public, max-age=31536000, immutable"

// The headers every answer is sent with: that it is no other kind than it says, and what a browser may do with it
const (
	noSniffing     = "nosniff"
	typeOptions    = "X-Content-Type-Options"
	securityPolicy = "Content-Security-Policy"
)

// What a browser may do with an answer (docs/WEB.md, "Security headers"): load scripts, styles, images, fonts and
// whatever it fetches from the site's own files alone, so never a script or a style written inline nor a data:
// address; take no other base for the page's relative addresses; send a form to the site alone; and be framed by
// no site at all. The last three are named, since default-src does not reach them
const ownSiteAlone = "default-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

// What a browser may do with a post's picture opened by itself, a drawing above all, which could hold a script: load
// nothing and run nothing, as a document of no site; its own styles stay, which a drawing is drawn by
const pictureAlone = "default-src 'none'; style-src 'unsafe-inline'; sandbox"

// The header that tells a search engine not to index a page, and what it says
const (
	robotsHeader = "X-Robots-Tag"
	noIndex      = "noindex"
)

// How the day of a post's current version sends its reader on to the post's own address: for a while alone, since
// that day names an older version once the post is updated
const sentOnForAWhile = http.StatusFound

// How a file's bytes are named, so a cache that holds them asks for no more (304):
// the header, the quotes a strong validator stands in, and how many bytes of the bytes' SHA-256 name them, past what
// two files of the site would ever share
const (
	validatorHeader = "ETag"
	validatorQuote  = `"`
	validatorBytes  = 16
)

// validatorOf is the strong validator a file's bytes are named by, worked out once as the file is drawn, never for a
// request: the same bytes are named alike after a reload, and other bytes otherwise.
func validatorOf(body []byte) string {
	sum := sha256.Sum256(body)
	return validatorQuote + base64.RawURLEncoding.EncodeToString(sum[:validatorBytes]) + validatorQuote
}

// How the header a page names the addresses beside it in is written: <address>; rel="relation", the values one after
// another; the relations of the address the page is known by, of the file that describes the site, and of the page's
// markdown copy
const (
	linkHeader           = "Link"
	linkOpening          = "<"
	linkSeparator        = ", "
	canonicalRelation    = `>; rel="canonical"`
	describedByRelation  = `>; rel="describedby"`
	markdownCopyRelation = `>; rel="alternate"; type="` + routes.MarkdownType + `"`
)

// How a reader's request chooses a format: by the media types its Accept header ranks, which routes names, and by the
// client its User-Agent names. A cache keeps one copy for each pair of the two it meets, as Vary lists them
const (
	acceptHeader        = "Accept"
	userAgentHeader     = "User-Agent"
	varyHeader          = "Vary"
	headerListSeparator = ", "
	chosenBy            = acceptHeader + headerListSeparator + userAgentHeader
	mediaTypeEnd        = ","
	qualityParameter    = "q"
	qualityBits         = 64
	// a media type a range refuses by q=0, or no range names, which is never ranked; and one a range names without
	// saying how much
	refusedQuality = 0
	fullQuality    = 1
	// what separates a media type's family from its kind, and the range of any family or any kind
	familyEnd = "/"
	anyRange  = "*"
)

// How the proxy in front says the scheme a request came in by, and the schemes: a browser that came in by plain http is
// sent to https, while a terminal's client reads the manual by plain http, as curl follows no redirect by itself
const (
	forwardedProtoHeader = "X-Forwarded-Proto"
	plainScheme          = "http"
	secureScheme         = "https"
	secureAddressOpening = secureScheme + "://"
)

// What an answer that came in by https tells a browser: to come by https alone for a year, counted again from each such
// answer. It names no subdomain and asks for no preload list, since the site vouches for its own host alone
const (
	transportSecurity      = "Strict-Transport-Security"
	secureTransportForYear = "max-age=31536000"
)

// byFormat is a value for each format a reader may choose a page in at its own address.
type byFormat[Value any] map[routes.Format]Value

// negotiable is a format a reader may choose, of a page or of another answer, and the media type an Accept header
// names it by.
type negotiable[Format comparable] struct {
	format    Format
	mediaType string
}

// negotiated are the formats a reader may choose a page in, in the order two a request ranks and names alike go:
// markdown, the manual, then HTML, since a browser names neither of the first two, so a reader who names one asks for
// it.
func negotiated() []negotiable[routes.Format] {
	return []negotiable[routes.Format]{
		{format: routes.FormatMarkdown, mediaType: routes.MarkdownType},
		{format: routes.FormatManual, mediaType: routes.PlainType},
		{format: routes.FormatChosen, mediaType: routes.PageType},
	}
}

// naming is how closely a range of an Accept header names a media type. The closest range a header holds gives
// the type its quality (RFC 9110, 12.5.1).
type naming int

const (
	namedByNone naming = iota
	namedByAny
	namedByFamily
	namedExactly
)

// The pattern every path a reader reads falls under, and what parts a pattern's method from its path
const (
	pagePattern  = "GET /"
	patternSpace = " "
)

// The slash a path may end in, as a folder's, which names the page of the path without it (docs/SEO.md, Addresses)
const folderEnd = "/"

// The status an address of no page is answered with, and what stands between a status's code and its reason in
// the line HTTP writes it in
const (
	missingStatus   = http.StatusNotFound
	statusSeparator = " "
)

// Server serves the pages and the built files of the store's current snapshot, and the site's own files, and takes the
// letters written on the contact page.
type Server struct {
	// drawn is every page of the release the store serves
	drawn *release.Drawing[*drawing]
	// siteFiles are the files no snapshot changes, by the path each is served at: the pictures of the site, drawn
	// once, and the file of the IndexNow key, where the site has one
	siteFiles map[string]answer
	handler   http.Handler
	// letters keeps each letter that reads; trustProxy is whether the client a letter counts by is the one the proxy
	// in front names
	letters    LetterTaker
	trustProxy bool
	logger     *slog.Logger
	// recorder records what each reader read, each named by visitors
	recorder Recorder
	visitors Visitors
}

// Settings are what a server is handed beside its store. A proxy in front of it is trusted to name each client only
// where the server sits behind one, which writes the header itself; anyone else may write it too.
type Settings struct {
	IndexNowKey string
	Letters     LetterTaker
	TrustProxy  bool
	Logger      *slog.Logger
	Recorder    Recorder
	Visitors    Visitors
}

// drawing is every page of one snapshot, drawn, by the path it is served at, every file of its build and every picture
// of its posts served; where a path sends the reader on to, by the path: a post's number, and its current version's
// day; the page of an address of no page in each language; the site's addresses, which read a request's path; the
// pages a reader filters, which read a request's query; and what a letter posted is read against and answered with.
type drawing struct {
	served answers
	moved  map[string]move
	// notFound are the 404 page in each language, by the language a page is translated into, which names its
	// folder (words.Words.Translation)
	notFound map[string]byFormat[missingFormat]
	site     routes.Site
	filtered routes.Filtered
	// offer is what a letter is read against; contact draws the contact page in each state a letter leaves its form in
	offer   letter.Offer
	contact html.ContactPage
	// pages are the pages served, by the path a reader reaches each at, where a letter sent leads back to
	pages map[string]document.Page
}

// notFoundAt is the 404 page for a path asked for: in the language whose folder opens it, the site's own where
// no language's does.
func (drawn *drawing) notFoundAt(path string) byFormat[missingFormat] {
	translation, _ := drawn.site.LanguageFolderOf(path)
	return drawn.notFound[translation]
}

// move is where a path sends its reader on to, and for how long: a post's number for good, as its slug is the post's
// address, which a cache asks again for, since a folder may be renamed; its current version's day for a while, since
// that day names an older version once the post is updated; a path with a slash at its end for good to the path
// without it, or as that path moves (Server.movedFrom). Its page is the page it sends to, as reading that page
// records it.
type move struct {
	location string
	page     recordedPage
	status   int
}

// answers are pages and files by the path each is served at: in each format at its own path, and each file, the same
// whatever the request asks; and each page in every format at the address where the reader chooses.
type answers struct {
	fixed  map[string]answer
	chosen map[string]byFormat[answer]
	// fixedLater and chosenLater are the pages drawn only once a request first asks for them, as fixed and chosen hold
	// the others (laterPage)
	fixedLater  map[string]func() answer
	chosenLater map[string]byFormat[func() answer]
}

// hold is whether the answers hold anything at a path, in any format, drawn or to be drawn.
func (served answers) hold(path string) bool {
	_, isFixed := served.fixed[path]
	_, isChosen := served.chosen[path]
	_, isFixedLater := served.fixedLater[path]
	_, isChosenLater := served.chosenLater[path]
	return isFixed || isChosen || isFixedLater || isChosenLater
}

// answersOf are answers holding nothing yet.
func answersOf() answers {
	return answers{
		fixed: map[string]answer{}, chosen: map[string]byFormat[answer]{}, fixedLater: map[string]func() answer{},
		chosenLater: map[string]byFormat[func() answer]{},
	}
}

// missingFormat is a format the 404 page is served in: its media type, and how it is drawn for the path
// asked for, which each request quotes in it.
type missingFormat struct {
	mediaType string
	draw      func(path string) string
}

// answer is a page or a file as it is sent: the header that says what it is; the values of the Link header, the
// addresses it names beside itself, none where it is no page; what it tells a search engine, empty where it leaves it
// free to index it; how long a cache keeps it; the policy a browser holds it to, empty where it is the site's own; what
// it holds; the validator its bytes are named by, which lets it answer a range of them and a conditional request, as a
// feed reader asks again, empty for an answer drawn for one request, which is always sent whole; and what it counts as
// in the record of what readers do.
type answer struct {
	contentType  string
	links        []string
	robots       string
	cacheControl string
	policy       string
	body         []byte
	validator    string
	counted      counting
}

// drawnOnceAs is a page's text, drawn once a snapshot, as a media type: text of UTF-8, as every page is, which a cache
// asks for again by the validator of its bytes and is answered 304 where they stand; counted as a file the site serves
// until it is read as a page (readAs).
func drawnOnceAs(mediaType, text string) answer {
	body := []byte(text)
	return answer{
		contentType: mediaType + utf8Text, links: nil, robots: "", cacheControl: askEveryTime, policy: "", body: body, validator: validatorOf(body),
		counted: countedAs(countedFile),
	}
}

// drawnPerRequestAs is a page's text, drawn for one request alone, as a media type: with no validator, since no other
// request is sent the same bytes; counted as nothing until its caller says what it is.
func drawnPerRequestAs(mediaType, text string) answer {
	return answer{
		contentType: mediaType + utf8Text, links: nil, robots: "", cacheControl: askEveryTime, policy: "", body: []byte(text), validator: "",
		counted: countedAs(countedNever),
	}
}

// builtAs is a file of the build as it is served, which a cache keeps for good: a changed file is built under
// another name.
func builtAs(file assets.File) answer {
	return answer{
		contentType: file.ContentType, links: nil, robots: "", cacheControl: keptForGood, policy: "", body: file.Body, validator: validatorOf(file.Body),
		counted: countedAs(countedNever),
	}
}

// picturedAs is a picture of the site as it is served, which a cache asks for again: its path keeps its name when a
// new build of the server draws it anew.
func picturedAs(icon html.Icon) answer {
	return answer{
		contentType: icon.MediaType, links: nil, robots: "", cacheControl: askEveryTime, policy: "", body: icon.Body, validator: validatorOf(icon.Body),
		counted: countedAs(countedNever),
	}
}

// besideAPage is a file served beside a page, a post's picture or a project's clip, of a type, as it is served: which a
// cache asks for again, since a reload may change it under the same name, and which a browser opening it by itself runs
// nothing in.
func besideAPage(mediaType string, body []byte) answer {
	return answer{
		contentType: mediaType, links: nil, robots: "", cacheControl: askEveryTime, policy: pictureAlone, body: body, validator: validatorOf(body),
		counted: countedAs(countedNever),
	}
}

// printedAs is the CV as it is served: a PDF a cache asks for again, since its address stays as it changes, naming the
// résumé as the page it is known by (docs/SEO.md), so a search engine counts no second résumé.
func printedAs(file assets.File, site routes.Site) answer {
	known := linkTo(site.Address(document.PageOf(document.PageResume), routes.FormatChosen), canonicalRelation)
	return answer{
		contentType: file.ContentType, links: []string{known}, robots: "", cacheControl: askEveryTime, policy: "", body: file.Body,
		validator: validatorOf(file.Body), counted: fileOf(document.PageCV),
	}
}

// linkTo is a value of the Link header naming an address by its relation to the answer (RFC 8288).
func linkTo(address, relation string) string {
	return linkOpening + address + relation
}

// siteFilesOf are the site's own files, by the path each is served at: its pictures, and the file of the IndexNow key
// where it has one, holding the key alone, as IndexNow reads it.
func siteFilesOf(icons []html.Icon, indexNowKey string) map[string]answer {
	files := make(map[string]answer, len(icons))
	for _, icon := range icons {
		files[icon.Path] = picturedAs(icon)
	}
	if indexNowKey != "" {
		files[routes.KeyPath(indexNowKey)] = drawnOnceAs(routes.PlainType, indexNowKey)
	}
	return files
}

// knownAs is a page's answer in a format, by the page's head, naming in its Link header (RFC 8288) llms.txt, which
// describes the site to a language model; the page's markdown copy, in any format but markdown, which an agent reads
// in place of the page (docs/SEO.md, Crawling); and the address the page is known by (RFC 6596). A page no search
// engine indexes (document.Head's Indexed) names no such address, and tells a search engine not to index it.
func (sent answer) knownAs(head document.Head, site routes.Site, format routes.Format) answer {
	sent.links = []string{linkTo(site.Address(document.PageOf(document.PageIndex), routes.FormatMarkdown), describedByRelation)}
	if format != routes.FormatMarkdown {
		sent.links = append(sent.links, linkTo(site.Address(head.Page, routes.FormatMarkdown), markdownCopyRelation))
	}
	if !head.Indexed() {
		sent.robots = noIndex
		return sent
	}
	sent.links = append(sent.links, linkTo(site.Address(head.Page, routes.FormatChosen), canonicalRelation))
	return sent
}

// New is a server of the site the store serves, registering its drawing on the store, which has yet to open, and
// serving the file of the IndexNow key the site is known by, where it has one. It takes a letter posted to the contact
// page from anywhere but a page of another site, as a browser says where a request comes from: a client that says
// nothing, as curl, is taken too.
func New(store *release.Store, settings Settings) *Server {
	mux := http.NewServeMux()
	server := &Server{
		drawn: release.Register(store, draw), siteFiles: siteFilesOf(html.Icons(), settings.IndexNowKey), handler: mux,
		letters: settings.Letters, trustProxy: settings.TrustProxy, logger: settings.Logger, recorder: settings.Recorder,
		visitors: settings.Visitors,
	}
	mux.HandleFunc(pagePattern, server.servePage)
	letterPattern := http.MethodPost + patternSpace + routes.Path(document.PageOf(document.PageContact), routes.FormatChosen)
	mux.Handle(letterPattern, http.NewCrossOriginProtection().Handler(http.HandlerFunc(server.takeLetter)))
	return server
}

// ServeHTTP serves a request: a page or a file read, or a refusal. Every answer passes here, a refusal net/http
// writes itself among them, so here it is told what a browser may do with it, and by https where it came so.
func (server *Server) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	header := writer.Header()
	header.Set(typeOptions, noSniffing)
	header.Set(securityPolicy, ownSiteAlone)
	if server.cameByHTTPS(request) {
		header.Set(transportSecurity, secureTransportForYear)
	}
	server.handler.ServeHTTP(writer, request)
}

// cameByHTTPS is whether a request came in by https, as the proxy the server trusts says; a request of a server that
// trusts no proxy says nothing of its scheme that holds, and a browser ignores the header over plain http.
func (server *Server) cameByHTTPS(request *http.Request) bool {
	return server.trustProxy && request.Header.Get(forwardedProtoHeader) == secureScheme
}

// servePage answers a request for a path a reader reads by the drawing served now, and records what it was answered
// with, by the status written and how long the answer took to write.
func (server *Server) servePage(writer http.ResponseWriter, request *http.Request) {
	received := time.Now()
	watched := &statusWriter{ResponseWriter: writer, status: http.StatusOK}
	drawn := server.drawn.Current()
	answered := server.answerPage(watched, request, drawn)
	server.recordAnswer(request, drawn, watched.status, events.AnswerTime(time.Since(received)), answered)
}

// answerPage answers a request for a path a reader reads: a file of the site's own, a move to https or to where the
// path sends its reader, or what the drawing serves at the path; and is what the answer counts as.
func (server *Server) answerPage(writer http.ResponseWriter, request *http.Request, drawn *drawing) counting {
	path := request.URL.Path
	if file, isSiteFile := server.siteFiles[path]; isSiteFile {
		send(writer, request, http.StatusOK, file)
		return file.counted
	}
	if server.readsThePageByPlainHTTP(request) {
		// the answer hangs on what the request chooses, as the page's own does
		writer.Header().Set(varyHeader, chosenBy)
		secure := secureAddressOpening + drawn.site.Host() + request.URL.RequestURI()
		http.Redirect(writer, request, secure, http.StatusMovedPermanently) //nolint:gosec // the site's own host, which no request names
		return movedTo(events.MoveHTTPS, server.pageAt(drawn, request.URL))
	}
	if moved, isMoved := server.movedFrom(drawn, request.URL); isMoved {
		writer.Header().Set(cacheControl, askEveryTime)
		http.Redirect(writer, request, moved.location, moved.status)
		return movedTo(events.MoveAddress, moved.page)
	}
	status, sent := drawn.served.answerTo(writer.Header(), request, drawn.filtered.Requested(path, request.URL.Query()), drawn.notFoundAt(path))
	send(writer, request, status, sent)
	return sent.counted
}

// readsThePageByPlainHTTP is whether a request chooses the page, as a browser does, and came in by plain http, as the
// proxy the server trusts says; a request of a server that trusts no proxy says nothing of its scheme that holds.
func (server *Server) readsThePageByPlainHTTP(request *http.Request) bool {
	return server.trustProxy && request.Header.Get(forwardedProtoHeader) == plainScheme &&
		chosenFormat(request, negotiated(), ownFormatOf(request.UserAgent())) == routes.FormatChosen
}

// movedFrom is where an address sends its reader on to, where it does: a path the drawing moves, to its location; a
// path with a slash at its end, as a folder's, whose path without it is served, for good to that path, its query kept
// as written, or, where the drawing moves that path, straight to where it moves it, for as long, so never in two hops.
func (server *Server) movedFrom(drawn *drawing, address *url.URL) (move, bool) {
	if moved, isMoved := drawn.moved[address.Path]; isMoved {
		return moved, true
	}
	if withoutSlash, isFolder := strings.CutSuffix(address.Path, folderEnd); isFolder {
		if moved, isMoved := drawn.moved[withoutSlash]; isMoved {
			return moved, true
		}
		if server.serves(drawn, withoutSlash) {
			moved := &url.URL{Path: withoutSlash, RawQuery: address.RawQuery}
			return move{location: moved.String(), page: server.pageServedAt(drawn, moved), status: http.StatusMovedPermanently}, true
		}
	}
	var stays move
	return stays, false
}

// serves is whether a path is served, as a file of the site's own or as any answer the drawing holds.
func (server *Server) serves(drawn *drawing, path string) bool {
	_, isSiteFile := server.siteFiles[path]
	return isSiteFile || drawn.served.hold(path)
}

// answerTo is the status and the answer to a request for a path among the answers: its file or page in the one format
// served there, the page in the format the request chooses where the reader chooses, each drawn first where it is
// drawn only once asked for, or else the 404 page, quoting the path the request asked for, its query left out.
// Where the reader chooses, the header says the answer hangs on Accept and User-Agent.
func (served answers) answerTo(header http.Header, request *http.Request, path string, notFound byFormat[missingFormat]) (int, answer) {
	if found, isFixed := served.fixedAt(path); isFixed {
		return http.StatusOK, found
	}
	header.Set(varyHeader, chosenBy)
	format := chosenFormat(request, negotiated(), ownFormatOf(request.UserAgent()))
	if found, isChosen := served.chosenAt(path, format); isChosen {
		return http.StatusOK, found
	}
	missing := notFound[format]
	return missingStatus, drawnPerRequestAs(missing.mediaType, missing.draw(request.URL.Path)).countedAs(countedMissing)
}

// fixedAt is the answer in the one format served at a path, drawn first where it is drawn only once asked for.
func (served answers) fixedAt(path string) (answer, bool) {
	if found, isFixed := served.fixed[path]; isFixed {
		return found, true
	}
	if waiting, isLater := served.fixedLater[path]; isLater {
		return waiting(), true
	}
	var none answer
	return none, false
}

// chosenAt is the answer in a format at a path where the reader chooses, drawn first where it is drawn only once asked
// for.
func (served answers) chosenAt(path string, format routes.Format) (answer, bool) {
	if offered, isChosen := served.chosen[path]; isChosen {
		return offered[format], true
	}
	if offered, isLater := served.chosenLater[path]; isLater {
		return offered[format](), true
	}
	var none answer
	return none, false
}

// laterPage is a page in each format a reader may choose, its manual, its markdown and its HTML, each drawn the first
// time a request asks for it and kept with the release for those after, once however many ask at the same moment: a
// filtered list or a view of a tab, of which there is one for each tag and technology, and an older version of a post,
// one for each revision, few of any read. Its reader waits for that one page, and no release holds pages nobody reads.
type laterPage struct {
	page     document.Page
	manual   func() answer
	markdown func() answer
	browsed  func() answer
}

// laterPageOf is a page drawn when asked for: its manual and its markdown as the text faces write them, and its HTML
// as browse draws it, each naming the address it is known by.
func laterPageOf(shown document.Document, writer textWriter, browse func() string) laterPage {
	page := shown.Head.Page
	return laterPage{
		page:     page,
		manual:   sync.OnceValue(func() answer { return writer.manualOf(shown) }),
		markdown: sync.OnceValue(func() answer { return writer.markdownOf(shown) }),
		browsed:  sync.OnceValue(func() answer { return writer.browsedOf(shown, browse()) }),
	}
}

// serveLater serves a page drawn when asked for, as serveEveryFormat serves one drawn already: each text format at its
// own path, and every format at the address where the reader chooses.
func (served answers) serveLater(later laterPage) {
	served.fixedLater[routes.Path(later.page, routes.FormatMarkdown)] = later.markdown
	served.fixedLater[routes.Path(later.page, routes.FormatManual)] = later.manual
	served.chosenLater[routes.Path(later.page, routes.FormatChosen)] = byFormat[func() answer]{
		routes.FormatMarkdown: later.markdown, routes.FormatManual: later.manual, routes.FormatChosen: later.browsed,
	}
}

// chosenFormat is the format a request chooses among those offered (docs/WEB.md, "Negotiation"), its agent's own
// named: where its Accept header names no format it does not refuse by its exact type, its agent's own, unless it
// refuses that; where it refuses every format, its agent's own all the same; otherwise the format the header ranks
// highest, one it names before one a wildcard reaches, the agent's own first among those a wildcard reaches, and
// otherwise the first offered.
func chosenFormat[Format comparable](request *http.Request, offered []negotiable[Format], agentsOwn Format) Format {
	ranges := mediaRangesOf(request.Header.Get(acceptHeader))
	ranked := make([]rankedFormat[Format], 0, len(offered))
	for _, format := range offered {
		ranked = append(ranked, rankOf(ranges, format, agentsOwn))
	}
	accepted := slices.DeleteFunc(ranked, rankedFormat[Format].isRefused)
	ownAccepted := slices.ContainsFunc(accepted, func(candidate rankedFormat[Format]) bool { return candidate.format == agentsOwn })
	if len(accepted) == 0 || ownAccepted && !slices.ContainsFunc(accepted, rankedFormat[Format].isNamed) {
		return agentsOwn
	}
	// MaxFunc keeps the first of formats ranked alike, in the order offered
	return slices.MaxFunc(accepted, compareRanks[Format]).format
}

// ownFormatOf is the format an agent gets where its request names none, by its User-Agent: the manual to a terminal's
// client, by the one list of them (clients.TerminalOf), and HTML to anyone else.
func ownFormatOf(userAgent string) routes.Format {
	if _, isTerminal := clients.TerminalOf(userAgent); isTerminal {
		return routes.FormatManual
	}
	return routes.FormatChosen
}

// mediaRange is a range of an Accept header: the media types it names, as family/kind, family/* or */*, and the
// quality it gives them.
type mediaRange struct {
	name    string
	quality float64
}

// mediaRangesOf are the ranges of an Accept header that read, parsed once for each request.
func mediaRangesOf(accept string) []mediaRange {
	var ranges []mediaRange
	for part := range strings.SplitSeq(accept, mediaTypeEnd) {
		name, parameters, err := mime.ParseMediaType(part)
		if err != nil {
			continue
		}
		ranges = append(ranges, mediaRange{name: name, quality: qualityOf(parameters)})
	}
	return ranges
}

// rankedFormat is a format a reader may choose as a request ranks it: the quality of the closest range of its Accept
// header naming it, and how it stands against another of that quality.
type rankedFormat[Format comparable] struct {
	format   Format
	quality  float64
	standing standing
}

// standing is how a format goes against another a request ranks at the same quality.
type standing int

const (
	// a format a wildcard reaches, as text/* or */*
	standsReached standing = iota
	// the agent's own format, which a wildcard reaches
	standsAsAgentsOwn
	// a format the header names by its exact type
	standsNamed
)

// rankOf is a format as a header's ranges rank it for an agent whose own format is agentsOwn, refused where no range
// names it.
func rankOf[Format comparable](ranges []mediaRange, offered negotiable[Format], agentsOwn Format) rankedFormat[Format] {
	quality, closest := float64(refusedQuality), namedByNone
	for _, headerRange := range ranges {
		if named := namingOf(headerRange.name, offered.mediaType); named > closest {
			quality, closest = headerRange.quality, named
		}
	}
	return rankedFormat[Format]{format: offered.format, quality: quality, standing: standingOf(closest, offered.format == agentsOwn)}
}

// standingOf is how a format stands, named as closely as a header names it, and whether it is the agent's own.
func standingOf(closest naming, isAgentsOwn bool) standing {
	switch {
	case closest == namedExactly:
		return standsNamed
	case isAgentsOwn:
		return standsAsAgentsOwn
	default:
		return standsReached
	}
}

// isRefused is whether the header refuses a format, by q=0 or by naming it nowhere.
func (ranked rankedFormat[Format]) isRefused() bool {
	return ranked.quality <= refusedQuality
}

// isNamed is whether the header names a format by its exact type: a wildcard, as text/* or */*, names none.
func (ranked rankedFormat[Format]) isNamed() bool {
	return ranked.standing == standsNamed
}

// compareRanks orders two formats by their quality, then by how each stands.
func compareRanks[Format comparable](first, second rankedFormat[Format]) int {
	return cmp.Or(cmp.Compare(first.quality, second.quality), cmp.Compare(first.standing, second.standing))
}

// namingOf is how closely a range names a media type.
func namingOf(mediaRange, mediaType string) naming {
	rangeFamily, rangeKind, _ := strings.Cut(mediaRange, familyEnd)
	family, _, _ := strings.Cut(mediaType, familyEnd)
	switch {
	case mediaRange == mediaType:
		return namedExactly
	case rangeFamily == family && rangeKind == anyRange:
		return namedByFamily
	case rangeFamily == anyRange && rangeKind == anyRange:
		return namedByAny
	default:
		return namedByNone
	}
}

// qualityOf is the quality a range's parameters give, full where they give none or one that does not read.
func qualityOf(parameters map[string]string) float64 {
	value, err := strconv.ParseFloat(parameters[qualityParameter], qualityBits)
	if err != nil {
		return fullQuality
	}
	return value
}

// send writes an answer with its headers: one with a validator, a file, a page or a feed found, through
// http.ServeContent, which answers a range of its bytes and a conditional request, as Go's own docs give it; anything
// else whole, at its status.
func send(writer http.ResponseWriter, request *http.Request, status int, sent answer) {
	header := writer.Header()
	header.Set(contentType, sent.contentType)
	if len(sent.links) > 0 {
		header.Set(linkHeader, strings.Join(sent.links, linkSeparator))
	}
	if sent.robots != "" {
		header.Set(robotsHeader, sent.robots)
	}
	if sent.policy != "" {
		header.Set(securityPolicy, sent.policy)
	}
	header.Set(cacheControl, sent.cacheControl)
	if sent.validator != "" && status == http.StatusOK {
		// the validator names the bytes; no moment of change, since a reload may change a file under the same name and
		// the snapshot keeps no moment of each, so no Last-Modified tells a cache the file is older than it is
		header.Set(validatorHeader, sent.validator)
		http.ServeContent(writer, request, "", time.Time{}, bytes.NewReader(sent.body))
		return
	}
	writer.WriteHeader(status)
	// A write fails only when the reader has gone, and nobody is left to tell
	_, _ = writer.Write(sent.body)
}

// statusLine is a status as HTTP writes it in a response's first line: its code, then its reason.
func statusLine(status int) string {
	return strconv.Itoa(status) + statusSeparator + http.StatusText(status)
}

// draw draws every page of a release's composition at the address it is served at, the résumé's career line running
// to the moment it was composed at, beside every file of its build, every card, the CV, every picture of its posts
// served and each feed.
func draw(composition *release.Composition) *drawing {
	snapshot, site, moment := composition.Snapshot, composition.Site, composition.Audience.At
	build := snapshot.Build
	addresses, frame := site.Addresses, site.Own.Frame
	pageWriter := html.NewPageWriter(addresses, build, snapshot.Drawn, frame, moment)
	served := answersOf()
	written := textWriter{writing: text.Writing{Site: addresses, Words: frame.Words, Author: frame.SiteName}}
	served.fixed[routes.Path(site.Index.Head.Page, routes.FormatMarkdown)] = drawnOnceAs(routes.PlainType, text.Markdown(site.Index, written.writing)).
		countedAsFileOf(site.Index.Head.Page.Kind)
	served.fixed[routes.CrawlerPath(routes.CrawlerRules)] = drawnOnceAs(routes.PlainType, feed.Robots(addresses))
	served.fixed[routes.CrawlerPath(routes.CrawlerSitemap)] = drawnOnceAs(routes.SitemapType, feed.Sitemap(site.IndexedPages(), addresses))
	for path, file := range build.Files() {
		served.fixed[path] = builtAs(file)
	}
	for name, card := range snapshot.Drawn.Cards() {
		// a card is fetched by a preview of a link, which no page loads
		served.fixed[routes.CardPath(name)] = builtAs(card).countedAs(countedFile)
	}
	served.fixed[routes.Path(document.PageOf(document.PageCV), routes.FormatChosen)] = printedAs(snapshot.Drawn.PrintedCV(), addresses)
	for _, composed := range site.Pages {
		// a text face writes the page whole at its own address and each tab alone at its own; the HTML face draws the
		// tab an address shows inside its page
		for _, shown := range composed.PageAndTabs() {
			served.serveEveryFormat(shown, pageWriter.Page(composed.Document, composed.Record, shown.Head.Page.Tab), written)
		}
		for _, view := range composed.Views {
			served.serveLater(laterPageOf(view, written, func() string { return pageWriter.View(composed.Document, view) }))
		}
	}
	// the contact page with its form asked, as a reader opens it; a letter posted draws it in the state it leaves
	contact := pageWriter.ContactPage(site.Contact)
	served.serveEveryFormat(site.Contact.Document, contact.For(html.FormAsked{}), written)
	served.serveProjectFiles(site.ProjectFiles)
	drawn := blogDrawing{served: served, moved: map[string]move{}}
	missing, notFound := missingDrawing{site: addresses, status: statusLine(missingStatus), build: build}, map[string]byFormat[missingFormat]{}
	for _, blog := range site.Blogs() {
		translation := blog.Frame.Words.Translation()
		languageWriter := html.NewPageWriter(addresses, build, snapshot.Drawn, blog.Frame, moment)
		languageWriting := textWriter{writing: text.Writing{Site: addresses, Words: blog.Frame.Words, Author: blog.Frame.SiteName}}
		for _, notice := range blog.Notices {
			served.serveEveryFormat(notice.Document, languageWriter.Notice(notice.Document), languageWriting)
		}
		drawn.draw(blog, languageWriter, languageWriting)
		notFound[translation] = missing.choice(blog.Frame)
	}
	return &drawing{
		served: served, moved: drawn.moved, notFound: notFound, site: addresses, filtered: routes.FilteredOf(site.Filterable()),
		offer: frame.Form.Offer, contact: contact, pages: pagesByPath(site.Served()),
	}
}

// pagesByPath are the pages of documents served, each by the path a reader reaches it at.
func pagesByPath(served []document.Document) map[string]document.Page {
	pages := make(map[string]document.Page, len(served))
	for _, shown := range served {
		pages[routes.Path(shown.Head.Page, routes.FormatChosen)] = shown.Head.Page
	}
	return pages
}

// missingDrawing is what the 404 page is drawn from in any language: the site, the status the host answers
// with, and the build it is drawn in.
type missingDrawing struct {
	site   routes.Site
	status string
	build  *assets.Build
}

// choice is the 404 page in a frame's language: as text, which no language changes, where the manual or
// markdown is chosen, since it has no markdown of its own, and as HTML in the frame.
func (missing missingDrawing) choice(frame compose.Frame) byFormat[missingFormat] {
	plain := missingFormat{mediaType: routes.PlainType, draw: text.NewNotFound(missing.site, missing.status).For}
	return byFormat[missingFormat]{
		routes.FormatMarkdown: plain,
		routes.FormatManual:   plain,
		routes.FormatChosen:   {mediaType: routes.PageType, draw: html.NewNotFound(missing.site, missing.status, missing.build, frame).For},
	}
}

// blogDrawing is every blog as draw serves it: the answers it adds its pages to, and where its paths send the reader on
// to.
type blogDrawing struct {
	served answers
	moved  map[string]move
}

// draw serves a blog in its language's frame: each post, its number sending the reader on to it, and its pictures; the
// lists, the filtered ones and the older versions drawn when first asked for; and the feeds. A translation's folder
// sends the reader on to its list for good.
func (drawn blogDrawing) draw(blog compose.Blog, pageWriter html.PageWriter, writer textWriter) {
	served := drawn.served
	if translation := blog.Frame.Words.Translation(); translation != document.Untranslated {
		listPage := document.PageOf(document.PageBlog).InLanguage(translation)
		list := routes.Path(listPage, routes.FormatChosen)
		drawn.moved[routes.LanguageFolder(translation)] = move{location: list, page: pageRecorded(listPage, list), status: http.StatusMovedPermanently}
	}
	served.servePictures(blog.Pictures)
	for _, post := range blog.Posts {
		served.serveEveryFormat(post.Document, pageWriter.Post(post.Document, post.Post, post.Record), writer)
		postMoves(drawn.moved, post.Document, post.Post)
	}
	for _, list := range blog.Lists {
		served.serveEveryFormat(list.Document, pageWriter.List(list.Document, list.Kind), writer)
	}
	for _, list := range blog.Filtered {
		served.serveLater(laterPageOf(list.Document, writer, func() string { return pageWriter.List(list.Document, list.Kind) }))
	}
	for _, older := range blog.Versions {
		served.serveLater(laterPageOf(older.Document, writer, func() string { return pageWriter.Post(older.Document, older.Kind, nil) }))
	}
	bodies := html.NewFeedWriter(writer.writing.Site, blog.Frame.Words)
	for _, composedFeed := range blog.Feeds {
		served.fixed[routes.FeedPath(composedFeed.Target)] = drawnOnceAs(routes.FeedType, feed.Atom(composedFeed, writer.writing.Site, bodies))
	}
}

// postMoves sends the reader of a post by its number on to its page for good, and by its current version's day, the
// name its versions list it by, on to the same face at the post's own address, for a while.
func postMoves(moved map[string]move, post document.Document, kind document.HeadPost) {
	page := post.Head.Page
	address := routes.Path(page, routes.FormatChosen)
	recorded := pageRecorded(page, address)
	moved[routes.NumberPath(page.Translation, kind.Number)] = move{location: address, page: recorded, status: http.StatusMovedPermanently}
	for _, version := range document.VersionsOf(kind.Version) {
		if version.Current {
			for _, format := range routes.Formats() {
				moved[routes.Path(page.OlderVersion(version.Name), format)] = move{location: routes.Path(page, format), page: recorded, status: sentOnForAWhile}
			}
		}
	}
}

// servePictures serves posts' pictures, each at its file beside its post.
func (served answers) servePictures(pictures []compose.PostPicture) {
	for _, shown := range pictures {
		served.fixed[routes.FilePath(shown.File)] = besideAPage(shown.Picture.MediaType, shown.Picture.Body)
	}
}

// serveProjectFiles serves the files beside projects' pages, each clip's still, at its file.
func (served answers) serveProjectFiles(files []compose.ProjectFile) {
	for _, file := range files {
		served.fixed[routes.FilePath(file.File)] = besideAPage(file.MediaType, file.Body)
	}
}

// serveEveryFormat draws a page in the text formats and serves each at its own path among the fixed answers, and serves
// them with the page's HTML, drawn already, at the address where the reader chooses; each names the address the page
// is known by, as the site writes its addresses.
func (served answers) serveEveryFormat(shown document.Document, browsed string, writer textWriter) {
	page := shown.Head.Page
	markdown, manual := writer.markdownOf(shown), writer.manualOf(shown)
	served.fixed[routes.Path(page, routes.FormatMarkdown)] = markdown
	served.fixed[routes.Path(page, routes.FormatManual)] = manual
	served.chosen[routes.Path(page, routes.FormatChosen)] = byFormat[answer]{
		routes.FormatMarkdown: markdown, routes.FormatManual: manual, routes.FormatChosen: writer.browsedOf(shown, browsed),
	}
}

// textWriter draws a page in the text faces with what they write it with: the site, the words of the page's language,
// and the author (text.Writing).
type textWriter struct {
	writing text.Writing
}

// markdownOf is a page in markdown, as the site writes its addresses, naming the address the page is known by.
func (writer textWriter) markdownOf(shown document.Document) answer {
	written := drawnOnceAs(routes.MarkdownType, text.Markdown(shown, writer.writing)).knownAs(shown.Head, writer.writing.Site, routes.FormatMarkdown)
	return written.readAs(shown.Head.Page, writer.writing.Words.Tag(), events.FormatMarkdown)
}

// manualOf is a page as a manual, as the site writes its addresses, naming the address the page is known by.
func (writer textWriter) manualOf(shown document.Document) answer {
	written := drawnOnceAs(routes.PlainType, text.Manual(shown, writer.writing)).knownAs(shown.Head, writer.writing.Site, routes.FormatManual)
	return written.readAs(shown.Head.Page, writer.writing.Words.Tag(), events.FormatManual)
}

// browsedOf is a page's HTML, drawn already, naming the address the page is known by.
func (writer textWriter) browsedOf(shown document.Document, browsed string) answer {
	drawn := drawnOnceAs(routes.PageType, browsed).knownAs(shown.Head, writer.writing.Site, routes.FormatChosen)
	return drawn.readAs(shown.Head.Page, writer.writing.Words.Tag(), events.FormatHTML)
}
