package main

import (
	"net/http"
	"log"

	_ "github.com/mattn/go-sqlite3"
	"github.com/gin-gonic/gin"
)

func getUnknownKeys(words map[string]*Word) []string {
	unknown := []string{}
	for k, v := range words {
		if !v.Known {
			unknown = append(unknown, k)
		}
	}
	return unknown
}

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

	r := gin.Default()

	r.GET("/query", func(c *gin.Context) {
		str := c.Query("str")
		
		if str == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Missing str parameter",
			})
			return
		}

		wordMap, err := tokenizer.tokenizeStr(str)
		if err != nil {
			log.Fatal(err)
		}
		markWordsAsKnown(db, wordMap)
		unknownWords := getUnknownKeys(wordMap)
		
		c.JSON(http.StatusOK, unknownWords)
	})

	r.Run(":8080")
}

