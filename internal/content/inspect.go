package content

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
)

// How a slug is written: small letters and digits, words joined by hyphens
const slugPattern = `^[a-z0-9]+(-[a-z0-9]+)*$`

// How a number alone is written, which a post's or a series' name may not be: blog/12 reads as a post's number
const numberPattern = `^[0-9]+$`

// How a fault says what a slug is, a slug's and a tag's alike
const slugForm = "small letters and digits, joined by hyphens"

// What is said of each kind of fault, as a format for the values it names; a fault of a value written quotes it
const (
	emptyProblem               = "is empty"
	lineProblem                = "holds more than one line"
	addressProblem             = "%q is no absolute web address"
	insecureProblem            = "%q is no https address"
	slashProblem               = "%q ends in a slash, which every address adds itself"
	mailProblem                = "%q is no bare mail address"
	headlineMissing            = "%q is not in the headline"
	headlineTwice              = "%q stands in the headline %d times, where a link takes it once"
	headlineShared             = "%q shares words of the headline with %s, %q"
	unknownMonth               = "%q is no month, YYYY-MM"
	unknownEnd                 = unknownMonth + ", nor " + currentWord
	orderProblem               = "%q comes before the start, %q"
	slugProblem                = "%q is no slug: " + slugForm
	numberNameProblem          = "%q is digits alone, which an address would read as a number"
	sharedSlugProblem          = "%q names another project too"
	sharedGroupProblem         = "%q names another group too"
	sharedSkillProblem         = "%q names another skill too"
	stackLanguageProblem       = "%q is the project's language already"
	auxiliaryRepositoryProblem = "is empty, where an auxiliary project's tile leads to its repository"
	auxiliaryStandingProblem   = "marks an auxiliary project, which the CV never holds: leave cv: out"
	closedStatusProblem        = "stands beside a status not open, which shows neither the work looked for nor a month: leave it out"
	emptyGroupProblem          = "holds no skill"
	wordlessSectionProblem     = "holds no paragraph and no point"
	unknownSkillProblem        = "%q is no skill of a group"
	noneOfProblem              = "%q is none of %s"
	drawnValueProblem          = "names a list to draw the fact's value from, so the fact writes no value of its own"
	emptyListProblem           = "is drawn from a list the profile leaves empty"
	positiveProblem            = "%d is not above 0"
	rangeProblem               = "%d is not above min, %d"
	narrowProblem              = "%d is less than %d above min, %d, so the salary's brackets would share their low ends"
	noChoiceProblem            = "%q is none of contact.about's choices"
	characterProblem           = "%q holds a control character, a mark of direction or bytes of no character, which every face would pass on"
	sharedNumberProblem        = "%d is another post's number too"
	unknownMoment              = "%q is no date and time with its zone, as 2026-11-10T09:00+01:00"
	unknownDay                 = "%q is no date, YYYY-MM-DD"
	updatedProblem             = "%q comes before the day the post was published, %q"
	tagProblem                 = "%q is no tag: " + slugForm
	sharedTagProblem           = "%q is a tag of the post already"
	sharedReleaseProblem       = "%q is a release the post covers already"
	projectlessReleasesProblem = "show nowhere: releases show on a project's page, for a post in a series that names the project, project: <slug>"
	strayPostProblem           = "is no post's folder: the posts' folder holds a folder for each post"
	noWordsProblem             = "is in a language the site has no words for: its catalogue, " + wordsFolder + "/<language>" + yamlEnding + ", comes first"
	noTextProblem              = "is a revision of a text the post has not in its language"
	strayWordsProblem          = "is no catalogue: the folder of the site's words holds a file <language>" + yamlEnding + " for each, its tag two or three small letters, as en"
	strayRevisionProblem       = "is no revision: a post's revisions folder holds a file <day>.<language>.md for each, its day as 2026-11-10"
	earlyRevisionProblem       = "%q comes before the day the post was published, %q, its first version's"
	lateRevisionProblem        = "%q comes no earlier than the day of the post's current version, %q: date the version that followed it by its updated:"
	widgetsProblem             = "holds widgets, whose code lives in web/src/widgets, each named by a post's widget block"
	strayPartProblem           = "is no part of a post: a post's folder holds its " + englishPostFile + ", its translations, its " + revisionsFolder + " and the pictures it shows"
	frontMatterProblem         = "opens with no front matter: a line " + frontMatterFence + ", the post's fields, and another"
	unclosedProblem            = "opens front matter that no line " + frontMatterFence + " closes"
	rawHTMLProblem             = "%q is raw HTML, which a terminal cannot draw and the page's policy would not run"
	titleLevelProblem          = "is a heading of level 1, the post's title's alone"
	skippedLevelProblem        = "is a heading of level %d after one of %d, which skips a level"
	nestedHeadingProblem       = "is a heading inside a quote or a list's item, where it opens no part of the post"
	blockPlaceProblem          = "is a %s inside a quote, a list's item or a footnote: a %s stands as a block of the post's own"
	widgetNameProblem          = "%q names no widget: widget, then one component of web/src/widgets, a capital letter then letters and digits"
	blockMappingProblem        = "is a %s whose body is no one mapping, as YAML writes one"
	blockYAMLProblem           = "is a %s whose body reads as no YAML: %v"
	blockAltProblem            = "is a %s with no " + altKey + ", the words that stand for it wherever it is not drawn: a screen reader, a terminal"
	blockLineProblem           = "is a %s's %s that is no one line of words"
	blockAnchorProblem         = "is an anchor or an alias in a %s's body: each value is written where it stands"
	blockTagProblem            = "%q is a tag of its own in a %s's body: a value reads as the type YAML gives it"
	blockKeyProblem            = "%q is a key of a %s's body that is no text"
	blockTwiceProblem          = "%q is a key of its mapping twice"
	blockKeyMissingProblem     = "is a %s with no %s"
	blockUnknownKeyProblem     = "%q is a key no %s takes: its keys are %s"
	blockChoiceProblem         = "is a %s's %s that is no text, which names one of its choices"
	blockListProblem           = "is a %s's %s that is no list"
	blockMappingKeyProblem     = "is a %s's %s that is no mapping"
	cardTruthProblem           = "is a card's " + tickedKey + " that is neither true nor false"
	cardTickedProblem          = "is a card's " + tickedKey + " with no " + tickKey + ", the checkbox it ticks"
	variantKeywordProblem      = "%q is a title or an alt text in a variant's diagram, which holds participants and messages alone: the variant's " + titleKey + " and the comparison's " + altKey + " name it"
	variantCountProblem        = "is a %s block of other than %d variants: a comparison compares two variants"
	variantDiagramProblem      = "is a variant's " + diagramKey + " that is no literal block: " + diagramKey + ": |, then the lines of a sequenceDiagram under it"
	compareTableProblem        = "is a compare block not followed by the table of its variants: a table whose header has a cell, then each variant's title in order"
	foldFirstProblem           = "is a fold before any block of its quote: nothing would be shown above it"
	foldLastProblem            = "is a fold after the last block of its quote: nothing would be folded below it"
	foldClosingLastProblem     = "is a fold that closes a fold as the last block of its quote: nothing would be shown after it"
	foldThirdProblem           = "is a third fold in a quote, which folds once and closes its fold once"
	foldEmptyProblem           = "is a fold that closes a fold with nothing between them: nothing would be folded"
	cardActionTwiceProblem     = "%q is an action of the card twice"
	cardFootProblem            = "is a card that writes its " + actionsKey + " and its " + outcomeKey + ", of which it shows one at its foot"
	cardNoActionsProblem       = "is a card's " + actionsKey + " of none: leave the key out where the card offers no button"
	widgetValueProblem         = "%q is a value of a widget's props the page reads no exact value of: a number of no end, or a whole number past ±(2^53−1)"
	mermaidOpeningProblem      = "%q opens a mermaid block where " + sequenceHeader + " or " + chartHeader + " must: the site draws a sequence diagram and a chart alone"
	mermaidEmptyProblem        = "is a mermaid block with no line: a sequence diagram opens with " + sequenceHeader + ", a chart with " + chartHeader
	diagramSequenceProblem     = "%q opens a variant's diagram where " + sequenceHeader + " must: a comparison compares sequence diagrams alone"
	diagramEmptyProblem        = "is a variant's diagram with no line: a sequence diagram opens with " + sequenceHeader
	chartLineProblem           = "%q is no line a chart draws: <id>" + nameOpens + "<name>" + nameCloses + ", <from> " + chartArrow + " <to>, <from> " + chartArrow + labelBar + "<label>" + labelBar + " <to>, " + captionKeyword + ": <words>, " + altKeyword + ": <words>, or a " + commentMark + " comment"
	diagramLineProblem         = "%q is no line a diagram draws: participant <id>, participant <id> as <name>, <from>" + drawnArrow +
		"<to>: <label>, " + boxKeyword + " <name> and " + boxEnd + " round participant lines, " + captionKeyword + ": <words>, " + altKeyword + ": <words>, or a " + commentMark + " comment"
	inBoxProblem               = "%q stands inside the box %q, which holds participant lines alone: close the box with " + boxEnd + " before it"
	unclosedBoxProblem         = "is the box %q, which no " + boxEnd + " closes: a line of " + boxEnd + " follows its participant lines"
	strayEndProblem            = "%q closes no box: a box opens with " + boxKeyword + " <name> before its participant lines"
	emptyBoxProblem            = "is the box %q, which holds no participant: participant lines stand between " + boxKeyword + " and " + boxEnd
	namelessBoxProblem         = "%q opens a box of no name: " + boxKeyword + " <name>, which the box's frame shows"
	boxColourProblem           = "%q opens its box's name with %q, which mermaid reads as the box's colour: write " + boxKeyword + " " + transparentColour + " <name>, a colour that is none"
	diagramArrowProblem        = "%q draws its message by another arrow than " + drawnArrow + ", the one arrow the site draws"
	mermaidAltProblem          = "is a %s with no " + altKeyword + ": <words>, which stand for it wherever it is not drawn: a feed, a screen reader"
	mermaidOneLineProblem      = "is a %s's %s that is no one line of words after its colon"
	mermaidWrittenTwiceProblem = "writes the %s's %s a second time"
	mermaidKeywordProblem      = "%q names a participant or a part by %q, which mermaid reads as a word of its own: write it in another case, or another word"
	participantTwiceProblem    = "%q is a participant of the diagram already: a participant line comes before the first message naming it"
	diagramIdleMarkProblem     = "%q marks nothing: " + newDirective + " and " + refusedDirective + " mark the message after it, " + oursDirective + " the participant line after it, each once"
	diagramCharacterProblem    = "%q holds %q, which mermaid reads as a mark of its own, never as words"
	diagramConfigProblem       = "%q is mermaid's configuration, which the site does not read"
	participantWordsProblem    = "%q names a participant by an id of more than one word before as, which mermaid does not read: one word, then as and its name"
	partTwiceProblem           = "%q is a part of the chart already"
	undeclaredPartProblem      = "%q names %q, which no line declared before it: a part's line comes before the first edge naming it"
	chainProblem               = "%q joins parts the chart does not join: it draws a chain, each part to the next in the order declared, a part to itself, and one return from the last part to the first"
	joinedTwiceProblem         = "%q joins parts joined already: the chart draws one arrow between two parts"
	chartIdleMarkProblem       = "%q marks nothing: " + oursDirective + " marks the part line after it, once"
	uncitedProblem             = "%q is a footnote no reference cites"
	unansweredProblem          = "%q cites no footnote"
	unpairedTermMarkProblem    = "%q opens or closes no term: a term is written ==its words==, no space inside the marks; == meant as text is written \\== or as code"
	noteFormProblem            = "%q is no one paragraph, which a note set beside the line it is cited on holds"
	noteCitingProblem          = "cites a footnote from inside a footnote, whose words stand beside the line alone"
	noteHeadingProblem         = "cites a footnote from a heading, which names a part and is no line a source stands beside"
	kindProblem                = "is a node of goldmark's kind %s, which no post holds: no face draws it"
	pictureAloneProblem        = "is a picture among words, in a link or in a footnote: a picture stands as a paragraph of its own, which every face draws as a figure"
	altMissingProblem          = "is a picture with no alt text, which stands for it wherever it is not seen: a screen reader, a terminal"
	altMarkProblem             = "is a picture whose alt text holds a mark, which alt text drops: it is words alone"
	pictureTypeProblem         = "%q is of no type the site serves a picture as: %s"
	pictureNameProblem         = "%q is no file of the post's own folder, named in " + slugForm + ", then its type's ending"
	pictureReadProblem         = "%q cannot be read from the post's folder: %v"
	pictureFileProblem         = "%q is no plain file: a picture is a file of its own, never a folder, a named pipe or a device"
	largePictureProblem        = "%q holds more than the %d bytes a picture may hold"
	unreadPictureProblem       = "%q does not read as a picture of its type: %v"
	projectFileNameProblem     = "%q is no file of the project's own folder, named in " + slugForm + ", then its type's ending"
	projectFileReadProblem     = "%q cannot be read from the project's folder, %s: %v"
	largeProjectFileProblem    = "%q holds more than the %d bytes it may hold"
	pausePlaceProblem          = "is a pause between no two of the post's own blocks, so it parts no two runs of its text"
	extraCellsProblem          = "is a table's row of more cells than its header, whose cells past the header's GFM drops"
	lineBreakProblem           = "breaks its line hard, which no face draws: a paragraph's lines join, and a list parts them"
	linkProblem                = "%q is no absolute web address, no path from the site's root and no mailto: of a bare mail address"
	ownAddressProblem          = "%q is the site's own address: a link inside the site is written [its words](/its/path), from the root"
	linkTitleProblem           = "%q is a link's title, which no face shows"
	straySeriesProblem         = "is no series: the series' folder holds a file <name>" + yamlEnding + " for each, and <name>.<language>" +
		yamlEnding + " for each translation of one"
	emptySeriesProblem        = "holds no post"
	unknownPostProblem        = "%q names no post"
	sharedPartProblem         = "%q is a part of the series already"
	otherSeriesProblem        = "%q is a part of another series, %q"
	unknownProjectProblem     = "%q names no project"
	pagelessProjectProblem    = "%q is a project with no page of its own to show the series on: only a featured project has one"
	untranslatedSeriesProblem = "translates no series: its original, %s, comes first"
	englishSeriesProblem      = "translates a series into English, which its original, <name>" + yamlEnding + ", is written in"
	noSourceProblem           = "is empty: a translation names the text of its original it was made from, now %s"
	sourceProblem             = "%q names no text of the original: its language, " + sourceJoint + " and its hash, now %s"
	staleProblem              = "%q names %s, older than the original's text as it stands, %s: once the translation " +
		"follows that, write it as its source"
	strayNoticeProblem = "is no notice: the notices' folder holds a file <name>.<language>" + markdownEnding +
		" for each notice in English and in each language the site has words for"
	noPrivacyProblem        = "is missing: the contact form leads to the privacy notice, which the site holds in English"
	noTranslationProblem    = "is missing: the site holds each notice in every language it has words for"
	noNoticeOriginalProblem = "translates no notice: its original, <name>.en" + markdownEnding + ", comes first"
	noticePictureProblem    = "%q is a picture, which a notice shows none of: a notice is words alone"
	noticeWidgetProblem     = "is the widget %q, which a notice shows none of: a notice is words alone"
	noticeLinkProblem       = "%q leads inside the site, which a notice links nowhere in: link to the web or to a mailbox"
)

