package semantic

import (
	"github.com/S1riyS/compilers-course/internal/ast"
	"github.com/S1riyS/compilers-course/internal/lexer"
)

// MessageType identifies the severity of a semantic message.
type MessageType string

const (
	MessageError MessageType = "ERROR"
	MessageWarn  MessageType = "WARN"
	MessageInfo  MessageType = "INFO"
)

// Message describes a semantic finding.
type Message struct {
	Type     MessageType
	Text     string
	Location *ast.SourceLocation
}

func (m Message) String() string {
	if m.Location == nil {
		return string(m.Type) + ": " + m.Text
	}
	return string(m.Type) + ": Line " + itoa(m.Location.Line) + ", Col " + itoa(m.Location.Column) + ": " + m.Text
}

// Analyzer performs semantic analysis for the mk1 language.
type Analyzer struct {
	env      *Environment
	messages []Message
}

// NewAnalyzer creates a semantic analyzer.
func NewAnalyzer() *Analyzer {
	return &Analyzer{
		env:      NewEnvironment(nil),
		messages: []Message{},
	}
}

// Analyze processes all top-level statements.
func (a *Analyzer) Analyze(statements []ast.Statement) {
	a.messages = a.messages[:0]
	a.env = NewEnvironment(nil)
	for _, st := range statements {
		a.visitStatement(st)
	}
	a.pushUnusedVariableWarnings(a.env)
}

// Messages returns all semantic messages.
func (a *Analyzer) Messages() []Message {
	return append([]Message(nil), a.messages...)
}

// Errors returns only semantic errors.
func (a *Analyzer) Errors() []string {
	var errors []string
	for _, message := range a.messages {
		if message.Type == MessageError {
			errors = append(errors, message.String())
		}
	}
	return errors
}

// HasErrors reports whether semantic analysis found any errors.
func (a *Analyzer) HasErrors() bool {
	for _, message := range a.messages {
		if message.Type == MessageError {
			return true
		}
	}
	return false
}

