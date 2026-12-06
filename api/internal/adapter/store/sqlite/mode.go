package sqlite

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	ownerFileMode  fs.FileMode = 0o600
	groupOtherBits fs.FileMode = 0o077
	memoryPath                 = ":memory:"
	filePrefix                 = "file:"
	shmSuffix                  = "-shm"
)

func OwnerOnly(
	path string,
) error {
	if isVirtual(path) {
		return nil
	}
	created, err := createOwned(path)
	if err != nil || !created {
		return err
	}
	for _, p := range []string{path, path + walSuffix, path + shmSuffix} {
		if err := narrow(p); err != nil {
			return err
		}
	}
	return nil
}

func isVirtual(
	path string,
) bool {
	inMemory := path == "" || path == memoryPath
	return inMemory || strings.HasPrefix(path, filePrefix)
}

func createOwned(
	path string,
) (
	created bool,
	err error,
) {
	f, err := os.OpenFile(filepath.Clean(path), os.O_RDONLY|os.O_CREATE, ownerFileMode)
	if errors.Is(err, fs.ErrPermission) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("sqlite: create %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return false, fmt.Errorf("sqlite: create %s: %w", path, err)
	}
	return true, nil
}

func narrow(
	path string,
) error {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("sqlite: stat %s: %w", path, err)
	}
	perm := info.Mode().Perm()
	if perm&groupOtherBits == 0 {
		return nil
	}
	if err := os.Chmod(path, perm&^groupOtherBits); err != nil {
		return fmt.Errorf("sqlite: restrict %s: %w", path, err)
	}
	return nil
}
