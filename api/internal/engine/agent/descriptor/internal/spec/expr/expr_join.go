package expr

import (
	"strings"
)

func Join(paths ...string) Alternative {
	parts := make([]string, len(paths))
	for index, path := range paths {
		parts[index] = strings.TrimSpace(path)
	}
	return Alternative{parts: parts}
}
