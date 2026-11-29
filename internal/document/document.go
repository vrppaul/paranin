// Package document is the model every face draws (docs/ARCHITECTURE.md, ADR-0003): a document is a head and its
// blocks, and text inside a block is a tree of spans. Blocks and spans are closed sets, so a face that switches
// over every kind, as gochecksumtype holds it to, draws every kind there is. The model knows no content and no
// face: compose fills it, and each face decides how each kind looks. What a face reads off a document by the model's
// own terms is read here once: its plain text, its phrases, the brief a résumé opens with (brief.go), the document as
// a reader of the finished work sees it, with no fact or point that is only a gap still to fill (written.go), a link to
// a mailbox, its mailbox and its host (target.go), and a repository's host, owner and name.
package document

import (
	"net/url"
	"slices"
	"strings"
)

// Document is one page as every face draws it.
type Document struct {
	Head   Head
	Blocks []Block
}

// Head is what a face shows first: the page the document is, a post's number, the language it is written in, its
// title, a subtitle and the place beside it, a post's tags, a lead, the day a post came out, and what gets a project
// and tells about it, which every face shows; where a post stands in the blog; the page's description and the feeds
// that follow it; and, for a face that has a use for it, a greeting before the title. The ways to reach the author
// are facts of their own kind, which a face places where it chooses.
type Head struct {
	Page Page
	// Number is a post's number, which blog/<number> reaches as its slug does (D26); 0 on any other page
	Number int
	// Language is a tag of BCP 47, as HTML's lang and Typst's text take it: "en"
	Language string
	// Greeting is what a face may say to the reader before the author's name, in the site's words; none on a page
	// that greets nobody
	Greeting string
	Title    []Span
	// Subtitle is what stands beside the title: the author's title on the résumé, a project's tagline on its page,
	// the filter in the site's words on a filtered list
	Subtitle []Span
	// Place is where the author is, on the résumé; none on any other page
	Place *Location
	// Filters are the tags a post's head and the blog's list's offer to filter the list by; none on any other page
	Filters []Filter
	Lead    []Span
	// Version is the version of a post its reader reads; none on any other page
	Version Version
	// Project is what gets a project and what tells about it; none on any page but a project's
	Project *Project
	// Post is where a post stands in the blog and where it is discussed; none on any other page
	Post *PostPlace
	// Description is what the page is about, for its metadata: a search engine's snippet, a link's preview where
	// it is shared. A face writes it as plain text; none where no browser reads the page (the index) or the content
	// gives none
	Description []Span
	// Feeds are the feeds that follow a page of the blog, each a link to a Feed by its title: a series' first, on a
	// page that shows the series, then the blog's, which the résumé names too; none on any other page, or where no
	// feed holds a post
	Feeds []Link
	// Languages are the languages a post's Switch offers, the one read and each the lists name it in; none for one alone
	Languages []Language
	// Latest are the blog's latest posts the résumé's first screen ends with; none on any other page, or where no post
	// is out
	Latest *LatestPosts
}

// Location is where the author is (DESIGN.md, Pages): the city they are based in, in the site's words, and where they
// work from, none where the profile says nowhere. Each face joins its parts with its own mark.
type Location struct {
	BasedIn   string
	WorksFrom string
}

// Parts are the words a location says, in their order: where the author is based, then where they work from; none of
// no location, or of a part it leaves empty.
func (location *Location) Parts() []string {
	if location == nil {
		return nil
	}
	return slices.DeleteFunc([]string{location.BasedIn, location.WorksFrom}, func(part string) bool { return part == "" })
}

// LatestPosts are the blog's name, the way to its list and its newest posts: a hint a text face leaves out.
type LatestPosts struct {
	Title []Span
	All   Link
	Posts []LatestPost
}

// Listed are the latest posts as the blog's list names them, for a face that draws them as its tiles.
func (latest LatestPosts) Listed() []ListedPost {
	listed := make([]ListedPost, 0, len(latest.Posts))
	for _, post := range latest.Posts {
		listed = append(listed, ListedPost{Readiness: post.Out, PostTile: post.PostTile})
	}
	return listed
}

