// Package compose turns content into the documents every face draws (docs/ARCHITECTURE.md, ADR-0003). It
// decides once which facts a page shows and in what order, so no face picks them again; it reads the profile's
// marks into spans and carries its months across. Beside each page a person reads it makes the page's record, the
// facts a search engine reads as data, typed and plain. Beside the documents it hands a face the words of the frame
// it lays round them, the page's theme button among them (frame.go), since a face reads no content. It writes
// no format of any face: how a span or a period reads, and the vocabulary a record is written in, are each face's
// own.
package compose

import (
	"cmp"
	"slices"
	"strings"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/routes"
	"github.com/vrppaul/paranin/internal/words"
)

// Composed is a page a person reads, as compose makes it: its document, its tabs past the opening, each a document
// alone, the views of its tabs, and its record, made together so none is ever without the others.
type Composed struct {
	Document document.Document
	Tabs     []document.Document
	// Views are its tabs filtered by a word, each a view of a tab, which a reader opens from the tab and no index lists:
	// the experience's by each technology it names
	Views  []document.Document
	Record Record
}

// pagesOf are the pages a snapshot makes for a person to read, each with its record: the résumé, naming the blog's feed
// as the blog reads it, so a feed reader handed the site's address finds it, and ending its first screen with the
// blog's latest posts; then the page of each project that has one, ending with the series about it as the blog reads
// them. The site's index lists them.
func pagesOf(snapshot *content.Snapshot, read blog) []Composed {
	profile, siteWords := snapshot.Profile, snapshot.Own.Words
	pages := []Composed{composedPage(Resume(snapshot, read.feedLinks(noSeries), read.latestPosts()), personRecord(profile), siteWords)}
	author := authorOf(profile.Person)
	for _, project := range projectsWithPages(profile.Projects.List) {
		composed := projectDocument(project, profile, siteWords, read.projectSeries(project.Slug))
		pages = append(pages, composedPage(composed, workRecord(project, author), siteWords))
	}
	return pages
}

// PageAndTabs are the documents a page is served as: the page whole, then each of its tabs alone.
func (composed Composed) PageAndTabs() []document.Document {
	return slices.Concat([]document.Document{composed.Document}, composed.Tabs)
}

// composedPage is a page of a document and its record, with the document's tabs and their views, in the site's words.
func composedPage(composed document.Document, record Record, siteWords words.Words) Composed {
	tabs := tabDocuments(composed)
	return Composed{Document: composed, Tabs: tabs, Views: viewsOf(tabs, siteWords), Record: record}
}

// tabDocuments are a document's tabs past its opening (document.TabsOf), in their order, each a document of the tab
// alone, for a face that draws a document whole.
func tabDocuments(composed document.Document) []document.Document {
	rest := document.TabsOf(composed).Rest
	documents := make([]document.Document, 0, len(rest))
	for _, tab := range rest {
		documents = append(documents, document.Document{Head: composed.Head.InTab(tab), Blocks: tab.Blocks})
	}
	return documents
}

// projectsWithPages are the projects that have a page of their own, the featured ones, in their order.
func projectsWithPages(projects []content.Project) []content.Project {
	return slices.DeleteFunc(slices.Clone(projects), func(project content.Project) bool { return !project.HasPage() })
}

// Resume is the résumé as one document: its head, naming the feeds a reader handed the site's address finds and ending
// its first screen with the blog's latest posts handed it, then three sections, each under the site's word for it, as
// a reader asks of an author: about them and how to reach them, their experience, and their projects (DESIGN.md,
// Pages).
func Resume(snapshot *content.Snapshot, feeds []document.Link, latest *document.LatestPosts) document.Document {
	profile, siteWords := snapshot.Profile, snapshot.Own.Words
	titles := resumeTitlesOf(siteWords)
	tabs := workTabsOf(titles)
	reach := ways(profile.Person, profile.Site, siteWords)
	linked := waysAfterMail(reach)
	end := experienceEnd(profile, siteWords, linked, latest)
	return document.Document{
		Head: resumeHead(profile, siteWords, tabs, feeds, latest, linked),
		Blocks: []document.Block{
			aboutSection(profile, siteWords, reach, titles.about),
			experienceSection(profile.Experience, profile.SkillGroups, siteWords, titles.experience, tabs.experience, end),
			projectsSection(profile.Projects, titles.projects),
		},
	}
}

