package ast

import (
	"github.com/S1riyS/compilers-course/internal/lexer"
)

// SourceLocation identifies a position in the source file.
type SourceLocation struct {
	Line   int
	Column int
}

// PrimitiveTypeName is one of the supported built-in language types.
type PrimitiveTypeName string

const (
	PrimitiveNumber  PrimitiveTypeName = "number"
	PrimitiveString  PrimitiveTypeName = "string"
	PrimitiveBoolean PrimitiveTypeName = "boolean"
	PrimitiveArray   PrimitiveTypeName = "array"
)

// Expression is the base interface for all expressions.
type Expression interface {
	isExpression()
	GetLocation() SourceLocation
}

// NumberExpression represents a numeric literal.
type NumberExpression struct {
	Value    float64
	Location SourceLocation
}

func (*NumberExpression) isExpression()                 {}
func (e *NumberExpression) GetLocation() SourceLocation { return e.Location }

// StringExpression represents a string literal.
type StringExpression struct {
	Value    string
	Location SourceLocation
}

func (*StringExpression) isExpression()                 {}
func (e *StringExpression) GetLocation() SourceLocation { return e.Location }

// BooleanExpression represents a boolean literal.
type BooleanExpression struct {
	Value    bool
	Location SourceLocation
}

func (*BooleanExpression) isExpression()                 {}
func (e *BooleanExpression) GetLocation() SourceLocation { return e.Location }

// VariableExpression is a reference to a variable by name.
type VariableExpression struct {
	Name     string
	Location SourceLocation
}

func (*VariableExpression) isExpression()                 {}
func (e *VariableExpression) GetLocation() SourceLocation { return e.Location }

// BinaryExpression is a binary operation (arithmetic, logic, comparison).
type BinaryExpression struct {
	Left     Expression
	Operator lexer.TokenType
	Right    Expression
	Location SourceLocation
}

func (*BinaryExpression) isExpression()                 {}
func (e *BinaryExpression) GetLocation() SourceLocation { return e.Location }

// UnaryExpression is a unary operation (!x, -x).
type UnaryExpression struct {
	Operator lexer.TokenType
	Right    Expression
	Location SourceLocation
}

func (*UnaryExpression) isExpression()                 {}
func (e *UnaryExpression) GetLocation() SourceLocation { return e.Location }

// AssignExpression is an assignment expression (x = 10).
type AssignExpression struct {
	Name     string
	Value    Expression
	Location SourceLocation
}

func (*AssignExpression) isExpression()                 {}
func (e *AssignExpression) GetLocation() SourceLocation { return e.Location }

// CallExpression is a function call `callee(args...)`.
type CallExpression struct {
	Callee   string
	Args     []Expression
	Location SourceLocation
}

func (*CallExpression) isExpression()                 {}
func (e *CallExpression) GetLocation() SourceLocation { return e.Location }

// ArrayLiteralExpression is `[elem, ...]`.
type ArrayLiteralExpression struct {
	Elements []Expression
	Location SourceLocation
}

func (*ArrayLiteralExpression) isExpression()                 {}
func (e *ArrayLiteralExpression) GetLocation() SourceLocation { return e.Location }

// IndexExpression is `object[index]`.
type IndexExpression struct {
	Object   Expression
	Index    Expression
	Location SourceLocation
}

func (*IndexExpression) isExpression()                 {}
func (e *IndexExpression) GetLocation() SourceLocation { return e.Location }

// IndexAssignExpression is `object[index] = value`.
type IndexAssignExpression struct {
	Object   Expression
	Index    Expression
	Value    Expression
	Location SourceLocation
}

func (*IndexAssignExpression) isExpression()                 {}
func (e *IndexAssignExpression) GetLocation() SourceLocation { return e.Location }
