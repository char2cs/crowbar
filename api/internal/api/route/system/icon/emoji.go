package icon

import (
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

const asciiMax = 127

func IsSingleEmoji(
	s string,
) bool {
	if s == "" || !hasSingleGrapheme(s) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(s)
	isNotLetter := !unicode.IsLetter(r)
	isNonASCII := r > asciiMax
	return r != utf8.RuneError && (isNotLetter || isNonASCII)
}

func hasSingleGrapheme(
	s string,
) bool {
	g := uniseg.NewGraphemes(s)
	return g.Next() && !g.Next()
}