// resumeTitles are the titles of the résumé's three sections, each the site's word for it: the titles they stand under
// and their tabs are named by.
type resumeTitles struct {
	about      []document.Span
	experience []document.Span
	projects   []document.Span
}

// resumeTitlesOf are the titles of the résumé's sections in the site's words.
func resumeTitlesOf(siteWords words.Words) resumeTitles {
	return resumeTitles{
		about:      textSpans(siteWords.About),
		experience: textSpans(siteWords.Experience),
		projects:   textSpans(siteWords.Projects),
	}
}

// workTabs are the résumé's tabs that hold the author's two kinds of work, which the headline's words for each lead
// to: the experience's and the projects'.
type workTabs struct {
	experience document.Page
	projects   document.Page
}

// workTabsOf are the résumé's tabs that hold the author's two kinds of work, each the page of the tab its section's
// title names, as document.TabsOf names it.
func workTabsOf(titles resumeTitles) workTabs {
	resume := document.PageOf(document.PageResume)
	return workTabs{experience: document.TabPage(resume, titles.experience), projects: document.TabPage(resume, titles.projects)}
}

// headlineWords are words of the headline that name a kind of work, and the tab they lead to.
type headlineWords struct {
	words string
	tab   document.Page
}

// headlineSpans is the headline, its words for each kind of work a link to the tab that holds it, the words round them
// as it writes them. The content's check holds each to words the headline holds once, apart from the other's.
func headlineSpans(person content.Person, tabs workTabs) []document.Span {
	headline := person.Headline
	linked := []headlineWords{
		{words: person.HeadlineLinks.Experience, tab: tabs.experience},
		{words: person.HeadlineLinks.Projects, tab: tabs.projects},
	}
	slices.SortFunc(linked, func(first, second headlineWords) int {
		return cmp.Compare(strings.Index(headline, first.words), strings.Index(headline, second.words))
	})
	spans, rest := []document.Span{}, headline
	for _, link := range linked {
		before, after, _ := strings.Cut(rest, link.words)
		spans = append(append(spans, markedSpans(before)...), document.Link{Target: link.tab, Spans: markedSpans(link.words)})
		rest = after
	}
	return append(spans, markedSpans(rest)...)
}

// aboutSection is the section about the author under its title: the summary, the facts, the author's status first,
// then the ways to reach them, which the first screen places as each face chooses.
func aboutSection(profile content.Profile, siteWords words.Words, reach []document.Fact, title []document.Span) document.Section {
	details := append([]document.Fact{statusFact(profile.Availability, siteWords)}, factList(profile)...)
	return document.Section{
		Title: title,
		Name:  "",
		Blocks: []document.Block{
			document.Paragraph{Spans: markedSpans(profile.Summary)},
			document.Facts{Kind: document.FactsDetails, List: details},
			document.Facts{Kind: document.FactsWays, List: reach},
		},
	}
}

// What parts the work the author looks for from the month he is free from
const availabilityJoint = ", "

// statusFact is the author's status under the site's word for it (DESIGN.md, Facts): its mark, then, open, the site's
// words for it, the work he looks for and the month he is free from; not open, the site's words for not looking.
func statusFact(availability content.Availability, siteWords words.Words) document.Fact {
	mark := document.StatusMark{Open: availability.Open}
	if !availability.Open {
		return document.Fact{Label: siteWords.Status, Value: []document.Span{mark, document.Text{Text: siteWords.NotLooking}}}
	}
	beforeMonth, afterMonth := siteWords.AvailableFrom.Around()
	value := slices.Concat(
		[]document.Span{mark, document.Text{Text: siteWords.OpenToOffers + document.PartMark}},
		markedSpans(availability.LookingFor),
		[]document.Span{
			document.Text{Text: availabilityJoint + beforeMonth},
			document.KnownMonth{Start: availability.From.Start()},
			document.Text{Text: afterMonth},
		},
	)
	return document.Fact{Label: siteWords.Status, Value: value}
}

