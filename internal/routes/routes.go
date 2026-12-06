// Package routes writes every address of the site, from a document's link target and a format, a picture of the
// site or a page's card, and reads a request's query into the address of the filtered list it names, so no face and
// no host writes a path of its own (docs/ARCHITECTURE.md, ADR-0003). It reads document alone.
package routes

import (
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/vrppaul/paranin/internal/document"
)

// Format is the form a page is served in.
type Format int

const (
	// The zero format names none, and has no path
	_ Format = iota
	// FormatMarkdown is CommonMark, for agents
	FormatMarkdown
	// FormatManual is a manual page laid out as text, for a terminal
	FormatManual
	// FormatChosen is the page at the address where the reader's request chooses its format; HTML, for a browser
	FormatChosen
)

// Formats are the formats a page is served in, each at an address of its own.
func Formats() []Format {
	return []Format{FormatChosen, FormatMarkdown, FormatManual}
}

// The media types the site writes its pages, feeds and files for a crawler in, each named once for every face and
// host: markdown, plain text, the manual's, the index's and robots.txt's, the page a browser shows, a feed, and the
// sitemap
const (
	MarkdownType = "text/markdown"
	PlainType    = "text/plain"
	PageType     = "text/html"
	FeedType     = "application/atom+xml"
	SitemapType  = "application/xml"
)

// Picture is a picture of the site a browser shows beside its pages.
type Picture int

const (
	// The zero picture names none, and has no path
	_ Picture = iota
	// PictureDrawing is the site's icon drawn to any size
	PictureDrawing
	// PictureHomeScreen is the site's icon a phone keeps on its home screen, where a phone asks for it by name
	PictureHomeScreen
	// PictureAskedByName is the site's icon where a browser asks for it by name, on a page whose head links none
	PictureAskedByName
)

// Where the site's pictures are served: each at the path a browser or a phone asks for it by, where one does
const (
	drawingFile     = "/favicon.svg"
	homeScreenFile  = "/apple-touch-icon.png"
	askedByNameFile = "/favicon.ico"
)

// CrawlerFile is a file of the site a crawler asks for by its name, at the site's root, to learn what to read of it.
type CrawlerFile int

const (
	// The zero file names none, and has no path
	_ CrawlerFile = iota
	// CrawlerRules is what a crawler may read of the site, robots.txt (RFC 9309)
	CrawlerRules
	// CrawlerSitemap is every page a search engine may index, sitemap.xml (sitemaps.org)
	CrawlerSitemap
)

// How the site's paths are written: the résumé at the site's root and in its files, a project's folder, the blog's
// list, by year at the blog's own name and by series in its folder, where a post stands by its slug and by its number,
// the contact page, the slash before a tab's name in its page's folder, the index where agents look for it
// (llmstxt.org), the files a crawler asks for by name, and the endings of the formats
const (
	resumeRoot     = "/"
	resumeFile     = "/index"
	indexFile      = "/llms.txt"
	rulesFile      = "/robots.txt"
	sitemapFile    = "/sitemap.xml"
	projectFolder  = "/projects/"
	blogList       = "/blog"
	blogFolder     = blogList + folderEnd
	seriesList     = blogFolder + "series"
	contactPage    = "/contact"
	folderEnd      = "/"
	markdownEnding = ".md"
	manualEnding   = ".txt"
)

// The program a terminal reads the site with, and what parts it from the address in a command
const (
	readingCommand = "curl"
	commandSpace   = " "
)

// The scheme of an address that writes to a mailbox
const mailScheme = "mailto:"

// Site writes the site's addresses whole, from the address it is served at, and knows the site's own name.
type Site struct {
	base string
	host string
	// tagAuthority is what the site's feeds and posts are named under for good, wherever the site moves (RFC 4151)
	tagAuthority string
	// translations are the languages the site is translated into, by their tags, each a folder of its own
	translations []string
}

// inLanguage is a page's path in the site's own language as its translation has it, in the language's folder.
func inLanguage(translation, path string) string {
	if translation == document.Untranslated || path == "" {
		return path
	}
	return pathStart + translation + path
}

