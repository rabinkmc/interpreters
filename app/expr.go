package main

type Expr interface {
	accept(Visitor) any
}
type Stmt interface {
	accept(Visitor)
}

type BinaryExpr struct {
	Left     Expr
	Right    Expr
	Operator Token
}

type UnaryExpr struct {
	Expr     Expr
	Operator Token
}

type GroupExpr struct {
	Expr []Expr
}

type LiteralExpr struct {
	token Token
}

type PrintStmt struct {
	expr Expr
}
type ExpressionStmt struct {
	expr Expr
}

type DeclarationStmt struct {
	identifier string
	expr       Expr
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

func (p PrintStmt) accept(visitor Visitor) {
	visitor.visitPrintStmt(p)
}

func (p ExpressionStmt) accept(visitor Visitor) {
	visitor.visitExpressionStmt(p)
}

func (p DeclarationStmt) accept(visitor Visitor) {
	visitor.visitDeclarationStmt(p)
}

type Visitor interface {
	visitBinaryExpr(BinaryExpr) any
	visitGroupExpr(GroupExpr) any
	visitUnaryExpr(UnaryExpr) any
	visitLiteralExpr(LiteralExpr) any
	visitPrintStmt(PrintStmt)
	visitExpressionStmt(ExpressionStmt)
	visitDeclarationStmt(DeclarationStmt)
}