// indexOf is the site's index, the list of its pages an agent reads first: whose site it is and its headline, then
// the résumé and the CV, the page of each project that has one, and the blog's lists and the posts they name, each
// under the site's word for it, the projects' word only where a project has a page, the blog's its name as a title
// writes it; then the blog in each other language, under its name in that language, so no two sections share a
// heading; last each notice, under its title and by it, with its line. The résumé and a project's page are listed
// by the title and subtitle their own heads open with, the CV by its file's name and the site's words for what it
// gives; a blog's, as blogListings has them.
func indexOf(snapshot *content.Snapshot, read blog, translations []blog) document.Document {
	siteWords := snapshot.Own.Words
	resume := resumeHead(snapshot.Profile, siteWords, workTabsOf(resumeTitlesOf(siteWords)), nil, nil, nil)
	printedCV := document.Listing{
		Target: document.PageOf(document.PageCV), Title: textSpans(routes.CVName), Note: textSpans(siteWords.PrintedCVGives),
	}
	resumeListings := []document.Listing{listing(resume), printedCV}
	blocks := []document.Block{section(siteWords.Resume, document.Contents{Listings: resumeListings})}
	projects := []document.Listing{}
	for _, project := range projectsWithPages(snapshot.Profile.Projects.List) {
		// the index names a page by its head's title and subtitle alone, which no series about the project changes
		projects = append(projects, listing(projectHead(project, snapshot.Profile, siteWords, nil)))
	}
	if len(projects) > 0 {
		blocks = append(blocks, section(siteWords.Projects, document.Contents{Listings: projects}))
	}
	for _, written := range slices.Concat([]blog{read}, translations) {
		blocks = append(blocks, section(written.words.BlogTitle, document.Contents{Listings: blogListings(written)}))
	}
	for _, notice := range snapshot.Own.Notices {
		noticeListing := document.Listing{Target: noticeAt(notice.Name, siteWords), Title: textSpans(notice.Title), Note: textSpans(notice.Description)}
		blocks = append(blocks, section(notice.Title, document.Contents{Listings: []document.Listing{noticeListing}}))
	}
	return document.Document{
		Head: document.Head{
			Page: document.PageOf(document.PageIndex), Language: siteWords.Tag(), Title: resume.Title, Lead: resume.Lead,
			Kind: document.HeadIndex{},
		},
		Blocks: blocks,
	}
}

// listing is a page as a list of contents names it: by its head's title and subtitle.
func listing(head document.Head) document.Listing {
	return document.Listing{Target: head.Page, Title: head.Title, Note: head.Subtitle()}
}

// resumeHead is the résumé's head, its words for each kind of work leading to a tab, its description the job in its
// city before its headline: it greets the reader before the author's name, names its opening, in the site's words, the
// feeds handed it, the latest posts its first screen ends with, and the ways to the author after the mail its first
// screen lists.
func resumeHead(
	profile content.Profile, siteWords words.Words, tabs workTabs, feeds []document.Link, latest *document.LatestPosts, linked []document.Link,
) document.Head {
	person := profile.Person
	headline := headlineSpans(person, tabs)
	return document.Head{
		Page: document.PageOf(document.PageResume), Language: siteWords.Tag(), Title: markedSpans(person.Name), Lead: headline,
		Kind: document.HeadResume{
			Greeting: siteWords.Greeting, Role: roleOf(person.Title), Location: placeOf(person),
			Description: resumeDescription(person, siteWords, headline), Feeds: feeds, Latest: latest, Ways: linked,
		},
	}
}

// sentenceJoint is what stands between two sentences of one text.
const sentenceJoint = " "

// resumeDescription is the résumé's description: the job the author's title names first in the city they are based in,
// in the site's words, read off the profile's own facts so the two never part, then the headline; the headline alone
// where the profile names no city.
func resumeDescription(person content.Person, siteWords words.Words, headline []document.Span) []document.Span {
	job := jobTitle(person.Title)
	if job == "" || person.Location == "" {
		return headline
	}
	return slices.Concat(textSpans(siteWords.Introduction.Fill(job, person.Location)+sentenceJoint), headline)
}

// waysAfterMail are the ways to the author after the mail, each a link, as the first screen and the experience's end
// list them (DESIGN.md, Pages and ExperienceEnd): the CV, by its file's name, then each profile, by its label.
func waysAfterMail(reach []document.Fact) []document.Link {
	printedCV := document.Link{Target: document.PageOf(document.PageCV), Spans: textSpans(routes.CVName)}
	return append([]document.Link{printedCV}, document.ProfilesOf(reach)...)
}

// roleOf is the author's title as its parts, each read for its marks.
func roleOf(title []string) document.Parts {
	parts := make([][]document.Span, 0, len(title))
	for _, part := range title {
		parts = append(parts, markedSpans(part))
	}
	return document.Parts{List: parts}
}

