package main

import (
	"os"

	"database/sql"
	sq "github.com/Masterminds/squirrel"

)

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
			word TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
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

func insertNewWords(db *sql.DB, words []string) error {
	if len(words) == 0 {
		return nil
	}

	query := sq.Insert("vocabulary").
		Columns("word")
	
	for _, word := range words {
		query = query.Values(word)
	}

	sqlQuery, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = db.Exec(sqlQuery, args...)
	return err
}
