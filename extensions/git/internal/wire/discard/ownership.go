package discard

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type ownership struct {
	roots worktree.Roots
}

func (o ownership) Owns(path string) bool {
	return slices.ContainsFunc(o.roots(), func(root string) bool {
		return under(path, root)
	})
}

func under(
	path string,
	root string,
) bool {
	if path == "" || root == "" {
		return false
	}
	prefix := strings.TrimRight(filepath.Clean(root), "/") + "/"
	return strings.HasPrefix(filepath.Clean(path), prefix)
}
