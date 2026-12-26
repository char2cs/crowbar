package text

import (
	"slices"
	"strings"
)

func HasEmptyArg(argv []string) bool {
	return slices.Contains(argv, "")
}

func CountTemplate(
	argv []string,
	token string,
) (total int) {
	for _, arg := range argv {
		total += strings.Count(arg, token)
	}
	return total
}

func Forbidden(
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
