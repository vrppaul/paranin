// Package events is the site's record of what its readers do, one event a thing done, on any face: a page read, a
// file fetched, a session opened over SSH, a command run in it. A host builds each event where the thing happens, with
// the visitor the visitors package made of the reader, and hands it to the recorder, which never makes the reader
// wait; the recorder stamps each event with the visit it belongs to, writes an event more as a visit ends, and hands
// events on in batches to a sink, which writes them where a collector reads them. An event holds no address and no
// text a reader typed: this package cannot name an address (depguard), and every value it writes is cut short
// (longestValue).
package events

import "time"

// Event is one thing a reader did: on which face and in which format, by whom, on which page, of which kind, and in
// which language, sent from where, in which session over SSH, and what it was. A host fills these; the recorder
// stamps the moment, the visit, and a name of the event's own.
type Event struct {
	Face     Face
	Format   Format
	Visitor  Visitor
	Page     string
	PageKind PageKind
	// OwnAddress is whether the page has an address of its own (document.Page.OwnAddress): false for an older
	// version of a post and a filtered view, which are views of another page
	OwnAddress bool
	Language   string
	Referrer   Referrer
	Campaign   Campaign
	// Session names a session over SSH, made once as it begins; empty on the web
	Session string
	Detail  Detail
	// at is when the recorder was handed the event; visit the visit it belongs to, empty where it belongs to none; step
	// whether it is a step of its visit; id the name its sink writes it by, unique to it, so a collector that reads a
	// line twice keeps it once
	at    time.Time
	visit string
	step  bool
	id    string
}

// Face is the way a reader reached the site.
type Face string

const (
	FaceWeb Face = "web"
	FaceSSH Face = "ssh"
)

// Format is the format a page was read in: HTML, markdown or the manual on the web, the TUI over SSH; none for an
// answer that is no page, which its path names.
type Format string

const (
	FormatNone     Format = ""
	FormatHTML     Format = "html"
	FormatMarkdown Format = "markdown"
	FormatManual   Format = "manual"
	FormatTUI      Format = "tui"
)

// PageKind is the kind of page an event is on, the résumé, a post or the contact page, by the name the content's own
// model gives it (document.PageKind), which a host hands on as it is; none where the event is on no page of the
// content: a feed, a card, robots.txt, an address of no page.
type PageKind string

// Visitor is who a reader is, as far as the site counts readers without knowing any: a name for the day, which the
// next day's does not match, empty where the reader asked not to be counted; where the reader is, by country and city,
// and the network they came through; and the agent they read with.
type Visitor struct {
	ID      string
	Place   Place
	Network Network
	Agent   Agent
}

// Place is where a reader is: the country, as ISO 3166 codes it, and the city, by its English name; empty where
// unknown.
type Place struct {
	Country string
	City    string
}

// Network is the network a reader came through: its autonomous system's number, nothing where unknown, the
// organisation that holds it, and its kind, where the site's table of networks lists it or a relay publishes the
// reader's address.
type Network struct {
	Number       uint32
	Organization string
	Kind         NetworkKind
}

// NetworkKind is the kind of network a reader came through, as far as the site's table of networks and the addresses
// relays publish tell it. A line writes it, as no later table can tell from the number alone whether the address was
// a relay's.
type NetworkKind string

const (
	// NetworkUnlisted is a network the table does not list, or no network known: a home's, an office's, a phone's
	NetworkUnlisted NetworkKind = ""
	// NetworkHosting is a hosting provider's, where programs run, and no person's browser
	NetworkHosting NetworkKind = "hosting"
	// NetworkRelay is a relay's that carries people's browsers out of a provider's data centres: an address iCloud
	// Private Relay publishes, or a company's web gateway
	NetworkRelay NetworkKind = "relay"
)

// Agent is what a reader reads with: its kind, its name where the site's table of agents names it, and whether its
// address is among those its owner publishes for it.
type Agent struct {
	Kind         AgentKind
	Name         string
	Verification Verification
}

// AgentKind is the kind of agent a reader reads with: among them a crawler that gathers pages for a model to learn
// from, and an assistant that fetches a page for its user as they ask.
type AgentKind string

const (
	AgentBrowser         AgentKind = "browser"
	AgentTerminal        AgentKind = "terminal"
	AgentFeed            AgentKind = "feed"
	AgentSearchCrawler   AgentKind = "crawler.search"
	AgentTrainingCrawler AgentKind = "crawler.ai"
	AgentAssistant       AgentKind = "assistant.ai"
	AgentPreview         AgentKind = "preview"
	AgentMonitor         AgentKind = "monitor"
	AgentLibrary         AgentKind = "library"
	AgentAutomation      AgentKind = "automation"
	AgentUnknown         AgentKind = "unknown"
)

// AgentKinds are every kind of agent, which a table of agents names each of its agents by.
func AgentKinds() []AgentKind {
	return []AgentKind{
		AgentBrowser, AgentTerminal, AgentFeed, AgentSearchCrawler, AgentTrainingCrawler, AgentAssistant, AgentPreview,
		AgentMonitor, AgentLibrary, AgentAutomation, AgentUnknown,
	}
}

// Verification is whether an agent's address is among those its owner publishes: an agent anyone may name itself
// as, Googlebot first, is verified only so.
type Verification string

const (
	// Verified is an address among those published for the agent.
	Verified Verification = "verified"
	// NotVerified is an address among none of them, an agent that names itself falsely.
	NotVerified Verification = "not_verified"
	// Unchecked is an agent whose owner publishes no addresses, or whose list the site does not hold.
	Unchecked Verification = "unchecked"
)

// Referrer is where a reader came from: the host of another site, or the page of this site, by its path.
type Referrer struct {
	Host string
	Page string
}

// Campaign is the campaign a link a reader followed names, by its utm_ parameters.
type Campaign struct {
	Source string
	Medium string
	Name   string
}
