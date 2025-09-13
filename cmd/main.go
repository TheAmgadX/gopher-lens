package main

import (
	"bufio"
	"flag"
	"log"
	"os"
	"strings"
	"time"

	"github.com/TheAmgadX/gopher-lens/internals"
	"github.com/TheAmgadX/gopher-lens/internals/utils"
)

func main() {
	// 1- load the data.
	var dataPath, query string

	flag.StringVar(&dataPath, "data", "data.parquet", "data for the search engine.")
	flag.StringVar(&query, "query", "Smalll Orange Cat", "search query")

	flag.Parse()

	log.Printf("gopher-lens started.")

	start := time.Now()

	data, err := utils.LoadData(dataPath)

	if err != nil {
		log.Fatalf("Error: %s", err.Error())
	}

	log.Printf("%d document of data loaded in %v seconds.", len(data), time.Since(start).Seconds())

	// 2- build the index.
	start = time.Now()

	var idx internals.Index

	idx.Build(data)

	log.Printf("Index building finished, it took %v seconds.", time.Since(start).Seconds())

	for {
		log.Printf("write your query to search for it: ")
		reader := bufio.NewReader(os.Stdin)

		query, _ := reader.ReadString('\n')

		query = strings.TrimSpace(query)

		start = time.Now()
		docs := idx.Search(&query, 10)
		log.Printf("search took %v seconds", time.Since(start).Seconds())

		idx.PrintDocs(docs)
	}
}
