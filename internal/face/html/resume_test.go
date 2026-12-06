package html

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	xhtml "golang.org/x/net/html"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
)

// The tags a test finds the résumé's parts by: a list of facts, a fact's label and its value, a numbered list and its
// item, the browser's disclosure and its line, code, a moment, and the bold a path asked for would open
const (
	factListTag    = "dl"
	factLabelTag   = "dt"
	factValueTag   = "dd"
	orderedListTag = "ol"
	listItemTag    = "li"
	disclosureTag  = "details"
	disclosureLine = "summary"
	codeTag        = "code"
	momentTag      = "time"
)

// The role a pane's grid reads as, a group a screen reader names by its heading
const groupRole = "group"

// The address the mail of the résumé's fixtures writes to, and its link
const (
	fixtureMail        = "mira@example.test"
	fixtureMailAddress = "mailto:" + fixtureMail
)

// The résumé's first screen briefs the reader with the first four facts its first section holds, in their order, and
// stands alone: what else that section holds, the facts after the fourth among it, stands on no page.
func TestTheFirstScreenBriefsTheFirstFourFactsAlone(test *testing.T) {
	const (
		// the words of the first section's paragraphs, before its facts and after them
		paragraphBefore = "a paragraph before the facts"
		paragraphAfter  = "a paragraph after the facts"
	)
	facts := []document.Fact{}
	for _, label := range []string{"first", "second", "third", "fourth", "fifth"} {
		facts = append(facts, document.Fact{Label: label, Value: textOf(label + " value")})
	}
	about := document.Section{
		Title: textOf("About"),
		Name:  "",
		Blocks: []document.Block{
			document.Paragraph{Spans: textOf(paragraphBefore)},
			document.Facts{Kind: document.FactsDetails, List: facts},
			document.Paragraph{Spans: textOf(paragraphAfter)},
		},
	}
	main := mainOf(test, fixtureWriter(test).Page(resumeOf(about), blankPerson(), ""))
	wantLabels := []string{"first", "second", "third", "fourth"}
	if labels := textsOf(elementsNamed(main, factLabelTag)); !slices.Equal(labels, wantLabels) {
		test.Errorf("the first screen briefs the facts %q, want %q", labels, wantLabels)
	}
	wantValues := []string{"first value", "second value", "third value", "fourth value"}
	if values := textsOf(elementsNamed(main, factValueTag)); !slices.Equal(values, wantValues) {
		test.Errorf("the first screen briefs the values %q, want %q", values, wantValues)
	}
	shown := textContent(main)
	for _, unwanted := range []string{"fifth value", paragraphBefore, paragraphAfter} {
		if strings.Contains(shown, unwanted) {
			test.Errorf("the first screen shows %q, want no %q in it", shown, unwanted)
		}
	}
}

// The status's mark stands before its words in either state, and a screen reader skips it: the words alone say the
// status.
func TestAScreenReaderReadsTheStatusByItsWordsAlone(test *testing.T) {
	// the words a status says, which a screen reader reads whole
	const statusWords = "not looking"
	cases := []struct {
		name string
		mark document.StatusMark
	}{
		{name: "open to offers", mark: document.StatusMark{Open: true}},
		{name: "not looking", mark: document.StatusMark{Open: false}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			status := document.Fact{Label: "status", Value: []document.Span{testCase.mark, document.Text{Text: statusWords}}}
			about := document.Section{Title: textOf("About"), Name: "", Blocks: []document.Block{document.Facts{Kind: document.FactsDetails, List: []document.Fact{status}}}}
			value := soleElement(test, elementsNamed(mainOf(test, fixtureWriter(test).Page(resumeOf(about), blankPerson(), "")), factValueTag), "the status's value")
			hidden := elementsWhere(value, func(node *xhtml.Node) bool { return attributeOf(node, hiddenAttribute) == hiddenToReader })
			if len(hidden) != 1 || textContent(hidden[0]) == "" {
				test.Errorf("the status's value hides %d parts from a screen reader, want one, its mark", len(hidden))
			}
			if read := strings.TrimSpace(readText(value)); read != statusWords {
				test.Errorf("a screen reader reads the status as %q, want %q", read, statusWords)
			}
		})
	}
}

