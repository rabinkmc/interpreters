package main

import (
	"strings"
)

type Expr interface {
	accept(Visitor) any
}

type BinaryExpr struct {
	Left     Expr
	Right    Expr
	Operator string
}

type UnaryExpr struct {
	Expr     Expr
	Operator string
}

type GroupExpr struct {
	Expr []Expr
}

type LiteralExpr struct {
	Value string
}

func (expr LiteralExpr) accept(visitor Visitor) any {
	return visitor.visitLiteralExpr(expr)
}

func (expr BinaryExpr) accept(visitor Visitor) any {
	return visitor.visitBinaryExpr(expr)
}

func (expr UnaryExpr) accept(visitor Visitor) any {
	return visitor.visitUnaryExpr(expr)
}

func (expr GroupExpr) accept(visitor Visitor) any {
	return visitor.visitGroupExpr(expr)
}

type Visitor interface {
	visitBinaryExpr(BinaryExpr) string
	visitGroupExpr(GroupExpr) string
	visitUnaryExpr(UnaryExpr) string
	visitLiteralExpr(LiteralExpr) string
}

type Printer struct{}

func (p *Printer) String(expr Expr) string {
	return expr.accept(p).(string)
}

func (p *Printer) visitBinaryExpr(expr BinaryExpr) string {
	return p.parenthesize(expr.Operator, expr.Left, expr.Right)
}

func (p *Printer) visitUnaryExpr(expr UnaryExpr) string {
	return p.parenthesize(expr.Operator, expr.Expr)
}

func (p *Printer) visitGroupExpr(expr GroupExpr) string {
	return p.parenthesize("group", expr.Expr...)
}

func (p *Printer) visitLiteralExpr(expr LiteralExpr) string {
	return expr.Value
}

func (p *Printer) parenthesize(name string, exprs ...Expr) string {
	var b strings.Builder
	b.WriteString("(")
	b.WriteString(name)
	for _, expr := range exprs {
		b.WriteString(" ")
		res := expr.accept(p).(string)
		b.WriteString(res)
	}
	b.WriteString(")")
	return b.String()
}