// What a stale translation's warning says its source names: a version of its original a revision keeps, by its day,
// or a text none keeps, edited since
const (
	olderVersionSource = "the original's version of "
	editedSource       = "a text of the original no revision keeps"
)

// What separates the kinds a fault lists where a value is none of them
const kindSeparator = ", "

// What it is where the host a terminal reaches the site at over ssh is no domain
const sshHostProblem = "%q is no host: a domain alone, as example.org, with no command, user or port"

// The site's tag authority (RFC 4151): what parts its domain from the day its author held it on; how a domain is
// written, words of small letters and digits joined by hyphens, two or more parted by dots; and how its day is written,
// a year alone, which RFC 4151 reads as its 1 January, or a date
const (
	tagAuthorityComma   = ","
	domainPattern       = `^[a-z0-9]+(-[a-z0-9]+)*(\.[a-z0-9]+(-[a-z0-9]+)*)+$`
	tagYearLayout       = "2006"
	tagAuthorityProblem = "%q is no tag authority: a domain, a comma, and a day its author held it on, as example.org,2026 or " +
		"example.org,2026-11-24"
)

// inspection gathers the faults of one file, each at its place, so every one is reported at once. Its places are those
// of the value it checks, which the file's YAML was decoded into.
type inspection struct {
	file   string
	places placeIndex
	faults Faults
}

