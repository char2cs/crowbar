package threaddata

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	dataDirMode  = 0o700
	dataFileMode = 0o600
	partialName  = ".partial"
)

func copyTree(
	from string,
	to string,
) (
	copied int64,
	err error,
) {
	err = filepath.WalkDir(from, func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}
		made, err := copyEntry(from, to, path, entry)
		copied += made
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("%s: copy %s: %w", dataScope, from, err)
	}
	return copied, nil
}

func copyEntry(
	from string,
	to string,
	path string,
	entry fs.DirEntry,
) (
	copied int64,
	err error,
) {
	rel, err := filepath.Rel(from, path)
	if err != nil {
		return 0, err
	}
	target := filepath.Join(to, rel)
	if entry.IsDir() {
		return 0, os.MkdirAll(target, dataDirMode)
	}
	if !entry.Type().IsRegular() {
		return 0, nil
	}
	return copyFile(path, target)
}

func copyFile(
	from string,
	to string,
) (
	copied int64,
	err error,
) {
	_, err = os.Lstat(to)
	if err == nil {
		return 0, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return 0, err
	}
	if err := writeBeside(from, to); err != nil {
		return 0, err
	}
	return 1, nil
}

func writeBeside(
	from string,
	to string,
) (
	err error,
) {
	in, err := os.Open(filepath.Clean(from))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, in.Close()) }()
	partial := to + partialName
	out, err := os.OpenFile(filepath.Clean(partial), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, dataFileMode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		return errors.Join(err, out.Close(), os.Remove(partial))
	}
	if err := errors.Join(out.Sync(), out.Close()); err != nil {
		return errors.Join(err, os.Remove(partial))
	}
	return os.Rename(partial, to)
}
