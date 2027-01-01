package main

import (
	"fmt"
)

func printWords(words []*Word) {
	for _, w := range words {
		fmt.Printf("%s ", w.DictionaryForm)
	}
	fmt.Printf("\n")
}
