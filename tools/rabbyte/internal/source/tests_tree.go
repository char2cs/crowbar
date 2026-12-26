package source

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const gitMarker = ".git"

func testsRoots() []string {
	return []string{"api/tests/", "extensions/git/tests/"}
}

func UnderTestsRoot(relative string) bool {
	slashed := strings.TrimPrefix(filepath.ToSlash(relative), "./")
	return slices.ContainsFunc(testsRoots(), func(root string) bool {
		return strings.HasPrefix(slashed, root)
	})
}

func repoRelative(path string) string {
	if !filepath.IsAbs(path) {
		return path
	}
	for dir := filepath.Dir(path); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, gitMarker)); err != nil {
			continue
		}
		relative, err := filepath.Rel(dir, path)
		if err != nil {
			return path
		}
		return relative
	}
	return path
}
