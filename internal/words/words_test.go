package words_test

import (
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/vrppaul/paranin/internal/words"
)

// The language a case's catalogue is written in, besides English
const russian = "ru"

// Catalogues of the counts alone, in English and in Russian, each in the forms its language gives a whole number; the
// words they leave out are faults no case here reads
const (
	englishCounts = "posts_count:\n  one: \"{} post\"\n  other: \"{} posts\"\n" +
		"all_parts:\n  one: \"{} part\"\n  other: \"all {} parts\"\n" +
		"parts_out:\n  one: \"{} of {} out\"\n  other: \"{} of {} out\"\n"
	russianCounts = "posts_count:\n  one: \"{} пост\"\n  few: \"{} поста\"\n  many: \"{} постов\"\n" +
		"all_parts:\n  one: \"{} часть\"\n  few: \"все {} части\"\n  many: \"все {} частей\"\n" +
		"parts_out:\n  one: \"вышла {} из {}\"\n  few: \"вышли {} из {}\"\n  many: \"вышли {} из {}\"\n"
)

// A count is written in the form its language's plural rule (CLDR) gives the number, the number in its first place:
// English writes two forms, Russian three for a whole count.
func TestACountIsWrittenInTheFormItsLanguageGivesTheNumber(test *testing.T) {
	wordsIn := map[string]words.Words{words.English: decoded(test, words.English, englishCounts), russian: decoded(test, russian, russianCounts)}
	cases := []struct {
		name     string
		language string
		written  func(words.Words) string
		want     string
	}{
		{name: "one post in English", language: words.English, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(1) }, want: "1 post"},
		{name: "no post in English", language: words.English, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(0) }, want: "0 posts"},
		{name: "two posts in English", language: words.English, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(2) }, want: "2 posts"},
		{name: "one post in Russian", language: russian, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(1) }, want: "1 пост"},
		{name: "three posts in Russian", language: russian, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(3) }, want: "3 поста"},
		{name: "five posts in Russian", language: russian, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(5) }, want: "5 постов"},
		{name: "eleven posts in Russian", language: russian, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(11) }, want: "11 постов"},
		{name: "twenty-one posts in Russian", language: russian, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(21) }, want: "21 пост"},
		{name: "twenty-two posts in Russian", language: russian, written: func(catalogue words.Words) string { return catalogue.PostsCount.Of(22) }, want: "22 поста"},
		{name: "a part of two out in Russian", language: russian, written: func(catalogue words.Words) string { return catalogue.PartsOut.Of(1, "2") }, want: "вышла 1 из 2"},
		{name: "every part of a series of one", language: words.English, written: func(catalogue words.Words) string { return catalogue.AllParts.Of(1) }, want: "1 part"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := testCase.written(wordsIn[testCase.language]); got != testCase.want {
				test.Errorf("the count in %s = %q, want %q", testCase.language, got, testCase.want)
			}
		})
	}
}

// decoded are the words of a catalogue written in a language.
func decoded(test *testing.T, tag, catalogue string) words.Words {
	test.Helper()
	var document yaml.Node
	if err := yaml.Unmarshal([]byte(catalogue), &document); err != nil {
		test.Fatalf("read the catalogue %q: %v", catalogue, err)
	}
	read, _ := words.Decode(tag, &document)
	return read
}
