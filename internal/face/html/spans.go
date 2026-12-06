package html

import (
	"github.com/a-h/templ"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/routes"
)

// spanWriter draws text inside a block, the page's and a feed's alike, a link by the address its writer leads by: a
// page's by its path from the root, which a browser reads against the page (routes.Site's Reference), a feed's whole,
// since a reader shows it away from the site (routes.Site's Address).
type spanWriter struct {
	addressOf func(document.Target, routes.Format) string
}

// How a link to another site opens (DESIGN.md, Link): in a new tab, which gets no handle on the page that opened it,
// and the attributes that say so
const (
	targetAttribute   = "target"
	relationAttribute = "rel"
	newTabTarget      = "_blank"
	noOpenerRelation  = "noopener"
)

// How a link to the author's own profile on another site names it as theirs beside how it opens (rel="me", HTML's
// link types), as a site that checks a profile is its owner's reads it
const ownRelation = "me" + wordSpace + noOpenerRelation

// linkMarks are the attributes a link to a target takes beyond its address: a link to another site opens in a new tab;
// every other target, a mailbox, a page, a section, a file or a feed, opens where the reader is.
func linkMarks(target document.Target) templ.Attributes {
	switch target.(type) {
	case document.Address:
		return templ.Attributes{targetAttribute: newTabTarget, relationAttribute: noOpenerRelation}
	case document.Mail, document.Page, document.Anchor, document.File, document.Feed:
	}
	return nil
}

// way is a way to the author after the mail, drawn as any link is; an address on another site among the ways is the
// author's own profile, which its link names as theirs.
func (writer spanWriter) way(way document.Link) templ.Component {
	address, isOutside := way.Target.(document.Address)
	if !isOutside {
		return writer.span(way)
	}
	own := templ.Attributes{targetAttribute: newTabTarget, relationAttribute: ownRelation}
	return writer.link(address.URL, own, way.Spans)
}

// span is the component of a span; a link whose target has no address reads as its text.
func (writer spanWriter) span(span document.Span) templ.Component {
	switch typed := span.(type) {
	case document.Text:
		return text(typed.Text)
	case document.Code:
		return code(typed.Text)
	case document.Gap:
		return gap(typed.Text)
	case document.Parts:
		return writer.wholeParts(typed)
	case document.Highlight:
		return writer.highlight(typed.Spans)
	case document.Link:
		if address := writer.addressOf(typed.Target, routes.FormatChosen); address != "" {
			return writer.link(address, linkMarks(typed.Target), typed.Spans)
		}
		return writer.spans(typed.Spans)
	case document.Emphasis:
		return writer.emphasis(typed.Spans)
	case document.Strong:
		return writer.strong(typed.Spans)
	case document.Note:
		// a note's words stand beside the line or at the end; where a line cites it, its number
		return citation(typed.Number)
	case document.KnownMonth:
		return knownMonth(typed.Start)
	case document.StatusMark:
		return statusMark(typed)
	}
	return templ.NopComponent
}
