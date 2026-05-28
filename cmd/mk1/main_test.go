package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunCommandExecutesProgram(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	err := run(
		[]string{"run", "--code", "var x: number = 1; var ok: boolean = true; if (ok) { x = x + 2; } print x;"},
		strings.NewReader(""),
		stdout,
		stderr,
	)
	if err != nil {
		t.Fatalf("run() error = %v, stderr = %s", err, stderr.String())
	}

	if got := stdout.String(); got != "3\n" {
		t.Fatalf("stdout = %q, want %q", got, "3\n")
	}
}

func TestRunCommandWithFunctions(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	src := `
fun add(a, b) {
  return a + b;
}
var x = add(5, 10);
print x;
`
	err := run(
		[]string{"run", "--code", src},
		strings.NewReader(""),
		stdout,
		stderr,
	)
	if err != nil {
		t.Fatalf("run() error = %v, stderr = %s", err, stderr.String())
	}
	if got := stdout.String(); got != "15\n" {
		t.Fatalf("stdout = %q, want %q", got, "15\n")
	}
}

func TestCheckCommandReportsSemanticErrors(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	err := run(
		[]string{"check", "--code", "var x: number = true;"},
		strings.NewReader(""),
		stdout,
		stderr,
	)
	if err == nil {
		t.Fatal("run() error = nil, want semantic failure")
	}

	output := stdout.String()
	if !strings.Contains(output, "Semantic analysis found messages:") {
		t.Fatalf("stdout missing heading: %q", output)
	}
	if !strings.Contains(output, "Cannot initialize variable 'x' of type 'number' with value of type 'boolean'.") {
		t.Fatalf("stdout missing semantic error: %q", output)
	}
}

func TestRunCommandWithArrays(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	src := `
var nums = [10, 20, 30];
print nums[0];
nums[1] = 99;
print nums[1];
print nums[2];
`
	err := run(
		[]string{"run", "--code", src},
		strings.NewReader(""),
		stdout,
		stderr,
	)
	if err != nil {
		t.Fatalf("run() error = %v, stderr = %s", err, stderr.String())
	}
	if got := stdout.String(); got != "10\n99\n30\n" {
		t.Fatalf("stdout = %q, want %q", got, "10\n99\n30\n")
	}
}

func TestASTCompareOptShowsBeforeAndAfter(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	err := run(
		[]string{"ast", "--compare-opt", "--code", `var x: number = 1 + 2;`},
		strings.NewReader(""),
		stdout,
		stderr,
	)
	if err != nil {
		t.Fatalf("run() error = %v, stderr = %s", err, stderr.String())
	}

	out := stdout.String()
	if !strings.Contains(out, "=== AST (before optimization) ===") {
		t.Fatal("missing before section")
	}
	if !strings.Contains(out, "=== AST (after optimization) ===") {
		t.Fatal("missing after section")
	}

	idx := strings.Index(out, "=== AST (after optimization) ===")
	after := out[idx:]
	if !strings.Contains(after, `"Value": 3`) {
		snippet := after
		if len(snippet) > 400 {
			snippet = snippet[:400]
		}
		t.Fatalf("optimized AST should fold initializer to literal 3, got suffix: %q", snippet)
	}
}
