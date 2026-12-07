package mapping

import (
	"slices"
	"strings"
)

func Match(
	doc map[string]any,
	when map[string][]string,
) bool {
	for path, want := range when {
		got, ok := Scalar(doc, Paths(path))
		if !ok || !inSet(got, want) {
			return false
		}
	}
	return true
}

func inSet(
	got string,
	want []string,
) bool {
	return slices.ContainsFunc(want, func(option string) bool {
		return got == strings.TrimSpace(option)
	})
}
