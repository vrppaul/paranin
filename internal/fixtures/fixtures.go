// Package fixtures is the tests' one way to the fixtures the packages' tests share (.claude/rules/tests.md), so no
// test writes a path that climbs out of its package. Tests alone import it (depguard's tests-alone-read-fixtures);
// a test of a package it imports reaches it from an external test package.
package fixtures

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vrppaul/paranin/internal/alert"
	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixturesite"
	"github.com/vrppaul/paranin/internal/routes"
	"github.com/vrppaul/paranin/internal/typst"
)

// Where the fixtures live, from the module's root, the file the root is known by, and who may write a changed file of
// a copy and a folder made in it
const (
	moduleFile = "go.mod"
	fileMode   = 0o600
	folderMode = 0o700
)

// ContentFolder is the folder of the fixture content: a profile, the site's words, a post published and a draft, and
// a series.
func ContentFolder(test *testing.T) string {
	return filepath.Join(moduleRoot(test), fixturesite.ContentFolder)
}

// BuildFolder is the folder of the build's fixture: a manifest naming the site's entry, the chunks it imports, two
// deep and one of them twice, and the code of the widget the fixture post shows, ReadingPace, which the entry imports
// lazily; the file each was built into, with the stylesheets each imports and a font the entry's stylesheet loads; and
// the widget's props' schema, as the build writes it from web/tests/widgets/ReadingPace.props.ts.
func BuildFolder(test *testing.T) string {
	return filepath.Join(moduleRoot(test), fixturesite.BuildFolder)
}

// DrawnFolder is the folder of the drawn fixture: a manifest naming a card of each page of the fixture content that a
// preview shows, at the fixture's day and after, the résumé's a file of its own and every other page's one file they
// share, and the CV, a file that opens as a PDF does; and a file the manifest names not.
func DrawnFolder(test *testing.T) string {
	return filepath.Join(moduleRoot(test), fixturesite.DrawnFolder)
}

// The page whose card in the drawn fixture DrawnWith names for every page it adds
const sharedCardPage = "/blog"

// DrawnWith is a copy of the drawn fixture whose manifest names a card for each page too, by the path it is served at:
// the pages of the posts a test adds, which a release holds to their cards.
func DrawnWith(test *testing.T, paths ...string) string {
	test.Helper()
	folder := Copy(test, DrawnFolder(test))
	root := openFolder(test, folder)
	written, err := root.ReadFile(assets.DrawnManifest)
	if err != nil {
		test.Fatalf("read the drawn folder's manifest: %v", err)
	}
	var manifest assets.Manifest
	if err := json.Unmarshal(written, &manifest); err != nil {
		test.Fatalf("decode the drawn folder's manifest: %v", err)
	}
	for _, path := range paths {
		manifest.Cards[path] = manifest.Cards[sharedCardPage]
	}
	rewritten, err := json.Marshal(manifest)
	if err != nil {
		test.Fatalf("write the drawn folder's manifest: %v", err)
	}
	writeAt(test, root, assets.DrawnManifest, string(rewritten))
	return folder
}

// InModule is a path from the module's root made whole, for a test that reads a folder of the repository itself, as the
// faces Typst sets the templates in, which a drawing is held to as the build draws it.
//
//wrapper:names a path of the repository a test reads, whatever folder go test runs it in
func InModule(test *testing.T, fromRoot string) string {
	return filepath.Join(moduleRoot(test), fromRoot)
}

// TypstProgram is the Typst found on the path, set in the repository's faces, as the build runs it; the test ends where
// there is none, or one of another version.
func TypstProgram(test *testing.T) typst.Program {
	test.Helper()
	program, err := typst.NewProgram(test.Context(), typst.ProgramName, InModule(test, typst.FacesFolder))
	if err != nil {
		test.Fatalf("NewProgram(%s) = %v, want a program; install it with go run ./scripts/typst", typst.ProgramName, err)
	}
	return program
}

