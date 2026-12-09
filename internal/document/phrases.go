package document

import (
	"slices"
	"strings"
)

// Phrases are every text of a document a face must show, in its order: the leaves of its spans, its labels, tags and
// places, the word for what still goes on, and the words an older version of a post says a newer stands by; not the
// head's greeting, which a face may leave out, nor the contact page's lead for a face that draws its form, which a
// text face leaves out, nor the blog's latest posts, a hint of the blog a text face leaves out,
// nor the experience's end, where a reader of the page goes next (experiencePhrases).
// A face that shows each phrase of the document it draws, whole or as WrittenBlocks leaves it, shows every fact of it,
// which is what a test of every face holds it to.
func Phrases(document Document) []string {
	phrases := headPhrases(document.Head)
	return blockPhrases(phrases, document.Blocks)
}

// headPhrases are what the head of a page says, by its kind: its title, then what its kind holds, in the order a face
// writes them, the lead among them.
func headPhrases(head Head) []string {
	phrases := spanPhrases(nil, head.Title)
	switch kind := head.Kind.(type) {
	case HeadResume:
		phrases = locationPhrases(spanPhrases(phrases, kind.Role.Spans()), kind.Location)
		phrases = spanPhrases(phrases, head.Lead)
	case HeadCV:
		phrases = locationPhrases(spanPhrases(phrases, kind.Role.Spans()), kind.Location)
	case HeadProject:
		phrases = spanPhrases(phrases, kind.Subtitle)
		phrases = spanPhrases(phrases, head.Lead)
		phrases = projectPhrases(phrases, kind.Project)
	case HeadPost:
		for _, tag := range TagsOf(kind.Filters) {
			phrases = textPhrase(phrases, tag)
		}
		phrases = spanPhrases(phrases, head.Lead)
		if older, isOlder := kind.Version.(VersionOlder); isOlder {
			phrases = textPhrase(textPhrase(phrases, strings.TrimSpace(older.NewerWords.Before)), strings.TrimSpace(older.NewerWords.After))
		}
	case HeadList:
		phrases = spanPhrases(phrases, kind.Subtitle)
		for _, tag := range TagsOf(kind.Filters) {
			phrases = textPhrase(phrases, tag)
		}
		phrases = spanPhrases(phrases, head.Lead)
	case HeadView:
		phrases = spanPhrases(phrases, kind.Subtitle)
		phrases = spanPhrases(phrases, head.Lead)
	case HeadContact, HeadNotice, HeadIndex, HeadTab:
		phrases = spanPhrases(phrases, head.Lead)
	}
	return phrases
}

func blockPhrases(phrases []string, blocks []Block) []string {
	for _, block := range blocks {
		phrases = oneBlockPhrases(phrases, block)
	}
	return phrases
}

func oneBlockPhrases(phrases []string, block Block) []string {
	switch typed := block.(type) {
	case Section:
		return blockPhrases(spanPhrases(phrases, typed.Title), typed.Blocks)
	case Paragraph:
		return spanPhrases(phrases, typed.Spans)
	case Table:
		return rowPhrases(phrases, append([]Row{typed.Header}, typed.Rows...))
	case CodeBlock:
		return textPhrase(phrases, typed.Text())
	case List:
		for _, item := range typed.Items {
			phrases = blockPhrases(phrases, item.Blocks)
		}
		return phrases
	case Quote:
		return blockPhrases(phrases, typed.Whole())
	case Pause:
		// a pause says nothing: each face draws its stars
	case Figure:
		// a figure's address is each face's to write, or to show the picture at
		return textPhrase(textPhrase(phrases, typed.Alt), typed.Caption)
	case Widget:
		// a widget's name and its link are each face's to write, as a figure's address is
		return textPhrase(textPhrase(phrases, typed.Alt), typed.Caption)
	case Card:
		return cardPhrases(phrases, typed)
	case Compare:
		// a face that draws a comparison's diagrams writes their names and labels, as a diagram's, and one that draws
		// none its alt text in their place, so neither is every face's; its table and its titles, which name the
		// table's columns, are
		phrases = textPhrase(phrases, typed.Caption)
		return rowPhrases(phrases, append([]Row{typed.Table.Header}, typed.Table.Rows...))
	case Diagram:
		// a face that draws a diagram writes its names and labels, and one that draws none, a feed's or where it is too
		// wide, its alt text in their place, so neither is every face's; its caption is
		return textPhrase(phrases, typed.Caption)
	case Chart:
		// as a diagram's: its names and labels or its alt text, by the face, and its caption on every face
		return textPhrase(phrases, typed.Caption)
	case Facts:
		return factPhrases(phrases, typed.List)
	case Experience:
		return experiencePhrases(phrases, typed)
	case Points:
		return pointPhrases(phrases, typed.List)
	case Side:
		return blockPhrases(phrases, typed.Blocks)
	case Clip:
		// a clip's still and its address are each face's to write
		return spanPhrases(phrases, typed.Shows)
	case Reference:
		return blockPhrases(phrases, typed.Blocks())
	case ProjectList:
		return projectListPhrases(phrases, typed)
	case Contents:
		return listingPhrases(phrases, typed.Listings)
	case Posts:
		return listedPhrases(spanPhrases(spanPhrases(phrases, typed.Line), typed.Count), typed.List)
	}
	return phrases
}

