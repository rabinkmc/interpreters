package main

import (
	"fmt"
	"os"
	"strings"
)

type Parser struct {
	idx    int
	tokens []Token
}

func (p *Parser) Peek() Token {
	EMPTY_TOKEN := Token{}
	if p.idx+1 < len(p.tokens) {
		return p.tokens[p.idx+1]
	}
	return EMPTY_TOKEN
}

func (p *Parser) handleGroup() string {
	res := []string{}
	for {
		token := p.Peek()
		if p.idx >= len(p.tokens) {
			break
		}
		if token.id == "" || token.id == "RIGHT_PAREN" {
			p.idx++
			break
		}
		if token.content != "" {
			res = append(res, token.content)
		} else {
			res = append(res, token.token)
		}
		// advance
		p.idx++
	}
	return fmt.Sprintf("(group %s)", strings.Join(res, " "))
}

func handleParse(file *os.File) {
	lexer := handleTokenize(file, false)
	parser := Parser{tokens: lexer.tokens}
	res := []string{}
	for parser.idx < len(parser.tokens) {
		token := parser.tokens[parser.idx]
		switch {
		case token.id == "NUMBER" || token.id == "STRING":
			res = append(res, token.content)
		case token.id == "FALSE" || token.id == "TRUE" || token.id == "NIL":
			res = append(res, token.token)
		case token.id == "LEFT_PAREN":
			res = append(res, parser.handleGroup())
		}
		parser.idx++
	}
	fmt.Printf("%s\n", strings.Join(res, " "))
}