// placeOf is where the author is (DESIGN.md, Pages): the city they are based in, then where they work from, none where
// the profile says nowhere; none where it names no city.
func placeOf(person content.Person) *document.Location {
	if person.Location == "" {
		return nil
	}
	return &document.Location{City: person.Location, WorksFrom: person.WorksFrom}
}

// ways are the ways to reach the author, in the order a reader tries them: mail, the public profiles, ssh.
func ways(person content.Person, site content.Site, siteWords words.Words) []document.Fact {
	ssh := document.Fact{Label: siteWords.SSH, Value: []document.Span{document.Code{Text: sshCommand(site.SSHHost, anyUser)}}}
	return slices.Concat([]document.Fact{mailWay(person, siteWords)}, profileWays(person), []document.Fact{ssh})
}

// mailWay is the author's mail as a way to reach them, under the site's word for it.
func mailWay(person content.Person, siteWords words.Words) document.Fact {
	return document.Fact{Label: siteWords.Mail, Value: linkSpans(document.Mail{Address: person.Email}, person.Email)}
}

// profileWays are the author's public profiles as ways to reach them, each by its label, its address as written.
func profileWays(person content.Person) []document.Fact {
	list := make([]document.Fact, 0, len(person.Links))
	for _, link := range person.Links {
		list = append(list, document.Fact{Label: link.Label, Value: linkSpans(document.Address{URL: link.URL}, link.Text)})
	}
	return list
}

// experienceSection is the author's work under its title, as one experience: its head, its line and the skills it
// puts forward, each by its name; then each role, with the technologies it worked with. Each technology a role names
// leads to the experience's tab filtered by it.
func experienceSection(
	experience content.Experience, groups []content.SkillGroup, siteWords words.Words, title []document.Span, tab document.Page, end document.ExperienceEnd,
) document.Section {
	roles := make([]document.Entry, 0, len(experience.Roles))
	for _, role := range experience.Roles {
		roles = append(roles, roleEntry(role, groups, siteWords, tab))
	}
	head := document.ExperienceHead{Line: markedSpans(experience.Line), Technologies: putForward(experience.PutForward, roles), AllRoles: nil}
	return document.Section{Title: title, Name: "", Blocks: []document.Block{document.Experience{Head: head, Roles: roles, End: &end}}}
}

// roleEntry is a role whole: its period, its company over its title, the technologies it worked with, each leading to
// the experience's tab filtered by it, its points and its description.
func roleEntry(role content.Role, groups []content.SkillGroup, siteWords words.Words, tab document.Page) document.Entry {
	return document.Entry{
		Period:       periodOf(role.Start, role.End, siteWords),
		Title:        markedSpans(role.Company),
		Subtitle:     markedSpans(role.Title),
		Technologies: technologiesOf(role.Company, groups, tab),
		Points:       points(role.Bullets),
		Description:  paragraphs(role.Description),
		FilteredOut:  false,
	}
}

// experienceEnd is where the experience's reader goes next (DESIGN.md, ExperienceEnd).
func experienceEnd(profile content.Profile, siteWords words.Words, linked []document.Link, latest *document.LatestPosts) document.ExperienceEnd {
	end := document.ExperienceEnd{
		Contact:  contactOf(profile.Person, siteWords),
		Ways:     linked,
		Projects: projectPanes(profile.Projects.List, noProjectLeftOut, siteWords.EndProjects, siteWords),
		Blog:     nil,
	}
	if latest != nil {
		end.Blog = &document.EndBlog{Line: markedSpans(siteWords.EndBlogLine), Latest: *latest}
	}
	return end
}

// contactOf is the author's mail under the site's word for contact.
func contactOf(person content.Person, siteWords words.Words) document.Contact {
	return document.Contact{Title: textSpans(siteWords.Contact), Mail: document.Mail{Address: person.Email}}
}

// The slug no project has, which leaves no project out of the panes
const noProjectLeftOut = ""

