package lexer

import (
	"fmt"
)

// Lexer performs lexical analysis of the input string into tokens.
type Lexer struct {
	input  string
	pos    int
	line   int
	column int
}

// New creates a new lexer.
func New(input string) *Lexer {
	return &Lexer{
		input:  input,
		pos:    0,
		line:   1,
		column: 1,
	}
}

// Tokenize returns all tokens in order until EOF.
func (l *Lexer) Tokenize() ([]Token, error) {
	var tokens []Token
	for l.pos < len(l.input) {
		ch := l.peek()

		if isWhitespace(ch) {
			l.next()
			continue
		}

		if isDigit(ch) {
			tokens = append(tokens, l.readNumber())
			continue
		}

		if ch == '"' {
			token, err := l.readString()
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, token)
			continue
		}

		if isLetter(ch) {
			tokens = append(tokens, l.readWord())
			continue
		}

		token, err := l.readOperatorOrPunctuation()
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}

	tokens = append(tokens, Token{
		Type:     TokenEOF,
		Value:    "\x00",
		Position: l.pos,
		Line:     l.line,
		Column:   l.column,
	})
	return tokens, nil
}

func (l *Lexer) readNumber() Token {
	startPos := l.pos
	startLine := l.line
	startCol := l.column

	for isDigit(l.peek()) {
		l.next()
	}

	text := l.input[startPos:l.pos]

	return Token{
		Type:     TokenNumber,
		Value:    text,
		Position: startPos,
		Line:     startLine,
		Column:   startCol,
	}
}

func (l *Lexer) readWord() Token {
	startPos := l.pos
	startLine := l.line
	startCol := l.column

	for isLetterOrDigit(l.peek()) {
		l.next()
	}

	text := l.input[startPos:l.pos]

	if kwType, ok := keywords[text]; ok {
		return Token{
			Type:     kwType,
			Value:    text,
			Position: startPos,
			Line:     startLine,
			Column:   startCol,
		}
	}

	return Token{
		Type:     TokenID,
		Value:    text,
		Position: startPos,
		Line:     startLine,
		Column:   startCol,
	}
}

func (l *Lexer) readString() (Token, error) {
	startPos := l.pos
	startLine := l.line
	startCol := l.column
	l.next()

	value := make([]byte, 0, 16)
	for l.pos < len(l.input) && l.peek() != '"' {
		current := l.next()
		if current == '\\' {
			escaped := l.next()
			switch escaped {
			case '"':
				value = append(value, '"')
			case '\\':
				value = append(value, '\\')
			case 'n':
				value = append(value, '\n')
			case 't':
				value = append(value, '\t')
			default:
				return Token{}, fmt.Errorf("unexpected escape sequence '\\%c' at line %d, column %d", escaped, l.line, l.column-1)
			}
			continue
		}

		if current == '\n' || current == 0 {
			return Token{}, fmt.Errorf("unterminated string literal at line %d, column %d", startLine, startCol)
		}

		value = append(value, current)
	}

	if l.peek() != '"' {
		return Token{}, fmt.Errorf("unterminated string literal at line %d, column %d", startLine, startCol)
	}

	l.next()
	return Token{
		Type:     TokenString,
		Value:    string(value),
		Position: startPos,
		Line:     startLine,
		Column:   startCol,
	}, nil
}

func (l *Lexer) readOperatorOrPunctuation() (Token, error) {
	startPos := l.pos
	startLine := l.line
	startCol := l.column

	// Try two-character operators first.
	if l.pos+1 < len(l.input) {
		two := l.input[l.pos : l.pos+2]
		if op, ok := operators[two]; ok {
			l.next()
			l.next()
			return Token{
				Type:     op,
				Value:    two,
				Position: startPos,
				Line:     startLine,
				Column:   startCol,
			}, nil
		}
	}

	one := string(l.input[l.pos])
	if op, ok := operators[one]; ok {
		l.next()
		return Token{
			Type:     op,
			Value:    one,
			Position: startPos,
			Line:     startLine,
			Column:   startCol,
		}, nil
	}

	bad := l.peek()
	return Token{}, fmt.Errorf("[Lexer Error] unexpected character '%c' at line %d, column %d", bad, startLine, startCol)
}

func (l *Lexer) peek() byte {
	if l.pos >= len(l.input) {
		return 0
	}
	return l.input[l.pos]
}

func (l *Lexer) next() byte {
	if l.pos >= len(l.input) {
		return 0
	}
	ch := l.input[l.pos]
	l.pos++

	if ch == '\n' {
		l.line++
		l.column = 1
	} else {
		l.column++
	}

	return ch
}

var keywords = map[string]TokenType{
	"var":    TokenVar,
	"true":   TokenTrue,
	"false":  TokenFalse,
	"print":  TokenPrint,
	"if":     TokenIf,
	"else":   TokenElse,
	"while":  TokenWhile,
	"fun":    TokenFun,
	"return": TokenReturn,
}

var operators = map[string]TokenType{
	"==": TokenEqEq,
	"!=": TokenNeq,
	"<=": TokenLteq,
	">=": TokenGteq,
	"&&": TokenAnd,
	"||": TokenOr,
	"+":  TokenPlus,
	"-":  TokenMinus,
	"*":  TokenStar,
	"/":  TokenSlash,
	"=":  TokenEq,
	"<":  TokenLt,
	">":  TokenGt,
	"!":  TokenExcl,
	"[":  TokenLBracket,
	"]":  TokenRBracket,
	"(":  TokenLParen,
	")":  TokenRParen,
	"{":  TokenLBrace,
	"}":  TokenRBrace,
	":":  TokenColon,
	";":  TokenSemicolon,
	",":  TokenComma,
}

func isWhitespace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r'
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func isLetter(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
}

func isLetterOrDigit(ch byte) bool {
	return isLetter(ch) || isDigit(ch)
}
