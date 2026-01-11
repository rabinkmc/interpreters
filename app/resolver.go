package main

import (
	"fmt"
	"os"
)

type FunctionType int
type ClassType int

const (
	NONE_FUNCTION FunctionType = iota
	IS_FUNCTION
	METHOD_FUNCTION
	INITIALIZER_FUNCTION
)

const (
	NONE_CLASS ClassType = iota
	IS_CLASS
	SUBCLASS
)

type Resolver struct {
	evaluator        *Evaluator
	scopes           []map[string]bool
	current_function FunctionType
	current_class    ClassType
}

func NewResolver(evaluator *Evaluator) *Resolver {
	return &Resolver{
		evaluator:        evaluator,
		current_function: NONE_FUNCTION,
		current_class:    NONE_CLASS,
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
	r.ResolveFunction(stmt, IS_FUNCTION)
}

func (r *Resolver) ResolveFunction(function *FuncStmt, function_type FunctionType) {
	enclosing_function := r.current_function
	r.current_function = function_type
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
	r.current_function = enclosing_function
}

func (r *Resolver) visitReturnStmt(stmt *ReturnStmt) {
	if r.current_function == NONE_FUNCTION {
		fmt.Fprintf(os.Stderr, "Err: Can't return from top-level code.\n")
		os.Exit(65)
	}
	if stmt.expr != nil {
		if r.current_function == INITIALIZER_FUNCTION {
			fmt.Fprintf(os.Stderr, "Err: Can't return a value from an initializer.\n")
			os.Exit(65)
		}
		stmt.expr.accept(r)
	}
}

func (r *Resolver) visitGetExpr(expr *GetExpr) any {
	expr.object.accept(r)
	return nil
}

func (r *Resolver) visitSetExpr(expr *SetExpr) any {
	expr.value.accept(r)
	expr.object.accept(r)
	return nil
}

func (r *Resolver) visitThisExpr(expr *ThisExpr) any {
	if r.current_class == NONE_CLASS {
		fmt.Fprintf(os.Stderr, "Can't use 'this' outside of a class.\n")
		os.Exit(65)
	}
	r.resolveLocal(expr, expr.keyword)
	return nil
}

func (r *Resolver) visitSuperExpr(expr *SuperExpr) any {
	if r.current_class == NONE_CLASS {
		fmt.Fprintln(os.Stderr, "Can't use 'super' outside of a class.")
		os.Exit(65)
	}

	if r.current_class != SUBCLASS {
		fmt.Fprintln(os.Stderr, "Can't use 'super' in a class with no superclass.")
		os.Exit(65)
	}
	r.resolveLocal(expr, expr.keyword)
	return nil
}

func (r *Resolver) visitClassStmt(stmt *ClassStmt) {
	enclosing_class := r.current_class
	r.current_class = IS_CLASS
	r.Declare(stmt.name)
	r.Define(stmt.name)
	if stmt.superclass != nil && stmt.name.lexeme == stmt.superclass.name.lexeme {
		fmt.Fprintf(os.Stderr, "A class can't inherit from itself.")
		os.Exit(65)
	}
	if stmt.superclass != nil {
		r.current_class = SUBCLASS
		r.BeginScope()
		r.scopes[len(r.scopes)-1]["super"] = true
		stmt.superclass.accept(r)
	}
	r.BeginScope()
	r.scopes[len(r.scopes)-1]["this"] = true
	for _, method := range stmt.methods {
		declaration := METHOD_FUNCTION
		if method.name.lexeme == "init" {
			declaration = INITIALIZER_FUNCTION
		}
		r.ResolveFunction(method, declaration)
	}
	r.EndScope()
	if stmt.superclass != nil {
		r.EndScope()
	}
	r.current_class = enclosing_class
}
