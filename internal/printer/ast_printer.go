package printer

import (
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/S1riyS/compilers-course/internal/ast"
)

// ASTPrinter prints the AST in a tree-like form.
type ASTPrinter struct{}

// Print renders the full program tree.
func (p *ASTPrinter) Print(statements []ast.Statement) {
	p.PrintTo(os.Stdout, statements)
}

// PrintTo renders the full program tree to the provided writer.
func (p *ASTPrinter) PrintTo(w io.Writer, statements []ast.Statement) {
	fmt.Fprintln(w, "Root (Program)")
	for i, st := range statements {
		p.printNode(w, st, "", i == len(statements)-1)
	}
}

func (p *ASTPrinter) printNode(w io.Writer, node any, indent string, isLast bool) {
	if node == nil {
		return
	}

	marker := "├── "
	if isLast {
		marker = "└── "
	}
	childIndent := indent
	if isLast {
		childIndent += "    "
	} else {
		childIndent += "│   "
	}

	switch n := node.(type) {
	case *ast.VarStatement:
		typeSuffix := ""
		if n.TypeName != "" {
			typeSuffix = ": " + n.TypeName
		}
		fmt.Fprintf(w, "%s%sVarStatement: %s%s\n", indent, marker, n.Name, typeSuffix)
		if n.Initializer != nil {
			p.printNode(w, n.Initializer, childIndent, true)
		}
	case *ast.PrintStatement:
		fmt.Fprintf(w, "%s%sPrintStatement\n", indent, marker)
		p.printNode(w, n.Expression, childIndent, true)
	case *ast.IfStatement:
		fmt.Fprintf(w, "%s%sIfStatement\n", indent, marker)
		p.printNode(w, n.Condition, childIndent, false)
		if n.ElseBranch == nil {
			p.printNode(w, n.ThenBranch, childIndent, true)
		} else {
			p.printNode(w, n.ThenBranch, childIndent, false)
			p.printNode(w, n.ElseBranch, childIndent, true)
		}
	case *ast.WhileStatement:
		fmt.Fprintf(w, "%s%sWhileStatement\n", indent, marker)
		p.printNode(w, n.Condition, childIndent, false)
		p.printNode(w, n.Body, childIndent, true)
	case *ast.FunctionStatement:
		fmt.Fprintf(w, "%s%sFunctionStatement: %s(%d params)\n", indent, marker, n.Name, len(n.Params))
		for i, st := range n.Body.Statements {
			p.printNode(w, st, childIndent, i == len(n.Body.Statements)-1)
		}
	case *ast.ReturnStatement:
		if n.Value == nil {
			fmt.Fprintf(w, "%s%sReturnStatement\n", indent, marker)
		} else {
			fmt.Fprintf(w, "%s%sReturnStatement\n", indent, marker)
			p.printNode(w, n.Value, childIndent, true)
		}
	case *ast.BlockStatement:
		fmt.Fprintf(w, "%s%sBlockStatement\n", indent, marker)
		for i, st := range n.Statements {
			p.printNode(w, st, childIndent, i == len(n.Statements)-1)
		}
	case *ast.ExpressionStatement:
		fmt.Fprintf(w, "%s%sExpressionStatement\n", indent, marker)
		p.printNode(w, n.Expression, childIndent, true)
	case *ast.BinaryExpression:
		fmt.Fprintf(w, "%s%sBinaryExpression: %s\n", indent, marker, n.Operator.String())
		p.printNode(w, n.Left, childIndent, false)
		p.printNode(w, n.Right, childIndent, true)
	case *ast.UnaryExpression:
		fmt.Fprintf(w, "%s%sUnaryExpression: %s\n", indent, marker, n.Operator.String())
		p.printNode(w, n.Right, childIndent, true)
	case *ast.AssignExpression:
		fmt.Fprintf(w, "%s%sAssignExpression: %s =\n", indent, marker, n.Name)
		p.printNode(w, n.Value, childIndent, true)
	case *ast.NumberExpression:
		fmt.Fprintf(w, "%s%sNumber: %v\n", indent, marker, n.Value)
	case *ast.StringExpression:
		fmt.Fprintf(w, "%s%sString: %s\n", indent, marker, strconv.Quote(n.Value))
	case *ast.BooleanExpression:
		fmt.Fprintf(w, "%s%sBoolean: %t\n", indent, marker, n.Value)
	case *ast.VariableExpression:
		fmt.Fprintf(w, "%s%sVariable: %s\n", indent, marker, n.Name)
	case *ast.CallExpression:
		fmt.Fprintf(w, "%s%sCallExpression: %s\n", indent, marker, n.Callee)
		for i, arg := range n.Args {
			p.printNode(w, arg, childIndent, i == len(n.Args)-1)
		}
	case *ast.ArrayLiteralExpression:
		fmt.Fprintf(w, "%s%sArrayLiteral (%d elements)\n", indent, marker, len(n.Elements))
		for i, elem := range n.Elements {
			p.printNode(w, elem, childIndent, i == len(n.Elements)-1)
		}
	case *ast.IndexExpression:
		fmt.Fprintf(w, "%s%sIndexExpression\n", indent, marker)
		p.printNode(w, n.Object, childIndent, false)
		p.printNode(w, n.Index, childIndent, true)
	case *ast.IndexAssignExpression:
		fmt.Fprintf(w, "%s%sIndexAssignExpression\n", indent, marker)
		p.printNode(w, n.Object, childIndent, false)
		p.printNode(w, n.Index, childIndent, false)
		p.printNode(w, n.Value, childIndent, true)
	default:
		fmt.Fprintf(w, "%s%sUnknown Node: %T\n", indent, marker, n)
	}
}
