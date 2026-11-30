package html

import (
	"time"

	"github.com/a-h/templ"

	"github.com/vrppaul/paranin/internal/document"
)

// resumeParts are the résumé's opening as the page lays it out (DESIGN.md, Pages): the facts its first screen briefs
// the reader with, the address heading them and the profiles ending them, beside the head, and the career line under
// them.
type resumeParts struct {
	brief    []document.Fact
	address  []document.Span
	profiles []document.Link
	career   careerDrawing
}

// mainPart is what a page's main part holds, and whether it shows the primary button, which opens the form's Dialog
// the page then holds.
type mainPart struct {
	shown     templ.Component
	opensForm bool
}

// openingPart is what the main part holds where a page shows its opening (document.TabsOf), as a reader of the
// finished work sees it: on a project's page its head and its blocks on the project's grid, and the primary button at
// its end; on the résumé that opens with a brief, the first screen of the facts written, the primary button among
// them, and the blog's latest posts; on any other page its head, then the opening's blocks.
func (writer PageWriter) openingPart(composed document.Document, opening document.Opening) mainPart {
	blocks := document.WrittenBlocks(opening.Blocks)
	head := composed.Head
	switch kind := head.Kind.(type) {
	case document.HeadProject:
		return mainPart{shown: writer.projectMain(head, kind, blocks), opensForm: true}
	case document.HeadResume:
		if opening.Brief != nil {
			return mainPart{shown: writer.resumeMain(head, kind, partsOf(opening.Brief, writer.today)), opensForm: true}
		}
		return mainPart{shown: writer.plainMain(head, kind.Subtitle, kind.Location, blocks), opensForm: writesFrom(blocks)}
	case document.HeadList, document.HeadView, document.HeadPost, document.HeadContact, document.HeadIndex, document.HeadTab:
	}
	return mainPart{shown: writer.plainMain(head, head.Subtitle(), nil, blocks), opensForm: writesFrom(blocks)}
}

// tabPart is what the main part holds where a page shows a tab past its opening, its blocks under its title in block
// letters as the page's h1: on the résumé the tab stands as a section, the title on a row of its own over its blocks,
// whose headings stand under the h1; on any other page the title heads its blocks, as a page's head does.
func (writer PageWriter) tabPart(kind document.PageKind, title []document.Span, blocks []document.Block) mainPart {
	heading := titleHeading(document.PlainText(title), writer.spans(title))
	if kind == document.PageResume {
		return mainPart{shown: writer.resumeSection(blocks, heading, firstHeadingDepth), opensForm: writesFrom(blocks)}
	}
	return mainPart{shown: writer.tabMain(heading, blocks), opensForm: writesFrom(blocks)}
}

// partsOf are the résumé's parts round its brief, on a day: the brief's facts written, and the roles on the career
// line, which runs to the day.
func partsOf(briefed *document.Briefed, today time.Time) resumeParts {
	return resumeParts{
		brief: document.WrittenFacts(briefed.Brief.List), address: briefed.Address(), profiles: document.ProfilesOf(briefed.OtherWays()),
		career: careerDrawingOf(document.CareerOf(briefed.Roles, today)),
	}
}

// placeLine is where the author is, its parts in one line, the line's dot between two. It is joined here, not in a
// template's loop, where templ writes a space before each part.
func placeLine(location *document.Location) templ.Component {
	parts := []templ.Component{}
	for index, part := range location.Parts() {
		if index > 0 {
			parts = append(parts, text(dot))
		}
		parts = append(parts, text(part))
	}
	return templ.Join(parts...)
}

// linkLine is links in one line, the brief's ways to the author's profiles or where a post is discussed, each drawn as
// any link is, the line's dot between two. It is joined here, not in a template's loop, where templ writes a space
// before each part.
func (writer PageWriter) linkLine(links []document.Link) templ.Component {
	parts := make([]templ.Component, 0, len(links))
	for index, link := range links {
		if index > 0 {
			parts = append(parts, text(dot))
		}
		parts = append(parts, writer.span(link))
	}
	return templ.Join(parts...)
}