// listedPhrases are what each post a list names says of it: the word saying a part comes, its title, its lead, where
// it stands, its series, its tags and the ends of the releases it covers; when a post came out is each face's to write.
func listedPhrases(phrases []string, posts []ListedPost) []string {
	for _, post := range posts {
		phrases = spanPhrases(readinessPhrases(phrases, post.Readiness), post.Title)
		phrases = spanPhrases(spanPhrases(spanPhrases(phrases, post.Lead), post.Part), post.Series)
		for _, word := range slices.Concat(post.Tags, post.Releases.Ends()) {
			phrases = textPhrase(phrases, word)
		}
	}
	return phrases
}

func rowPhrases(phrases []string, rows []Row) []string {
	for _, row := range rows {
		for _, cell := range row.Cells {
			phrases = spanPhrases(phrases, cell.Spans)
		}
	}
	return phrases
}

// projectPhrases are what a project's head says of it: where its code lives; its install's command, and each other way
// with its note; what tells about it, each under its label, each part; then its end (endPhrases). Not the site's
// words over the repository and the install, which a face may leave out where the place they stand in says it.
func projectPhrases(phrases []string, project Project) []string {
	if project.Repository != nil {
		phrases = textPhrase(phrases, project.Repository.Address.URL)
	}
	phrases = textPhrase(phrases, project.Install)
	for _, alternative := range project.Alternatives {
		phrases = textPhrase(spanPhrases(phrases, alternative.Note), alternative.Command)
	}
	for _, told := range project.About() {
		phrases = spanPhrases(textPhrase(phrases, told.Label), told.Parts.Spans())
	}
	return endPhrases(phrases, project)
}

// endPhrases are what a project's end says: each series about it, its title, the way to its group and what its parts
// out say as a list names them; where it has others, their heading, the way to them all and each one's name and
// tagline, not what it is made of, which its own page says; and the author's mail. Not the site's word for contact over
// the mail, which a face leaves out where the mail's place says it.
func endPhrases(phrases []string, project Project) []string {
	for _, series := range project.Series {
		phrases = listedPhrases(spanPhrases(spanPhrases(phrases, series.Title), []Span{series.All}), series.Posts)
	}
	if others := project.Others; others != nil {
		phrases = spanPhrases(spanPhrases(phrases, others.Title), []Span{others.All})
		phrases = listingPhrases(phrases, others.Listings())
	}
	return textPhrase(phrases, project.Contact.Mail.Address)
}

func factPhrases(phrases []string, facts []Fact) []string {
	for _, fact := range facts {
		phrases = spanPhrases(textPhrase(phrases, fact.Label), fact.Value)
	}
	return phrases
}

// experiencePhrases are what the experience says: its head's line, each technology it puts forward, the way back to
// every role, then each role; not its end, whose ways and projects have sections of their own.
func experiencePhrases(phrases []string, experience Experience) []string {
	head := experience.Head
	phrases = spanPhrases(phrases, head.Line)
	for _, technology := range head.Technologies {
		phrases = textPhrase(phrases, technology.Name)
	}
	if head.AllRoles != nil {
		phrases = spanPhrases(phrases, head.AllRoles.Spans)
	}
	for _, role := range experience.Roles {
		phrases = entryPhrases(phrases, role)
	}
	return phrases
}

