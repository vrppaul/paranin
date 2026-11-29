// Package words holds the site's own words in one language, which every face shows beside the facts: a typed value,
// one field for each word, phrase and count, decoded strictly from a catalogue's YAML, so a word added is one field and
// a line in each catalogue, and a face reads it by its name (docs/ARCHITECTURE.md, ADR-0003). It reads no file: content
// hands it each catalogue's document, and turns each fault it finds into a fault of the content.
package words

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
	"golang.org/x/text/language"
)

// English is the tag of the site's own language (D12), whose pages are translated into no other
const English = "en"

// Words are the site's words in one language, every one of them there (D12), each by the key its catalogue writes it
// under. A plain text is a word; a Phrase holds a place for a value the site fills in, a PhraseOfTwo for two; a Count
// is written in each plural form a whole number takes in the language; Months are the months' names a day writes.
type Words struct {
	// tag is the language the words are written in, as BCP 47 writes it, which the catalogue's file is named by
	tag string

	// The résumé: its sections' titles and the index's, the greeting before the author's name, the labels of the ways
	// to reach the author, of what gets a project and of what tells about it, the links to its newest release and its
	// history, the heading over a project's other projects and the way to them all, the experience end's row of
	// projects and the line over its blog, the word over where to write to the author, the end of what still goes on,
	// how long a skill was used on the side or is still being learnt, the gap a role's technologies stand as where no
	// skill names its company, and the way back to every role from the experience filtered by a technology
	About              string `yaml:"about"`
	Greeting           string `yaml:"greeting"`
	Experience         string `yaml:"experience"`
	Projects           string `yaml:"projects"`
	Skills             string `yaml:"skills"`
	Mail               string `yaml:"mail"`
	SSH                string `yaml:"ssh"`
	Repository         string `yaml:"repository"`
	Install            string `yaml:"install"`
	Stack              string `yaml:"stack"`
	Release            string `yaml:"release"`
	Latest             string `yaml:"latest"`
	Changelog          string `yaml:"changelog"`
	Licence            string `yaml:"licence"`
	OtherProjects      string `yaml:"other_projects"`
	AllProjects        string `yaml:"all_projects"`
	EndProjects        string `yaml:"end_projects"`
	EndBlogLine        string `yaml:"end_blog_line"`
	Contact            string `yaml:"contact"`
	Present            string `yaml:"present"`
	Side               string `yaml:"side"`
	Learning           string `yaml:"learning"`
	TechnologiesToFill string `yaml:"technologies_to_fill"`
	AllRoles           string `yaml:"all_roles"`
	Resume             string `yaml:"resume"`
	BasedIn            Phrase `yaml:"based_in"`
	ReadMore           Phrase `yaml:"read_more"`
	Hide               string `yaml:"hide"`

	// The page's frame: the theme button, a command's button that copies it, the first screen's button that writes to
	// the author, a project's clip's button, what each way a terminal reaches the site gives, and the line of the page
	// of an address of no page, round the site's host
	DarkTheme     string `yaml:"dark_theme"`
	Copy          string `yaml:"copy"`
	Copied        string `yaml:"copied"`
	CopyCommand   Phrase `yaml:"copy_command"`
	CopiedCommand Phrase `yaml:"copied_command"`
	WriteTo       string `yaml:"write_to"`
	Play          string `yaml:"play"`
	SSHGives      string `yaml:"ssh_gives"`
	SSHPostGives  string `yaml:"ssh_post_gives"`
	SSHBlogGives  string `yaml:"ssh_blog_gives"`
	ReadingGives  string `yaml:"reading_gives"`
	CheckAddress  Phrase `yaml:"check_address"`

	// A post: the blog's session, the labels of a post's facts, what a draft's version says it is, a code block's
	// button and its toast, and the series and the panes at its foot: a part's place in its series and where it stands
	// for the reader, the panes' headings, each side's name and what a side with none says, the word before where the
	// post is discussed, and the name of its outline
	Blog       string      `yaml:"blog"`
	Version    string      `yaml:"version"`
	Draft      string      `yaml:"draft"`
	Tags       string      `yaml:"tags"`
	CopyCode   Phrase      `yaml:"copy_code"`
	CopiedCode string      `yaml:"copied_code"`
	Series     string      `yaml:"series"`
	PartOf     PhraseOfTwo `yaml:"part_of"`
	Reading    string      `yaml:"reading"`
	Next       string      `yaml:"next"`
	Soon       string      `yaml:"soon"`
	OtherParts Phrase      `yaml:"other_parts"`
	AllParts   Count       `yaml:"all_parts"`
	Part       Phrase      `yaml:"part"`
	Previous   string      `yaml:"previous"`
	Older      string      `yaml:"older"`
	Newer      string      `yaml:"newer"`
	FirstPart  string      `yaml:"first_part"`
	LastPart   string      `yaml:"last_part"`
	FirstPost  string      `yaml:"first_post"`
	NewestPost string      `yaml:"newest_post"`
	OtherPosts string      `yaml:"other_posts"`
	Discuss    string      `yaml:"discuss"`
	Contents   string      `yaml:"contents"`

	// The blog's list: the line it opens with, its window, the way to it beside a post's other posts, the word before
	// how it groups its posts, its groupings by year and by series, its group of the posts in no series, how many posts
	// a group holds and how many of a series' parts are out, its name in a grouping, the filter of a list filtered by a
	// tag and that filter as the way back to the whole list, and the titles of the blog's feed and of a series'
	BlogLine       string      `yaml:"blog_line"`
	ListWindow     string      `yaml:"list_window"`
	AllPosts       string      `yaml:"all_posts"`
	By             string      `yaml:"by"`
	Years          string      `yaml:"years"`
	SeriesGrouping string      `yaml:"series_grouping"`
	OutsideSeries  string      `yaml:"outside_series"`
	PostsCount     Count       `yaml:"posts_count"`
	PartsOut       CountOfTwo  `yaml:"parts_out"`
	GroupedList    PhraseOfTwo `yaml:"grouped_list"`
	TagFilter      Phrase      `yaml:"tag_filter"`
	FilterWayOut   Phrase      `yaml:"filter_way_out"`
	BlogFeed       Phrase      `yaml:"blog_feed"`
	SeriesFeed     PhraseOfTwo `yaml:"series_feed"`

	// A post's versions: the title of the window that lists them, the words that mark the current one and the one
	// read, what an older one says of the newer, and what a translation older than its original says of it
	Versions     string `yaml:"versions"`
	Current      string `yaml:"current"`
	VersionRead  string `yaml:"version_read"`
	NewerVersion Phrase `yaml:"newer_version"`
	Outdated     string `yaml:"outdated"`

	// The language: the label of a post's language, the locale Open Graph marks a page in, language_TERRITORY, and the
	// months' names as a day writes them, 21 Nov 2026
	Language string `yaml:"language"`
	Locale   string `yaml:"locale"`
	Months   Months `yaml:"months"`

	// The manual's own words, as man-pages(7) names them: the section its pages stand in, the names of the sections each
	// opens with and of the notes it ends with; and the word in a widget's edge that says it runs
	ManualSection     string `yaml:"manual_section"`
	ManualName        string `yaml:"manual_name"`
	ManualDescription string `yaml:"manual_description"`
	ManualNotes       string `yaml:"manual_notes"`
	Live              string `yaml:"live"`
}

