package commit

import (
	"regexp"
	"strings"
)

const maxDerivedTitle = 60

var headingMark = regexp.MustCompile(`^#{1,6}\s+`)

func DeriveTitle(
	prompt string,
) string {
	for _, line := range strings.Split(prompt, "\n") {
		line = headingMark.ReplaceAllString(strings.TrimSpace(line), "")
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
