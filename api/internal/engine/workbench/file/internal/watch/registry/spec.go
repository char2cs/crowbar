package registry

import "slices"

type Spec struct {
	Key            string
	Root           string
	IgnoreGlobs    []string
	IgnorePatterns []string
}

func (s Spec) same(
	other Spec,
) bool {
	return s.Root == other.Root &&
		slices.Equal(s.IgnoreGlobs, other.IgnoreGlobs) &&
		slices.Equal(s.IgnorePatterns, other.IgnorePatterns)
}
