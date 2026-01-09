package main

import (
	"fmt"
	"os"
)

type Resolver struct {
	evaluator *Evaluator
	scopes    []map[string]bool
}

func NewResolver(evaluator *Evaluator) *Resolver {
	return &Resolver{
		evaluator: evaluator,
	}
}

type ResolutionError struct {
	Line    int
	Message string
}

func (e *ResolutionError) Error() string {
	return fmt.Sprintf(
		"%s\n[Line %d]",
		e.Message, e.Line,
	)
}

func (r *Resolver) visitBinaryExpr(expr *BinaryExpr) any {
	expr.Left.accept(r)
	expr.Right.accept(r)
	return nil
}

func (r *Resolver) visitUnaryExpr(expr *UnaryExpr) any {
	expr.Expr.accept(r)
	return nil
}

func (r *Resolver) visitGroupExpr(expr *GroupExpr) any {
	expression := expr.Expr[0]
	expression.accept(r)
	return nil
}

func (r *Resolver) visitLiteralExpr(expr *LiteralExpr) any {
	return nil
}
func (r *Resolver) visitVariableExpr(expr *VariableExpr) any {
	if len(r.scopes) > 0 {
		scope := r.scopes[len(r.scopes)-1]
		if value, exists := scope[expr.name.lexeme]; exists && !value {
			{
				fmt.Fprintf(os.Stderr, "Can't read local variable in its own initializer.\n")
				os.Exit(65)
			}
		}
		r.resolveLocal(expr, expr.name)
	}
	return nil
}
func (r *Resolver) resolveLocal(expr Expr, name Token) {
	for i := len(r.scopes) - 1; i >= 0; i-- {
		if _, exists := r.scopes[i][name.lexeme]; exists {
			r.evaluator.Resolve(expr, len(r.scopes)-1-i)
			return
		}
	}
}

func (r *Resolver) visitAssignExpr(expr *AssignExpr) any {
	expr.value.accept(r)
	r.resolveLocal(expr, expr.name)
	return nil
}

func (r *Resolver) visitExpressionStmt(stmt *ExpressionStmt) {
	stmt.expr.accept(r)
}

func (r *Resolver) visitPrintStmt(stmt *PrintStmt) {
	stmt.expr.accept(r)
}

func (r *Resolver) visitDeclarationStmt(stmt *DeclarationStmt) {
	r.Declare(stmt.identifier)
	if stmt.expr != nil {
		stmt.expr.accept(r)
	}
	r.Define(stmt.identifier)
}

func (r *Resolver) Declare(name Token) {
	if len(r.scopes) == 0 {
		return
	}
	scope := r.scopes[len(r.scopes)-1]
	if _, exists := scope[name.lexeme]; exists {
		fmt.Fprintf(os.Stderr, "Already a variable with this name in this scope.\n")
		os.Exit(65)
	}
	scope[name.lexeme] = false

}
func (r *Resolver) Define(name Token) {
	if len(r.scopes) == 0 {
		return
	}
	scope := r.scopes[len(r.scopes)-1]
	scope[name.lexeme] = true

}

func (r *Resolver) BeginScope() {
	r.scopes = append(r.scopes, make(map[string]bool))
}

func (r *Resolver) EndScope() {
	r.scopes = r.scopes[:len(r.scopes)-1]
}

func (r *Resolver) visitBlockStmt(stmt *BlockStmt) {
	r.BeginScope()
	for _, stmt := range stmt.stmts {
		stmt.accept(r)
	}
	r.EndScope()
}

func (r *Resolver) visitLogicalExpr(expr *LogicalExpr) any {
	expr.left.accept(r)
	expr.right.accept(r)
	return nil
}

func (r *Resolver) visitIfStmt(stmt *IFStmt) {
	stmt.cond.accept(r)
	stmt.then_block.accept(r)
	if stmt.else_block != nil {
		stmt.else_block.accept(r)
	}
}

func (r *Resolver) visitWhileStmt(stmt *WhileStmt) {
	stmt.cond.accept(r)
	stmt.body.accept(r)
}

func (r *Resolver) visitCallExpr(expr *CallExpr) (result any) {
	expr.callee.accept(r)
	for _, argument := range expr.arguments {
		argument.accept(r)
	}
	return nil
}

func (r *Resolver) visitFuncStmt(stmt *FuncStmt) {
	r.Declare(stmt.name)
	r.Define(stmt.name)
	r.ResolveFunction(stmt)
}

func (r *Resolver) ResolveFunction(function *FuncStmt) {
	r.BeginScope()
	for _, param := range function.parameters {
		r.Declare(param)
		r.Define(param)
	}
	block, ok := function.body.(*BlockStmt)
	if !ok {
		panic("should be block")
	}
	for _, stmt := range block.stmts {
		stmt.accept(r)
	}
	r.EndScope()
}

func (r *Resolver) visitReturnStmt(stmt *ReturnStmt) {
	if stmt.expr != nil {
		stmt.expr.accept(r)
	}
}
