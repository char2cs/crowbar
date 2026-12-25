package fs

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/argument"
)

func (files *jail) Read(
	scope tree.Scope,
	path string,
	offset int64,
	length int64,
) (
	data []byte,
	err error,
) {
	if offset < 0 || length < 0 {
		return nil, argument.ErrInvalidRange
	}
	if length > tree.MaxReadLength {
		return nil, argument.ErrReadTooLarge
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

func (files *jail) List(
	scope tree.Scope,
	path string,
) (
	entries []tree.Entry,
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
	entries []tree.Entry,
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
		left tree.Entry,
		right tree.Entry,
	) int {
		return cmp.Compare(left.Name, right.Name)
	})
	return entries, nil
}

func (files *jail) Stat(
	scope tree.Scope,
	path string,
) (
	entry tree.Entry,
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
		entry, statErr = asNamed(path, entryOf(info))
		return statErr
	})
	return entry, err
}

func asNamed(
	path string,
	reached tree.Entry,
) (
	entry tree.Entry,
	err error,
) {
	info, err := os.Lstat(filepath.Clean(path))
	if err != nil {
		return tree.Entry{}, fmt.Errorf("fs: stat: %w", err)
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return entryOf(info), nil
	}
	return reached, nil
}

func entryOf(info fs.FileInfo) (entry tree.Entry) {
	return tree.Entry{
		Name:    info.Name(),
		Kind:    kindOf(info.Mode()),
		Size:    info.Size(),
		ModTime: info.ModTime(),
	}
}

func kindOf(mode fs.FileMode) (kind tree.Kind) {
	switch {
	case mode.IsRegular():
		return tree.KindFile
	case mode.IsDir():
		return tree.KindDir
	case mode&fs.ModeSymlink != 0:
		return tree.KindSymlink
	default:
		return tree.KindOther
	}
}
