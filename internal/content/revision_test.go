package content

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// A revision that loads beside the fixture's post, published on the 10th and updated on the 12th, which a case writes
// changed: the version of the 11th, its body's line the file's 5th
const sampleRevision = `---
title: Reading slowly, the second time
description: A lead since rewritten.
---
A text since rewritten.
`

// Where a case writes the sample revision unless it names another place, and the fixture's own revision
const (
	sampleRevisionFile  = "posts/reading-slowly/revisions/2026-11-11.en.md"
	fixtureRevisionName = "2026-11-10"
	fixtureRevisions    = "posts/reading-slowly/revisions"
)

// revisionFields are the fields of a loaded revision a test reads.
type revisionFields struct {
	Name        string
	Day         string
	Title       string
	Description string
}

// A post's revisions load from its folder oldest first, each by the day its version came out, as its file's name
// writes it, with the title, the lead and the body that version had.
func TestAPostsRevisionsLoadOldestFirstWithTheirOwnText(test *testing.T) {
	snapshot, err := Load(writtenFile(fixtureFolder(test), sampleRevisionFile, sampleRevision))
	if err != nil {
		test.Fatalf("Load = %v, want no error", err)
	}
	post := postNamed(test, snapshot, "", fixturePostSlug)
	got := []revisionFields{}
	for _, revision := range post.Revisions {
		got = append(got, revisionFields{
			Name: revision.Day.Written(), Day: revision.Day.Start().Format(time.DateOnly), Title: revision.Title, Description: revision.Description,
		})
	}
	want := []revisionFields{
		{Name: fixtureRevisionName, Day: fixtureRevisionName, Title: "Slow reading", Description: "Why a page read twice is read once, first said."},
		{Name: "2026-11-11", Day: "2026-11-11", Title: "Reading slowly, the second time", Description: "A lead since rewritten."},
	}
	if !slices.Equal(got, want) {
		test.Errorf("the revisions of %s = %+v, want %+v", fixturePostSlug, got, want)
	}
	if last := post.Revisions[len(post.Revisions)-1]; !bytes.Equal(last.Body.Source, []byte("A text since rewritten.\n")) {
		test.Errorf("the newest revision's body = %q, want the text after its front matter", last.Body.Source)
	}
}

