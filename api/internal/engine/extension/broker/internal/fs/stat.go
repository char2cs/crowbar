package fs

import (
	"fmt"
	"io/fs"
	"os"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
)

func (files *Files) Stat(
	scope brokermodel.Scope,
	path string,
) (
	entry brokermodel.Entry,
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

func entryOf(info fs.FileInfo) (entry brokermodel.Entry) {
	return brokermodel.Entry{
		Name:    info.Name(),
		Kind:    kindOf(info.Mode()),
		Size:    info.Size(),
		ModTime: info.ModTime(),
	}
}

func kindOf(mode fs.FileMode) (kind brokermodel.Kind) {
	switch {
	case mode.IsRegular():
		return brokermodel.KindFile
	case mode.IsDir():
		return brokermodel.KindDir
	case mode&fs.ModeSymlink != 0:
		return brokermodel.KindSymlink
	default:
		return brokermodel.KindOther
	}
}
