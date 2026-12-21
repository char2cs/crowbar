package payload

import (
	"unicode/utf8"
)

func Caption(
	text string,
) string {
	return cut(text, maxCaption)
}

func cut(
	text string,
	n int,
) string {
	if len(text) <= n {
		return text
	}
	for n > 0 && !utf8.RuneStart(text[n]) {
		n--
	}
	return text[:n]
}
