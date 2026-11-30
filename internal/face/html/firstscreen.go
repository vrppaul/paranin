package html

import (
	"slices"
	"time"

	"github.com/a-h/templ"

	"github.com/vrppaul/paranin/internal/document"
)

// resumeParts are the résumé's opening as the page lays it out (DESIGN.md, Pages): the facts its first screen briefs
// the reader with, the address heading them and the CV and the profiles ending them, beside the head, and the career
// line under them.
type resumeParts struct {
	brief    []document.Fact
	address  []document.Span
	profiles []document.Link
	career   careerDrawing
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
			return writer.resumeMain(head, kind, partsOf(opening.Brief, kind.PrintedCV, writer.today))
		}
		return writer.plainMain(head, kind.Role.Spans(), kind.Location, blocks)
	case document.HeadList, document.HeadView, document.HeadPost, document.HeadContact, document.HeadIndex, document.HeadCV,
		document.HeadTab:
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

// partsOf are the résumé's parts round its brief, on a day: the brief's facts written, the way to the CV where the
// head gives one before the profiles, and the roles on the career line, which runs to the day.
func partsOf(briefed *document.Briefed, printedCV *document.Link, today time.Time) resumeParts {
	profiles := document.ProfilesOf(briefed.OtherWays())
	if printedCV != nil {
		profiles = slices.Insert(profiles, 0, *printedCV)
	}
	return resumeParts{
		brief: document.WrittenFacts(briefed.Brief.List), address: briefed.Address(), profiles: profiles,
		career: careerDrawingOf(document.CareerOf(briefed.Roles, today)),
	}
}

// placeLine is where the author is, its parts in one line as the page's words say them, the line's dot between two. It
// is joined here, not in a template's loop, where templ writes a space before each part.
func (writer PageWriter) placeLine(location *document.Location) templ.Component {
	parts := []templ.Component{}
	for index, part := range location.Said(writer.frame.Words.BasedIn.Fill) {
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