// The résumé's first screen ends with the blog's latest posts where any is out (DESIGN.md, LatestPosts), a part named
// by the blog's name: the way to the blog's list, then each post in the order handed, newest first, a link to its post
// that holds the day it came out; with none out, nothing of the blog stands.
func TestTheFirstScreenEndsWithTheLatestPosts(test *testing.T) {
	const (
		// the blog's name over its latest posts
		blogName = "blog"
		// how many days before the tests' day the newest post and an older one came out
		newestDaysBefore = 2
		olderDaysBefore  = 13
	)
	about := document.Section{
		Title:  textOf("About"),
		Name:   "",
		Blocks: []document.Block{document.Facts{Kind: document.FactsDetails, List: []document.Fact{{Label: "now", Value: textOf("here")}}}},
	}
	ending := resumeOf(about)
	resume := fixtures.EmptyResume()
	resume.Latest = &document.LatestPosts{
		Title: textOf(blogName),
		All:   document.Link{Target: document.PageOf(document.PageBlog), Spans: textOf("all posts")},
		Posts: []document.LatestPost{fixtures.LatestPost("newest", newestDaysBefore), fixtures.LatestPost("older", olderDaysBefore)},
	}
	ending.Head.Kind = resume
	cases := []struct {
		name     string
		composed document.Document
		named    []string
		links    []string
		days     []string
	}{
		{
			name: "posts out", composed: ending, named: []string{blogName}, links: []string{"/blog", "/blog/newest", "/blog/older"},
			days: []string{daysBeforeTheTestsDay(newestDaysBefore), daysBeforeTheTestsDay(olderDaysBefore)},
		},
		{name: "none out", composed: resumeOf(about), named: []string{}, links: []string{}, days: []string{}},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			root := parsedPage(test, fixtureWriter(test).Page(testCase.composed, blankPerson(), ""))
			main := soleElement(test, elementsNamed(root, mainTag), mainTag)
			named := []string{}
			for _, part := range elementsWhere(main, func(node *xhtml.Node) bool { return hasAttribute(node, labelledByAttribute) }) {
				named = append(named, labelledNameOf(root, part))
			}
			if !slices.Equal(named, testCase.named) {
				test.Errorf("the first screen holds parts named %q, want %q", named, testCase.named)
			}
			if links := addressesOf(main); !slices.Equal(links, testCase.links) {
				test.Errorf("the first screen leads to %q, want %q", links, testCase.links)
			}
			if days := attributesOf(elementsNamed(main, momentTag), momentAttribute); !slices.Equal(days, testCase.days) {
				test.Errorf("the first screen holds the days %q, want %q", days, testCase.days)
			}
		})
	}
}

// daysBeforeTheTestsDay is the day a number of days before the tests' day, as a page's moment writes it.
func daysBeforeTheTestsDay(days int) string {
	return fixturesite.Day().AddDate(0, 0, -days).Format(time.DateOnly)
}

// The brief is headed by the first way to reach the author: a link that writes to its mailbox, by the address; an
// address that is no such link reads as its words, a link as the link it is.
func TestTheBriefIsHeadedByTheMail(test *testing.T) {
	cases := []struct {
		name    string
		address []document.Span
		links   []shownLink
		words   string
	}{
		{
			name:    "a link to a mailbox",
			address: []document.Span{document.Link{Target: document.Mail{Address: fixtureMail}, Spans: textOf(fixtureMail)}},
			links:   []shownLink{{address: fixtureMailAddress, words: fixtureMail}},
			words:   fixtureMail,
		},
		{name: "words with no link", address: textOf("write to mira"), links: []shownLink{}, words: "write to mira"},
		{
			name:    "a link to no mailbox",
			address: []document.Span{document.Link{Target: document.Address{URL: "https://example.test/write"}, Spans: textOf("the form")}},
			links:   []shownLink{{address: "https://example.test/write", words: "the form"}},
			words:   "the form",
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			about := document.Section{
				Title:  textOf("About"),
				Name:   "",
				Blocks: []document.Block{document.Facts{Kind: document.FactsDetails, List: []document.Fact{{Label: "now", Value: textOf("here")}}}},
			}
			contact := document.Section{
				Title:  textOf("Contact"),
				Name:   "",
				Blocks: []document.Block{document.Facts{Kind: document.FactsWays, List: []document.Fact{{Label: "mail", Value: testCase.address}}}},
			}
			main := mainOf(test, fixtureWriter(test).Page(resumeOf(about, contact), blankPerson(), ""))
			if links := linksOf(main); !slices.Equal(links, testCase.links) {
				test.Errorf("the first screen holds the links %+v, want %+v", links, testCase.links)
			}
			if shown := textContent(main); !strings.Contains(shown, testCase.words) {
				test.Errorf("the first screen shows %q, want %q in it", shown, testCase.words)
			}
		})
	}
}

