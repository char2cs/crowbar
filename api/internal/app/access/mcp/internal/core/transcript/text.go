package transcript

import (
	"fmt"
	"strings"
)

func NormalizeBreaks(
	s string,
) string {
	if !strings.ContainsRune(s, '\r') {
		return s
	}
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

func IndentBody(
	body string,
	indent string,
) string {
	return strings.ReplaceAll(NormalizeBreaks(body), "\n", "\n"+indent)
}

func TruncateBody(
	body string,
	limit int,
) string {
	if len(body) <= limit {
		return body
	}
	runes := []rune(body)
	if len(runes) <= limit {
		return body
	}
	return fmt.Sprintf("%s… [shortened; %d characters not shown]", string(runes[:limit]), len(runes)-limit)
}
