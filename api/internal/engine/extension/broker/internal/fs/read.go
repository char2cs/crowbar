package fs

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (files *Files) Read(
	scope brokermodel.Scope,
	path string,
	offset int64,
	length int64,
) (
	data []byte,
	err error,
) {
	if offset < 0 || length < 0 {
		return nil, model.ErrInvalidRange
	}
	if length > brokermodel.MaxReadLength {
		return nil, model.ErrReadTooLarge
	}
	err = files.with(scope, path, func(
		root *os.Root,
		rel string,
	) error {
		data, err = readAt(root, rel, offset, length)
		return err
	})
	return data, err
}

func readAt(
	root *os.Root,
	rel string,
	offset int64,
	length int64,
) (
	data []byte,
	err error,
) {
	file, err := root.Open(rel)
	if err != nil {
		return nil, fmt.Errorf("fs: read: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	buffer := make([]byte, length)
	count, err := file.ReadAt(buffer, offset)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("fs: read: %w", err)
	}
	return buffer[:count], nil
}

func (files *Files) List(
	scope brokermodel.Scope,
	path string,
) (
	entries []brokermodel.Entry,
	err error,
) {
	err = files.with(scope, path, func(
		root *os.Root,
		rel string,
	) error {
		entries, err = readDir(root, rel)
		return err
	})
	return entries, err
}

func readDir(
	root *os.Root,
	rel string,
) (
	entries []brokermodel.Entry,
	err error,
) {
	dir, err := root.Open(rel)
	if err != nil {
		return nil, fmt.Errorf("fs: list: %w", err)
	}
	defer func() { err = errors.Join(err, dir.Close()) }()
	listed, err := dir.ReadDir(-1)
	if err != nil {
		return nil, fmt.Errorf("fs: list: %w", err)
	}
	for _, item := range listed {
		info, infoErr := item.Info()
		if infoErr != nil {
			return nil, fmt.Errorf("fs: list: %w", infoErr)
		}
		entries = append(entries, entryOf(info))
	}
	slices.SortFunc(entries, func(
		left brokermodel.Entry,
		right brokermodel.Entry,
	) int {
		return cmp.Compare(left.Name, right.Name)
	})
	return entries, nil
}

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
