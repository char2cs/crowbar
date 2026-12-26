package hometree

import (
	"io/fs"
	"path/filepath"
)

type Stats struct {
	Files       int
	Bytes       int64
	Unsupported error
}

func Scan(
	dir string,
) (
	stats Stats,
	err error,
) {
	root, found, err := ResolveRoot(dir)
	if err != nil || !found {
		return stats, err
	}
	err = filepath.WalkDir(root, func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		return stats.visit(root, path, entry, walkErr)
	})
	return stats, err
}

func Size(
	path string,
) int64 {
	stats, err := Scan(path)
	if err != nil {
		return 0
	}
	return stats.Bytes
}

func (s *Stats) visit(
	root string,
	path string,
	entry fs.DirEntry,
	walkErr error,
) error {
	if walkErr != nil {
		return walkErr
	}
	if entry.IsDir() || IsHomeLock(root, path, entry) {
		return nil
	}
	if !entry.Type().IsRegular() {
		if s.Unsupported == nil {
			s.Unsupported = Unsupported(path, entry.Type())
		}
		return nil
	}
	info, err := entry.Info()
	if err != nil {
		return err
	}
	s.Files++
	s.Bytes += info.Size()
	return nil
}
