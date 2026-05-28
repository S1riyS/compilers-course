package parser

import (
	"fmt"
	"strconv"

	"github.com/S1riyS/compilers-course/internal/ast"
	"github.com/S1riyS/compilers-course/internal/lexer"
)

// Parser builds an AST from a sequence of tokens.
type Parser struct {
	tokens []lexer.Token
	pos    int
}

// New creates a new parser.
func New(tokens []lexer.Token) *Parser {
	return &Parser{
		tokens: tokens,
		pos:    0,
	}
}

// Parse parses a program into a list of top-level statements.
func (p *Parser) Parse() ([]ast.Statement, error) {
	var stmts []ast.Statement
	for !p.isAtEnd() {
		statement, err := p.parseDeclaration()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, statement)
	}
	return stmts, nil
}

func (p *Parser) parseDeclaration() (ast.Statement, error) {
	if p.match(lexer.TokenFun) {
		return p.parseFunctionDeclaration()
	}
	if p.match(lexer.TokenVar) {
		return p.parseVarDeclaration()
	}
	return p.parseStatement()
}

func (p *Parser) parseStatement() (ast.Statement, error) {
	if p.match(lexer.TokenIf) {
		return p.parseIfStatement()
	}
	if p.match(lexer.TokenWhile) {
		return p.parseWhileStatement()
	}
	if p.match(lexer.TokenReturn) {
		return p.parseReturnStatement()
	}
	if p.match(lexer.TokenPrint) {
		return p.parsePrintStatement()
	}
	if p.match(lexer.TokenLBrace) {
		leftBrace := p.previous()
		statements, err := p.parseBlock()
		if err != nil {
			return nil, err
		}
		return &ast.BlockStatement{
			Statements: statements,
			Location:   sourceLocation(leftBrace),
		}, nil
	}
	return p.parseExpressionStatement()
}

func (p *Parser) parseVarDeclaration() (ast.Statement, error) {
	nameTok, err := p.consume(lexer.TokenID, "expected variable name")
	if err != nil {
		return nil, err
	}

	var typeName string
	var typeLocation *ast.SourceLocation
	var initializer ast.Expression

	if p.match(lexer.TokenColon) {
		typeTok, err := p.consume(lexer.TokenID, "expected type name after ':'")
		if err != nil {
			return nil, err
		}
		location := sourceLocation(typeTok)
		typeName = typeTok.Value
		typeLocation = &location
	}

	if p.match(lexer.TokenEq) {
		initializer, err = p.parseExpression()
		if err != nil {
			return nil, err
		}
	}

	if _, err := p.consume(lexer.TokenSemicolon, "expected ';' after variable declaration"); err != nil {
		return nil, err
	}

	return &ast.VarStatement{
		Name:         nameTok.Value,
		TypeName:     typeName,
		Initializer:  initializer,
		Location:     sourceLocation(nameTok),
		TypeLocation: typeLocation,
	}, nil
}

func (p *Parser) parseFunctionDeclaration() (ast.Statement, error) {
	kw := p.previous()
	nameTok, err := p.consume(lexer.TokenID, "expected function name")
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(lexer.TokenLParen, "expected '(' after function name"); err != nil {
		return nil, err
	}
	var params []string
	if !p.check(lexer.TokenRParen) {
		for {
			pTok, perr := p.consume(lexer.TokenID, "expected parameter name")
			if perr != nil {
				return nil, perr
			}
			params = append(params, pTok.Value)
			if !p.match(lexer.TokenComma) {
				break
			}
		}
	}
	if _, err := p.consume(lexer.TokenRParen, "expected ')' after parameters"); err != nil {
		return nil, err
	}
	if _, err := p.consume(lexer.TokenLBrace, "expected '{' before function body"); err != nil {
		return nil, err
	}
	stmts, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &ast.FunctionStatement{
		Name:     nameTok.Value,
		Params:   params,
		Body:     &ast.BlockStatement{Statements: stmts, Location: sourceLocation(kw)},
		Location: sourceLocation(kw),
	}, nil
}