// Site is the site of a snapshot, at the address its profile gives.
//
//wrapper:names the site every face's test writes its pages and sessions for
func Site(snapshot *content.Snapshot) routes.Site {
	return routes.New(snapshot.Profile.Site.BaseURL, snapshot.Profile.Site.TagAuthority, snapshot.TranslatedInto())
}

// HeadOf is the head of a page a test builds by hand: the page and its title, and what its kind of page holds left
// empty, so a field the head gains reaches no test that has no use for it.
func HeadOf(page document.Page, title []document.Span) document.Head {
	return document.Head{Page: page, Language: "", Title: title, Lead: nil, Kind: EmptyKindOf(page)}
}

// KindOf is what the head of a page holds of its own, of the kind a test expects it to be; the test stops where the
// head is of another kind.
func KindOf[Kind document.HeadKind](test *testing.T, head document.Head) Kind {
	test.Helper()
	kind, isKind := head.Kind.(Kind)
	if !isKind {
		test.Fatalf("the head of %+v holds %T, want %T", head.Page, head.Kind, kind)
	}
	return kind
}

// EmptyKindOf is what the head of a page holds, all of it empty: the one table of which kind of head a kind of page
// has, a tab of a page and a tab filtered by a word having a kind of their own, and the index's, which holds nothing,
// for no page.
func EmptyKindOf(page document.Page) document.HeadKind {
	switch {
	case page.Tab != "" && page.Filter != "":
		return document.HeadView{Subtitle: nil, Description: nil, Feeds: nil}
	case page.Tab != "":
		return document.HeadTab{Description: nil, Feeds: nil}
	}
	return wholePageKinds()[page.Kind]
}

// wholePageKinds is the kind of head each kind of page shown whole has.
func wholePageKinds() map[document.PageKind]document.HeadKind {
	return map[document.PageKind]document.HeadKind{
		document.PageNone:       document.HeadIndex{},
		document.PageIndex:      document.HeadIndex{},
		document.PageResume:     EmptyResume(),
		document.PageProject:    EmptyProject(),
		document.PagePost:       EmptyPost(),
		document.PageBlog:       EmptyList(),
		document.PageBlogSeries: EmptyList(),
		document.PageContact:    EmptyContact(),
		document.PageCV:         document.HeadCV{Role: document.Parts{List: nil}, Location: nil},
		document.PageNotice:     document.HeadNotice{Description: nil},
	}
}

// EmptyContact is what the contact page's head holds, all of it empty, for a test to fill the part it reads.
func EmptyContact() document.HeadContact {
	return document.HeadContact{Description: nil, FormLead: nil}
}

// EmptyResume is what the résumé's head holds, all of it empty, for a test to fill the part it reads.
func EmptyResume() document.HeadResume {
	return document.HeadResume{Greeting: "", Role: document.Parts{List: nil}, Location: nil, Description: nil, Feeds: nil, Latest: nil, Ways: nil}
}

// EmptyProject is what a project's head holds, all of it empty, for a test to fill the part it reads.
func EmptyProject() document.HeadProject {
	return document.HeadProject{
		Subtitle: nil, Description: nil,
		Project: document.Project{
			Repository: nil, Install: "", Alternatives: nil, Stack: nil, Release: nil, Licence: "", Series: nil, Others: nil,
			Contact: document.Contact{Title: nil, Mail: document.Mail{Address: ""}},
			Labels:  document.ProjectLabels{Install: "", Stack: "", Release: "", Licence: ""},
		},
	}
}

// EmptyPost is what a post's head holds, all of it empty but that the lists name the post, for a test to fill the part
// it reads.
func EmptyPost() document.HeadPost {
	return document.HeadPost{
		Number: 0, Filters: nil, Version: nil,
		Place:       document.PostPlace{Series: nil, Neighbours: document.Neighbours{Before: nil, After: nil}, Discussions: nil, Listed: true},
		Description: nil, Feeds: nil, Languages: nil,
	}
}

// EmptyList is what the blog's list's head holds, all of it empty, for a test to fill the part it reads.
func EmptyList() document.HeadList {
	return document.HeadList{Subtitle: nil, Filters: nil, Description: nil, Feeds: nil}
}

