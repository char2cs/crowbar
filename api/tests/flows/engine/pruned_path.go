package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const prunedDirPrefix = "path-"

func PrunePath(
	parent string,
	missing []string,
) (
	path string,
	err error,
) {
	dirs := filepath.SplitList(providerPath())
	kept := make([]string, 0, len(dirs))
	for index, dir := range dirs {
		pruned, pruneErr := prunedDir(parent, strconv.Itoa(index), dir, missing)
		if pruneErr != nil {
			return "", fmt.Errorf("prune path: %w", pruneErr)
		}
		kept = append(kept, pruned)
	}
	return strings.Join(kept, string(filepath.ListSeparator)), nil
}

func prunedDir(
	parent string,
	slot string,
	dir string,
	missing []string,
) (
	pruned string,
	err error,
) {
	if !slices.ContainsFunc(missing, func(name string) bool { return holds(dir, name) }) {
		return dir, nil
	}
	pruned = filepath.Join(parent, prunedDirPrefix+slot)
	if err = os.MkdirAll(pruned, dirMode); err != nil {
		return "", fmt.Errorf("create %s: %w", pruned, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", dir, err)
	}
	for _, entry := range entries {
		if slices.Contains(missing, entry.Name()) {
			continue
		}
		if err = os.Symlink(filepath.Join(dir, entry.Name()), filepath.Join(pruned, entry.Name())); err != nil {
			return "", fmt.Errorf("link %s: %w", entry.Name(), err)
		}
	}
	return pruned, nil
}

func holds(
	dir string,
	name string,
) bool {
	_, err := os.Lstat(filepath.Join(dir, name))
	return err == nil
}
