package main

import (
	"fmt"
	"os"
)

type Evaluator struct {
	globals map[string]any
}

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

func (e *Evaluator) visitBinaryExpr(expr BinaryExpr) any {
	left := expr.Left.accept(e)
	switch left.(type) {
	case *SematicError:
		return left
	}
	right := expr.Right.accept(e)
	switch right.(type) {
	case *SematicError:
		return right
	}
	err := &SematicError{
		Line:    expr.Operator.line,
		Message: "Operands must be numbers.",
	}
	if l, ok := left.(string); ok {
		if r, ok := right.(string); ok {
			switch expr.Operator.lexeme {
			case "+":
				return l + r
			case "!=":
				return l != r
			case "==":
				return l == r
			default:
				return err
			}
		} else {
			switch expr.Operator.lexeme {
			case "!=":
				return true
			case "==":
				return false
			case "+":
				return &SematicError{
					Line:    expr.Operator.line,
					Message: "Operands must be two numbers or two strings.",
				}
			}
			return err
		}
	}
	if l, ok := left.(float64); ok {
		if r, ok := right.(float64); ok {
			switch expr.Operator.lexeme {
			case "+":
				return l + r
			case "-":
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
			switch expr.Operator.lexeme {
			case "!=":
				return true
			case "==":
				return false
			case "+":
				return &SematicError{
					Line:    expr.Operator.line,
					Message: "Operands must be two numbers or two strings.",
				}
			}
			return err
		}
	}
	if l, ok := left.(bool); ok {
		if r, ok := right.(bool); ok {
			switch expr.Operator.lexeme {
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
		Line:    expr.Operator.line,
		Message: "Operand must be a number.",
	}
	switch inner.(type) {
	case *SematicError:
		return inner
	case float64:
		switch expr.Operator.lexeme {
		case "-":
			return -1 * inner.(float64)
		case "!":
			if inner.(float64) == 0 {
				return true
			}
			return false
		}
	case bool:
		switch expr.Operator.lexeme {
		case "-":
			return err
		case "!":
			return !inner.(bool)
		}
	case nil:
		switch expr.Operator.lexeme {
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
	return expr.token.literal
}
func (e *Evaluator) visitVariableExpr(expr VariableExpr) any {
	value, exists := e.globals[expr.name.lexeme]
	if !exists {
		return &SematicError{
			Line:    expr.name.line,
			Message: fmt.Sprintf("Undefined variable '%s'.", expr.name.lexeme),
		}
	}
	return value
}

func (e *Evaluator) visitAssignExpr(expr AssignExpr) any {
	inner := expr.value.accept(e)
	_, exists := e.globals[expr.name.lexeme]
	if !exists {
		return &SematicError{
			Line:    expr.name.line,
			Message: fmt.Sprintf("Undefined variable '%s'.", expr.name.lexeme),
		}
	}
	e.globals[expr.name.lexeme] = inner
	return inner
}

func (p *Evaluator) visitExpressionStmt(stmt ExpressionStmt) {
	value := stmt.expr.accept(p)
	switch value.(type) {
	case *SematicError:
		fmt.Fprintf(os.Stderr, "%v\n", value.(*SematicError))
		os.Exit(70)
	}
	if COMMAND == "evaluate" {
		PrintValue(value)
	}
}

func (p *Evaluator) visitPrintStmt(stmt PrintStmt) {
	value := stmt.expr.accept(p)
	switch value.(type) {
	case *SematicError:
		fmt.Fprintf(os.Stderr, "%v\n", value.(*SematicError))
		os.Exit(70)
	}
	PrintValue(value)
}

func (p *Evaluator) visitDeclarationStmt(stmt DeclarationStmt) {
	identifier := stmt.identifier
	value := stmt.expr.accept(p)
	switch value.(type) {
	case *SematicError:
		fmt.Fprintf(os.Stderr, "%v\n", value.(*SematicError))
		os.Exit(70)
	}
	p.globals[identifier] = value
}

func (p *Evaluator) visitBlockStmt(stmt BlockStmt) {
	for _, stmt := range stmt.stmts {
		previous := p.globals
		p.globals = make(map[string]any)
		stmt.accept(p)
		p.globals = previous
	}
}

func handleEvaluate(source string) {
	lexer := NewLexer(source)
	tokens := lexer.ScanTokens()
	if lexer.rc != 0 {
		os.Exit(65)
	}
	stmts, err := BuildSyntaxTree(tokens)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(65)
	}
	evaluator := &Evaluator{globals: make(map[string]any)}
	for _, stmt := range stmts {
		stmt.accept(evaluator)
	}
}