func (p *Parser) parseReturnStatement() (ast.Statement, error) {
	retTok := p.previous()
	var val ast.Expression
	if !p.check(lexer.TokenSemicolon) {
		var err error
		val, err = p.parseExpression()
		if err != nil {
			return nil, err
		}
	}
	if _, err := p.consume(lexer.TokenSemicolon, "expected ';' after return value"); err != nil {
		return nil, err
	}
	return &ast.ReturnStatement{
		Value:    val,
		Location: sourceLocation(retTok),
	}, nil
}

func (p *Parser) parseIfStatement() (ast.Statement, error) {
	ifToken := p.previous()
	if _, err := p.consume(lexer.TokenLParen, "expected '(' after 'if'"); err != nil {
		return nil, err
	}
	condition, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(lexer.TokenRParen, "expected ')' after if condition"); err != nil {
		return nil, err
	}

	thenBranch, err := p.parseStatement()
	if err != nil {
		return nil, err
	}
	var elseBranch ast.Statement

	if p.match(lexer.TokenElse) {
		elseBranch, err = p.parseStatement()
		if err != nil {
			return nil, err
		}
	}

	return &ast.IfStatement{
		Condition:  condition,
		ThenBranch: thenBranch,
		ElseBranch: elseBranch,
		Location:   sourceLocation(ifToken),
	}, nil
}

func (p *Parser) parseWhileStatement() (ast.Statement, error) {
	whileToken := p.previous()
	if _, err := p.consume(lexer.TokenLParen, "expected '(' after 'while'"); err != nil {
		return nil, err
	}
	condition, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(lexer.TokenRParen, "expected ')' after while condition"); err != nil {
		return nil, err
	}

	body, err := p.parseStatement()
	if err != nil {
		return nil, err
	}
	return &ast.WhileStatement{
		Condition: condition,
		Body:      body,
		Location:  sourceLocation(whileToken),
	}, nil
}

func (p *Parser) parsePrintStatement() (ast.Statement, error) {
	printToken := p.previous()
	value, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(lexer.TokenSemicolon, "expected ';' after value"); err != nil {
		return nil, err
	}
	return &ast.PrintStatement{
		Expression: value,
		Location:   sourceLocation(printToken),
	}, nil
}

func (p *Parser) parseExpressionStatement() (ast.Statement, error) {
	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(lexer.TokenSemicolon, "expected ';' after expression"); err != nil {
		return nil, err
	}
	return &ast.ExpressionStatement{
		Expression: expr,
		Location:   expr.GetLocation(),
	}, nil
}

func (p *Parser) parseBlock() ([]ast.Statement, error) {
	var stmts []ast.Statement
	for !p.check(lexer.TokenRBrace) && !p.isAtEnd() {
		statement, err := p.parseDeclaration()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, statement)
	}
	if _, err := p.consume(lexer.TokenRBrace, "expected '}' after block"); err != nil {
		return nil, err
	}
	return stmts, nil
}

// parseExpression is the entry point for expression parsing.
func (p *Parser) parseExpression() (ast.Expression, error) {
	return p.parseAssignment()
}

// parseAssignment parses assignment (lowest precedence).
func (p *Parser) parseAssignment() (ast.Expression, error) {
	expr, err := p.parseLogicalOr()
	if err != nil {
		return nil, err
	}

	if p.match(lexer.TokenEq) {
		equals := p.previous()
		value, err := p.parseAssignment()
		if err != nil {
			return nil, err
		}

		switch target := expr.(type) {
		case *ast.VariableExpression:
			return &ast.AssignExpression{
				Name:     target.Name,
				Value:    value,
				Location: sourceLocation(equals),
			}, nil
		case *ast.IndexExpression:
			return &ast.IndexAssignExpression{
				Object:   target.Object,
				Index:    target.Index,
				Value:    value,
				Location: sourceLocation(equals),
			}, nil
		}

		return nil, fmt.Errorf("[Parser Error] line %d, col %d: invalid assignment target", equals.Line, equals.Column)
	}

	return expr, nil
}

