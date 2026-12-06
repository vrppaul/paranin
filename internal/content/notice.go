package content

import (
	"cmp"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"go.yaml.in/yaml/v3"

	"github.com/vrppaul/paranin/internal/words"
)

// The folder of the notices, the pages the site writes of itself rather than of its author, each a file named by the
// notice's name, which its address carries, and the language it is written in, privacy.en.md, its original in English
// (D12) and a translation in every other language the site has words for, since each language's pages lead to their
// own
const (
	noticesFolder       = "notices"
	noticeLanguageJoint = "."
)

// PrivacyNotice is the name of the notice of what the site keeps of its readers and its letters, which the contact form
// leads to: the site holds it, as it holds every notice, in each language it has words for.
const PrivacyNotice = "privacy"

// noticeFile is where a notice is written in a language, by its tag, in the content folder.
func noticeFile(name, language string) string {
	return path.Join(noticesFolder, name+noticeLanguageJoint+language+markdownEnding)
}

// Notice is a page the site writes of itself in one language, in the posts' format: its name, which its file gives and
// its address carries; its title and its line, which leads it and describes its page, as its front matter writes them;
// and its body.
type Notice struct {
	Name        string   `yaml:"-"`
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	Body        Markdown `yaml:"-"`
}

// writtenNotice is a notice as its file writes it: the file, the language it is in, the notice, its front matter's
// document, which the checks of places and characters read, and the line its body starts on.
type writtenNotice struct {
	file        string
	language    string
	notice      Notice
	frontMatter *yaml.Node
	bodyLine    int
}

// noticeEntry is a file of the notices' folder as its name reads: the notice it is, the language it is in, and whether
// its name reads as a notice's at all.
type noticeEntry struct {
	name     string
	language string
	isNotice bool
}

// noticeEntryOf reads a file of the notices' folder by its name: <name>.<language>.md, a file and no folder.
func noticeEntryOf(entry fs.DirEntry) noticeEntry {
	stem, isMarkdown := strings.CutSuffix(entry.Name(), markdownEnding)
	name, language, isNamed := strings.Cut(stem, noticeLanguageJoint)
	return noticeEntry{name: name, language: language, isNotice: isMarkdown && isNamed && !entry.IsDir()}
}

// readNotices reads every notice in English and in each language the site is translated into, in their names' order,
// with the faults that kept one from being read.
//
// The faults of the files that are no notice, and of a notice missing in a language, come apart, as readPosts hands
// back those of the files beside its folders, and are reported with what the files say: a catalogue named by no
// language then reports its own fault beside the notices it asks for.
func readNotices(folder fs.FS, languages []string) ([]writtenNotice, Faults, Faults) {
	entries, unreadable := readFolder(folder, noticesFolder)
	noticeParser := parser.NewParser(postFormat()...)
	written, misplaced := []writtenNotice{}, Faults{}
	originals, held := map[string]bool{}, map[string]bool{}
	for _, entry := range entries {
		read := noticeEntryOf(entry)
		file := path.Join(noticesFolder, entry.Name())
		switch {
		case !read.isNotice:
			misplaced = append(misplaced, fileFault(file, FaultStrayFile, strayNoticeProblem))
		case read.language != words.English && !slices.Contains(languages, read.language):
			misplaced = append(misplaced, fileFault(file, FaultNoWords, noWordsProblem))
		default:
			notice, faults := readNotice(folder, noticeParser, file, read)
			written = append(written, notice)
			unreadable = append(unreadable, faults...)
			if read.language == words.English {
				originals[read.name] = true
			}
			held[file] = true
		}
	}
	return written, unreadable, append(misplaced, missingNotices(written, originals, held, languages)...)
}

// readNotice reads a notice's file: its front matter strictly, its body once.
func readNotice(folder fs.FS, noticeParser parser.Parser, file string, read noticeEntry) (writtenNotice, Faults) {
	// a notice read with faults is never inspected, since its faults end the load
	var unread writtenNotice
	data, err := fs.ReadFile(folder, file)
	if err != nil {
		return unread, Faults{unreadFault(file, err)}
	}
	parts, faults := splitPost(file, data)
	if len(faults) > 0 {
		return unread, faults
	}
	notice, document, faults := decodeStrictly[Notice](file, parts.frontMatter)
	notice.Name = read.name
	notice.Body = Markdown{Source: parts.body, Tree: noticeParser.Parse(text.NewReader(parts.body))}
	return writtenNotice{file: file, language: read.language, notice: notice, frontMatter: document, bodyLine: parts.bodyLine}, faults
}

// missingNotices are the faults of the notices the site lacks: the privacy notice, which the contact form leads to; a
// notice in a language the site has words for, where its original stands in English; and a translation of no
// original.
func missingNotices(written []writtenNotice, originals, held map[string]bool, languages []string) Faults {
	faults := Faults{}
	if !originals[PrivacyNotice] {
		faults = append(faults, fileFault(noticeFile(PrivacyNotice, words.English), FaultEmpty, noPrivacyProblem))
	}
	for _, notice := range written {
		switch {
		case notice.language == words.English:
			faults = append(faults, untranslated(notice.notice.Name, held, languages)...)
		case !originals[notice.notice.Name]:
			faults = append(faults, fileFault(notice.file, FaultNoOriginal, noNoticeOriginalProblem))
		}
	}
	return faults
}

// untranslated are the faults of a notice's translations the site lacks, each at the file it lacks, among the files it
// holds, in the languages it has words for.
func untranslated(name string, held map[string]bool, languages []string) Faults {
	faults := Faults{}
	for _, language := range languages {
		if translation := noticeFile(name, language); !held[translation] {
			faults = append(faults, fileFault(translation, FaultEmpty, noTranslationProblem))
		}
	}
	return faults
}

// inspectNotices checks each notice: its name, its title and line, and its body as a post's is, holding no picture, no
// widget and no link inside the site, which only a post's folder and the site's paths serve. It hands back the notices
// in each language, by its tag, in their names' order.
func inspectNotices(folder fs.FS, site WebAddress, written []writtenNotice) (map[string][]Notice, Faults) {
	notices, faults := map[string][]Notice{}, Faults{}
	for _, notice := range written {
		inspection := &inspection{file: notice.file, places: indexPlaces(&notice.notice, notice.frontMatter), faults: nil}
		inspection.requireName(notice.notice.Name)
		inspection.requireLine(&notice.notice.Title)
		inspection.requireLine(&notice.notice.Description)
		body := writtenBody{body: notice.notice.Body, firstLine: notice.bodyLine, folder: folder, place: noticesFolder, site: site}
		shown, links := inspectBody(inspection, body)
		for _, picture := range shown.placed {
			inspection.addAtLine(picture.line, FaultMisplacedBlock, noticePictureProblem, picture.name)
		}
		for _, widget := range shown.widgets {
			inspection.addAtLine(widget.Line, FaultMisplacedBlock, noticeWidgetProblem, widget.Widget.Name)
		}
		inside := []WrittenLink{}
		for _, link := range links {
			inside = append(inside, link)
		}
		slices.SortFunc(inside, func(first, second WrittenLink) int { return cmp.Compare(first.Line, second.Line) })
		for _, link := range inside {
			inspection.addAtLine(link.Line, FaultNotAnAddress, noticeLinkProblem, link.Link.Path)
		}
		faults = slices.Concat(faults, inspection.faults, inspectCharacters(notice.file, notice.frontMatter))
		notices[notice.language] = append(notices[notice.language], notice.notice)
	}
	return notices, faults
}
