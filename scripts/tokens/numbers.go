package main

import (
	"fmt"
	"go/format"
	"strconv"
	"strings"
)

// scriptClosing closes a script module's numbers object, read only.
const scriptClosing = "} as const;\n"

// namedNumber is a token number a face's code reads as a constant, in the unit its file says.
type namedNumber struct {
	name   string
	about  string
	number uint
}

// goConstant is a constant of a generated Go file: its token's name, what it is for, and the Go expression of its
// value.
type goConstant struct {
	name       string
	about      string
	expression string
}

// goConstants returns the Go of the numbers after the file's opening, a constant each, formatted as gofmt does.
func goConstants(opening string, numbers []namedNumber) ([]byte, error) {
	constants := make([]goConstant, 0, len(numbers))
	for _, named := range numbers {
		constants = append(constants, goConstant{name: named.name, about: named.about, expression: strconv.FormatUint(uint64(named.number), decimal)})
	}
	return goConstantBlock(opening, constants)
}

// goConstantBlock returns the Go of constants after the file's opening, which opens their block, formatted as gofmt
// does.
func goConstantBlock(opening string, constants []goConstant) ([]byte, error) {
	var builder strings.Builder
	builder.WriteString(opening)
	for _, constant := range constants {
		name := constantName(constant.name)
		fmt.Fprintf(&builder, "\t// %s is %s\n\t%s = %s\n", name, constant.about, name, constant.expression)
	}
	builder.WriteString(")\n")
	formatted, err := format.Source([]byte(builder.String()))
	if err != nil {
		return nil, fmt.Errorf("format the generated constants: %w", err)
	}
	return formatted, nil
}

// scriptNumbers returns the page's module of the numbers after its opening, each a property.
func scriptNumbers(opening string, numbers []namedNumber) []byte {
	var builder strings.Builder
	builder.WriteString(opening)
	for _, named := range numbers {
		fmt.Fprintf(&builder, "  /** %s */\n  %s: %d,\n", named.about, scriptName(named.name), named.number)
	}
	builder.WriteString(scriptClosing)
	return []byte(builder.String())
}
