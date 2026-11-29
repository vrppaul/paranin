package feed

import (
	"encoding/xml"
	"time"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/routes"
)

// dayLayout writes the day a page changed as a date alone, which is all the content knows (W3C Datetime).
const dayLayout = time.DateOnly

// urlSet is a sitemap as sitemaps.org writes it. It has no priority or change frequency, which Google ignores, and no
// hreflang, which the pages carry (docs/SEO.md, Crawling).
type urlSet struct {
	XMLName xml.Name     `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
	Pages   []sitemapURL `xml:"url"`
}

// sitemapURL is a page in the sitemap, with the day its text last changed when known.
type sitemapURL struct {
	Address string `xml:"loc"`
	Changed string `xml:"lastmod,omitempty"`
}

// Sitemap writes the sitemap of the pages a search engine may index, each by whole address.
func Sitemap(pages []compose.IndexedPage, site routes.Site) string {
	named := make([]sitemapURL, 0, len(pages))
	for _, page := range pages {
		named = append(named, sitemapURL{Address: site.Address(page.Page, routes.FormatChosen), Changed: writtenDay(page.Changed)})
	}
	// The field's tag names the element, in the sitemap's namespace.
	return writtenXML(urlSet{XMLName: xml.Name{Space: "", Local: ""}, Pages: named})
}

// writtenDay formats a day for the sitemap; the zero time, which no content day is, gives "".
func writtenDay(day time.Time) string {
	if day.IsZero() {
		return ""
	}
	return day.Format(dayLayout)
}