// add writes a fault of a kind from its problem's format and the values it names. It takes the format whole, as
// Sprintf does, so vet refuses a format whose values are missing.
func (inspection *inspection) add(here position, kind FaultKind, format string, values ...any) {
	problem := fmt.Sprintf(format, values...)
	inspection.faults = append(inspection.faults, Fault{File: inspection.file, Field: here.field, Line: here.line, Kind: kind, Problem: problem})
}

// addAtLine writes a fault at a line of the file, as add writes one at a field.
func (inspection *inspection) addAtLine(line int, kind FaultKind, format string, values ...any) {
	inspection.add(position{field: "", line: line}, kind, format, values...)
}

// addReading writes a fault a widget's or a diagram's reading found as the post was parsed, worded already, at the line
// of the file its offset counts from the block's fence at.
func (inspection *inspection) addReading(fenceLine int, fault readingFault) {
	inspection.faults = append(inspection.faults, Fault{File: inspection.file, Field: "", Line: fenceLine + fault.offset, Kind: fault.kind, Problem: fault.problem})
}

// require holds a field to some text.
func (inspection *inspection) require(field *string) {
	inspection.requireAt(at(inspection, field), *field)
}

// requireAt holds a value to some text, the fault standing at a place.
func (inspection *inspection) requireAt(here position, value string) {
	if blank(value) {
		inspection.add(here, FaultEmpty, emptyProblem)
	}
}

