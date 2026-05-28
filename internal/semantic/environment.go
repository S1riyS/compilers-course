package semantic

import "github.com/S1riyS/compilers-course/internal/ast"

// FunctionInfo records arity for semantic checks.
type FunctionInfo struct {
	Arity    int
	Location ast.SourceLocation
}

// VariableState keeps semantic information for a single declared variable.
type VariableState struct {
	Initialized bool
	Used        bool
	Type        ast.PrimitiveTypeName
	ElementType ast.PrimitiveTypeName // element type for array variables
	Location    ast.SourceLocation
}

// Environment holds variable state within a lexical scope.
type Environment struct {
	parent    *Environment
	variables map[string]*VariableState
	functions map[string]*FunctionInfo
}

// NewEnvironment creates a scope. Pass nil for the global scope.
func NewEnvironment(parent *Environment) *Environment {
	return &Environment{
		parent:    parent,
		variables: make(map[string]*VariableState),
		functions: make(map[string]*FunctionInfo),
	}
}

// DefineVariable registers a variable in this scope.
// Returns false if it is already defined in this scope.
func (e *Environment) DefineVariable(
	name string,
	typ ast.PrimitiveTypeName,
	elementType ast.PrimitiveTypeName,
	initialized bool,
	location ast.SourceLocation,
) bool {
	if _, exists := e.variables[name]; exists {
		return false
	}
	e.variables[name] = &VariableState{
		Initialized: initialized,
		Used:        false,
		Type:        typ,
		ElementType: elementType,
		Location:    location,
	}
	return true
}

// IsVariableDefined returns true if the variable is defined in this or any parent scope.
func (e *Environment) IsVariableDefined(name string) bool {
	if _, exists := e.variables[name]; exists {
		return true
	}
	if e.parent != nil {
		return e.parent.IsVariableDefined(name)
	}
	return false
}

// IsVariableInitialized reports whether a variable has definitely been initialized.
func (e *Environment) IsVariableInitialized(name string) bool {
	if variable, exists := e.variables[name]; exists {
		return variable.Initialized
	}
	if e.parent != nil {
		return e.parent.IsVariableInitialized(name)
	}
	return false
}

// InitializeVariable marks a variable as initialized.
func (e *Environment) InitializeVariable(name string) {
	if variable, exists := e.variables[name]; exists {
		variable.Initialized = true
		return
	}
	if e.parent != nil {
		e.parent.InitializeVariable(name)
	}
}

// UseVariable marks a variable as used.
func (e *Environment) UseVariable(name string) {
	if variable, exists := e.variables[name]; exists {
		variable.Used = true
		return
	}
	if e.parent != nil {
		e.parent.UseVariable(name)
	}
}

// IsVariableUsed reports whether a variable was used in this environment chain.
func (e *Environment) IsVariableUsed(name string) bool {
	if variable, exists := e.variables[name]; exists {
		return variable.Used
	}
	if e.parent != nil {
		return e.parent.IsVariableUsed(name)
	}
	return false
}

// GetVariableType returns the declared/inferred type of a variable.
func (e *Environment) GetVariableType(name string) (ast.PrimitiveTypeName, bool) {
	if variable, exists := e.variables[name]; exists {
		return variable.Type, true
	}
	if e.parent != nil {
		return e.parent.GetVariableType(name)
	}
	return "", false
}

// GetVariableElementType returns the element type of an array variable.
func (e *Environment) GetVariableElementType(name string) (ast.PrimitiveTypeName, bool) {
	if variable, exists := e.variables[name]; exists {
		if variable.Type == ast.PrimitiveArray && variable.ElementType != "" {
			return variable.ElementType, true
		}
		return "", false
	}
	if e.parent != nil {
		return e.parent.GetVariableElementType(name)
	}
	return "", false
}

// GetUnusedVariables returns all currently unused variables declared in this scope.
func (e *Environment) GetUnusedVariables() map[string]ast.SourceLocation {
	unused := make(map[string]ast.SourceLocation)
	for name, variable := range e.variables {
		if !variable.Used {
			unused[name] = variable.Location
		}
	}
	return unused
}

// GetVisibleVariables returns names visible from the current scope.
func (e *Environment) GetVisibleVariables() []string {
	seen := make(map[string]struct{})
	var result []string
	if e.parent != nil {
		for _, name := range e.parent.GetVisibleVariables() {
			if _, exists := seen[name]; exists {
				continue
			}
			seen[name] = struct{}{}
			result = append(result, name)
		}
	}
	for name := range e.variables {
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		result = append(result, name)
	}
	return result
}

// Fork clones the environment chain for branch analysis.
func (e *Environment) Fork() *Environment {
	var parent *Environment
	if e.parent != nil {
		parent = e.parent.Fork()
	}
	forked := NewEnvironment(parent)
	for name, variable := range e.variables {
		state := *variable
		forked.variables[name] = &state
	}
	return forked
}

// SetVariableInitialized overrides initialization state.
func (e *Environment) SetVariableInitialized(name string, initialized bool) {
	if variable, exists := e.variables[name]; exists {
		variable.Initialized = initialized
		return
	}
	if e.parent != nil {
		e.parent.SetVariableInitialized(name, initialized)
	}
}

// SetVariableUsed overrides usage state.
func (e *Environment) SetVariableUsed(name string, used bool) {
	if variable, exists := e.variables[name]; exists {
		variable.Used = used
		return
	}
	if e.parent != nil {
		e.parent.SetVariableUsed(name, used)
	}
}

// DefineFunction registers a function in this scope. Returns false if already defined here.
func (e *Environment) DefineFunction(name string, arity int, location ast.SourceLocation) bool {
	if _, exists := e.functions[name]; exists {
		return false
	}
	e.functions[name] = &FunctionInfo{Arity: arity, Location: location}
	return true
}

// IsFunctionDefined reports whether a function exists in this scope chain.
func (e *Environment) IsFunctionDefined(name string) bool {
	if _, exists := e.functions[name]; exists {
		return true
	}
	if e.parent != nil {
		return e.parent.IsFunctionDefined(name)
	}
	return false
}

// GetFunctionArity returns the parameter count, or (-1, false) if not found.
func (e *Environment) GetFunctionArity(name string) (int, bool) {
	if info, exists := e.functions[name]; exists {
		return info.Arity, true
	}
	if e.parent != nil {
		return e.parent.GetFunctionArity(name)
	}
	return -1, false
}
