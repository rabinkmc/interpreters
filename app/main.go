package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

type Token struct {
	val string
	id  string
}

func NewToken(val string) (*Token, error) {
	mapper := map[string]string{
		"(":  "LEFT_PAREN",
		")":  "RIGHT_PAREN",
		"{":  "LEFT_BRACE",
		"}":  "RIGHT_BRACE",
		",":  "COMMA",
		".":  "DOT",
		"-":  "MINUS",
		"+":  "PLUS",
		";":  "SEMICOLON",
		"/":  "SLASH",
		"*":  "STAR",
		"=":  "EQUAL",
		"==": "EQUAL_EQUAL",
		"!":  "BANG",
		"!=": "BANG_EQUAL",
		"<":  "LESS",
		">":  "GREATER",
		"<=": "LESS_EQUAL",
		">=": "GREATER_EQUAL",
	}
	if _, exists := mapper[val]; !exists {
		return nil, fmt.Errorf("Unexpected character: %s", val)
	}
	return &Token{val: val, id: mapper[val]}, nil
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: ./your_program.sh tokenize <filename>")
		os.Exit(1)
	}

	command := os.Args[1]

	if command != "tokenize" {
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		os.Exit(1)
	}

	filename := os.Args[2]

	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	tokens := []Token{}
	line_number := 1
	rc := 0
	for {
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			log.Fatal(err)
		}
		n := len(line)
		for i := 0; i < n; i++ {
			if line[i] == '\n' {
				continue
			}
			if line[i] == '\r' {
				continue
			}
			if line[i] == '\t' {
				continue
			}
			if line[i] == '/' {
				if i+1 < n && line[i+1] == '/' {
					break
				}
			}
			var b strings.Builder
			b.WriteByte(line[i])

			if line[i] == '=' || line[i] == '!' || line[i] == '<' || line[i] == '>' {
				if i+1 < n && line[i+1] == '=' {
					b.WriteByte(line[i+1])
					i++
				}
			}
			token, err := NewToken(b.String())
			if err != nil {
				fmt.Fprintf(os.Stderr, "[line %d] Error: %v\n", line_number, err)
				rc = 65
				continue
			}
			tokens = append(tokens, *token)
			fmt.Printf("%s %s null\n", token.id, token.val)
			b.Reset()
		}
		if err == io.EOF {
			fmt.Printf("EOF  null\n")
			break
		}
		line_number++
	}
	os.Exit(rc)
}
