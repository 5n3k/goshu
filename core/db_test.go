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
		inputWords    []*Word
		expectedKnown []bool
	}{
		{
			name:    "all words exist",
			dbWords: []string{"猫", "犬", "鳥"},
			inputWords: []*Word{
				{DictionaryForm: "猫"},
				{DictionaryForm: "犬"},
				{DictionaryForm: "鳥"},
			},
			expectedKnown: []bool{true, true, true},
		},
		{
			name:    "no words exist",
			dbWords: []string{"魚", "馬"},
			inputWords: []*Word{
				{DictionaryForm: "桜"},
				{DictionaryForm: "山"},
			},
			expectedKnown: []bool{false, false},
		},
		{
			name:    "only some words exist",
			dbWords: []string{"猫", "鳥"},
			inputWords: []*Word{
				{DictionaryForm: "猫"},
				{DictionaryForm: "犬"},
				{DictionaryForm: "鳥"},
			},
			expectedKnown: []bool{true, false, true},
		},
		{
			name:          "empty input",
			dbWords:       []string{"猫"},
			inputWords:    []*Word{},
			expectedKnown: []bool{},
		},
		{
			name:          "nil input",
			dbWords:       []string{"猫"},
			inputWords:    nil,
			expectedKnown: nil,
		},
		{
			name:    "empty database",
			dbWords: []string{},
			inputWords: []*Word{
				{DictionaryForm: "猫"},
				{DictionaryForm: "犬"},
			},
			expectedKnown: []bool{false, false},
		},
		{
			name:    "duplicate dictionary forms",
			dbWords: []string{"食べる"},
			inputWords: []*Word{
				{DictionaryForm: "食べる"},
				{DictionaryForm: "食べる"},
				{DictionaryForm: "飲む"},
			},
			expectedKnown: []bool{true, true, false},
		},
		{
			name:    "overwrites existing known values",
			dbWords: []string{"猫"},
			inputWords: []*Word{
				{DictionaryForm: "猫", Known: false},
				{DictionaryForm: "犬", Known: true},
			},
			expectedKnown: []bool{true, false},
		},
		{
			name:    "matches dictionary forms exactly",
			dbWords: []string{"食べる", "走る"},
			inputWords: []*Word{
				{DictionaryForm: "食べる"},
				{DictionaryForm: "食べた"},
				{DictionaryForm: "走る"},
				{DictionaryForm: "走った"},
			},
			expectedKnown: []bool{true, false, true, false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := prepareTestDb(t)
			if err != nil {
				t.Fatalf("prepareTestDb() error = %v", err)
			}
			defer db.Close()

			for _, word := range tt.dbWords {
				_, err := db.Exec(
					"INSERT INTO vocabulary (word, ignore) VALUES (?, ?)",
					word, 0,
				)
				if err != nil {
					t.Fatalf("failed to insert %q: %v", word, err)
				}
			}

			err = markWordsAsKnown(db, tt.inputWords)
			if err != nil {
				t.Fatalf("markWordsAsKnown() error = %v", err)
			}

			for i, expected := range tt.expectedKnown {
				word := tt.inputWords[i]

				if word.Known != expected {
					t.Errorf(
						"word[%d] %q: got Known=%t, want %t",
						i,
						word.DictionaryForm,
						word.Known,
						expected,
					)
				}
			}
		})
	}
}

func TestInsertNewWords(t *testing.T) {
	type entry struct {
		word   string
		ignore int
	}

	tests := []struct {
		name     string
		existing []entry
		words    []string
		ignore   bool
		expected []entry
	}{
		{
			name:     "empty words",
			words:    []string{},
			expected: []entry{},
		},
		{
			name:     "nil words",
			words:    nil,
			expected: []entry{},
		},
		{
			name:  "single word",
			words: []string{"猫"},
			expected: []entry{
				{"猫", 0},
			},
		},
		{
			name:  "multiple words",
			words: []string{"猫", "犬", "鳥"},
			expected: []entry{
				{"猫", 0},
				{"犬", 0},
				{"鳥", 0},
			},
		},
		{
			name:  "duplicate words",
			words: []string{"猫", "犬", "猫"},
			expected: []entry{
				{"猫", 0},
				{"犬", 0},
			},
		},
		{
			name:   "insert ignored words",
			words:  []string{"猫", "犬", "鳥"},
			ignore: true,
			expected: []entry{
				{"猫", 1},
				{"犬", 1},
				{"鳥", 1},
			},
		},
		{
			name: "insert into populated database",
			existing: []entry{
				{"猫", 0},
			},
			words: []string{"犬", "鳥"},
			expected: []entry{
				{"猫", 0},
				{"犬", 0},
				{"鳥", 0},
			},
		},
		{
			name: "word already exists",
			existing: []entry{
				{"猫", 0},
			},
			words: []string{"猫", "犬"},
			expected: []entry{
				{"猫", 0},
				{"犬", 0},
			},
		},
		{
			name: "preserve existing ignore flag",
			existing: []entry{
				{"猫", 1},
			},
			words:  []string{"猫", "犬"},
			ignore: false,
			expected: []entry{
				{"猫", 1},
				{"犬", 0},
			},
		},
		{
			name: "do not ignore existing known word",
			existing: []entry{
				{"猫", 0},
			},
			words:  []string{"猫", "犬"},
			ignore: true,
			expected: []entry{
				{"猫", 0},
				{"犬", 1},
			},
		},
		{
			name: "empty input preserves existing entries",
			existing: []entry{
				{"猫", 0},
				{"犬", 1},
			},
			words: []string{},
			expected: []entry{
				{"猫", 0},
				{"犬", 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := prepareTestDb(t)
			if err != nil {
				t.Fatalf("prepareTestDb() error = %v", err)
			}
			defer db.Close()

			for _, e := range tt.existing {
				_, err := db.Exec(
					"INSERT INTO vocabulary (word, ignore) VALUES (?, ?)",
					e.word, e.ignore,
				)
				if err != nil {
					t.Fatalf("failed to insert %q: %v", e.word, err)
				}
			}

			err = insertNewWords(db, tt.words, tt.ignore)
			if err != nil {
				t.Fatalf("insertNewWords() error = %v", err)
			}

			rows, err := db.Query(
				"SELECT word, ignore FROM vocabulary ORDER BY id",
			)
			if err != nil {
				t.Fatalf("query error = %v", err)
			}
			defer rows.Close()

			var actual []entry

			for rows.Next() {
				var e entry

				if err := rows.Scan(&e.word, &e.ignore); err != nil {
					t.Fatalf("scan error = %v", err)
				}

				actual = append(actual, e)
			}

			if err := rows.Err(); err != nil {
				t.Fatalf("rows error = %v", err)
			}

			if !slices.Equal(actual, tt.expected) {
				t.Errorf(
					"got %+v, want %+v",
					actual,
					tt.expected,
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

	if err := initializeDb(db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