// projectPanes are the projects with a page of their own but the one left out, as panes; none where none is left.
func projectPanes(projects []content.Project, leftOut, title string, siteWords words.Words) *document.ProjectPanes {
	panes := []document.OtherProject{}
	for _, project := range projectsWithPages(projects) {
		if project.Slug != leftOut {
			panes = append(panes, document.OtherProject{
				Name: markedSpans(project.Name), Tagline: markedSpans(project.Tagline), Stack: projectMadeOf(project), Page: projectPage(project),
			})
		}
	}
	if len(panes) == 0 {
		return nil
	}
	all := document.Link{Target: workTabsOf(resumeTitlesOf(siteWords)).projects, Spans: textSpans(siteWords.AllProjects)}
	return &document.ProjectPanes{Title: textSpans(title), All: all, List: panes}
}

// technologiesOf are the skills whose sources name a company, each by its name, in the profile's order of groups and
// skills, a skill still being learnt among them: a skill's sources are the one place the profile says where it was
// used, a role or anything else.
func technologiesOf(company string, groups []content.SkillGroup, tab document.Page) []document.Technology {
	named := plainText(company)
	technologies := []document.Technology{}
	for _, group := range groups {
		for _, skill := range group.Skills {
			if slices.ContainsFunc(skill.Sources, func(source string) bool { return plainText(source) == named }) {
				technologies = append(technologies, technologyOf(skill.Name, tab))
			}
		}
	}
	return technologies
}

// technologyOf is a technology by its name, leading to the experience's tab filtered by it, by its name's slug.
func technologyOf(name string, tab document.Page) document.Technology {
	return document.Technology{Name: name, View: tab.FilteredBy(document.SlugOf(name)), Current: false}
}

// putForward are the skills of names as technologies, each by its name, leading where the roles' technology of its name
// leads, nowhere where no role names it; the check holds every name to a skill of a group.
func putForward(names []string, roles []document.Entry) []document.Technology {
	named := map[string]document.Technology{}
	for _, role := range roles {
		for _, technology := range role.Technologies {
			named[technology.Name] = technology
		}
	}
	technologies := make([]document.Technology, 0, len(names))
	for _, name := range names {
		technology, isNamed := named[name]
		if !isNamed {
			technology = document.Technology{Name: name, View: document.PageOf(document.PageNone), Current: false}
		}
		technologies = append(technologies, technology)
	}
	return technologies
}

// paragraphs are texts of the profile as paragraphs, their marks read.
func paragraphs(texts []string) []document.Paragraph {
	written := make([]document.Paragraph, 0, len(texts))
	for _, text := range texts {
		written = append(written, document.Paragraph{Spans: markedSpans(text)})
	}
	return written
}

// projectsSection is the author's projects under its title, one list of them at their levels (DESIGN.md, ProjectList).
func projectsSection(projects content.Projects, title []document.Span) document.Section {
	return document.Section{Title: title, Name: "", Blocks: []document.Block{projectList(projects)}}
}

// projectList is the projects under their line, each at its level, by what that level shows of it, in the profile's
// order: a featured one leading to its page, an auxiliary one to its repository, one told in words nowhere.
func projectList(projects content.Projects) document.ProjectList {
	list := document.ProjectList{Line: markedSpans(projects.Line), Featured: nil, Auxiliary: nil, Told: nil}
	for _, project := range projects.List {
		name, tagline, description := markedSpans(project.Name), markedSpans(project.Tagline), markedSpans(project.Description)
		switch project.Level {
		case content.ProjectFeatured:
			list.Featured = append(list.Featured, document.FeaturedProject{
				Name: name, Tagline: tagline, Description: description, Stack: projectMadeOf(project), Page: projectPage(project),
				Repository: repositoryAddress(project),
			})
		case content.ProjectAuxiliary:
			list.Auxiliary = append(list.Auxiliary, document.AuxiliaryProject{Name: name, Tagline: tagline, Repository: document.Address{URL: project.Repo}})
		case content.ProjectTold:
			list.Told = append(list.Told, document.ToldProject{Name: name, Tagline: tagline, Description: description, Stack: projectMadeOf(project)})
		}
	}
	return list
}

// projectDocument is a project's own page, one of the profile's: its head, then its story's sections, then its details,
// where it has any, all named from one set of anchors, so no two share a name; its end shows the series about it.
func projectDocument(project content.Project, profile content.Profile, siteWords words.Words, series []document.ProjectSeries) document.Document {
	blocks, taken, page := make([]document.Block, 0, len(project.Sections)+1), anchors{}, projectPage(project)
	for _, section := range project.Sections {
		blocks = append(blocks, projectSection(section, page, taken))
	}
	if len(project.Details) > 0 {
		details := make([]document.Section, 0, len(project.Details))
		for _, detail := range project.Details {
			details = append(details, projectSection(detail, page, taken))
		}
		blocks = append(blocks, document.Reference{Sections: details})
	}
	return document.Document{Head: projectHead(project, profile, siteWords, series), Blocks: blocks}
}

