package content

import (
	"cmp"
	"errors"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"go.yaml.in/yaml/v3"

	"github.com/vrppaul/paranin/internal/words"
)

// The folder of the posts, a folder for each named by its slug, and what a post's folder holds: its text in English,
// the original (D12), and in each language it is translated into, each named post.<language>.md (textFile); its
// revisions, older versions of its text in each; and the folder of widgets it never holds, since a widget's code lives
// in web/src/widgets, where a post names it (docs/FOUNDATION.md §5.4)
const (
	postsFolder     = "posts"
	postFilePrefix  = "post."
	markdownEnding  = ".md"
	englishPostFile = postFilePrefix + words.English + markdownEnding
	revisionsFolder = "revisions"
	widgetsFolder   = "widgets"
)

// textFile is the name of a post's text in a language, by its tag, in the post's folder.
func textFile(language string) string {
	return postFilePrefix + language + markdownEnding
}

// textPath is where the text of the post of a slug is written in the content folder, in the language it is translated
// into, the original where it names none.
func textPath(slug, translation string) string {
	return path.Join(postsFolder, slug, textFile(fileLanguage(translation)))
}

// The fields of a post's front matter that `paranin revise` reads and writes by their names
const (
	publishedField = "published"
	updatedField   = "updated"
)

// Post is an article of the blog in one language: its slug, its folder's name; what its front matter says; its body.
type Post struct {
	Slug string `yaml:"-"`
	// Translation is the language its file's name gives a translation, as ru; none for the original, in English
	Translation string `yaml:"-"`
	// ID is the post's number, which blog/<number> reaches as its slug does: given once, never changed (D26)
	ID    int    `yaml:"id"`
	Title string `yaml:"title"`
	// Description is the post's lead, and its page's description
	Description string `yaml:"description"`
	Status      Status `yaml:"status"`
	// Published is when the post comes out, which a draft may leave out
	Published Moment `yaml:"published"`
	// Updated is the day the post was last changed, which a post may leave out
	Updated     Day          `yaml:"updated"`
	Tags        []string     `yaml:"tags"`
	Discussions []Discussion `yaml:"discussions"`
	Body        Markdown     `yaml:"-"`
	// Releases are the releases of its series' project the post covers, by their names, in the order they came out
	Releases []string `yaml:"releases"`
	// Pictures are the pictures its body and its revisions show, files of the post's folder, by their names
	Pictures map[string]Picture `yaml:"-"`
	// Widgets are the widgets its body and its revisions show, each where its file shows it, which only a release,
	// holding the page's build beside the content, can hold to their code
	Widgets []ShownWidget `yaml:"-"`
	// SiteLinks are the body's links inside the site, by their nodes, which compose reads into pages and checks
	SiteLinks map[*ast.Link]WrittenLink `yaml:"-"`
	// Revisions are the post's older versions, oldest first
	Revisions []Revision `yaml:"-"`
	// Stale is whether a translation was made from a text of its original other than the one that stands; never the
	// original's own
	Stale bool `yaml:"-"`
}

// Status is who may read a post (D7): a draft, its author alone; published, everyone, wherever the site lists posts;
// unlisted, whoever has its address, listed nowhere.
type Status string

const (
	StatusDraft     Status = "draft"
	StatusPublished Status = "published"
	StatusUnlisted  Status = "unlisted"
)

// statuses are the statuses a post may have, each named once, as levels names a check's.
func statuses() map[Status]bool {
	return map[Status]bool{StatusDraft: true, StatusPublished: true, StatusUnlisted: true}
}

// Discussion is a place a post is discussed, which stands in for comments the site has none of (D13): the site, by
// name, and the thread's address there.
type Discussion struct {
	Site    string     `yaml:"site"`
	Address WebAddress `yaml:"address"`
}

// fileLanguage is the language a text's file is named by: the one it is translated into, or English for the original.
//
//wrapper:names the language a file's name writes for a text, which the original's leaves unsaid as no translation
func fileLanguage(translation string) string {
	return cmp.Or(translation, words.English)
}

// translatedFields are a translation's front matter: its own text and dates, and the text of its original it was made
// from; its number, tags and releases are its original's.
type translatedFields struct {
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	Status      Status `yaml:"status"`
	Published   Moment `yaml:"published"`
	Updated     Day    `yaml:"updated"`
	Source      string `yaml:"source"`
}

