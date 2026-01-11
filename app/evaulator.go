package main

import (
	"fmt"
	"os"
)

type Callable interface {
	Arity() int
	Call(e *Evaluator, arguments []any) any
}

type SematicError struct {
	Line    int
	Message string
}

type LoxInstance struct {
	class  *LoxClass
	fields map[string]any
}

func (self *LoxInstance) get(name Token) any {
	if value, ok := self.fields[name.lexeme]; ok {
		return value
	}
	method := self.class.FindMethod(name.lexeme)
	if method != nil {
		return method.Bind(self)
	}
	if self.class.superclass != nil {
	}
	return &SematicError{
		Line:    name.line,
		Message: "Undefined property '" + name.lexeme + "'.",
	}
}

func (self *LoxInstance) set(name Token, value any) {
	self.fields[name.lexeme] = value
}

func NewLoxInstance(class *LoxClass) *LoxInstance {
	return &LoxInstance{
		class:  class,
		fields: make(map[string]any),
	}
}

func (i *LoxInstance) String() string {
	return i.class.name + " instance"
}

type LoxClass struct {
	name       string
	methods    map[string]*LoxFunction
	superclass *LoxClass
}

func (class *LoxClass) FindMethod(name string) *LoxFunction {
	if method, exists := class.methods[name]; exists {
		return method
	}
	if class.superclass != nil {
		return class.superclass.FindMethod(name)
	}
	return nil
}

func (class *LoxClass) Arity() int {
	initializer := class.FindMethod("init")
	if initializer == nil {
		return 0
	}
	return initializer.Arity()
}

func (class *LoxClass) Call(e *Evaluator, arguments []any) any {
	instance := NewLoxInstance(class)
	initializer := class.FindMethod("init")
	if initializer != nil {
		initializer.Bind(instance).Call(e, arguments)
	}
	return instance
}

func NewLoxClass(
	name string,
	methods map[string]*LoxFunction,
	superclass *LoxClass,
) *LoxClass {
	return &LoxClass{
		name:       name,
		methods:    methods,
		superclass: superclass,
	}
}
func (c *LoxClass) String() string {
	return c.name
}

type Environment struct {
	values    map[string]any
	enclosing *Environment
}

func (e *Environment) getAt(distance int, name string) any {
	env := e.ancestor(distance)
	return env.values[name]
}

func (e *Environment) assignAt(distance int, name Token, value any) {
	env := e.ancestor(distance)
	env.values[name.lexeme] = value

}
func (e *Environment) ancestor(distance int) *Environment {
	environment := e
	for i := 0; i < distance; i++ {
		environment = environment.enclosing
	}
	return environment
}

type LoxFunction struct {
	is_initializer bool
	declaration    *FuncStmt
	closure        *Environment
}

func (f *LoxFunction) Arity() int {
	return len(f.declaration.parameters)
}

func (f *LoxFunction) Call(e *Evaluator, arguments []any) (result any) {
	env := NewEnvironment(f.closure)
	for i, param := range f.declaration.parameters {
		env.values[param.lexeme] = arguments[i]
	}
	previous := e.env
	e.env = env
	defer func() {
		e.env = previous
		if r := recover(); r != nil {
			if ret, ok := r.(Return); ok {
				result = ret.value
			} else {
				panic(r)
			}
		}
	}()
	block, ok := f.declaration.body.(*BlockStmt)
	if !ok {
		panic("should be block")
	}
	for _, stmt := range block.stmts {
		stmt.accept(e)
	}
	if f.is_initializer {
		return f.closure.values["this"]
	}
	return nil
}

func (f *LoxFunction) Bind(self *LoxInstance) *LoxFunction {
	environment := NewEnvironment(f.closure)
	environment.values["this"] = self
	return NewLoxFunction(f.declaration, environment)
}

func NewLoxFunction(f *FuncStmt, closure *Environment) *LoxFunction {
	return &LoxFunction{
		declaration:    f,
		closure:        closure,
		is_initializer: f.name.lexeme == "init",
	}
}

type Return struct {
	value any
}

type Evaluator struct {
	env    *Environment
	global *Environment
	locals map[Expr]int
}

