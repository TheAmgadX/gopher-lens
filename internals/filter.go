package internals

import (
	"strings"
	"unicode"

	"github.com/TheAmgadX/gopher-lens/internals/utils"
	"github.com/kljensen/snowball"
)

var SoftStopWordsSet = map[string]struct{}{
	"i": {}, "you": {}, "he": {}, "she": {}, "we": {}, "they": {},
	"me": {}, "him": {}, "her": {}, "us": {}, "them": {},
	"my": {}, "your": {}, "his": {}, "our": {}, "their": {},
	"mine": {}, "yours": {}, "hers": {}, "ours": {}, "theirs": {},

	"am": {}, "be": {}, "been": {}, "being": {},
	"do": {}, "does": {}, "did": {}, "doing": {},
	"have": {}, "has": {}, "had": {}, "having": {},

	"so": {}, "because": {}, "while": {}, "although": {}, "though": {},

	"what": {}, "which": {}, "who": {}, "whom": {}, "whose": {}, "where": {}, "when": {}, "why": {}, "how": {},
}

var ImportantStopWordsSet = map[string]struct{}{
	"would": {}, "should": {}, "could": {}, "may": {}, "might": {}, "must": {},
	"can": {}, "shall": {},

	"not": {}, "no": {}, "nor": {},
	"or": {}, "and": {},
}

// Filtering function for the building stage,
// filters the description and push each word with the doc id to the channel for the Build go routine.
func FilterDocument(document *utils.Document, ch chan Data) {
	defer close(ch) // close the channel when finished.

	// remove punctuation from string and get it in words slice.
	words := Tokenize(&document.Description)

	for _, word := range words {
		word = strings.TrimSpace(word)
		word = strings.ToLower(word)

		Stemming(&word)

		var doc Data
		doc.docPtr = document
		doc.word = word

		// send the data to the Build go routine via channel.
		ch <- doc
	}
}

// Filter the query for search.
func FilterQuery(query *string) []string {
	words := Tokenize(query)

	for i := range words {
		words[i] = strings.TrimSpace(words[i])
		words[i] = strings.ToLower(words[i])

		Stemming(&words[i])
	}

	return words
}

// remove punctuation and return slice of words.
func Tokenize(query *string) []string {
	var description strings.Builder
	for _, c := range *query {
		if !unicode.IsPunct(c) {
			description.WriteRune(c)
		}
	}

	return strings.Split(description.String(), " ")
}

// Stem words for efficient search.
func Stemming(word *string) {
	*word, _ = snowball.Stem(*word, "english", false)
}
