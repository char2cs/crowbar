package conform

import "strings"

const ellipsis = "…"

func tail(
	text string,
	limit int,
) string {
	text = strings.TrimSpace(text)
	if len(text) <= limit {
		return text
	}
	return ellipsis + text[len(text)-limit:]
}
