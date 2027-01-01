package spec

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func (d *Descriptor) Name() string {
	if d.DisplayName != "" {
		return d.DisplayName
	}
	words := strings.FieldsFunc(d.ID, separatesWords)
	for i, word := range words {
		first, size := utf8.DecodeRuneInString(word)
		words[i] = string(unicode.ToUpper(first)) + word[size:]
	}
	return strings.Join(words, " ")
}

func separatesWords(
	letter rune,
) bool {
	return letter == '-' || letter == '_'
}
