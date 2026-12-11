package mcp

import (
	"fmt"
	"strings"
)

func normalizeBreaks(
	s string,
) string {
	if !strings.ContainsRune(s, '\r') {
		return s
	}
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

func indentBody(
	body string,
	indent string,
) string {
	return strings.ReplaceAll(normalizeBreaks(body), "\n", "\n"+indent)
}

func truncateBody(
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
