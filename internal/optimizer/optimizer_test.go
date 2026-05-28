package optimizer

import (
	"testing"

	"github.com/S1riyS/compilers-course/internal/ast"
	"github.com/S1riyS/compilers-course/internal/lexer"
	"github.com/S1riyS/compilers-course/internal/parser"
)

func parseExpr(t *testing.T, src string) ast.Expression {
	t.Helper()
	source := src
	if src[len(src)-1] != ';' {
		source = src + ";"
	}
	source = source + "\n print 0;"
	tokens, err := lexer.New(source).Tokenize()
	if err != nil {
		t.Fatalf("tokenize: %v", err)
	}
	program, err := parser.New(tokens).Parse()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	es, ok := program[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("expected expression statement, got %T", program[0])
	}
	return optimizeExpr(es.Expression)
}

func TestFoldNumberArithmetic(t *testing.T) {
	e := parseExpr(t, "1 + 2 * 3")
	n, ok := e.(*ast.NumberExpression)
	if !ok {
		t.Fatalf("got %T, want NumberExpression", e)
	}
	if n.Value != 7 {
		t.Fatalf("value = %v, want 7", n.Value)
	}
}

func TestFoldUnaryMinusOnLiteral(t *testing.T) {
	e := parseExpr(t, "-5")
	n, ok := e.(*ast.NumberExpression)
	if !ok {
		t.Fatalf("got %T", e)
	}
	if n.Value != -5 {
		t.Fatalf("value = %v", n.Value)
	}
}

func TestFoldStringConcat(t *testing.T) {
	e := parseExpr(t, `"a" + "b"`)
	s, ok := e.(*ast.StringExpression)
	if !ok {
		t.Fatalf("got %T", e)
	}
	if s.Value != "ab" {
		t.Fatalf("value = %q", s.Value)
	}
}

func TestFoldNestedStringConcat(t *testing.T) {
	e := parseExpr(t, `"a" + ("b" + "c")`)
	s, ok := e.(*ast.StringExpression)
	if !ok {
		t.Fatalf("got %T", e)
	}
	if s.Value != "abc" {
		t.Fatalf("value = %q", s.Value)
	}
}
