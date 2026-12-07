package process

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

func workdir(
	dir string,
	roots []string,
) (
	resolved string,
	err error,
) {
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("process: working directory %q: %w", dir, ErrNotAbsolute)
	}
	resolved, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return "", fmt.Errorf("process: resolve working directory %q: %w", dir, err)
	}
	if !slices.ContainsFunc(roots, func(root string) bool { return contains(root, resolved) }) {
		return "", fmt.Errorf("process: working directory %q: %w", dir, ErrOutsideRoots)
	}
	return resolved, nil
}

func contains(
	root string,
	dir string,
) (
	inside bool,
) {
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(canonical, dir)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
