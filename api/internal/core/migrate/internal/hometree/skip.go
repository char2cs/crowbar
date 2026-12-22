package hometree

import (
	"io/fs"
	"path/filepath"
)

const homeLockName = ".lock"

func IsHomeLock(
	root string,
	path string,
	entry fs.DirEntry,
) bool {
	return path == filepath.Join(root, homeLockName) && !entry.IsDir()
}

func NoSkip(
	string,
	string,
	fs.DirEntry,
) bool {
	return false
}
