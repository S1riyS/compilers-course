package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/S1riyS/compilers-course/core"
	"github.com/S1riyS/compilers-course/interpreter"
	"github.com/S1riyS/compilers-course/lexer"
	"github.com/S1riyS/compilers-course/parser"
	"github.com/S1riyS/compilers-course/printer"
	"github.com/S1riyS/compilers-course/semantic"
)

func main() {
	g := core.NewRandomProgramGenerator()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("Press Enter to generate a new program or 'q' to quit.")
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		line = strings.TrimSpace(strings.ToLower(line))
		if line == "q" {
			break
		}

		code := g.Generate(10)
		fmt.Println(code)

		l := lexer.New(code)
		tokens, err := l.Tokenize()
		if err != nil {
			fmt.Printf("Lexer error: %v\n", err)
			continue
		}
		p := parser.New(tokens)
		prog, err := p.Parse()
		if err != nil {
			fmt.Printf("Parser error: %v\n", err)
			continue
		}

		fmt.Printf("Successfully parsed: %d top-level statements.\n", len(prog))

		astPrinter := &printer.ASTPrinter{}
		astPrinter.Print(prog)

		analyzer := semantic.NewAnalyzer()
		analyzer.Analyze(prog)

		if len(analyzer.Messages()) > 0 {
			fmt.Println("Semantic analysis messages:")
			for _, message := range analyzer.Messages() {
				fmt.Printf("- %s\n", message.String())
			}
		} else {
			fmt.Println("Semantic analysis completed successfully, no errors found.")
		}

		if analyzer.HasErrors() {
			continue
		}

		if err := interpreter.New(prog, fmt.Println).Run(); err != nil {
			fmt.Printf("Runtime error: %v\n", err)
		}
	}
}