// Tag is the tag of the language the words are written in, as BCP 47 writes it: "en".
func (words Words) Tag() string {
	return words.tag
}

// Translation is the language a page in these words is translated into: their tag, none for English, the site's own.
func (words Words) Translation() string {
	if words.tag == English {
		return ""
	}
	return words.tag
}

// pluralDecoded is a value of the words whose texts hang on the language's plural rule, which decodes itself held to
// that rule, a count's forms the rule's own.
type pluralDecoded interface {
	decodeIn(node *yaml.Node, plurals language.Tag) refusals
}

// Decode reads a catalogue of the site's words in a language, by its tag, from the catalogue's YAML document: every
// word, phrase and count under its key, none empty, each phrase and each form of a count with a place for each value
// it takes, every count in each form the language gives a whole number and no other, and no key the site has no word
// for.
// It hands back the words and every fault found, each at its key and line.
func Decode(tag string, document *yaml.Node) (Words, Faults) {
	// every other field is decoded from the catalogue, so no literal names them
	var words Words
	words.tag = tag
	faults := Faults{}
	plurals, err := language.Parse(tag)
	if err != nil {
		faults = append(faults, Fault{Field: "", Line: 0, Kind: FaultUnknownLanguage, Problem: fmt.Sprintf(unknownLanguage, tag)})
	}
	fields := fieldsOf(&words)
	written, again := writtenKeys(document)
	for _, pair := range again {
		faults = append(faults, Fault{Field: pair.name, Line: pair.key.Line, Kind: FaultNamedTwice, Problem: namedTwiceProblem})
	}
	for _, pair := range written {
		field, isWord := fields[pair.name]
		if !isWord {
			faults = append(faults, Fault{Field: pair.name, Line: pair.key.Line, Kind: FaultUnknownWord, Problem: unknownWordProblem})
			continue
		}
		faults = append(faults, decodeField(pair.name, pair.value, field, plurals)...)
	}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		if !isWritten(written, key) {
			faults = append(faults, Fault{Field: key, Line: 0, Kind: FaultEmpty, Problem: emptyProblem})
		}
	}
	return words, faults
}