func (a *Analyzer) visitStatement(st ast.Statement) {
	switch s := st.(type) {
	case *ast.VarStatement:
		declaredType, ok := a.resolveDeclaredType(s.TypeName, s.TypeLocation, s.Location)
		if s.TypeName != "" && !ok {
			return
		}

		var initializerType ast.PrimitiveTypeName
		hasInitializerType := false
		if s.Initializer != nil {
			initializerType, hasInitializerType = a.visitExpression(s.Initializer)
		}

		var variableType ast.PrimitiveTypeName
		var elementType ast.PrimitiveTypeName
		if ok {
			variableType = declaredType
		} else if hasInitializerType {
			variableType = initializerType
		} else if s.Initializer != nil {
			variableType = ""
		} else {
			a.pushMessage(MessageError, "Variable '"+s.Name+"' requires a type annotation or initializer.", s.Location)
			return
		}

		if s.Initializer != nil {
			elementType = a.arrayElementType(s.Initializer)
		}
		if variableType == ast.PrimitiveArray && elementType == "" && ok && declaredType == ast.PrimitiveArray {
			a.pushMessage(MessageError, "Array variable '"+s.Name+"' requires an initializer with elements or inferred element type.", s.Location)
			return
		}

		if !a.env.DefineVariable(s.Name, variableType, elementType, false, s.Location) {
			a.pushMessage(MessageError, "Variable '"+s.Name+"' is already defined.", s.Location)
			return
		}

		if ok && hasInitializerType && !typesCompatible(declaredType, initializerType) {
			a.pushMessage(
				MessageError,
				"Cannot initialize variable '"+s.Name+"' of type '"+string(declaredType)+"' with value of type '"+string(initializerType)+"'.",
				s.Location,
			)
		}
		if variableType == ast.PrimitiveArray && elementType != "" && hasInitializerType {
			if initElem := a.arrayElementType(s.Initializer); initElem != "" && initElem != elementType {
				a.pushMessage(
					MessageError,
					"Cannot initialize array '"+s.Name+"' with elements of type '"+string(initElem)+"'.",
					s.Location,
				)
			}
		}

		if s.Initializer != nil {
			a.env.InitializeVariable(s.Name)
		}
	case *ast.PrintStatement:
		a.visitExpression(s.Expression)
	case *ast.ExpressionStatement:
		a.visitExpression(s.Expression)
	case *ast.BlockStatement:
		prev := a.env
		a.env = NewEnvironment(prev)
		for _, inner := range s.Statements {
			a.visitStatement(inner)
		}
		a.pushUnusedVariableWarnings(a.env)
		a.env = prev
	case *ast.IfStatement:
		conditionType, ok := a.visitExpression(s.Condition)
		if ok && conditionType != "" && conditionType != ast.PrimitiveBoolean {
			a.pushMessage(MessageError, "if condition must be boolean, got '"+string(conditionType)+"'.", s.Location)
		}

		baseEnv := a.env
		thenEnv := baseEnv.Fork()
		a.env = thenEnv
		a.visitStatement(s.ThenBranch)

		var elseEnv *Environment
		if s.ElseBranch != nil {
			elseEnv = baseEnv.Fork()
			a.env = elseEnv
			a.visitStatement(s.ElseBranch)
		}
		a.env = baseEnv
		a.mergeBranchState(baseEnv, thenEnv, elseEnv)
	case *ast.WhileStatement:
		baseEnv := a.env
		conditionType, ok := a.visitExpression(s.Condition)
		if ok && conditionType != "" && conditionType != ast.PrimitiveBoolean {
			a.pushMessage(MessageError, "while condition must be boolean, got '"+string(conditionType)+"'.", s.Location)
		}

		loopEnv := baseEnv.Fork()
		a.env = loopEnv
		a.visitStatement(s.Body)
		a.env = baseEnv
		a.mergeUsedState(baseEnv, loopEnv)
	case *ast.FunctionStatement:
		if !a.env.DefineFunction(s.Name, len(s.Params), s.Location) {
			a.pushMessage(MessageError, "Function '"+s.Name+"' is already defined.", s.Location)
			return
		}
		prev := a.env
		a.env = NewEnvironment(prev)
		for _, param := range s.Params {
			if !a.env.DefineVariable(param, "", "", true, s.Location) {
				a.pushMessage(MessageError, "Variable '"+param+"' is already defined.", s.Location)
			}
		}
		for _, inner := range s.Body.Statements {
			a.visitStatement(inner)
		}
		a.pushUnusedVariableWarnings(a.env)
		a.env = prev
	case *ast.ReturnStatement:
		if s.Value != nil {
			a.visitExpression(s.Value)
		}
	default:
		location := st.GetLocation()
		a.pushMessage(MessageError, "Unsupported statement type.", location)
	}
}

