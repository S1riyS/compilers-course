package semantic

import (
	"testing"

	"github.com/S1riyS/compilers-course/internal/ast"
	"github.com/S1riyS/compilers-course/internal/lexer"
	"github.com/S1riyS/compilers-course/internal/parser"
)

func TestAnalyzerDetectsFlowAndTypeErrors(t *testing.T) {
	program := parseProgram(t, `
var x: number;
if (true) {
    x = 1;
}
print x;
var y: string = "ok";
y = 5;
`)

	analyzer := NewAnalyzer()
	analyzer.Analyze(program)

	messages := analyzer.Messages()
	if len(messages) == 0 {
		t.Fatalf("Analyze() produced no messages")
	}

	assertContainsMessage(t, messages, MessageError, "Variable 'x' is not initialized.")
	assertContainsMessage(t, messages, MessageError, "Cannot assign value of type 'number' to variable 'y' of type 'string'.")
}

func TestAnalyzerArrayIndexAndAssignment(t *testing.T) {
	program := parseProgram(t, `
var nums = [1, 2, 3];
print nums[0];
nums[1] = 10;
nums[2] = true;
`)

	analyzer := NewAnalyzer()
	analyzer.Analyze(program)

	assertContainsMessage(t, analyzer.Messages(), MessageError,
		"Cannot assign value of type 'boolean' to array element of type 'number'.")
}

func TestAnalyzerWarnsAboutUnusedVariables(t *testing.T) {
	program := parseProgram(t, `var x: number = 1;`)

	analyzer := NewAnalyzer()
	analyzer.Analyze(program)

	assertContainsMessage(t, analyzer.Messages(), MessageWarn, "Variable 'x' is unused.")
}

func parseProgram(t *testing.T, source string) []ast.Statement {
	t.Helper()
	tokens, err := lexer.New(source).Tokenize()
	if err != nil {
		t.Fatalf("Tokenize() error = %v", err)
	}
	parsed, err := parser.New(tokens).Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	return parsed
}

func assertContainsMessage(t *testing.T, messages []Message, messageType MessageType, text string) {
	t.Helper()
	for _, message := range messages {
		if message.Type == messageType && message.Text == text {
			return
		}
	}
	t.Fatalf("did not find %s message %q in %#v", messageType, text, messages)
}