// listedRole is a role as the career line lists it: its company and the years it ran from and to.
type listedRole struct {
	company string
	from    string
	to      string
}

// The first screen lists the résumé's roles along the career line, in the order they started, each with its company
// and its years: a role that ended to the year of its last month, the one still held to the words for the present.
func TestTheCareerLineHoldsTheRoles(test *testing.T) {
	const present = "present"
	about := document.Section{
		Title:  textOf("About"),
		Name:   "",
		Blocks: []document.Block{document.Facts{Kind: document.FactsDetails, List: []document.Fact{{Label: "now", Value: textOf("here")}}}},
	}
	work := document.Section{Title: textOf("Work"), Name: "", Blocks: []document.Block{fixtures.RolesAlone(
		roleOf("Northwind", monthOf(2023, time.April), document.CurrentMonth{Text: present}),
		roleOf("Southwind", monthOf(2020, time.January), monthOf(2022, time.December)),
	)}}
	main := mainOf(test, fixtureWriter(test).Page(resumeOf(about, work), blankPerson(), ""))
	want := []listedRole{{company: "Southwind", from: "2020", to: "2022"}, {company: "Northwind", from: "2023", to: present}}
	items := elementsNamed(soleElement(test, elementsNamed(main, orderedListTag), orderedListTag), listItemTag)
	if len(items) != len(want) {
		test.Fatalf("the career line lists %d roles, want %d", len(items), len(want))
	}
	for index, role := range want {
		listed := textContent(items[index])
		for _, part := range []string{role.company, role.from, role.to} {
			if !strings.Contains(listed, part) {
				test.Errorf("the career line's role %d reads %q, want %q of %+v in it", index, listed, part, role)
			}
		}
	}
}

// A role's description stands folded under its points in the browser's own disclosure, which opens with no script:
// its line names the role's company, and the description stands inside it. A role with no description has no fold.
func TestARolesDescriptionFoldsUnderItsPoints(test *testing.T) {
	const (
		company     = "Northwind"
		description = "Ran the queue for every service."
	)
	described := roleOf(company, monthOf(2023, time.April), document.CurrentMonth{Text: "present"})
	described.Description = []document.Paragraph{{Spans: textOf(description)}}
	about := document.Section{
		Title:  textOf("About"),
		Name:   "",
		Blocks: []document.Block{document.Facts{Kind: document.FactsDetails, List: []document.Fact{{Label: "now", Value: textOf("here")}}}},
	}
	work := document.Section{Title: textOf("Work"), Name: "", Blocks: []document.Block{fixtures.RolesAlone(
		described, roleOf("Southwind", monthOf(2020, time.January), monthOf(2022, time.December)),
	)}}
	main := mainOf(test, fixtureWriter(test).Page(resumeOf(about, work), blankPerson(), document.SlugOf("Work")))
	fold := soleElement(test, elementsNamed(main, disclosureTag), disclosureTag)
	if line := textContent(soleElement(test, elementsNamed(fold, disclosureLine), disclosureLine)); !strings.Contains(line, company) {
		test.Errorf("the fold's line reads %q, want %q in it", line, company)
	}
	if folded := textContent(fold); !strings.Contains(folded, description) {
		test.Errorf("the fold holds %q, want %q in it", folded, description)
	}
}

