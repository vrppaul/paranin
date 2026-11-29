package compose

import (
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/fixtures"
)

// The contact page leads to the author's mail, in the lead every face writes and in the form's.
func TestTheContactPageLeadsToTheAuthorsMail(test *testing.T) {
	snapshot := fixtures.LoadedContent(test)
	site := SiteOf(Prepare(snapshot), publicOnTheDay())
	composed := fixtures.DocumentOf(test, site.Served(), document.PageOf(document.PageContact))
	formLead := fixtures.KindOf[document.HeadContact](test, composed.Head).FormLead
	wantMail := document.Mail{Address: snapshot.Profile.Person.Email}
	cases := []struct {
		name  string
		spans []document.Span
	}{
		{name: "the lead", spans: composed.Head.Lead},
		{name: "the lead of the form", spans: formLead},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if !linksTo(testCase.spans, wantMail) {
				test.Errorf("%s = %+v, want a link to %+v", testCase.name, testCase.spans, wantMail)
			}
		})
	}
}