// LanguageFolder is the path of the folder of a language the site is translated into, which holds the blog alone and
// no page of its own: a reader who opens it is sent on to the blog's list there.
func LanguageFolder(translation string) string {
	return pathStart + translation
}

// LanguageFolderOf parts a path into the language the site is translated into whose folder opens it, and the path
// after; none and the path whole where no such folder does.
func (site Site) LanguageFolderOf(path string) (string, string) {
	inside, _ := strings.CutPrefix(path, pathStart)
	language, rest, parted := strings.Cut(inside, folderEnd)
	if !parted || !slices.Contains(site.translations, language) {
		return document.Untranslated, path
	}
	return language, folderEnd + rest
}

// BaseAddress is the address a site is served at, as New's caller hands it: as it is written, ending in no slash,
// and its host. Content's web address is one, read once from the profile and held by its check to the web.
type BaseAddress interface {
	Written() string
	Host() string
}

// New is the site served at a base address, and named by the address's host; what it serves is named for good under a
// tag authority, as the profile gives it; it is translated into languages, by their tags, each read from a folder.
func New(base BaseAddress, tagAuthority string, translations []string) Site {
	return Site{base: base.Written(), host: base.Host(), tagAuthority: tagAuthority, translations: translations}
}

// How a path of the site is named for good (RFC 4151, and RFC 4287's atom:id): the scheme, the site's tag authority,
// then a colon and the path with no opening slash
const (
	tagScheme    = "tag:"
	tagSeparator = ":"
)

// TagURI is the name a path of the site keeps for good under its tag authority, wherever the site moves: a feed's by
// its path, a post's by the path its number reaches it at, which never changes (D26).
func (site Site) TagURI(path string) string {
	return tagScheme + site.tagAuthority + tagSeparator + strings.TrimPrefix(path, pathStart)
}

// ReadCommand is the command a terminal reads a page of the site with: curl and the page's whole address, where the
// site answers a terminal with the manual.
func (site Site) ReadCommand(page document.Page) string {
	return readingCommand + commandSpace + site.Address(page, FormatChosen)
}

// HostReadCommand is the command a terminal reads the site with by its host alone, as a printed sheet gives it to be
// typed: curl and the host, which leads to the résumé.
func (site Site) HostReadCommand() string {
	return readingCommand + commandSpace + site.host
}

// Address is where a target leads, written whole: a page's or a section's of one in a format, an address outside the
// site as it is, or a mailbox's under the scheme that writes to it. A target with no path leads nowhere, and its
// address is empty.
func (site Site) Address(target document.Target, format Format) string {
	switch target.(type) {
	case document.Address, document.Mail:
		return Reference(target, format)
	case document.Page, document.Anchor, document.File, document.Feed:
		if path := Reference(target, format); path != "" {
			return site.base + path
		}
	}
	return ""
}

// Identifier is the IRI a page's linked data names a thing by, so every record that names it names the same one: the
// page's whole address, then the thing's name.
func (site Site) Identifier(page document.Page, name string) string {
	return site.Address(page, FormatChosen) + anchorMark + name
}

// Reference is where a link inside one of the site's own pages leads: a page of the site, a section of one, a file or
// a feed, by its path from the root, which a browser reads against the address the page came from, so a page served
// from this machine or a staging host leads there and not to the live site; an address outside the site as it is; a
// mailbox under the scheme that writes to it. A target with no path leads nowhere, and its reference is empty.
func Reference(target document.Target, format Format) string {
	switch typed := target.(type) {
	case document.Address:
		return typed.URL
	case document.Mail:
		return mailScheme + typed.Address
	case document.Page:
		return Path(typed, format)
	case document.Anchor:
		return anchorPath(typed, format)
	case document.File:
		return FilePath(typed)
	case document.Feed:
		return FeedPath(typed)
	}
	return ""
}

// The ending of a feed's path, which no format's, picture's or day's is, so a feed never shares a page's or a file's
// path
const feedEnding = ".atom"

