package interpreter

import (
	"fmt"

	"github.com/S1riyS/compilers-course/internal/ast"
)

// Environment stores runtime variables and functions for interpretation.
type Environment struct {
	parent    *Environment
	variables map[string]any
	functions map[string]*ast.FunctionStatement
}

// NewEnvironment creates a runtime environment.
func NewEnvironment(parent *Environment) *Environment {
	return &Environment{
		parent:    parent,
		variables: make(map[string]any),
		functions: make(map[string]*ast.FunctionStatement),
	}
}

// DefineFunction binds a function in the current scope.
func (e *Environment) DefineFunction(name string, fn *ast.FunctionStatement) {
	e.functions[name] = fn
}

// GetFunction resolves a function through the environment chain.
func (e *Environment) GetFunction(name string) (*ast.FunctionStatement, error) {
	if fn, ok := e.functions[name]; ok {
		return fn, nil
	}
	if e.parent != nil {
		return e.parent.GetFunction(name)
	}
	return nil, fmt.Errorf("function %q is not defined", name)
}

// SetVariable defines a variable in the current scope.
func (e *Environment) SetVariable(name string, value any) {
	e.variables[name] = value
}

// AssignVariable updates a variable in the nearest containing scope.
func (e *Environment) AssignVariable(name string, value any) error {
	if _, exists := e.variables[name]; exists {
		e.variables[name] = value
		return nil
	}
	if e.parent != nil {
		return e.parent.AssignVariable(name, value)
	}
	return fmt.Errorf("variable %q is not defined", name)
}

// GetVariable reads a variable from the nearest containing scope.
func (e *Environment) GetVariable(name string) (any, error) {
	if value, exists := e.variables[name]; exists {
		return value, nil
	}
	if e.parent != nil {
		return e.parent.GetVariable(name)
	}
	return nil, fmt.Errorf("variable %q is not defined", name)
}
