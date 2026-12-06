package compose

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/yuin/goldmark/ast"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/routes"
)

// How a clash of addresses is written: the address, then the title of each page that takes it, with the words under
// it; one clash a line
const (
	clashFormat   = "%s is the address of more than one page: %s"
	titleJoint    = " and "
	subtitleJoint = " — "
	clashJoint    = "\n"
)

// What is said of a post's link inside the site that leads nowhere: to a post that comes out after the post linking
// it, by its path and the moment it comes out, as front matter writes it; to no page the site serves, by its path; to
// a section of a page that has none, by the anchor and the path; or to none of its sections, widgets and diagrams,
// naming the anchors it has
const (
	laterProblem      = "%q leads to a post that comes out only at %s, after the post linking it"
	noPageProblem     = "%q leads to no page the site serves: a link inside it is a page's path from the root, as /blog/<slug>"
	noSectionsProblem = "%q names a section of %q, which has none: link to the page alone"
	noSectionProblem  = "%q names no section, widget, diagram, chart, card or comparison of %q, whose anchors are %s"
	anchorJoint       = ", "
)

// Sites are two of the sites a check composes of a snapshot for the public, kept so no one composes them again: the
// site at the moment the check reads from, and the site once the last post dated later than then is out. No post
// leaves the site as time passes, so the second holds every page the public reads from that moment on.
type Sites struct {
	At      Site
	Settled Site
}

// Check holds a snapshot, as Prepare read it, to what only its whole site knows, in every language, at each moment from
// now on it changes: no two pages at one address, and no link inside it to nowhere, a draft's as its author reads the
// site once every post that comes later is out. It hands back the public's site now and once settled.
func Check(prepared *Prepared, now time.Time) (Sites, error) {
	public := Audience{At: now, Drafts: false}
	posts := allPosts(prepared.snapshot)
	changes, later := public.changes(posts), laterPosts(posts, public)
	faults := content.Faults{}
	publicSites := make([]Site, 0, len(changes))
	for _, moment := range changes {
		site := SiteOf(prepared, Audience{At: moment, Drafts: false})
		reached := destinationsOf(site, later)
		for _, blog := range site.Blogs() {
			faults = append(faults, reached.linksLeadingNowhere(blog.postsServed)...)
		}
		publicSites = append(publicSites, site)
	}
	// the author's site once every post that comes later is out holds the most pages
	authorsSite := SiteOf(prepared, Audience{At: changes[len(changes)-1], Drafts: true})
	heads, authorReaches := headsOf(authorsSite.served), destinationsOf(authorsSite, later)
	for _, blog := range authorsSite.Blogs() {
		drafts := slices.DeleteFunc(slices.Clone(blog.postsServed), func(post content.Post) bool { return post.Status != content.StatusDraft })
		faults = append(faults, authorReaches.linksLeadingNowhere(drafts)...)
	}
	var linkFaults error
	if len(faults) > 0 {
		slices.SortFunc(faults, byPlace)
		linkFaults = slices.Compact(faults)
	}
	checked := Sites{At: publicSites[0], Settled: publicSites[len(publicSites)-1]}
	return checked, errors.Join(sharedAddresses(heads, rootFilesOf(prepared.snapshot)), linkFaults)
}

// rootFilesOf are the addresses at the site's root that no page has: the files a crawler asks for by name, and the
// folder of each language the site is translated into, which sends its reader on to its blog.
func rootFilesOf(snapshot *content.Snapshot) []string {
	files := []string{}
	for _, file := range routes.CrawlerFiles() {
		files = append(files, routes.CrawlerPath(file))
	}
	for _, translation := range snapshot.TranslatedInto() {
		files = append(files, routes.LanguageFolder(translation))
	}
	return files
}

// AddressClash is an address more than one page of the site takes, in any format, as routes writes it, and the title
// of each of those pages.
type AddressClash struct {
	Path   string
	Titles []string
}

