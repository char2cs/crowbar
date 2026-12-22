package ownership

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
)

const (
	parentDir = ".."
	maxLinks  = 40
)

func ResolveExisting(
	paths folderport.FoldersPaths,
	path string,
) (
	resolved string,
	err error,
) {
	hops := maxLinks
	return resolveWithin(paths, path, &hops)
}

func resolveWithin(
	paths folderport.FoldersPaths,
	path string,
	hops *int,
) (
	resolved string,
	err error,
) {
	resolved, err = paths.EvalSymlinks(path)
	if err == nil {
		return resolved, nil
	}
	parent := filepath.Dir(path)
	if !errors.Is(err, fs.ErrNotExist) || parent == path {
		return "", err
	}
	base, err := resolveWithin(paths, parent, hops)
	if err != nil {
		return "", err
	}
	entry := filepath.Join(base, filepath.Base(path))
	target, err := paths.Readlink(entry)
	if errors.Is(err, fs.ErrNotExist) {
		return entry, nil
	}
	if err != nil {
		return "", err
	}
	return followDangling(paths, base, target, hops)
}

func followDangling(
	paths folderport.FoldersPaths,
	base string,
	target string,
	hops *int,
) (
	resolved string,
	err error,
) {
	if *hops == 0 {
		return "", fmt.Errorf("contract: resolve %s: %w", target, syscall.ELOOP)
	}
	*hops--
	volume := filepath.VolumeName(target)
	if filepath.IsAbs(target) {
		base = volume + string(filepath.Separator)
	}
	resolved = base
	for name := range strings.SplitSeq(target[len(volume):], string(filepath.Separator)) {
		resolved, err = resolveWithin(paths, filepath.Join(resolved, name), hops)
		if err != nil {
			return "", err
		}
	}
	return resolved, nil
}

func Within(
	root string,
	path string,
) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	escapes := relative == parentDir || strings.HasPrefix(relative, parentDir+string(filepath.Separator))
	return !escapes
}
