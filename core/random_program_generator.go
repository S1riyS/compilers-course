package core

import (
	"math/rand"
	"strings"
	"time"
)

// RandomProgramGenerator generates random programs in our toy language.
type RandomProgramGenerator struct {
	rnd        *rand.Rand
	varNames   []string
	declared   []string
	mathOps    []string
	compareOps []string
	logicOps   []string
}

// NewRandomProgramGenerator creates a generator with a seeded random source.
func NewRandomProgramGenerator() *RandomProgramGenerator {
	src := rand.NewSource(time.Now().UnixNano())
	return &RandomProgramGenerator{
		rnd:      rand.New(src),
		varNames: []string{"x", "y", "z", "alpha", "beta", "count", "total", "index", "sum"},
		declared: make([]string, 0),
		mathOps:  []string{"+", "-", "*", "/"},
		compareOps: []string{
			"==", "!=", "<", ">", "<=", ">=",
		},
		logicOps: []string{"&&", "||"},
	}
}

// Generate creates a random program with the given number of top-level statements.
func (g *RandomProgramGenerator) Generate(statementCount int) string {
	g.declared = g.declared[:0]
	var b strings.Builder

	// Declare a few variables at the beginning so there is something to work with.
	for i := 0; i < 3; i++ {
		b.WriteString(g.generateVarDeclaration(0))
		b.WriteByte('\n')
	}

	g.generateBlock(&b, statementCount, 0)

	return b.String()
}

func (g *RandomProgramGenerator) generateBlock(b *strings.Builder, count, indentLevel int) {
	indent := strings.Repeat(" ", indentLevel*4)

	for i := 0; i < count; i++ {
		stmtType := g.rnd.Intn(5)

		// Limit if/while nesting depth to keep code from getting too deep.
		if indentLevel > 2 && stmtType > 2 {
			stmtType = g.rnd.Intn(3)
		}

		switch stmtType {
		case 0: // variable declaration
			b.WriteString(g.generateVarDeclaration(indentLevel))
			b.WriteByte('\n')
		case 1: // assignment
			if len(g.declared) > 0 {
				b.WriteString(indent)
				b.WriteString(g.getRandomVar())
				b.WriteString(" = ")
				b.WriteString(g.generateExpression())
				b.WriteString(";\n")
			} else {
				b.WriteString(g.generateVarDeclaration(indentLevel))
				b.WriteByte('\n')
			}
		case 2: // print statement
			b.WriteString(indent)
			b.WriteString("print ")
			b.WriteString(g.generateExpression())
			b.WriteString(";\n")
		case 3: // if / else
			b.WriteString(indent)
			b.WriteString("if (")
			b.WriteString(g.generateCondition())
			b.WriteString(") {\n")

			g.generateBlock(b, g.rnd.Intn(3)+1, indentLevel+1)

			if g.rnd.Float64() > 0.5 {
				b.WriteString(indent)
				b.WriteString("} else {\n")
				g.generateBlock(b, g.rnd.Intn(2)+1, indentLevel+1)
			}
			b.WriteString(indent)
			b.WriteString("}\n")

		case 4: // while loop
			b.WriteString(indent)
			b.WriteString("while (")
			b.WriteString(g.generateCondition())
			b.WriteString(") {\n")

			g.generateBlock(b, g.rnd.Intn(3)+1, indentLevel+1)

			b.WriteString(indent)
			b.WriteString("}\n")
		}
	}
}

func (g *RandomProgramGenerator) generateVarDeclaration(indentLevel int) string {
	indent := strings.Repeat(" ", indentLevel*4)
	name := g.varNames[g.rnd.Intn(len(g.varNames))]

	already := false
	for _, v := range g.declared {
		if v == name {
			already = true
			break
		}
	}
	if !already {
		g.declared = append(g.declared, name)
	}

	return indent + "var " + name + " = " + g.generateExpression() + ";"
}

func (g *RandomProgramGenerator) generateExpression() string {
	if g.rnd.Float64() > 0.6 || len(g.declared) == 0 {
		return itoa(g.rnd.Intn(99) + 1)
	}

	if g.rnd.Float64() > 0.5 {
		return g.getRandomVar()
	}

	left := ""
	if g.rnd.Float64() > 0.5 {
		left = g.getRandomVar()
	} else {
		left = itoa(g.rnd.Intn(99) + 1)
	}

	right := ""
	if g.rnd.Float64() > 0.5 {
		right = g.getRandomVar()
	} else {
		right = itoa(g.rnd.Intn(99) + 1)
	}

	op := g.mathOps[g.rnd.Intn(len(g.mathOps))]
	return left + " " + op + " " + right
}

func (g *RandomProgramGenerator) generateCondition() string {
	left := g.getRandomVarOrNumber()
	right := g.getRandomVarOrNumber()
	comp := g.compareOps[g.rnd.Intn(len(g.compareOps))]

	cond := left + " " + comp + " " + right

	if g.rnd.Float64() > 0.7 {
		logic := g.logicOps[g.rnd.Intn(len(g.logicOps))]
		exLeft := g.getRandomVarOrNumber()
		exRight := g.getRandomVarOrNumber()
		exComp := g.compareOps[g.rnd.Intn(len(g.compareOps))]
		cond = "(" + cond + ") " + logic + " (" + exLeft + " " + exComp + " " + exRight + ")"
	}

	return cond
}

func (g *RandomProgramGenerator) getRandomVar() string {
	if len(g.declared) == 0 {
		return "1"
	}
	return g.declared[g.rnd.Intn(len(g.declared))]
}

func (g *RandomProgramGenerator) getRandomVarOrNumber() string {
	if len(g.declared) > 0 && g.rnd.Float64() > 0.5 {
		return g.getRandomVar()
	}
	return itoa(g.rnd.Intn(99) + 1)
}

// itoa is a tiny local int-to-string helper (no extra dependencies).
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
