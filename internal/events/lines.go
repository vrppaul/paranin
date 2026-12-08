package events

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"time"
	"unicode/utf8"
)

// What marks a line as an event, beside the log's own lines on the same journal
const eventKind = "event"

// The most bytes of a value a line holds, past which it is cut where a character begins: a path, a host or a name
// longer than this is a probe, not a page
const longestValue = 256

// Lines is a sink that writes each event as a line of JSON, its keys flat as a collector indexes them, a batch in one
// write: to standard output, which the journal keeps.
type Lines struct {
	writer io.Writer
	buffer bytes.Buffer
}

// NewLines is a sink that writes its lines to a writer.
func NewLines(writer io.Writer) *Lines {
	return &Lines{writer: writer, buffer: bytes.Buffer{}}
}

// Write writes a batch of events, a line each, in one write.
func (lines *Lines) Write(batch []Event) error {
	lines.buffer.Reset()
	encoder := json.NewEncoder(&lines.buffer)
	for _, event := range batch {
		if err := encoder.Encode(lineOf(event)); err != nil {
			return fmt.Errorf("encode the event %q: %w", event.Detail.named().event, err)
		}
	}
	if _, err := lines.writer.Write(lines.buffer.Bytes()); err != nil {
		return fmt.Errorf("write %d events: %w", len(batch), err)
	}
	return nil
}

// line is an event as a line writes it. Step, whether the event is a step of its visit, is written false as plainly as
// true, so a line that says neither was written before the record said it.
type line struct {
	Kind           string       `json:"kind"`
	Time           time.Time    `json:"time"`
	Event          string       `json:"event"`
	Schema         int          `json:"schema"`
	ID             string       `json:"id"`
	Face           Face         `json:"face"`
	Format         Format       `json:"format,omitempty"`
	Visitor        string       `json:"visitor,omitempty"`
	Visit          string       `json:"visit,omitempty"`
	Session        string       `json:"session,omitempty"`
	Page           string       `json:"page,omitempty"`
	PageKind       PageKind     `json:"page_kind,omitempty"`
	OwnAddress     bool         `json:"own_address,omitempty"`
	Step           bool         `json:"step"`
	Language       string       `json:"lang,omitempty"`
	AgentKind      AgentKind    `json:"agent_kind,omitempty"`
	AgentName      string       `json:"agent_name,omitempty"`
	AgentVerified  Verification `json:"agent_verified,omitempty"`
	ReferrerHost   string       `json:"referrer_host,omitempty"`
	ReferrerPage   string       `json:"referrer_page,omitempty"`
	CampaignSource string       `json:"utm_source,omitempty"`
	CampaignMedium string       `json:"utm_medium,omitempty"`
	CampaignName   string       `json:"utm_campaign,omitempty"`
	Country        string       `json:"country,omitempty"`
	City           string       `json:"city,omitempty"`
	Network        uint32       `json:"asn,omitempty"`
	Organization   string       `json:"org,omitempty"`
	NetworkKind    NetworkKind  `json:"network_kind,omitempty"`
	Detail         Detail       `json:"detail"`
}

// lineOf is an event as a line, every value a reader or a database could make long cut short.
func lineOf(event Event) line {
	named, visitor := event.Detail.named(), event.Visitor
	return line{
		Kind: eventKind, Time: event.at.UTC(), Event: named.event, Schema: named.schema, ID: event.id,
		Face: event.Face, Format: event.Format, Visitor: visitor.ID, Visit: event.visit, Session: event.Session,
		Page: bounded(event.Page), PageKind: event.PageKind, OwnAddress: event.OwnAddress, Step: actOf(event.Detail) == actStep, Language: bounded(event.Language),
		AgentKind: visitor.Agent.Kind, AgentName: bounded(visitor.Agent.Name), AgentVerified: visitor.Agent.Verification,
		ReferrerHost: bounded(event.Referrer.Host), ReferrerPage: bounded(event.Referrer.Page),
		CampaignSource: bounded(event.Campaign.Source), CampaignMedium: bounded(event.Campaign.Medium),
		CampaignName: bounded(event.Campaign.Name), Country: bounded(visitor.Place.Country), City: bounded(visitor.Place.City),
		Network: visitor.Network.Number, Organization: bounded(visitor.Network.Organization),
		NetworkKind: visitor.Network.Kind, Detail: event.Detail,
	}
}

// bounded is a value cut to longestValue bytes, where a character begins.
func bounded(value string) string {
	if len(value) <= longestValue {
		return value
	}
	cut := longestValue
	for cut > 0 && !utf8.RuneStart(value[cut]) {
		cut--
	}
	return value[:cut]
}
