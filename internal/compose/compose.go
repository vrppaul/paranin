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
)

// What separates the places a skill was proven, written in one text
const listSeparator = ", "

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
// blog's latest posts; then the page of each project that has one. The site's index lists them.
func pagesOf(snapshot *content.Snapshot, read blog) []Composed {
	profile, words := snapshot.Profile, snapshot.Own.Words
	pages := []Composed{composedPage(Resume(snapshot, read.feedLinks(noSeries), read.latestPosts()), personRecord(profile), words)}
	author := authorOf(profile.Person)
	for _, project := range projectsWithPages(profile.Projects.List) {
		pages = append(pages, composedPage(projectDocument(project, profile, words), workRecord(project, author), words))
	}
	return pages
}

// PageAndTabs are the documents a page is served as: the page whole, then each of its tabs alone.
func (composed Composed) PageAndTabs() []document.Document {
	return slices.Concat([]document.Document{composed.Document}, composed.Tabs)
}

// composedPage is a page of a document and its record, with the document's tabs and their views, in the site's words.
func composedPage(composed document.Document, record Record, words content.Words) Composed {
	tabs := tabDocuments(composed)
	return Composed{Document: composed, Tabs: tabs, Views: viewsOf(tabs, words), Record: record}
}

// tabDocuments are a document's tabs past its opening (document.TabsOf), in their order, each a document of the tab
// alone, for a face that draws a document whole.
func tabDocuments(composed document.Document) []document.Document {
	rest := document.TabsOf(composed).Rest
	documents := make([]document.Document, 0, len(rest))
	for _, tab := range rest {
		documents = append(documents, document.Document{Head: tabHead(composed.Head, tab), Blocks: tab.Blocks})
	}
	return documents
}

// tabHead is the head of a tab shown alone: its page's, naming the tab, under the tab's title, with the language,
// description and feeds of its page's head.
func tabHead(head document.Head, tab document.Tab) document.Head {
	return document.Head{
		Page:        head.Page.InTab(tab.Slug),
		Number:      0,
		Language:    head.Language,
		Greeting:    "",
		Title:       tab.Title,
		Subtitle:    nil,
		Place:       nil,
		Filters:     nil,
		Lead:        nil,
		Version:     nil,
		Project:     nil,
		Post:        nil,
		Description: head.Description,
		Feeds:       head.Feeds,
		Languages:   nil,
		Latest:      nil,
	}
}

// projectsWithPages are the projects that have a page of their own, the featured ones, in their order.
func projectsWithPages(projects []content.Project) []content.Project {
	return slices.DeleteFunc(slices.Clone(projects), func(project content.Project) bool { return project.Level != content.ProjectFeatured })
}

