package main

import (
	"fmt"
	"log"

	"github.com/ikawaha/kagome-dict/ipa"
    "github.com/ikawaha/kagome/v2/tokenizer"
	_ "github.com/mattn/go-sqlite3"
)

type Word struct {
	WordStr string
	Known bool
}

func main() {
	dbPath := "./db/goshu.db"

	db, err := getDb(dbPath)
	defer db.Close()
	if err != nil {
		log.Fatal(err)
	}

	t, err := tokenizer.New(ipa.Dict())
	if err != nil {
		panic(err)
	}

	tkns := t.Tokenize("これは例文です。")

	for _, tkn := range tkns {
		fmt.Println(tkn)
	}
}