// parseLogicalOr parses logical OR (||).
func (p *Parser) parseLogicalOr() (ast.Expression, error) {
	expr, err := p.parseLogicalAnd()
	if err != nil {
		return nil, err
	}

	for p.match(lexer.TokenOr) {
		opToken := p.previous()
		right, err := p.parseLogicalAnd()
		if err != nil {
			return nil, err
		}
		expr = &ast.BinaryExpression{
			Left:     expr,
			Operator: opToken.Type,
			Right:    right,
			Location: sourceLocation(opToken),
		}
	}

	return expr, nil
}

// parseLogicalAnd parses logical AND (&&).
func (p *Parser) parseLogicalAnd() (ast.Expression, error) {
	expr, err := p.parseEquality()
	if err != nil {
		return nil, err
	}

	for p.match(lexer.TokenAnd) {
		opToken := p.previous()
		right, err := p.parseEquality()
		if err != nil {
			return nil, err
		}
		expr = &ast.BinaryExpression{
			Left:     expr,
			Operator: opToken.Type,
			Right:    right,
			Location: sourceLocation(opToken),
		}
	}

	return expr, nil
}

// parseEquality parses == and !=.
func (p *Parser) parseEquality() (ast.Expression, error) {
	expr, err := p.parseComparison()
	if err != nil {
		return nil, err
	}

	for p.match(lexer.TokenEqEq, lexer.TokenNeq) {
		opToken := p.previous()
		right, err := p.parseComparison()
		if err != nil {
			return nil, err
		}
		expr = &ast.BinaryExpression{
			Left:     expr,
			Operator: opToken.Type,
			Right:    right,
			Location: sourceLocation(opToken),
		}
	}

	return expr, nil
}

// parseComparison parses <, >, <=, >=.
func (p *Parser) parseComparison() (ast.Expression, error) {
	expr, err := p.parseTerm()
	if err != nil {
		return nil, err
	}

	for p.match(lexer.TokenLt, lexer.TokenLteq, lexer.TokenGt, lexer.TokenGteq) {
		opToken := p.previous()
		right, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		expr = &ast.BinaryExpression{
			Left:     expr,
			Operator: opToken.Type,
			Right:    right,
			Location: sourceLocation(opToken),
		}
	}

	return expr, nil
}

// parseTerm parses + and -.
func (p *Parser) parseTerm() (ast.Expression, error) {
	expr, err := p.parseFactor()
	if err != nil {
		return nil, err
	}

	for p.match(lexer.TokenPlus, lexer.TokenMinus) {
		opToken := p.previous()
		right, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		expr = &ast.BinaryExpression{
			Left:     expr,
			Operator: opToken.Type,
			Right:    right,
			Location: sourceLocation(opToken),
		}
	}

	return expr, nil
}

// parseFactor parses * and /.
func (p *Parser) parseFactor() (ast.Expression, error) {
	expr, err := p.parseUnary()
	if err != nil {
		return nil, err
	}

	for p.match(lexer.TokenStar, lexer.TokenSlash) {
		opToken := p.previous()
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		expr = &ast.BinaryExpression{
			Left:     expr,
			Operator: opToken.Type,
			Right:    right,
			Location: sourceLocation(opToken),
		}
	}

	return expr, nil
}

// parseUnary parses unary operations (!, -).
func (p *Parser) parseUnary() (ast.Expression, error) {
	if p.match(lexer.TokenExcl, lexer.TokenMinus) {
		opToken := p.previous()
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &ast.UnaryExpression{
			Operator: opToken.Type,
			Right:    right,
			Location: sourceLocation(opToken),
		}, nil
	}
	return p.parsePostfix()
}

// parsePostfix parses postfix calls and index access.
func (p *Parser) parsePostfix() (ast.Expression, error) {
	expr, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		if p.match(lexer.TokenLParen) {
			paren := p.previous()
			var args []ast.Expression
			if !p.check(lexer.TokenRParen) {
				for {
					arg, aerr := p.parseExpression()
					if aerr != nil {
						return nil, aerr
					}
					args = append(args, arg)
					if !p.match(lexer.TokenComma) {
						break
					}
				}
			}
			if _, cerr := p.consume(lexer.TokenRParen, "expected ')' after arguments"); cerr != nil {
				return nil, cerr
			}
			v, ok := expr.(*ast.VariableExpression)
			if !ok {
				return nil, fmt.Errorf("[Parser Error] line %d, col %d: expected function name before '('", paren.Line, paren.Column)
			}
			expr = &ast.CallExpression{
				Callee:   v.Name,
				Args:     args,
				Location: sourceLocation(paren),
			}
			continue
		}
		if p.match(lexer.TokenLBracket) {
			bracket := p.previous()
			index, ierr := p.parseExpression()
			if ierr != nil {
				return nil, ierr
			}
			if _, cerr := p.consume(lexer.TokenRBracket, "expected ']' after index"); cerr != nil {
				return nil, cerr
			}
			expr = &ast.IndexExpression{
				Object:   expr,
				Index:    index,
				Location: sourceLocation(bracket),
			}
			continue
		}
		break
	}
	return expr, nil
}