// An experience with no project page and no post out ends with the contact alone (DESIGN.md, ExperienceEnd): under
// its title, the one way on is the mail.
func TestAnExperienceEndsWithTheContactAloneWhereNothingElseIs(test *testing.T) {
	const contactTitle = "contact"
	about := document.Section{
		Title:  textOf("About"),
		Name:   "",
		Blocks: []document.Block{document.Facts{Kind: document.FactsDetails, List: []document.Fact{{Label: "now", Value: textOf("here")}}}},
	}
	experience := fixtures.RolesAlone(roleOf("Northwind", monthOf(2023, time.April), document.CurrentMonth{Text: "present"}))
	experience.End = &document.ExperienceEnd{
		Contact: document.Contact{Title: textOf(contactTitle), Mail: document.Mail{Address: fixtureMail}}, Ways: nil, Projects: nil, Blog: nil,
	}
	work := document.Section{Title: textOf("Experience"), Name: "", Blocks: []document.Block{experience}}
	main := mainOf(test, fixtureWriter(test).Page(resumeOf(about, work), blankPerson(), document.SlugOf("Experience")))
	if links := addressesOf(main); !slices.Equal(links, []string{fixtureMailAddress}) {
		test.Errorf("the experience leads to %q, want %q alone", links, fixtureMailAddress)
	}
	soleElement(test, elementsWhere(main, func(node *xhtml.Node) bool {
		return outlineLevels()[node.Data] > levelAboveTitle && textContent(node) == contactTitle
	}), "a heading of "+contactTitle)
}

// The page shows a document as a reader of the finished work sees it (document.WrittenBlocks): a fact or a point that
// is only a gap still to fill is left out, on the first screen, which briefs the reader with those of the first four
// facts written, in a tab, and in another page's opening; a gap among written words stays.
func TestAGapAloneIsLeftOutOfThePage(test *testing.T) {
	about := document.Section{
		Title: textOf("About"),
		Name:  "",
		Blocks: []document.Block{document.Facts{Kind: document.FactsDetails, List: []document.Fact{
			{Label: "first", Value: textOf("first value")},
			{Label: "later", Value: []document.Span{document.Gap{Text: "[later]"}}},
			{Label: "where", Value: []document.Span{document.Text{Text: "Prague · "}, document.Gap{Text: "[remote?]"}}},
			{Label: "fourth", Value: textOf("fourth value")},
			{Label: "fifth", Value: textOf("fifth value")},
		}}},
	}
	role := roleOf("Northwind", monthOf(2023, time.April), document.CurrentMonth{Text: "present"})
	role.Points = []document.Point{
		{Spans: []document.Span{document.Gap{Text: "[What was built]"}}},
		{Spans: []document.Span{document.Text{Text: "Owned "}, document.Gap{Text: "[service]"}}},
	}
	work := document.Section{Title: textOf("Work"), Name: "", Blocks: []document.Block{fixtures.RolesAlone(role)}}
	firstScreen := fixtureWriter(test).Page(resumeOf(about, work), blankPerson(), "")
	workTab := fixtureWriter(test).Page(resumeOf(about, work), blankPerson(), document.SlugOf("Work"))
	project := document.Document{Head: fixtures.HeadOf(projectPage("tidy"), nil), Blocks: []document.Block{about.Blocks[0]}}
	projectOpening := fixtureWriter(test).Page(project, blankPerson(), "")
	cases := []struct {
		name  string
		page  string
		holds []string
		lacks []string
	}{
		{
			name: "the brief, those of the first four facts written", page: firstScreen,
			holds: []string{"first value", "Prague", "[remote?]", "fourth value"}, lacks: []string{"[later]", "fifth value"},
		},
		{
			name: "a point with a gap among its words, and none that is only one", page: workTab,
			holds: []string{"Owned", "[service]"}, lacks: []string{"[What was built]"},
		},
		{
			name: "another page's opening, its facts written", page: projectOpening,
			holds: []string{"first value", "fifth value"}, lacks: []string{"[later]"},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			shown := textContent(mainOf(test, testCase.page))
			for _, want := range testCase.holds {
				if !strings.Contains(shown, want) {
					test.Errorf("the page shows %q, want %q in it", shown, want)
				}
			}
			for _, unwanted := range testCase.lacks {
				if strings.Contains(shown, unwanted) {
					test.Errorf("the page shows %q, want no %q in it", shown, unwanted)
				}
			}
		})
	}
}

