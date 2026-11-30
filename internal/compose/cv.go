package compose

import (
	"slices"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/words"
)

// roleStanding is how each role stands in a CV: the profile's own marks, or the choice a CV tailored to a job makes.
type roleStanding func(role content.Role) content.CVStanding

// PrintedCV is the résumé as cv.pdf prints it, its roles standing as the profile marks them.
//
//wrapper:names the CV the site serves, beside one whose roles stand as a job asks
func PrintedCV(snapshot *content.Snapshot) Headed[document.HeadCV] {
	return cvOf(snapshot, func(role content.Role) content.CVStanding { return role.InCV })
}

// cvOf is the résumé as cv.pdf prints it (DESIGN.md, cv.pdf), in the site's own words. Its head is the author's name,
// title and place, on the CV's page. Its blocks are the ways to reach the author, then three sections, each under the
// site's word: the summary, with the skills put forward and the languages beside it; the roles the standing keeps,
// newest first; and the projects the profile keeps in the CV. Its foot is the frame's, as every face's is.
func cvOf(snapshot *content.Snapshot, standing roleStanding) Headed[document.HeadCV] {
	profile, siteWords := snapshot.Profile, snapshot.Own.Words
	person := profile.Person
	kind := document.HeadCV{Role: roleOf(person.Title), Location: placeOf(person)}
	head := document.Head{Page: document.PageOf(document.PageCV), Language: siteWords.Tag(), Title: markedSpans(person.Name), Lead: nil, Kind: kind}
	blocks := []document.Block{
		cvWays(profile, siteWords),
		cvSummary(profile, siteWords),
		cvExperience(profile, siteWords, standing),
		section(siteWords.Projects, cvProjects(profile.Projects)),
	}
	return Headed[document.HeadCV]{Document: document.Document{Head: head, Blocks: blocks}, Kind: kind}
}

// cvWays are the ways to reach the author a CV gives, each a link that reads as its address under no label, as the
// sheet lists them: mail, the site by its host, then the public profiles.
func cvWays(profile content.Profile, siteWords words.Words) document.List {
	addresses := [][]document.Span{
		mailWay(profile.Person, siteWords).Value,
		linkSpans(document.PageOf(document.PageResume), profile.Site.BaseURL.Host()),
	}
	for _, way := range profileWays(profile.Person) {
		addresses = append(addresses, way.Value)
	}
	items := make([]document.Item, 0, len(addresses))
	for _, address := range addresses {
		items = append(items, document.Item{Blocks: []document.Block{document.Paragraph{Spans: address}}})
	}
	return document.List{Ordered: false, Start: 0, Tight: true, Items: items}
}

// cvSummary is the summary under the site's word for it, and beside it, under no name, the skills the experience puts
// forward, a list of their names, then the languages the author speaks, the parts of one line; each left out where the
// profile names none, and no side where it names neither.
func cvSummary(profile content.Profile, siteWords words.Words) document.Section {
	side := []document.Block{}
	if skills := profile.Experience.PutForward; len(skills) > 0 {
		side = append(side, nameList(skills))
	}
	if len(profile.Languages) > 0 {
		languages := make([]string, 0, len(profile.Languages))
		for _, language := range profile.Languages {
			languages = append(languages, language.Name)
		}
		side = append(side, document.Paragraph{Spans: []document.Span{document.NameParts(languages)}})
	}
	blocks := []document.Block{document.Paragraph{Spans: markedSpans(profile.Summary)}}
	if len(side) > 0 {
		blocks = append(blocks, document.Side{Blocks: side})
	}
	return document.Section{Title: textSpans(siteWords.Summary), Name: "", Blocks: blocks}
}

// nameList is names one an item, each as written.
func nameList(names []string) document.List {
	items := make([]document.Item, 0, len(names))
	for _, name := range names {
		items = append(items, document.Item{Blocks: []document.Block{document.Paragraph{Spans: textSpans(name)}}})
	}
	return document.List{Ordered: false, Start: 0, Tight: true, Items: items}
}

// cvExperience is the roles under the site's word for the experience, each as the experience holds it but its
// description, which the CV leaves to the site, and as the standing says: whole, by its heading alone with no points,
// or left out. It opens with nothing, the skills it puts forward standing beside the summary, and has no end.
func cvExperience(profile content.Profile, siteWords words.Words, standing roleStanding) document.Section {
	tab := workTabsOf(resumeTitlesOf(siteWords)).experience
	roles := []document.Entry{}
	for _, role := range profile.Experience.Roles {
		entry := roleEntry(role, profile.SkillGroups, siteWords, tab)
		entry.Description = nil
		switch standing(role) {
		case content.CVWhole:
			roles = append(roles, entry)
		case content.CVHeading:
			entry.Points = nil
			roles = append(roles, entry)
		case content.CVLeftOut:
		}
	}
	experience := document.Experience{Head: document.ExperienceHead{Line: nil, Technologies: nil, AllRoles: nil}, Roles: roles, End: nil}
	return section(siteWords.Experience, experience)
}

// cvProjects are the projects as the projects' list holds them but their line, their descriptions, the auxiliary ones
// and those the profile leaves out of the CV: each featured one by its name, over its line, with what it is made of
// and where its code lives, which the CV leads to; then each told one so, leading nowhere.
func cvProjects(projects content.Projects) document.ProjectList {
	kept := slices.DeleteFunc(slices.Clone(projects.List), func(project content.Project) bool { return project.InCV == content.CVLeftOut })
	list := projectList(content.Projects{Line: "", List: kept})
	for index := range list.Featured {
		list.Featured[index].Description = nil
	}
	for index := range list.Told {
		list.Told[index].Description = nil
	}
	return document.ProjectList{Line: nil, Featured: list.Featured, Auxiliary: nil, Told: list.Told}
}
