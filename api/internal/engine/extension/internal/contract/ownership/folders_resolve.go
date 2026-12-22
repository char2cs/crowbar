package ownership

import (
	"cmp"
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
	return resolveEntry(paths, filepath.Join(base, filepath.Base(path)), hops)
}

func resolveEntry(
	paths folderport.FoldersPaths,
	entry string,
	hops *int,
) (
	resolved string,
	err error,
) {
	resolved, err = paths.EvalSymlinks(entry)
	if err == nil {
		return resolved, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	target, err := paths.Readlink(entry)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.EINVAL) {
		return entry, nil
	}
	if err != nil {
		return "", err
	}
	return followDangling(paths, filepath.Dir(entry), target, hops)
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
	rest := target[len(volume):]
	if strings.HasPrefix(rest, string(filepath.Separator)) {
		base = cmp.Or(volume, filepath.VolumeName(base)) + string(filepath.Separator)
	}
	resolved = base
	for name := range strings.SplitSeq(rest, string(filepath.Separator)) {
		resolved, err = resolveEntry(paths, filepath.Join(resolved, name), hops)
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
