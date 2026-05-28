package ast

// Statement is the base interface for all statements.
type Statement interface {
	isStatement()
	GetLocation() SourceLocation
}

// ExpressionStatement wraps an expression as a statement.
type ExpressionStatement struct {
	Expression Expression
	Location   SourceLocation
}

func (*ExpressionStatement) isStatement()                  {}
func (s *ExpressionStatement) GetLocation() SourceLocation { return s.Location }

// PrintStatement is a `print expr;` statement.
type PrintStatement struct {
	Expression Expression
	Location   SourceLocation
}

func (*PrintStatement) isStatement()                  {}
func (s *PrintStatement) GetLocation() SourceLocation { return s.Location }

// VarStatement is a variable declaration `var name = initializer;`.
type VarStatement struct {
	Name         string
	TypeName     string
	Initializer  Expression // may be nil
	Location     SourceLocation
	TypeLocation *SourceLocation
}

func (*VarStatement) isStatement()                  {}
func (s *VarStatement) GetLocation() SourceLocation { return s.Location }

// BlockStatement is a block `{ stmts... }`.
type BlockStatement struct {
	Statements []Statement
	Location   SourceLocation
}

func (*BlockStatement) isStatement()                  {}
func (s *BlockStatement) GetLocation() SourceLocation { return s.Location }

// IfStatement is `if (cond) thenBranch else elseBranch`.
type IfStatement struct {
	Condition  Expression
	ThenBranch Statement
	ElseBranch Statement // may be nil
	Location   SourceLocation
}

func (*IfStatement) isStatement()                  {}
func (s *IfStatement) GetLocation() SourceLocation { return s.Location }

// WhileStatement is `while (cond) body`.
type WhileStatement struct {
	Condition Expression
	Body      Statement
	Location  SourceLocation
}

func (*WhileStatement) isStatement()                  {}
func (s *WhileStatement) GetLocation() SourceLocation { return s.Location }

// FunctionStatement is `fun name(params) { body }`.
type FunctionStatement struct {
	Name     string
	Params   []string
	Body     *BlockStatement
	Location SourceLocation
}

func (*FunctionStatement) isStatement()                  {}
func (s *FunctionStatement) GetLocation() SourceLocation { return s.Location }

// ReturnStatement is `return expr;` or `return;`.
type ReturnStatement struct {
	Value    Expression // may be nil
	Location SourceLocation
}

func (*ReturnStatement) isStatement()                  {}
func (s *ReturnStatement) GetLocation() SourceLocation { return s.Location }
