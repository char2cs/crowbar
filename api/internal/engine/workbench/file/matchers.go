package file

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/tree"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch"
)

type matchers struct{}

func (matchers) Skip(
	root string,
	patterns []string,
) watch.Matcher {
	return tree.NewIgnoreMatcher([]tree.IgnoreSource{{Base: root, Lines: patterns}})
}
