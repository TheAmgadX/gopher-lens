package utils

import (
	"io"
	"os"

	"github.com/segmentio/parquet-go"
)

type Document struct {
	Id          int64  `parquet:"id"`
	Link        string `parquet:"url"`
	Title       string `parquet:"title"`
	Description string `parquet:"text"`
}

func LoadData(dataPath string) (data []Document, err error) {
	file, err := os.Open(dataPath)

	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := parquet.NewReader(file)

	for {
		var doc Document
		err = reader.Read(&doc)

		if err == io.EOF {
			err = nil
			break
		}

		if err != nil {
			return nil, err
		}

		data = append(data, doc)
	}

	return
}
