package witbind

import (
	"slices"
	"strings"
	"unicode"
)

const (
	genWordSeparator = "-"
	genSafeSuffix    = "Value"
	genSnakeJoin     = "_"
)

func genReservedWords() []string {
	return []string{
		"break", "case", "chan", "const", "continue", "default", "defer", "else",
		"fallthrough", "for", "func", "go", "goto", "if", "import", "interface",
		"map", "package", "range", "return", "select", "struct", "switch", "type",
		"var", "ctx", "a", "in", "out", "v", "err", "ptr", "n", "h", "st", "p",
	}
}

func genExported(name string) string {
	var builder strings.Builder
	for _, word := range strings.Split(name, genWordSeparator) {
		builder.WriteString(genUpperFirst(word))
	}
	return builder.String()
}

func genUpperFirst(word string) string {
	runes := []rune(word)
	if len(runes) == 0 {
		return word
	}
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func genLocal(name string) string {
	exported := genExported(name)
	runes := []rune(exported)
	if len(runes) == 0 {
		return exported
	}
	runes[0] = unicode.ToLower(runes[0])
	local := string(runes)
	if slices.Contains(genReservedWords(), local) {
		return local + genSafeSuffix
	}
	return local
}

func genSnake(name string) string {
	return strings.ReplaceAll(name, genWordSeparator, genSnakeJoin)
}
