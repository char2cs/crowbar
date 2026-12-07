package file

import "github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/tree"

func NewIgnoreMatcher(
	sources []IgnoreSource,
) *IgnoreMatcher {
	return tree.NewIgnoreMatcher(sources)
}

func DefaultExcludeNames() []string {
	return tree.DefaultExcludeNames()
}
