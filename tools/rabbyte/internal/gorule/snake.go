package gorule

import (
	"strings"
	"unicode"
)

func Snake(name string) string {
	runes := []rune(name)
	var builder strings.Builder
	for index, current := range runes {
		if startsWord(runes, index) {
			builder.WriteRune('_')
		}
		builder.WriteRune(unicode.ToLower(current))
	}
	return builder.String()
}

func startsWord(
	runes []rune,
	index int,
) bool {
	if index == 0 || !unicode.IsUpper(runes[index]) {
		return false
	}
	if !unicode.IsUpper(runes[index-1]) {
		return true
	}
	return index+1 < len(runes) && unicode.IsLower(runes[index+1])
}
