package contract

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
)

const parentDir = ".."

func resolveExisting(
	paths folderport.FoldersPaths,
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
	base, err := resolveExisting(paths, parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(base, filepath.Base(path)), nil
}

func within(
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