// Resume is the résumé as one document: its head, naming the feeds a reader handed the site's address finds and ending
// its first screen with the blog's latest posts handed it, then three sections, each under the site's word for it, as
// a reader asks of an author: about them and how to reach them, their experience, ending where its reader goes next
// with the same latest posts, and their projects (DESIGN.md, Pages).
func Resume(snapshot *content.Snapshot, feeds []document.Link, latest *document.LatestPosts) document.Document {
	profile, words := snapshot.Profile, snapshot.Own.Words
	titles := resumeTitlesOf(words)
	tabs := workTabsOf(titles)
	reach := ways(profile.Person, profile.Site, words)
	end := experienceEnd(profile, words, reach, tabs.projects, latest)
	return document.Document{
		Head: resumeHead(profile, words, tabs, feeds, latest),
		Blocks: []document.Block{
			aboutSection(profile, reach, titles.about),
			experienceSection(profile.Experience, profile.SkillGroups, words, titles.experience, tabs.experience, end),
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
func resumeTitlesOf(words content.Words) resumeTitles {
	return resumeTitles{
		about:      textSpans(words.Text(content.WordAbout)),
		experience: textSpans(words.Text(content.WordExperience)),
		projects:   textSpans(words.Text(content.WordProjects)),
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

// aboutSection is the section about the author under its title: the summary, the facts, then the ways to reach them,
// which the first screen places as each face chooses.
func aboutSection(profile content.Profile, reach []document.Fact, title []document.Span) document.Section {
	return document.Section{
		Title: title,
		Name:  "",
		Blocks: []document.Block{
			document.Paragraph{Spans: markedSpans(profile.Summary)},
			document.Facts{Kind: document.FactsDetails, List: factList(profile.Facts)},
			document.Facts{Kind: document.FactsWays, List: reach},
		},
	}
}

// indexOf is the site's index, the list of its pages an agent reads first: whose site it is and its headline, then
// the résumé, the page of each project that has one, and the blog's lists and the posts they name, each under the
// site's word for it, the projects' word only where a project has a page. The résumé and a project's page are
// listed by the title and subtitle their own heads open with; the blog's, as blogListings has them.
func indexOf(snapshot *content.Snapshot, read blog) document.Document {
	words := snapshot.Own.Words
	resume := resumeHead(snapshot.Profile, words, workTabsOf(resumeTitlesOf(words)), nil, nil)
	blocks := []document.Block{section(words.Text(content.WordResume), document.Contents{Listings: []document.Listing{listing(resume)}})}
	projects := []document.Listing{}
	for _, project := range projectsWithPages(snapshot.Profile.Projects.List) {
		projects = append(projects, listing(projectHead(project, snapshot.Profile, words)))
	}
	if len(projects) > 0 {
		blocks = append(blocks, section(words.Text(content.WordProjects), document.Contents{Listings: projects}))
	}
	blocks = append(blocks, section(words.Text(content.WordBlog), document.Contents{Listings: blogListings(read, words)}))
	return document.Document{
		Head: document.Head{
			Page:        document.PageOf(document.PageIndex),
			Number:      0,
			Language:    words.Language(),
			Greeting:    "",
			Title:       resume.Title,
			Subtitle:    nil,
			Place:       nil,
			Filters:     nil,
			Lead:        resume.Lead,
			Version:     nil,
			Project:     nil,
			Post:        nil,
			Description: nil,
			Feeds:       nil,
			Languages:   nil,
			Latest:      nil,
		},
		Blocks: blocks,
	}
}

// listing is a page as a list of contents names it: by its head's title and subtitle.
func listing(head document.Head) document.Listing {
	return document.Listing{Target: head.Page, Title: head.Title, Note: head.Subtitle}
}

// resumeHead is the résumé's head, its headline its description, its words for each kind of work leading to a tab: it
// greets the reader before the author's name, names its opening, in the site's words, the feeds handed it, and the
// latest posts its first screen ends with.
func resumeHead(profile content.Profile, words content.Words, tabs workTabs, feeds []document.Link, latest *document.LatestPosts) document.Head {
	person := profile.Person
	headline := headlineSpans(person, tabs)
	return document.Head{
		Page:        document.PageOf(document.PageResume),
		Number:      0,
		Language:    words.Language(),
		Greeting:    words.Text(content.WordGreeting),
		Title:       markedSpans(person.Name),
		Subtitle:    markedSpans(person.Title),
		Place:       placeOf(person, words),
		Filters:     nil,
		Lead:        headline,
		Version:     nil,
		Project:     nil,
		Post:        nil,
		Description: headline,
		Feeds:       feeds,
		Languages:   nil,
		Latest:      latest,
	}
}

// placeOf is where the author is (DESIGN.md, Pages): the city they are based in, in the site's words, then where they
// work from, none where the profile says nowhere; none where it names no city.
func placeOf(person content.Person, words content.Words) *document.Location {
	if person.Location == "" {
		return nil
	}
	return &document.Location{BasedIn: words.Phrase(content.PhraseBasedIn, person.Location), WorksFrom: person.WorksFrom}
}

// ways are the ways to reach the author, in the order a reader tries them: mail, the public profiles, ssh.
func ways(person content.Person, site content.Site, words content.Words) []document.Fact {
	mail := document.Mail{Address: person.Email}
	list := []document.Fact{{Label: words.Text(content.WordMail), Value: linkSpans(mail, person.Email)}}
	for _, link := range person.Links {
		list = append(list, document.Fact{Label: link.Label, Value: linkSpans(document.Address{URL: link.URL}, link.Text)})
	}
	return append(list, document.Fact{Label: words.Text(content.WordSSH), Value: []document.Span{document.Code{Text: sshCommand(site.SSHHost, anyUser)}}})
}

// experienceSection is the author's work under its title, as one experience: its head, its line and the skills it
// puts forward, each by its name and how long it was used; then each role, with the technologies it worked with; then
// its end, handed it. Each technology a role names leads to the experience's tab filtered by it.
func experienceSection(
	experience content.Experience, groups []content.SkillGroup, words content.Words, title []document.Span, tab document.Page, end document.ExperienceEnd,
) document.Section {
	roles := make([]document.Entry, 0, len(experience.Roles))
	for _, role := range experience.Roles {
		roles = append(roles, document.Entry{
			Period:       periodOf(role.Start, role.End, words),
			Title:        markedSpans(role.Company),
			Subtitle:     markedSpans(role.Title),
			Technologies: roleTechnologiesOf(technologiesOf(role.Company, groups, tab), words),
			Points:       points(role.Bullets),
			Description:  paragraphs(role.Description),
			FilteredOut:  false,
		})
	}
	head := document.ExperienceHead{Line: markedSpans(experience.Line), Technologies: putForward(experience.PutForward, groups, words, roles), AllRoles: nil}
	return document.Section{Title: title, Name: "", Blocks: []document.Block{document.Experience{Head: head, Roles: roles, End: end}}}
}

// experienceEnd is where the experience's reader goes next (DESIGN.md, ExperienceEnd), each part under the site's word:
// the mail and the profiles among the ways to reach the author; the projects with a page of their own and the way to
// them all, none where no project has a page; and the blog's latest posts handed it.
func experienceEnd(profile content.Profile, words content.Words, reach []document.Fact, projectsTab document.Page, latest *document.LatestPosts) document.ExperienceEnd {
	contact := document.Contact{
		Title:    textSpans(words.Text(content.WordContact)),
		Mail:     document.Mail{Address: profile.Person.Email},
		Profiles: document.ProfilesOf(reach),
	}
	return document.ExperienceEnd{Contact: contact, Projects: projectPanes(profile.Projects.List, words, projectsTab), Blog: latest}
}

// projectPanes are the projects with a page of their own as panes, in the profile's order, under the site's word for
// them, after the way to them all on their tab; none where no project has a page.
func projectPanes(projects []content.Project, words content.Words, projectsTab document.Page) *document.ProjectPanes {
	withPages := projectsWithPages(projects)
	if len(withPages) == 0 {
		return nil
	}
	panes := make([]document.OtherProject, 0, len(withPages))
	for _, project := range withPages {
		panes = append(panes, projectPane(project))
	}
	return &document.ProjectPanes{Title: textSpans(words.Text(content.WordOwnProjects)), All: allProjects(projectsTab, words), List: panes}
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

// roleTechnologiesOf are what a role worked with: the technologies named, or, where none is, the site's gap still to
// fill, which naming one in a skill's sources fills.
func roleTechnologiesOf(named []document.Technology, words content.Words) document.RoleTechnologies {
	if len(named) == 0 {
		return document.TechnologiesToFill{Gap: document.Gap{Text: words.Text(content.WordTechnologiesToFill)}}
	}
	return document.NamedTechnologies{List: named}
}

// technologyOf is a technology by its name, leading to the experience's tab filtered by it, by its name's slug.
func technologyOf(name string, tab document.Page) document.Technology {
	return document.Technology{Name: name, View: tab.FilteredBy(document.SlugOf(name)), Current: false}
}

// putForward are the skills of names the groups list as technologies, each by its name and how long it was used, as
// the skills' list writes it, leading where the roles' technology of its name leads, nowhere where no role names it;
// the check holds every name to a skill of a group.
func putForward(names []string, groups []content.SkillGroup, words content.Words, roles []document.Entry) []document.UsedTechnology {
	durations := map[string]content.Duration{}
	for _, group := range groups {
		for _, skill := range group.Skills {
			durations[skill.Name] = skill.Duration
		}
	}
	named := map[string]document.Technology{}
	for _, role := range roles {
		for _, technology := range role.Named() {
			named[technology.Name] = technology
		}
	}
	technologies := make([]document.UsedTechnology, 0, len(names))
	for _, name := range names {
		technology, isNamed := named[name]
		if !isNamed {
			technology = document.Technology{Name: name, View: document.PageOf(document.PageNone), Current: false}
		}
		technologies = append(technologies, document.UsedTechnology{Technology: technology, Used: durationSpans(durations[name], words)})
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
			})
		case content.ProjectAuxiliary:
			list.Auxiliary = append(list.Auxiliary, document.AuxiliaryProject{Name: name, Tagline: tagline, Repository: document.Address{URL: project.Repo}})
		case content.ProjectTold:
			list.Told = append(list.Told, document.ToldProject{Name: name, Tagline: tagline, Description: description})
		}
	}
	return list
}

// projectDocument is a project's own page, one of the profile's: its head, then its story's sections, then its details,
// where it has any, all named from one set of anchors, so no two share a name.
func projectDocument(project content.Project, profile content.Profile, words content.Words) document.Document {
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
	return document.Document{Head: projectHead(project, profile, words), Blocks: blocks}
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
			Recording:   document.File{Page: page, Name: clip.File},
			Still:       document.File{Page: page, Name: clip.Still},
			StillWidth:  clip.Picture.Width,
			StillHeight: clip.Picture.Height,
			Shows:       markedSpans(clip.Shows),
			Length:      clip.Recording.Length,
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
// and its details, its recording and its still.
func projectFilesOf(projects []content.Project) []ProjectFile {
	files := []ProjectFile{}
	for _, project := range projectsWithPages(projects) {
		page := projectPage(project)
		for _, section := range slices.Concat(project.Sections, project.Details) {
			if clip := section.Clip; clip != nil {
				files = append(files,
					ProjectFile{File: document.File{Page: page, Name: clip.File}, MediaType: clip.Recording.MediaType, Body: clip.Recording.Body},
					ProjectFile{File: document.File{Page: page, Name: clip.Still}, MediaType: clip.Picture.MediaType, Body: clip.Picture.Body},
				)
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
// line, what it does, its description, what gets it and tells about it, and where its reader goes next.
func projectHead(project content.Project, profile content.Profile, words content.Words) document.Head {
	description := markedSpans(project.Description)
	return document.Head{
		Page:        projectPage(project),
		Number:      0,
		Language:    words.Language(),
		Greeting:    "",
		Title:       markedSpans(project.Name),
		Subtitle:    markedSpans(project.Tagline),
		Place:       nil,
		Filters:     nil,
		Lead:        description,
		Version:     nil,
		Project:     projectPart(project, profile, words),
		Post:        nil,
		Description: description,
		Feeds:       nil,
		Languages:   nil,
		Latest:      nil,
	}
}

// projectPart is what a project's head says of it beside its name and lines, each part under the site's word: where
// its code lives; its install's command and the other ways, each note as prose and each command as written; what it is
// made of, where its releases are read and its licence; and where its reader goes next, the profile's other projects
// with a page, the way to them all on the résumé's tab of them, and the author's mail.
func projectPart(project content.Project, profile content.Profile, words content.Words) *document.Project {
	install, alternatives := projectInstall(project.Install)
	projectsTab := workTabsOf(resumeTitlesOf(words)).projects
	return &document.Project{
		Repository:   projectRepository(project, words),
		Install:      install,
		Alternatives: alternatives,
		Stack:        projectMadeOf(project),
		Release:      projectRelease(project.Release, words),
		Licence:      project.Licence,
		Others:       otherProjects(project, profile.Projects.List),
		AllProjects:  allProjects(projectsTab, words),
		Mail:         document.Mail{Address: profile.Person.Email},
		Labels: document.ProjectLabels{
			Install: words.Text(content.WordInstall),
			Stack:   words.Text(content.WordStack),
			Release: words.Text(content.WordRelease),
			Licence: words.Text(content.WordLicence),
			Others:  words.Text(content.WordOtherProjects),
			Contact: words.Text(content.WordContact),
		},
	}
}

// allProjects is the way to every project, the résumé's tab of them, by the site's words.
func allProjects(projectsTab document.Page, words content.Words) document.Link {
	return document.Link{Target: projectsTab, Spans: textSpans(words.Text(content.WordAllProjects))}
}

// otherProjects are the projects with a page of their own a project's page leads to, in the profile's order, the
// project itself left out, each as a pane.
func otherProjects(project content.Project, projects []content.Project) []document.OtherProject {
	others := []document.OtherProject{}
	for _, other := range projectsWithPages(projects) {
		if other.Slug != project.Slug {
			others = append(others, projectPane(other))
		}
	}
	return others
}

// projectPane is a project with a page of its own as a pane leads to it: by its name, its tagline, what it is made of
// and its page.
func projectPane(project content.Project) document.OtherProject {
	return document.OtherProject{Name: markedSpans(project.Name), Tagline: markedSpans(project.Tagline), Stack: projectMadeOf(project), Page: projectPage(project)}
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
func projectRelease(release *content.Release, words content.Words) *document.Release {
	if release == nil {
		return nil
	}
	return &document.Release{
		Latest:    document.Link{Target: document.Address{URL: release.Latest.Written()}, Spans: textSpans(words.Text(content.WordLatest))},
		Changelog: document.Link{Target: document.Address{URL: release.Changelog.Written()}, Spans: textSpans(words.Text(content.WordChangelog))},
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
	if project.Level != content.ProjectFeatured {
		return document.PageOf(document.PageNone)
	}
	return document.Page{Kind: document.PageProject, Slug: project.Slug, Tab: "", Filter: "", Revision: "", Translation: document.Untranslated}
}

// projectRepository is where a project's code lives, under the site's word for it; none where the project names no
// place.
func projectRepository(project content.Project, words content.Words) *document.Repository {
	if project.Repo == "" {
		return nil
	}
	return &document.Repository{Label: words.Text(content.WordRepository), Address: document.Address{URL: project.Repo}}
}

// listedSkill is a skill as the hidden list of skills holds it: its name, how long in text and in months, the places it
// was proven in one text, and whether the author is still learning it.
func listedSkill(skill content.Skill, words content.Words) document.Skill {
	return document.Skill{
		Name:     markedSpans(skill.Name),
		Duration: durationSpans(skill.Duration, words),
		Months:   skill.Duration.Months(),
		Sources:  markedSpans(strings.Join(skill.Sources, listSeparator)),
		Learning: skill.Learning,
	}
}

// durationSpans are how long a skill was used, by every kind a snapshot holds: a span as written, a gap as a gap
// still to fill, and a skill used on the side or still being learnt in the site's words.
func durationSpans(duration content.Duration, words content.Words) []document.Span {
	switch duration.Kind() {
	case content.DurationMeasured:
		return textSpans(duration.Written())
	case content.DurationGap:
		return markedSpans(duration.Written())
	case content.DurationSide:
		return textSpans(words.Text(content.WordSide))
	case content.DurationLearning:
		return textSpans(words.Text(content.WordLearning))
	}
	// A snapshot holds no other kind: a load refuses a duration it cannot read and one left out alike. Shown as
	// written, such a duration would say what the content says
	return textSpans(duration.Written())
}

func factList(facts []content.Fact) []document.Fact {
	list := make([]document.Fact, 0, len(facts))
	for _, fact := range facts {
		list = append(list, document.Fact{Label: fact.Label, Value: markedSpans(fact.Value)})
	}
	return list
}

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
