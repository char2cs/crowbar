package walk

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"slices"
)

const (
	gitBinary    = "git"
	gitDirFlag   = "-C"
	nulSeparator = "\x00"
)

func lsFilesArgs(root string) []string {
	return []string{gitDirFlag, root, "ls-files", "-co", "--exclude-standard", "-z", "--", "."}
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
	cmd := exec.CommandContext(context.Background(), gitBinary, lsFilesArgs(root)...)
	out, err := cmd.Output()
	if err != nil {
		return nil, false
	}
	visible = map[string]bool{}
	for _, rel := range bytes.Split(out, []byte(nulSeparator)) {
		if len(rel) > 0 {
			visible[filepath.Join(root, filepath.FromSlash(string(rel)))] = true
		}
	}
	return visible, true
}
