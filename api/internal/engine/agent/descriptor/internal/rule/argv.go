package rule

import (
	"slices"
	"strings"
)

func hasEmptyArg(argv []string) bool {
	return slices.Contains(argv, "")
}

func countTemplate(
	argv []string,
	token string,
) (total int) {
	for _, arg := range argv {
		total += strings.Count(arg, token)
	}
	return total
}

func forbidden(
	argv []string,
	forbid []string,
) (
	flag string,
	found bool,
) {
	for _, arg := range argv {
		if slices.Contains(forbid, arg) {
			return arg, true
		}
	}
	return "", false
}