// requireLine holds a field to some text on one line: a title, a line about a post or a series, a site's name.
func (inspection *inspection) requireLine(field *string) {
	inspection.requireLineAt(at(inspection, field), *field)
}

// requireLineAt holds a value to some text on one line, the fault standing at a place.
func (inspection *inspection) requireLineAt(here position, value string) {
	switch {
	case blank(value):
		inspection.add(here, FaultEmpty, emptyProblem)
	case strings.ContainsRune(value, lineFeed):
		inspection.add(here, FaultNotOneLine, lineProblem)
	}
}

// requireName holds the name a post's folder or a series' file gives it, which an address carries, to a slug that is
// not a number alone; the fault stands at the folder or the file it names.
func (inspection *inspection) requireName(name string) {
	switch {
	case !regexp.MustCompile(slugPattern).MatchString(name):
		inspection.add(wholeFile(), FaultNotASlug, slugProblem, name)
	case regexp.MustCompile(numberPattern).MatchString(name):
		inspection.add(wholeFile(), FaultNumberName, numberNameProblem, name)
	}
}

// blank is whether a value of the content says nothing: it holds no text but spaces.
func blank(value string) bool {
	return strings.TrimSpace(value) == ""
}

// requireWebAddress holds an address, written at a place, to an absolute one.
func (inspection *inspection) requireWebAddress(here position, address WebAddress) {
	if !address.absolute() {
		inspection.add(here, FaultNotAnAddress, addressProblem, address.Written())
	}
}

