package main

import (
	"reflect"
	"testing"

	"github.com/ikawaha/kagome-dict/ipa"
	"github.com/ikawaha/kagome/v2/tokenizer"
)

func TestTokenizeStr(t *testing.T) {
	tkn, err := tokenizer.New(ipa.Dict())
	if err != nil {
		t.Fatal(err)
	}

	tok := &Tokenizer{tokenizer: tkn}

	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "single word",
			input: "猫",
			want:  []string{"BOS", "猫", "EOS"},
		},
		{
			name:  "simple sentence",
			input: "猫が好き",
			want:  []string{"BOS", "猫", "が", "好き", "EOS"},
		},
		{
			name:  "multiple words",
			input: "私の名前",
			want:  []string{"BOS", "私", "の", "名前", "EOS"},
		},
		{
			name:  "duplicate words",
			input: "猫と猫",
			want:  []string{"BOS", "猫", "と", "EOS"},
		},
		{
			name:  "sentence with punctuation",
			input: "猫が好き。",
			want:  []string{"BOS", "猫", "が", "好き", "。", "EOS"},
		},
		{
			name:  "empty string",
			input: "",
			want:  []string{"BOS", "EOS"},
		},
		{
			name:  "non Japanese word",
			input: "hello",
			want:  []string{"BOS", "hello", "EOS"},
		},
		{
			name:  "mixed Japanese and English",
			input: "猫とdog",
			want:  []string{"BOS", "猫", "と", "dog", "EOS"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tok.tokenizeStr(tt.input)
			if err != nil {
				t.Fatalf("tokenizeStr() returned error: %v", err)
			}

			want := make(map[string]*Word)
			for _, word := range tt.want {
				want[word] = &Word{
					WordStr: word,
					Known:   false,
				}
			}

			if !reflect.DeepEqual(got, want) {
				t.Errorf("tokenizeStr(%q) returned unexpected map",
					tt.input)

				for key, word := range want {
					if !reflect.DeepEqual(got[key], word) {
						t.Errorf("key %q: got %+v, want %+v",
							key, got[key], word)
					}
				}

				for key := range got {
					if _, exists := want[key]; !exists {
						t.Errorf("unexpected key %q", key)
					}
				}
			}
		})
	}
}
