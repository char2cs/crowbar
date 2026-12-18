package provider

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

const prunedDirPrefix = "path-"

func ProviderCLIs() []string {
	return []string{"claude", "codex", "hermes"}
}

func FakesDir() string {
	return os.Getenv(sandbox.EnvFakes)
}

func IsolatePath(
	parent string,
	missing []string,
) (
	path string,
	err error,
) {
	entries := pathEntries(missing)
	kept := make([]string, 0, len(entries))
	for index, entry := range entries {
		pruned, pruneErr := prunedDir(parent, strconv.Itoa(index), entry.dir, entry.hidden)
		if pruneErr != nil {
			return "", fmt.Errorf("isolate path: %w", pruneErr)
		}
		kept = append(kept, pruned)
	}
	return strings.Join(kept, string(filepath.ListSeparator)), nil
}

func pathEntries(
	missing []string,
) (
	entries []pathEntry,
) {
	if fakes := FakesDir(); fakes != "" {
		entries = append(entries, pathEntry{dir: fakes, hidden: missing})
	}
	hostHidden := slices.Concat(ProviderCLIs(), missing)
	for _, dir := range filepath.SplitList(os.Getenv(sandbox.EnvPath)) {
		entries = append(entries, pathEntry{dir: dir, hidden: hostHidden})
	}
	return entries
}

func PrunePath(
	parent string,
	missing []string,
) (
	path string,
	err error,
) {
	dirs := filepath.SplitList(sandbox.ProviderPath())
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
	if err = os.MkdirAll(pruned, sandbox.DirMode); err != nil {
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