// requireSecureWebAddress holds an address, written at a place, to an absolute one of https.
func (inspection *inspection) requireSecureWebAddress(here position, address WebAddress) {
	switch {
	case !address.absolute():
		inspection.add(here, FaultNotAnAddress, addressProblem, address.Written())
	case !address.secure:
		inspection.add(here, FaultNotSecure, insecureProblem, address.Written())
	}
}

// inspectProfile checks what the schema cannot say: what must be there, how it is written, and how its parts
// agree with each other. The profile is the value its places, the index, were found for.
func inspectProfile(profile *Profile, places placeIndex) Faults {
	inspection := &inspection{file: profileFile, places: places, faults: nil}
	inspectSite(inspection, &profile.Site)
	inspectPerson(inspection, &profile.Person)
	inspectAvailability(inspection, &profile.Availability)
	inspectFacts(inspection, profile.Facts, len(profile.Languages))
	inspectExperience(inspection, &profile.Experience, profile.SkillGroups)
	inspectProjects(inspection, profile.Projects.List)
	inspectSkills(inspection, profile.SkillGroups)
	inspectContact(inspection, &profile.Contact)
	return inspection.faults
}

func inspectSite(inspection *inspection, site *Site) {
	baseAddress := at(inspection, &site.BaseURL)
	inspection.requireWebAddress(baseAddress, site.BaseURL)
	if strings.HasSuffix(site.BaseURL.Written(), "/") {
		inspection.add(baseAddress, FaultTrailingSlash, slashProblem, site.BaseURL.Written())
	}
	inspectSSHHost(inspection, &site.SSHHost)
	inspectTagAuthority(inspection, &site.TagAuthority)
}

// inspectSSHHost holds the host a terminal reaches the site at over ssh to a domain alone, which the site writes every
// ssh command from: no command, user or port.
func inspectSSHHost(inspection *inspection, host *string) {
	switch {
	case blank(*host):
		inspection.add(at(inspection, host), FaultEmpty, emptyProblem)
	case !regexp.MustCompile(domainPattern).MatchString(*host):
		inspection.add(at(inspection, host), FaultNotAHost, sshHostProblem, *host)
	}
}

// inspectTagAuthority holds the site's tag authority to the one form of RFC 4151's it takes: a domain, a comma, and a
// day its author held it on, a year or a date.
func inspectTagAuthority(inspection *inspection, authority *string) {
	domain, day, _ := strings.Cut(*authority, tagAuthorityComma)
	switch {
	case blank(*authority):
		inspection.add(at(inspection, authority), FaultEmpty, emptyProblem)
	case !regexp.MustCompile(domainPattern).MatchString(domain), !readsAsTagDay(day):
		inspection.add(at(inspection, authority), FaultNotATagAuthority, tagAuthorityProblem, *authority)
	}
}

// readsAsTagDay is whether a tag authority's day reads as a year or a date.
func readsAsTagDay(day string) bool {
	for _, layout := range []string{tagYearLayout, time.DateOnly} {
		if _, err := time.Parse(layout, day); err == nil {
			return true
		}
	}
	return false
}

