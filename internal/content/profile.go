package content

// The marks a text of the profile may carry, which the faces draw: ==text== a result worth highlighting, [text] a gap
// the author has still to fill, and `text` code, inside which no mark is read. Prose and titles carry them: a name, a
// title, a line, a point, a paragraph, a description, a value. A label, a place, a language's name, a stack's or a
// technology's name, an address, a link's text and a command are shown as written
const (
	HighlightMark = "=="
	GapOpening    = "["
	GapClosing    = "]"
	CodeMark      = "`"
)

// Profile is the résumé: who, what they did and made, what they can do, and how to reach them.
type Profile struct {
	Site         Site         `yaml:"site"`
	Person       Person       `yaml:"person"`
	Summary      string       `yaml:"summary"`
	Availability Availability `yaml:"availability"`
	Facts        []Fact       `yaml:"facts"`
	Experience   Experience   `yaml:"experience"`
	Projects     Projects     `yaml:"projects"`
	SkillGroups  []SkillGroup `yaml:"skill_groups"`
	Languages    []Language   `yaml:"languages"`
	Contact      Contact      `yaml:"contact"`
}

// Site is where the résumé is found: its address, with no slash at the end, and the host a terminal reaches it at over
// ssh, which every ssh command the site writes names; and the tag authority the feeds and their posts are named by for
// good, wherever the site moves (RFC 4151).
type Site struct {
	BaseURL      WebAddress `yaml:"base_url"`
	SSHHost      string     `yaml:"ssh_host"`
	TagAuthority string     `yaml:"tag_authority"`
}

// Person is who the résumé is about: among the rest, their title as its parts, each a fact a face writes whole with
// the site's mark between two, the city they are based in, as the page writes it, and where they work from.
type Person struct {
	Name           string        `yaml:"name"`
	AlternateNames []string      `yaml:"alternate_names"`
	Title          []string      `yaml:"title"`
	Headline       string        `yaml:"headline"`
	HeadlineLinks  HeadlineLinks `yaml:"headline_links"`
	Location       string        `yaml:"location"`
	WorksFrom      string        `yaml:"works_from"`
	Email          string        `yaml:"email"`
	Links          []SocialLink  `yaml:"links"`
}

// HeadlineLinks are the words of the headline that name the author's two kinds of work, each once, each a link to the
// tab that holds it: the experience's and the projects'.
type HeadlineLinks struct {
	Experience string `yaml:"experience"`
	Projects   string `yaml:"projects"`
}

// SocialLink is a public profile: its label, its address, and how the address is written out.
type SocialLink struct {
	Label string `yaml:"label"`
	URL   string `yaml:"url"`
	Text  string `yaml:"text"`
}

// Availability is whether the author is open to offers, as a chat's status says it: open, with the work he looks for,
// prose, and the month he is free from; or not looking, which names neither.
type Availability struct {
	Open       bool   `yaml:"open"`
	LookingFor string `yaml:"looking_for"`
	From       Month  `yaml:"from"`
}

// Fact is a label and its value, written in place or drawn from a list of the profile it names.
type Fact struct {
	Label string     `yaml:"label"`
	Value string     `yaml:"value"`
	From  FactSource `yaml:"from"`
}

// FactSource is the list of the profile a fact's value is drawn from.
type FactSource string

const (
	// FactFromValue is no list: the fact's value is written in the fact
	FactFromValue FactSource = ""
	// FactFromLanguages is the languages the author speaks, joined as the fact's value
	FactFromLanguages FactSource = "languages"
)

// LanguageNames are the names of the languages the author speaks, in their order.
func (profile Profile) LanguageNames() []string {
	names := make([]string, 0, len(profile.Languages))
	for _, language := range profile.Languages {
		names = append(names, language.Name)
	}
	return names
}

// Experience is the author's work: its line, the one thing a reader should keep of it; the skills it puts forward, by
// their names in the skill groups, which give how long each was used; and the roles, in their order.
type Experience struct {
	Line       string   `yaml:"line"`
	PutForward []string `yaml:"put_forward"`
	Roles      []Role   `yaml:"roles"`
}

// Role is one place of work: its points, its description, paragraphs that tell it at length, and how it stands in the
// CV. A role still held ends "current". The company's own site, where the profile names one, is what a search engine
// tells the company by in the résumé's record; the page shows none.
type Role struct {
	Company     string     `yaml:"company"`
	CompanySite WebAddress `yaml:"company_site"`
	Title       string     `yaml:"title"`
	Start       Month      `yaml:"start"`
	End         Month      `yaml:"end"`
	Bullets     []string   `yaml:"bullets"`
	Description []string   `yaml:"description"`
	InCV        CVStanding `yaml:"cv"`
}

// CVStanding is how a role or a project stands in the CV (DESIGN.md, cv.pdf); the site shows each whole whatever it
// says.
type CVStanding string

const (
	// CVWhole is a role or a project standing whole: the standing of one that names none
	CVWhole CVStanding = ""
	// CVHeading is a role standing by its heading alone: its company, its dates, its title and its technologies
	CVHeading CVStanding = "heading"
	// CVLeftOut is a role or a project the CV leaves out
	CVLeftOut CVStanding = "none"
)

// roleStandings are whether a role may take each standing in the CV: every one. exhaustive holds the literal to every
// CVStanding, so a standing added to the constants is weighed here too.
func roleStandings() map[CVStanding]bool {
	return map[CVStanding]bool{CVWhole: true, CVHeading: true, CVLeftOut: true}
}

