package blob

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	privateFileMode os.FileMode = 0o600
	tempPattern                 = ".tmp-*"
)

func writeDurable(
	path string,
	data []byte,
) (err error) {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, tempPattern)
	if err != nil {
		return fmt.Errorf("blob: temp: %w", err)
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(tmpName))
		}
	}()

	if _, err = tmp.Write(data); err != nil {
		return errors.Join(fmt.Errorf("blob: write: %w", err), tmp.Close())
	}
	if err = tmp.Sync(); err != nil {
		return errors.Join(fmt.Errorf("blob: sync: %w", err), tmp.Close())
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("blob: close: %w", err)
	}
	if err = os.Chmod(tmpName, privateFileMode); err != nil {
		return fmt.Errorf("blob: chmod: %w", err)
	}
	if err = os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("blob: rename: %w", err)
	}
	return syncDir(dir)
}

func syncDir(
	dir string,
) (err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("blob: open dir: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	handle, err := root.Open(".")
	if err != nil {
		return fmt.Errorf("blob: open dir: %w", err)
	}
	defer func() { err = errors.Join(err, handle.Close()) }()
	if err = handle.Sync(); err != nil {
		return fmt.Errorf("blob: sync dir: %w", err)
	}
	return nil
}
