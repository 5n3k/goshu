package main

import (
	"os"

	"database/sql"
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

