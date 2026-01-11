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

func (expr *BinaryExpr) accept(visitor Visitor) any {
	return visitor.visitBinaryExpr(expr)
}

type UnaryExpr struct {
	Expr     Expr
	Operator Token
}

func (expr *UnaryExpr) accept(visitor Visitor) any {
	return visitor.visitUnaryExpr(expr)
}

type GetExpr struct {
	object Expr
	name   Token
}

func (expr *GetExpr) accept(visitor Visitor) any {
	return visitor.visitGetExpr(expr)
}

type SetExpr struct {
	object Expr
	name   Token
	value  Expr
}

func (expr *SetExpr) accept(visitor Visitor) any {
	return visitor.visitSetExpr(expr)
}

type GroupExpr struct {
	Expr []Expr
}

func (expr *GroupExpr) accept(visitor Visitor) any {
	return visitor.visitGroupExpr(expr)
}

type LiteralExpr struct {
	token Token
}

func (expr *LiteralExpr) accept(visitor Visitor) any {
	return visitor.visitLiteralExpr(expr)
}

type VariableExpr struct {
	name Token
}

func (expr *VariableExpr) accept(visitor Visitor) any {
	return visitor.visitVariableExpr(expr)
}

type ThisExpr struct {
	keyword Token
}

func (expr *ThisExpr) accept(visitor Visitor) any {
	return visitor.visitThisExpr(expr)
}

type SuperExpr struct {
	keyword Token
	method  Token
}

func (expr *SuperExpr) accept(visitor Visitor) any {
	return visitor.visitSuperExpr(expr)
}

type AssignExpr struct {
	name  Token
	value Expr
}

func (expr *AssignExpr) accept(visitor Visitor) any {
	return visitor.visitAssignExpr(expr)
}

type PrintStmt struct {
	expr Expr
}

func (p *PrintStmt) accept(visitor Visitor) {
	visitor.visitPrintStmt(p)
}

type ExpressionStmt struct {
	expr Expr
}

func (p *ExpressionStmt) accept(visitor Visitor) {
	visitor.visitExpressionStmt(p)
}

type DeclarationStmt struct {
	identifier Token
	expr       Expr
}

func (p *DeclarationStmt) accept(visitor Visitor) {
	visitor.visitDeclarationStmt(p)
}

type BlockStmt struct {
	stmts []Stmt
}

func (p *BlockStmt) accept(visitor Visitor) {
	visitor.visitBlockStmt(p)
}

type IFStmt struct {
	cond       Expr
	then_block Stmt
	else_block Stmt
}

func (p *IFStmt) accept(visitor Visitor) {
	visitor.visitIfStmt(p)
}

type WhileStmt struct {
	cond Expr
	body Stmt
}

func (p *WhileStmt) accept(visitor Visitor) {
	visitor.visitWhileStmt(p)
}

type LogicalExpr struct {
	operator Token
	left     Expr
	right    Expr
}

func (p *LogicalExpr) accept(visitor Visitor) any {
	return visitor.visitLogicalExpr(p)
}

type CallExpr struct {
	callee    Expr
	paren     Token
	arguments []Expr
}

func (p *CallExpr) accept(visitor Visitor) any {
	return visitor.visitCallExpr(p)
}

type FuncStmt struct {
	name       Token
	parameters []Token
	body       Stmt
}

func (p *FuncStmt) accept(visitor Visitor) {
	visitor.visitFuncStmt(p)
}

type ReturnStmt struct {
	expr Expr
}

func (p *ReturnStmt) accept(visitor Visitor) {
	visitor.visitReturnStmt(p)
}

type ClassStmt struct {
	name       Token
	methods    []*FuncStmt
	superclass *VariableExpr
}

func (p *ClassStmt) accept(visitor Visitor) {
	visitor.visitClassStmt(p)
}

type Visitor interface {
	visitBinaryExpr(*BinaryExpr) any
	visitGroupExpr(*GroupExpr) any
	visitUnaryExpr(*UnaryExpr) any
	visitLiteralExpr(*LiteralExpr) any
	visitVariableExpr(*VariableExpr) any
	visitAssignExpr(*AssignExpr) any
	visitLogicalExpr(*LogicalExpr) any
	visitCallExpr(*CallExpr) any
	visitGetExpr(*GetExpr) any
	visitSetExpr(*SetExpr) any
	visitThisExpr(*ThisExpr) any
	visitSuperExpr(*SuperExpr) any
	visitPrintStmt(*PrintStmt)
	visitClassStmt(*ClassStmt)
	visitFuncStmt(*FuncStmt)
	visitDeclarationStmt(*DeclarationStmt)
	visitBlockStmt(*BlockStmt)
	visitIfStmt(*IFStmt)
	visitWhileStmt(*WhileStmt)
	visitExpressionStmt(*ExpressionStmt)
	visitReturnStmt(*ReturnStmt)
}