// parsePrimary parses numbers, variables and parenthesised expressions.
func (p *Parser) parsePrimary() (ast.Expression, error) {
	if p.match(lexer.TokenNumber) {
		valStr := p.previous().Value
		val, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			return nil, fmt.Errorf("[Parser Error] invalid number literal '%s'", valStr)
		}
		return &ast.NumberExpression{
			Value:    val,
			Location: sourceLocation(p.previous()),
		}, nil
	}

	if p.match(lexer.TokenString) {
		token := p.previous()
		return &ast.StringExpression{
			Value:    token.Value,
			Location: sourceLocation(token),
		}, nil
	}

	if p.match(lexer.TokenTrue) {
		token := p.previous()
		return &ast.BooleanExpression{
			Value:    true,
			Location: sourceLocation(token),
		}, nil
	}

	if p.match(lexer.TokenFalse) {
		token := p.previous()
		return &ast.BooleanExpression{
			Value:    false,
			Location: sourceLocation(token),
		}, nil
	}

	if p.match(lexer.TokenID) {
		token := p.previous()
		return &ast.VariableExpression{
			Name:     token.Value,
			Location: sourceLocation(token),
		}, nil
	}

	if p.match(lexer.TokenLBracket) {
		bracket := p.previous()
		var elements []ast.Expression
		if !p.check(lexer.TokenRBracket) {
			for {
				elem, err := p.parseExpression()
				if err != nil {
					return nil, err
				}
				elements = append(elements, elem)
				if !p.match(lexer.TokenComma) {
					break
				}
			}
		}
		if _, err := p.consume(lexer.TokenRBracket, "expected ']' after array elements"); err != nil {
			return nil, err
		}
		return &ast.ArrayLiteralExpression{
			Elements: elements,
			Location: sourceLocation(bracket),
		}, nil
	}

	if p.match(lexer.TokenLParen) {
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if _, err := p.consume(lexer.TokenRParen, "expected ')' after expression"); err != nil {
			return nil, err
		}
		return expr, nil
	}

	tok := p.peek()
	return nil, fmt.Errorf("[Parser Error] line %d, col %d: expected expression", tok.Line, tok.Column)
}

// Helper methods for the parser.

func (p *Parser) match(types ...lexer.TokenType) bool {
	for _, t := range types {
		if p.check(t) {
			p.advance()
			return true
		}
	}
	return false
}

func (p *Parser) check(t lexer.TokenType) bool {
	if p.isAtEnd() {
		return false
	}
	return p.peek().Type == t
}

func (p *Parser) advance() lexer.Token {
	if !p.isAtEnd() {
		p.pos++
	}
	return p.previous()
}

func (p *Parser) isAtEnd() bool {
	return p.peek().Type == lexer.TokenEOF
}

func (p *Parser) peek() lexer.Token {
	return p.tokens[p.pos]
}

func (p *Parser) previous() lexer.Token {
	return p.tokens[p.pos-1]
}

func (p *Parser) consume(t lexer.TokenType, msg string) (lexer.Token, error) {
	if p.check(t) {
		return p.advance(), nil
	}
	token := p.peek()
	return lexer.Token{}, fmt.Errorf("[Parser Error] line %d, col %d: %s", token.Line, token.Column, msg)
}

func sourceLocation(token lexer.Token) ast.SourceLocation {
	return ast.SourceLocation{
		Line:   token.Line,
		Column: token.Column,
	}
}
