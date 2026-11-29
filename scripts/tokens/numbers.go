package main

import (
	"fmt"
	"go/format"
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

// goConstants returns the Go of the numbers after the file's opening, a constant each, formatted as gofmt does.
func goConstants(opening string, numbers []namedNumber) ([]byte, error) {
	var builder strings.Builder
	builder.WriteString(opening)
	for _, named := range numbers {
		name := constantName(named.name)
		fmt.Fprintf(&builder, "\t// %s is %s\n\t%s = %d\n", name, named.about, name, named.number)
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
