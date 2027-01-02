package commit

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	maxDerivedTitle  = 60
	maxHeadingLevels = 6
)

func DeriveTitle(
	prompt string,
) string {
	for _, line := range strings.Split(thread.Spoken(prompt), "\n") {
		line = dropHeadingMark(strings.TrimSpace(line))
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

func dropHeadingMark(
	line string,
) string {
	rest := strings.TrimLeft(line, "#")
	title := strings.TrimLeft(rest, " \t")
	marks := len(line) - len(rest)
	isHeading := marks > 0 && marks <= maxHeadingLevels && len(title) < len(rest)
	if !isHeading {
		return line
	}
	return title
}
