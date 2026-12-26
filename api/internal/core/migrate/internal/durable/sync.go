package durable

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

func SyncDir(
	dir string,
) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	handle, err := os.Open(filepath.Clean(dir))
	if err != nil {
		return fmt.Errorf("migrate: sync %s: %w", dir, err)
	}
	if err := handle.Sync(); err != nil {
		return errors.Join(fmt.Errorf("migrate: sync %s: %w", dir, err), handle.Close())
	}
	if err := handle.Close(); err != nil {
		return fmt.Errorf("migrate: sync %s: close: %w", dir, err)
	}
	return nil
}
