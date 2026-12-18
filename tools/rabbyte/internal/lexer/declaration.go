package lexer

import (
	"bytes"
	"slices"
)

const referenceDirective = "/// <reference "

func Declaration(src []byte) []int {
	directives := leadingDirectives(src)
	return slices.DeleteFunc(Script(src), func(line int) bool {
		return slices.Contains(directives, line)
	})
}

func leadingDirectives(src []byte) (lines []int) {
	for index, text := range bytes.Split(src, []byte("\n")) {
		trimmed := bytes.TrimSpace(text)
		switch {
		case bytes.HasPrefix(trimmed, []byte(referenceDirective)):
			lines = append(lines, index+1)
		case len(trimmed) > 0:
			return lines
		}
	}
	return lines
}
