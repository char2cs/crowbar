package termscreen

import (
	"strings"
	"unicode"
)

func squeeze(
	text string,
) string {
	var squeezed strings.Builder
	squeezed.Grow(len(text))
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			squeezed.WriteRune(unicode.ToLower(r))
		}
	}
	return squeezed.String()
}
