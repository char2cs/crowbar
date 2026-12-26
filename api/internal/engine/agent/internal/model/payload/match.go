package payload

import (
	"slices"
	"strings"
)

func (p Payload[E]) Match(
	when map[string][]string,
	parse func(path string) E,
) bool {
	for path, want := range when {
		got, ok := p.Scalar(parse(path))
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
