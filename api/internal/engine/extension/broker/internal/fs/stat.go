package fs

import (
	"fmt"
	"io/fs"
	"os"
)

func (files *Files) Stat(
	scope Scope,
	path string,
) (
	entry Entry,
	err error,
) {
	err = files.with(scope, path, func(
		root *os.Root,
		rel string,
	) error {
		info, statErr := root.Lstat(rel)
		if statErr != nil {
			return fmt.Errorf("fs: stat: %w", statErr)
		}
		entry = entryOf(info)
		return nil
	})
	return entry, err
}

func entryOf(info fs.FileInfo) (entry Entry) {
	return Entry{
		Name:    info.Name(),
		Kind:    kindOf(info.Mode()),
		Size:    info.Size(),
		ModTime: info.ModTime(),
	}
}

func kindOf(mode fs.FileMode) (kind Kind) {
	switch {
	case mode.IsRegular():
		return KindFile
	case mode.IsDir():
		return KindDir
	case mode&fs.ModeSymlink != 0:
		return KindSymlink
	default:
		return KindOther
	}
}
