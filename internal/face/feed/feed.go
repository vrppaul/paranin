// Package feed writes what machines poll: the blog's Atom feeds (RFC 4287, docs/FOUNDATION.md §5.4), and robots.txt and
// the sitemap for crawlers (docs/SEO.md, Crawling). No face a person reads draws these formats.
package feed

import (
	"encoding/xml"
	"time"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/routes"
)

// The values a feed writes: the link relations (to the feed itself, and to the page a person reads), the content type
// of a post's body, and the layout of a moment.
const (
	selfRelation      = "self"
	alternateRelation = "alternate"
	htmlContent       = "html"
	momentLayout      = time.RFC3339
)

// indent makes a feed and the sitemap readable in a diff; lineEnd ends each line of robots.txt and each XML document.
const (
	indent  = "  "
	lineEnd = "\n"
)

// writtenXML writes a feed or the sitemap as an XML document. encoding/xml escapes every string; a template could let
// text slip past the escaping, and a library adds a dependency for nothing encoding/xml lacks.
func writtenXML[Written atomFeed | urlSet](written Written) string {
	// A struct of strings never fails to marshal.
	marshalled, _ := xml.MarshalIndent(written, "", indent)
	return xml.Header + string(marshalled) + lineEnd
}

// BodyWriter writes a post's body as HTML for a feed reader, with every address whole.
type BodyWriter interface {
	Body(post document.Document) string
}

// atomFeed is a feed as Atom writes it.
type atomFeed struct {
	XMLName  xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	Language string      `xml:"http://www.w3.org/XML/1998/namespace lang,attr"`
	ID       string      `xml:"id"`
	Title    string      `xml:"title"`
	Subtitle string      `xml:"subtitle,omitempty"`
	Updated  string      `xml:"updated"`
	Links    []atomLink  `xml:"link"`
	Author   atomAuthor  `xml:"author"`
	Entries  []atomEntry `xml:"entry"`
}

// atomLink is a link of a feed or an entry.
type atomLink struct {
	Relation  string `xml:"rel,attr"`
	MediaType string `xml:"type,attr"`
	Address   string `xml:"href,attr"`
}

// atomAuthor is the author of a feed, with the address of their page.
type atomAuthor struct {
	Name    string `xml:"name"`
	Address string `xml:"uri"`
}

// atomEntry is a post as Atom writes it; Updated is when its current version came out.
type atomEntry struct {
	ID        string      `xml:"id"`
	Title     string      `xml:"title"`
	Link      atomLink    `xml:"link"`
	Published string      `xml:"published"`
	Updated   string      `xml:"updated"`
	Summary   string      `xml:"summary"`
	Content   atomContent `xml:"content"`
}

// atomContent is a post's body in a feed: HTML, which encoding/xml escapes as text.
type atomContent struct {
	Kind string `xml:"type,attr"`
	Text string `xml:",chardata"`
}

// Atom writes a feed in Atom, with whole addresses and the site's permanent ids; each post's body comes from bodies.
func Atom(feed compose.Feed, site routes.Site, bodies BodyWriter) string {
	entries := make([]atomEntry, 0, len(feed.Posts))
	for _, post := range feed.Posts {
		head := post.Document.Head
		entries = append(entries, atomEntry{
			ID:        site.TagURI(routes.NumberPath(head.Page.Translation, post.Post.Number)),
			Title:     document.PlainText(head.Title),
			Link:      atomLink{Relation: alternateRelation, MediaType: routes.PageType, Address: site.Address(head.Page, routes.FormatChosen)},
			Published: post.Published.Format(momentLayout),
			Updated:   post.Updated.Format(momentLayout),
			Summary:   document.PlainText(post.Post.Description),
			Content:   atomContent{Kind: htmlContent, Text: bodies.Body(post.Document)},
		})
	}
	return writtenXML(atomFeed{
		// The field's tag names the element, in Atom's namespace.
		XMLName:  xml.Name{Space: "", Local: ""},
		Language: feed.Language,
		ID:       site.TagURI(routes.FeedPath(feed.Target)),
		Title:    document.PlainText(feed.Title),
		Subtitle: document.PlainText(feed.Subtitle),
		Updated:  feed.Updated.Format(momentLayout),
		Links: []atomLink{
			{Relation: selfRelation, MediaType: routes.FeedType, Address: site.Address(feed.Target, routes.FormatChosen)},
			{Relation: alternateRelation, MediaType: routes.PageType, Address: site.Address(feed.Shown, routes.FormatChosen)},
		},
		Author:  atomAuthor{Name: feed.Author, Address: site.Address(feed.AuthorPage, routes.FormatChosen)},
		Entries: entries,
	})
}