func (a *Analyzer) visitExpression(expr ast.Expression) (ast.PrimitiveTypeName, bool) {
	switch e := expr.(type) {
	case *ast.NumberExpression:
		return ast.PrimitiveNumber, true
	case *ast.StringExpression:
		return ast.PrimitiveString, true
	case *ast.BooleanExpression:
		return ast.PrimitiveBoolean, true
	case *ast.VariableExpression:
		if !a.env.IsVariableDefined(e.Name) {
			a.pushMessage(MessageError, "Variable '"+e.Name+"' is not defined.", e.Location)
			return "", false
		}
		if !a.env.IsVariableInitialized(e.Name) {
			a.pushMessage(MessageError, "Variable '"+e.Name+"' is not initialized.", e.Location)
		}
		a.env.UseVariable(e.Name)
		return a.env.GetVariableType(e.Name)
	case *ast.AssignExpression:
		valueType, ok := a.visitExpression(e.Value)
		if !a.env.IsVariableDefined(e.Name) {
			a.pushMessage(MessageError, "Variable '"+e.Name+"' is not defined.", e.Location)
			return "", false
		}
		variableType, hasVarType := a.env.GetVariableType(e.Name)
		if ok && hasVarType && variableType != "" && valueType != "" && variableType != valueType {
			a.pushMessage(
				MessageError,
				"Cannot assign value of type '"+string(valueType)+"' to variable '"+e.Name+"' of type '"+string(variableType)+"'.",
				e.Location,
			)
		}
		a.env.InitializeVariable(e.Name)
		return variableType, true
	case *ast.BinaryExpression:
		leftType, leftOK := a.visitExpression(e.Left)
		rightType, rightOK := a.visitExpression(e.Right)
		if !leftOK || !rightOK {
			return "", false
		}
		return a.getBinaryExpressionType(e.Operator, leftType, rightType, e.Location)
	case *ast.UnaryExpression:
		rightType, ok := a.visitExpression(e.Right)
		if !ok {
			return "", false
		}
		if rightType == "" {
			return "", false
		}
		return a.getUnaryExpressionType(e.Operator, rightType, e.Location)
	case *ast.CallExpression:
		if !a.env.IsFunctionDefined(e.Callee) {
			a.pushMessage(MessageError, "Function '"+e.Callee+"' is not defined.", e.Location)
		} else if arity, ok := a.env.GetFunctionArity(e.Callee); ok && arity != len(e.Args) {
			a.pushMessage(
				MessageError,
				"Function '"+e.Callee+"' expects "+itoa(arity)+" argument(s), got "+itoa(len(e.Args))+".",
				e.Location,
			)
		}
		for _, arg := range e.Args {
			a.visitExpression(arg)
		}
		return "", false
	case *ast.ArrayLiteralExpression:
		return a.visitArrayLiteral(e)
	case *ast.IndexExpression:
		return a.visitIndexExpression(e)
	case *ast.IndexAssignExpression:
		return a.visitIndexAssignExpression(e)
	default:
		location := expr.GetLocation()
		a.pushMessage(MessageError, "Unsupported expression type.", location)
		return "", false
	}
}

func (a *Analyzer) resolveDeclaredType(
	typeName string,
	typeLocation *ast.SourceLocation,
	fallback ast.SourceLocation,
) (ast.PrimitiveTypeName, bool) {
	if typeName == "" {
		return "", false
	}

	typ := ast.PrimitiveTypeName(typeName)
	switch typ {
	case ast.PrimitiveNumber, ast.PrimitiveString, ast.PrimitiveBoolean, ast.PrimitiveArray:
		return typ, true
	default:
		location := fallback
		if typeLocation != nil {
			location = *typeLocation
		}
		a.pushMessage(
			MessageError,
			"Unknown type '"+typeName+"'. Expected one of: number, string, boolean, array.",
			location,
		)
		return "", false
	}
}

func (a *Analyzer) visitArrayLiteral(e *ast.ArrayLiteralExpression) (ast.PrimitiveTypeName, bool) {
	if len(e.Elements) == 0 {
		a.pushMessage(MessageError, "Array literal must contain at least one element.", e.Location)
		return "", false
	}

	var elementType ast.PrimitiveTypeName
	for i, elem := range e.Elements {
		typ, ok := a.visitExpression(elem)
		if !ok {
			return "", false
		}
		if typ == "" {
			a.pushMessage(MessageError, "Array element type could not be inferred.", elem.GetLocation())
			return "", false
		}
		if i == 0 {
			elementType = typ
			continue
		}
		if typ != elementType {
			a.pushMessage(
				MessageError,
				"Array elements must have the same type, got '"+string(elementType)+"' and '"+string(typ)+"'.",
				elem.GetLocation(),
			)
			return "", false
		}
	}
	_ = elementType
	return ast.PrimitiveArray, true
}

func (a *Analyzer) visitIndexExpression(e *ast.IndexExpression) (ast.PrimitiveTypeName, bool) {
	objectType, ok := a.visitExpression(e.Object)
	if !ok {
		return "", false
	}
	indexType, indexOK := a.visitExpression(e.Index)
	if !indexOK {
		return "", false
	}
	if indexType != "" && indexType != ast.PrimitiveNumber {
		a.pushMessage(MessageError, "Array index must be a number, got '"+string(indexType)+"'.", e.Index.GetLocation())
		return "", false
	}
	if objectType != ast.PrimitiveArray {
		a.pushMessage(MessageError, "Index operator requires an array, got '"+string(objectType)+"'.", e.Location)
		return "", false
	}
	elementType := a.indexedElementType(e.Object)
	if elementType == "" {
		return "", true
	}
	return elementType, true
}

