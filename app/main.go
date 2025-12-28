package main

import (
	"fmt"
	"io"
	"os"
)

func handleParse(file io.Reader) string {
	lexer := handleTokenize(file, false)
	res := ParseTokens(lexer.tokens)
	return res
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: ./your_program.sh tokenize|parse <filename>")
		os.Exit(1)
	}

	filename := os.Args[2]
	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	command := os.Args[1]
	rc := 0
	switch command {
	case "tokenize":
		lexer := handleTokenize(file, true) // print tokens
		rc = lexer.rc
	case "parse":
		res := handleParse(file)
		fmt.Println(res)
	}
	os.Exit(rc)
}
