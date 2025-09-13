package internals

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/TheAmgadX/gopher-lens/internals/utils"
)

// used in the channels in the multi threading design
// to provide the Build function with the only important data that will be added to the inverted index.
type Data struct {
	docPtr *utils.Document
	word   string
}

type Index struct {
	index    map[string][]*utils.Document
	dataChan chan Data
}

// build the index after reading the data from the .parquet file (sequential).
func (idx *Index) BuildNaive(data []utils.Document) {
	idx.index = make(map[string][]*utils.Document, len(data))

	for i := range data {

		// remove punctuation from string and get it in words slice.
		words := Tokenize(&data[i].Description)

		for _, word := range words {
			word = strings.TrimSpace(word)
			word = strings.ToLower(word)

			Stemming(&word)

			idx.index[word] = append(idx.index[word], &data[i])
		}
	}
}

// build the index after reading the data from the .parquet file (multi-threading)
func (idx *Index) Build(data []utils.Document) {
	idx.dataChan = make(chan Data)
	idx.index = make(map[string][]*utils.Document, len(data))

	// call the add function for each document in the data.
	var wg sync.WaitGroup

	go func() {
		for i := range data {
			wg.Add(1)
			go func(d *utils.Document) {
				defer wg.Done()
				idx.add(d)
			}(&data[i])
		}

		wg.Wait()           // wait for all add goroutines
		close(idx.dataChan) // close the channel.
	}()

	// when get a new filtered document add it to the index.
	for doc := range idx.dataChan {
		idx.index[doc.word] = append(idx.index[doc.word], doc.docPtr)
	}
}

// filter the document, add it to the index.
// used in the building only since it sends the filtered data into the building via channels.
func (idx *Index) add(doc *utils.Document) {
	ch := make(chan Data, 5)

	go FilterDocument(doc, ch)

	for doc := range ch {
		idx.dataChan <- doc
	}
}

// filter the document, add it to the index.
// used after building if the user want to upate the index with new documents.
func (idx *Index) Add(doc *utils.Document) {
	words := Tokenize(&doc.Description)

	for _, word := range words {
		word = strings.TrimSpace(word)
		word = strings.ToLower(word)

		Stemming(&word)

		idx.index[word] = append(idx.index[word], doc)
	}
}

// search for a query in the inverted index by filterng and ranking.
// returns the slice of pointers of the docs for this query in descending order based on the rank.
func (idx *Index) Search(query *string, limit int) []*utils.Document {
	words := FilterQuery(query) // words with repeated words.
	docs_union := make(map[*utils.Document]float32)

	// Union operation for the normal words.
	for _, word := range words {

		// skip the stop words.
		if _, exists := ImportantStopWordsSet[word]; exists {
			continue
		}

		if _, exists := SoftStopWordsSet[word]; exists {
			continue
		}

		docs := idx.index[word]
		for _, doc := range docs {
			docs_union[doc] += 1.0
		}
	}

	// Intersection operation for the important stop words.
	for _, word := range words {
		if _, exists := ImportantStopWordsSet[word]; exists {
			docs := idx.index[word]

			for _, doc := range docs {
				if _, exists = docs_union[doc]; exists {
					// if exist in the docs_union add 0.2 to the value for more ranking.
					docs_union[doc] += 0.2
				}
			}
		}
	}

	// sort the ids based on the key.
	type KeyVal struct {
		doc   *utils.Document
		value float32
	}

	pairs := make([]KeyVal, 0, len(docs_union))

	for k, v := range docs_union {
		pairs = append(pairs, KeyVal{k, v})
	}

	// descending sorting
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].value > pairs[j].value
	})

	size := limit

	if limit > len(pairs) {
		size = len(pairs)
	}

	// copy the docs into docs slice.
	docs := make([]*utils.Document, size)

	for i, kv := range pairs {
		docs[i] = kv.doc
		limit -= 1
		if limit <= 0 {
			break
		}
	}

	return docs
}

func printDoc(doc *utils.Document, idx int) {
	fmt.Printf("------------------%v------------------\n", idx)
	fmt.Printf("title: %s\n", doc.Title)
	fmt.Printf("link: %s\n", doc.Link)
	fmt.Println("--------------------------------------")
}

func (idx *Index) PrintDocs(docs []*utils.Document) {
	for i := range docs {
		printDoc(docs[i], i+1)
	}
}