func (a *Analyzer) visitIndexAssignExpression(e *ast.IndexAssignExpression) (ast.PrimitiveTypeName, bool) {
	objectType, ok := a.visitExpression(e.Object)
	if !ok {
		return "", false
	}
	indexType, indexOK := a.visitExpression(e.Index)
	if !indexOK {
		return "", false
	}
	if indexType != "" && indexType != ast.PrimitiveNumber {
		a.pushMessage(MessageError, "Array index must be a number, got '"+string(indexType)+"'.", e.Index.GetLocation())
		return "", false
	}
	if objectType != ast.PrimitiveArray {
		a.pushMessage(MessageError, "Index assignment requires an array, got '"+string(objectType)+"'.", e.Location)
		return "", false
	}
	valueType, valueOK := a.visitExpression(e.Value)
	if !valueOK {
		return "", false
	}
	elementType := a.indexedElementType(e.Object)
	if elementType != "" && valueType != "" && elementType != valueType {
		a.pushMessage(
			MessageError,
			"Cannot assign value of type '"+string(valueType)+"' to array element of type '"+string(elementType)+"'.",
			e.Location,
		)
	}
	return valueType, true
}

func (a *Analyzer) indexedElementType(object ast.Expression) ast.PrimitiveTypeName {
	if variable, ok := object.(*ast.VariableExpression); ok {
		if elementType, ok := a.env.GetVariableElementType(variable.Name); ok {
			return elementType
		}
	}
	if index, ok := object.(*ast.IndexExpression); ok {
		return a.indexedElementType(index.Object)
	}
	return ""
}

func (a *Analyzer) arrayElementType(expr ast.Expression) ast.PrimitiveTypeName {
	switch e := expr.(type) {
	case *ast.ArrayLiteralExpression:
		if len(e.Elements) == 0 {
			return ""
		}
		typ, ok := a.visitExpression(e.Elements[0])
		if !ok {
			return ""
		}
		return typ
	case *ast.VariableExpression:
		elementType, ok := a.env.GetVariableElementType(e.Name)
		if !ok {
			return ""
		}
		return elementType
	default:
		return ""
	}
}

func typesCompatible(declared, initializer ast.PrimitiveTypeName) bool {
	if declared == initializer {
		return true
	}
	return declared == ast.PrimitiveArray && initializer == ast.PrimitiveArray
}

func (a *Analyzer) pushMessage(messageType MessageType, text string, location ast.SourceLocation) {
	loc := location
	a.messages = append(a.messages, Message{
		Type:     messageType,
		Text:     text,
		Location: &loc,
	})
}

func (a *Analyzer) pushUnusedVariableWarnings(environment *Environment) {
	for name, location := range environment.GetUnusedVariables() {
		a.pushMessage(MessageWarn, "Variable '"+name+"' is unused.", location)
	}
}

func (a *Analyzer) mergeBranchState(baseEnvironment, thenEnvironment, elseEnvironment *Environment) {
	for _, variableName := range baseEnvironment.GetVisibleVariables() {
		initializedInThen := thenEnvironment.IsVariableInitialized(variableName)
		initializedInElse := baseEnvironment.IsVariableInitialized(variableName)
		if elseEnvironment != nil {
			initializedInElse = elseEnvironment.IsVariableInitialized(variableName)
		}
		baseEnvironment.SetVariableInitialized(variableName, initializedInThen && initializedInElse)
	}

	a.mergeUsedState(baseEnvironment, thenEnvironment)
	if elseEnvironment != nil {
		a.mergeUsedState(baseEnvironment, elseEnvironment)
	}
}

