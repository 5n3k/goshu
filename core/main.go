package main

import (
	"net/http"
	"log"

	_ "github.com/mattn/go-sqlite3"
	"github.com/gin-gonic/gin"
	"flag"
)

type args struct {
	SyncDeckName string
	DebugInfo    bool
}

func getUnknownKeys(words []*Word) []string {
	unknown := []string{}
	for _, w := range words {
		if !w.Known {
			unknown = append(unknown, w.DictionaryForm)
		}
	}
	return unknown
}

func parseArgs() *args {
	syncPtr := flag.String("s", "", "Anki deckname to sync with")
	debugFlagPtr := flag.Bool("d", false, "Turns on debug information")
	flag.Parse()
	
	return &args{
		SyncDeckName: *syncPtr,
		DebugInfo: 	  *debugFlagPtr,
	}
}

func main() {
	args := parseArgs()

	dbPath := "./db/goshu.db"

	db, err := getDb(dbPath)
	defer db.Close()
	if err != nil {
		log.Fatal(err)
	}

	if args.SyncDeckName != "" {
		err := syncWithAnkiDeck(args.SyncDeckName, db)
		if err != nil {
			log.Printf("Failed to sync with Anki deck: %v\n", err)
		}
	}

	// TODO: refactor to function or DB set up
	ignoredWords := []string{"を", "に", "で", "が", "の", "や", "は", "ら", "。", "・", "（", "）"}
	insertNewWords(db, ignoredWords, true)	

	tokenizer, err := initTokenizer()
	if err != nil {
		log.Fatal(err)
	}

	r := gin.Default()


	// TODO: move endpoints to separate function
	r.GET("/query", func(c *gin.Context) {
		str := c.Query("str")
		
		if str == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Missing str parameter",
			})
			return
		}

		words , err := tokenizer.tokenizeStr(str)
		if err != nil {
			log.Fatal(err)
		}

		if args.DebugInfo {
			printWords(words)
		}

		markWordsAsKnown(db, words)
		unknownWords := getUnknownKeys(words)

		c.JSON(http.StatusOK, unknownWords)
	})

	r.GET("/ignore", func(c *gin.Context) {
		word := c.Query("word")

		if word == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Missing word parameter",
			})
			return
		}
		words := []string{word}
		insertNewWords(db, words, true)
	})

	r.GET("/add-known", func(c *gin.Context) {
		word := c.Query("word")

		if word == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Missing word parameter",
			})
			return
		}
		words := []string{word}
		insertNewWords(db, words, false)
	})

	r.Run(":8080")
}