// keyPair is a key a catalogue writes, by its name as the decoder reads it, which a tag such as !!binary turns into
// other bytes than written, and the value it writes under it.
type keyPair struct {
	name  string
	key   *yaml.Node
	value *yaml.Node
}

// writtenKeys are the keys a catalogue's mapping writes and their values, in the order written, each name once; and
// each key written again under a name already seen, which stands for nothing. None where it is no mapping.
func writtenKeys(document *yaml.Node) (written, again []keyPair) {
	mapping := document
	if mapping != nil && mapping.Kind == yaml.DocumentNode && len(mapping.Content) > 0 {
		mapping = mapping.Content[0]
	}
	written, again = []keyPair{}, []keyPair{}
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return written, again
	}
	for index := 0; index+1 < len(mapping.Content); index += pairStep {
		key := mapping.Content[index]
		name := key.Value
		// a key that decodes as no text keeps the name it is written with
		_ = key.Decode(&name)
		pair := keyPair{name: name, key: key, value: mapping.Content[index+1]}
		if isWritten(written, name) {
			again = append(again, pair)
			continue
		}
		written = append(written, pair)
	}
	return written, again
}

// How far a mapping's content steps from one key to the next: a key, then its value
const pairStep = 2

// isWritten is whether a catalogue writes a key.
func isWritten(written []keyPair, key string) bool {
	for _, pair := range written {
		if pair.name == key {
			return true
		}
	}
	return false
}

// fieldsOf are the fields of words a catalogue writes, by the key each is written under, each settable.
func fieldsOf(words *Words) map[string]reflect.Value {
	value := reflect.ValueOf(words).Elem()
	fields := map[string]reflect.Value{}
	for index := range value.NumField() {
		if key, isKeyed := value.Type().Field(index).Tag.Lookup(yamlTag); isKeyed {
			fields[key] = value.Field(index)
		}
	}
	return fields
}

// The tag of a field that names the key a catalogue writes it under
const yamlTag = "yaml"

// decodeField decodes a value a catalogue writes under a key into its field, a count held to its language's plural
// rule, and is the faults found: a word written as no text, an empty one, or the faults a phrase, a count or the months
// find in their own decoding.
func decodeField(key string, value *yaml.Node, field reflect.Value, plurals language.Tag) Faults {
	if counting, isCount := reflect.TypeAssert[pluralDecoded](field.Addr()); isCount {
		return counting.decodeIn(value, plurals).at(key, value.Line)
	}
	err := value.Decode(field.Addr().Interface())
	var found refusals
	switch {
	case errors.As(err, &found):
		return found.at(key, value.Line)
	case err != nil:
		return Faults{{Field: key, Line: value.Line, Kind: FaultNotText, Problem: textProblem}}
	case field.Kind() == reflect.String && blank(field.String()):
		return Faults{{Field: key, Line: value.Line, Kind: FaultEmpty, Problem: emptyProblem}}
	}
	return nil
}

// blank is whether a text holds nothing but spaces.
func blank(text string) bool {
	return strings.TrimSpace(text) == ""
}