func (a *Analyzer) mergeUsedState(baseEnvironment, branchEnvironment *Environment) {
	for _, variableName := range baseEnvironment.GetVisibleVariables() {
		if branchEnvironment.IsVariableUsed(variableName) {
			baseEnvironment.SetVariableUsed(variableName, true)
		}
	}
}

func (a *Analyzer) getBinaryExpressionType(
	operator lexer.TokenType,
	leftType ast.PrimitiveTypeName,
	rightType ast.PrimitiveTypeName,
	location ast.SourceLocation,
) (ast.PrimitiveTypeName, bool) {
	if leftType == "" || rightType == "" {
		return "", false
	}
	switch operator {
	case lexer.TokenPlus, lexer.TokenMinus, lexer.TokenStar, lexer.TokenSlash:
		if leftType != ast.PrimitiveNumber || rightType != ast.PrimitiveNumber {
			a.pushMessage(MessageError, "Operator '"+formatOperator(operator)+"' requires number operands, got '"+string(leftType)+"' and '"+string(rightType)+"'.", location)
			return "", false
		}
		return ast.PrimitiveNumber, true
	case lexer.TokenAnd, lexer.TokenOr:
		if leftType != ast.PrimitiveBoolean || rightType != ast.PrimitiveBoolean {
			a.pushMessage(MessageError, "Operator '"+formatOperator(operator)+"' requires boolean operands, got '"+string(leftType)+"' and '"+string(rightType)+"'.", location)
			return "", false
		}
		return ast.PrimitiveBoolean, true
	case lexer.TokenLt, lexer.TokenLteq, lexer.TokenGt, lexer.TokenGteq:
		if leftType != ast.PrimitiveNumber || rightType != ast.PrimitiveNumber {
			a.pushMessage(MessageError, "Operator '"+formatOperator(operator)+"' requires number operands, got '"+string(leftType)+"' and '"+string(rightType)+"'.", location)
			return "", false
		}
		return ast.PrimitiveBoolean, true
	case lexer.TokenEqEq, lexer.TokenNeq:
		if leftType != rightType {
			a.pushMessage(MessageError, "Operator '"+formatOperator(operator)+"' requires both operands to have the same type, got '"+string(leftType)+"' and '"+string(rightType)+"'.", location)
			return "", false
		}
		return ast.PrimitiveBoolean, true
	default:
		a.pushMessage(MessageError, "Unsupported binary operator '"+formatOperator(operator)+"'.", location)
		return "", false
	}
}

func (a *Analyzer) getUnaryExpressionType(
	operator lexer.TokenType,
	rightType ast.PrimitiveTypeName,
	location ast.SourceLocation,
) (ast.PrimitiveTypeName, bool) {
	switch operator {
	case lexer.TokenMinus:
		if rightType != ast.PrimitiveNumber {
			a.pushMessage(MessageError, "Unary operator '-' requires a number operand, got '"+string(rightType)+"'.", location)
			return "", false
		}
		return ast.PrimitiveNumber, true
	case lexer.TokenExcl:
		if rightType != ast.PrimitiveBoolean {
			a.pushMessage(MessageError, "Unary operator '!' requires a boolean operand, got '"+string(rightType)+"'.", location)
			return "", false
		}
		return ast.PrimitiveBoolean, true
	default:
		a.pushMessage(MessageError, "Unsupported unary operator '"+formatOperator(operator)+"'.", location)
		return "", false
	}
}

func formatOperator(operator lexer.TokenType) string {
	switch operator {
	case lexer.TokenPlus:
		return "+"
	case lexer.TokenMinus:
		return "-"
	case lexer.TokenStar:
		return "*"
	case lexer.TokenSlash:
		return "/"
	case lexer.TokenAnd:
		return "&&"
	case lexer.TokenOr:
		return "||"
	case lexer.TokenLt:
		return "<"
	case lexer.TokenLteq:
		return "<="
	case lexer.TokenGt:
		return ">"
	case lexer.TokenGteq:
		return ">="
	case lexer.TokenEqEq:
		return "=="
	case lexer.TokenNeq:
		return "!="
	case lexer.TokenExcl:
		return "!"
	default:
		return "?"
	}
}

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
