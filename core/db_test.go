package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"slices"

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

func TestMarkWordsAsKnown(t *testing.T) {
	tests := []struct {
    name          string
    dbWords       []string
    inputWords    map[string]*Word
    expectedKnown map[string]bool
	}{
	    {
	        name:    "all words exist",
	        dbWords: []string{"猫", "犬", "鳥"},
	        inputWords: map[string]*Word{
	            "猫": {WordStr: "猫"},
	            "犬": {WordStr: "犬"},
	            "鳥": {WordStr: "鳥"},
	        },
	        expectedKnown: map[string]bool{
	            "猫": true,
	            "犬": true,
	            "鳥": true,
	        },
	    },
	    {
	        name:    "no words exist",
	        dbWords: []string{"魚", "馬"},
	        inputWords: map[string]*Word{
	            "桜": {WordStr: "桜"},
	            "山": {WordStr: "山"},
	        },
	        expectedKnown: map[string]bool{
	            "桜": false,
	            "山": false,
	        },
	    },
	    {
	        name:    "only some words exist",
	        dbWords: []string{"猫", "鳥"},
	        inputWords: map[string]*Word{
	            "猫": {WordStr: "猫"},
	            "犬": {WordStr: "犬"},
	            "鳥": {WordStr: "鳥"},
	        },
	        expectedKnown: map[string]bool{
	            "猫": true,
	            "犬": false,
	            "鳥": true,
	        },
	    },
	    {
	        name:          "empty input",
	        dbWords:       []string{"猫"},
	        inputWords:    map[string]*Word{},
	        expectedKnown: map[string]bool{},
	    },
	    {
	        name:    "duplicate word values",
	        dbWords: []string{"猫"},
	        inputWords: map[string]*Word{
	            "first":  {WordStr: "猫"},
	            "second": {WordStr: "猫"},
	            "third":  {WordStr: "犬"},
	        },
	        expectedKnown: map[string]bool{
	            "first":  true,
	            "second": true,
	            "third":  false,
	        },
	    },
	    {
	        name:    "overwrites existing known values",
	        dbWords: []string{"猫"},
	        inputWords: map[string]*Word{
	            "猫": {WordStr: "猫", Known: false},
	            "犬": {WordStr: "犬", Known: true},
	        },
	        expectedKnown: map[string]bool{
	            "猫": true,
	            "犬": false,
	        },
	    },
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := prepareTestDb(t)
			if err != nil {
				t.Fatalf("failed to open database: %v", err)
			}
			defer db.Close()

			for _, word := range tt.dbWords {
				_, err := db.Exec(
					"INSERT INTO vocabulary (word) VALUES (?)",
					word,
				)
				if err != nil {
					t.Fatalf("failed to insert test word %q: %v", word, err)
				}
			}

			err = markWordsAsKnown(db, tt.inputWords)
			if err != nil {
				t.Fatalf("markWordsAsKnown() returned an error: %v", err)
			}

			for key, expected := range tt.expectedKnown {
				word := tt.inputWords[key]

				if word.Known != expected {
					t.Errorf(
						"word %q: expected Known=%t, got Known=%t",
						key,
						expected,
						word.Known,
					)
				}
			}
		})
	}
}

func TestInsertNewWords(t *testing.T) {
	tests := []struct {
		name          string
		words         []string
		ignore        bool
		expectedWords []string
	}{
		{
			name:          "empty words",
			words:         []string{},
			expectedWords: []string{},
		},
		{
			name:          "single word",
			words:         []string{"猫"},
			expectedWords: []string{"猫"},
		},
		{
			name:          "multiple words",
			words:         []string{"猫", "犬", "鳥"},
			expectedWords: []string{"猫", "犬", "鳥"},
		},
		{
			name:          "duplicate words",
			words:         []string{"猫", "犬", "猫"},
			expectedWords: []string{"猫", "犬"},
		},
		{
			name:          "insert ignored words",
			words:         []string{"猫", "犬", "鳥"},
			ignore:        true,
			expectedWords: []string{"猫", "犬", "鳥"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := prepareTestDb(t)
			if err != nil {
				t.Fatalf("prepareTestDb() error = %v", err)
			}
			defer db.Close()

			err = insertNewWords(db, tt.words, tt.ignore)
			if err != nil {
				t.Fatalf("insertNewWords() error = %v", err)
			}

			rows, err := db.Query(
				"SELECT word FROM vocabulary ORDER BY id",
			)
			if err != nil {
				t.Fatalf("query error = %v", err)
			}
			defer rows.Close()

			var actualWords []string

			for rows.Next() {
				var word string
				if err := rows.Scan(&word); err != nil {
					t.Fatalf("scan error = %v", err)
				}
				actualWords = append(actualWords, word)
			}

			if err := rows.Err(); err != nil {
				t.Fatalf("rows error = %v", err)
			}

			if !slices.Equal(actualWords, tt.expectedWords) {
				t.Errorf(
					"got %v, want %v",
					actualWords,
					tt.expectedWords,
				)
			}
		})
	}
}

func prepareTestDb(t *testing.T) (*sql.DB, error) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "goshu_test.db")

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE vocabulary (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			word TEXT NOT NULL UNIQUE,
			known INTEGER,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			ignore INTEGER
		);
	`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
