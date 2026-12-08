package spec

import "strings"

func Join(paths ...string) ExprAlternative {
	parts := make([]string, len(paths))
	for index, path := range paths {
		parts[index] = strings.TrimSpace(path)
	}
	return ExprAlternative{parts: parts}
}
