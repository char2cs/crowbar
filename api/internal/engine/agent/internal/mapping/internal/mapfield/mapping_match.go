package mapfield

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func Match(
	doc map[string]any,
	when map[string][]string,
) bool {
	for path, want := range when {
		got, ok := Scalar(doc, descriptor.Paths(path))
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
