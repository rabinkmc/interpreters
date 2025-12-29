package main

import "fmt"

type Parser struct {
	current int
	tokens  []Token
}

func (p *Parser) Peek() Token {
	return p.tokens[p.current]
}

func (p *Parser) IsAtEnd() bool {
	return p.Peek().id == "EOF"
}

func (p *Parser) Check(token_type string) bool {
	if p.IsAtEnd() {
		return false
	}
	return p.Peek().id == token_type
}

func (p *Parser) Previous() Token {
	return p.tokens[p.current-1]
}

func (p *Parser) Advance() Token {
	if !(p.IsAtEnd()) {
		p.current++
	}
	return p.Previous()
}

func (p *Parser) Match(types ...string) bool {
	for _, typ := range types {
		if p.Check(typ) {
			p.Advance()
			return true
		}
	}
	return false
}

func (p *Parser) Expression() Expr {
	return p.Unary()
}

func (p *Parser) Equality() Expr {
	expr := p.Comparison()
	for p.Match("BANG_EQUAL", "EQUAL_EQUAL") {
		operator := p.Previous().token
		right := p.Comparison()
		expr = BinaryExpr{Left: expr, Operator: operator, Right: right}
	}
	return expr
}

func (p *Parser) Comparison() Expr {
	expr := p.Term()
	for p.Match("GREATER", "GREATER_EQUAL", "LESS", "LESS_EQUAL") {
		operator := p.Previous().token
		right := p.Term()
		expr = BinaryExpr{Left: expr, Operator: operator, Right: right}
	}
	return expr
}

func (p *Parser) Term() Expr {
	expr := p.Factor()
	for p.Match("MINUS", "PLUS") {
		operator := p.Previous().token
		right := p.Factor()
		expr = BinaryExpr{Left: expr, Operator: operator, Right: right}
	}
	return expr
}

func (p *Parser) Factor() Expr {
	expr := p.Unary()
	for p.Match("SLASH", "STAR") {
		operator := p.Previous().token
		right := p.Unary()
		expr = BinaryExpr{Left: expr, Operator: operator, Right: right}
	}
	return expr
}

func (p *Parser) Unary() Expr {
	if p.Match("BANG", "MINUS") {
		operator := p.Previous().token
		expr := p.Unary()
		return UnaryExpr{Expr: expr, Operator: operator}
	}
	return p.Primary()
}

func (p *Parser) Primary() Expr {
	if p.Match("FALSE") {
		return LiteralExpr{"false"}
	}
	if p.Match("TRUE") {
		return LiteralExpr{"true"}
	}
	if p.Match("NIL") {
		return LiteralExpr{"nil"}
	}
	if p.Match("NUMBER", "STRING") {
		return LiteralExpr{p.Previous().content}
	}
	if p.Match("LEFT_PAREN") {
		exprs := []Expr{}
		for !p.Check("RIGHT_PAREN") && !p.IsAtEnd() {
			exprs = append(exprs, p.Expression())
		}
		p.Consume("RIGHT_PAREN", "Err: right paren not found")
		return GroupExpr{Expr: exprs}
	}
	return LiteralExpr{"ERR"}
}

func (p *Parser) Consume(tokenType string, msg string) {
	if p.Check(tokenType) {
		p.Advance()
		return
	}
	panic(msg)
}

func (p *Parser) Parse() Expr {
	exprs := []Expr{}
	for !p.IsAtEnd() {
		exprs = append(exprs, p.Expression())
	}
	if len(exprs) == 1 {
		return exprs[0]
	}
	return GroupExpr{Expr: exprs}
}

func ParseTokens(tokens []Token) string {
	parser := Parser{tokens: tokens}
	fmt.Println(tokens)
	expr := parser.Parse()
	printer := Printer{}
	return printer.String(expr)
}
