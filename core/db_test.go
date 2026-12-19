package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func TestGetDb(t *testing.T) {
	tests := []struct {
		name          string
		createDBFirst bool
	}{
		{
			name:          "existing database",
			createDBFirst: true,
		},
		{
			name:          "new database",
			createDBFirst: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbPath := filepath.Join(t.TempDir(), "goshu_test.db")

			if tt.createDBFirst {
				existingDB, err := sql.Open("sqlite3", dbPath)
				if err != nil {
					t.Fatalf("failed to create existing database: %v", err)
				}

				if err := initializeDb(existingDB); err != nil {
					existingDB.Close()
					t.Fatalf("failed to initialize existing database: %v", err)
				}

				if err := existingDB.Close(); err != nil {
					t.Fatal(err)
				}
			}

			db, err := getDb(dbPath)
			if err != nil {
				t.Fatalf("getDb() returned an error: %v", err)
			}
			defer db.Close()

			if _, err := os.Stat(dbPath); err != nil {
				t.Fatalf("database file was not created: %v", err)
			}

			assertCanInsertAndReadVocabulary(t, db)
		})
	}
}

func assertCanInsertAndReadVocabulary(t *testing.T, db *sql.DB) {
	t.Helper()

	result, err := db.Exec(
		"INSERT INTO vocabulary (word) VALUES (?)",
		"単語",
	)
	if err != nil {
		t.Fatalf("failed to insert vocabulary entry: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("failed to retrieve inserted ID: %v", err)
	}

	var word string
	var createdAt string

	err = db.QueryRow(
		"SELECT word, created_at FROM vocabulary WHERE id = ?",
		id,
	).Scan(&word, &createdAt)

	if err != nil {
		t.Fatalf("failed to retrieve vocabulary entry: %v", err)
	}

	if word != "単語" {
		t.Errorf("expected word '単語', got '%s'", word)
	}

	if createdAt == "" {
		t.Error("expected created_at to be populated")
	}
}

