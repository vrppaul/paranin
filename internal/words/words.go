// Package words holds the site's own words (labels, phrases, counts, month names) in one language, as a typed value
// decoded strictly from a catalogue's YAML (ADR-0003). A face reads a word by its field name. The package reads no
// file: content hands it the document and turns its faults into its own.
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

// English is the tag of the site's own language (D12).
const English = "en"

// Words are the site's words in one language, each under the key its catalogue writes it by (D12). Every field must
// be present.
type Words struct {
	// tag is the BCP 47 tag of the language; the catalogue's file is named by it.
	tag string

	// The résumé.
	About         string `yaml:"about"`
	Greeting      string `yaml:"greeting"`
	Experience    string `yaml:"experience"`
	Projects      string `yaml:"projects"`
	Summary       string `yaml:"summary"`
	Mail          string `yaml:"mail"`
	SSH           string `yaml:"ssh"`
	Repository    string `yaml:"repository"`
	Install       string `yaml:"install"`
	Stack         string `yaml:"stack"`
	Release       string `yaml:"release"`
	Latest        string `yaml:"latest"`
	Changelog     string `yaml:"changelog"`
	Licence       string `yaml:"licence"`
	OtherProjects string `yaml:"other_projects"`
	AllProjects   string `yaml:"all_projects"`
	PartsInBlog   Count  `yaml:"parts_in_blog"`
	EndProjects   string `yaml:"end_projects"`
	EndBlogLine   string `yaml:"end_blog_line"`
	Contact       string `yaml:"contact"`
	Present       string `yaml:"present"`
	AllRoles      string `yaml:"all_roles"`
	Resume        string `yaml:"resume"`
	BasedIn       Phrase `yaml:"based_in"`
	ReadMore      Phrase `yaml:"read_more"`
	Hide          string `yaml:"hide"`
	// The author's status: its label, what it says while he is not looking and while he is, and the month he is free
	// from, after the work he looks for
	Status        string `yaml:"status"`
	NotLooking    string `yaml:"not_looking"`
	OpenToOffers  string `yaml:"open_to_offers"`
	AvailableFrom Phrase `yaml:"available_from"`

	// Introduction opens what a search engine reads of the résumé, before its headline: the job the author's title
	// names first, then the city they are based in.
	Introduction PhraseOfTwo `yaml:"introduction"`

	// The frame round every page.
	DarkTheme     string `yaml:"dark_theme"`
	Copy          string `yaml:"copy"`
	Copied        string `yaml:"copied"`
	CopyCommand   Phrase `yaml:"copy_command"`
	CopiedCommand Phrase `yaml:"copied_command"`
	WriteTo       string `yaml:"write_to"`
	Watch         string `yaml:"watch"`
	SSHGives      string `yaml:"ssh_gives"`
	SSHPostGives  string `yaml:"ssh_post_gives"`
	SSHBlogGives  string `yaml:"ssh_blog_gives"`
	ReadingGives  string `yaml:"reading_gives"`
	// PrintedCVGives is what the CV gives a reader, the résumé as a PDF
	PrintedCVGives string `yaml:"cv_gives"`
	CheckAddress   Phrase `yaml:"check_address"`

	// A post, its series and the panes at its foot.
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

	// The blog's list and its feeds' titles. BlogTitle names the blog in a page's title, where the page shows Blog;
	// SeriesLine and TagLine describe the list by series and the list filtered by a tag, as BlogLine the list by year.
	BlogTitle  string `yaml:"blog_title"`
	SeriesLine string `yaml:"series_line"`
	TagLine    Phrase `yaml:"tag_line"`
	BlogLine   string `yaml:"blog_line"`
	ListWindow string `yaml:"list_window"`
	AllPosts   string `yaml:"all_posts"`
	// By comes before the grouping of the blog's list: "by years".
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

	// A post's versions, and a translation older than its original.
	Versions     string `yaml:"versions"`
	Current      string `yaml:"current"`
	VersionRead  string `yaml:"version_read"`
	NewerVersion Phrase `yaml:"newer_version"`
	Outdated     string `yaml:"outdated"`

	// A post's approval card: the state of the domain's signature and of the payee's place in the registry, each beside
	// its mark; the payee's label; the buttons; and what is shown in their place once one was pressed.
	CardSignature        string `yaml:"card_signature"`
	CardSignatureFailed  string `yaml:"card_signature_failed"`
	CardNoSignature      string `yaml:"card_no_signature"`
	CardRegistryListed   string `yaml:"card_registry_listed"`
	CardRegistryUnlisted string `yaml:"card_registry_unlisted"`
	CardPayee            string `yaml:"card_payee"`
	CardConfirm          string `yaml:"card_confirm"`
	CardDecline          string `yaml:"card_decline"`
	CardConfirmed        string `yaml:"card_confirmed"`
	CardDeclined         string `yaml:"card_declined"`
	// The line that opens a quote folded at its ellipsis, under the part it shows.
	QuoteWhole string `yaml:"quote_whole"`

	// The language itself.
	Language string `yaml:"language"`
	// Locale is the Open Graph locale, language_TERRITORY.
	Locale string `yaml:"locale"`
	Months Months `yaml:"months"`

	// The contact page. ContactFormLead is the lead of a face that draws the form; ContactLead, of every face;
	// ContactPageTitle names the page in its title, where the page shows ContactTitle.
	ContactTitle       string `yaml:"contact_title"`
	ContactPageTitle   string `yaml:"contact_page_title"`
	ContactLead        Phrase `yaml:"contact_lead"`
	ContactFormLead    Phrase `yaml:"contact_form_lead"`
	ContactDescription string `yaml:"contact_description"`

	// The contact form.
	FormPrivacy string `yaml:"form_privacy"`
	FormBusy    string `yaml:"form_busy"`
	FormSent    Phrase `yaml:"form_sent"`
	// FormTooMany says a letter was not sent for too many lately, FormNotKept for any other fault.
	FormTooMany  Phrase `yaml:"form_too_many"`
	FormNotKept  Phrase `yaml:"form_not_kept"`
	FormNext     string `yaml:"form_next"`
	FormSkip     string `yaml:"form_skip"`
	FormSend     string `yaml:"form_send"`
	FormOptional string `yaml:"form_optional"`
	FormSkipped  string `yaml:"form_skipped"`
	// FormClose names the button that closes the form's window, and FormCloseKey, its tooltip, the key that does too.
	FormClose    string `yaml:"form_close"`
	FormCloseKey string `yaml:"form_close_key"`
	// PictureClose names the button that closes a post's picture opened over the page.
	PictureClose string `yaml:"picture_close"`
	// FormBack leads from a letter sent back to the address the writer wrote from.
	FormBack Phrase `yaml:"form_back"`

	// The form's questions: each one's label, the question asked and its hint, which the salary's names its period in.
	FormMailLabel       string `yaml:"form_mail_label"`
	FormMailQuestion    string `yaml:"form_mail_question"`
	FormMailHint        string `yaml:"form_mail_hint"`
	FormNameLabel       string `yaml:"form_name_label"`
	FormNameQuestion    string `yaml:"form_name_question"`
	FormNameHint        string `yaml:"form_name_hint"`
	FormAboutLabel      string `yaml:"form_about_label"`
	FormAboutQuestion   string `yaml:"form_about_question"`
	FormAboutHint       string `yaml:"form_about_hint"`
	FormSalaryLabel     string `yaml:"form_salary_label"`
	FormSalaryQuestion  string `yaml:"form_salary_question"`
	FormSalaryHint      Phrase `yaml:"form_salary_hint"`
	FormMessageLabel    string `yaml:"form_message_label"`
	FormMessageQuestion string `yaml:"form_message_question"`
	FormMessageHint     string `yaml:"form_message_hint"`
	// FormMailTypo offers the address a mail may have been meant as, in the place for the address.
	FormMailTypo Phrase `yaml:"form_mail_typo"`
	// FormCurrencyLabel stands before the salary's currencies.
	FormCurrencyLabel string `yaml:"form_currency_label"`
	// The salary's brackets as they are written.
	FormSalaryRange     PhraseOfTwo `yaml:"form_salary_range"`
	FormSalaryOpen      Phrase      `yaml:"form_salary_open"`
	FormSalaryThousands Phrase      `yaml:"form_salary_thousands"`

	// What is wrong with a field of a letter, by field and kind.
	FormMailMissing        string `yaml:"form_mail_missing"`
	FormMailMalformed      string `yaml:"form_mail_malformed"`
	FormMailTooLong        string `yaml:"form_mail_too_long"`
	FormNameMalformed      string `yaml:"form_name_malformed"`
	FormNameTooLong        string `yaml:"form_name_too_long"`
	FormAboutNotAChoice    string `yaml:"form_about_not_a_choice"`
	FormSalaryMalformed    string `yaml:"form_salary_malformed"`
	FormSalaryNotAChoice   string `yaml:"form_salary_not_a_choice"`
	FormCurrencyMissing    string `yaml:"form_currency_missing"`
	FormCurrencyNotAChoice string `yaml:"form_currency_not_a_choice"`
	FormMessageMissing     string `yaml:"form_message_missing"`
	FormMessageMalformed   string `yaml:"form_message_malformed"`
	FormMessageTooLong     string `yaml:"form_message_too_long"`

	// The man page, named as man-pages(7) names its parts.
	ManualSection     string `yaml:"manual_section"`
	ManualName        string `yaml:"manual_name"`
	ManualDescription string `yaml:"manual_description"`
	ManualNotes       string `yaml:"manual_notes"`
	ManualAuthor      string `yaml:"manual_author"`
	// Live is the word on a widget's edge that says it runs.
	Live string `yaml:"live"`
	// CopiedLines is how the TUI's command line names a post's code of several lines it copied.
	CopiedLines Count `yaml:"copied_lines"`
}