func entryPhrases(phrases []string, entry Entry) []string {
	// a period's start is a known month, each face's to write
	phrases = monthPhrase(phrases, entry.Period.End)
	phrases = spanPhrases(spanPhrases(spanPhrases(phrases, entry.Title), entry.Subtitle), TechnologyParts(entry.Technologies).Spans())
	phrases = pointPhrases(phrases, entry.Points)
	for _, paragraph := range entry.Description {
		phrases = spanPhrases(phrases, paragraph.Spans)
	}
	return phrases
}

// pointPhrases are what points say, an entry's or a project's section's.
func pointPhrases(phrases []string, points []Point) []string {
	for _, point := range points {
		phrases = spanPhrases(phrases, point.Spans)
	}
	return phrases
}

// projectListPhrases are what the projects' list says: its line, then each project's name, line and description, and
// what a featured one is made of; where a project leads is each face's to write.
func projectListPhrases(phrases []string, list ProjectList) []string {
	phrases = spanPhrases(phrases, list.Line)
	for _, featured := range list.Featured {
		phrases = spanPhrases(spanPhrases(spanPhrases(phrases, featured.Name), featured.Tagline), featured.Description)
		for _, name := range featured.Stack {
			phrases = textPhrase(phrases, name)
		}
	}
	for _, auxiliary := range list.Auxiliary {
		phrases = spanPhrases(spanPhrases(phrases, auxiliary.Name), auxiliary.Tagline)
	}
	for _, told := range list.Told {
		phrases = spanPhrases(spanPhrases(spanPhrases(phrases, told.Name), told.Tagline), told.Description)
	}
	return phrases
}

func listingPhrases(phrases []string, listings []Listing) []string {
	for _, listing := range listings {
		phrases = spanPhrases(spanPhrases(phrases, listing.Title), listing.Note)
	}
	return phrases
}

// readinessPhrases are the word saying a part comes; a post's day is each face's to write.
func readinessPhrases(phrases []string, readiness Readiness) []string {
	switch typed := readiness.(type) {
	case ComingPart:
		return spanPhrases(phrases, typed.Coming)
	case PostOut:
	}
	return phrases
}

// monthPhrase is the word for what still goes on; a known month is each face's to write.
func monthPhrase(phrases []string, month Month) []string {
	switch typed := month.(type) {
	case CurrentMonth:
		return textPhrase(phrases, typed.Text)
	case KnownMonth:
	}
	return phrases
}

func spanPhrases(phrases []string, spans []Span) []string {
	for _, span := range spans {
		switch typed := span.(type) {
		case Text:
			phrases = textPhrase(phrases, typed.Text)
		case Code:
			phrases = textPhrase(phrases, typed.Text)
		case Gap:
			phrases = textPhrase(phrases, typed.Text)
		case Parts:
			for _, part := range typed.List {
				phrases = spanPhrases(phrases, part)
			}
		case Highlight:
			phrases = spanPhrases(phrases, typed.Spans)
		case Emphasis:
			phrases = spanPhrases(phrases, typed.Spans)
		case Strong:
			phrases = spanPhrases(phrases, typed.Spans)
		case Link:
			phrases = spanPhrases(phrases, typed.Spans)
		case Note:
			phrases = spanPhrases(phrases, typed.Spans)
		case KnownMonth, StatusMark:
			// a month is each face's to write, as a period's is; the status's mark says what its words say
		}
	}
	return phrases
}

// locationPhrases adds each part of where the author is as a phrase of its own.
func locationPhrases(phrases []string, location *Location) []string {
	for _, part := range location.Parts() {
		phrases = textPhrase(phrases, part)
	}
	return phrases
}

// textPhrase adds a phrase; an empty text is none.
func textPhrase(phrases []string, text string) []string {
	if text == "" {
		return phrases
	}
	return append(phrases, text)
}

// cardPhrases are what a face that draws a card writes: its fields in the order a card reads, its outcome's time where
// it has one, then its caption; a face that draws none, a feed's, writes the card's alt text in their place, so the alt
// is none of every face's.
func cardPhrases(phrases []string, card Card) []string {
	for _, field := range []string{card.Domain, card.Item, card.Amount, card.Payee, card.Note, card.Tick} {
		phrases = textPhrase(phrases, field)
	}
	if outcome, isOutcome := card.Foot.(CardOutcome); isOutcome {
		phrases = textPhrase(phrases, outcome.At)
	}
	return textPhrase(phrases, card.Caption)
}