// A résumé whose brief would hold nothing but gaps keeps its tabs as every face parts them: it opens on its first
// screen, which briefs the reader with no fact and draws no empty list of them, and the foot line leads to the tabs
// the site serves, the first section no tab of its own.
func TestAnOpeningOfGapsStaysTheFirstScreen(test *testing.T) {
	// the gap the only fact is
	const gap = "[later]"
	// the foot line's links: the sessions, the site's and the blog's, then the tabs, the opening and the work, the
	// opening's markdown, the CV and the privacy page
	footLinks := []string{"/", "/blog", "/", "/work", "/index.md", "/cv.pdf", "/privacy"}
	about := document.Section{
		Title:  textOf("About"),
		Name:   "",
		Blocks: []document.Block{document.Facts{Kind: document.FactsDetails, List: []document.Fact{{Label: "later", Value: []document.Span{document.Gap{Text: gap}}}}}},
	}
	work := document.Section{Title: textOf("Work"), Name: "", Blocks: nil}
	root := parsedPage(test, fixtureWriter(test).Page(resumeOf(about, work), blankPerson(), ""))
	foot := soleElement(test, partsNamed(root, footPart), footPart)
	if links := addressesOf(foot); !slices.Equal(links, footLinks) {
		test.Errorf("the foot line leads to %q, want %q", links, footLinks)
	}
	main := soleElement(test, elementsNamed(root, mainTag), mainTag)
	if lists := elementsNamed(main, factListTag); len(lists) != 0 {
		test.Errorf("the first screen holds %d lists of facts, want none", len(lists))
	}
	if shown := textContent(main); strings.Contains(shown, gap) {
		test.Errorf("the first screen shows %q, want no %q in it", shown, gap)
	}
}

// Another project with a page stands at a project's page's end as a pane on a grid named by the heading over the
// panes: the whole pane the link to its page, holding its name, its tagline, and what it is made of.
func TestAnotherProjectStandsAsAPaneLeadingToItsPage(test *testing.T) {
	const (
		// the heading over the panes, and the other project's name and tagline
		panesTitle = "Other projects"
		otherName  = "tame-tool"
		tagline    = "Tames files."
	)
	stack := []string{"Go", "tree-sitter"}
	head := fixtures.HeadOf(projectPage("tidy-tool"), textOf("tidy-tool"))
	project := fixtures.EmptyProject()
	project.Project = document.Project{
		Repository: nil, Install: "", Alternatives: nil, Stack: nil, Release: nil, Licence: "",
		Others: &document.ProjectPanes{
			Title: textOf(panesTitle),
			All:   document.Link{Target: document.PageOf(document.PageResume).InTab("projects"), Spans: textOf("all projects")},
			List: []document.OtherProject{{
				Name: textOf(otherName), Tagline: textOf(tagline), Stack: stack, Page: projectPage(otherName),
			}},
		},
		Contact: document.Contact{Title: textOf("contact"), Mail: document.Mail{Address: fixtureMail}},
		Labels:  document.ProjectLabels{Install: "", Stack: "", Release: "", Licence: ""},
	}
	head.Kind = project
	root := parsedPage(test, fixtureWriter(test).Page(document.Document{Head: head, Blocks: nil}, blankPerson(), ""))
	grid := soleElement(test, elementsWhere(root, func(node *xhtml.Node) bool {
		return labelledNameOf(root, node) == panesTitle
	}), "a part named "+panesTitle)
	if role := attributeOf(grid, roleAttribute); role != groupRole {
		test.Errorf("the panes' grid reads as %q, want %q", role, groupRole)
	}
	pane := soleElement(test, elementsNamed(grid, linkTag), "a pane")
	if address := attributeOf(pane, hrefAttribute); address != "/projects/"+otherName {
		test.Errorf("the pane leads to %q, want %q", address, "/projects/"+otherName)
	}
	shown := textContent(pane)
	for _, want := range slices.Concat([]string{otherName, tagline}, stack) {
		if !strings.Contains(shown, want) {
			test.Errorf("the pane reads %q, want %q in it", shown, want)
		}
	}
}