// FeedPath is where a feed is served, in Atom alone, whatever the format a link names (docs/FOUNDATION.md §5.4,
// Feeds): the blog's beside its list by year, /blog.atom, and a series' in the list by series' folder by the series'
// name, /blog/series/stint.atom, where no post stands, since the check refuses a post slugged as that list; in its
// language's folder, as that language's list is.
func FeedPath(feed document.Feed) string {
	if feed.Series == "" {
		return inLanguage(feed.Translation, blogList+feedEnding)
	}
	return inLanguage(feed.Translation, seriesList+folderEnd+feed.Series+feedEnding)
}

// What parts a section's anchor, or the name of a thing a page's linked data names, from its page's path
const anchorMark = "#"

// anchorPath is where a section of a page is, in a format: its page's path, then the section's anchor; empty where the
// page is served in none.
func anchorPath(anchor document.Anchor, format Format) string {
	path := Path(anchor.Page, format)
	if path == "" {
		return ""
	}
	return path + anchorMark + anchor.Name
}

// FilePath is where a file is served beside its page, whatever the format: a post's picture in the post's own folder,
// by its name, in its language's folder; a project's clip's still, in the project's page's; empty
// for a page of any other kind, which serves none.
func FilePath(file document.File) string {
	switch file.Page.Kind {
	case document.PagePost:
		return inLanguage(file.Page.Translation, fileIn(postPaths(file.Page.Slug), file.Name))
	case document.PageProject:
		return fileIn(projectPaths(file.Page.Slug), file.Name)
	case document.PageNone, document.PageResume, document.PageIndex,
		document.PageBlog, document.PageBlogSeries, document.PageContact, document.PageCV, document.PageNotice:
	}
	return ""
}

// Path is where a page, or a tab of it shown alone, or a filtered view of either, is served in a format, in its
// language's folder where it is translated (docs/FOUNDATION.md §5.4, Translations); empty where it is served in none:
// PageNone, the index in any format but markdown, a filtered view of a kind no filter is read on, or no format.
func Path(page document.Page, format Format) string {
	unfiltered, _ := page.Unfiltered()
	return inLanguage(page.Translation, filtered(ownPath(unfiltered, format), page))
}

// ownPath is where a page is served in a format in the site's own language, as Path has it.
func ownPath(page document.Page, format Format) string {
	switch page.Kind {
	case document.PageNone:
		return ""
	case document.PageResume:
		return resumePaths(page.Tab).inFormat(format)
	case document.PageProject:
		return projectPaths(page.Slug).inFormat(format)
	case document.PageIndex:
		return indexPath(format)
	case document.PagePost:
		return versionPaths(page.Slug, page.Revision).inFormat(format)
	case document.PageBlog:
		return listPaths().inFormat(format)
	case document.PageBlogSeries:
		return paths{chosen: seriesList, files: seriesList}.inFormat(format)
	case document.PageContact:
		return paths{chosen: contactPage, files: contactPage}.inFormat(format)
	case document.PageNotice:
		return noticePaths(page.Slug).inFormat(format)
	case document.PageCV:
		// a PDF in every format, the one the build prints
		return cvPath
	}
	return ""
}

// The keys of the query a filtered view is written in: the blog's list filtered by a tag, /blog?tag=payments
// (docs/FOUNDATION.md §5.4, Series, tags and lists), and the experience tab by a technology,
// /experience?technology=python (DESIGN.md, Position); and the mark that opens a query
const (
	tagKey        = "tag"
	technologyKey = "technology"
	queryStart    = "?"
)

// filterKey is the key of the query a filtered view of a page of a kind is written in: a tab of the résumé's, which
// the experience's alone has; none for a kind no filter is read on. exhaustive holds the switch to every kind.
func filterKey(kind document.PageKind) string {
	switch kind {
	case document.PageBlog:
		return tagKey
	case document.PageResume:
		return technologyKey
	case document.PageNone, document.PageProject, document.PageIndex,
		document.PagePost, document.PageBlogSeries, document.PageContact, document.PageCV, document.PageNotice:
	}
	return ""
}

// listPaths are where the blog's list by year is served, and every filter of it beside it, with its query.
func listPaths() paths {
	return paths{chosen: blogList, files: blogList}
}