// projectStandings are whether a project may take each standing in the CV: whole or left out, a project having no
// heading to stand by. exhaustive holds the literal to every CVStanding, as roleStandings'.
func projectStandings() map[CVStanding]bool {
	return map[CVStanding]bool{CVWhole: true, CVHeading: false, CVLeftOut: true}
}

// Projects are the author's projects: their line, the one thing a reader should keep of them, as the experience has
// its own; and the projects, in their order.
type Projects struct {
	Line string    `yaml:"line"`
	List []Project `yaml:"list"`
}

// Project is a piece of work that can be checked. Its slug names it in every address; its level says how the
// projects' tab shows it, and its standing whether the CV holds it, whole or not at all. Its stack is what it is built
// on, by name, after the language it is written in; its licence a word, as SPDX names one. A featured project's page
// tells its story in its sections, then the details a user looks up.
type Project struct {
	Slug        string       `yaml:"slug"`
	Name        string       `yaml:"name"`
	Level       ProjectLevel `yaml:"level"`
	InCV        CVStanding   `yaml:"cv"`
	Tagline     string       `yaml:"tagline"`
	Description string       `yaml:"description"`
	Language    string       `yaml:"language"`
	Stack       []string     `yaml:"stack"`
	Repo        string       `yaml:"repo"`
	Install     *Install     `yaml:"install"`
	Release     *Release     `yaml:"release"`
	Licence     string       `yaml:"licence"`
	Sections    []Section    `yaml:"sections"`
	Details     []Section    `yaml:"details"`
}

// HasPage is whether the project has a page of its own, which a featured project alone has.
func (project Project) HasPage() bool {
	return project.Level == ProjectFeatured
}

// ProjectLevel is how far the projects' tab puts a project forward (DESIGN.md, ProjectList).
type ProjectLevel string

const (
	// ProjectFeatured is a project with a page of its own, a detailed tile on the tab leading there
	ProjectFeatured ProjectLevel = "featured"
	// ProjectAuxiliary is a small tile on the tab, leading to the project's repository
	ProjectAuxiliary ProjectLevel = "auxiliary"
	// ProjectTold is a project told in words alone, with no link
	ProjectTold ProjectLevel = "told"
)

// projectLevels are the levels a project may stand at, each named once. exhaustive holds the literal to every
// ProjectLevel, so a level added to the constants is added here too.
func projectLevels() map[ProjectLevel]bool {
	return map[ProjectLevel]bool{ProjectFeatured: true, ProjectAuxiliary: true, ProjectTold: true}
}

// Install is how a project is installed: its command, and the other ways, each taken instead where its note says.
type Install struct {
	Command      string        `yaml:"command"`
	Alternatives []Alternative `yaml:"alternatives"`
}

// Alternative is another way to install a project: a note on when to take it instead, and its command.
type Alternative struct {
	Note    string `yaml:"note"`
	Command string `yaml:"command"`
}

// Release is where a project's releases are read: its newest, and the history of them all.
type Release struct {
	Latest    WebAddress `yaml:"latest"`
	Changelog WebAddress `yaml:"changelog"`
}

// Section is a titled part of a project's page: its paragraphs, then its points; and what adds to it, its clip and its
// links.
type Section struct {
	Title      string   `yaml:"title"`
	Paragraphs []string `yaml:"paragraphs"`
	Points     []string `yaml:"points"`
	Clip       *Clip    `yaml:"clip"`
	Links      []Link   `yaml:"links"`
}

// Clip is a recording of a project at work, which a section of its page shows as a still that leads to the recording
// (DESIGN.md, ProjectSection): the still, a picture, a file of the project's own folder, a frame of the recording;
// the address of the project's README, where the recording plays; and a line on what it shows. The site hosts no
// recording. The load reads the still whole.
type Clip struct {
	Still string     `yaml:"still"`
	URL   WebAddress `yaml:"url"`
	Shows string     `yaml:"shows"`
	// Picture is the still as the load reads it
	Picture Picture `yaml:"-"`
}

// Link is a place outside the site a section of a project's page leads to: its name, its address and a line on what
// a reader finds there.
type Link struct {
	Name string     `yaml:"name"`
	URL  WebAddress `yaml:"url"`
	Line string     `yaml:"line"`
}

// SkillGroup is a group of skills, under its title; the profile lists the groups, and the skills in each, in
// their order.
type SkillGroup struct {
	Title  string  `yaml:"title"`
	Skills []Skill `yaml:"skills"`
}

// Skill is something the author can do, where it was proven, and whether he is still learning it, which keeps it out
// of what the site's records say he knows.
type Skill struct {
	Name     string   `yaml:"name"`
	Sources  []string `yaml:"sources"`
	Learning bool     `yaml:"learning"`
}

// Language is a language the author speaks.
type Language struct {
	Name string `yaml:"name"`
}

// Contact is what the contact form offers: what a message may be about, and the salary range it asks for.
type Contact struct {
	About  []string `yaml:"about"`
	Salary Salary   `yaml:"salary"`
}

// Salary is the range the form offers, in whole units of a currency per period, and the choice of what a message is
// about that it is asked for. Past SoftMax the range has no upper limit.
type Salary struct {
	For        string   `yaml:"for"`
	Min        int      `yaml:"min"`
	SoftMax    int      `yaml:"soft_max"`
	Currencies []string `yaml:"currencies"`
	Period     string   `yaml:"period"`
}

// ClosedBrackets is how many steps of equal width the salary's range is offered in from Min to SoftMax, before the one
// open past it (D17); a range narrower than that has a step no unit wide.
const ClosedBrackets = 4