// RolesAlone is an experience a test builds by hand: its roles alone, under an empty head, with no end.
func RolesAlone(roles ...document.Entry) document.Experience {
	return document.Experience{Head: document.ExperienceHead{Line: nil, Technologies: nil, AllRoles: nil}, Roles: roles, End: nil}
}

// LatestPost is a post out a test hands the résumé's latest posts: titled by its slug, out days before the tests' day.
func LatestPost(slug string, daysBefore int) document.LatestPost {
	tile := document.PostTile{
		Title: []document.Span{document.Text{Text: slug}}, Lead: nil, Part: nil, Series: nil,
		SeriesGroup: document.Anchor{Page: document.PageOf(document.PageNone), Name: ""}, Tags: nil, Releases: document.NoReleases(),
	}
	return document.LatestPost{Out: document.PostOut{Page: document.PostPage(slug), Published: fixturesite.Day().AddDate(0, 0, -daysBefore)}, PostTile: tile}
}

// TabPhrases are the phrases of a document a face that shows it tab by tab (document.TabsOf) must show, as the page
// and the TUI show it: the head's; on an opening with a brief, the brief's facts and the ways to reach the author; then
// every tab's blocks, each past the opening under its title.
func TabPhrases(composed document.Document) []string {
	tabs := document.TabsOf(composed)
	blocks := slices.Clone(tabs.Opening.Blocks)
	if briefed := tabs.Opening.Brief; briefed != nil {
		blocks = append(blocks, briefed.Brief, document.Facts{Kind: document.FactsWays, List: briefed.Ways})
	}
	for _, tab := range tabs.Rest {
		blocks = append(blocks, document.Section{Title: tab.Title, Name: "", Blocks: tab.Blocks})
	}
	return document.Phrases(document.Document{Head: composed.Head, Blocks: blocks})
}

// DocumentOf is the document among documents that is a page, or the test's end where none is.
func DocumentOf(test *testing.T, documents []document.Document, page document.Page) document.Document {
	test.Helper()
	for _, found := range documents {
		if found.Head.Page == page {
			return found
		}
	}
	test.Fatalf("no document is the page %+v", page)
	return document.Document{Head: HeadOf(page, nil), Blocks: nil}
}

// LoadedContent is the fixture content, loaded.
//
//wrapper:names the fixture content every package's test reads
func LoadedContent(test *testing.T) *content.Snapshot {
	test.Helper()
	return LoadedFrom(test, ContentFolder(test))
}

// WithTwoProjectPages is the fixture content, loaded, with a second featured project, of a page of its own, after
// tidy-tool, though its slug sorts before it: tame-tool, of a name, a tagline and a language, so a project's page has
// another to lead to.
func WithTwoProjectPages(test *testing.T) *content.Snapshot {
	test.Helper()
	// the second project's slug, which is its name too
	const tameTool = "tame-tool"
	tame := content.Project{
		Slug: tameTool, Name: tameTool, Level: content.ProjectFeatured, InCV: content.CVWhole, Tagline: "Tames files.", Description: "", Language: "Go",
		Stack: nil, Repo: "", Install: nil, Release: nil, Licence: "", Sections: nil, Details: nil,
	}
	snapshot := *LoadedContent(test)
	snapshot.Profile.Projects.List = append(slices.Clone(snapshot.Profile.Projects.List), tame)
	return &snapshot
}

// LoadedFrom is the content of a folder, loaded: the fixture's, or a copy of it a test changed.
func LoadedFrom(test *testing.T, folder string) *content.Snapshot {
	test.Helper()
	snapshot, err := content.Load(os.DirFS(folder))
	if err != nil {
		test.Fatalf("load the content of %s: %v", folder, err)
	}
	return snapshot
}

// LoadedBuild is the build's fixture, loaded.
func LoadedBuild(test *testing.T) *assets.Build {
	test.Helper()
	build, err := assets.Load(os.DirFS(BuildFolder(test)))
	if err != nil {
		test.Fatalf("load the build's fixture: %v", err)
	}
	return build
}

