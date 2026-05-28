package main

import (
	"fmt"

	"github.com/S1riyS/compilers-course/core"
	"github.com/S1riyS/compilers-course/lexer"
)

func main() {
	g := core.NewRandomProgramGenerator()
	code := g.Generate(10)

	fmt.Println("=== СГЕНЕРИРОВАННЫЙ КОД ===")
	fmt.Println(code)
	fmt.Println("===========================")

	l := lexer.New(code)
	tokens, err := l.Tokenize()
	if err != nil {
		panic(err)
	}

	fmt.Println("=== ТОКЕНЫ ===")
	for _, tok := range tokens {
		fmt.Println(tok.String())
	}
}
