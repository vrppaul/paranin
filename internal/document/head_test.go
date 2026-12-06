package document

import "testing"

// The contact page has an address of its own, which a link's preview and a search engine read, and its card is the
// résumé's, in the language the page is read in, so it owns none.
func TestTheContactPageIsPreviewedAndIndexedWithTheResumesCard(test *testing.T) {
	cases := []struct {
		name string
		page Page
		card Page
	}{
		{name: "in the site's language", page: PageOf(PageContact), card: PageOf(PageResume)},
		{name: "in a translation", page: PageOf(PageContact).InLanguage("ru"), card: PageOf(PageResume).InLanguage("ru")},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			head := Head{Page: testCase.page, Language: "en", Title: nil, Lead: nil, Kind: HeadContact{Description: nil, FormLead: nil}}
			if !head.Previewed() {
				test.Errorf("Previewed of %+v = false, want true", testCase.page)
			}
			if card := head.CardPage(); card != testCase.card {
				test.Errorf("CardPage of %+v = %+v, want %+v", testCase.page, card, testCase.card)
			}
			if head.OwnsCard() {
				test.Errorf("OwnsCard of %+v = true, want false", testCase.page)
			}
			if !head.Indexed() {
				test.Errorf("Indexed of %+v = false, want true", testCase.page)
			}
		})
	}
}

// The privacy page has an address of its own, which a link's preview shows with the résumé's card, and no search engine
// indexes it: it tells a reader of the site what the site keeps, and answers no search.
func TestThePrivacyPageIsPreviewedWithTheResumesCardAndNotIndexed(test *testing.T) {
	cases := []struct {
		name string
		page Page
		card Page
	}{
		{name: "in the site's language", page: PageOf(PagePrivacy), card: PageOf(PageResume)},
		{name: "in a translation", page: PageOf(PagePrivacy).InLanguage("ru"), card: PageOf(PageResume).InLanguage("ru")},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			head := Head{Page: testCase.page, Language: "en", Title: nil, Lead: nil, Kind: HeadNotice{Description: nil}}
			if !head.Previewed() {
				test.Errorf("Previewed of %+v = false, want true", testCase.page)
			}
			if card := head.CardPage(); card != testCase.card {
				test.Errorf("CardPage of %+v = %+v, want %+v", testCase.page, card, testCase.card)
			}
			if head.Indexed() {
				test.Errorf("Indexed of %+v = true, want false", testCase.page)
			}
		})
	}
}
