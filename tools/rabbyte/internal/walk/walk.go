package walk

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const (
	hiddenPrefix   = "."
	lockSuffix     = ".lock"
	lockYAMLSuffix = "-lock.yaml"
	workflowsDir   = ".github"
	goSuffix       = ".go"
	modulesDir     = "node_modules"
)

func Files(
	roots []string,
	accept func(path string) bool,
) (
	paths []string,
	err error,
) {
	return walkRoots(roots, accept, isPruned)
}

func GoFiles(roots []string) (
	paths []string,
	err error,
) {
	return walkRoots(roots, Suffix(goSuffix), isGoPruned)
}

func walkRoots(
	roots []string,
	accept func(path string) bool,
	pruned func(name string) bool,
) (
	paths []string,
	err error,
) {
	for _, root := range roots {
		var found []string
		err = filepath.WalkDir(root, collector(root, accept, pruned, &found))
		if err != nil {
			return nil, fmt.Errorf("walk %s: %w", root, err)
		}
		paths = append(paths, withoutIgnored(root, found)...)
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
	pruned func(name string) bool,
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
			return visit(root, path, entry, pruned)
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
	pruned func(name string) bool,
) error {
	if path != root && pruned(entry.Name()) {
		return fs.SkipDir
	}
	return nil
}

func isPruned(name string) bool {
	skipped := slices.Contains(skippedNames(), name)
	return skipped || isGoPruned(name)
}

func isGoPruned(name string) bool {
	hidden := strings.HasPrefix(name, hiddenPrefix) && name != workflowsDir
	return hidden || name == modulesDir
}

func skippedNames() []string {
	return []string{"vendor", "testdata", "target", "dist"}
}

func isLockfile(name string) bool {
	return strings.HasSuffix(name, lockSuffix) || strings.HasSuffix(name, lockYAMLSuffix)
}

func withoutIgnored(
	root string,
	paths []string,
) []string {
	visible, ok := gitVisible(root)
	if !ok {
		return paths
	}
	return slices.DeleteFunc(paths, func(path string) bool {
		return !visible[filepath.Clean(path)]
	})
}

func gitVisible(root string) (
	visible map[string]bool,
	ok bool,
) {
	cmd := exec.CommandContext(context.Background(), "git", "-C", root, "ls-files", "-co", "--exclude-standard", "-z", "--", ".")
	out, err := cmd.Output()
	if err != nil {
		return nil, false
	}
	visible = map[string]bool{}
	for _, rel := range bytes.Split(out, []byte{0}) {
		if len(rel) > 0 {
			visible[filepath.Join(root, filepath.FromSlash(string(rel)))] = true
		}
	}
	return visible, true
}