// Every fault of a revision stands at its file, and at its field or its line where it names one; a revision is held to
// what a post's text is held to, and to a day from the post's first version's on and before its current version's.
func TestEveryFaultOfARevisionStandsAtItsPlace(test *testing.T) {
	cases := []struct {
		name        string
		file        string
		original    string
		replacement string
		want        placedFault
	}{
		{name: "raw HTML", file: sampleRevisionFile, original: "A text since rewritten.", replacement: "<b>A text</b>.", want: placedFault{file: sampleRevisionFile, field: "", line: 5, kind: FaultRawHTML}},
		{name: "a link to no address", file: sampleRevisionFile, original: "A text since rewritten.", replacement: "A [text](p/tidy-tool).", want: placedFault{file: sampleRevisionFile, field: "", line: 5, kind: FaultNotAnAddress}},
		{name: "a picture of no file", file: sampleRevisionFile, original: "A text since rewritten.", replacement: "![A page](missing.png)", want: placedFault{file: sampleRevisionFile, field: "", line: 5, kind: FaultUnreadable}},
		{name: "no title", file: sampleRevisionFile, original: "title: Reading slowly, the second time\n", replacement: "", want: placedFault{file: sampleRevisionFile, field: "title", line: 2, kind: FaultEmpty}},
		{name: "no description", file: sampleRevisionFile, original: "description: A lead since rewritten.\n", replacement: "", want: placedFault{file: sampleRevisionFile, field: "description", line: 2, kind: FaultEmpty}},
		{name: "a field of the post's", file: sampleRevisionFile, original: "title:", replacement: "id: 1\ntitle:", want: placedFault{file: sampleRevisionFile, field: "", line: 0, kind: FaultMisshapen}},
		{name: "an escape in a field", file: sampleRevisionFile, original: "title: Reading slowly, the second time", replacement: `title: "Reading \e[2J"`, want: placedFault{file: sampleRevisionFile, field: "title", line: 2, kind: FaultActedOnCharacter}},
		{name: "a day before the post was published", file: "posts/reading-slowly/revisions/2026-10-01.en.md", original: "title:", replacement: "title:", want: placedFault{file: "posts/reading-slowly/revisions/2026-10-01.en.md", field: "", line: 0, kind: FaultTooEarly}},
		{name: "the current version's day", file: "posts/reading-slowly/revisions/2026-11-12.en.md", original: "title:", replacement: "title:", want: placedFault{file: "posts/reading-slowly/revisions/2026-11-12.en.md", field: "", line: 0, kind: FaultTooLate}},
		{name: "a day after the current version's", file: "posts/reading-slowly/revisions/2026-11-13.en.md", original: "title:", replacement: "title:", want: placedFault{file: "posts/reading-slowly/revisions/2026-11-13.en.md", field: "", line: 0, kind: FaultTooLate}},
		{name: "a name of no day", file: "posts/reading-slowly/revisions/first.en.md", original: "title:", replacement: "title:", want: placedFault{file: "posts/reading-slowly/revisions/first.en.md", field: "", line: 0, kind: FaultNotADay}},
		{name: "a day of no calendar", file: "posts/reading-slowly/revisions/2026-11-31.en.md", original: "title:", replacement: "title:", want: placedFault{file: "posts/reading-slowly/revisions/2026-11-31.en.md", field: "", line: 0, kind: FaultNotADay}},
		{name: "a revision in a language of no words", file: "posts/reading-slowly/revisions/2026-11-11.de.md", original: "title:", replacement: "title:", want: placedFault{file: "posts/reading-slowly/revisions/2026-11-11.de.md", field: "", line: 0, kind: FaultNoWords}},
		{name: "a revision in a language the post is not in", file: "posts/notes-on-tools/revisions/2026-11-11.ru.md", original: "title:", replacement: "title:", want: placedFault{file: "posts/notes-on-tools/revisions/2026-11-11.ru.md", field: "", line: 0, kind: FaultNoOriginal}},
		{name: "a translation's revision before the translation", file: "posts/reading-slowly/revisions/2026-11-11.ru.md", original: "title:", replacement: "title:", want: placedFault{file: "posts/reading-slowly/revisions/2026-11-11.ru.md", field: "", line: 0, kind: FaultTooEarly}},
		{name: "a folder among the revisions", file: "posts/reading-slowly/revisions/old/2026-11-11.en.md", original: "title:", replacement: "title:", want: placedFault{file: "posts/reading-slowly/revisions/old", field: "", line: 0, kind: FaultStrayFile}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := sampleWith(test, sampleRevision, testCase.original, testCase.replacement)
			faults := faultsOf(test, writtenFile(fixtureFolder(test), testCase.file, written))
			if !slices.ContainsFunc(faults, func(fault Fault) bool { return placedOf(fault) == testCase.want }) {
				test.Errorf("faults with %q at %s = %q, want one at %+v", testCase.replacement, testCase.file, faults, testCase.want)
			}
		})
	}
}

// A post's revisions are a folder of its own: a file in its place is a fault of the post's folder.
func TestARevisionsFileInPlaceOfItsFolderIsAFault(test *testing.T) {
	faults := faultsOf(test, writtenFile(fixtureFolder(test), "posts/notes-on-tools/revisions", sampleRevision))
	want := placedFault{file: "posts/notes-on-tools/revisions", field: "", line: 0, kind: FaultUnreadable}
	if !slices.ContainsFunc(faults, func(fault Fault) bool { return placedOf(fault) == want }) {
		test.Errorf("faults with a file of revisions = %q, want one at %+v", faults, want)
	}
}

