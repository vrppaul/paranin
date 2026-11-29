package compose

import (
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/words"
)

// contactPageOf is the contact page in the site's own language. Its form is the frame's, which a face draws.
func contactPageOf(profile content.Profile, siteWords words.Words) Headed[document.HeadContact] {
	mail := profile.Person.Email
	kind := document.HeadContact{
		Description: textSpans(siteWords.ContactDescription),
		FormLead:    spansAround(siteWords.ContactFormLead, document.Mail{Address: mail}, mail),
	}
	head := document.Head{
		Page: document.PageOf(document.PageContact), Language: siteWords.Tag(), Title: textSpans(siteWords.ContactTitle),
		Lead: spansAround(siteWords.ContactLead, document.Mail{Address: mail}, mail), Kind: kind,
	}
	return Headed[document.HeadContact]{Document: document.Document{Head: head, Blocks: nil}, Kind: kind}
}
