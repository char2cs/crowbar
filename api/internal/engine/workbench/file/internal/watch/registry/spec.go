package registry

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
)

type Spec struct {
	Key            string
	Root           string
	IgnoreGlobs    []string
	IgnorePatterns []string
	Report         model.Report
}

func (s Spec) same(
	other Spec,
) bool {
	return s.Root == other.Root &&
		s.Report == other.Report &&
		slices.Equal(s.IgnoreGlobs, other.IgnoreGlobs) &&
		slices.Equal(s.IgnorePatterns, other.IgnorePatterns)
}
