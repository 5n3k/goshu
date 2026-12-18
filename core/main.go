package main

import (
	"fmt"

	"github.com/ikawaha/kagome-dict/ipa"
    "github.com/ikawaha/kagome/v2/tokenizer"
)

func main() {
	t, err := tokenizer.New(ipa.Dict())
	if err != nil {
		panic(err)
	}

	tkns := t.Tokenize("これは例文です。")

	for _, tkn := range tkns {
		fmt.Println(tkn)
	}
}

