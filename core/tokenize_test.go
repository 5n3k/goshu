package main

import (
	"reflect"
	"testing"
)

func TestTokenizeStr(t *testing.T) {
	tok, err := initTokenizer()
	if err != nil {
		t.Fatalf("initTokenizer() error = %v", err)
	}

	tests := []struct {
		name  string
		input string
		want  []*Word
	}{
		{
			name:  "single word",
			input: "猫",
			want: []*Word{
				{
					RawForm:        "猫",
					DictionaryForm: "猫",
					WordType:       "名詞",
					WordSubType:    "一般",
				},
			},
		},
		{
			name:  "simple sentence",
			input: "猫が好き",
			want: []*Word{
				{
					RawForm:        "猫",
					DictionaryForm: "猫",
					WordType:       "名詞",
					WordSubType:    "一般",
				},
				{
					RawForm:        "好き",
					DictionaryForm: "好き",
					WordType:       "名詞",
					WordSubType:    "形容動詞語幹",
				},
			},
		},
		{
			name:  "multiple words",
			input: "私の名前",
			want: []*Word{
				{
					RawForm:        "私",
					DictionaryForm: "私",
					WordType:       "名詞",
					WordSubType:    "代名詞",
				},
				{
					RawForm:        "名前",
					DictionaryForm: "名前",
					WordType:       "名詞",
					WordSubType:    "一般",
				},
			},
		},
		{
			name:  "duplicate words are preserved",
			input: "猫と猫",
			want: []*Word{
				{
					RawForm:        "猫",
					DictionaryForm: "猫",
					WordType:       "名詞",
					WordSubType:    "一般",
				},
				{
					RawForm:        "猫",
					DictionaryForm: "猫",
					WordType:       "名詞",
					WordSubType:    "一般",
				},
			},
		},
		{
			name:  "sentence with punctuation",
			input: "猫が好き。",
			want: []*Word{
				{
					RawForm:        "猫",
					DictionaryForm: "猫",
					WordType:       "名詞",
					WordSubType:    "一般",
				},
				{
					RawForm:        "好き",
					DictionaryForm: "好き",
					WordType:       "名詞",
					WordSubType:    "形容動詞語幹",
				},
			},
		},
		{
			name:  "conjugated verb",
			input: "食べた",
			want: []*Word{
				{
					RawForm:        "食べ",
					DictionaryForm: "食べる",
					WordType:       "動詞",
					WordSubType:    "自立",
				},
			},
		},
		{
			name:  "conjugated adjective",
			input: "美しかった",
			want: []*Word{
				{
					RawForm:        "美しかっ",
					DictionaryForm: "美しい",
					WordType:       "形容詞",
					WordSubType:    "自立",
				},
			},
		},
		{
			name:  "sentence with conjugated verb",
			input: "本を読んだ。",
			want: []*Word{
				{
					RawForm:        "本",
					DictionaryForm: "本",
					WordType:       "名詞",
					WordSubType:    "一般",
				},
				{
					RawForm:        "読ん",
					DictionaryForm: "読む",
					WordType:       "動詞",
					WordSubType:    "自立",
				},
			},
		},
		{
			name:  "empty string",
			input: "",
			want:  []*Word{},
		},
		{
			name:  "only punctuation",
			input: "！？。",
			want:  []*Word{},
		},
		{
			name:  "numeric tokens",
			input: "123",
			want:  []*Word{},
		},
		{
			name:  "whitespace",
			input: "   ",
			want:  []*Word{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tok.tokenizeStr(tt.input)
			if err != nil {
				t.Fatalf("tokenizeStr() error = %v", err)
			}

			if len(got) != len(tt.want) {
				t.Errorf(
					"tokenizeStr(%q): got %d words, want %d",
					tt.input, len(got), len(tt.want),
				)

				for i, word := range got {
					t.Logf("got[%d] = %+v", i, word)
				}
				return
			}

			for i := range tt.want {
				if !reflect.DeepEqual(got[i], tt.want[i]) {
					t.Errorf(
						"word[%d]:\n got: %+v\nwant: %+v",
						i, got[i], tt.want[i],
					)
				}
			}
		})
	}
}