// LoadedDrawn is the drawn fixture, loaded.
func LoadedDrawn(test *testing.T) *assets.Drawn {
	test.Helper()
	drawn, err := assets.LoadDrawn(os.DirFS(DrawnFolder(test)))
	if err != nil {
		test.Fatalf("load the drawn fixture: %v", err)
	}
	return drawn
}

// moduleRoot is the folder of the module: the nearest above the test's own folder, where go test runs it, that
// holds go.mod.
func moduleRoot(test *testing.T) string {
	test.Helper()
	folder, err := os.Getwd()
	if err != nil {
		test.Fatalf("find the test's folder: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(folder, moduleFile)); err == nil {
			return folder
		}
		parent := filepath.Dir(folder)
		if parent == folder {
			test.Fatalf("no folder above the test's holds %s", moduleFile)
		}
		folder = parent
	}
}

// Copy is a copy of a fixture's folder on disk, which a test may change, gone when the test ends.
func Copy(test *testing.T, fixture string) string {
	test.Helper()
	folder := test.TempDir()
	if err := os.CopyFS(folder, os.DirFS(fixture)); err != nil {
		test.Fatalf("copy %s: %v", fixture, err)
	}
	return folder
}

// The name of a test's unix socket and the pattern of its folder, short, as the system's folder for temporary files
// is, where a test's own folder may pass the 108 bytes a unix socket's path may take
const (
	socketName          = "keep.sock"
	socketFolderPattern = "socket"
)

// SocketIn is the path of a unix socket in a short folder of the test's own, gone when the test ends; no socket is
// there yet.
func SocketIn(test *testing.T) string {
	test.Helper()
	folder, err := os.MkdirTemp("", socketFolderPattern)
	if err != nil {
		test.Fatalf("make a folder for a socket: %v", err)
	}
	test.Cleanup(func() { _ = os.RemoveAll(folder) })
	return filepath.Join(folder, socketName)
}

// ReplaceIn writes the first of a text in a file of a folder as another; the text must be there. The file is read
// and written inside the folder, opened as a root, so no path leads out of it, and it is written at the time the
// test's clock says, which a test in synctest's bubble sets, whatever the file system's own clock and its steps.
func ReplaceIn(test *testing.T, folder, file, original, replacement string) {
	test.Helper()
	root := openFolder(test, folder)
	written, err := root.ReadFile(file)
	if err != nil {
		test.Fatalf("read %s: %v", file, err)
	}
	changed := strings.Replace(string(written), original, replacement, 1)
	if changed == string(written) {
		test.Fatalf("%s holds no %q", file, original)
	}
	writeAt(test, root, file, changed)
}

// WriteIn writes a file of a folder whole, as ReplaceIn writes it: inside the folder, at the time the test's clock
// says; the folders it stands in are made where they are missing.
func WriteIn(test *testing.T, folder, file, text string) {
	test.Helper()
	root := openFolder(test, folder)
	if err := root.MkdirAll(filepath.Dir(file), folderMode); err != nil {
		test.Fatalf("make the folders of %s: %v", file, err)
	}
	writeAt(test, root, file, text)
}

