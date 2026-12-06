package compose

import (
	"slices"

	"github.com/yuin/goldmark/ast"

	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/words"
)

// noticePagesOf are the notices in a blog's language, in their names' order, their bodies' code as Prepare split it.
func noticePagesOf(read blog, codes map[ast.Node]document.CodeBlock) []Headed[document.HeadNotice] {
	pages := make([]Headed[document.HeadNotice], 0, len(read.notices))
	for _, notice := range read.notices {
		pages = append(pages, noticeDocument(notice, read.words, codes))
	}
	return pages
}

// noticeDocument is a notice as every face draws it, at its page in a language's words: its title, its line as its
// lead and its page's description, then its body as a post's is read, its code as Prepare split it. The load holds a
// notice to no picture, no widget and no link inside the site, so its body reads none.
func noticeDocument(notice content.Notice, siteWords words.Words, codes map[ast.Node]document.CodeBlock) Headed[document.HeadNotice] {
	page := noticeAt(notice.Name, siteWords)
	description := textSpans(notice.Description)
	kind := document.HeadNotice{Description: description}
	body := bodyReader{
		body: notice.Body, page: page, pictures: nil, links: nil, paths: nil, codes: codes, notes: map[int][]document.Span{}, anchors: anchors{},
	}
	head := document.Head{Page: page, Language: siteWords.Tag(), Title: textSpans(notice.Title), Lead: description, Kind: kind}
	return Headed[document.HeadNotice]{Document: document.Document{Head: head, Blocks: body.bodyBlocks()}, Kind: kind}
}

// noticeAt is the page of a notice of a name in a language's words.
//
//wrapper:names a notice's page in a language, which its document and the pages :e opens are both at
func noticeAt(name string, siteWords words.Words) document.Page {
	return document.NoticePage(name).InLanguage(siteWords.Translation())
}

// privacyLinkOf is the privacy notice among a language's notices, by its title, which the contact form leads to. The
// load refuses content that lacks it in any language the site has words for, so a site composed without it is a fault
// of the program, which panics, as ADR-0003 has a load that panics refused and logged with its stack.
func privacyLinkOf(notices []Headed[document.HeadNotice]) document.Link {
	index := slices.IndexFunc(notices, func(notice Headed[document.HeadNotice]) bool {
		return notice.Document.Head.Page.Slug == content.PrivacyNotice
	})
	if index < 0 {
		panic("a site composed with no privacy notice, which its load refuses") //nolint:forbidigo // a fault of the program, never of a reader
	}
	head := notices[index].Document.Head
	return document.Link{Target: head.Page, Spans: head.Title}
}
