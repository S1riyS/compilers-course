package optimizer

import (
	"github.com/S1riyS/compilers-course/internal/ast"
	"github.com/S1riyS/compilers-course/internal/lexer"
)

// Optimizer performs AST-level optimizations on statements.
type Optimizer interface {
	OptimizeStatement(stmnt ast.Statement) ast.Statement
}

type constantFolder struct{}

// New returns an optimizer that performs constant folding on number literals
// and compile-time string concatenation.
func New() Optimizer {
	return constantFolder{}
}

func (constantFolder) OptimizeStatement(stmnt ast.Statement) ast.Statement {
	return optimizeStatement(stmnt)
}

// OptimizeProgram runs optimization on each top-level statement.
func OptimizeProgram(stmts []ast.Statement) []ast.Statement {
	o := New()
	out := make([]ast.Statement, len(stmts))
	for i := range stmts {
		out[i] = o.OptimizeStatement(stmts[i])
	}
	return out
}

func optimizeStatement(s ast.Statement) ast.Statement {
	switch st := s.(type) {
	case *ast.ExpressionStatement:
		return &ast.ExpressionStatement{
			Expression: optimizeExpr(st.Expression),
			Location:   st.Location,
		}
	case *ast.PrintStatement:
		return &ast.PrintStatement{
			Expression: optimizeExpr(st.Expression),
			Location:   st.Location,
		}
	case *ast.VarStatement:
		var init ast.Expression
		if st.Initializer != nil {
			init = optimizeExpr(st.Initializer)
		}
		return &ast.VarStatement{
			Name:         st.Name,
			TypeName:     st.TypeName,
			Initializer:  init,
			Location:     st.Location,
			TypeLocation: st.TypeLocation,
		}
	case *ast.BlockStatement:
		stmts := make([]ast.Statement, len(st.Statements))
		for i := range st.Statements {
			stmts[i] = optimizeStatement(st.Statements[i])
		}
		return &ast.BlockStatement{Statements: stmts, Location: st.Location}
	case *ast.IfStatement:
		var elseBr ast.Statement
		if st.ElseBranch != nil {
			elseBr = optimizeStatement(st.ElseBranch)
		}
		return &ast.IfStatement{
			Condition:  optimizeExpr(st.Condition),
			ThenBranch: optimizeStatement(st.ThenBranch),
			ElseBranch: elseBr,
			Location:   st.Location,
		}
	case *ast.WhileStatement:
		return &ast.WhileStatement{
			Condition: optimizeExpr(st.Condition),
			Body:      optimizeStatement(st.Body),
			Location:  st.Location,
		}
	case *ast.FunctionStatement:
		return &ast.FunctionStatement{
			Name:     st.Name,
			Params:   st.Params,
			Body:     optimizeBlock(st.Body),
			Location: st.Location,
		}
	case *ast.ReturnStatement:
		var val ast.Expression
		if st.Value != nil {
			val = optimizeExpr(st.Value)
		}
		return &ast.ReturnStatement{Value: val, Location: st.Location}
	default:
		return s
	}
}

func optimizeBlock(b *ast.BlockStatement) *ast.BlockStatement {
	if b == nil {
		return nil
	}
	return optimizeStatement(b).(*ast.BlockStatement)
}

func optimizeExpr(e ast.Expression) ast.Expression {
	if e == nil {
		return nil
	}
	switch ex := e.(type) {
	case *ast.BinaryExpression:
		left := optimizeExpr(ex.Left)
		right := optimizeExpr(ex.Right)
		if folded := foldBinary(left, right, ex.Operator, ex.Location); folded != nil {
			return folded
		}
		return &ast.BinaryExpression{
			Left:     left,
			Operator: ex.Operator,
			Right:    right,
			Location: ex.Location,
		}
	case *ast.UnaryExpression:
		right := optimizeExpr(ex.Right)
		if folded := foldUnary(right, ex.Operator, ex.Location); folded != nil {
			return folded
		}
		return &ast.UnaryExpression{
			Operator: ex.Operator,
			Right:    right,
			Location: ex.Location,
		}
	case *ast.AssignExpression:
		return &ast.AssignExpression{
			Name:     ex.Name,
			Value:    optimizeExpr(ex.Value),
			Location: ex.Location,
		}
	case *ast.CallExpression:
		args := make([]ast.Expression, len(ex.Args))
		for i := range ex.Args {
			args[i] = optimizeExpr(ex.Args[i])
		}
		return &ast.CallExpression{
			Callee:   ex.Callee,
			Args:     args,
			Location: ex.Location,
		}
	case *ast.ArrayLiteralExpression:
		elements := make([]ast.Expression, len(ex.Elements))
		for i := range ex.Elements {
			elements[i] = optimizeExpr(ex.Elements[i])
		}
		return &ast.ArrayLiteralExpression{
			Elements: elements,
			Location: ex.Location,
		}
	case *ast.IndexExpression:
		return &ast.IndexExpression{
			Object:   optimizeExpr(ex.Object),
			Index:    optimizeExpr(ex.Index),
			Location: ex.Location,
		}
	case *ast.IndexAssignExpression:
		return &ast.IndexAssignExpression{
			Object:   optimizeExpr(ex.Object),
			Index:    optimizeExpr(ex.Index),
			Value:    optimizeExpr(ex.Value),
			Location: ex.Location,
		}
	default:
		return e
	}
}

func foldBinary(left, right ast.Expression, op lexer.TokenType, loc ast.SourceLocation) ast.Expression {
	ln, lok := left.(*ast.NumberExpression)
	rn, rok := right.(*ast.NumberExpression)
	if lok && rok {
		switch op {
		case lexer.TokenPlus:
			return &ast.NumberExpression{Value: ln.Value + rn.Value, Location: loc}
		case lexer.TokenMinus:
			return &ast.NumberExpression{Value: ln.Value - rn.Value, Location: loc}
		case lexer.TokenStar:
			return &ast.NumberExpression{Value: ln.Value * rn.Value, Location: loc}
		case lexer.TokenSlash:
			return &ast.NumberExpression{Value: ln.Value / rn.Value, Location: loc}
		}
	}
	ls, lsok := left.(*ast.StringExpression)
	rs, rsok := right.(*ast.StringExpression)
	if lsok && rsok && op == lexer.TokenPlus {
		return &ast.StringExpression{Value: ls.Value + rs.Value, Location: loc}
	}
	return nil
}

func foldUnary(right ast.Expression, op lexer.TokenType, loc ast.SourceLocation) ast.Expression {
	if op != lexer.TokenMinus {
		return nil
	}
	n, ok := right.(*ast.NumberExpression)
	if !ok {
		return nil
	}
	return &ast.NumberExpression{Value: -n.Value, Location: loc}
}
