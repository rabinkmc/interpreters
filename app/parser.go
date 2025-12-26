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

func handleParse(file *os.File) {
	lexer := handleTokenize(file, false)
	parser := Parser{tokens: lexer.tokens}
	res := []string{}
	stack := []string{}
	group_count := 0
	for parser.idx < len(parser.tokens) {
		token := parser.tokens[parser.idx]
		switch {
		case token.id == "NUMBER" || token.id == "STRING":
			if group_count > 0 {
				stack = append(stack, token.content)
			} else {
				res = append(res, token.content)
			}
		case token.id == "FALSE" || token.id == "TRUE" || token.id == "NIL":
			if group_count > 0 {
				stack = append(stack, token.token)
			} else {
				res = append(res, token.token)
			}
		case token.id == "LEFT_PAREN":
			group_count++
			stack = append(stack, token.token)
		case token.id == "RIGHT_PAREN":
			tmp := []string{}
			for stack[len(stack)-1] != "(" {
				tmp = append(tmp, stack[len(stack)-1])
				stack = stack[:len(stack)-1]
			}
			// remove the last "(" character as well
			stack = stack[:len(stack)-1]
			// reverse the tmp
			for left, right := 0, len(tmp)-1; left < right; left, right = left+1, right-1 {
				tmp[left], tmp[right] = tmp[right], tmp[left]
			}
			group_count--

			if group_count > 0 {
				stack = append(stack, fmt.Sprintf("(group %s)", strings.Join(tmp, " ")))
			} else {
				res = append(res, fmt.Sprintf("(group %s)", strings.Join(tmp, " ")))
			}
		}
		parser.idx++
	}
	fmt.Println(len(res), res)
	fmt.Printf("%s\n", strings.Join(res, " "))
}