func inspectPerson(inspection *inspection, person *Person) {
	inspection.require(&person.Name)
	if len(person.Title) == 0 {
		inspection.add(at(inspection, &person.Title), FaultEmpty, emptyProblem)
	}
	for index := range person.Title {
		inspection.require(&person.Title[index])
	}
	inspectHeadlineLinks(inspection, person.Headline, &person.HeadlineLinks)
	if !bareMail(person.Email) {
		inspection.add(at(inspection, &person.Email), FaultNotAMail, mailProblem, person.Email)
	}
	for index := range person.Links {
		link := &person.Links[index]
		inspection.require(&link.Label)
		inspection.require(&link.Text)
		inspection.requireWebAddress(at(inspection, &link.URL), readWebAddress(link.URL))
	}
}

// inspectHeadlineLinks holds the words of each kind of work to words the headline holds once, apart from the other
// kind's, so each stands in it as one link.
func inspectHeadlineLinks(inspection *inspection, headline string, links *HeadlineLinks) {
	experience, experienceHeld := inspection.heldOnce(&links.Experience, headline)
	projects, projectsHeld := inspection.heldOnce(&links.Projects, headline)
	if experienceHeld && projectsHeld && experience.overlaps(projects) {
		inspection.add(at(inspection, &links.Projects), FaultHeadlineOverlap, headlineShared, links.Projects, at(inspection, &links.Experience).field, links.Experience)
	}
}

// heldOnce is where the words of a field stand in the headline, held where it holds them once; a fault at the field
// where they are empty, missing or there more than once.
func (inspection *inspection) heldOnce(words *string, headline string) (headlineSpan, bool) {
	here := at(inspection, words)
	switch count := strings.Count(headline, *words); {
	case blank(*words):
		inspection.add(here, FaultEmpty, emptyProblem)
	case count == 0:
		inspection.add(here, FaultNotInHeadline, headlineMissing, *words)
	case count > 1:
		inspection.add(here, FaultTwiceInHeadline, headlineTwice, *words, count)
	default:
		start := strings.Index(headline, *words)
		return headlineSpan{start: start, end: start + len(*words)}, true
	}
	return headlineSpan{start: 0, end: 0}, false
}

// headlineSpan is where words stand in the headline: their first byte, and the one past their last.
type headlineSpan struct {
	start int
	end   int
}

// overlaps is whether two spans of the headline share a byte.
func (span headlineSpan) overlaps(other headlineSpan) bool {
	return span.start < other.end && other.start < span.end
}

// inspectAvailability holds an open status to the work looked for and a known month to start in, and a closed one to
// neither, since it shows neither.
func inspectAvailability(inspection *inspection, availability *Availability) {
	lookingFor, from := at(inspection, &availability.LookingFor), at(inspection, &availability.From)
	if !availability.Open {
		if !blank(availability.LookingFor) {
			inspection.add(lookingFor, FaultIdleMark, closedStatusProblem)
		}
		if !blank(availability.From.Written()) {
			inspection.add(from, FaultIdleMark, closedStatusProblem)
		}
		return
	}
	inspection.requireAt(lookingFor, availability.LookingFor)
	switch {
	case blank(availability.From.Written()):
		inspection.add(from, FaultEmpty, emptyProblem)
	case availability.From.Kind() != MonthKnown:
		inspection.add(from, FaultNotAMonth, unknownMonth, availability.From.Written())
	}
}

// inspectExperience holds each skill put forward to one a group lists, and each role to known months, its end a month
// or current: a role is dated, never a gap.
func inspectExperience(inspection *inspection, experience *Experience, groups []SkillGroup) {
	for index := range experience.PutForward {
		name := &experience.PutForward[index]
		if !listsSkill(groups, *name) {
			inspection.add(at(inspection, name), FaultNamesNothing, unknownSkillProblem, *name)
		}
	}
	for index := range experience.Roles {
		inspectRole(inspection, &experience.Roles[index])
	}
}

// listsSkill is whether a group lists a skill of a name.
func listsSkill(groups []SkillGroup, name string) bool {
	for _, group := range groups {
		if slices.ContainsFunc(group.Skills, func(skill Skill) bool { return skill.Name == name }) {
			return true
		}
	}
	return false
}

