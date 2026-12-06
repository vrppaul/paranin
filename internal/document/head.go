package document

// Head is what a face shows first: the page the document is, the language it is written in (a tag of BCP 47, as
// HTML's lang and Typst's text take it: "en"), its title and its lead, and, by the kind of page it is, what that kind
// alone has. A face reads a kind by a switch over all of them, so a new kind of page is a fault in every face until
// each says what it does with it.
type Head struct {
	Page     Page
	Language string
	Title    []Span
	Lead     []Span
	Kind     HeadKind
}

// HeadKind is what a head holds of its own by the kind of page it heads. The ways to reach the author are facts of
// their own kind, which a face places where it chooses.
//
//sumtype:decl
type HeadKind interface {
	headKind()
}

// HeadResume is the résumé's head: a greeting before the author's name, in the site's words, which a face may leave
// out; the author's title as its parts, their role, and where they are, none where the profile says nowhere; the
// page's description and the feeds a reader handed the site's address finds, which are none where no feed holds a
// post; the blog's latest posts the first screen ends with, none where no post is out; and the ways to the author
// after the mail, each a link: the CV, by its file's name, then each profile, by its label.
type HeadResume struct {
	Greeting    string
	Role        Parts
	Location    *Location
	Description []Span
	Feeds       []Link
	Latest      *LatestPosts
	Ways        []Link
}

// HeadProject is a project's head: its tagline, its description, and what gets the project and tells about it, which
// every face shows.
type HeadProject struct {
	Subtitle    []Span
	Description []Span
	Project     Project
}

// HeadPost is a post's head: its number, which blog/<number> reaches as its slug does (D26); the tags it offers to
// filter the blog's list by; the version its reader reads; where it stands in the blog and where it is discussed; its
// description; the feeds that follow it, a series' first, on a page that shows the series, then the blog's, none where
// no feed holds a post; and the languages its Switch offers, the one read and each the lists name it in, none for one
// alone.
type HeadPost struct {
	Number      int
	Filters     []Filter
	Version     Version
	Place       PostPlace
	Description []Span
	Feeds       []Link
	Languages   []Language
}

// HeadList is the head of the blog's list, by year or by series, or filtered by a tag: the filter in the site's words,
// none on a list that filters none; the tags it offers to filter by, those of every post the blog lists; its
// description; and the feeds that follow the blog, none where no feed holds a post.
type HeadList struct {
	Subtitle    []Span
	Filters     []Filter
	Description []Span
	Feeds       []Link
}

// HeadContact is the head of the contact page: its description, and the lead of a face that draws the form, which the
// head's own lead, written by every face, leaves out. The page's card is the résumé's (Head.CardPage).
type HeadContact struct {
	Description []Span
	FormLead    []Span
}

// HeadNotice is the head of a notice, a page the site writes of itself, as the privacy page: its description. The
// page's card is the résumé's (Head.CardPage).
type HeadNotice struct {
	Description []Span
}

// HeadIndex is the head of the site's index, which no browser reads: it holds nothing of its own.
type HeadIndex struct{}

// HeadCV is the head of the CV, the résumé as cv.pdf prints it (DESIGN.md, cv.pdf): the author's title as its parts,
// their role, under their name, which the head's title holds, and where they are, none where the profile says
// nowhere.
type HeadCV struct {
	Role     Parts
	Location *Location
}

// HeadTab is the head of one tab of a page, shown alone (Head.InTab): the description and the feeds of the page it is a
// tab of.
type HeadTab struct {
	Description []Span
	Feeds       []Link
}

// HeadView is the head of a tab filtered by a word (Head.FilteredBy): the word in the site's words, as a face that
// draws no filter of its own names it, and the description and the feeds of the tab's page.
type HeadView struct {
	Subtitle    []Span
	Description []Span
	Feeds       []Link
}

func (HeadResume) headKind()  {}
func (HeadProject) headKind() {}
func (HeadPost) headKind()    {}
func (HeadList) headKind()    {}
func (HeadContact) headKind() {}
func (HeadNotice) headKind()  {}
func (HeadIndex) headKind()   {}
func (HeadCV) headKind()      {}
func (HeadTab) headKind()     {}
func (HeadView) headKind()    {}

// Subtitle is what stands beside the title where the kind of page has one: the author's title on the résumé and the
// CV, a project's tagline, the filter on a filtered list or a filtered tab; none on any other page.
func (head Head) Subtitle() []Span {
	switch kind := head.Kind.(type) {
	case HeadResume:
		return kind.Role.Spans()
	case HeadCV:
		return kind.Role.Spans()
	case HeadProject:
		return kind.Subtitle
	case HeadList:
		return kind.Subtitle
	case HeadView:
		return kind.Subtitle
	case HeadPost, HeadContact, HeadNotice, HeadIndex, HeadTab:
	}
	return nil
}

