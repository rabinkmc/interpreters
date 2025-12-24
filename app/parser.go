package main

import (
	"fmt"
	"os"
)

func handleParse(file *os.File) {
	lexer := handleTokenize(file, false)
	for _, token := range lexer.tokens {
		if token.content == "null" {
			fmt.Printf("%s", token.id)
		}
	}

}
