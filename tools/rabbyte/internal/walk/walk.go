package walk

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
)

const (
	hiddenPrefix   = "."
	lockSuffix     = ".lock"
	lockYAMLSuffix = "-lock.yaml"
	workflowsDir   = ".github"
)

func Files(
	roots []string,
	accept func(path string) bool,
) (
	paths []string,
	err error,
) {
	for _, root := range roots {
		err = filepath.WalkDir(root, collector(root, accept, &paths))
		if err != nil {
			return nil, fmt.Errorf("walk %s: %w", root, err)
		}
	}
	slices.Sort(paths)
	return paths, nil
}

func Suffix(suffixes ...string) func(path string) bool {
	return func(path string) bool {
		return slices.ContainsFunc(suffixes, func(suffix string) bool {
			return strings.HasSuffix(path, suffix)
		})
	}
}

func collector(
	root string,
	accept func(path string) bool,
	paths *[]string,
) fs.WalkDirFunc {
	return func(
		path string,
		entry fs.DirEntry,
		err error,
	) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return visit(root, path, entry)
		}
		if accept(path) && !isLockfile(entry.Name()) {
			*paths = append(*paths, path)
		}
		return nil
	}
}

func visit(
	root string,
	path string,
	entry fs.DirEntry,
) error {
	if path != root && isPruned(entry.Name()) {
		return fs.SkipDir
	}
	return nil
}

func isPruned(name string) bool {
	skipped := slices.Contains(skippedNames(), name)
	hidden := strings.HasPrefix(name, hiddenPrefix) && name != workflowsDir
	return skipped || hidden
}

func skippedNames() []string {
	return []string{"vendor", "testdata", "node_modules", "target", "dist"}
}

func isLockfile(name string) bool {
	return strings.HasSuffix(name, lockSuffix) || strings.HasSuffix(name, lockYAMLSuffix)
}
