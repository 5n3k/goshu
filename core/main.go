package main

import (
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	dbPath := "./db/goshu.db"

	db, err := getDb(dbPath)
	defer db.Close()
	if err != nil {
		log.Fatal(err)
	}

	tokenizer, err := initTokenizer()
	if err != nil {
		log.Fatal(err)
	}

	wordMap, err := tokenizer.tokenizeStr("猫が美の塊だったということを、大ていの註釈者は言い落している、この俺を除けばね。")
	if err != nil {
		log.Fatal(err)
	}
	markWordsAsKnown(db, wordMap)
	for _, el := range wordMap {
		fmt.Println(el)
	}
}

