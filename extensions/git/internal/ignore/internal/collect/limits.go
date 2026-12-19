package collect

import (
	"fmt"
)

const (
	maxPatterns     = 1000
	maxPatternBytes = 1024
	maxTotalBytes   = 64 * 1024
)

func Overflow(patterns []string) (reason string) {
	if len(patterns) > maxPatterns {
		return fmt.Sprintf("more than %d ignore patterns", maxPatterns)
	}
	total := 0
	for _, pattern := range patterns {
		if len(pattern) > maxPatternBytes {
			return fmt.Sprintf("an ignore pattern is longer than %d bytes", maxPatternBytes)
		}
		total += len(pattern)
	}
	if total > maxTotalBytes {
		return fmt.Sprintf("ignore patterns exceed %d bytes", maxTotalBytes)
	}
	return ""
}