func NewEnvironment(enclosing *Environment) *Environment {
	return &Environment{
		values:    make(map[string]any),
		enclosing: enclosing,
	}
}

func (e *SematicError) Error() string {
	return fmt.Sprintf(
		"%s\n[Line %d]",
		e.Message, e.Line,
	)
}

func (e *Evaluator) visitBinaryExpr(expr *BinaryExpr) any {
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

func (e *Evaluator) visitUnaryExpr(expr *UnaryExpr) any {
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

func (e *Evaluator) visitGroupExpr(expr *GroupExpr) any {
	inner := expr.Expr[0].accept(e)
	return inner
}

func (e *Evaluator) visitLiteralExpr(expr *LiteralExpr) any {
	return expr.token.literal
}

func (e *Evaluator) LookupVariable(name Token, expr Expr) any {
	distance, exists := e.locals[expr]
	if exists {
		return e.env.getAt(distance, name.lexeme)
	}
	if value, exists := e.global.values[name.lexeme]; exists {
		return value
	}
	return &SematicError{
		Line:    name.line,
		Message: fmt.Sprintf("Undefined variable '%s'.", name.lexeme),
	}
}

func (e *Evaluator) visitVariableExpr(expr *VariableExpr) any {
	return e.LookupVariable(expr.name, expr)
}

func (e *Evaluator) visitAssignExpr(expr *AssignExpr) any {
	value := expr.value.accept(e)
	distance, exists := e.locals[expr]
	if exists {
		e.env.assignAt(distance, expr.name, value)
		return value
	} else {
		_, exists := e.global.values[expr.name.lexeme]
		if exists {
			e.global.values[expr.name.lexeme] = value
			return value
		} else {
			return &SematicError{
				Line:    expr.name.line,
				Message: fmt.Sprintf("Undefined variable '%s'.", expr.name.lexeme),
			}
		}
	}
}

func (e *Evaluator) visitGetExpr(expr *GetExpr) any {
	object := expr.object.accept(e)
	if object, ok := object.(*LoxInstance); ok {
		return object.get(expr.name)
	}
	return &SematicError{
		Line:    expr.name.line,
		Message: "Only instances have properties",
	}
}

func (e *Evaluator) visitSetExpr(expr *SetExpr) any {
	object := expr.object.accept(e)
	if object, ok := object.(*LoxInstance); ok {
		value := expr.value.accept(e)
		object.set(expr.name, value)
		return value
	}
	return &SematicError{
		Line:    expr.name.line,
		Message: "Only instances have fields",
	}
}

func (e *Evaluator) visitThisExpr(expr *ThisExpr) any {
	return e.LookupVariable(expr.keyword, expr)
}

func (e *Evaluator) visitExpressionStmt(stmt *ExpressionStmt) {
	value := stmt.expr.accept(e)
	switch value.(type) {
	case *SematicError:
		fmt.Fprintf(os.Stderr, "%v\n", value.(*SematicError))
		os.Exit(70)
	}
	if COMMAND == "evaluate" {
		PrintValue(value)
	}
}

func (e *Evaluator) visitPrintStmt(stmt *PrintStmt) {
	value := stmt.expr.accept(e)
	switch value.(type) {
	case *SematicError:
		fmt.Fprintf(os.Stderr, "%v\n", value.(*SematicError))
		os.Exit(70)
	}
	PrintValue(value)
}

func (e *Evaluator) visitDeclarationStmt(stmt *DeclarationStmt) {
	identifier := stmt.identifier
	value := stmt.expr.accept(e)
	switch value.(type) {
	case *SematicError:
		fmt.Fprintf(os.Stderr, "%v\n", value.(*SematicError))
		os.Exit(70)
	}
	e.env.values[identifier.lexeme] = value
}

func (e *Evaluator) visitBlockStmt(stmt *BlockStmt) {
	previous := e.env
	e.env = NewEnvironment(e.env)
	defer func() {
		e.env = previous
	}()
	for _, stmt := range stmt.stmts {
		stmt.accept(e)
	}
	e.env = previous
}

func (e *Evaluator) visitLogicalExpr(expr *LogicalExpr) any {
	left := expr.left.accept(e)
	switch left.(type) {
	case *SematicError:
		fmt.Fprintf(os.Stderr, "%v\n", left.(*SematicError))
		os.Exit(70)
	}
	if expr.operator.id == OR {
		if IsTruthy(left) {
			return left
		}
	} else {
		if !IsTruthy(left) {
			return left
		}
	}
	return expr.right.accept(e)
}

func (e *Evaluator) visitIfStmt(stmt *IFStmt) {
	value := stmt.cond.accept(e)
	if IsTruthy(value) {
		stmt.then_block.accept(e)
	} else {
		if stmt.else_block != nil {
			else_block := stmt.else_block
			else_block.accept(e)
		}
	}
}

func (e *Evaluator) visitWhileStmt(stmt *WhileStmt) {
	for IsTruthy(stmt.cond.accept(e)) {
		stmt.body.accept(e)
	}
}

func (e *Evaluator) visitCallExpr(expr *CallExpr) (result any) {
	callee := expr.callee.accept(e)
	fn, ok := callee.(Callable)
	if !ok {
		fmt.Fprintf(os.Stderr, "Can only call functions and classes\n")
		os.Exit(70)
	}
	if len(expr.arguments) != fn.Arity() {
		fmt.Fprintf(os.Stderr, "Invalid argument size\n")
		os.Exit(70)
	}
	args := make([]any, 0, len(expr.arguments))
	for _, arg := range expr.arguments {
		args = append(args, arg.accept(e))
	}
	return fn.Call(e, args)
}

func (e *Evaluator) visitFuncStmt(stmt *FuncStmt) {
	function := NewLoxFunction(stmt, e.env)
	e.env.values[stmt.name.lexeme] = function
}

func (e *Evaluator) visitReturnStmt(stmt *ReturnStmt) {
	var value any = nil
	if stmt.expr != nil {
		value = stmt.expr.accept(e)
	}
	panic(Return{value: value})
}

func (e *Evaluator) visitClassStmt(stmt *ClassStmt) {
	var superclass *LoxClass = nil
	var ok bool
	if stmt.superclass != nil {
		if superclass, ok = stmt.superclass.accept(e).(*LoxClass); !ok {
			fmt.Fprintf(os.Stderr, "Superclass must be a class.\n")
			os.Exit(70)
		}
	}
	if stmt.superclass != nil {
		e.env = NewEnvironment(e.env)
		e.env.values["super"] = superclass
	}
	methods := make(map[string]*LoxFunction)
	for _, method := range stmt.methods {
		function := NewLoxFunction(method, e.env)
		methods[method.name.lexeme] = function
	}
	klass := NewLoxClass(stmt.name.lexeme, methods, superclass)
	if superclass != nil {
		e.env = e.env.enclosing
	}
	e.env.values[stmt.name.lexeme] = klass
}

func (e *Evaluator) visitSuperExpr(expr *SuperExpr) any {
	distance := e.locals[expr]
	superclass, ok := e.env.getAt(distance, "super").(*LoxClass)
	if !ok {
		panic("Should be a class")
	}
	object, exists := e.env.getAt(distance-1, "this").(*LoxInstance)
	if !exists {
		panic("Should be a class instance")
	}
	method := superclass.FindMethod(expr.method.lexeme)
	if method == nil {
		fmt.Fprintf(
			os.Stderr,
			"Undefined property '%s'.\n",
			expr.method.lexeme,
		)
		os.Exit(70)
	}
	return method.Bind(object)
}

func (e *Evaluator) Resolve(expr Expr, depth int) {
	e.locals[expr] = depth
}

func NewEvaluator() *Evaluator {
	evaluator := &Evaluator{}
	evaluator.global = NewEnvironment(nil)
	evaluator.global.values["clock"] = Clock{}
	evaluator.locals = make(map[Expr]int)
	evaluator.env = evaluator.global
	return evaluator
}

func handleEvaluate(source string) {
	lexer := NewLexer(source)
	tokens := lexer.ScanTokens()
	if lexer.rc != 0 {
		os.Exit(65)
	}
	stmts, err := BuildSyntaxTree(tokens)
	evaluator := NewEvaluator()
	resolver := NewResolver(evaluator)
	for _, stmt := range stmts {
		stmt.accept(resolver)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(65)
	}
	for _, stmt := range stmts {
		stmt.accept(evaluator)
	}
}
