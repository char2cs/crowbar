package commit

import (
	"strings"
)

const maxDerivedTitle = 60

func DeriveTitle(
	prompt string,
) string {
	for _, line := range strings.Split(prompt, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if runes := []rune(line); len(runes) > maxDerivedTitle {
			return strings.TrimSpace(string(runes[:maxDerivedTitle])) + "…"
		}
		return line
	}
	return ""
}