// inspectRole holds a role to its company, its company's site, where it names one, to an address of https, its title,
// its months to known ones in order, and its standing in the CV to a known one.
func inspectRole(inspection *inspection, role *Role) {
	inspection.require(&role.Company)
	if role.CompanySite.Written() != "" {
		inspection.requireSecureWebAddress(at(inspection, &role.CompanySite), role.CompanySite)
	}
	inspection.require(&role.Title)
	inspectStanding(inspection, &role.InCV, roleStandings())
	if role.Start.Kind() != MonthKnown {
		inspection.add(at(inspection, &role.Start), FaultNotAMonth, unknownMonth, role.Start.Written())
	}
	end := at(inspection, &role.End)
	switch {
	case role.End.Kind() == MonthCurrent:
	case role.End.Kind() != MonthKnown:
		inspection.add(end, FaultNotAMonth, unknownEnd, role.End.Written())
	case role.Start.Kind() == MonthKnown && role.End.Before(role.Start):
		inspection.add(end, FaultTooEarly, orderProblem, role.End.Written(), role.Start.Written())
	}
}

// inspectStanding holds a standing in the CV to one of those a role or a project may take, naming those an author
// writes where it is none of them: whole is written as nothing.
func inspectStanding(inspection *inspection, standing *CVStanding, taken map[CVStanding]bool) {
	if taken[*standing] {
		return
	}
	written := maps.Clone(taken)
	maps.DeleteFunc(written, func(choice CVStanding, isTaken bool) bool { return !isTaken || choice == CVWhole })
	inspection.add(at(inspection, standing), FaultNoneOfTheChoices, noneOfProblem, *standing, kindList(written))
}

// inspectProjectStanding holds a project's standing in the CV to one a project may take, and an auxiliary one's to
// none written, since the CV holds no auxiliary project for a mark to keep or leave out.
func inspectProjectStanding(inspection *inspection, project *Project) {
	if project.Level == ProjectAuxiliary && project.InCV != CVWhole {
		inspection.add(at(inspection, &project.InCV), FaultIdleMark, auxiliaryStandingProblem)
		return
	}
	inspectStanding(inspection, &project.InCV, projectStandings())
}

// inspectProjects holds each project to a slug no project has before it, a name, its level as inspectLevel holds it,
// its standing in the CV as inspectProjectStanding holds it, and a web address where it names a repository; then its
// stack, its install, its page's sections and its release as their own checks do.
func inspectProjects(inspection *inspection, projects []Project) {
	slug := regexp.MustCompile(slugPattern)
	seen := map[string]bool{}
	for index := range projects {
		project := &projects[index]
		switch {
		case !slug.MatchString(project.Slug):
			inspection.add(at(inspection, &project.Slug), FaultNotASlug, slugProblem, project.Slug)
		case seen[project.Slug]:
			inspection.add(at(inspection, &project.Slug), FaultNamedTwice, sharedSlugProblem, project.Slug)
		}
		seen[project.Slug] = true
		inspection.require(&project.Name)
		inspectLevel(inspection, project)
		inspectProjectStanding(inspection, project)
		if project.Repo != "" {
			inspection.requireWebAddress(at(inspection, &project.Repo), readWebAddress(project.Repo))
		}
		inspectStack(inspection, project)
		inspectInstall(inspection, project.Install)
		for _, sections := range sectionListsOf(project) {
			inspectSections(inspection, sections)
		}
		if project.Release != nil {
			inspection.requireWebAddress(at(inspection, &project.Release.Latest), project.Release.Latest)
			inspection.requireWebAddress(at(inspection, &project.Release.Changelog), project.Release.Changelog)
		}
	}
}

// inspectLevel holds a project to a level of the known ones, and an auxiliary one to a repository, where its tile
// leads.
func inspectLevel(inspection *inspection, project *Project) {
	if !projectLevels()[project.Level] {
		inspection.add(at(inspection, &project.Level), FaultNoneOfTheChoices, noneOfProblem, project.Level, kindList(projectLevels()))
	}
	if project.Level == ProjectAuxiliary && project.Repo == "" {
		inspection.add(at(inspection, &project.Repo), FaultEmpty, auxiliaryRepositoryProblem)
	}
}

// inspectSections holds each section of a project's page, of its story or of its details, to a title and to some
// words, a paragraph or a point, its clip to a line on what it shows (readClips reads its files), and each of its
// links to a name, an absolute web address and a line.
func inspectSections(inspection *inspection, sections []Section) {
	for sectionIndex := range sections {
		section := &sections[sectionIndex]
		inspection.require(&section.Title)
		if len(section.Paragraphs) == 0 && len(section.Points) == 0 {
			inspection.add(at(inspection, section), FaultEmpty, wordlessSectionProblem)
		}
		if section.Clip != nil {
			inspection.require(&section.Clip.Shows)
			inspection.requireWebAddress(at(inspection, &section.Clip.URL), section.Clip.URL)
		}
		for linkIndex := range section.Links {
			link := &section.Links[linkIndex]
			inspection.require(&link.Name)
			inspection.requireWebAddress(at(inspection, &link.URL), link.URL)
			inspection.require(&link.Line)
		}
	}
}

