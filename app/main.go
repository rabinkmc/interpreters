package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

type Token struct {
	val byte   // literal value (
	id  string // eg: LEFT PAREN
}

func NewToken(val byte) (*Token, error) {
	mapper := map[byte]string{
		'(': "LEFT_PAREN",
		')': "RIGHT_PAREN",
		'{': "LEFT_BRACE",
		'}': "RIGHT_BRACE",
		',': "COMMA",
		'.': "DOT",
		'-': "MINUS",
		'+': "PLUS",
		';': "SEMICOLON",
		'/': "SLASH",
		'*': "STAR",
	}
	if _, exists := mapper[val]; !exists {
		return nil, fmt.Errorf("Unexpected character: %c", val)
	}
	return &Token{val: val, id: mapper[val]}, nil

}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")

	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: ./your_program.sh tokenize <filename>")
		os.Exit(1)
	}

	command := os.Args[1]

	if command != "tokenize" {
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		os.Exit(1)
	}

	// TODO: Uncomment the code below to pass the first stage
	//
	filename := os.Args[2]

	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	line := []Token{}
	line_number := 0
	rc := 0
	for {
		ch, err := reader.ReadByte()
		if err == io.EOF {
			fmt.Printf("EOF  null\n")
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		if ch == '\n' {
			line_number++
			continue
		}
		token, err := NewToken(ch)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[line %d] Error: %v\n", line_number, err)
			rc = 65
			continue
		}
		line = append(line, *token)
		fmt.Printf("%s %c null\n", token.id, token.val)
	}
	os.Exit(rc)
}