// projectSection is a section of a project's page, named by its title from the page's anchors as a post's headings
// are: its paragraphs, then its points, then its side, where it has anything to add.
func projectSection(section content.Section, page document.Page, taken anchors) document.Section {
	blocks := make([]document.Block, 0, len(section.Paragraphs))
	for _, paragraph := range paragraphs(section.Paragraphs) {
		blocks = append(blocks, paragraph)
	}
	if len(section.Points) > 0 {
		blocks = append(blocks, document.Points{List: points(section.Points)})
	}
	if side := sideOf(section, page); len(side) > 0 {
		blocks = append(blocks, document.Side{Blocks: side})
	}
	title := markedSpans(section.Title)
	return document.Section{Title: title, Name: taken.headingAnchor(title), Blocks: blocks}
}

// sideOf is what adds to a section of a project's page: its clip, its files beside the page, then its links as
// contents; nothing where it has neither.
func sideOf(section content.Section, page document.Page) []document.Block {
	side := []document.Block{}
	if clip := section.Clip; clip != nil {
		side = append(side, document.Clip{
			Still:       document.File{Page: page, Name: clip.Still},
			StillWidth:  clip.Picture.Width,
			StillHeight: clip.Picture.Height,
			Plays:       document.Address{URL: clip.URL.Written()},
			Shows:       markedSpans(clip.Shows),
		})
	}
	if len(section.Links) > 0 {
		side = append(side, document.Contents{Listings: linkListings(section.Links)})
	}
	return side
}

// ProjectFile is a file served beside a project's page, at its file: the type it is sent as, and what it holds.
type ProjectFile struct {
	File      document.File
	MediaType string
	Body      []byte
}

// projectFilesOf are the files served beside the projects' pages, each project's that has one: each clip of its story
// and its details, its still.
func projectFilesOf(projects []content.Project) []ProjectFile {
	files := []ProjectFile{}
	for _, project := range projectsWithPages(projects) {
		page := projectPage(project)
		for _, section := range slices.Concat(project.Sections, project.Details) {
			if clip := section.Clip; clip != nil {
				files = append(files, ProjectFile{File: document.File{Page: page, Name: clip.Still}, MediaType: clip.Picture.MediaType, Body: clip.Picture.Body})
			}
		}
	}
	return files
}

// linkListings are a section's links as contents: each leading to its address by its name, as written, with its line.
func linkListings(links []content.Link) []document.Listing {
	listings := make([]document.Listing, 0, len(links))
	for _, link := range links {
		listings = append(listings, document.Listing{Target: document.Address{URL: link.URL.Written()}, Title: textSpans(link.Name), Note: markedSpans(link.Line)})
	}
	return listings
}

// projectHead is the head of a project's page, in the language of the site's words: its name, what it is in a
// line, what it does, its description, what gets it and tells about it, and where its reader goes next, the series
// about it first.
func projectHead(project content.Project, profile content.Profile, siteWords words.Words, series []document.ProjectSeries) document.Head {
	description := markedSpans(project.Description)
	return document.Head{
		Page: projectPage(project), Language: siteWords.Tag(), Title: markedSpans(project.Name), Lead: description,
		Kind: document.HeadProject{
			Subtitle: markedSpans(project.Tagline), Description: description, Project: projectPart(project, profile, siteWords, series),
		},
	}
}

// projectPart is what a project's head says of it beside its name and lines, each part under the site's word: where
// its code lives; its install's command and the other ways, each note as prose and each command as written; what it is
// made of, where its releases are read and its licence; and where its reader goes next, the series about it, the
// profile's other projects with a page, the way to them all on the résumé's tab of them, and the author's mail.
func projectPart(project content.Project, profile content.Profile, siteWords words.Words, series []document.ProjectSeries) document.Project {
	install, alternatives := projectInstall(project.Install)
	return document.Project{
		Repository:   projectRepository(project, siteWords),
		Install:      install,
		Alternatives: alternatives,
		Stack:        projectMadeOf(project),
		Release:      projectRelease(project.Release, siteWords),
		Licence:      project.Licence,
		Series:       series,
		Others:       projectPanes(profile.Projects.List, project.Slug, siteWords.OtherProjects, siteWords),
		Contact:      contactOf(profile.Person, siteWords),
		Labels: document.ProjectLabels{
			Install: siteWords.Install,
			Stack:   siteWords.Stack,
			Release: siteWords.Release,
			Licence: siteWords.Licence,
		},
	}
}