func TestPOSToWordType(t *testing.T) {
	tests := []struct {
		name        string
		pos         []string
		wantType    string
		wantSubType string
	}{
		{
			name:        "noun",
			pos:         []string{"名詞", "一般", "*", "*"},
			wantType:    "名詞",
			wantSubType: "一般",
		},
		{
			name:        "verb",
			pos:         []string{"動詞", "自立", "*", "*"},
			wantType:    "動詞",
			wantSubType: "自立",
		},
		{
			name:        "dependent verb",
			pos:         []string{"動詞", "非自立", "*", "*"},
			wantType:    "動詞",
			wantSubType: "非自立",
		},
		{
			name:        "particle",
			pos:         []string{"助詞", "格助詞", "一般", "*"},
			wantType:    "助詞",
			wantSubType: "格助詞",
		},
		{
			name:        "exactly two components",
			pos:         []string{"名詞", "固有名詞"},
			wantType:    "名詞",
			wantSubType: "固有名詞",
		},
		{
			name:        "single component",
			pos:         []string{"名詞"},
			wantType:    "名詞",
			wantSubType: "",
		},
		{
			name: "empty POS",
			pos:  []string{},
		},
		{
			name: "nil POS",
			pos:  nil,
		},
		{
			name:        "unspecified subtype",
			pos:         []string{"副詞", "*"},
			wantType:    "副詞",
			wantSubType: "*",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotType, gotSubType := POSToWordType(tt.pos)

			if gotType != tt.wantType ||
				gotSubType != tt.wantSubType {
				t.Errorf(
					"POSToWordType(%v) = (%q, %q), want (%q, %q)",
					tt.pos,
					gotType,
					gotSubType,
					tt.wantType,
					tt.wantSubType,
				)
			}
		})
	}
}

func TestShouldIgnoreWordType(t *testing.T) {
	tests := []struct {
		name        string
		wordType    string
		wordSubType string
		want        bool
	}{
		// Supported word types
		{
			name:        "general noun",
			wordType:    "名詞",
			wordSubType: "一般",
			want:        false,
		},
		{
			name:        "proper noun",
			wordType:    "名詞",
			wordSubType: "固有名詞",
			want:        false,
		},
		{
			name:        "pronoun",
			wordType:    "名詞",
			wordSubType: "代名詞",
			want:        false,
		},
		{
			name:        "independent verb",
			wordType:    "動詞",
			wordSubType: "自立",
			want:        false,
		},
		{
			name:        "independent adjective",
			wordType:    "形容詞",
			wordSubType: "自立",
			want:        false,
		},
		{
			name:        "adverb",
			wordType:    "副詞",
			wordSubType: "一般",
			want:        false,
		},
		{
			name:        "adnominal adjective",
			wordType:    "連体詞",
			wordSubType: "*",
			want:        false,
		},
		{
			name:        "conjunction",
			wordType:    "接続詞",
			wordSubType: "*",
			want:        false,
		},
		{
			name:        "interjection",
			wordType:    "感動詞",
			wordSubType: "*",
			want:        false,
		},

		// Excluded word subtypes
		{
			name:        "dependent noun",
			wordType:    "名詞",
			wordSubType: "非自立",
			want:        true,
		},
		{
			name:        "dependent verb",
			wordType:    "動詞",
			wordSubType: "非自立",
			want:        true,
		},
		{
			name:        "dependent adjective",
			wordType:    "形容詞",
			wordSubType: "非自立",
			want:        true,
		},
		{
			name:        "noun suffix",
			wordType:    "名詞",
			wordSubType: "接尾",
			want:        true,
		},
		{
			name:        "verb suffix",
			wordType:    "動詞",
			wordSubType: "接尾",
			want:        true,
		},
		{
			name:        "number",
			wordType:    "名詞",
			wordSubType: "数",
			want:        true,
		},

		// Excluded word types
		{
			name:        "particle",
			wordType:    "助詞",
			wordSubType: "格助詞",
			want:        true,
		},
		{
			name:        "auxiliary verb",
			wordType:    "助動詞",
			wordSubType: "*",
			want:        true,
		},
		{
			name:        "punctuation",
			wordType:    "記号",
			wordSubType: "句点",
			want:        true,
		},
		{
			name:        "prefix",
			wordType:    "接頭詞",
			wordSubType: "名詞接続",
			want:        true,
		},
		{
			name:        "BOS or EOS",
			wordType:    "BOS/EOS",
			wordSubType: "*",
			want:        true,
		},
		{
			name:     "unknown word type",
			wordType: "unknown",
			want:     true,
		},
		{
			name: "empty POS",
			want: true,
		},
		{
			name:     "valid type with empty subtype",
			wordType: "名詞",
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := shouldIgnoreWordType(
				tt.wordType,
				tt.wordSubType,
			)

			if got != tt.want {
				t.Errorf(
					"shouldIgnoreWordType(%q, %q) = %t, want %t",
					tt.wordType,
					tt.wordSubType,
					got,
					tt.want,
				)
			}
		})
	}
}