// writtenPost is a post's text in one language as its file writes it, the fields of a translation's front matter as
// they were decoded, none for the original, the line its body starts on, and its revisions.
type writtenPost struct {
	file        string
	post        Post
	translated  translatedFields
	frontMatter *yaml.Node
	bodyLine    int
	revisions   []writtenRevision
}

// writtenFolder is a post's folder: its original, its translations, and the stray files of its revisions folder.
type writtenFolder struct {
	slug           string
	original       writtenPost
	translations   []writtenPost
	strayRevisions Faults
}

// readPosts reads every post's folder, in their slugs' order, with the faults that kept a post from being read.
//
// The faults of the files beside the posts' folders come apart: they keep no post from being read, so a load reports
// them with the faults of what the posts say.
func readPosts(folder fs.FS, languages []string) ([]writtenFolder, Faults, Faults) {
	entries, unreadable := readFolder(folder, postsFolder)
	postParser := parser.NewParser(postFormat()...)
	folders := make([]writtenFolder, 0, len(entries))
	misplaced := Faults{}
	for _, entry := range entries {
		if !entry.IsDir() {
			misplaced = append(misplaced, fileFault(path.Join(postsFolder, entry.Name()), FaultStrayFile, strayPostProblem))
			continue
		}
		written, postFaults := readPostFolder(folder, postParser, entry.Name(), languages)
		folders = append(folders, written)
		unreadable = append(unreadable, postFaults...)
	}
	return folders, unreadable, misplaced
}

// readPostFolder reads a post's folder: its text in English and in each language it is translated into, with revisions.
func readPostFolder(folder fs.FS, postParser parser.Parser, slug string, languages []string) (writtenFolder, Faults) {
	revisions, faults, strayRevisions := readRevisions(folder, postParser, slug, languages)
	original, originalFaults := readText(folder, postParser, slug, "")
	original.revisions = revisions[words.English]
	written := writtenFolder{slug: slug, original: original, translations: nil, strayRevisions: strayRevisions}
	faults = append(faults, originalFaults...)
	for _, language := range languages {
		if _, err := fs.Stat(folder, path.Join(postsFolder, slug, textFile(language))); errors.Is(err, fs.ErrNotExist) {
			for _, revision := range revisions[language] {
				written.strayRevisions = append(written.strayRevisions, fileFault(revision.file, FaultNoOriginal, noTextProblem))
			}
			continue
		}
		translation, translationFaults := readText(folder, postParser, slug, language)
		translation.revisions = revisions[language]
		written.translations = append(written.translations, translation)
		faults = append(faults, translationFaults...)
	}
	return written, faults
}

// readText reads a post's text in a language, the original where it names none: front matter strictly, body once.
func readText(folder fs.FS, postParser parser.Parser, slug, translation string) (writtenPost, Faults) {
	// what a post read with faults is never inspected, since its faults end the load
	var unread writtenPost
	file := textPath(slug, translation)
	data, err := fs.ReadFile(folder, file)
	if err != nil {
		return unread, Faults{unreadFault(file, err)}
	}
	parts, splitFaults := splitPost(file, data)
	if len(splitFaults) > 0 {
		return unread, splitFaults
	}
	written, decodingFaults := decodePost(file, parts.frontMatter, translation)
	written.post.Slug, written.post.Translation = slug, translation
	written.post.Body = Markdown{Source: parts.body, Tree: postParser.Parse(text.NewReader(parts.body))}
	written.bodyLine = parts.bodyLine
	return written, decodingFaults
}

// decodePost decodes a post's front matter in its file strictly: the original's whole, a translation's own fields
// alone, with the source it names.
func decodePost(file string, frontMatter []byte, translation string) (writtenPost, Faults) {
	if translation == "" {
		post, document, faults := decodeStrictly[Post](file, frontMatter)
		var noFields translatedFields
		return writtenPost{file: file, post: post, translated: noFields, frontMatter: document, bodyLine: 0, revisions: nil}, faults
	}
	fields, document, faults := decodeStrictly[translatedFields](file, frontMatter)
	post := Post{
		Slug: "", Translation: translation, ID: 0, Title: fields.Title, Description: fields.Description, Status: fields.Status,
		Published: fields.Published, Updated: fields.Updated, Tags: nil, Releases: nil, Discussions: nil, Body: Markdown{Source: nil, Tree: nil},
		Pictures: nil, Widgets: nil, SiteLinks: nil, Revisions: nil, Stale: false,
	}
	return writtenPost{file: file, post: post, translated: fields, frontMatter: document, bodyLine: 0, revisions: nil}, faults
}

