package main

import (
	"github.com/ikawaha/kagome-dict/ipa"
    "github.com/ikawaha/kagome/v2/tokenizer"
)

type Tokenizer struct {
	tokenizer *tokenizer.Tokenizer
}

type Word struct {
	WordStr string
	Known bool
}

func initTokenizer() (*Tokenizer, error) {
	t, err := tokenizer.New(ipa.Dict())
	if err != nil {
		return nil, err
	}
	return &Tokenizer{ tokenizer: t }, nil
}

// TODO: handle unexpected strings
func (t *Tokenizer) tokenizeStr(str string) (map[string]*Word, error) {
	tkns := t.tokenizer.Tokenize(str)

	wordMap := make(map[string]*Word)
	for _, tkn := range tkns {
		wordMap[tkn.Surface] = &Word{WordStr: tkn.Surface, Known: false}
	}
	return wordMap, nil
}