// Tag is the BCP 47 tag of the language: "en".
func (words Words) Tag() string {
	return words.tag
}

// Translation is the language a page in these words is translated into: the tag, or "" for English.
func (words Words) Translation() string {
	if words.tag == English {
		return ""
	}
	return words.tag
}

// pluralDecoded is a value that needs the language's plural rule to decode.
type pluralDecoded interface {
	decodeIn(node *yaml.Node, plurals language.Tag) refusals
}

// Decode reads the catalogue of a language from its YAML document. It returns the words and every fault found, each at
// its key and line: a missing, blank, unknown or repeated key, a phrase with the wrong places, a count with a missing
// or stray form.
func Decode(tag string, document *yaml.Node) (Words, Faults) {
	// The catalogue fills every other field.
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

// keyPair is a key of the catalogue with its value. name is the key as the decoder reads it, which a tag such as
// !!binary can make differ from the text written.
type keyPair struct {
	name  string
	key   *yaml.Node
	value *yaml.Node
}

// writtenKeys splits a mapping's keys into the first of each name, in order, and the repeats; both are empty when
// the document is no mapping.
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
		// A key that is no text keeps the name as written.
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

// pairStep is the distance from one key to the next in a mapping's content: a key, then its value.
const pairStep = 2

// isWritten reports whether the keys include key.
func isWritten(written []keyPair, key string) bool {
	for _, pair := range written {
		if pair.name == key {
			return true
		}
	}
	return false
}

// fieldsOf maps each catalogue key to its field of words.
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

// yamlTag is the struct tag that names a field's key.
const yamlTag = "yaml"

// decodeField decodes the value under a key into its field and returns the faults found.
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

// blank reports whether the text is only whitespace.
func blank(text string) bool {
	return strings.TrimSpace(text) == ""
}