// A picture a revision alone shows is a part of its post, served with it: the post's folder keeps it for the older
// version that shows it.
func TestAPictureARevisionAloneShowsIsAPartOfItsPost(test *testing.T) {
	folder := writtenFile(fixtureFolder(test), sampleRevisionFile, sampleWith(test, sampleRevision, "A text since rewritten.", "![A page](earlier.png)"))
	folder = writtenFile(folder, "posts/reading-slowly/earlier.png", string(fixturePicture(test)))
	snapshot, err := Load(folder)
	if err != nil {
		test.Fatalf("Load with a picture a revision alone shows = %v, want no error", err)
	}
	if _, isShown := postNamed(test, snapshot, "", fixturePostSlug).Pictures["earlier.png"]; !isShown {
		test.Errorf("the pictures of %s hold no earlier.png, which its revision shows", fixturePostSlug)
	}
}

// A post's version out is dated by the day its text last changed: the day it was updated, where it says one, or else
// the day it was published, in its own zone.
func TestAPostsVersionIsDatedByItsLastChange(test *testing.T) {
	cases := []struct {
		name     string
		original string
		dates    string
		want     string
	}{
		{name: "never updated", original: "published: 2026-11-10T09:00+01:00", dates: "published: 2026-11-10T23:30-02:00", want: "2026-11-10"},
		{name: "updated", original: "published: 2026-11-10T09:00+01:00", dates: "published: 2026-11-10T09:00+01:00\nupdated: 2026-11-14", want: "2026-11-14"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot, err := Load(writtenFile(fixtureFolder(test), samplePostFile, sampleWith(test, samplePost, testCase.original, testCase.dates)))
			if err != nil {
				test.Fatalf("Load = %v, want no error", err)
			}
			day := postNamed(test, snapshot, "", samplePostSlug).VersionDay()
			if got := []string{day.Written(), day.Start().Format(time.DateOnly)}; !slices.Equal(got, []string{testCase.want, testCase.want}) {
				test.Errorf("the version's day with %q = %q, want %q", testCase.dates, got, testCase.want)
			}
		})
	}
}

// The moments the tests take a revision at: the day after the fixture post's current version came out; the next day
// in a zone further east, still late on that version's own day in the post's zone; and the day after a test's rewrite,
// updated on the 20th
const (
	dayAfterTheVersion = "2026-11-13T09:00:00+01:00"
	lateOnTheVersion   = "2026-11-13T00:30:00+02:00"
	dayAfterTheRewrite = "2026-11-21T09:00:00+01:00"
)

// momentOf is a moment as RFC 3339 writes it.
func momentOf(test *testing.T, written string) time.Time {
	test.Helper()
	moment, err := time.Parse(time.RFC3339, written)
	if err != nil {
		test.Fatalf("read the moment %q: %v", written, err)
	}
	return moment
}

// A revision taken of a post holds its version's title, lead and body, under the day the version came out, and loads
// as that version once the post is dated by a later update; a post whose text is its newest revision's already has
// no version to take, though one whose title or lead alone changed has.
func TestARevisionTakenHoldsThePostsVersion(test *testing.T) {
	folderPath := copiedFixture(test)
	post := loadedPost(test, folderPath, "")
	revisionPath, err := TakeRevision(folderPath, post, momentOf(test, dayAfterTheVersion))
	if want := "posts/reading-slowly/revisions/2026-11-12.en.md"; err != nil || revisionPath != want {
		test.Fatalf("TakeRevision(%s) = %q, %v; want a revision at %q", fixturePostSlug, revisionPath, err, want)
	}
	taken := loadedPost(test, folderPath, "").Revisions
	newest := taken[len(taken)-1]
	got := revisionFields{Name: newest.Day.Written(), Day: newest.Day.Start().Format(time.DateOnly), Title: newest.Title, Description: newest.Description}
	want := revisionFields{Name: "2026-11-12", Day: "2026-11-12", Title: post.Title, Description: post.Description}
	if got != want || !bytes.Equal(newest.Body.Source, post.Body.Source) {
		test.Errorf("the revision taken loads as %+v with the body %q, want %+v with the post's", got, newest.Body.Source, want)
	}
}

