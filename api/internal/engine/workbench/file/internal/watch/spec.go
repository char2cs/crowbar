package watch

import "slices"

type Spec struct {
	Key            string
	Root           string
	IgnoreGlobs    []string
	IgnorePatterns []string
	Owner          bool
}

func (s Spec) same(
	other Spec,
) bool {
	return s.Root == other.Root &&
		s.Owner == other.Owner &&
		slices.Equal(s.IgnoreGlobs, other.IgnoreGlobs) &&
		slices.Equal(s.IgnorePatterns, other.IgnorePatterns)
}