// inspectInstall holds the install of a project, where it gives one, to its command, and each other way to a note on
// when to take it and a command.
func inspectInstall(inspection *inspection, install *Install) {
	if install == nil {
		return
	}
	inspection.require(&install.Command)
	for alternativeIndex := range install.Alternatives {
		alternative := &install.Alternatives[alternativeIndex]
		inspection.require(&alternative.Note)
		inspection.require(&alternative.Command)
	}
}

// inspectStack holds each name of the stack of a project to some text, and to another than the project's language.
func inspectStack(inspection *inspection, project *Project) {
	for stackIndex := range project.Stack {
		name := &project.Stack[stackIndex]
		switch {
		case blank(*name):
			inspection.add(at(inspection, name), FaultEmpty, emptyProblem)
		case *name == project.Language:
			inspection.add(at(inspection, name), FaultRepeatsLanguage, stackLanguageProblem, *name)
		}
	}
}

// inspectSkills holds every group to a title of its own and to a skill at least, every skill to a name no skill of any
// group has before it, since the experience and a role read skills by name.
func inspectSkills(inspection *inspection, groups []SkillGroup) {
	seenTitles, seenNames := map[string]bool{}, map[string]bool{}
	for groupIndex := range groups {
		group := &groups[groupIndex]
		inspection.require(&group.Title)
		if seenTitles[group.Title] {
			inspection.add(at(inspection, &group.Title), FaultNamedTwice, sharedGroupProblem, group.Title)
		}
		seenTitles[group.Title] = true
		if len(group.Skills) == 0 {
			inspection.add(at(inspection, &group.Skills), FaultEmpty, emptyGroupProblem)
		}
		for skillIndex := range group.Skills {
			skill := &group.Skills[skillIndex]
			if seenNames[skill.Name] {
				inspection.add(at(inspection, &skill.Name), FaultNamedTwice, sharedSkillProblem, skill.Name)
			}
			seenNames[skill.Name] = true
			inspection.require(&skill.Name)
		}
	}
}

// kindList writes out every kind of an enumeration, a project's levels or a post's statuses, in the order of the
// alphabet, the same on every run.
func kindList[Kind ~string](kinds map[Kind]bool) string {
	words := []string{}
	for kind := range kinds {
		words = append(words, string(kind))
	}
	slices.Sort(words)
	return strings.Join(words, kindSeparator)
}

// The lists a fact may name in from:, each written once; a source added to FactSource is added here too
const factSourceChoices = string(FactFromLanguages)

// inspectFacts holds each fact to one value: written in it, or drawn from a list of the profile that holds some.
func inspectFacts(inspection *inspection, facts []Fact, languageCount int) {
	for index := range facts {
		fact := &facts[index]
		switch fact.From {
		case FactFromValue:
			inspection.requireAt(at(inspection, &fact.Value), fact.Value)
		case FactFromLanguages:
			inspectDrawnFact(inspection, fact, languageCount)
		default:
			inspection.add(at(inspection, &fact.From), FaultNoneOfTheChoices, noneOfProblem, fact.From, factSourceChoices)
		}
	}
}

// inspectDrawnFact holds a fact drawn from a list to no value of its own and to a list that holds something.
func inspectDrawnFact(inspection *inspection, fact *Fact, listLength int) {
	switch {
	case !blank(fact.Value):
		inspection.add(at(inspection, &fact.From), FaultMisshapen, drawnValueProblem)
	case listLength == 0:
		inspection.add(at(inspection, &fact.From), FaultEmpty, emptyListProblem)
	}
}

func inspectContact(inspection *inspection, contact *Contact) {
	salary := &contact.Salary
	if !slices.Contains(contact.About, salary.For) {
		inspection.add(at(inspection, &salary.For), FaultNoneOfTheChoices, noChoiceProblem, salary.For)
	}
	if salary.Min <= 0 {
		inspection.add(at(inspection, &salary.Min), FaultNotPositive, positiveProblem, salary.Min)
	}
	softMax := at(inspection, &salary.SoftMax)
	switch {
	case salary.SoftMax <= salary.Min:
		inspection.add(softMax, FaultNotAboveMin, rangeProblem, salary.SoftMax, salary.Min)
	case salary.SoftMax-salary.Min < ClosedBrackets:
		inspection.add(softMax, FaultTooNarrow, narrowProblem, salary.SoftMax, ClosedBrackets, salary.Min)
	}
	if len(salary.Currencies) == 0 {
		inspection.add(at(inspection, &salary.Currencies), FaultEmpty, emptyProblem)
	}
}
