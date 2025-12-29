package main

import "log"

type Evaluator struct{}

func (e *Evaluator) Evaluate(expr Expr) any {
	return expr.accept(e)
}

const (
	PLUS  = "+"
	MINUS = "-"
)

func (e *Evaluator) visitBinaryExpr(expr BinaryExpr) any {
	left := e.Evaluate(expr.Left)
	right := e.Evaluate(expr.Right)
	if l, ok := left.(float64); ok {
		if r, ok := right.(float64); ok {
			switch expr.Operator {
			case PLUS:
				return l + r
			case MINUS:
				return l - r
			case "*":
				return l * r
			case "/":
				return l / r
			case ">":
				return l > r
			case "<":
				return l < r
			case "<=":
				return l <= r
			case ">=":
				return l >= r
			case "==":
				return l == r
			case "!=":
				return l != r
			}
		} else {
			log.Fatalf("Operands must be numbers")
		}
	}
	return -1
}

func (e *Evaluator) visitUnaryExpr(expr UnaryExpr) any {
	return ""
}

func (e *Evaluator) visitGroupExpr(expr GroupExpr) any {
	inner := e.Evaluate(expr.Expr[0])
	return inner
}

func (e *Evaluator) visitLiteralExpr(expr LiteralExpr) any {
	return expr.Value
}