// A post whose text is its newest revision's already has no version to take, though one whose title or lead alone
// changed has.
func TestAPostWhoseTextIsItsNewestRevisionsHasNoVersionToTake(test *testing.T) {
	cases := []struct {
		name        string
		original    string
		replacement string
		want        error
	}{
		{name: "no change", original: "title: Reading slowly", replacement: "title: Reading slowly", want: errNoChange},
		{name: "the title changed", original: "title: Reading slowly", replacement: "title: Reading slowly, again", want: nil},
		{name: "the lead changed", original: "description: Why a page read twice is read once.", replacement: "description: Why a page read once is read twice.", want: nil},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folderPath := copiedFixture(test)
			if _, err := TakeRevision(folderPath, loadedPost(test, folderPath, ""), momentOf(test, dayAfterTheVersion)); err != nil {
				test.Fatalf("TakeRevision of the first version = %v, want a revision", err)
			}
			postPath := filepath.Join(folderPath, textPath(fixturePostSlug, ""))
			text, err := os.ReadFile(postPath)
			if err != nil || strings.Count(string(text), testCase.original) != 1 {
				test.Fatalf("read %q = %v; want it to hold %q once", postPath, err, testCase.original)
			}
			changed := strings.Replace(string(text), testCase.original, testCase.replacement, 1)
			if err := os.WriteFile(postPath, []byte(changed), 0o600); err != nil {
				test.Fatalf("write %q: %v", postPath, err)
			}
			if _, err := TakeRevision(folderPath, loadedPost(test, folderPath, ""), momentOf(test, dayAfterTheRewrite)); !errors.Is(err, testCase.want) {
				test.Errorf("TakeRevision after %q = %v, want %v", testCase.replacement, err, testCase.want)
			}
		})
	}
}

// copiedFixture is the fixture content copied into a folder of its own, which a revision is taken in.
func copiedFixture(test *testing.T) string {
	test.Helper()
	folderPath := test.TempDir()
	if err := os.CopyFS(folderPath, os.DirFS(fixturePath)); err != nil {
		test.Fatalf("copy the fixture: %v", err)
	}
	return folderPath
}

// loadedPost is the post of the fixture's slug in a folder, as it loads now, in the language it is translated into.
func loadedPost(test *testing.T, folderPath, translation string) Post {
	test.Helper()
	snapshot, err := Load(os.DirFS(folderPath))
	if err != nil {
		test.Fatalf("Load of %q = %v, want no error", folderPath, err)
	}
	return postNamed(test, snapshot, translation, fixturePostSlug)
}

// A translation keeps revisions of its own, taken under its language's name and loaded with it alone, as the original
// keeps its.
func TestATranslationKeepsRevisionsOfItsOwn(test *testing.T) {
	folderPath := copiedFixture(test)
	revisionPath, err := TakeRevision(folderPath, loadedPost(test, folderPath, russian), momentOf(test, dayAfterTheRewrite))
	if want := "posts/reading-slowly/revisions/2026-11-15.ru.md"; err != nil || revisionPath != want {
		test.Fatalf("TakeRevision of the Russian %s = %q, %v; want it written at %q", fixturePostSlug, revisionPath, err, want)
	}
	names := map[string][]string{}
	for _, translation := range []string{"", russian} {
		for _, revision := range loadedPost(test, folderPath, translation).Revisions {
			names[translation] = append(names[translation], revision.Day.Written())
		}
	}
	if want := map[string][]string{"": {fixtureRevisionName}, russian: {"2026-11-15"}}; !reflect.DeepEqual(names, want) {
		test.Errorf("the revisions of %s by language = %q, want %q", fixturePostSlug, names, want)
	}
}

// A post's version is taken the day after it came out at the soonest, as the post's own zone counts the day: one
// version a day, and a change on the version's own day an edit of it.
func TestARevisionIsTakenTheDayAfterItsVersionAtTheSoonest(test *testing.T) {
	cases := []struct {
		name   string
		moment string
	}{
		{name: "the version's own day, late in the post's zone", moment: lateOnTheVersion},
		{name: "before the version", moment: "2026-11-11T09:00:00+01:00"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folderPath := copiedFixture(test)
			revisionPath, err := TakeRevision(folderPath, loadedPost(test, folderPath, ""), momentOf(test, testCase.moment))
			if !errors.Is(err, errSameDay) {
				test.Errorf("TakeRevision at %s = %q, %v; want %v", testCase.moment, revisionPath, err, errSameDay)
			}
			if revisions := loadedPost(test, folderPath, "").Revisions; len(revisions) != 1 {
				test.Errorf("the revisions after a refusal at %s = %d, want the fixture's one", testCase.moment, len(revisions))
			}
		})
	}
}

