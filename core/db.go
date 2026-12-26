package main

import (
	"os"
	"fmt"
	"bytes"
	"encoding/json"
	"net/http"

	"database/sql"
	sq "github.com/Masterminds/squirrel"

)

const (
	ANKI_CONNECT_IP = "127.0.0.1"
	ANKI_CONNECT_PORT = 8765
)

type AnkiConnectResponse[T any] struct {
	Result T 	   `json:"result"`
	Error  *string `json:"error"`
}

type Field struct {
	Value string `json:"value"`
	Order int    `json:"order"`
}

type VocabularyFields struct {
    WordDictionaryForm Field `json:"wordDictionaryForm"`
	Sentence 		   Field `json:"sentence"`
	Reading 		   Field `json:"reading"`
	Definition 		   Field `json:"definition"`
	WordAudio 		   Field `json:"wordAudio"`
	SentenceAudio 	   Field `json:"sentenceAudio"`
	Picture 		   Field `json:"picture"`
	PitchAccent 	   Field `json:"pitchAccent"`
	Frequency  		   Field `json:"frequency"`
}

type Note struct {
    NoteID    int64            		      `json:"noteId"`
    ModelName string           		      `json:"modelName"`
    Tags      []string         		      `json:"tags"`
    Fields    VocabularyFields            `json:"fields"`
}

func getDb(dbPath string) (*sql.DB, error) {
	_, err := os.Stat(dbPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	dbExists := err == nil
	if !dbExists {
		if err := os.MkdirAll("./db", 0755); err != nil {
			return nil, err
		}
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}
	// In case we fail after the DB object has been allocated
	// we must clean it up here
	success := false
	defer func() {
		if !success {
			db.Close()
		}
	}()

	if err := db.Ping(); err != nil {
		return nil, err
	}

	if !dbExists {
		if err := initializeDb(db); err != nil {
			return nil, err
		}
	}

	success = true
	return db, nil
}

func initializeDb(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS vocabulary (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			word TEXT NOT NULL UNIQUE,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			ignore INTEGER
		);
	`
	_, err := db.Exec(query)
	return err
}

func markWordsAsKnown(db *sql.DB, words map[string]*Word) error {
	if len(words) == 0 {
		return nil
	}

	wordStrs := make([]string, 0, len(words))
	for _, word := range words {
		wordStrs = append(wordStrs, word.WordStr)
	}
	
	query, args, err := sq.Select("word").
		From("vocabulary").
		Where(sq.Eq{"word": wordStrs}).
		ToSql()
	if err != nil {
		return err
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	knownWords := make(map[string]bool)
	for rows.Next() {
		var word string
		if err := rows.Scan(&word); err != nil {
			return err
		}
		knownWords[word] = true
	}

	if err := rows.Err(); err != nil {
		return err
	}

	for _, w := range words {
		w.Known = knownWords[w.WordStr]
	}

	return nil
}

func insertNewWords(db *sql.DB, words []string, ignore bool) error {
	if len(words) == 0 {
		return nil
	}

	var query sq.InsertBuilder
	if !ignore {
		query = sq.Insert("vocabulary").
			Columns("word")
	} else {
		query = sq.Insert("vocabulary").
			Columns("word", "ignore")
	}

	for _, word := range words {
		if !ignore {
			query = query.Values(word)
		} else {
			query = query.Values(word, 1)
		}
	}

	query = query.Suffix("ON CONFLICT (word) DO NOTHING")

	sqlQuery, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = db.Exec(sqlQuery, args...)
	return err
}

func syncWithAnkiDeck(deckName string, db *sql.DB) error {
	postReq, err := json.Marshal(map[string]any {
		"action": "findNotes",
    	"version": 5,
    	"params": map[string]string {
			"query": fmt.Sprintf("deck:%q", deckName),
    	},
	})
	if err != nil {
		return err
	}
	
	postBody := bytes.NewBuffer(postReq)
	resp, err := http.Post(fmt.Sprintf("http://%s:%d", ANKI_CONNECT_IP, ANKI_CONNECT_PORT), "application/json", postBody)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	var noteIds AnkiConnectResponse[[]int64]
	err = json.NewDecoder(resp.Body).Decode(&noteIds)
	if err != nil {
		return err
	}

	if noteIds.Error != nil {
		return fmt.Errorf("%s", *noteIds.Error)
	}

	if len(noteIds.Result) == 0 {
		return nil
	}

	postReq, err = json.Marshal(map[string]any {
		"action": "notesInfo",
    	"version": 5,
    	"params": map[string]any {
    	    "notes": noteIds.Result,
    	},
	})
	if err != nil {
		return err
	}

	postBody = bytes.NewBuffer(postReq)
	respInfo, err := http.Post(fmt.Sprintf("http://%s:%d", ANKI_CONNECT_IP, ANKI_CONNECT_PORT), "application/json", postBody)
	if err != nil {
		return err
	}
	defer respInfo.Body.Close()

	var cards AnkiConnectResponse[[]Note]
	err = json.NewDecoder(respInfo.Body).Decode(&cards)
	if err != nil {
		return err
	}

	if cards.Error != nil {
		return fmt.Errorf("%s", *noteIds.Error)
	}

	if len(cards.Result) == 0 {
		return nil
	}

	words := make([]string, len(cards.Result))
	for _, word := range cards.Result {
			words = append(words, word.Fields.WordDictionaryForm.Value)
	}

	err = insertNewWords(db, words, false)
	if err != nil {
		return err
	}

	return nil
}


