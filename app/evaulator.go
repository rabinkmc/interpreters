package main

import (
	"log"
)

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
	if l, ok := left.(string); ok {
		if r, ok := right.(string); ok {
			switch expr.Operator {
			case PLUS:
				return l + r
			case "!=":
				return l != r
			case "==":
				return l == r
			default:
				log.Fatalf("Invalid operation")
				return "Invalid operation"
			}
		} else {
			switch expr.Operator {
			case "!=":
				return true
			case "==":
				return false
			}
			log.Fatalf("Both operands must be string")
			return "Both operands must be string"
		}
	}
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
			switch expr.Operator {
			case "!=":
				return true
			case "==":
				return false
			}
			log.Fatalf("Operands must be numbers")
		}
	}
	return -1
}

func (e *Evaluator) visitUnaryExpr(expr UnaryExpr) any {
	inner := e.Evaluate(expr.Expr)
	switch inner.(type) {
	case float64:
		switch expr.Operator {
		case "-":
			return -1 * inner.(float64)
		case "!":
			if inner.(float64) == 0 {
				return true
			}
			return false
		}
	case bool:
		switch expr.Operator {
		case "-":
			log.Fatalf("Invalid operation")
			return -1
		case "!":
			return !inner.(bool)
		}
	case nil:
		switch expr.Operator {
		case "-":
			log.Fatalf("Invalid operation")
			return -1
		case "!":
			return true
		}
	}
	return "shouldn't be here"
}

func (e *Evaluator) visitGroupExpr(expr GroupExpr) any {
	inner := e.Evaluate(expr.Expr[0])
	return inner
}

func (e *Evaluator) visitLiteralExpr(expr LiteralExpr) any {
	return expr.Value
}