// AddressClashes are the addresses more than one page of a snapshot takes, in their order: content a release refuses
// as it refuses any fault, since the host would serve one page and hide the other.
type AddressClashes []AddressClash

func (clashes AddressClashes) Error() string {
	lines := make([]string, 0, len(clashes))
	for _, clash := range clashes {
		titles := make([]string, 0, len(clash.Titles))
		for _, title := range clash.Titles {
			titles = append(titles, strconv.Quote(title))
		}
		lines = append(lines, fmt.Sprintf(clashFormat, clash.Path, strings.Join(titles, titleJoint)))
	}
	return strings.Join(lines, clashJoint)
}

// sharedAddresses are the addresses more than one of the served pages' heads takes, or one of them and a file at the
// site's root, named by its path, as AddressClashes; none where every page has addresses of its own. It reads them
// through the addresses routes writes, so a tab of the résumé titled as the blog, a post slugged as its list by series,
// or a notice named as robots.txt or a language's folder, is found as any other clash.
func sharedAddresses(heads []document.Head, rootFiles []string) error {
	titlesAt := map[string][]string{}
	for _, file := range rootFiles {
		titlesAt[file] = []string{file}
	}
	for _, head := range heads {
		title := clashTitle(head)
		for _, path := range addressesOf(head.Page) {
			titlesAt[path] = append(titlesAt[path], title)
		}
	}
	clashes := AddressClashes{}
	for _, path := range slices.Sorted(maps.Keys(titlesAt)) {
		if titles := titlesAt[path]; len(titles) > 1 {
			clashes = append(clashes, AddressClash{Path: path, Titles: titles})
		}
	}
	if len(clashes) == 0 {
		return nil
	}
	return clashes
}

// clashTitle is how a clash names a page: its title, then the words under it where it has any, which tell two views of
// one tab apart, as Experience — Go and Experience — GO!.
func clashTitle(head document.Head) string {
	title := document.PlainText(head.Title)
	subtitle := head.Subtitle()
	if len(subtitle) == 0 {
		return title
	}
	return title + subtitleJoint + document.PlainText(subtitle)
}

// addressesOf are the paths a page is served at, one for each format it is served in.
func addressesOf(page document.Page) []string {
	paths := []string{}
	for _, format := range routes.Formats() {
		if path := routes.Path(page, format); path != "" {
			paths = append(paths, path)
		}
	}
	return paths
}

// destinations are where a site's links inside it may lead: the pages it serves and its feeds by their paths, the
// anchors of each page's sections, and the posts that come later by their paths, each by the moment it comes out.
type destinations struct {
	paths   map[string]document.Target
	anchors map[document.Page][]string
	later   map[string]content.Moment
}

// destinationsOf are where a site's links may lead, in every language, beside the posts that come later.
func destinationsOf(site Site, later map[string]content.Moment) destinations {
	return destinations{paths: site.paths, anchors: anchorsOf(site.served), later: later}
}

// laterPosts are the posts that come later than an audience's moment, by the path each is served at once out, each by
// the moment it comes out.
func laterPosts(posts []content.Post, audience Audience) map[string]content.Moment {
	later := map[string]content.Moment{}
	for _, post := range posts {
		if audience.comesLater(post) {
			later[routes.Path(postPage(post), routes.FormatChosen)] = post.Published
		}
	}
	return later
}

// linksLeadingNowhere are the faults of posts' links inside the site, and their revisions', in no order.
func (reached destinations) linksLeadingNowhere(posts []content.Post) content.Faults {
	faults := content.Faults{}
	for _, post := range posts {
		for _, version := range append([]content.Revision{post.Current()}, post.Revisions...) {
			faults = append(faults, reached.faultsOf(version.SiteLinks)...)
		}
	}
	return faults
}