// FilesIn are the names of the files of a folder, in order.
func FilesIn(test *testing.T, folder string) []string {
	test.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		test.Fatalf("list %q: %v", folder, err)
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// How a test writes a moment, as a post's front matter writes when it was published: to the minute, with its zone
const momentLayout = "2006-01-02T15:04Z07:00"

// MomentOf is a moment as a test writes it, as front matter does, or the test's end where it does not read.
func MomentOf(test *testing.T, written string) time.Time {
	test.Helper()
	moment, err := time.Parse(momentLayout, written)
	if err != nil {
		test.Fatalf("read the moment %q: %v", written, err)
	}
	return moment
}

// KeepFolder leaves a folder as it is: the change of a test's case that changes nothing.
func KeepFolder(*testing.T, string) {}

// RemoveIn takes a file of a folder away, inside the folder, as ReplaceIn writes one.
func RemoveIn(test *testing.T, folder, file string) {
	test.Helper()
	if err := openFolder(test, folder).Remove(file); err != nil {
		test.Fatalf("remove %s: %v", file, err)
	}
}

// openFolder is a folder opened as a root, closed when the test ends.
func openFolder(test *testing.T, folder string) *os.Root {
	test.Helper()
	root, err := os.OpenRoot(folder)
	if err != nil {
		test.Fatalf("open %s: %v", folder, err)
	}
	test.Cleanup(func() { closeFolder(test, root) })
	return root
}

// writeAt writes a file of a root at the time the test's clock says.
func writeAt(test *testing.T, root *os.Root, file, text string) {
	test.Helper()
	if err := root.WriteFile(file, []byte(text), fileMode); err != nil {
		test.Fatalf("write %s: %v", file, err)
	}
	now := time.Now()
	if err := root.Chtimes(file, now, now); err != nil {
		test.Fatalf("set the time of %s: %v", file, err)
	}
}

func closeFolder(test *testing.T, root *os.Root) {
	if err := root.Close(); err != nil {
		test.Errorf("close %s: %v", root.Name(), err)
	}
}

// RecordedLog hands each record a logger writes to a channel, so a test reads what a server or the site logs by its
// values, not by its words. Their loggers add no attribute or group of their own, so neither is kept.
type RecordedLog struct {
	Records chan<- slog.Record
}

func (RecordedLog) Enabled(context.Context, slog.Level) bool { return true }

func (recorded RecordedLog) Handle(_ context.Context, record slog.Record) error {
	recorded.Records <- record.Clone()
	return nil
}

func (recorded RecordedLog) WithAttrs([]slog.Attr) slog.Handler { return recorded }

func (recorded RecordedLog) WithGroup(string) slog.Handler { return recorded }

// ErrorCounter is a log handler that counts the records of the level Error and above, and keeps nothing else, so a test
// reads how many faults a part logged, never their words.
type ErrorCounter struct {
	Count *atomic.Int32
}

func (ErrorCounter) Enabled(context.Context, slog.Level) bool { return true }

func (counter ErrorCounter) Handle(_ context.Context, record slog.Record) error {
	if record.Level >= slog.LevelError {
		counter.Count.Add(1)
	}
	return nil
}

func (counter ErrorCounter) WithAttrs([]slog.Attr) slog.Handler { return counter }

func (counter ErrorCounter) WithGroup(string) slog.Handler { return counter }

// Telling is one thing a part told its teller: how, and the key it told it by.
type Telling struct {
	Way TellingWay
	Key string
}

// TellingWay is how a part told an alert: once, fired or resolved.
type TellingWay string

const (
	ToldOnce TellingWay = "once"
	Fired    TellingWay = "fired"
	Resolved TellingWay = "resolved"
)

// RecordedTeller is a teller of every way a part tells the owner, which keeps what it is told, so a test reads what a
// part told by its keys, never by its words.
type RecordedTeller struct {
	mutex    sync.Mutex
	tellings []Telling
}

// NewRecordedTeller is a teller that has been told nothing yet.
func NewRecordedTeller() *RecordedTeller {
	return &RecordedTeller{mutex: sync.Mutex{}, tellings: nil}
}

func (teller *RecordedTeller) Once(_ context.Context, told alert.Alert) {
	teller.keep(Telling{Way: ToldOnce, Key: told.Key})
}

func (teller *RecordedTeller) Fire(_ context.Context, problem alert.Alert) {
	teller.keep(Telling{Way: Fired, Key: problem.Key})
}

func (teller *RecordedTeller) Resolve(_ context.Context, key string) {
	teller.keep(Telling{Way: Resolved, Key: key})
}

// keep keeps one telling.
func (teller *RecordedTeller) keep(told Telling) {
	teller.mutex.Lock()
	defer teller.mutex.Unlock()
	teller.tellings = append(teller.tellings, told)
}

// Tellings are what the teller was told so far, in order.
func (teller *RecordedTeller) Tellings() []Telling {
	teller.mutex.Lock()
	defer teller.mutex.Unlock()
	return slices.Clone(teller.tellings)
}