// projectInstall is a project's install: its command and the other ways, each note as prose; none where the profile
// gives no install.
func projectInstall(install *content.Install) (string, []document.Alternative) {
	if install == nil {
		return "", nil
	}
	alternatives := make([]document.Alternative, 0, len(install.Alternatives))
	for _, alternative := range install.Alternatives {
		alternatives = append(alternatives, document.Alternative{Note: markedSpans(alternative.Note), Command: alternative.Command})
	}
	return install.Command, alternatives
}

// projectRelease is where a project's releases are read: a link to the newest and one to their history, each by the
// site's word, with no number, which would go stale; none where the profile gives no release.
func projectRelease(release *content.Release, siteWords words.Words) *document.Release {
	if release == nil {
		return nil
	}
	return &document.Release{
		Latest:    document.Link{Target: document.Address{URL: release.Latest.Written()}, Spans: textSpans(siteWords.Latest)},
		Changelog: document.Link{Target: document.Address{URL: release.Changelog.Written()}, Spans: textSpans(siteWords.Changelog)},
	}
}

// projectMadeOf is what a project is made of: the language it is written in, where the profile names one, then what
// it is built on.
func projectMadeOf(project content.Project) []string {
	if project.Language == "" {
		return slices.Clone(project.Stack)
	}
	return append([]string{project.Language}, project.Stack...)
}

// projectPage is a project's own page, a featured one's, or no page where it has none.
func projectPage(project content.Project) document.Page {
	if !project.HasPage() {
		return document.PageOf(document.PageNone)
	}
	return document.Page{Kind: document.PageProject, Slug: project.Slug, Tab: "", Filter: "", Revision: "", Translation: document.Untranslated}
}

// projectRepository is where a project's code lives, under the site's word for it; none where the project names no
// place.
func projectRepository(project content.Project, siteWords words.Words) *document.Repository {
	address := repositoryAddress(project)
	if address == nil {
		return nil
	}
	return &document.Repository{Label: siteWords.Repository, Address: *address}
}

// repositoryAddress is where a project's code lives; none where the project names no place.
func repositoryAddress(project content.Project) *document.Address {
	if project.Repo == "" {
		return nil
	}
	return &document.Address{URL: project.Repo}
}

func factList(profile content.Profile) []document.Fact {
	list := make([]document.Fact, 0, len(profile.Facts))
	for _, fact := range profile.Facts {
		list = append(list, document.Fact{Label: fact.Label, Value: factValue(profile, fact)})
	}
	return list
}

// factValue is a fact's value: its words as written, or the names of the list it is drawn from, each as written.
func factValue(profile content.Profile, fact content.Fact) []document.Span {
	switch fact.From {
	case content.FactFromValue:
		return markedSpans(fact.Value)
	case content.FactFromLanguages:
		return textSpans(strings.Join(profile.LanguageNames(), namesJoint))
	}
	return nil
}

// What parts the names of a list a fact is drawn from
const namesJoint = ", "

func points(bullets []string) []document.Point {
	list := make([]document.Point, 0, len(bullets))
	for _, bullet := range bullets {
		list = append(list, document.Point{Spans: markedSpans(bullet)})
	}
	return list
}

// section is a section under a word of the site, holding one block.
func section(title string, block document.Block) document.Section {
	return document.Section{Title: textSpans(title), Name: "", Blocks: []document.Block{block}}
}

// textSpans is a text with no marks of its own: a word of the site, or the text of a link the profile writes.
func textSpans(text string) []document.Span {
	return []document.Span{document.Text{Text: text}}
}

func linkSpans(target document.Target, text string) []document.Span {
	return []document.Span{document.Link{Target: target, Spans: textSpans(text)}}
}

// spansAround are the words of a phrase with a link to a target, its text, in the phrase's place.
func spansAround(phrase words.Phrase, target document.Target, linked string) []document.Span {
	before, after := phrase.Around()
	return append(append(textSpans(before), linkSpans(target, linked)...), textSpans(after)...)
}
