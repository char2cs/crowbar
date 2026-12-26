package hometree

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func ResolveRoot(
	dir string,
) (
	root string,
	found bool,
	err error,
) {
	_, err = os.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return dir, false, nil
	}
	if err != nil {
		return dir, false, err
	}
	root, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return dir, false, err
	}
	return root, true, nil
}
