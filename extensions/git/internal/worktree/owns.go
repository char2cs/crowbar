package worktree

import (
	"path/filepath"
	"slices"
	"strings"
)

func (s *Service) owns(path string) bool {
	return slices.ContainsFunc(s.roots(), func(root string) bool {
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

func samePath(
	first string,
	second string,
) bool {
	return filepath.Clean(first) == filepath.Clean(second)
}
