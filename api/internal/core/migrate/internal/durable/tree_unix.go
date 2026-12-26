//go:build !windows

package durable

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

const (
	gitDirEntry  = ".git"
	walSuffix    = "-wal"
	sharedSuffix = "-shm"
)

func SyncTree(
	root string,
) error {
	err := filepath.WalkDir(root, func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		return syncVisited(root, path, entry, walkErr)
	})
	if err != nil {
		return fmt.Errorf("migrate: sync tree %s: %w", root, err)
	}
	return nil
}

func syncVisited(
	root string,
	path string,
	entry fs.DirEntry,
	walkErr error,
) error {
	if walkErr != nil {
		return passOver(root, path, walkErr)
	}
	if entry.IsDir() {
		return syncDirectory(root, path)
	}
	if !entry.Type().IsRegular() {
		return nil
	}
	if lockedByDatabase(path) {
		return nil
	}
	return passOver(root, path, flushEntry(path))
}

func syncDirectory(
	root string,
	path string,
) error {
	if path != root && exists(filepath.Join(path, gitDirEntry)) {
		return filepath.SkipDir
	}
	return passOver(root, path, flushEntry(path))
}

func passOver(
	root string,
	path string,
	err error,
) error {
	if path == root {
		return err
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if errors.Is(err, fs.ErrPermission) {
		return nil
	}
	return err
}

func lockedByDatabase(
	path string,
) bool {
	if strings.HasSuffix(path, sharedSuffix) {
		return true
	}
	return exists(path+walSuffix) || exists(path+sharedSuffix)
}

func exists(
	path string,
) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func flushEntry(
	path string,
) error {
	handle, err := os.Open(filepath.Clean(path))
	if err != nil {
		return err
	}
	if err := unix.Fsync(int(handle.Fd())); err != nil {
		return errors.Join(fmt.Errorf("sync %s: %w", path, err), handle.Close())
	}
	return handle.Close()
}
