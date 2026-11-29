package feed

import (
	"strings"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/routes"
)

// The lines of robots.txt (RFC 9309, docs/SEO.md, Crawling). The index is in a comment for language models, as no page
// links it. Every crawler is allowed everything, so it reaches the noindex of each page that has one.
const (
	indexComment = "# The site for a language model: "
	everyCrawler = "User-agent: *"
	everyPath    = "Allow: /"
	groupEnd     = ""
	sitemapLine  = "Sitemap: "
)

// Robots writes robots.txt, naming the index and the sitemap by whole address.
func Robots(site routes.Site) string {
	lines := []string{
		indexComment + site.Address(document.PageOf(document.PageIndex), routes.FormatMarkdown),
		everyCrawler,
		everyPath,
		groupEnd,
		sitemapLine + site.CrawlerAddress(routes.CrawlerSitemap),
	}
	return strings.Join(lines, lineEnd) + lineEnd
}
