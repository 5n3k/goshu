package main

import (
	"github.com/ikawaha/kagome-dict/ipa"
    "github.com/ikawaha/kagome/v2/tokenizer"
)

type Tokenizer struct {
	tokenizer *tokenizer.Tokenizer
}

type Word struct {
	RawForm 	   string
	DictionaryForm string
	WordType 	   string
	WordSubType    string
	Known          bool
}

func initTokenizer() (*Tokenizer, error) {
	t, err := tokenizer.New(ipa.Dict())
	if err != nil {
		return nil, err
	}
	return &Tokenizer{ tokenizer: t }, nil
}

func POSToWordType(pos []string) (string, string) {
	if len(pos) == 0 {
		return "", ""
	}

	wordType := pos[0]
	if len(pos) <= 1 {
		return wordType, ""
	}

	return wordType, pos[1]
}

func shouldIgnoreWordType(wordType string, wordSubType string) bool {
	switch (wordSubType) {
		case "非自立", "接尾", "数":
			return true
	}

	switch (wordType) {
	 	case "名詞", "動詞", "形容詞", "副詞", "連体詞", "接続詞", "感動詞":
		 	return false
	 	default:
			return true
	}
}

// TODO: handle unexpected strings
func (t *Tokenizer) tokenizeStr(str string) ([]*Word, error) {
	tkns := t.tokenizer.Tokenize(str)

	words := make([]*Word, 0)
	for _, tkn := range tkns {
		wordType, wordSubType := POSToWordType(tkn.POS())
		if shouldIgnoreWordType(wordType, wordSubType) {
			continue
		}

		baseForm, ok := tkn.BaseForm()
		if !ok || baseForm == "" || baseForm == "*" {
			// maybe change this later if we need them
			continue
		}

		words = append(words, &Word{
			RawForm: tkn.Surface, 
			DictionaryForm: baseForm, 
			WordType: wordType, 
			WordSubType: wordSubType, 
			Known: false,
		})
	}
	return words, nil
}

