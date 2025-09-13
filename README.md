# Gopher-Lens 🦦🔍

**Gopher-Lens** is a high-performance text search engine written in **Go**, designed to efficiently index large datasets and return ranked search results. It leverages an **inverted index** with multi-threaded building for faster performance and optimized memory usage.

---

## Features

* **High-performance indexing** using multi-threading.
* **Inverted index** structure for fast lookup.
* **Text processing**: tokenization, stemming, lowercasing, and stop-word filtering.
* **Custom ranking**: normal words use union logic, important stop words use intersection logic with adjusted weights.
* **Supports large datasets** (tested with \~690 MB / 723,095,236 bytes).
* **Fast search** with configurable result limits.

---

## Project Structure

```
.
├── cmd
│   └── main.go           # Entry point, handles CLI & user queries
├── data.parquet          # Sample dataset
├── go.mod
├── go.sum
├── internals
│   ├── filter.go         # Tokenization, filtering, and stemming functions
│   ├── inverted_index.go # Index building and search logic
│   └── utils
│       └── data_loader.go # Load data from Parquet files
└── README.md
```

---

## How It Works

### 1. Load Data

Read documents from a Parquet file into memory.
Example:

```go
data, err := utils.LoadData("data.parquet")
```

### 2. Build Inverted Index

Each word in every document is filtered and added to the index.
Two building modes:

* **Naive**: sequential iteration over all documents.
  **Time:** 100.2 sec (689.61 MB data)
* **Multi-threaded**: parallel document processing using goroutines.
  **Time:** 89.9 sec (689.61 MB data)

---

### 3. Filtering & Tokenization

1. Remove punctuation.
2. Lowercase all words.
3. Apply stemming.
4. Remove common stop words (optional depending on ranking logic).

Stop word sets:

```go
SoftStopWordsSet := map[string]struct{}{ "i": {}, "you": {}, ... }
ImportantStopWordsSet := map[string]struct{}{ "not": {}, "and": {}, ... }
```

---

### 4. Searching

1. Filter the query the same way as documents.

2. Lookup each word in the index.

3. Rank documents:

   * **Union** for normal words → adds 1.0 to rank.
   * **Intersection** for important stop words → adds 0.2 if present in union.

4. Sort documents by rank descending.

5. Limit output with configurable top-N results.

---

### 5. Usage

Run the project:

```bash
go run cmd/main.go -data data.parquet
```

Enter your query in the CLI:

```
write your query to search for it: 
google is a good search engine
```

Example output (top 10 results):

```
------------------0------------------
title: Google Search
link: https://google.com
--------------------------------------
------------------1------------------
title: Search Engine Basics
link: https://example.com
--------------------------------------
```

---

## Performance

* **Dataset size:** 723,095,236 bytes (\~689.61 MB)
* **Naive Index Building:** 100.2 seconds
* **Multi-threaded Index Building:** 89.9 seconds
* **Search query execution:** < 0.2 seconds for top 10 results

> Multi-threading reduces index building time by \~10.3%.

---

## Dependencies

**Gopher-Lens** uses the following Go libraries:

| Library                           | Purpose                        |
| --------------------------------- | ------------------------------ |
| `github.com/segmentio/parquet-go` | Read Parquet files efficiently |
| `github.com/kljensen/snowball`    | Word stemming for English      |

---

## Why Gopher-Lens?

* Designed for **large datasets**.
* Optimized memory usage using **pointers** in the inverted index.
* Efficient search **ranking with union/intersection logic**.
* Written in Go for **high concurrency** and speed.

---

## 🆕 New Updates

**Gopher-Lens** v2 brings significant enhancements:

1. **Streaming Index Build** – Indexes documents directly from disk without loading the entire dataset into memory.

   * Only the most frequent words and their index are kept in RAM, while the rest of the data stays on disk.
   * Enables handling **massive datasets** with minimal memory usage.
   * Reduces memory spikes and makes the engine more **extensible and scalable**.

2. **Expanded File Format Support** – Future-proof design allows adding support for more file formats beyond Parquet.

   * Modular data loader architecture makes it easy to plug in CSV, JSON, or other structured formats.

> These updates make Gopher-Lens more flexible, and ready for very large-scale text search tasks.

---

## License

MIT License © 2025 TheAmgadX
