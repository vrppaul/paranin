package content

import (
	"slices"
	"testing"
)

// A notice that loads in place of the fixture's own in English, which a case writes changed: its body's lines are the
// file's 5th to 9th
const sampleNotice = `---
title: Privacy
description: What the site keeps.
---
I keep little.

## Logs

Kept a while.
`

// Where the fixture's privacy notice is written in English and in Russian
const (
	englishNoticeFile = "notices/privacy.en.md"
	russianNoticeFile = "notices/privacy.ru.md"
)

// The privacy notice, which the contact form leads to, loads in every language the site has words for, by its name,
// with its own title and its body parsed.
func TestThePrivacyNoticeLoadsInEachLanguageOfTheSite(test *testing.T) {
	snapshot, err := Load(fixtureFolder(test))
	if err != nil {
		test.Fatalf("Load of the fixture = %v, want no error", err)
	}
	for _, edition := range snapshot.Editions() {
		held := slices.IndexFunc(edition.Notices, func(notice Notice) bool {
			return notice.Name == PrivacyNotice && notice.Title != "" && notice.Body.Tree.ChildCount() > 0
		})
		if held < 0 {
			test.Errorf("the notices in %q = %+v, want the privacy notice among them with its title and body", edition.Words.Tag(), edition.Notices)
		}
	}
}

func TestEveryFaultOfANoticeStandsAtItsPlace(test *testing.T) {
	cases := []struct {
		name        string
		file        string
		original    string
		replacement string
		want        placedFault
	}{
		{name: "a notice with no title", file: englishNoticeFile, original: "title: Privacy", replacement: `title: ""`, want: placedFault{file: englishNoticeFile, field: "title", line: 2, kind: FaultEmpty}},
		{name: "a notice with no line", file: englishNoticeFile, original: "description: What the site keeps.\n", replacement: "", want: placedFault{file: englishNoticeFile, field: "description", line: 2, kind: FaultEmpty}},
		{name: "a key no notice takes", file: englishNoticeFile, original: "title: Privacy", replacement: "title: Privacy\nstatus: published", want: placedFault{file: englishNoticeFile, field: "", line: 0, kind: FaultMisshapen}},
		{name: "a notice with no front matter", file: englishNoticeFile, original: "---\ntitle: Privacy\ndescription: What the site keeps.\n---\n", replacement: "", want: placedFault{file: englishNoticeFile, field: "", line: 1, kind: FaultNoFrontMatter}},
		{name: "a heading of the title's level", file: englishNoticeFile, original: "## Logs", replacement: "# Logs", want: placedFault{file: englishNoticeFile, field: "", line: 7, kind: FaultTitleLevel}},
		{name: "a picture", file: englishNoticeFile, original: "Kept a while.", replacement: "![A lock](lock.png)", want: placedFault{file: englishNoticeFile, field: "", line: 9, kind: FaultMisplacedBlock}},
		{name: "a widget", file: englishNoticeFile, original: "Kept a while.", replacement: "```widget Cache\nalt: A cache.\n```", want: placedFault{file: englishNoticeFile, field: "", line: 9, kind: FaultMisplacedBlock}},
		{name: "a link inside the site", file: englishNoticeFile, original: "Kept a while.", replacement: "Kept a [while](/contact).", want: placedFault{file: englishNoticeFile, field: "", line: 9, kind: FaultNotAnAddress}},
		{name: "a notice named in capitals", file: "notices/Terms.en.md", original: "title: Privacy", replacement: "title: Terms", want: placedFault{file: "notices/Terms.en.md", field: "", line: 0, kind: FaultNotASlug}},
		{name: "a notice in a language of no words", file: "notices/privacy.de.md", original: "title: Privacy", replacement: "title: Privacy", want: placedFault{file: "notices/privacy.de.md", field: "", line: 0, kind: FaultNoWords}},
		{name: "a notice with no translation", file: "notices/terms.en.md", original: "title: Privacy", replacement: "title: Terms", want: placedFault{file: "notices/terms.ru.md", field: "", line: 0, kind: FaultEmpty}},
		{name: "a translation of no notice", file: "notices/terms.ru.md", original: "title: Privacy", replacement: "title: Условия", want: placedFault{file: "notices/terms.ru.md", field: "", line: 0, kind: FaultNoOriginal}},
		{name: "a file of no notice", file: "notices/README.txt", original: "title: Privacy", replacement: "title: Read me", want: placedFault{file: "notices/README.txt", field: "", line: 0, kind: FaultStrayFile}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			written := sampleWith(test, sampleNotice, testCase.original, testCase.replacement)
			faults := faultsOf(test, writtenFile(fixtureFolder(test), testCase.file, written))
			if !slices.ContainsFunc(faults, func(fault Fault) bool { return placedOf(fault) == testCase.want }) {
				test.Errorf("faults with %s at %s = %q, want one at %+v", testCase.replacement, testCase.file, faults, testCase.want)
			}
		})
	}
}

// The site holds the privacy notice, which the contact form leads to, in English, and every notice in each language it
// has words for, since each language's pages lead to their own: a notice missing is a fault of the file it lacks.
func TestANoticeMissingIsAFaultOfTheFileTheSiteLacks(test *testing.T) {
	for _, file := range []string{englishNoticeFile, russianNoticeFile} {
		test.Run(file, func(test *testing.T) {
			faults := faultsOf(test, withoutFile(fixtureFolder(test), file))
			want := placedFault{file: file, field: "", line: 0, kind: FaultEmpty}
			if !slices.ContainsFunc(faults, func(fault Fault) bool { return placedOf(fault) == want }) {
				test.Errorf("faults with no %s = %q, want one at %+v", file, faults, want)
			}
		})
	}
}
