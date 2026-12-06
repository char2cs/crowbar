package walk

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
)

const hiddenPrefix = "."

func Files(
	root string,
	suffixes ...string,
) (
	paths []string,
	err error,
) {
	err = filepath.WalkDir(root, collector(root, suffixes, &paths))
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", root, err)
	}
	return paths, nil
}

func collector(
	root string,
	suffixes []string,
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
		if matches(entry.Name(), suffixes) {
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
	name := entry.Name()
	skipped := slices.Contains(skippedNames(), name)
	hidden := strings.HasPrefix(name, hiddenPrefix)
	pruned := skipped || hidden
	if path != root && pruned {
		return fs.SkipDir
	}
	return nil
}

func skippedNames() []string {
	return []string{"vendor", "testdata", "node_modules", "target"}
}

func matches(
	name string,
	suffixes []string,
) bool {
	return slices.ContainsFunc(suffixes, func(suffix string) bool {
		return strings.HasSuffix(name, suffix)
	})
}
