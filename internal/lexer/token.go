package lexer

// TokenType describes the kind of token.
type TokenType int

const (
	// Literals and identifiers.
	TokenNumber TokenType = iota
	TokenID
	TokenString
	TokenTrue
	TokenFalse
	TokenVar

	// Keywords.
	TokenPrint
	TokenIf
	TokenElse
	TokenWhile
	TokenFun
	TokenReturn

	// Operators.
	TokenPlus  // +
	TokenMinus // -
	TokenStar  // *
	TokenSlash // /
	TokenEq    // =
	TokenEqEq  // ==
	TokenExcl  // !
	TokenNeq   // !=
	TokenLt    // <
	TokenGt    // >
	TokenLteq  // <=
	TokenGteq  // >=
	TokenAnd   // &&
	TokenOr    // ||

	// Grouping and punctuation.
	TokenComma     // ,
	TokenLBracket  // [
	TokenRBracket  // ]
	TokenLParen    // (
	TokenRParen    // )
	TokenLBrace    // {
	TokenRBrace    // }
	TokenColon     // :
	TokenSemicolon // ;

	// End of input.
	TokenEOF
)

// Token represents a single lexical token.
type Token struct {
	Type     TokenType
	Value    string
	Position int
	Line     int
	Column   int
}

func (t Token) String() string {
	return "[" + itoa(t.Line) + ":" + itoa(t.Column) + "] " + "Token(" + t.Type.String() + ", '" + t.Value + "')"
}

// String returns a human-readable name for the token type.
func (tt TokenType) String() string {
	switch tt {
	case TokenNumber:
		return "NUMBER"
	case TokenID:
		return "ID"
	case TokenString:
		return "STRING"
	case TokenTrue:
		return "TRUE"
	case TokenFalse:
		return "FALSE"
	case TokenVar:
		return "VAR"
	case TokenPrint:
		return "PRINT"
	case TokenIf:
		return "IF"
	case TokenElse:
		return "ELSE"
	case TokenWhile:
		return "WHILE"
	case TokenFun:
		return "FUN"
	case TokenReturn:
		return "RETURN"
	case TokenPlus:
		return "PLUS"
	case TokenMinus:
		return "MINUS"
	case TokenStar:
		return "STAR"
	case TokenSlash:
		return "SLASH"
	case TokenEq:
		return "EQ"
	case TokenEqEq:
		return "EQEQ"
	case TokenExcl:
		return "EXCL"
	case TokenNeq:
		return "NEQ"
	case TokenLt:
		return "LT"
	case TokenGt:
		return "GT"
	case TokenLteq:
		return "LTEQ"
	case TokenGteq:
		return "GTEQ"
	case TokenAnd:
		return "AND"
	case TokenOr:
		return "OR"
	case TokenComma:
		return "COMMA"
	case TokenLBracket:
		return "LBRACKET"
	case TokenRBracket:
		return "RBRACKET"
	case TokenLParen:
		return "LPAREN"
	case TokenRParen:
		return "RPAREN"
	case TokenLBrace:
		return "LBRACE"
	case TokenRBrace:
		return "RBRACE"
	case TokenColon:
		return "COLON"
	case TokenSemicolon:
		return "SEMICOLON"
	case TokenEOF:
		return "EOF"
	default:
		return "UNKNOWN"
	}
}

// Small helper to avoid importing strconv into every String() implementation.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