// A fact whose value is a command alone stands as a chip that copies it: the chip the site's script runs, holding the
// command's words, its copy button named by the command and handing the toast the command it copied, which the page
// holds; code among a fact's words stays code.
func TestACommandAloneStandsAsAChipThatCopiesTheCommand(test *testing.T) {
	const (
		// the command a fact is alone, and code among another's words
		installCommand = "go install example.test/tidy@latest"
		codeAmongWords = "tidy ."
	)
	tool := document.Facts{
		Kind: document.FactsDetails,
		List: []document.Fact{
			{Label: "install", Value: []document.Span{document.Code{Text: installCommand}}},
			{Label: "use", Value: []document.Span{document.Code{Text: codeAmongWords}, document.Text{Text: " daily"}}},
		},
	}
	composed := document.Document{Head: fixtures.HeadOf(projectPage("tidy"), textOf("tidy")), Blocks: []document.Block{tool}}
	root := parsedPage(test, fixtureWriter(test).Page(composed, blankPerson(), ""))
	main := soleElement(test, elementsNamed(root, mainTag), mainTag)
	chip := soleElement(test, partsNamed(main, commandPart), commandPart)
	if words := textContent(soleElement(test, partsNamed(chip, commandWordsPart), commandWordsPart)); words != installCommand {
		test.Errorf("the chip holds the command %q, want %q", words, installCommand)
	}
	button := soleElement(test, partsNamed(chip, copyPart), copyPart)
	if name := accessibleNameOf(button); !strings.Contains(name, installCommand) {
		test.Errorf("the chip's button is named %q, want %q in it", name, installCommand)
	}
	if toast := attributeOf(button, toastWordsAttribute); !strings.Contains(toast, installCommand) {
		test.Errorf("the chip's button hands the toast %q, want %q in it", toast, installCommand)
	}
	soleElement(test, partsNamed(root, toastPart), toastPart)
	soleElement(test, elementsWhere(main, func(node *xhtml.Node) bool {
		return node.Data == codeTag && textContent(node) == codeAmongWords
	}), "code of "+codeAmongWords)
}

// The brief ends with the ways to the author after the mail that heads it, each a link, in the order the head lists
// them.
func TestTheBriefEndsWithTheWaysAfterTheMail(test *testing.T) {
	about := document.Section{
		Title:  textOf("About"),
		Name:   "",
		Blocks: []document.Block{document.Facts{Kind: document.FactsDetails, List: []document.Fact{{Label: "now", Value: textOf("here")}}}},
	}
	contact := document.Section{Title: textOf("Contact"), Name: "", Blocks: []document.Block{document.Facts{Kind: document.FactsWays, List: []document.Fact{
		{Label: "mail", Value: []document.Span{document.Link{Target: document.Mail{Address: fixtureMail}, Spans: textOf(fixtureMail)}}},
	}}}}
	resume := resumeOf(about, contact)
	kind := fixtures.EmptyResume()
	kind.Ways = []document.Link{
		{Target: document.PageOf(document.PageCV), Spans: textOf("the CV")},
		{Target: document.Address{URL: "https://github.test/mira"}, Spans: textOf("GitHub")},
	}
	resume.Head.Kind = kind
	main := mainOf(test, fixtureWriter(test).Page(resume, blankPerson(), ""))
	want := []shownLink{
		{address: fixtureMailAddress, words: fixtureMail},
		{address: "/cv.pdf", words: "the CV"},
		{address: "https://github.test/mira", words: "GitHub"},
	}
	if links := linksOf(main); !slices.Equal(links, want) {
		test.Errorf("the first screen holds the links %+v, want %+v", links, want)
	}
}

// The first screen and the experience's end each lead to the CV, by its file's name, before the profiles.
func TestTheCVIsLedToBeforeTheProfiles(test *testing.T) {
	resume := composedOf(test, siteOnTheDay(fixtures.LoadedContent(test)).Pages, document.PageOf(document.PageResume))
	cases := []struct {
		name string
		tab  string
	}{
		{name: "the first screen", tab: ""},
		{name: "the experience's end", tab: "experience"},
	}
	want := []string{"/cv.pdf", "https://github.test/mira"}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			addresses := []string{}
			for _, link := range linksOf(mainOf(test, fixtureWriter(test).Page(resume.Document, resume.Record, testCase.tab))) {
				addresses = append(addresses, link.address)
			}
			if at := slices.Index(addresses, want[0]); at < 0 || !slices.Equal(addresses[at:min(at+len(want), len(addresses))], want) {
				test.Errorf("the page leads to %q, want %q one after the other", addresses, want)
			}
		})
	}
}

