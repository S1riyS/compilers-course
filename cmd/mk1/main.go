package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/S1riyS/compilers-course/internal/ast"
	"github.com/S1riyS/compilers-course/internal/interpreter"
	"github.com/S1riyS/compilers-course/internal/lexer"
	"github.com/S1riyS/compilers-course/internal/optimizer"
	"github.com/S1riyS/compilers-course/internal/parser"
	"github.com/S1riyS/compilers-course/internal/printer"
	"github.com/S1riyS/compilers-course/internal/semantic"
)

type inputOptions struct {
	code string
	file string
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return usageError()
	}

	command := args[0]

	switch command {
	case "ast":
		fs := flag.NewFlagSet(command, flag.ContinueOnError)
		fs.SetOutput(stderr)

		var options inputOptions
		var compareOptimized bool
		fs.StringVar(&options.code, "code", "", "inline source code")
		fs.StringVar(&options.file, "file", "", "path to source file")
		fs.BoolVar(&compareOptimized, "compare-opt", false, "print JSON AST before optimization and after constant folding")

		if err := fs.Parse(args[1:]); err != nil {
			return err
		}

		source, err := resolveSource(options, stdin)
		if err != nil {
			return err
		}

		programBefore, err := parseSource(source)
		if err != nil {
			return err
		}

		if !compareOptimized {
			return writeIndentedJSON(stdout, programBefore)
		}

		programAfter := optimizer.OptimizeProgram(programBefore)

		fmt.Fprintln(stdout, "=== AST (before optimization) ===")
		if err := writeIndentedJSON(stdout, programBefore); err != nil {
			return err
		}
		fmt.Fprintln(stdout, "=== AST (after optimization) ===")
		return writeIndentedJSON(stdout, programAfter)
	case "tokens":
		fs := flag.NewFlagSet(command, flag.ContinueOnError)
		fs.SetOutput(stderr)

		var options inputOptions
		fs.StringVar(&options.code, "code", "", "inline source code")
		fs.StringVar(&options.file, "file", "", "path to source file")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}

		source, err := resolveSource(options, stdin)
		if err != nil {
			return err
		}
		tokens, err := lexer.New(source).Tokenize()
		if err != nil {
			return err
		}
		for _, token := range tokens {
			fmt.Fprintln(stdout, token.String())
		}
		return nil
	case "tree":
		fs := flag.NewFlagSet(command, flag.ContinueOnError)
		fs.SetOutput(stderr)

		var options inputOptions
		fs.StringVar(&options.code, "code", "", "inline source code")
		fs.StringVar(&options.file, "file", "", "path to source file")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}

		source, err := resolveSource(options, stdin)
		if err != nil {
			return err
		}

		program, err := parseSource(source)
		if err != nil {
			return err
		}
		(&printer.ASTPrinter{}).PrintTo(stdout, program)
		return nil
	case "check":
		fs := flag.NewFlagSet(command, flag.ContinueOnError)
		fs.SetOutput(stderr)

		var options inputOptions
		fs.StringVar(&options.code, "code", "", "inline source code")
		fs.StringVar(&options.file, "file", "", "path to source file")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}

		source, err := resolveSource(options, stdin)
		if err != nil {
			return err
		}

		program, err := parseAndOptimize(source)
		if err != nil {
			return err
		}
		analyzer := semantic.NewAnalyzer()
		analyzer.Analyze(program)
		messages := analyzer.Messages()
		if len(messages) == 0 {
			_, err := fmt.Fprintln(stdout, "Semantic analysis completed successfully. No messages found.")
			return err
		}

		sort.Slice(messages, func(i, j int) bool {
			return severityOrder(messages[i].Type) < severityOrder(messages[j].Type)
		})

		if analyzer.HasErrors() {
			fmt.Fprintln(stdout, "Semantic analysis found messages:")
		} else {
			fmt.Fprintln(stdout, "Semantic analysis completed with messages:")
		}
		for _, message := range messages {
			fmt.Fprintf(stdout, "- [%s] %s\n", message.Type, formatSemanticMessage(message))
		}
		if analyzer.HasErrors() {
			return errors.New("semantic analysis failed")
		}
		return nil
	case "run":
		fs := flag.NewFlagSet(command, flag.ContinueOnError)
		fs.SetOutput(stderr)

		var options inputOptions
		fs.StringVar(&options.code, "code", "", "inline source code")
		fs.StringVar(&options.file, "file", "", "path to source file")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}

		source, err := resolveSource(options, stdin)
		if err != nil {
			return err
		}

		program, err := parseAndOptimize(source)
		if err != nil {
			return err
		}
		analyzer := semantic.NewAnalyzer()
		analyzer.Analyze(program)
		if analyzer.HasErrors() {
			for _, message := range analyzer.Messages() {
				if message.Type == semantic.MessageError {
					fmt.Fprintf(stderr, "[error] %s\n", formatSemanticMessage(message))
				}
			}
			return errors.New("semantic analysis failed")
		}
		return interpreter.New(program, func(values ...any) (int, error) {
			return fmt.Fprintln(stdout, values...)
		}).Run()
	default:
		return usageError()
	}
}

func usageError() error {
	return errors.New(`usage: mk1 <tokens|ast|tree|check|run> [--flags]

  mk1 ast [--compare-opt]  — with --compare-opt, prints AST before and after optimization

General flags per command:
  --code <source>
  --file <path>`)
}

func writeIndentedJSON(w io.Writer, v any) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var tree any
	if err := json.Unmarshal(payload, &tree); err != nil {
		return err
	}
	stripJSONLocations(tree)
	data, err := json.MarshalIndent(tree, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(data))
	return err
}

func stripJSONLocations(v any) {
	switch x := v.(type) {
	case map[string]any:
		delete(x, "Location")
		delete(x, "TypeLocation")
		for _, val := range x {
			stripJSONLocations(val)
		}
	case []any:
		for _, el := range x {
			stripJSONLocations(el)
		}
	}
}

func resolveSource(options inputOptions, stdin io.Reader) (string, error) {
	if options.code != "" {
		return options.code, nil
	}
	if options.file != "" {
		bytes, err := os.ReadFile(options.file)
		if err != nil {
			return "", err
		}
		return string(bytes), nil
	}
	bytes, err := io.ReadAll(stdin)
	if err != nil {
		return "", err
	}
	if len(bytes) == 0 {
		return "", errors.New("no input provided: pass --code, --file, or pipe source via stdin")
	}
	return string(bytes), nil
}

func parseSource(source string) ([]ast.Statement, error) {
	tokens, err := lexer.New(source).Tokenize()
	if err != nil {
		return nil, err
	}
	return parser.New(tokens).Parse()
}

func parseAndOptimize(source string) ([]ast.Statement, error) {
	program, err := parseSource(source)
	if err != nil {
		return nil, err
	}
	return optimizer.OptimizeProgram(program), nil
}

func severityOrder(messageType semantic.MessageType) int {
	switch messageType {
	case semantic.MessageError:
		return 0
	case semantic.MessageWarn:
		return 1
	default:
		return 2
	}
}

func formatSemanticMessage(message semantic.Message) string {
	if message.Location == nil {
		return message.Text
	}
	return fmt.Sprintf("Line %d, Col %d: %s", message.Location.Line, message.Location.Column, message.Text)
}
