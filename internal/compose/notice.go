package compose

import (
	"github.com/yuin/goldmark/ast"

	"github.com/vrppaul/paranin/internal/document"
)

// privacyPagesOf are the privacy page in each blog's language, by the translation it is in, its body's code as Prepare
// split it.
func privacyPagesOf(blogs []blog, codes map[ast.Node]document.CodeBlock) map[string]Headed[document.HeadNotice] {
	pages := make(map[string]Headed[document.HeadNotice], len(blogs))
	for _, read := range blogs {
		pages[read.words.Translation()] = read.privacyPage(codes)
	}
	return pages
}

// privacyPage is the privacy notice in the blog's language as every face draws it: its title, its line as its lead
// and its page's description, then its body as a post's is read, its code as Prepare split it. The load holds a notice
// to no picture, no widget and no link inside the site, so its body reads none.
func (read blog) privacyPage(codes map[ast.Node]document.CodeBlock) Headed[document.HeadNotice] {
	notice, page := read.privacy, read.privacyAt()
	description := textSpans(notice.Description)
	kind := document.HeadNotice{Description: description}
	body := bodyReader{
		body: notice.Body, page: page, pictures: nil, links: nil, paths: nil, codes: codes, notes: map[int][]document.Span{}, anchors: anchors{},
	}
	head := document.Head{Page: page, Language: read.words.Tag(), Title: textSpans(notice.Title), Lead: description, Kind: kind}
	return Headed[document.HeadNotice]{Document: document.Document{Head: head, Blocks: body.bodyBlocks()}, Kind: kind}
}

// privacyAt is the privacy page in the blog's language.
//
//wrapper:names the privacy page of a language, which its document and every link to it are at
func (read blog) privacyAt() document.Page {
	return document.PageOf(document.PagePrivacy).InLanguage(read.words.Translation())
}

// privacyLink is the privacy page in the blog's language, by its notice's title.
func (read blog) privacyLink() document.Link {
	return document.Link{Target: read.privacyAt(), Spans: textSpans(read.privacy.Title)}
}
