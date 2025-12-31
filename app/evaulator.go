package main

import (
	"fmt"
	"io"
	"os"
)

type Evaluator struct{}

type SematicError struct {
	Line    int
	Message string
}

func (e *SematicError) Error() string {
	return fmt.Sprintf(
		"%s\n[Line %d]",
		e.Message, e.Line,
	)
}

const (
	PLUS  = "+"
	MINUS = "-"
)

func (e *Evaluator) visitBinaryExpr(expr BinaryExpr) any {
	left := expr.Left.accept(e)
	right := expr.Right.accept(e)
	err := &SematicError{
		Line:    1,
		Message: "Operands must be numbers.",
	}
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
				return err
			}
		} else {
			switch expr.Operator {
			case "!=":
				return true
			case "==":
				return false
			}
			return err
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
			return err
		}
	}
	if l, ok := left.(bool); ok {
		if r, ok := right.(bool); ok {
			switch expr.Operator {
			case "!=":
				return l != r
			case "==":
				return l == r
			}
			return err
		}
	}
	return err
}

func (e *Evaluator) visitUnaryExpr(expr UnaryExpr) any {
	inner := expr.Expr.accept(e)
	err := &SematicError{
		Line:    1,
		Message: "Operand must be a number.",
	}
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
			return err
		case "!":
			return !inner.(bool)
		}
	case nil:
		switch expr.Operator {
		case "-":
			return err
		case "!":
			return true
		}
	}
	return err
}

func (e *Evaluator) visitGroupExpr(expr GroupExpr) any {
	inner := expr.Expr[0].accept(e)
	return inner
}

func (e *Evaluator) visitLiteralExpr(expr LiteralExpr) any {
	return expr.Value
}

func (p *Evaluator) visitExpressionStmt(stmt ExpressionStmt) {
	value := stmt.expr.accept(p)
	if COMMAND == "evaluate" {
		PrintValue(value)
	}
}

func (p *Evaluator) visitPrintStmt(stmt PrintStmt) {
	value := stmt.expr.accept(p)
	PrintValue(value)
}

func handleEvaluate(file io.Reader) {
	lexer := handleTokenize(file, false)
	if lexer.rc != 0 {
		os.Exit(65)
	}
	stmts, err := BuildSyntaxTree(lexer.tokens)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(65)
	}
	evaluator := &Evaluator{}
	for _, stmt := range stmts {
		stmt.accept(evaluator)
	}
}
