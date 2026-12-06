package findingtest

import (
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
)

func Lines(
	findings []finding.Finding,
	root string,
) (lines []string) {
	prefix := filepath.ToSlash(root) + "/"
	for _, found := range findings {
		line := strings.ReplaceAll(filepath.ToSlash(found.String()), prefix, "")
		lines = append(lines, line)
	}
	return lines
}
