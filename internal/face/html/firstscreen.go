package html

import (
	"time"

	"github.com/a-h/templ"

	"github.com/vrppaul/paranin/internal/document"
)

// resumeParts are the résumé's opening as the page lays it out (DESIGN.md, Pages): the facts its first screen briefs
// the reader with and the address heading them, beside the head, which ends them with the ways after the mail, and the
// career line under them.
type resumeParts struct {
	brief   []document.Fact
	address []document.Span
	career  careerDrawing
}

// openingPart is what the main part holds where a page shows its opening (document.TabsOf), as a reader of the
// finished work sees it: on a project's page its head and its blocks on the project's grid; on the résumé that opens
// with a brief, the first screen of the facts written and the blog's latest posts; on any other page its head, then
// the opening's blocks.
func (writer PageWriter) openingPart(composed document.Document, opening document.Opening) templ.Component {
	blocks := document.WrittenBlocks(opening.Blocks)
	head := composed.Head
	switch kind := head.Kind.(type) {
	case document.HeadProject:
		return writer.projectMain(head, kind, blocks)
	case document.HeadResume:
		if opening.Brief != nil {
			return writer.resumeMain(head, kind, partsOf(opening.Brief, writer.today))
		}
		return writer.plainMain(head, kind.Role.Spans(), kind.Location, blocks)
	case document.HeadList, document.HeadView, document.HeadPost, document.HeadContact, document.HeadNotice, document.HeadIndex,
		document.HeadCV, document.HeadTab:
	}
	return writer.plainMain(head, head.Subtitle(), nil, blocks)
}

// tabPart is what the main part holds where a page shows a tab past its opening, its blocks under its title in block
// letters as the page's h1: on the résumé the tab stands as a section, the title on a row of its own over its blocks,
// whose headings stand under the h1; on any other page the title heads its blocks, as a page's head does.
func (writer PageWriter) tabPart(kind document.PageKind, title []document.Span, blocks []document.Block) templ.Component {
	heading := titleHeading(document.PlainText(title), writer.spans(title))
	if kind == document.PageResume {
		return writer.resumeSection(blocks, heading, firstHeadingDepth)
	}
	return writer.tabMain(heading, blocks)
}

// partsOf are the résumé's parts round its brief, on a day: the brief's facts written, and the roles on the career
// line, which runs to the day.
func partsOf(briefed *document.Briefed, today time.Time) resumeParts {
	return resumeParts{
		brief: document.WrittenFacts(briefed.Brief.List), address: briefed.Address(),
		career: careerDrawingOf(document.CareerOf(briefed.Roles, today)),
	}
}

// placeLine is where the author is, its parts in one line as the page's words say them.
func (writer PageWriter) placeLine(location *document.Location) templ.Component {
	said := location.Said(writer.frame.Words.BasedIn.Fill)
	parts := make([]templ.Component, 0, len(said))
	for _, part := range said {
		parts = append(parts, text(part))
	}
	return dotLine(parts)
}

// linkLine is links in one line, where a post is discussed, each drawn as any link is.
func (writer PageWriter) linkLine(links []document.Link) templ.Component {
	parts := make([]templ.Component, 0, len(links))
	for _, link := range links {
		parts = append(parts, writer.span(link))
	}
	return dotLine(parts)
}

// wayLine is the ways to the author after the mail in one line, each drawn as a way is.
func (writer PageWriter) wayLine(ways []document.Link) templ.Component {
	parts := make([]templ.Component, 0, len(ways))
	for _, way := range ways {
		parts = append(parts, writer.way(way))
	}
	return dotLine(parts)
}

// dotLine is parts in one line, the line's dot between two. It is joined here, not in a template's loop, where templ
// writes a space before each part.
func dotLine(parts []templ.Component) templ.Component {
	line := make([]templ.Component, 0, len(parts)*dottedWidth)
	for index, part := range parts {
		if index > 0 {
			line = append(line, text(dot))
		}
		line = append(line, part)
	}
	return templ.Join(line...)
}

// dottedWidth is the components a part of a dotted line takes at most: the dot before it, then the part.
const dottedWidth = 2