// The first screen and the experience's end name each profile among the ways to the author as the author's own
// (rel="me"), opened as any link to another site is; no other link names its address so.
func TestTheWaysNameEachProfileAsTheAuthorsOwn(test *testing.T) {
	resume := composedOf(test, siteOnTheDay(fixtures.LoadedContent(test)).Pages, document.PageOf(document.PageResume))
	cases := []struct {
		name string
		tab  string
	}{
		{name: "the first screen", tab: ""},
		{name: "the experience's end", tab: "experience"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			root := parsedPage(test, fixtureWriter(test).Page(resume.Document, resume.Record, testCase.tab))
			owned := []string{}
			for _, anchor := range elementsNamed(root, "a") {
				if relations := strings.Fields(attributeOf(anchor, relationAttribute)); slices.Contains(relations, "me") {
					owned = append(owned, attributeOf(anchor, "href"))
					if !slices.Contains(relations, "noopener") || attributeOf(anchor, targetAttribute) != "_blank" {
						test.Errorf("the profile %q opens with rel %q in %q, want a new tab with no opener", attributeOf(anchor, "href"),
							attributeOf(anchor, relationAttribute), attributeOf(anchor, targetAttribute))
					}
				}
			}
			if want := []string{"https://github.test/mira"}; !slices.Equal(slices.Compact(owned), want) {
				test.Errorf("the page names %q as the author's own, want %q", owned, want)
			}
		})
	}
}

// roleOf is a role a test builds by hand: its company and its months, nothing else.
func roleOf(company string, start document.KnownMonth, end document.Month) document.Entry {
	return document.Entry{
		Period: document.Period{Start: start, End: end}, Title: textOf(company),
		Subtitle: nil, Technologies: nil, Points: nil, Description: nil, FilteredOut: false,
	}
}

// monthOf is a month of a year as a role's period holds it.
func monthOf(year int, month time.Month) document.KnownMonth {
	return document.KnownMonth{Start: time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)}
}

// resumeOf is a résumé a test builds by hand: its sections under a head with nothing but the résumé's page.
func resumeOf(sections ...document.Section) document.Document {
	blocks := []document.Block{}
	for _, section := range sections {
		blocks = append(blocks, section)
	}
	return document.Document{Head: fixtures.HeadOf(document.PageOf(document.PageResume), nil), Blocks: blocks}
}

// A page whose content gives no description names none, so a search engine or a preview writes its own rather
// than an empty one.
func TestAPageWithNoDescriptionNamesNone(test *testing.T) {
	const (
		// the meta name of a page's description, and the Open Graph property of it
		descriptionName     = "description"
		descriptionProperty = "og:description"
	)
	composed := document.Document{Head: fixtures.HeadOf(document.PageOf(document.PageResume), nil), Blocks: nil}
	root := parsedPage(test, fixtureWriter(test).Page(composed, blankPerson(), ""))
	if described := metaContentsOf(root, metaNameAttribute, descriptionName); len(described) != 0 {
		test.Errorf("the page is described as %q, want no description", described)
	}
	if described := metaContentsOf(root, metaPropertyAttribute, descriptionProperty); len(described) != 0 {
		test.Errorf("the page's preview is described as %q, want no description", described)
	}
}