// filtered is a page's path in a format with the filter a view of it is filtered by in its query, under its kind's
// key: the path alone where the page is not filtered; none where it has no path in the format, or its kind reads no
// filter.
func filtered(path string, page document.Page) string {
	key := filterKey(page.Kind)
	switch {
	case page.Filter == "":
		return path
	case path == "" || key == "":
		return ""
	}
	return path + queryStart + url.Values{key: {page.Filter}}.Encode()
}

// Filtered are the pages a reader filters, by each path they are served at, in every format, where a request's query
// names a filter.
type Filtered map[string]document.Page

// FilteredOf are pages a reader filters, by their paths.
func FilteredOf(pages []document.Page) Filtered {
	filtered := Filtered{}
	for _, page := range pages {
		for _, format := range Formats() {
			if path := Path(page, format); path != "" {
				filtered[path] = page
			}
		}
	}
	return filtered
}

// Requested is the address a request for a path with a query reaches its page by, as Path writes it: on a page a
// reader filters, its view by the filter its query names, under the key the page's kind reads it by, /blog?tag=go,
// which no page has where the filter matches nothing; every other key, and the query of any other path, passed over,
// as a link's tracking words are. A query that names a filter twice is read with its filters alone, an address Path
// never writes, so it reaches no page.
func (filtered Filtered) Requested(path string, query url.Values) string {
	page, isFiltered := filtered[path]
	if !isFiltered {
		return path
	}
	key := filterKey(page.Kind)
	filters, isNamed := query[key]
	if !isNamed {
		return path
	}
	return path + queryStart + url.Values{key: filters}.Encode()
}

// NumberPath is where a post's number reaches it in a language (D26), which answers by sending the reader on to the
// post's own address there: in the blog's folder, as its slug is, since a slug is never digits alone.
func NumberPath(translation string, number int) string {
	return inLanguage(translation, blogFolder+strconv.Itoa(number))
}

// The slash every path opens with, which a name a terminal writes for a path leaves out
const pathStart = "/"

// TerminalName is the name a path reaches its page by in a terminal, which has no root to begin a path at (D26): an SSH
// user name and the TUI's :e write blog/12 for /blog/12.
//
//wrapper:names the address a terminal reads, which an SSH user name and :e both write, once beside the paths
func TerminalName(path string) string {
	return strings.TrimPrefix(path, pathStart)
}

// BlogFolders are the blog's folder in the site's own language, then in each it is translated into, where the site
// answers for every post by its slug and by its number, sending a number on to its slug.
func (site Site) BlogFolders() []string {
	folders := []string{blogFolder}
	for _, translation := range site.translations {
		folders = append(folders, inLanguage(translation, blogFolder))
	}
	return folders
}

// BlogNamed is the language whose blog a name a terminal writes is, by its tag, none for the site's own, and whether it
// is a blog's: its list's, with a query or none, as blog?tag=go is, or one in its folder, as blog/99 is, whether or not
// a page goes by it, in the site's own language or in the folder of one the site is translated into, as ru/blog is.
func (site Site) BlogNamed(name string) (string, bool) {
	translation, rest := site.LanguageFolderOf(pathStart + name)
	path, _, _ := strings.Cut(rest, queryStart)
	if path != blogList && !strings.HasPrefix(path, blogFolder) {
		return document.Untranslated, false
	}
	return translation, true
}

// postPaths are where a post is served: in the blog's folder by its slug, its files under the same name. A post has
// no tabs.
func postPaths(slug string) paths {
	path := blogFolder + slug
	return paths{chosen: path, files: path}
}

// versionPaths are where a version of a post is served: the current at the post's own paths, an older one in the post's
// folder by its revision's name, a day, YYYY-MM-DD, its files under the same name (docs/FOUNDATION.md §5.4, Revisions).
// The folder holds the post's pictures too, each by a name that ends in its type's ending, which no day and no format's
// ending is, so a version and a picture never share a path.
func versionPaths(slug, revision string) paths {
	if revision == "" {
		return postPaths(slug)
	}
	path := fileIn(postPaths(slug), revision)
	return paths{chosen: path, files: path}
}

