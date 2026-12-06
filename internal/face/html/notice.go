package html

import (
	"github.com/a-h/templ"

	"github.com/vrppaul/paranin/internal/document"
)

// Notice writes a notice, a page the site writes of itself, as a page of HTML (DESIGN.md, Article): what the page says
// of itself, with no record, then its title and lead, its outline and its article, drawn as a post's body is, and the
// foot line, the notice its one window, its command line going to its headings too.
func (writer PageWriter) Notice(composed document.Document) string {
	head := composed.Head
	drawn := writer.articleOf(composed.Blocks)
	main := writer.noticeMain(head, drawn.outline, templ.Join(drawn.parts...), document.NotesOf(composed.Blocks))
	foot := writer.footOf(head, head.Page, document.TabsOf(composed), document.PlacesOf(composed))
	return rendered(writer.page(head.Language, writer.metadataOf(head, head.Title, nil), main, foot))
}