// partFaults say why each part of a post's folder but its texts, revisions and pictures shown is not read.
func partFaults(folder fs.FS, written writtenFolder, shown map[string]bool) Faults {
	place := path.Dir(written.original.file)
	texts := map[string]bool{englishPostFile: true}
	for _, translation := range written.translations {
		texts[path.Base(translation.file)] = true
	}
	entries, faults := readFolder(folder, place)
	for _, entry := range entries {
		file := path.Join(place, entry.Name())
		switch name := entry.Name(); {
		case texts[name] || name == revisionsFolder || shown[name]:
			// the post itself, its translations and its revisions, which readPostFolder reads, and a picture one of its
			// versions shows, which its inspection reads
		case name == widgetsFolder:
			faults = append(faults, fileFault(file, FaultStrayFile, widgetsProblem))
		case strings.HasPrefix(name, postFilePrefix) && strings.HasSuffix(name, markdownEnding):
			faults = append(faults, fileFault(file, FaultNoWords, noWordsProblem))
		default:
			faults = append(faults, fileFault(file, FaultStrayFile, strayPartProblem))
		}
	}
	return faults
}

// inspectedPosts are the posts a load inspected: the originals, the translations by their language, the faults found,
// and the warnings, each a translation older than its original.
type inspectedPosts struct {
	originals    []Post
	translations map[string][]Post
	faults       Faults
	warnings     Faults
}

// inspectPosts checks every post and each translation of it, and that no two posts share a number.
func inspectPosts(folder fs.FS, site WebAddress, folders []writtenFolder) inspectedPosts {
	inspected := inspectedPosts{originals: make([]Post, 0, len(folders)), translations: map[string][]Post{}, faults: Faults{}, warnings: Faults{}}
	numbered := map[int]bool{}
	for _, written := range folders {
		original := written.original
		folderInspection := &inspection{file: path.Dir(original.file), places: nil, faults: nil}
		folderInspection.requireName(written.slug)
		originalInspection := &inspection{file: original.file, places: indexPlaces(&original.post, original.frontMatter), faults: nil}
		inspectPostFields(originalInspection, &original.post)
		if numbered[original.post.ID] {
			originalInspection.add(at(originalInspection, &original.post.ID), FaultNamedTwice, sharedNumberProblem, original.post.ID)
		}
		numbered[original.post.ID] = true
		post, shown, textFaults := inspectText(folder, site, originalInspection, original)
		inspected.faults = slices.Concat(inspected.faults, folderInspection.faults, textFaults)
		inspected.originals = append(inspected.originals, post)
		for _, translation := range written.translations {
			translated := inspectTranslation(folder, site, post, translation)
			language := translated.post.Translation
			inspected.translations[language] = append(inspected.translations[language], translated.post)
			shown.add(translated.shown)
			inspected.faults = append(inspected.faults, translated.faults...)
			inspected.warnings = append(inspected.warnings, translated.warnings...)
		}
		inspected.faults = slices.Concat(inspected.faults, written.strayRevisions, partFaults(folder, written, shown.named))
	}
	return inspected
}

// inspectedTranslation is a translation a load inspected: the translation, the pictures and widgets it shows, its
// faults, and its warning, where it is older than its original.
type inspectedTranslation struct {
	post     Post
	shown    shownBlocks
	faults   Faults
	warnings Faults
}

// inspectTranslation checks a translation as inspectText does, with its original's number, tags, releases and
// discussions, and the source it names, which finds it stale or not.
func inspectTranslation(folder fs.FS, site WebAddress, original Post, written writtenPost) inspectedTranslation {
	written.post.ID, written.post.Tags, written.post.Discussions = original.ID, original.Tags, original.Discussions
	written.post.Releases = original.Releases
	places := indexPlaces(&written.translated, written.frontMatter)
	translationInspection := &inspection{file: written.file, places: places, faults: nil}
	warnings := &inspection{file: written.file, places: places, faults: nil}
	inspectTextFields(translationInspection, translatedTextFields(&written.translated))
	written.post.Stale = inspectSource(translationInspection, warnings, original, &written.translated.Source)
	post, shown, faults := inspectText(folder, site, translationInspection, written)
	return inspectedTranslation{post: post, shown: shown, faults: faults, warnings: warnings.faults}
}

