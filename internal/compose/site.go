package compose

import (
	"maps"
	"slices"
	"time"

	"github.com/yuin/goldmark/ast"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/routes"
)

// Site is every page a snapshot's site serves an audience, composed once, so a post's links read the pages its hosts
// draw, in every language, and until when it holds.
type Site struct {
	// Index is the list of the site's pages an agent reads first
	Index document.Document
	// Pages are the résumé and each project's page that has one, each with its record
	Pages []Composed
	// Contact is the page of the form that writes to the author, which no tab or record goes with
	Contact Headed[document.HeadContact]
	// ProjectFiles are the files served beside a project's page: each clip's still
	ProjectFiles []ProjectFile
	// Own is the blog in the site's own language, English
	Own Blog
	// Translations are the blog in each other language the site has words for, in their tags' order
	Translations []Blog
	// Until is when the site changes as the next post that comes later comes out, in any language, which a host keeps
	// what it drew until; the zero time where none comes later, so the site holds as long as its snapshot
	Until time.Time
	// Addresses write the site's addresses whole, from where its profile says it is served
	Addresses routes.Site
	// paths are the pages served, and the feeds, in every language, by the path a link inside the site reaches each by
	paths map[string]document.Target
	// served are the documents of every page the site serves, in every language, each tab and older version among them
	served []document.Document
}

// Blog is the blog in one language, its pages in its words with the frame round them, and the notices in that
// language, which the same frame stands round.
type Blog struct {
	// Notices are the notices in the blog's language, in their names' order, which no tab or record goes with
	Notices []Headed[document.HeadNotice]
	// Lists are the blog's list by year and by series
	Lists []Headed[document.HeadList]
	// Filtered are the blog's list by year filtered by each tag its head names: views of the list, which a reader opens
	// from its head and no index lists
	Filtered []Headed[document.HeadList]
	// Posts are the posts the blog serves, in the snapshot's order, each with its record, each link inside the site read
	// into its page
	Posts []ComposedPost
	// Versions are the older versions of the posts the blog serves, each a page of its own, which no list names and no
	// search engine indexes, in the posts' order and each post's newest first
	Versions []Headed[document.HeadPost]
	// Pictures are the pictures of the posts the blog serves, each at its file beside its post, in no order
	Pictures []PostPicture
	// Feeds are the blog's feeds, its own and then each series', each holding its newest posts the lists name; none
	// where the lists name none
	Feeds []Feed
	// Frame is what a face lays round the pages in the blog's language, the pages :e opens among it
	Frame Frame
	// served are the documents of every page the blog serves, each older version of a post too
	served []document.Document
	// postsServed are the posts the blog serves as the content holds them, whose links Check reads
	postsServed []content.Post
	// listsChanged is when the lists' text last changed, as the latest current version among the posts they name came
	// out; the zero time where they name none
	listsChanged time.Time
}

// SiteOf composes a snapshot's site, as Prepare read it, as an audience reads it: its pages and each blog's but their
// posts first, then the posts and their older versions, whose links lead among them all.
func SiteOf(prepared *Prepared, audience Audience) Site {
	snapshot := prepared.snapshot
	own, translations := blogsOf(snapshot, audience)
	edited := editedPages(snapshot, append([]blog{own}, translations...))
	site := Site{
		Index: indexOf(snapshot, own, translations), Pages: pagesOf(snapshot, own), Contact: contactPageOf(snapshot.Profile, own.words),
		ProjectFiles: projectFilesOf(snapshot.Profile.Projects.List),
		Own:          blogPagesOf(snapshot, snapshot.Own, own, edited, prepared.codes), Translations: nil,
		Until:     audience.nextChange(allPosts(snapshot)),
		Addresses: routes.New(snapshot.Profile.Site.BaseURL, snapshot.Profile.Site.TagAuthority, snapshot.TranslatedInto()),
		paths:     map[string]document.Target{}, served: nil,
	}
	// blogsOf reads a blog of each translation, in the snapshot's order
	for index, edition := range snapshot.Translations {
		site.Translations = append(site.Translations, blogPagesOf(snapshot, edition, translations[index], edited, prepared.codes))
	}
	composing := []blogComposing{{composed: &site.Own, read: own}}
	for index, read := range translations {
		composing = append(composing, blogComposing{composed: &site.Translations[index], read: read})
	}
	site.served = site.ownPages()
	heads := headsOf(site.served)
	for _, blog := range composing {
		heads = slices.Concat(heads, headsOf(DocumentsOf(blog.composed.Notices)), headsOf(blog.composed.lists()), postHeads(blog.read))
		maps.Copy(site.paths, feedsAt(blog.read.feeds))
	}
	maps.Copy(site.paths, pagesAt(heads))
	for _, blog := range composing {
		blog.composed.composePosts(prepared, blog.read, site.paths)
		site.served = append(site.served, blog.composed.served...)
	}
	return site
}

// blogComposing is a blog of the site being composed, and what it is read from.
type blogComposing struct {
	composed *Blog
	read     blog
}

// Blogs are the blog in every language, English first.
func (site Site) Blogs() []Blog {
	return append([]Blog{site.Own}, site.Translations...)
}

// Served are the documents of every page the site serves, in every language, each tab and older version among them.
func (site Site) Served() []document.Document {
	return site.served
}