// Previewed is whether a link's preview shows the page, its address and its card (DESIGN.md, Social cards): every page
// with an address of its own but a draft, which only its author reads.
func (head Head) Previewed() bool {
	_, draft := head.Version.(VersionDraft)
	return head.Page.OwnAddress() && !draft
}

// CardPage is the page whose card a page of a head shows (DESIGN.md, Social cards): its own, a tab its page's; none,
// the page of no kind, on a page no preview shows, an older version, a filtered list, a draft.
func (head Head) CardPage() Page {
	if !head.Previewed() {
		return PageOf(PageNone)
	}
	whole, _ := head.Page.Whole()
	return whole
}

// OwnsCard is whether the page of a head has a card of its own, which a preview shows: a tab shows its page's.
func (head Head) OwnsCard() bool {
	return head.Previewed() && head.CardPage() == head.Page
}

// Indexed is whether a search engine may index the page, which then names the address it is known by (docs/SEO.md,
// What is indexed): every page a preview shows, a post only where the blog's lists name it. Not indexed: the index, a
// filtered list, a view of the list, and an older version of a post, which a newer stands over, neither with an
// address of its own (docs/FOUNDATION.md §5.4); an unlisted post, which its author hands to whom they choose; and a
// draft its author reads. A page not indexed names no address it is known by, since a search engine reads noindex
// beside one as two signs that disagree.
func (head Head) Indexed() bool {
	return head.Previewed() && (head.Post == nil || head.Post.Listed)
}

// Language is a language a post is read in (DESIGN.md, Switch): its tag, which every face names it by, its locale, the
// post's page in it, and whether it is the language read.
type Language struct {
	Tag string
	// Locale is the locale Open Graph marks a page in it in, language_TERRITORY
	Locale string
	Page   Page
	Read   bool
}

// Spans are a language as a face with no Switch writes it: the one read strong, each other a link to the post in it.
func (language Language) Spans() []Span {
	name := []Span{Text{Text: language.Tag}}
	if language.Read {
		return []Span{Strong{Spans: name}}
	}
	return []Span{Link{Target: language.Page, Spans: name}}
}

// Fact is a label and its value: a fact of the résumé, a way to reach its author, a detail of a project.
type Fact struct {
	Label string
	Value []Span
}

// Command is the command a fact's value is, where it is code alone: a command a reader types or copies whole, as a
// project's install line or the ssh way to reach the author; none where the value holds more than the code.
func (fact Fact) Command() (string, bool) {
	if len(fact.Value) != 1 {
		return "", false
	}
	code, isCode := fact.Value[0].(Code)
	return code.Text, isCode
}

// CommandFact is a command under a label, as a face that lists a command among facts writes it: its value code alone.
func CommandFact(label, command string) Fact {
	return Fact{Label: label, Value: []Span{Code{Text: command}}}
}

// Repository is where a project's code lives: the site's word that names it, and its address.
type Repository struct {
	Label   string
	Address Address
}

// RepositoryPathMark is the mark between the parts of a repository's address, its host, its owner and its name, which
// a face draws between them
const RepositoryPathMark = "/"

// Parts are a repository's address as a forge names it: its host; its owner, every part of its path but the last; and
// its name, the last; not parted where its path names no owner and name, or it reads as no address.
func (repository Repository) Parts() (host, owner, name string, parted bool) {
	parsed, err := url.Parse(repository.Address.URL)
	if err != nil {
		return "", "", "", false
	}
	path := strings.Trim(parsed.Path, RepositoryPathMark)
	owner, name, parted = cutLast(path, RepositoryPathMark)
	return parsed.Host, owner, name, parted
}

// Facts are the repository as a face lists it among facts: its label, and its address as a link reading as it is
// written; none where there is no repository.
func (repository *Repository) Facts() []Fact {
	if repository == nil {
		return nil
	}
	return []Fact{{Label: repository.Label, Value: []Span{Link{Target: repository.Address, Spans: []Span{Text{Text: repository.Address.URL}}}}}}
}