// inspectText checks a post's text in one language and its revisions, its fields inspected already.
func inspectText(folder fs.FS, site WebAddress, inspection *inspection, written writtenPost) (Post, shownBlocks, Faults) {
	post := written.post
	place := path.Dir(written.file)
	shown, links := inspectBody(inspection, writtenBody{body: post.Body, firstLine: written.bodyLine, folder: folder, place: place, site: site})
	revisions, revisionsShown, revisionFaults := inspectRevisions(folder, site, post, written)
	shown.add(revisionsShown)
	post.Pictures, post.Widgets, post.SiteLinks, post.Revisions = shown.read, shown.widgets, links, revisions
	return post, shown, slices.Concat(inspection.faults, inspectCharacters(written.file, written.frontMatter), revisionFaults)
}

// inspectPostFields checks what an original's front matter says, field by field.
func inspectPostFields(inspection *inspection, post *Post) {
	if post.ID <= 0 {
		inspection.add(at(inspection, &post.ID), FaultNotPositive, positiveProblem, post.ID)
	}
	inspectTextFields(inspection, postTextFields(post))
	inspectTags(inspection, post.Tags)
	inspectReleases(inspection, post.Releases)
	for index := range post.Discussions {
		discussion := &post.Discussions[index]
		inspection.requireLine(&discussion.Site)
		inspection.requireSecureWebAddress(at(inspection, &discussion.Address), discussion.Address)
	}
}

// textFields are the fields of a post's text in one language that its front matter writes: its title, lead, status
// and dates, which an original and a translation both write.
type textFields struct {
	title       *string
	description *string
	status      *Status
	published   *Moment
	updated     *Day
}

// postTextFields are the text fields of an original.
func postTextFields(post *Post) textFields {
	return textFields{title: &post.Title, description: &post.Description, status: &post.Status, published: &post.Published, updated: &post.Updated}
}

// translatedTextFields are the text fields of a translation.
func translatedTextFields(fields *translatedFields) textFields {
	return textFields{title: &fields.Title, description: &fields.Description, status: &fields.Status, published: &fields.Published, updated: &fields.Updated}
}

// inspectTextFields checks the title, lead, status and dates of a post's text in one language.
func inspectTextFields(inspection *inspection, fields textFields) {
	inspection.requireLine(fields.title)
	inspection.requireLine(fields.description)
	if !statuses()[*fields.status] {
		inspection.add(at(inspection, fields.status), FaultNoneOfTheChoices, noneOfProblem, *fields.status, kindList(statuses()))
	}
	inspectDates(inspection, fields)
}

// inspectDates holds a post to when it was published, which a draft may leave out, and to a day it was updated on
// no earlier than that.
func inspectDates(inspection *inspection, fields textFields) {
	published, updated := fields.published, fields.updated
	switch {
	case published.written == "" && *fields.status == StatusDraft:
		// a draft not yet dated
	case published.written == "":
		inspection.add(at(inspection, published), FaultEmpty, emptyProblem)
	case !published.known:
		inspection.add(at(inspection, published), FaultNotAMoment, unknownMoment, published.written)
	}
	switch {
	case updated.written == "":
		// a post never updated
	case !updated.known:
		inspection.add(at(inspection, updated), FaultNotADay, unknownDay, updated.written)
	case published.known && updated.start.Before(published.day()):
		inspection.add(at(inspection, updated), FaultTooEarly, updatedProblem, updated.written, published.written)
	}
}

// inspectTags holds each tag to a slug's form, which an address filters the posts by, and to a tag of its own.
func inspectTags(inspection *inspection, tags []string) {
	tagForm := regexp.MustCompile(slugPattern)
	seen := map[string]bool{}
	for index := range tags {
		tag := &tags[index]
		switch {
		case !tagForm.MatchString(*tag):
			inspection.add(at(inspection, tag), FaultNotASlug, tagProblem, *tag)
		case seen[*tag]:
			inspection.add(at(inspection, tag), FaultNamedTwice, sharedTagProblem, *tag)
		}
		seen[*tag] = true
	}
}

// inspectReleases holds each release a post covers to a name on one line, named once; that a series about a project
// holds the post is inspectSeries' to check, which knows the series.
func inspectReleases(inspection *inspection, releases []string) {
	seen := map[string]bool{}
	for index := range releases {
		release := &releases[index]
		inspection.requireLine(release)
		if seen[*release] {
			inspection.add(at(inspection, release), FaultNamedTwice, sharedReleaseProblem, *release)
		}
		seen[*release] = true
	}
}
