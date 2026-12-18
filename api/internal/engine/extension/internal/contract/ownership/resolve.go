package ownership

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
)

const parentDir = ".."

func ResolveExisting(
	paths Paths,
	path string,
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
	base, err := ResolveExisting(paths, parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(base, filepath.Base(path)), nil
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
