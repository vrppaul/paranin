package words_test

import (
	"testing"

	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/words"
)

// The languages of the fixture's catalogues
const (
	english = "en"
	russian = "ru"
)

// A count is written in the form its language's plural rule (CLDR) gives the number, the number in its first place:
// English writes two forms, Russian three for a whole count.
func TestACountIsWrittenInTheFormItsLanguageGivesTheNumber(test *testing.T) {
	wordsIn := map[string]words.Words{}
	for _, edition := range fixtures.LoadedContent(test).Editions() {
		wordsIn[edition.Words.Tag()] = edition.Words
	}
	cases := []struct {
		name     string
		language string
		written  func(words.Words) string
		want     string
	}{
		{name: "one post in English", language: english, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(1) }, want: "1 post"},
		{name: "no post in English", language: english, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(0) }, want: "0 posts"},
		{name: "two posts in English", language: english, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(2) }, want: "2 posts"},
		{name: "one post in Russian", language: russian, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(1) }, want: "1 пост"},
		{name: "three posts in Russian", language: russian, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(3) }, want: "3 поста"},
		{name: "five posts in Russian", language: russian, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(5) }, want: "5 постов"},
		{name: "eleven posts in Russian", language: russian, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(11) }, want: "11 постов"},
		{name: "twenty-one posts in Russian", language: russian, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(21) }, want: "21 пост"},
		{name: "twenty-two posts in Russian", language: russian, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(22) }, want: "22 поста"},
		{name: "a part of two out in Russian", language: russian, written: func(catalogue words.Words) string { return catalogue.PartsOut.Of(1, "2") }, want: "вышла 1 из 2"},
		{name: "every part of a series of one", language: english, written: func(catalogue words.Words) string { return catalogue.AllParts.Of(1) }, want: "1 part"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := testCase.written(wordsIn[testCase.language]); got != testCase.want {
				test.Errorf("the count in %s = %q, want %q", testCase.language, got, testCase.want)
			}
		})
	}
}