// Description is what the page is about, for its metadata: a search engine's snippet, a link's preview where it is
// shared. A face writes it as plain text; none where no browser reads the page (the index, the CV) or the content gives
// none.
func (head Head) Description() []Span {
	switch kind := head.Kind.(type) {
	case HeadResume:
		return kind.Description
	case HeadProject:
		return kind.Description
	case HeadPost:
		return kind.Description
	case HeadList:
		return kind.Description
	case HeadTab:
		return kind.Description
	case HeadView:
		return kind.Description
	case HeadContact:
		return kind.Description
	case HeadNotice:
		return kind.Description
	case HeadIndex, HeadCV:
	}
	return nil
}

// Feeds are the feeds that follow a page of the blog, each a link to a Feed by its title; none on a page no feed
// follows, a project's, the index or the CV, or where no feed holds a post.
func (head Head) Feeds() []Link {
	switch kind := head.Kind.(type) {
	case HeadResume:
		return kind.Feeds
	case HeadPost:
		return kind.Feeds
	case HeadList:
		return kind.Feeds
	case HeadTab:
		return kind.Feeds
	case HeadView:
		return kind.Feeds
	case HeadProject, HeadContact, HeadNotice, HeadIndex, HeadCV:
	}
	return nil
}

// Languages are the languages a post is read in; none on any other page.
func (head Head) Languages() []Language {
	if post, isPost := head.Kind.(HeadPost); isPost {
		return post.Languages
	}
	return nil
}

// InTab is the head of one tab of the page of a head shown alone: its page's, naming the tab, under the tab's title,
// with the language and feeds of the page's head, described by the tab's own lead, so two tabs share no description,
// or the page's where the tab opens with none.
func (head Head) InTab(tab Tab) Head {
	description := tab.Lead()
	if len(description) == 0 {
		description = head.Description()
	}
	return Head{
		Page: head.Page.InTab(tab.Slug), Language: head.Language, Title: tab.Title, Lead: nil,
		Kind: HeadTab{Description: description, Feeds: head.Feeds()},
	}
}

// FilteredBy is the head of a tab filtered by a word, a view of the tab's page: the view's page, the tab's title, and
// the word in the site's words as the filter a face that draws none of its own names.
func (head Head) FilteredBy(view Page, filter []Span) Head {
	return Head{
		Page: view, Language: head.Language, Title: head.Title, Lead: head.Lead,
		Kind: HeadView{Subtitle: filter, Description: head.Description(), Feeds: head.Feeds()},
	}
}

// Previewed is whether a link's preview shows the page, its address and its card (DESIGN.md, Social cards): every page
// with an address of its own but a draft, which only its author reads.
func (head Head) Previewed() bool {
	if post, isPost := head.Kind.(HeadPost); isPost {
		if _, draft := post.Version.(VersionDraft); draft {
			return false
		}
	}
	return head.Page.OwnAddress()
}

// CardPage is the page whose card a page of a head shows (DESIGN.md, Social cards): its own, a tab its page's; none,
// the page of no kind, on a page no preview shows, an older version, a filtered list, a draft; the contact page's and
// a notice's the résumé's, in the language it is read in.
func (head Head) CardPage() Page {
	if !head.Previewed() {
		return PageOf(PageNone)
	}
	switch head.Kind.(type) {
	case HeadContact, HeadNotice:
		return PageOf(PageResume).InLanguage(head.Page.Translation)
	case HeadResume, HeadProject, HeadPost, HeadList, HeadIndex, HeadCV, HeadTab, HeadView:
	}
	whole, _ := head.Page.Whole()
	return whole
}

// OwnsCard is whether the page of a head has a card of its own, which a preview shows: a tab shows its page's.
func (head Head) OwnsCard() bool {
	return head.Previewed() && head.CardPage() == head.Page
}

// Indexed is whether a search engine may index the page, which then names the address it is known by (docs/SEO.md,
// What is indexed): every page a preview shows, a post only where the blog's lists name it. Not indexed: the index, a
// filtered list, a view of the list, and an older version of a post, which a newer stands over, neither with an
// address of its own (docs/FOUNDATION.md §5.4); an unlisted post, which its author hands to whom they choose; a
// notice, which tells a reader of the site what it keeps and answers no search; and a draft its author reads. A page
// not indexed names no address it is known by, since a search engine reads noindex beside one as two signs that
// disagree.
func (head Head) Indexed() bool {
	if !head.Previewed() {
		return false
	}
	switch kind := head.Kind.(type) {
	case HeadPost:
		return kind.Place.Listed
	case HeadNotice:
		return false
	case HeadResume, HeadProject, HeadList, HeadContact, HeadIndex, HeadCV, HeadTab, HeadView:
	}
	return true
}

// TagsOf are the tags filters offer to filter by, as a face that writes no filter as a link writes them.
func TagsOf(filters []Filter) []string {
	tags := make([]string, 0, len(filters))
	for _, filter := range filters {
		tags = append(tags, filter.Tag)
	}
	return tags
}
