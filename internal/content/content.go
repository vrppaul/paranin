// Package content holds the facts every face draws, and the site's own words beside them: read from a folder on
// disk, checked whole and held as a snapshot that nothing changes after. It knows no face: how a fact is shown is
// the faces' own (docs/ARCHITECTURE.md, ADR-0003). A load reports every fault it finds at once, each at its
// field, so whoever edits the content fixes it in one pass: first every line the decoder cannot read, and once
// the files read, every fault of what they say. It writes the folder's format too, as a post's revision is taken
// (TakeRevision), so the format has one owner.
package content

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"path"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/vrppaul/paranin/internal/words"
)

// The files of the folder: the profile, and the site's words in each language, English, the site's own (D12,
// words.English), and each a post may be translated into, in the folder of the catalogues, in a file named by the
// language's tag (wordsFile); a file of YAML ends as yamlEnding says, a catalogue and a series alike
const (
	profileFile = "profile.yaml"
	wordsFolder = "i18n"
	yamlEnding  = ".yaml"
)

// wordsFile is the file of the site's words in a language, by its tag.
func wordsFile(language string) string {
	return path.Join(wordsFolder, language+yamlEnding)
}

// Snapshot is the content as one load read it.
type Snapshot struct {
	Profile Profile
	// Own is the content in the site's own language, English, which the résumé is written in and every post first
	Own Edition
	// Translations are the content in each other language the site has words for, in their tags' order
	Translations []Edition
	// Warnings are what the content holds wrong that refuses nothing: each translation older than its original
	Warnings Faults
}

// Edition is the content in one language: the site's words in it, the posts written in it, in the order of their
// slugs, which no edit of a post's fields changes, the series in it, in the order of their names, as their folder
// lists them, and the notices in it, in the order of their names.
type Edition struct {
	Words   words.Words
	Posts   []Post
	Series  []Series
	Notices []Notice
}

// Editions are the content in every language, English first.
func (snapshot *Snapshot) Editions() []Edition {
	return append([]Edition{snapshot.Own}, snapshot.Translations...)
}

// TranslatedInto are the languages the site is translated into, by their tags, in their order.
func (snapshot *Snapshot) TranslatedInto() []string {
	tags := []string{}
	for _, edition := range snapshot.Translations {
		tags = append(tags, edition.Words.Tag())
	}
	return tags
}

// Unpublished are the paths, in the content folder, of what no reader may ever read, as its author alone reads a draft
// (D7): the folder of each post whose original is a draft, its translations, pictures and revisions within it, and the
// file of each translation that is a draft of a post that is not. A post dated later is no draft: it comes out on its
// moment.
func (snapshot *Snapshot) Unpublished() []string {
	drafts := []string{}
	for _, post := range snapshot.Own.Posts {
		if post.Status == StatusDraft {
			drafts = append(drafts, path.Join(postsFolder, post.Slug))
		}
	}
	for _, edition := range snapshot.Translations {
		for _, post := range edition.Posts {
			if post.Status == StatusDraft && !slices.Contains(drafts, path.Join(postsFolder, post.Slug)) {
				drafts = append(drafts, textPath(post.Slug, post.Translation))
			}
		}
	}
	return drafts
}

// Post is the post of a slug in the language it is translated into, the original where it names none, if any.
func (snapshot *Snapshot) Post(translation, slug string) (Post, bool) {
	for _, edition := range snapshot.Editions() {
		for _, post := range edition.Posts {
			if post.Slug == slug && post.Translation == translation {
				return post, true
			}
		}
	}
	var none Post
	return none, false
}

// Load reads the content folder and checks it whole: a snapshot, or Faults naming everything wrong in it.
func Load(folder fs.FS) (*Snapshot, error) {
	profile, profileDocument, faults := readFile[Profile](folder, profileFile)
	catalogues, unreadWords, misplacedWords := readCatalogues(folder)
	translated := catalogues.translatedLanguages()
	posts, unreadPosts, misplacedPosts := readPosts(folder, translated)
	series, unreadSeries, misplacedSeries := readSeries(folder, translated)
	notices, unreadNotices, misplacedNotices := readNotices(folder, translated)
	faults = append(faults, unreadWords...)
	faults = append(faults, unreadPosts...)
	faults = append(faults, unreadSeries...)
	faults = append(faults, unreadNotices...)
	if len(faults) > 0 {
		return nil, faults
	}
	decodedWords, wordFaults := decodeCatalogues(catalogues)
	profilePlaces := indexPlaces(&profile, profileDocument)
	faults = inspectProfile(&profile, profilePlaces)
	faults = append(faults, readClips(folder, profile.Projects.List, profilePlaces)...)
	faults = append(faults, inspectCharacters(profileFile, profileDocument)...)
	faults = append(faults, wordFaults...)
	faults = append(faults, misplacedWords...)
	faults = append(faults, misplacedPosts...)
	inspected := inspectPosts(folder, profile.Site.BaseURL, posts)
	faults = append(faults, inspected.faults...)
	faults = append(faults, misplacedSeries...)
	faults = append(faults, inspectSeries(series, posts, profile.Projects.List)...)
	noticesIn, noticeFaults := inspectNotices(folder, profile.Site.BaseURL, notices)
	faults = append(faults, noticeFaults...)
	faults = append(faults, misplacedNotices...)
	if len(faults) > 0 {
		return nil, faults
	}
	editions := []Edition{}
	for _, language := range translated {
		editions = append(editions, Edition{
			Words: decodedWords[language], Posts: inspected.translations[language], Series: series.seriesIn(language), Notices: noticesIn[language],
		})
	}
	own := Edition{
		Words: decodedWords[words.English], Posts: inspected.originals, Series: series.seriesIn(words.English), Notices: noticesIn[words.English],
	}
	return &Snapshot{Profile: profile, Own: own, Translations: editions, Warnings: inspected.warnings}, nil
}