// faultsOf are the faults of links inside the site, those that lead nowhere, in no order.
func (reached destinations) faultsOf(links map[*ast.Link]content.WrittenLink) content.Faults {
	faults := content.Faults{}
	for _, written := range links {
		if broken, nowhere := reached.leadsNowhere(written.Link); nowhere {
			faults = append(faults, content.Fault{File: written.File, Field: "", Line: written.Line, Kind: broken.kind, Problem: broken.problem})
		}
	}
	return faults
}

// leadsNowhere is what is wrong with a link inside the site, where it leads to a post not out yet, to no page served
// or to no section of one.
func (reached destinations) leadsNowhere(link content.SiteLink) (brokenLink, bool) {
	target, found := reached.paths[link.Path]
	// a feed has no sections, and no page's are taken
	page, _ := target.(document.Page)
	taken := reached.anchors[page]
	comes, isLater := reached.later[link.Path]
	switch {
	case !found && isLater:
		return brokenLink{kind: content.FaultLaterPost, problem: fmt.Sprintf(laterProblem, link.Path, comes.Written())}, true
	case !found:
		return brokenLink{kind: content.FaultNoPage, problem: fmt.Sprintf(noPageProblem, link.Path)}, true
	case link.Anchor == "" || slices.Contains(taken, link.Anchor):
		return brokenLink{kind: "", problem: ""}, false
	case len(taken) == 0:
		return brokenLink{kind: content.FaultNoSection, problem: fmt.Sprintf(noSectionsProblem, link.Anchor, link.Path)}, true
	}
	return brokenLink{kind: content.FaultNoSection, problem: fmt.Sprintf(noSectionProblem, link.Anchor, link.Path, strings.Join(taken, anchorJoint))}, true
}

// brokenLink is what is wrong with a link inside the site: its kind of fault, and the words that tell the author.
type brokenLink struct {
	kind    content.FaultKind
	problem string
}

// byPlace orders faults by their files, then their lines, then their words, as a reader goes through them.
func byPlace(first, second content.Fault) int {
	return cmp.Or(cmp.Compare(first.File, second.File), cmp.Compare(first.Line, second.Line), cmp.Compare(first.Problem, second.Problem))
}

// anchorsOf are the anchors of each document's sections, widgets and diagrams, in reading order, by its page.
func anchorsOf(documents []document.Document) map[document.Page][]string {
	anchors := make(map[document.Page][]string, len(documents))
	for _, composed := range documents {
		anchors[composed.Head.Page] = anchorsAmong(composed.Blocks)
	}
	return anchors
}

// anchorsAmong are the anchors among blocks a link may name, in reading order: each section's that has one, followed
// by those inside it, and each widget's, diagram's, chart's, card's and comparison's.
func anchorsAmong(blocks []document.Block) []string {
	anchors := []string{}
	for _, block := range blocks {
		switch typed := block.(type) {
		case document.Section:
			if typed.Name != "" {
				anchors = append(anchors, typed.Name)
			}
			anchors = append(anchors, anchorsAmong(typed.Blocks)...)
		case document.Widget:
			anchors = append(anchors, typed.Live.Name)
		case document.Diagram:
			anchors = append(anchors, typed.Live.Name)
		case document.Chart:
			anchors = append(anchors, typed.Live.Name)
		case document.Card:
			anchors = append(anchors, typed.Live.Name)
		case document.Compare:
			anchors = append(anchors, typed.Live.Name)
		case document.Reference:
			anchors = append(anchors, anchorsAmong(typed.Blocks())...)
		case document.Paragraph, document.Table, document.CodeBlock, document.List, document.Quote, document.Pause, document.Figure,
			document.Facts, document.Experience, document.Points, document.Side, document.Clip, document.ProjectList,
			document.Contents, document.Posts:
			// a widget, a diagram, a chart, a card and a comparison stand as blocks of the post's own, never inside a
			// quote or a list's item, and no other block takes an anchor
		}
	}
	return anchors
}