// paths are where a page is served: its own address, where the reader's request chooses the format, and the name
// its files are written under, before each format's ending.
type paths struct {
	chosen string
	files  string
}

// fileIn is where a file beside a page is served: in the page's own folder, by its name.
func fileIn(served paths, name string) string {
	return served.chosen + folderEnd + name
}

// resumePaths are where the résumé is served: whole at the site's root, its files under the name an index takes; a
// tab of it at the root, by its name.
func resumePaths(tab string) paths {
	if tab == "" {
		return paths{chosen: resumeRoot, files: resumeFile}
	}
	return paths{chosen: resumeRoot + tab, files: resumeRoot + tab}
}

// noticePaths are where a notice is served: at the site's root by its name, as /privacy, which the site's check holds
// clear of every other page's address, of the files a crawler asks for and of each language's folder.
func noticePaths(name string) paths {
	path := pathStart + name
	return paths{chosen: path, files: path}
}

// projectPaths are where a project's page is served: in the projects' folder by its slug.
func projectPaths(slug string) paths {
	path := projectFolder + slug
	return paths{chosen: path, files: path}
}

// inFormat is the path a page is served at in a format.
func (served paths) inFormat(format Format) string {
	switch format {
	case FormatMarkdown:
		return served.files + markdownEnding
	case FormatManual:
		return served.files + manualEnding
	case FormatChosen:
		return served.chosen
	}
	return ""
}

// indexPath is where the index is served: in markdown alone, which llms.txt is.
func indexPath(format Format) string {
	switch format {
	case FormatMarkdown:
		return indexFile
	case FormatManual, FormatChosen:
	}
	return ""
}

// PicturePath is where a picture of the site is served, from the site's root; the zero picture has none.
func PicturePath(picture Picture) string {
	switch picture {
	case PictureDrawing:
		return drawingFile
	case PictureHomeScreen:
		return homeScreenFile
	case PictureAskedByName:
		return askedByNameFile
	}
	return ""
}

// The CV's file, by the name a link to it reads as (DESIGN.md, cv.pdf), and where it is served: at one address,
// whatever it shows, since a hirer keeps and passes it on by its address
const (
	CVName = "cv.pdf"
	cvPath = pathStart + CVName
)

// The folder the cards stand in, from the site's root, which no page's path opens with: a tab of the résumé stands at
// the root by its name alone, and a language's folder is named by two or three letters
const cardsFolder = "/cards/"

// CardPath is where a page's card is served, by the name of its file, which changes with what the card shows.
func CardPath(name string) string {
	return cardsFolder + name
}

// CardAddress is where a page's card is served, written whole, as a link's preview is told it.
func (site Site) CardAddress(name string) string {
	return site.base + CardPath(name)
}

// CrawlerFiles are the files a crawler asks for by name.
func CrawlerFiles() []CrawlerFile {
	return []CrawlerFile{CrawlerRules, CrawlerSitemap}
}

// CrawlerPath is where a file a crawler asks for by name is served, from the site's root; the zero file has none.
func CrawlerPath(file CrawlerFile) string {
	switch file {
	case CrawlerRules:
		return rulesFile
	case CrawlerSitemap:
		return sitemapFile
	}
	return ""
}

// CrawlerAddress is where a file a crawler asks for by name is served, written whole, as robots.txt names the sitemap;
// empty for the zero file.
func (site Site) CrawlerAddress(file CrawlerFile) string {
	path := CrawlerPath(file)
	if path == "" {
		return ""
	}
	return site.base + path
}

// What ends the name of the file at the site's root that holds the IndexNow key, after the key (indexnow.org)
const keyFileEnding = ".txt"

// KeyPath is where the file holding the IndexNow key the site is known by is served, from the site's root.
func KeyPath(key string) string {
	return pathStart + key + keyFileEnding
}

// KeyAddress is where the file holding the IndexNow key the site is known by is served, written whole, as IndexNow is
// told it.
func (site Site) KeyAddress(key string) string {
	return site.base + KeyPath(key)
}

// Host is the site's own name: the host of its base address.
func (site Site) Host() string {
	return site.host
}