// readFile reads a file of the folder and decodes it strictly, as decodeStrictly does.
func readFile[Target any](folder fs.FS, file string) (Target, *yaml.Node, Faults) {
	data, err := fs.ReadFile(folder, file)
	if err != nil {
		var target Target
		return target, nil, Faults{unreadFault(file, err)}
	}
	return decodeStrictly[Target](file, data)
}

// readDocument reads a file of the folder as a YAML document, once: a catalogue, which words decodes itself, key by
// key; a fault where it cannot be read, is empty or reads as no YAML.
func readDocument(folder fs.FS, file string) (*yaml.Node, Faults) {
	data, err := fs.ReadFile(folder, file)
	if err != nil {
		return nil, Faults{unreadFault(file, err)}
	}
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil, Faults{fileFault(file, FaultNotYAML, err.Error())}
	}
	if document.IsZero() {
		return nil, Faults{fileFault(file, FaultEmpty, emptyProblem)}
	}
	return &document, nil
}

// decodeStrictly decodes a file's YAML into a typed value strictly: a key its struct lacks is a fault, so a typo is
// never dropped unsaid. It hands back the file's document too, every value as the file writes it, for the checks no
// type knows of; a node cannot be decoded strictly, so the YAML is decoded twice.
func decodeStrictly[Target any](file string, data []byte) (Target, *yaml.Node, Faults) {
	var target Target
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	err := decoder.Decode(&target)
	if errors.Is(err, io.EOF) {
		return target, nil, Faults{fileFault(file, FaultEmpty, emptyProblem)}
	}
	if err != nil {
		return target, nil, decodingFaults(file, err)
	}
	var document yaml.Node
	err = yaml.Unmarshal(data, &document)
	if err != nil {
		return target, nil, Faults{fileFault(file, FaultNotYAML, err.Error())}
	}
	return target, &document, nil
}

// decodingFaults are the faults of a file the decoder could not read: one for each line it named, where it read the
// YAML and found no place for a key or a value, and one of the file where it read none.
func decodingFaults(file string, err error) Faults {
	typeError, isTypeError := errors.AsType[*yaml.TypeError](err)
	if !isTypeError {
		return Faults{fileFault(file, FaultNotYAML, err.Error())}
	}
	faults := make(Faults, 0, len(typeError.Errors))
	for _, problem := range typeError.Errors {
		faults = append(faults, fileFault(file, FaultMisshapen, problem))
	}
	return faults
}

// fileFault is a fault of a file, or a folder, as a whole: at no field and no line.
func fileFault(file string, kind FaultKind, problem string) Fault {
	return Fault{File: file, Field: "", Line: 0, Kind: kind, Problem: problem}
}

// lineFault is a fault at a line of a file, outside any inspection: where the front matter does not open or close.
func lineFault(file string, line int, kind FaultKind, problem string) Fault {
	return Fault{File: file, Field: "", Line: line, Kind: kind, Problem: problem}
}

// unreadFault is the fault of a file that could not be read, which names the file already.
func unreadFault(file string, err error) Fault {
	return fileFault(file, FaultUnreadable, causeOf(err).Error())
}

// causeOf is why a file could not be read: where the error names the file's path as well, its cause alone, since
// whoever reports it names the file.
func causeOf(err error) error {
	if pathError, isPathError := errors.AsType[*fs.PathError](err); isPathError {
		return pathError.Err
	}
	return err
}

// readFolder lists a folder of the content that may be left out, as the posts' and the series' are: none listed
// where it is.
func readFolder(folder fs.FS, name string) ([]fs.DirEntry, Faults) {
	entries, err := fs.ReadDir(folder, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, Faults{unreadFault(name, err)}
	}
	return entries, nil
}
