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
	token   string
	id      string
	content string
}

type Lexer struct {
	tokens        []Token
	line_number   int
	column_number int
}

func NewLexer() *Lexer {
	return &Lexer{}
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
	return &Token{token: val, id: mapper[val]}, nil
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
		var b strings.Builder
		for i := 0; i < n; i++ {
			whitespace := line[i] == ' ' || line[i] == '\n' || line[i] == '\r' || line[i] == '\t'
			if whitespace {
				continue
			}
			if line[i] == '/' {
				if i+1 < n && line[i+1] == '/' {
					break
				}
			}

			if line[i] == '"' {
				i++
				for i < n && line[i] != '"' {
					b.WriteByte(line[i])
					i++
				}
				if i < n && line[i] == '"' {
					val := b.String()
					token := Token{id: "STRING", token: fmt.Sprintf(`"%s"`, val), content: val}
					tokens = append(tokens, token)
					fmt.Printf("%s %s %s\n", token.id, token.token, token.content)
				} else {
					fmt.Fprintf(os.Stderr, "[line %d] Error: Unterminated string.\n", line_number)
					rc = 65
				}
				i++
				b.Reset()
				continue
			}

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
			content := token.content
			if token.content == "" {
				content = "null"

			}
			fmt.Printf("%s %s %s\n", token.id, token.token, content)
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
