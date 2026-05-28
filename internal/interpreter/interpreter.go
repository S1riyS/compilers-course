package interpreter

import (
	"fmt"

	"github.com/S1riyS/compilers-course/internal/ast"
	"github.com/S1riyS/compilers-course/internal/lexer"
)

// returnValue is used with panic/recover to implement `return` (mirrors the TS reference).
type returnValue struct {
	value any
}

// Interpreter executes a parsed mk1 program.
type Interpreter struct {
	env      *Environment
	program  []ast.Statement
	printlnf func(...any) (int, error)
}

// New creates a new interpreter with a fresh root environment.
func New(program []ast.Statement, printfn func(...any) (int, error)) *Interpreter {
	if printfn == nil {
		printfn = fmt.Println
	}
	return &Interpreter{
		env:      NewEnvironment(nil),
		program:  program,
		printlnf: printfn,
	}
}

// Run executes the whole program.
func (i *Interpreter) Run() error {
	for _, statement := range i.program {
		if err := i.executeStatement(statement, i.env); err != nil {
			return err
		}
	}
	return nil
}

func (i *Interpreter) executeStatement(statement ast.Statement, env *Environment) error {
	switch s := statement.(type) {
	case *ast.FunctionStatement:
		env.DefineFunction(s.Name, s)
		return nil
	case *ast.ReturnStatement:
		var val any
		var err error
		if s.Value != nil {
			val, err = i.evaluateExpression(s.Value, env)
			if err != nil {
				return err
			}
		}
		panic(&returnValue{value: val})
	case *ast.VarStatement:
		var value any
		if s.Initializer != nil {
			evaluated, err := i.evaluateExpression(s.Initializer, env)
			if err != nil {
				return err
			}
			value = evaluated
		}
		env.SetVariable(s.Name, value)
		return nil
	case *ast.PrintStatement:
		value, err := i.evaluateExpression(s.Expression, env)
		if err != nil {
			return err
		}
		_, err = i.printlnf(value)
		return err
	case *ast.ExpressionStatement:
		_, err := i.evaluateExpression(s.Expression, env)
		return err
	case *ast.BlockStatement:
		childEnv := NewEnvironment(env)
		for _, inner := range s.Statements {
			if err := i.executeStatement(inner, childEnv); err != nil {
				return err
			}
		}
		return nil
	case *ast.IfStatement:
		condition, err := i.evaluateExpression(s.Condition, env)
		if err != nil {
			return err
		}
		if condition.(bool) {
			return i.executeStatement(s.ThenBranch, env)
		}
		if s.ElseBranch != nil {
			return i.executeStatement(s.ElseBranch, env)
		}
		return nil
	case *ast.WhileStatement:
		for {
			condition, err := i.evaluateExpression(s.Condition, env)
			if err != nil {
				return err
			}
			if !condition.(bool) {
				return nil
			}
			if err := i.executeStatement(s.Body, env); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unsupported statement type %T", statement)
	}
}

func (i *Interpreter) executeFunctionBody(stmts []ast.Statement, env *Environment) (result any, err error) {
	defer func() {
		if r := recover(); r != nil {
			if rv, ok := r.(*returnValue); ok {
				result = rv.value
				err = nil
				return
			}
			panic(r)
		}
	}()
	for _, st := range stmts {
		if err := i.executeStatement(st, env); err != nil {
			return nil, err
		}
	}
	return nil, nil
}

func (i *Interpreter) evaluateExpression(expression ast.Expression, env *Environment) (any, error) {
	switch e := expression.(type) {
	case *ast.NumberExpression:
		return e.Value, nil
	case *ast.StringExpression:
		return e.Value, nil
	case *ast.BooleanExpression:
		return e.Value, nil
	case *ast.VariableExpression:
		return env.GetVariable(e.Name)
	case *ast.UnaryExpression:
		right, err := i.evaluateExpression(e.Right, env)
		if err != nil {
			return nil, err
		}
		switch e.Operator {
		case lexer.TokenMinus:
			return -right.(float64), nil
		case lexer.TokenExcl:
			return !right.(bool), nil
		default:
			return nil, fmt.Errorf("unsupported unary operator %s", e.Operator.String())
		}
	case *ast.BinaryExpression:
		left, err := i.evaluateExpression(e.Left, env)
		if err != nil {
			return nil, err
		}
		right, err := i.evaluateExpression(e.Right, env)
		if err != nil {
			return nil, err
		}
		switch e.Operator {
		case lexer.TokenPlus:
			return left.(float64) + right.(float64), nil
		case lexer.TokenMinus:
			return left.(float64) - right.(float64), nil
		case lexer.TokenStar:
			return left.(float64) * right.(float64), nil
		case lexer.TokenSlash:
			return left.(float64) / right.(float64), nil
		case lexer.TokenLt:
			return left.(float64) < right.(float64), nil
		case lexer.TokenLteq:
			return left.(float64) <= right.(float64), nil
		case lexer.TokenGt:
			return left.(float64) > right.(float64), nil
		case lexer.TokenGteq:
			return left.(float64) >= right.(float64), nil
		case lexer.TokenEqEq:
			return left == right, nil
		case lexer.TokenNeq:
			return left != right, nil
		case lexer.TokenAnd:
			return left.(bool) && right.(bool), nil
		case lexer.TokenOr:
			return left.(bool) || right.(bool), nil
		default:
			return nil, fmt.Errorf("unsupported binary operator %s", e.Operator.String())
		}
	case *ast.AssignExpression:
		value, err := i.evaluateExpression(e.Value, env)
		if err != nil {
			return nil, err
		}
		if err := env.AssignVariable(e.Name, value); err != nil {
			return nil, err
		}
		return value, nil
	case *ast.CallExpression:
		fn, err := env.GetFunction(e.Callee)
		if err != nil {
			return nil, err
		}
		args := make([]any, len(e.Args))
		for j, arg := range e.Args {
			v, err := i.evaluateExpression(arg, env)
			if err != nil {
				return nil, err
			}
			args[j] = v
		}
		callEnv := NewEnvironment(env)
		for j, param := range fn.Params {
			var val any
			if j < len(args) {
				val = args[j]
			}
			callEnv.SetVariable(param, val)
		}
		return i.executeFunctionBody(fn.Body.Statements, callEnv)
	case *ast.ArrayLiteralExpression:
		values := make([]any, len(e.Elements))
		for j, elem := range e.Elements {
			v, err := i.evaluateExpression(elem, env)
			if err != nil {
				return nil, err
			}
			values[j] = v
		}
		return values, nil
	case *ast.IndexExpression:
		return i.evaluateIndexRead(e, env)
	case *ast.IndexAssignExpression:
		return i.evaluateIndexWrite(e, env)
	default:
		return nil, fmt.Errorf("unsupported expression type %T", expression)
	}
}

func (i *Interpreter) evaluateIndexRead(e *ast.IndexExpression, env *Environment) (any, error) {
	object, err := i.evaluateExpression(e.Object, env)
	if err != nil {
		return nil, err
	}
	arr, err := asArray(object, e.Location)
	if err != nil {
		return nil, err
	}
	index, err := i.evaluateArrayIndex(e.Index, env)
	if err != nil {
		return nil, err
	}
	if index < 0 || index >= len(arr) {
		return nil, fmt.Errorf("array index %d out of bounds (length %d)", index, len(arr))
	}
	return arr[index], nil
}

func (i *Interpreter) evaluateIndexWrite(e *ast.IndexAssignExpression, env *Environment) (any, error) {
	object, err := i.evaluateExpression(e.Object, env)
	if err != nil {
		return nil, err
	}
	arr, err := asArray(object, e.Location)
	if err != nil {
		return nil, err
	}
	index, err := i.evaluateArrayIndex(e.Index, env)
	if err != nil {
		return nil, err
	}
	if index < 0 || index >= len(arr) {
		return nil, fmt.Errorf("array index %d out of bounds (length %d)", index, len(arr))
	}
	value, err := i.evaluateExpression(e.Value, env)
	if err != nil {
		return nil, err
	}
	arr[index] = value
	if err := i.assignArray(e.Object, arr, env); err != nil {
		return nil, err
	}
	return value, nil
}

func (i *Interpreter) evaluateArrayIndex(indexExpr ast.Expression, env *Environment) (int, error) {
	indexValue, err := i.evaluateExpression(indexExpr, env)
	if err != nil {
		return 0, err
	}
	indexFloat, ok := indexValue.(float64)
	if !ok {
		return 0, fmt.Errorf("array index must be a number, got %T", indexValue)
	}
	if indexFloat != float64(int(indexFloat)) {
		return 0, fmt.Errorf("array index must be an integer, got %v", indexFloat)
	}
	return int(indexFloat), nil
}

func (i *Interpreter) assignArray(object ast.Expression, arr []any, env *Environment) error {
	switch target := object.(type) {
	case *ast.VariableExpression:
		return env.AssignVariable(target.Name, arr)
	case *ast.IndexExpression:
		parent, err := i.evaluateExpression(target.Object, env)
		if err != nil {
			return err
		}
		parentArr, err := asArray(parent, target.Location)
		if err != nil {
			return err
		}
		index, err := i.evaluateArrayIndex(target.Index, env)
		if err != nil {
			return err
		}
		if index < 0 || index >= len(parentArr) {
			return fmt.Errorf("array index %d out of bounds (length %d)", index, len(parentArr))
		}
		parentArr[index] = arr
		return i.assignArray(target.Object, parentArr, env)
	default:
		return fmt.Errorf("invalid array assignment target")
	}
}

func asArray(value any, location ast.SourceLocation) ([]any, error) {
	arr, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("expected array at line %d, col %d", location.Line, location.Column)
	}
	return arr, nil
}
