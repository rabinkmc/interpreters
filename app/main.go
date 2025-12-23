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

func (lexer *Lexer) Peek() byte {
	if lexer.c+1 == len(lexer.line) {
		return '\n'
	}
	return lexer.line[lexer.c+1]
}
func (lexer *Lexer) Advance() {
	lexer.c++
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
		fmt.Fprintf(os.Stderr, "[line %d] Error: Unterminated string.\n", lexer.r+1)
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

	for lexer.c+1 < n && IsDigit(line[lexer.c+1]) {
		lexer.c++
		number.WriteByte(line[lexer.c])
	}
	// no . only digits
	if lexer.c+1 == n || line[lexer.c+1] != '.' {
		// build a NumberToken
		integ := number.String()
		number.WriteByte('.')
		number.WriteByte('0')

		content := number.String()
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
	for lexer.c+1 < n && IsDigit(line[lexer.c+1]) {
		lexer.c++
		number.WriteByte(line[lexer.c])
	}
	content := number.String()
	content = strings.TrimRight(content, "0")
	if content[len(content)-1] == '.' {
		content = content + "0"
	}

	token := Token{
		id:      "NUMBER",
		token:   fmt.Sprintf("%s", number.String()),
		content: content,
	}
	lexer.tokens = append(lexer.tokens, token)
	fmt.Printf("%s %s %s\n", token.id, token.token, token.content)
}

func (lexer *Lexer) HandleIdentifier() {
	var b strings.Builder
	b.WriteByte(lexer.line[lexer.c])
	for IsAlphaNumeric(lexer.Peek()) {
		b.WriteByte(lexer.Peek())
		lexer.Advance()
	}
	token_val := ReservedWords(b.String())
	if token_val != nil {
		lexer.tokens = append(lexer.tokens, *token_val)
		fmt.Printf("%s %s %s\n", token_val.id, token_val.token, token_val.content)
		return
	}
	token := Token{
		id:      "IDENTIFIER",
		token:   fmt.Sprintf("%s", b.String()),
		content: "null",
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
			case lexer.c+1 < n && lexer.line[lexer.c:lexer.c+2] == "//":
				lexer.c = n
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
			case IsAlpha(ch):
				lexer.HandleIdentifier()
			default:
				fmt.Fprintf(os.Stderr, "[line %d] Error: Unexpected character: %c\n", lexer.r+1, ch)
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
