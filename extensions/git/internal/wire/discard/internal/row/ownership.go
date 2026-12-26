package row

import (
	"path/filepath"
	"slices"
	"strings"

	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

type Ownership struct {
	Roots port.Roots
}

func (o Ownership) Owns(path string) bool {
	return slices.ContainsFunc(o.Roots(), func(root string) bool {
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
