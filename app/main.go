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
	tokens []Token
	r      int // line number
	c      int // column number
	reader *bufio.Reader
	line   string
	rc     int
}

func NewLexer(reader *bufio.Reader) *Lexer {
	return &Lexer{reader: reader}
}

func (lexer *Lexer) HandleSingleToken(val byte) {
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
	token := Token{token: string(val), id: mapper[val]}
	lexer.tokens = append(lexer.tokens, token)

	fmt.Printf("%s %s null\n", token.id, token.token)
}
func (lexer *Lexer) PeekMatch(next byte) bool {
	line := lexer.line
	i := lexer.c
	return i+1 < len(line) && line[i+1] == next
}

func (lexer *Lexer) HandleEqualToken() {
	if lexer.PeekMatch('=') {
		lexer.c++
		token := Token{token: "==", id: "EQUAL_EQUAL"}
		fmt.Printf("%s %s null\n", token.id, token.token)
		return
	}
	token := Token{token: "=", id: "EQUAL"}
	fmt.Printf("%s %s null\n", token.id, token.token)
}

func (lexer *Lexer) HandleLessToken() {
	if lexer.PeekMatch('=') {
		lexer.c++
		token := Token{token: "<=", id: "LESS_EQUAL"}
		fmt.Printf("%s %s null\n", token.id, token.token)
		return
	}
	token := Token{token: "<", id: "LESS"}
	fmt.Printf("%s %s null\n", token.id, token.token)
}

func (lexer *Lexer) HandleGreaterToken() {
	if lexer.PeekMatch('=') {
		lexer.c++
		token := Token{token: ">=", id: "GREATER_EQUAL"}
		fmt.Printf("%s %s null\n", token.id, token.token)
		return
	}
	token := Token{token: ">", id: "GREATER"}
	fmt.Printf("%s %s null\n", token.id, token.token)
}

func (lexer *Lexer) HandleBangToken() {
	if lexer.PeekMatch('=') {
		lexer.c++
		token := Token{token: "!=", id: "BANG_EQUAL"}
		fmt.Printf("%s %s null\n", token.id, token.token)
		return
	}
	token := Token{token: "!", id: "BANG"}
	fmt.Printf("%s %s null\n", token.id, token.token)
}

func (lexer *Lexer) HandleQuoteToken() {
	var b strings.Builder
	line := lexer.line
	n := len(line)
	lexer.c++
	for lexer.c < n && line[lexer.c] != '"' {
		b.WriteByte(line[lexer.c])
		lexer.c++
	}
	if lexer.c == n {
		fmt.Fprintf(os.Stderr, "[line %d] Error: Unterminated string.\n", lexer.r)
		lexer.rc = 65
		return
	}

	val := b.String()
	token := Token{id: "STRING", token: fmt.Sprintf(`"%s"`, val), content: val}
	lexer.tokens = append(lexer.tokens, token)
	fmt.Printf("%s %s %s\n", token.id, token.token, token.content)
}

func (lexer *Lexer) NewNumberToken(number string) {
	token := Token{id: "NUMBER", token: fmt.Sprintf("%s", number), content: number}
	lexer.tokens = append(lexer.tokens, token)
	fmt.Printf("%s %s %s\n", token.id, token.token, token.content)
}

func (lexer *Lexer) HandleDigitToken() {
	// case 1 there is no .
	// case 2 there is a dot at the end
	line := lexer.line
	n := len(line)
	var number strings.Builder
	number.WriteByte(line[lexer.c])

	all_zeros := true
	for lexer.c+1 < n && IsDigit(line[lexer.c+1]) {
		lexer.c++
		if line[lexer.c] != '0' {
			all_zeros = false
		}
		number.WriteByte(line[lexer.c])
	}
	// no . only digits
	if lexer.c+1 == n || line[lexer.c+1] != '.' {
		// build a NumberToken
		integ := number.String()
		number.WriteByte('.')
		number.WriteByte('0')

		content := number.String()
		if all_zeros {
			content = "0.0"
		}
		token := Token{
			id:      "NUMBER",
			token:   fmt.Sprintf("%s", integ),
			content: content,
		}
		lexer.tokens = append(lexer.tokens, token)
		fmt.Printf("%s %s %s\n", token.id, token.token, token.content)
		return
	}
	lexer.c++
	// now the token is .
	if lexer.c+1 < n && !IsDigit(line[lexer.c+1]) {
		lexer.c--
		integ := number.String()
		number.WriteByte('.')
		number.WriteByte('0')
		token := Token{
			id:      "NUMBER",
			token:   fmt.Sprintf("%s", integ),
			content: number.String(),
		}
		lexer.tokens = append(lexer.tokens, token)
		fmt.Printf("%s %s %s\n", token.id, token.token, token.content)
		return
	}
	number.WriteByte(line[lexer.c]) // should be .
	all_zeros = true
	for lexer.c+1 < n && IsDigit(line[lexer.c+1]) {
		lexer.c++
		if line[lexer.c] != '0' {
			all_zeros = false
		}
		number.WriteByte(line[lexer.c])
	}
	content := number.String()
	if all_zeros {
		idx := strings.Index(content, ".")
		content = content[:idx] + ".0"
	}
	token := Token{
		id:      "NUMBER",
		token:   fmt.Sprintf("%s", number.String()),
		content: content,
	}
	lexer.tokens = append(lexer.tokens, token)
	fmt.Printf("%s %s %s\n", token.id, token.token, token.content)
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
	line_number := 1
	lexer := NewLexer(reader)
	for {
		lexer.line, err = reader.ReadString('\n')
		if err != nil && err != io.EOF {
			log.Fatal(err)
		}
		n := len(lexer.line)
		lexer.c = 0
		for lexer.c < n {
			ch := lexer.line[lexer.c]
			switch {
			case IsWhiteSpace(ch):
			case IsSingleToken(ch):
				lexer.HandleSingleToken(ch)
			case ch == '=':
				lexer.HandleEqualToken()
			case ch == '!':
				lexer.HandleBangToken()
			case ch == '<':
				lexer.HandleLessToken()
			case ch == '>':
				lexer.HandleGreaterToken()
			case ch == '"':
				lexer.HandleQuoteToken()
			case IsDigit(ch):
				lexer.HandleDigitToken()
			default:
				fmt.Fprintf(os.Stderr, "[line %d] Error: %v\n", line_number, err)
				lexer.rc = 65
			}
			lexer.c++
		}
		if err == io.EOF {
			fmt.Printf("EOF  null\n")
			break
		}
		lexer.r++
	}
	os.Exit(lexer.rc)
}
