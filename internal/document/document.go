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

// Location is where the author is (DESIGN.md, Pages): the city they are based in, as the profile names it, and where
// they work from, none where the profile says nowhere. Each face joins its parts with its own mark.
type Location struct {
	City      string
	WorksFrom string
}

// Parts are a location's facts, in their order: the city, then where the author works from; none of no location, or
// of a part it leaves empty.
func (location *Location) Parts() []string {
	if location == nil {
		return nil
	}
	return nonEmpty(location.City, location.WorksFrom)
}

// Said are a location's parts as a face words them: the city by the face's phrase for where the author is based, then
// where they work from; none of no location, or of a part it leaves empty.
func (location *Location) Said(basedIn func(city string) string) []string {
	if location == nil {
		return nil
	}
	return nonEmpty(basedIn(location.City), location.WorksFrom)
}

// nonEmpty are parts in their order, but those left empty.
//
//wrapper:names what a location says of its parts, its facts and its words alike
func nonEmpty(parts ...string) []string {
	return slices.DeleteFunc(parts, func(part string) bool { return part == "" })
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
	owner, name, parted = strings.CutLast(path, RepositoryPathMark)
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
