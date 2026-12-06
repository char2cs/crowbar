package discover

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
)

const (
	lockSuffix     = ".lock"
	lockYAMLSuffix = "-lock.yaml"
)

func Files(
	roots []string,
	accept func(path string) bool,
) (
	paths []string,
	err error,
) {
	for _, root := range roots {
		err = filepath.WalkDir(root, collector(accept, &paths))
		if err != nil {
			return nil, fmt.Errorf("walk %s: %w", root, err)
		}
	}
	slices.Sort(paths)
	return paths, nil
}

func collector(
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
			return visitDir(entry.Name())
		}
		if accept(path) && !isLockfile(entry.Name()) {
			*paths = append(*paths, path)
		}
		return nil
	}
}

func visitDir(name string) error {
	if slices.Contains([]string{"node_modules", "target", "dist", "vendor", "testdata", ".git"}, name) {
		return fs.SkipDir
	}
	return nil
}

func isLockfile(name string) bool {
	return strings.HasSuffix(name, lockSuffix) || strings.HasSuffix(name, lockYAMLSuffix)
}
