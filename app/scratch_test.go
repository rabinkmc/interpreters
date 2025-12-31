package main

import (
	"fmt"
	"testing"
)

func TestExpr(t *testing.T) {
	a := Token{NUMBER, "123.0", 123.0, 1}
	b := Token{NUMBER, "45.67", 45.67, 1}
	binary := BinaryExpr{
		Left:     UnaryExpr{Expr: LiteralExpr{a.literal, a}, Operator: "-"},
		Right:    GroupExpr{Expr: []Expr{LiteralExpr{b.literal, b}}},
		Operator: "*",
	}
	printer := AstPrinter{}
	fmt.Println(printer.String(binary))

}
