package file

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/tree"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch"
)

type skipFunc func(
	root string,
	patterns []string,
) watch.Matcher

func (f skipFunc) Skip(
	root string,
	patterns []string,
) watch.Matcher {
	return f(root, patterns)
}

func ignoreSkip(
	root string,
	patterns []string,
) watch.Matcher {
	return tree.NewIgnoreMatcher([]tree.IgnoreSource{{Base: root, Lines: patterns}})
}