// A post's front matter as a test of its dating writes it: its lines before where its updated: stands, those after,
// each kept as written, and a moment late on the day after the test's rewrite in a zone further east, still that day
// in the post's
const (
	datedOpening   = "---\ntitle: Reading slowly\npublished: 2026-11-10T09:00+01:00\n"
	datedClosing   = "tags: [reading, terminals]  # the two\ndiscussions:\n  - {site: Lobsters, address: \"https://lobsters.example.test/s/slow\"}\n---\nIts text.\n"
	lateOnTheDayIn = "2026-11-22T00:30:00+02:00"
)

// A post revised is dated as updated on the day it is revised, as its own zone counts the day: its updated: written in
// place of the day it said, quoted or not, a comment after it kept, or on a line of its own after its published: where
// it said none; every other byte as its author wrote it.
func TestARevisedPostIsDatedOnItsDay(test *testing.T) {
	dated := datedOpening + "updated: 2026-11-21\n" + datedClosing
	cases := []struct {
		name    string
		written string
		moment  string
		want    string
	}{
		{name: "a day said", written: datedOpening + "updated: 2026-11-12\n" + datedClosing, moment: dayAfterTheRewrite, want: dated},
		{
			name: "a day quoted, a comment after it", written: datedOpening + "updated: '2026-11-12' # a typo fixed\n" + datedClosing, moment: dayAfterTheRewrite,
			want: datedOpening + "updated: 2026-11-21 # a typo fixed\n" + datedClosing,
		},
		{name: "no day said", written: datedOpening + datedClosing, moment: dayAfterTheRewrite, want: dated},
		{name: "late on the day in a zone further east", written: datedOpening + datedClosing, moment: lateOnTheDayIn, want: dated},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folderPath := copiedFixture(test)
			post := loadedPost(test, folderPath, "")
			postPath := filepath.Join(folderPath, textPath(post.Slug, post.Translation))
			if err := os.WriteFile(postPath, []byte(testCase.written), 0o600); err != nil {
				test.Fatalf("write %q: %v", postPath, err)
			}
			if _, err := TakeRevision(folderPath, post, momentOf(test, testCase.moment)); err != nil {
				test.Fatalf("TakeRevision at %s = %v, want a revision", testCase.moment, err)
			}
			if got, err := os.ReadFile(postPath); err != nil || string(got) != testCase.want {
				test.Errorf("the post taken at %s from %q = %q, %v; want %q", testCase.moment, testCase.written, got, err, testCase.want)
			}
		})
	}
}

// A revision's file is never written over: one there already is refused and kept as it was, not taken away, and the
// post is left as it was, not dated.
func TestARevisionThereAlreadyIsKept(test *testing.T) {
	const kept = "a revision there already"
	folderPath := copiedFixture(test)
	post := loadedPost(test, folderPath, "")
	revisionPath := filepath.Join(folderPath, "posts/reading-slowly/revisions/2026-11-12.en.md")
	postPath := filepath.Join(folderPath, textPath(post.Slug, post.Translation))
	before, err := os.ReadFile(postPath)
	if err != nil {
		test.Fatalf("read the post %q: %v", postPath, err)
	}
	if err := os.WriteFile(revisionPath, []byte(kept), 0o600); err != nil {
		test.Fatalf("write the revision %q: %v", revisionPath, err)
	}
	if _, err := TakeRevision(folderPath, post, momentOf(test, dayAfterTheVersion)); err == nil {
		test.Errorf("TakeRevision over %s = nil, want a fault", revisionPath)
	}
	if written, err := os.ReadFile(revisionPath); err != nil || string(written) != kept {
		test.Errorf("%s holds %q, %v; want %q", revisionPath, written, err, kept)
	}
	if after, err := os.ReadFile(postPath); err != nil || !bytes.Equal(after, before) {
		test.Errorf("%s holds %q, %v; want it as it was, %q", postPath, after, err, before)
	}
}