// Filterable are the pages a reader filters, whether or not a filter matches anything: the blog's list by year in every
// language, by a tag, and each tab that has a view, by what its views are filtered by.
func (site Site) Filterable() []document.Page {
	pages := []document.Page{}
	for _, blog := range site.Blogs() {
		pages = append(pages, document.PageOf(document.PageBlog).InLanguage(blog.Frame.Words.Translation()))
	}
	for _, composed := range site.Pages {
		for _, view := range composed.Views {
			tab, _ := view.Head.Page.Unfiltered()
			pages = append(pages, tab)
		}
	}
	return pages
}

// Frames are the frame of every language, by the translation its pages are in, document.Untranslated the site's own.
func (site Site) Frames() map[string]Frame {
	frames := make(map[string]Frame, len(site.Translations)+1)
	for _, blog := range site.Blogs() {
		frames[blog.Frame.Words.Translation()] = blog.Frame
	}
	return frames
}

// blogPagesOf is a blog as a snapshot reads it in the language of an edition, but its posts: the edition's notices, its
// lists, filtered or not, its posts' pictures and its frame, with the pages :e opens in every language and its form
// leading to the privacy notice among the notices.
func blogPagesOf(snapshot *content.Snapshot, edition content.Edition, read blog, edited []OpenedPage, codes map[ast.Node]document.CodeBlock) Blog {
	notices := noticePagesOf(edition, codes)
	return Blog{
		Notices: notices, Lists: blogLists(read), Filtered: filteredLists(read), Posts: nil, Versions: nil, Pictures: picturesOf(read), Feeds: nil,
		Frame: frameOf(snapshot, read, edited, privacyLinkOf(notices)), served: nil, postsServed: read.served,
		listsChanged: latestVersionOut(read.listed),
	}
}

// Served are the documents of every page the blog serves, its notices, its lists, filtered or not, its posts and each
// older version of them, for a face that draws them all, as the TUI does.
func (composed Blog) Served() []document.Document {
	return composed.served
}

// composePosts composes a blog's posts, their feeds and older versions, their links read among paths.
func (composed *Blog) composePosts(prepared *Prepared, read blog, paths map[string]document.Target) {
	composed.Posts = composedPosts(prepared, read, paths)
	composed.Feeds = read.withPosts(composed.Posts)
	composed.Versions = olderDocuments(prepared, read, paths)
	composed.served = slices.Concat(DocumentsOf(composed.Notices), composed.lists(), DocumentsOf(composed.Posts), DocumentsOf(composed.Versions))
}

// ViewsOf are the views of composed pages' tabs, filtered by a word, in their order, for a face that filters a tab
// in place.
func ViewsOf(pages []Composed) []document.Document {
	views := []document.Document{}
	for _, page := range pages {
		views = append(views, page.Views...)
	}
	return views
}

// Drawn is a page the way a face that draws no record reads it: its document.
type Drawn interface {
	Drawn() document.Document
}

// Headed is a document and what its head holds of the kind a face that draws that kind is handed beside it, which
// asserts nothing: the producer knows the kind it made.
type Headed[Kind document.HeadKind] struct {
	Document document.Document
	Kind     Kind
}

// Drawn is the document of a headed one.
func (headed Headed[Kind]) Drawn() document.Document {
	return headed.Document
}

// Drawn is the document of a composed page.
func (composed Composed) Drawn() document.Document {
	return composed.Document
}

// ComposedPost is a post as compose makes it: its page and record, and the kind its head holds, which a face that
// draws a post is handed beside its document.
type ComposedPost struct {
	Composed
	Post document.HeadPost
}

// DocumentsOf are the documents of pages, in their order, for a face that draws no record.
func DocumentsOf[Page Drawn](pages []Page) []document.Document {
	documents := make([]document.Document, 0, len(pages))
	for _, page := range pages {
		documents = append(documents, page.Drawn())
	}
	return documents
}

// ownPages are the documents of the index, the résumé and each project's page, with each tab of the résumé alone and
// each view of a tab, and the contact page.
func (site Site) ownPages() []document.Document {
	pages := []document.Document{site.Index}
	for _, page := range site.Pages {
		pages = append(append(pages, page.PageAndTabs()...), page.Views...)
	}
	return append(pages, site.Contact.Document)
}

// lists are the blog's lists, filtered or not.
//
//wrapper:names the pages of a blog that are its list, which the addresses and the posts' places read together
func (composed Blog) lists() []document.Document {
	return DocumentsOf(slices.Concat(composed.Lists, composed.Filtered))
}

// pagesAt are the pages of heads by the path a link inside the site reaches each by, where the reader chooses its
// format; a page served in none, as the index, has none.
func pagesAt(heads []document.Head) map[string]document.Target {
	pages := make(map[string]document.Target, len(heads))
	for _, head := range heads {
		if path := routes.Path(head.Page, routes.FormatChosen); path != "" {
			pages[path] = head.Page
		}
	}
	return pages
}

// headsOf are the heads of documents, in their order.
func headsOf(documents []document.Document) []document.Head {
	heads := make([]document.Head, 0, len(documents))
	for _, composed := range documents {
		heads = append(heads, composed.Head)
	}
	return heads
}
