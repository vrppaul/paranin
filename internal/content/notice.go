package content

import (
	"cmp"
	"errors"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"go.yaml.in/yaml/v3"

	"github.com/vrppaul/paranin/internal/words"
)

// The folder of the notices, the pages the site writes of itself rather than of its author, each a file named by the
// notice and the language it is written in, privacy.en.md; and the one notice there is, what the site keeps of its
// readers and its letters, which the site holds in every language it has words for, since each language's pages lead
// to it in their own
const (
	noticesFolder       = "notices"
	noticeLanguageJoint = "."
	privacyNotice       = "privacy"
)

// noticeFile is where a notice is written in a language, by its tag, in the content folder.
func noticeFile(name, language string) string {
	return path.Join(noticesFolder, name+noticeLanguageJoint+language+markdownEnding)
}

// Notice is a page the site writes of itself in one language, in the posts' format: its title and its line, which
// leads it and describes its page, as its front matter writes them, and its body.
type Notice struct {
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	Body        Markdown `yaml:"-"`
}

// writtenNotice is a notice as its file writes it: the file, the notice, its language, its front matter's document,
// which the checks of places and characters read, and the line its body starts on.
type writtenNotice struct {
	file        string
	language    string
	notice      Notice
	frontMatter *yaml.Node
	bodyLine    int
}

// readNotices reads the privacy notice in English and in each language the site is translated into, in that order,
// with the faults that kept one from being read.
//
// The faults of a notice missing in a language and of the files that are no notice come apart, as readPosts hands back
// those of the files beside its folders, and are reported with what the files say: a catalogue named by no language
// then reports its own fault beside the notice it asks for.
func readNotices(folder fs.FS, languages []string) ([]writtenNotice, Faults, Faults) {
	noticeParser := parser.NewParser(postFormat()...)
	expected := map[string]bool{}
	written, unreadable, misplaced := []writtenNotice{}, Faults{}, Faults{}
	for _, language := range append([]string{words.English}, languages...) {
		file := noticeFile(privacyNotice, language)
		expected[path.Base(file)] = true
		data, err := fs.ReadFile(folder, file)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			misplaced = append(misplaced, unreadFault(file, err))
		case err != nil:
			unreadable = append(unreadable, unreadFault(file, err))
		default:
			notice, faults := readNotice(noticeParser, file, language, data)
			written = append(written, notice)
			unreadable = append(unreadable, faults...)
		}
	}
	entries, unreadFolder := readFolder(folder, noticesFolder)
	unreadable = append(unreadable, unreadFolder...)
	return written, unreadable, append(misplaced, strayNotices(entries, expected)...)
}

// readNotice reads a notice's file in a language: its front matter strictly, its body once.
func readNotice(noticeParser parser.Parser, file, language string, data []byte) (writtenNotice, Faults) {
	parts, faults := splitPost(file, data)
	if len(faults) > 0 {
		// a notice read with faults is never inspected, since its faults end the load
		var unread writtenNotice
		return unread, faults
	}
	notice, document, faults := decodeStrictly[Notice](file, parts.frontMatter)
	notice.Body = Markdown{Source: parts.body, Tree: noticeParser.Parse(text.NewReader(parts.body))}
	return writtenNotice{file: file, language: language, notice: notice, frontMatter: document, bodyLine: parts.bodyLine}, faults
}

// strayNotices are the faults of the notices' folder's entries no notice is read from: a notice in a language the site
// has no words for, and anything else.
func strayNotices(entries []fs.DirEntry, expected map[string]bool) Faults {
	faults := Faults{}
	for _, entry := range entries {
		name := entry.Name()
		file := path.Join(noticesFolder, name)
		stem, isMarkdown := strings.CutSuffix(name, markdownEnding)
		noticeName, _, _ := strings.Cut(stem, noticeLanguageJoint)
		switch {
		case expected[name]:
		case isMarkdown && noticeName == privacyNotice && !entry.IsDir():
			faults = append(faults, fileFault(file, FaultNoWords, noWordsProblem))
		default:
			faults = append(faults, fileFault(file, FaultStrayFile, strayNoticeProblem))
		}
	}
	return faults
}

// inspectNotices checks each notice: its title and line, and its body as a post's is, holding no picture, no widget
// and no link inside the site, which only a post's folder and the site's paths serve. It hands back the notices by
// their language.
func inspectNotices(folder fs.FS, site WebAddress, written []writtenNotice) (map[string]Notice, Faults) {
	notices, faults := map[string]Notice{}, Faults{}
	for _, notice := range written {
		inspection := &inspection{file: notice.file, places: indexPlaces(&notice.notice, notice.frontMatter), faults: nil}
		inspection.requireLine(&notice.notice.Title)
		inspection.requireLine(&notice.notice.Description)
		body := writtenBody{body: notice.notice.Body, firstLine: notice.bodyLine, folder: folder, place: noticesFolder, site: site}
		shown, links := inspectBody(inspection, body)
		for _, name := range slices.Sorted(maps.Keys(shown.named)) {
			inspection.add(wholeFile(), FaultMisplacedBlock, noticePictureProblem, name)
		}
		for _, widget := range shown.widgets {
			inspection.addAtLine(widget.Line, FaultMisplacedBlock, noticeWidgetProblem, widget.Widget.Name)
		}
		inside := slices.SortedFunc(maps.Values(links), func(first, second WrittenLink) int { return cmp.Compare(first.Line, second.Line) })
		for _, link := range inside {
			inspection.addAtLine(link.Line, FaultNotAnAddress, noticeLinkProblem, link.Link.Path)
		}
		faults = slices.Concat(faults, inspection.faults, inspectCharacters(notice.file, notice.frontMatter))
		notices[notice.language] = notice.notice
	}
	return notices, faults
}
