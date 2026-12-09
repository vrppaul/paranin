package document

// Project is what a project's page says of it beside its name and lines (DESIGN.md, ProjectHead): what gets the
// project, where its code lives, how it is installed and when another way is taken instead; and what tells about it,
// what it is made of, where its releases are read and its licence, each as far as the profile gives it. Then where its
// reader goes next (DESIGN.md, ProjectEnd): the series about it, the author's other projects, the way to them all,
// and the author's mail.
type Project struct {
	// Repository is where the project's code lives; none where the profile names no place
	Repository *Repository
	// Install is the command that installs the project; none where the profile gives none
	Install string
	// Alternatives are the other ways to install it, each with a note on when to take it instead
	Alternatives []Alternative
	// Stack is what the project is made of, each name whole: the language it is written in, then what it is built
	// on; none where the profile names nothing
	Stack []string
	// Release is where the project's releases are read; none where the profile gives none
	Release *Release
	// Licence is the project's licence, a word; none where the profile names none
	Licence string
	// Series are the series about the project with a part out, in their names' order; none where no series is about it
	Series []ProjectSeries
	// Others are the author's other projects with a page of their own; none where the author has no other
	Others  *ProjectPanes
	Contact Contact
	// Labels are the site's words over each part, for a face that labels them
	Labels ProjectLabels
}

// ProjectSeries is a series about a project as the project's page shows it at its end (DESIGN.md, ProjectEnd): its
// title; the way to its group on the blog's list by series, saying how many parts it holds; and its parts out, newest
// first, each as its tile in its series' own group, with the releases it covers.
type ProjectSeries struct {
	Title []Span
	All   Link
	Posts []ListedPost
}

// OtherProject is a project with a page of its own as a pane that leads to its page.
type OtherProject struct {
	Name    []Span
	Tagline []Span
	Stack   []string
	Page    Page
}

// Alternative is a way to install a project instead of its install: a note on when to take it, and its command.
type Alternative struct {
	Note    []Span
	Command string
}

// Release is where a project's releases are read: a link to the newest, and one to their history, each by the site's
// word.
type Release struct {
	Latest    Link
	Changelog Link
}

// ProjectLabels are the site's words over the parts of a project's head that a face labels.
type ProjectLabels struct {
	Install string
	Stack   string
	Release string
	Licence string
}

// EndSections are where a project's reader goes next as a face that writes them as more of the page's sections: each
// series about it, under its title, the way to its group on the blog's list and its parts out as the list names them;
// where the project has others, under the heading over them, the way to them all and each other project, a link by its
// name with its tagline; then, under the site's word for contact, the author's mail.
func (project Project) EndSections() []Section {
	sections := []Section{}
	for _, series := range project.Series {
		sections = append(sections, Section{
			Title: series.Title, Name: "", Blocks: []Block{Paragraph{Spans: []Span{series.All}}, Posts{Line: nil, Count: nil, List: series.Posts}},
		})
	}
	if others := project.Others; others != nil {
		sections = append(sections, Section{
			Title: others.Title, Name: "", Blocks: []Block{Paragraph{Spans: []Span{others.All}}, Contents{Listings: others.Listings()}},
		})
	}
	contact := Section{Title: project.Contact.Title, Name: "", Blocks: []Block{Paragraph{Spans: []Span{project.Contact.Mail.Link()}}}}
	return append(sections, contact)
}

// Listings are the panes as a face that lists pages by their titles and lines lists them.
func (panes ProjectPanes) Listings() []Listing {
	listings := make([]Listing, 0, len(panes.List))
	for _, pane := range panes.List {
		listings = append(listings, Listing{Target: pane.Page, Title: pane.Name, Note: pane.Tagline})
	}
	return listings
}

// InstallFact is the install as a face that lists commands among facts writes it, under the site's word; none where
// the project gives no install.
func (project Project) InstallFact() (Fact, bool) {
	if project.Install == "" {
		return Fact{Label: "", Value: nil}, false
	}
	return CommandFact(project.Labels.Install, project.Install), true
}

// Told is a thing that tells about a project: its label, the site's word, and its parts, names or links.
type Told struct {
	Label string
	Parts Parts
}

// About is what tells about the project, in the order DESIGN.md's ProjectHead gives, as far as the project gives
// each: what it is made of, a part a name; its release, a link to its newest and one to their history; its licence.
func (project Project) About() []Told {
	told := []Told{}
	if len(project.Stack) > 0 {
		told = append(told, Told{Label: project.Labels.Stack, Parts: NameParts(project.Stack)})
	}
	if release := project.Release; release != nil {
		told = append(told, Told{Label: project.Labels.Release, Parts: Parts{List: [][]Span{{release.Latest}, {release.Changelog}}}})
	}
	if project.Licence != "" {
		told = append(told, Told{Label: project.Labels.Licence, Parts: NameParts([]string{project.Licence})})
	}
	return told
}

// AboutFacts are what tells about the project as a face that writes it as text lists it among facts: each under its
// label, its parts its value.
func (project Project) AboutFacts() []Fact {
	about := project.About()
	facts := make([]Fact, 0, len(about))
	for _, told := range about {
		facts = append(facts, Fact{Label: told.Label, Value: told.Parts.Spans()})
	}
	return facts
}

// NameParts are names as parts a face joins, each name a text alone: what a project is made of, or the technologies
// a role was done with.
func NameParts(names []string) Parts {
	parts := make([][]Span, 0, len(names))
	for _, name := range names {
		parts = append(parts, []Span{Text{Text: name}})
	}
	return Parts{List: parts}
}