// The page of an address the site has no page at writes the path asked for as Go quotes a string, so a control
// character in it reaches the page as its escape and a tag in it as its letters, which its text then holds, and links
// the site's line to where it begins.
func TestAMissingPageShowsItsPathQuotedAndLeadsToWhereTheSiteBegins(test *testing.T) {
	const (
		// the character that opens a terminal's control sequence, which no page may carry
		controlCharacter = "\x1b"
		// where the site begins
		start = "/"
	)
	snapshot := fixtures.LoadedContent(test)
	missing := NewNotFound(fixtures.Site(snapshot), missingStatus, fixtures.LoadedBuild(test), siteOnTheDay(snapshot).Own.Frame)
	cases := []struct {
		name    string
		path    string
		escaped string
	}{
		{name: "a path", path: missingPath, escaped: missingPath},
		{name: "a control character", path: "/nothing\x1b[2J", escaped: `/nothing\x1b[2J`},
		{name: "a tag", path: "/nothing<b>", escaped: "/nothing<b>"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			page := missing.For(testCase.path)
			if strings.Contains(page, controlCharacter) {
				test.Errorf("the page of no page for %q carries the control character %q", testCase.path, controlCharacter)
			}
			main := mainOf(test, page)
			if shown := textContent(main); !strings.Contains(shown, testCase.escaped) {
				test.Errorf("the page of no page for %q shows %q, want %q in it", testCase.path, shown, testCase.escaped)
			}
			if links := addressesOf(main); !slices.Equal(links, []string{start}) {
				test.Errorf("the page of no page for %q leads to %q, want %q", testCase.path, links, start)
			}
		})
	}
}

// recordedProfile is the résumé's record as a page writes it in linked data, read for who it is about.
type recordedProfile struct {
	MainEntity recordedPerson `json:"mainEntity"`
}

// recordedPerson is the person a record is about, read for their job, what the résumé says of them, where they live
// and the employer it names, nothing where it names none.
type recordedPerson struct {
	JobTitle     string          `json:"jobTitle"`
	Description  string          `json:"description"`
	HomeLocation json.RawMessage `json:"homeLocation"`
	WorksFor     json.RawMessage `json:"worksFor"`
}

// The résumé's record names the person's job, what the résumé says of them, the city they live in as a place, and
// their employer with its site, as a search engine reads a person's facts.
func TestThePersonIsWrittenWithTheirJobCityAndEmployer(test *testing.T) {
	resume := composedOf(test, siteOnTheDay(fixtures.LoadedContent(test)).Pages, document.PageOf(document.PageResume))
	root := parsedPage(test, fixtureWriter(test).Page(resume.Document, resume.Record, ""))
	want := recordedPerson{
		JobTitle:     "Software Engineer",
		Description:  "Writes software for people who read it.",
		HomeLocation: json.RawMessage(`{"@type":"Place","name":"Brno"}`),
		WorksFor:     json.RawMessage(`{"@type":"Organization","name":"Northwind","url":"https://northwind.example"}`),
	}
	people := 0
	for _, script := range elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == scriptTag && attributeOf(node, typeAttribute) == linkedDataType
	}) {
		var profile recordedProfile
		if err := json.Unmarshal([]byte(textContent(script)), &profile); err != nil {
			test.Fatalf("read the record %q: %v", textContent(script), err)
		}
		if profile.MainEntity.JobTitle == "" {
			continue
		}
		people++
		if got := profile.MainEntity; !reflect.DeepEqual(got, want) {
			test.Errorf("the person is written as %+v, want %+v", got, want)
		}
	}
	if people != 1 {
		test.Errorf("the résumé writes %d people, want 1", people)
	}
}

// A person who works nowhere now and names no city is written with no employer and no home, rather than with an
// employer or a place of no name.
func TestAPersonWorkingNowhereNamesNoEmployer(test *testing.T) {
	record := blankPerson()
	record.Name = "Mira Example"
	resume := composedOf(test, siteOnTheDay(fixtures.LoadedContent(test)).Pages, document.PageOf(document.PageResume))
	root := parsedPage(test, fixtureWriter(test).Page(resume.Document, record, ""))
	records := elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == scriptTag && attributeOf(node, typeAttribute) == linkedDataType
	})
	if len(records) == 0 {
		test.Fatalf("the résumé carries no record")
	}
	for _, script := range records {
		var profile recordedProfile
		if err := json.Unmarshal([]byte(textContent(script)), &profile); err != nil {
			test.Fatalf("read the record %q: %v", textContent(script), err)
		}
		if employer := profile.MainEntity.WorksFor; len(employer) != 0 {
			test.Errorf("the record names the employer %q, want none", employer)
		}
		if home := profile.MainEntity.HomeLocation; len(home) != 0 {
			test.Errorf("the record names the home %q, want none", home)
		}
	}
}
